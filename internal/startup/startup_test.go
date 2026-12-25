package startup

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"
)

const hookText = "\n# Load envctl's Shell keys.\n" + Hook + "\n"

func home(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, content := range files {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func unmanaged(string) bool { return false }

func read(t *testing.T, dir string) *Scan {
	t.Helper()
	s, err := Read(Options{Home: dir, Managed: unmanaged})
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func content(t *testing.T, dir, name string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func found(s *Scan) string {
	var out []string
	for _, k := range s.Keys {
		for _, p := range k.Places {
			out = append(out, fmt.Sprintf("%s=%s@%s:%d", k.Name, k.Value, p.File.Shown, p.Line))
		}
	}
	return strings.Join(out, " ")
}

func reasons(s *Scan) map[string]string {
	out := map[string]string{}
	for _, l := range s.Left {
		name := l.Name
		if name == "" {
			name = l.Place.File.Shown
			if l.Place.Line > 0 {
				name = l.Place.String()
			}
		}
		out[name] = l.Reason
	}
	return out
}

func moves(s *Scan, shell bool) []Move {
	var out []Move
	for _, k := range s.Keys {
		out = append(out, Move{Key: k, Shell: shell})
	}
	return out
}

func plan(t *testing.T, s *Scan, moves []Move, onPath bool) ([]Change, []Kept) {
	t.Helper()
	changes, kept, err := s.PlanRemoval(moves, onPath)
	if err != nil {
		t.Fatal(err)
	}
	return changes, kept
}

func apply(t *testing.T, changes []Change) {
	t.Helper()
	for _, c := range changes {
		if err := c.Apply(); err != nil {
			t.Fatalf("%s: %v", c.File.Shown, err)
		}
	}
}

func noLeftovers(t *testing.T, dir string) {
	t.Helper()
	filepath.WalkDir(dir, func(path string, _ fs.DirEntry, _ error) error {
		if strings.HasPrefix(filepath.Base(path), ".envctl-") {
			t.Errorf("working folder left behind: %s", path)
		}
		return nil
	})
}

func TestReadFindsPlainExportsOnly(t *testing.T) {
	s := read(t, home(t, map[string]string{".zshrc": strings.Join([]string{
		`export GOOD_KEY="v1" # work`,
		`  export INDENT_TOKEN='v2'`,
		`export EDITOR=vim`,
		`if true; then`,
		`  export IF_KEY=v3`,
		`fi`,
		`f() {`,
		`  export FUNC_KEY=v4`,
		`}`,
		`cat <<EOF`,
		`export HEREDOC_KEY=v5`,
		`EOF`,
		`true &&`,
		`# a comment between`,
		`export AND_KEY=v6`,
		`echo \`,
		`export CONTINUED_KEY=v7`,
		`X='open`,
		`export QUOTED_KEY=v8`,
		`'`,
		`export COMPUTED_KEY=$(cat x)`,
		`export VAR_KEY="$OTHER"`,
		`export ONE_KEY=a TWO_KEY=b`,
		`PLAIN_KEY=v9`,
		`# export OLD_KEY=v10`,
		`# export EMPTY_KEY=`,
		`alias k="ALIAS_KEY=v11 cmd"`,
		`[[ -n $X ]] && export GUARD_KEY=v12`,
		`export ACCENT_KEY="café"`,
		`export PATH=/usr/bin`,
		`export ENVCTL_SERVICE=mine`,
		`export LAST_KEY=v13`,
		`return`,
		`export DEAD_KEY=v14`,
	}, "\n")}))
	want := "GOOD_KEY=v1@~/.zshrc:1 INDENT_TOKEN=v2@~/.zshrc:2 EDITOR=vim@~/.zshrc:3 LAST_KEY=v13@~/.zshrc:32"
	if got := found(s); got != want {
		t.Errorf("found\n %s\nwant\n %s", got, want)
	}
	why := reasons(s)
	for name, reason := range map[string]string{
		"IF_KEY": whyBlock, "FUNC_KEY": whyBlock, "~/.zshrc, line 11": whyInside, "AND_KEY": whyBlock, "CONTINUED_KEY": whyBlock,
		"~/.zshrc, line 19": whyInside, "COMPUTED_KEY": whyComputed, "VAR_KEY": whyComputed, "ONE_KEY": whyUnusual, "TWO_KEY": whyUnusual,
		"PLAIN_KEY": whyNotExport, "OLD_KEY": whyComment, "~/.zshrc, line 27": whyInside, "GUARD_KEY": whyNotExport, "ACCENT_KEY": whyValue, "DEAD_KEY": whyStopped,
	} {
		if why[name] != reason {
			t.Errorf("%s: reason %q, want %q", name, why[name], reason)
		}
	}
	if _, listed := why["EMPTY_KEY"]; listed || len(why) != 16 {
		t.Errorf("listed %d refused names, want 16: %v", len(why), why)
	}
}

// Moving a key that another line also sets would save an old value, and the loading line would then
// overrule the current one.
func TestReadRefusesNamesSetAnyOtherWay(t *testing.T) {
	for name, second := range map[string]string{
		"plain":     `A_KEY=new`,
		"block":     "if true; then\n  export A_KEY=new\nfi",
		"computed":  `export A_KEY=$(cat x)`,
		"differs":   `export A_KEY=new`,
		"append":    `A_KEY+=more`,
		"typeset":   `typeset -xu A_KEY=old`,
		"unset":     `unset A_KEY`,
		"same":      "if true; then\n  export A_KEY=old\nfi",
		"quoted":    `export "A_KEY"=new`,
		"single":    `export 'A_KEY'=new`,
		"default":   `: ${A_KEY:=new}`,
		"flags":     `: ${(U)A_KEY::=new}`,
		"read":      `read -r A_KEY < ~/x`,
		"printf":    `printf -v A_KEY new`,
		"subscript": `A_KEY[1]=n`,
	} {
		s := read(t, home(t, map[string]string{".zshrc": "export A_KEY=old\n", ".zshenv": second + "\n"}))
		if len(s.Keys) != 0 || reasons(s)["A_KEY"] == "" {
			t.Errorf("%s: offered %q, reasons %v", name, found(s), reasons(s))
		}
	}
	s := read(t, home(t, map[string]string{".zshrc": "export A_KEY=old\n", ".zshenv": "export A_KEY='old'\n"}))
	if len(s.Keys) != 1 || len(s.Keys[0].Places) != 2 || !s.Keys[0].Elsewhere {
		t.Errorf("identical values should move together: %q", found(s))
	}
}

func TestReadFollowsPersonalFilesOnly(t *testing.T) {
	outside := home(t, map[string]string{"brew.zsh": "export OUTSIDE_KEY=v"})
	dir := home(t, map[string]string{
		".zshrc": strings.Join([]string{
			`source ~/.secrets`,
			`[[ -f "$HOME/.guarded" ]] && . "$HOME/.guarded"`,
			`if [ -r ~/.iffed ]; then source ~/.iffed; fi`,
			`[ -f ~/.other ] && source ~/.mismatch`,
			`if true; then`,
			`  source ~/.inblock`,
			`fi`,
			`source ~/work/shop/.env`,
			`. ~/work/shop/.env.local`,
			`[ -f ~/work/.envrc ] && source ~/work/.envrc`,
			`source ~/linked`,
			`source ` + outside + `/brew.zsh`,
			`source ~/.missing`,
			`source $ZSH/oh-my-zsh.sh`,
			`source ~/.zshrc`,
		}, "\n") + "\n",
		".secrets": "export S_KEY=v\nsource ~/.nested\n", ".nested": "export N_KEY=v\nsource ~/.secrets\n",
		".guarded": "export G_KEY=v\n", ".iffed": "export I_KEY=v\n", ".mismatch": "export M_KEY=v\n", ".inblock": "export B_KEY=v\n",
		"work/shop/.env": "export ENV_KEY=v\n", "work/shop/.env.local": "export LOCAL_KEY=v\n", "work/.envrc": "export RC_KEY=v\n",
	})
	if err := os.Symlink(filepath.Join(dir, "work/shop/.env"), filepath.Join(dir, "linked")); err != nil {
		t.Fatal(err)
	}
	// Opening a project file would fail this read, and the reason would change.
	os.Chmod(filepath.Join(dir, "work/shop/.env"), 0)
	s := read(t, dir)
	if got, want := found(s), "S_KEY=v@~/.secrets:1 N_KEY=v@~/.nested:1 G_KEY=v@~/.guarded:1 I_KEY=v@~/.iffed:1"; got != want {
		t.Errorf("found\n %s\nwant\n %s", got, want)
	}
	why := reasons(s)
	for _, name := range []string{"~/work/shop/.env", "~/work/shop/.env.local", "~/work/.envrc", "~/linked"} {
		if !strings.Contains(why[name], "project's file. envctl did not open it") {
			t.Errorf("%s: %q", name, why[name])
		}
	}
	for line, file := range map[string]string{"~/.zshrc, line 4": "~/.mismatch", "~/.zshrc, line 6": "~/.inblock"} {
		if why[line] != "It loads "+file+" inside a longer command or block. envctl did not check that file." {
			t.Errorf("%s does not name %s: %q", line, file, why[line])
		}
	}
}

func TestReadStopsForAnotherZshFolder(t *testing.T) {
	for _, line := range []string{"ZDOTDIR=~/.config/zsh", ": ${ZDOTDIR:=$HOME/.config/zsh}", `export "ZDOTDIR"=~/.config/zsh`, `: "${ZDOTDIR:=$HOME/.config/zsh}"`} {
		dir := home(t, map[string]string{".zshenv": line + "\n"})
		if _, err := Read(Options{Home: dir, Managed: unmanaged}); err == nil || !strings.Contains(err.Error(), "line 1 sets ZDOTDIR") {
			t.Errorf("%s: %v", line, err)
		}
	}
	for _, line := range []string{`source "${ZDOTDIR:-$HOME}/.zprezto/init.zsh"`, `echo "ZDOTDIR is unset"`} {
		dir := home(t, map[string]string{".zshrc": line + "\n"})
		if _, err := Read(Options{Home: dir, Managed: unmanaged}); err != nil {
			t.Errorf("%s: %v", line, err)
		}
	}
	dir := home(t, nil)
	if _, err := Read(Options{Home: dir, ZDotDir: "/elsewhere", Managed: unmanaged}); err == nil {
		t.Error("ZDOTDIR in the environment was accepted")
	}
	if _, err := Read(Options{Home: dir, ZDotDir: dir + "/", Managed: unmanaged}); err != nil {
		t.Errorf("ZDOTDIR naming the home folder: %v", err)
	}
}

func TestReadNeverRunsTheFiles(t *testing.T) {
	dir := t.TempDir()
	mark := filepath.Join(dir, "ran")
	os.WriteFile(filepath.Join(dir, ".zshrc"), []byte("touch "+mark+"\nX=$(touch "+mark+")\nexport A_KEY=v\nreturn\n"), 0o644)
	s := read(t, dir)
	plan(t, s, moves(s, true), true)
	if _, err := os.Stat(mark); len(s.Keys) != 1 || err == nil {
		t.Fatalf("a startup file ran, or its key was missed: %q", found(s))
	}
}

func TestRemovalChangesOnlyTheKeyLines(t *testing.T) {
	dir := home(t, map[string]string{
		".zshrc":   "# top\nexport A_KEY=\"v\"   # mine\n\tsetopt autocd\n  export B_KEY=w\nalias ll='ls -l'",
		".secrets": "export C_KEY=x\n",
	})
	os.WriteFile(filepath.Join(dir, ".zprofile"), []byte("source ~/.secrets\n"), 0o644)
	s := read(t, dir)
	changes, kept := plan(t, s, moves(s, true), true)
	if len(kept) != 0 || len(changes) != 2 || changes[0].File.Shown != "~/.zshrc" || !changes[0].AddHook || changes[1].AddHook {
		t.Fatalf("plan: %d changes, kept %v", len(changes), kept)
	}
	apply(t, changes)
	want := "# top\n# envctl moved A_KEY to your Keychain. To undo: envctl migrate --undo  # mine\n\tsetopt autocd\n" +
		"  # envctl moved B_KEY to your Keychain. To undo: envctl migrate --undo\nalias ll='ls -l'\n" + hookText
	if got := content(t, dir, ".zshrc"); got != want {
		t.Errorf("~/.zshrc is\n%s\nwant\n%s", got, want)
	}
	if got := content(t, dir, ".secrets"); got != "# envctl moved C_KEY to your Keychain. To undo: envctl migrate --undo\n" {
		t.Errorf("~/.secrets is %q", got)
	}
	noLeftovers(t, dir)

	again := read(t, dir)
	if again.hook == 0 || len(again.Keys) != 0 || len(again.Notes) != 3 {
		t.Fatalf("second read: hook %d, keys %q, notes %d", again.hook, found(again), len(again.Notes))
	}
	var restores []Restore
	for _, n := range again.Notes {
		restores = append(restores, Restore{Note: n, Value: "it's $" + n.Name})
	}
	apply(t, again.PlanRestore(restores))
	third := read(t, dir)
	for _, k := range third.Keys {
		if k.Value != "it's $"+k.Name {
			t.Errorf("%s came back as %q", k.Name, k.Value)
		}
	}
	if len(third.Keys) != 3 || !strings.Contains(content(t, dir, ".zshrc"), "export A_KEY='it'\\''s $A_KEY' # mine\n") {
		t.Errorf("undo gave %q", found(third))
	}
}

func TestShellKeysStayWithoutAWorkingLoadingLine(t *testing.T) {
	for name, c := range map[string]struct {
		zshrc string
		path  bool
		stays bool
		adds  bool
	}{
		"added at the end":                {"export A_KEY=v\n", true, false, true},
		"already there":                   {"export A_KEY=v\n" + Hook + "\n", true, false, false},
		"guarded by envctl":               {"export A_KEY=v\ncommand -v envctl >/dev/null 2>&1 && " + Hook + "\n", true, false, false},
		"guarded by something":            {"export A_KEY=v\n[[ -n $X ]] && " + Hook + "\n", true, false, true},
		"inside a function":               {"export A_KEY=v\nload() {\n  " + Hook + "\n}\n", true, false, true},
		"commented out":                   {"export A_KEY=v\n# " + Hook + "\n", true, false, true},
		"after an early return":           {"export A_KEY=v\nreturn\n" + Hook + "\n", true, true, false},
		"ends in an exec":                 {"export A_KEY=v\nexec fish\n", true, true, false},
		"ends in an open block":           {"export A_KEY=v\nif true; then\n", true, true, false},
		"ends in a here-document":         {"export A_KEY=v\ncat <<EOF\ntext\n", true, true, false},
		"a loop takes the end":            {"export A_KEY=v\nfor x in a b\n", true, true, false},
		"a function takes it":             {"export A_KEY=v\nfunction later\n", true, true, false},
		"after a loop header":             {"export A_KEY=v\nrepeat 0\n" + Hook + "\n", true, false, true},
		"after a bare function":           {"export A_KEY=v\nfunction load\n  " + Hook + "\n", true, false, true},
		"a guarded exec":                  {"export A_KEY=v\ncommand -v fish >/dev/null && exec fish\n", true, true, false},
		"an exec in a block":              {"export A_KEY=v\nif [[ -z $TMUX ]]; then\n  exec tmux\nfi\n", true, true, false},
		"a guarded return":                {"export A_KEY=v\n[[ $TERM_PROGRAM == vscode ]] && return\n", true, true, false},
		"loading before the stop":         {"export A_KEY=v\n" + Hook + "\n[[ -n $X ]] && return\n", true, false, false},
		"a guard for scripts":             {"export A_KEY=v\n[[ -o interactive ]] || return\n", true, false, true},
		"a return in a function":          {"export A_KEY=v\nf() {\n  [[ -z $1 ]] && return 1\n  exec zsh\n}\n", true, false, true},
		"a return after a bare function":  {"export A_KEY=v\nfunction g\n  true\nif [[ -n $X ]]; then\n  return\nfi\n", true, true, false},
		"a function with its brace below": {"export A_KEY=v\nfunction g()\n{\n  if true; then\n    return\n  fi\n}\n", true, false, true},
		"a file that exits":               {"export A_KEY=v\nsource ~/.exits\n", true, true, false},
		"exec for a redirection":          {"export A_KEY=v\nexec 3>&1\n", true, false, true},
		"an extra condition":              {"export A_KEY=v\n[[ -n $X ]] && command -v envctl >/dev/null && " + Hook + "\n", true, false, true},
		"a condition after the check":     {"export A_KEY=v\ncommand -v envctl >/dev/null && [[ -n $X ]] && " + Hook + "\n", true, false, true},
		"guarded by the command table":    {"export A_KEY=v\n(( $+commands[envctl] )) && " + Hook + "\n", true, false, false},
		"an unnamed function that execs":  {"export A_KEY=v\n() {\n  exec tmux\n}\n", true, true, false},
		"function with no name":           {"export A_KEY=v\nfunction {\n  exit\n}\n", true, true, false},
		"exec after a redirection":        {"export A_KEY=v\nexec 2>/dev/null tmux\n", true, true, false},
		"exec after a spaced redirection": {"export A_KEY=v\nexec 2> /dev/null >&2 tmux\n", true, true, false},
		"exec for two redirections":       {"export A_KEY=v\nexec 2> /dev/null >&2\n", true, false, true},
		"exec of a quoted command":        {"export A_KEY=v\nexec \"$SHELL\"\n", true, true, false},
		"a function called at startup":    {"export A_KEY=v\nstart() {\n  exec tmux\n}\nstart\n", true, true, false},
		"a function only defined":         {"export A_KEY=v\nstart() {\n  exec tmux\n}\nalias s=start\n", true, false, true},
		"envctl not found":                {"export A_KEY=v\n" + Hook + "\n", false, true, false},
	} {
		s := read(t, home(t, map[string]string{".zshrc": c.zshrc, ".exits": "[[ -n $X ]] && exit\n"}))
		changes, kept := plan(t, s, moves(s, true), c.path)
		adds := len(changes) > 0 && changes[0].AddHook
		if (len(kept) > 0) != c.stays || adds != c.adds {
			t.Errorf("%s: kept %v, adds the line %v", name, kept, adds)
		}
	}
	s := read(t, home(t, map[string]string{".zprofile": "export A_KEY=v\n"}))
	changes, _ := plan(t, s, moves(s, true), true)
	if len(changes) != 2 || changes[0].File.Shown != "~/.zshrc" || !changes[0].AddHook {
		t.Fatalf("a missing ~/.zshrc should be created first: %d changes", len(changes))
	}
	apply(t, changes)
	if got := content(t, s.opts.Home, ".zshrc"); got != hookText {
		t.Errorf("new ~/.zshrc is %q", got)
	}
}

func TestKeysUsedDuringStartupStay(t *testing.T) {
	for name, c := range map[string]struct {
		zshrc          string
		shell, command bool // whether the line stays
	}{
		"used before":       {"export A_KEY=v\ntool --key $A_KEY\n" + Hook + "\n", true, true},
		"used after":        {"export A_KEY=v\n" + Hook + "\ntool --key $A_KEY\n", false, true},
		"used in a comment": {"export A_KEY=v\n# A_KEY is mine\n" + Hook + "\n", false, false},
		"longer name":       {"export A_KEY=v\necho $A_KEY_2\n" + Hook + "\n", false, false},
	} {
		for _, shell := range []bool{true, false} {
			s := read(t, home(t, map[string]string{".zshrc": c.zshrc}))
			_, kept := plan(t, s, moves(s, shell), true)
			want := c.command
			if shell {
				want = c.shell
			}
			if (len(kept) > 0) != want {
				t.Errorf("%s, shell %v: kept %v", name, shell, kept)
			}
		}
	}
}

func TestFilesEnvctlMustNotChange(t *testing.T) {
	for name, prepare := range map[string]func(path string){
		"hard link": func(path string) { os.Link(path, path+".again") },
		"read-only": func(path string) { os.Chmod(path, 0o400) },
	} {
		dir := home(t, map[string]string{".zshrc": "export A_KEY=v\n"})
		prepare(filepath.Join(dir, ".zshrc"))
		s := read(t, dir)
		changes, kept := plan(t, s, moves(s, false), true)
		if len(s.Keys) != 1 || len(changes) != 0 || len(kept) != 1 {
			t.Errorf("%s: %d changes, kept %v", name, len(changes), kept)
		}
	}
	dir := home(t, map[string]string{".zshrc": "source ~/.secrets\n", ".secrets": "export A_KEY=v\n"})
	s, err := Read(Options{Home: dir, Managed: func(path string) bool { return filepath.Base(path) == ".zshrc" }})
	if err != nil {
		t.Fatal(err)
	}
	// The loading line cannot be added, so a Shell key's line stays in every file.
	if changes, kept := plan(t, s, moves(s, true), true); len(changes) != 0 || len(kept) != 1 || !strings.Contains(kept[0].Reason, "chezmoi") {
		t.Errorf("managed ~/.zshrc: %d changes, kept %v", len(changes), kept)
	}
	if changes, kept := plan(t, s, moves(s, false), true); len(changes) != 1 || len(kept) != 0 {
		t.Errorf("a Command key needs no loading line: %d changes, kept %v", len(changes), kept)
	}
}

func TestApplyKeepsLinksModeAndAttributes(t *testing.T) {
	dir := home(t, map[string]string{"dotfiles/zshrc": "export A_KEY=v\n"})
	target := filepath.Join(dir, "dotfiles/zshrc")
	os.Chmod(target, 0o640)
	if err := os.Symlink("dotfiles/zshrc", filepath.Join(dir, ".zshrc")); err != nil {
		t.Fatal(err)
	}
	s := read(t, dir)
	if s.Keys[0].Places[0].File.Target != "~/dotfiles/zshrc" {
		t.Errorf("the link's target is not named: %+v", s.Keys[0].Places[0].File.Target)
	}
	attributes := func() string { return "" }
	if runtime.GOOS == "darwin" {
		setMacAttributes(t, target)
		attributes = func() string { return macAttributes(t, target) }
	}
	before := attributes()
	changes, _ := plan(t, s, moves(s, true), true)
	apply(t, changes)
	link, err := os.Readlink(filepath.Join(dir, ".zshrc"))
	info, statErr := os.Stat(target)
	if err != nil || link != "dotfiles/zshrc" || statErr != nil || info.Mode().Perm() != 0o640 || attributes() != before {
		t.Errorf("link %q (%v), mode %v (%v), attributes %q then %q", link, err, info.Mode(), statErr, before, attributes())
	}
	if strings.Contains(content(t, dir, "dotfiles/zshrc"), "export A_KEY") {
		t.Error("the key is still in the linked file")
	}
}

func TestApplyLeavesTheFileOnAnyFailure(t *testing.T) {
	const original = "export A_KEY=v\n"
	first := func(dir string) Change {
		s := read(t, dir)
		changes, _ := plan(t, s, moves(s, false), true)
		return changes[0]
	}
	dir := home(t, map[string]string{".zshrc": original})
	c := first(dir)
	edited := original + "# my edit\n"
	os.WriteFile(filepath.Join(dir, ".zshrc"), []byte(edited), 0o644)
	if err := c.Apply(); !errors.Is(err, ErrChanged) || content(t, dir, ".zshrc") != edited {
		t.Errorf("a file edited meanwhile: %v, now %q", err, content(t, dir, ".zshrc"))
	}
	noLeftovers(t, dir)

	dir = home(t, map[string]string{".zshrc": original})
	c = first(dir)
	os.Chmod(dir, 0o500)
	err := c.Apply()
	os.Chmod(dir, 0o755)
	if err == nil || content(t, dir, ".zshrc") != original {
		t.Errorf("a folder that refuses writes: %v", err)
	}

	dir = home(t, map[string]string{".zshrc": original})
	c = first(dir)
	c.replace[1] = "if"
	if err := c.Apply(); !errors.Is(err, errParse) || content(t, dir, ".zshrc") != original {
		t.Errorf("a result that is not valid zsh: %v", err)
	}

	dir = home(t, map[string]string{".zshrc": original})
	c = first(dir)
	beforeSwap = func() {
		working, _ := filepath.Glob(filepath.Join(dir, ".envctl-*"))
		if len(working) != 1 {
			t.Errorf("working folders: %v", working)
			return
		}
		if info, err := os.Stat(working[0]); err != nil || info.Mode().Perm() != 0o700 {
			t.Errorf("the working folder is not private: %v", info.Mode())
		}
		os.RemoveAll(working[0])
	}
	defer func() { beforeSwap = func() {} }()
	if err := c.Apply(); err == nil || content(t, dir, ".zshrc") != original {
		t.Errorf("a failed swap: %v", err)
	}
	noLeftovers(t, dir)
}

func TestUndoSkipsNamesSetAgain(t *testing.T) {
	s := read(t, home(t, map[string]string{".zshrc": note("", "A_KEY", "") + "\nexport A_KEY=newer\n" + note("", "B_KEY", "") + "\n"}))
	if _, set := s.SetAt("A_KEY"); !set {
		t.Error("A_KEY is set again and was not noticed")
	}
	if _, set := s.SetAt("B_KEY"); set || len(s.Notes) != 2 {
		t.Errorf("B_KEY: set %v, %d notes", set, len(s.Notes))
	}
	if !slices.ContainsFunc(s.Keys, func(k *Key) bool { return k.Name == "A_KEY" }) {
		t.Error("a note must not stop its name from moving again")
	}
}

// A check that zsh did not finish must stop the work, not count as an answer.
func TestNoAnswerFromZshStopsEverything(t *testing.T) {
	dir := home(t, map[string]string{".zshrc": "export A_KEY=v\n"})
	s := read(t, dir)
	good := parseTimeout
	defer func() { parseTimeout = good }()
	parseTimeout = 0
	if _, _, err := s.PlanRemoval(moves(s, true), true); err == nil {
		t.Error("a plan was made without an answer from zsh")
	}
	if _, err := Read(Options{Home: dir, Managed: unmanaged}); err == nil {
		t.Error("the files were read without an answer from zsh")
	}
	parseTimeout = good
	s = read(t, dir)
	changes, _ := plan(t, s, moves(s, false), true)
	parseTimeout = 0
	if err := changes[0].Apply(); err == nil || content(t, dir, ".zshrc") != "export A_KEY=v\n" {
		t.Errorf("a file was changed without an answer from zsh: %v", err)
	}
}

// What envctl lists is shown on the screen, so no part of a value may be taken for a name.
func TestNothingListedComesFromAValue(t *testing.T) {
	secrets := []string{"prod_signing_secret_9f8a7b6c5d", "MyUltraSecretValue99", "whsec_42_secret", "abc_TOKEN", "inner_secret", "tail_KEY", "multi_line_secret", "word_KEY", "UPPER_SECRET", "pasted_api_KEY", "QUOTED_SECRET", "BLOB_INNER_KEY", "BLOB_EXPORT_KEY", "BLOB_COMMENT_KEY", "NESTED_DOC_KEY"}
	s := read(t, home(t, map[string]string{".zshrc": strings.Join([]string{
		`export JWT_SIGNING_KEY="prod_signing_secret_9f8a7b6c5d=="`,
		`export EXTRA_AUTH="header; MyUltraSecretValue99=eyJhbGciOiJIUzI1NiJ9"`,
		`# export OLD_WEBHOOK_KEY="whsec_42_secret=="`,
		`# whsec_42_secret==`,
		`# my key abc_TOKEN=x`,
		`# pasted_api_KEY=more`,
		`export CALL_KEY="$X inner_secret=y"`,
		`export SEND_KEY="$X QUOTED_SECRET=y"`,
		`export NOTE_KEY=ok # was tail_KEY=z`,
		`export TEXT="$(cat <<EOF`,
		`multi_line_secret==`,
		`UPPER_SECRET==`,
		`EOF`,
		`)"`,
		`curl -H 'word_KEY=v' x`,
		`export MULTI_BLOB="line one`,
		`BLOB_INNER_KEY=eyJhbGciOiJIUzI1NiJ9`,
		`export BLOB_EXPORT_KEY=x`,
		`# export BLOB_COMMENT_KEY=x`,
		`"`,
		`if true; then`,
		`  cat <<EOF`,
		`NESTED_DOC_KEY=x`,
		`EOF`,
		`fi`,
	}, "\n") + "\n"}))
	for _, l := range s.Left {
		for _, secret := range secrets {
			if strings.Contains(l.Name+l.Reason+l.Place.String(), secret) {
				t.Errorf("part of a value is listed at %s: %q", l.Place, l.Name)
			}
		}
	}
	for _, k := range s.Keys {
		if slices.Contains(secrets, k.Name) {
			t.Errorf("part of a value is offered as %q", k.Name)
		}
	}
	if got := found(s); !strings.Contains(got, "JWT_SIGNING_KEY=") || !strings.Contains(got, "EXTRA_AUTH=") {
		t.Errorf("the real keys are missing: %s", got)
	}
}

// A file that ~/.zlogin or ~/.zprofile also loads serves shells that never read ~/.zshrc.
func TestSharedFilesCountForEveryShell(t *testing.T) {
	s := read(t, home(t, map[string]string{".zshrc": "source ~/.shared\n", ".zlogin": "source ~/.shared\n", ".shared": "source ~/.inner\n", ".inner": "export A_KEY=v\n"}))
	if len(s.Keys) != 1 || !s.Keys[0].Elsewhere {
		t.Errorf("a key in a shared file has no warning: %q", found(s))
	}
	s = read(t, home(t, map[string]string{".zprofile": "source ~/.shared\n", ".zshrc": "export A_KEY=v\nsource ~/.shared\n", ".shared": "source ~/.inner\n", ".inner": "[[ -o interactive ]] && exec tmux\n"}))
	if changes, kept := plan(t, s, moves(s, true), true); len(changes) != 0 || len(kept) != 1 {
		t.Error("a file ~/.zprofile loads first can end the shell inside ~/.zshrc, and that was missed")
	}
	s = read(t, home(t, map[string]string{".zprofile": "source ~/.zshrc\n", ".zshrc": "export A_KEY=v\n"}))
	if changes, _ := plan(t, s, moves(s, true), true); len(changes) != 1 || !changes[0].AddHook {
		t.Error("~/.zshrc was not recognised after another file loaded it")
	}
	s = read(t, home(t, map[string]string{".zshrc": "export A_KEY=v\n" + Hook + "\n", ".zlogin": "tool $A_KEY\n"}))
	if _, kept := plan(t, s, moves(s, true), true); len(kept) != 1 {
		t.Error("a key ~/.zlogin uses was moved, and a login shell without a prompt would lose it")
	}
}

func TestUndoReadsNotesWithWindowsLineEnds(t *testing.T) {
	dir := home(t, map[string]string{".zshrc": strings.TrimSuffix(note("", "A_KEY", ""), "\n") + "\r\n" + note("", "B_KEY", "# mine") + "\r\n"})
	s := read(t, dir)
	if len(s.Notes) != 2 {
		t.Fatalf("%d notes", len(s.Notes))
	}
	apply(t, s.PlanRestore([]Restore{{Note: s.Notes[0], Value: "v"}, {Note: s.Notes[1], Value: "w"}}))
	if got := content(t, dir, ".zshrc"); got != "export A_KEY='v'\nexport B_KEY='w' # mine\n" {
		t.Errorf("restored %q", got)
	}
}

func TestReadStopsAtAnyLinkToAProjectFile(t *testing.T) {
	dir := home(t, map[string]string{".zshrc": "source ~/link\n", "app/vars": "export A_KEY=v\n"})
	os.Symlink("vars", filepath.Join(dir, "app/.env"))
	os.Symlink("app/.env", filepath.Join(dir, "link"))
	if s := read(t, dir); len(s.Keys) != 0 || !strings.Contains(reasons(s)["~/link"], "project's file") {
		t.Errorf("a link through .env was followed: %q", found(s))
	}
}

// The terminal has run every startup file, the ones envctl cannot follow included.
func TestTerminalDisagrees(t *testing.T) {
	const file = "export A_KEY=synthetic-one\nexport SAME=synthetic-one\nexport SHORT_KEY=abc\nexport AUTH=\n"
	for name, c := range map[string]struct {
		key  string
		file string // after the usual lines
		env  []string
		want string
	}{
		"the same value":                    {"A_KEY", "", []string{"A_KEY=synthetic-one"}, ""},
		"a different value":                 {"A_KEY", "", []string{"A_KEY=synthetic-new"}, whyOtherValue},
		"no value":                          {"A_KEY", "", []string{"B=1"}, whyAbsent},
		"the value envctl loads":            {"A_KEY", Hook, []string{"A_KEY=synthetic-saved"}, ""},
		"envctl's value, and nothing loads": {"A_KEY", "", []string{"A_KEY=synthetic-saved"}, whyOtherValue},
		"neither the file's nor envctl's":   {"A_KEY", Hook, []string{"A_KEY=synthetic-old"}, whyOtherValue},
		"a variable built from it":          {"A_KEY", "", []string{"A_KEY=synthetic-one", "TOP=Bearer synthetic-one"}, whyBuilt("TOP")},
		"one a read file sets otherwise":    {"A_KEY", "", []string{"A_KEY=synthetic-one", "AUTH=Bearer synthetic-one"}, whyBuilt("AUTH")},
		"one a read file sets to the value": {"A_KEY", "", []string{"A_KEY=synthetic-one", "SAME=synthetic-one"}, ""},
		"one a read file builds from it":    {"A_KEY", Hook + "\nexport TOP=\"Bearer $A_KEY\"", []string{"A_KEY=synthetic-one", "TOP=Bearer synthetic-one"}, ""},
		"one envctl loads":                  {"A_KEY", Hook, []string{"A_KEY=synthetic-one", "SAVED=synthetic-one"}, ""},
		"one envctl holds otherwise":        {"A_KEY", Hook, []string{"A_KEY=synthetic-one", "SAVED=Bearer synthetic-one"}, whyBuilt("SAVED")},
		"one envctl holds and never loads":  {"A_KEY", "", []string{"A_KEY=synthetic-one", "SAVED=synthetic-one"}, whyBuilt("SAVED")},
		"one a read file set before":        {"A_KEY", "", []string{"A_KEY=synthetic-one", "SAME=Bearer synthetic-one"}, whyBuilt("SAME")},
		"a value too short to trace":        {"SHORT_KEY", "", []string{"SHORT_KEY=abc", "X=abcd"}, ""},
	} {
		s := read(t, home(t, map[string]string{".zshrc": file + c.file + "\n"}))
		i := slices.IndexFunc(s.Keys, func(k *Key) bool { return k.Name == c.key })
		saved := map[string]string{"A_KEY": "synthetic-saved", "SAVED": "synthetic-one"}
		got := s.Disagrees(s.Keys[i], c.env, func(name string) string { return saved[name] })
		if got != c.want {
			t.Errorf("%s: %q, want %q", name, got, c.want)
		}
		if strings.Contains(got, "synthetic") {
			t.Errorf("%s: the reason holds a value", name)
		}
	}
}

func TestAbsentFromATerminalThatIsNotALogin(t *testing.T) {
	s := read(t, home(t, map[string]string{".zprofile": "export A_KEY=one\n", ".zshrc": "export B_KEY=one\n"}))
	for i, want := range []string{whyLogin, whyAbsent} {
		if got := s.Disagrees(s.Keys[i], nil, func(string) string { return "" }); got != want {
			t.Errorf("%s: %q", s.Keys[i].Name, got)
		}
	}
}

func TestChangedSinceSeesARepointedLink(t *testing.T) {
	dir := home(t, map[string]string{"old/zshrc": "", "new/zshrc": ""})
	link, opened := filepath.Join(dir, ".zshrc"), time.Now().Add(-time.Minute)
	for _, name := range []string{"old/zshrc", "new/zshrc"} {
		os.Chtimes(filepath.Join(dir, name), opened.Add(-time.Hour), opened.Add(-time.Hour))
	}
	os.Symlink(filepath.Join(dir, "old/zshrc"), link)
	s := read(t, dir)
	if s.ChangedSince(time.Now().Add(time.Hour)) || !s.ChangedSince(opened) {
		t.Error("a link made after the terminal opened is not seen")
	}
}

func TestLogoutAndByeLeaveTheShell(t *testing.T) {
	for line, leaves := range map[string]bool{
		"[[ -n $HOME ]] && logout": true, "[[ -n $HOME ]] && bye": true, "if true; then bye; fi": true, "true || { logout }": true,
		"case $HOME in\n  *) bye ;;\nesac": true,
		"echo bye":                         false, "unalias logout": false, "alias bye='echo'": false,
	} {
		s := read(t, home(t, map[string]string{".zshrc": "export A_KEY=one\n" + line + "\n"}))
		if changes, _ := plan(t, s, moves(s, true), true); (len(changes) == 0) != leaves {
			t.Errorf("%s: %d changes", line, len(changes))
		}
	}
}

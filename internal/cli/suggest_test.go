package cli

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/rcverse/envctl/internal/render"
)

func TestNearCommand(t *testing.T) {
	for typed, want := range map[string]string{
		"lst": "list", "lsit": "list", "ls": "list", "LIST": "list", "lists": "list", "sett": "set", "st": "set", "rmeove": "remove", "rm": "remove", "removee": "remove",
		"bakcup": "backup", "backpu": "backup", "restroe": "restore", "docter": "doctor", "doc": "doctor", "exprot": "export", "migrte": "migrate", "unhid": "unhide", "hlep": "help", "skil": "skill",
		// Nothing near, or two that are.
		"get": "", "GET": "", "reset": "", "re": "", "frobnicate": "", "show": "", "delete": "", "add": "", "x": "", "": "", "--lst": "", "OPENAI_API_KEY": "",
	} {
		if got := nearCommand(typed); got != want {
			t.Errorf("nearCommand(%q) = %q, want %q", typed, got, want)
		}
	}
}

func TestAMistypedCommandIsNamedAndNotRun(t *testing.T) {
	t.Setenv("ENVCTL_TUI", "never")
	s, _ := newFakeStore(t)
	if err := s.Set("ONE_KEY", "synthetic"); err != nil {
		t.Fatal(err)
	}
	code, stdout, stderr := runStoreCapture(s, "remvoe", "ONE_KEY", "--yes")
	if want := "envctl: unknown command \"remvoe\"\n  Did you mean envctl remove?\n  envctl --help\n"; code != exitUsage || stdout != "" || stderr != want {
		t.Errorf("exit %d, stdout %q, stderr %q, want %q", code, stdout, stderr, want)
	}
	if index, err := s.ReadIndex(); err != nil || len(index) != 1 {
		t.Errorf("the guess ran: %v, %v", index, err)
	}
	if code, _, stderr := runStoreCapture(s, "frobnicate"); code != exitUsage || stderr != "envctl: unknown command \"frobnicate\"\n  envctl --help\n" {
		t.Errorf("exit %d, stderr %q", code, stderr)
	}
	t.Setenv("ENVCTL_TUI", "always")
	t.Setenv("NO_COLOR", "1")
	if _, _, stderr := runStoreCapture(s, "lst"); stderr != "✦ ENVCTL / ERROR\n  ✗ \"lst\" is not an envctl command.\n    Did you mean envctl list?\n    To see every command: envctl --help\n" {
		t.Errorf("the screen says %q", stderr)
	}
}

func TestHelpPages(t *testing.T) {
	t.Setenv("ENVCTL_TUI", "never")
	for _, args := range [][]string{{}, {"help"}, {"--help"}, {"-h"}} {
		if code, stdout, stderr := runCapture(args...); code != exitOK || stdout != rootHelp || stderr != "" {
			t.Errorf("%q: exit %d, stderr %q, not the first page", args, code, stderr)
		}
	}
	if code, stdout, _ := runCapture("help", "all"); code != exitOK || stdout != fullHelp {
		t.Errorf("help all: exit %d, not the reference", code)
	}
	for _, name := range commandNames[:len(commandNames)-1] {
		text, ok := commandHelp(name)
		if code, stdout, _ := runCapture("help", name); !ok || code != exitOK || stdout != text {
			t.Errorf("help %s: exit %d, not the command's own page", name, code)
		}
		if named := regexp.MustCompile(`(?m)^  (?:hide, )?` + name + `\b`); !named.MatchString(rootHelp) || !regexp.MustCompile(`(?m)^  `+name+` `).MatchString(fullHelp) {
			t.Errorf("%s is missing from the first page or the reference", name)
		}
	}
	if code, _, stderr := runCapture("help", "lst"); code != exitUsage || !strings.Contains(stderr, "envctl list?") {
		t.Errorf("help lst: exit %d, stderr %q", code, stderr)
	}
	if first, full := strings.Count(rootHelp, "\n"), strings.Count(fullHelp, "\n"); first > full/2 {
		t.Errorf("the first page has %d lines and the reference %d", first, full)
	}
}

func helpPages() map[string]string {
	pages := map[string]string{"": rootHelp, "all": fullHelp}
	for _, name := range commandNames[:len(commandNames)-1] {
		pages[name], _ = commandHelp(name)
	}
	return pages
}

// A help page uses no term to avoid, apart from the commands and options it is about, and fits a window of 80 columns.
func TestHelpPagesUseTheReadersWords(t *testing.T) {
	commands := regexp.MustCompile(`(?m)^  [a-z]+ (?:NAME|,)|scope NAME|NAME rotated`)
	for name, text := range helpPages() {
		if term := avoided(commands.ReplaceAllString(text, "")); term != "" {
			t.Errorf("help %s says %q", name, term)
		}
		for line := range strings.Lines(text) {
			if width := render.Width(strings.TrimSuffix(line, "\n")); width > 80 {
				t.Errorf("help %s: %d columns wide: %q", name, width, line)
			}
		}
		if first, _, _ := strings.Cut(text, "\n"); name != "" && name != "all" && !strings.HasPrefix(first, "envctl "+name+" — ") {
			t.Errorf("help %s begins with %q", name, first)
		}
	}
	for _, name := range []string{"set", "ask", "scope", "list", "migrate", "scan", "all"} {
		if !strings.Contains(helpPages()[name], whoGetsIt) {
			t.Errorf("help %s does not explain Shell and Command", name)
		}
	}
}

// Each page states every option, exit code and limit of its command.
func TestHelpPagesKeepTheirFacts(t *testing.T) {
	facts := map[string][]string{
		"list":     {"--json", `{"names":["NAME_A","NAME_B"],"hidden":["NAME_B"]}`, "sorted", "never shows a value"},
		"export":   {"export NAME='value'", "--only NAME,NAME", "missing from your Keychain", "leaves it out", "prints no key and exits with 2", `eval "$(envctl export)"`},
		"run":      {"--only NAME,NAME", "--only VARIABLE=NAME", "--raw-output", "[NAME masked]", "under 8 characters", "base64", "an agent's own terminal", "128 plus", "all your Shell keys", "\n  1   ", "\n  2   ", "starts the program without it", "does not start the program"},
		"peek":     {"first four", "last four", "under 12 characters", "Ghostty", "Terminal.app", "Ctrl-C", "five minutes", "NAME peeked", "\n  0   ", "\n  1   ", "\n  2   ", "cannot show a whole value"},
		"set":      {"--scope shell|command", "--hide", "Ctrl-C", "five minutes", "With --no-tui", "in a pipe", "background job", "Ghostty", "Terminal.app", "130", "envctl scope NAME shell", "never prints it", "pasted after this one"},
		"ask":      {"--scope shell|command", "--hide", "Ctrl-C", "end of the input", "five minutes", "NAME set", "NAME rotated", "nothing to stdout", "old key as it was", "Ghostty", "Terminal.app", "\n  0   ", "\n  1   ", "\n  2   ", "\n  3   "},
		"scope":    {"shell|command", "already running keeps"},
		"hide":     {"NAME hidden", "does not read the value", "envctl run --only NAME"},
		"unhide":   {"NAME unhidden", "does not read the value"},
		"remove":   {"--yes", "With --no-interaction", "five minutes", "already gone", "NAME removed"},
		"backup":   {"--output PATH", "--only NAME,NAME", "--recipient age1...", "age1pq1", "one kind", "repeat", "five minutes", "~/Documents/envctl-backup-YYYYMMDD-HHMMSS.age", "mode 0600", "exits with 1", "works with --no-interaction", "password manager", "stays as it is", "one moment"},
		"load":     {"--identity PATH", "--only NAME,NAME", "checks the whole backup first", "no Keychain and no settings", "never prints a Command key", "five minutes", "prints no key and exits with 1", "stderr", "changes nothing"},
		"restore":  {"--dry-run", "--overwrite NAME,NAME", "--keep NAME,NAME", "--yes", "--identity PATH", "never deletes a key", "Enter keeps this Mac's", "exits with 1", "With --no-interaction", "five minutes", "checks the whole backup"},
		"doctor":   {"never repairs", "values are not checked", "outside envctl", "\n  0   ", "\n  1   ", "\n  2   ", "Without Shell keys, you do not need it", "no keys and no backup"},
		"manifest": {"NAME=<configured>", "--output PATH", "in one step", "manifest: N names -> PATH", "Shell and Command"},
		"skill":    {"--print", "--dry-run", "--agent agents", "--agent claude", "--yes", "--force", "~/.agents/skills/envctl", "~/.claude/skills/envctl", "create, current", "would_replace", "installed or current", "\n  0   ", "\n  1   ", "\n  2   ", "\n  3   ", "installs nothing"},
		"migrate":  {"\n--undo puts lines", "~/.zshenv, ~/.zprofile, ~/.zshrc and ~/.zlogin", "never a value", "does not open .env", "and --no-tui", "\n  0   ", "\n  1   ", "\n  2   "},
		"scan":     {".env.something", "1 MiB", "node_modules", "NEXT_PUBLIC_", "under 8 characters", "never changes, moves or deletes", "Git history", "\n  0   ", "\n  1   ", "\n  2   "},
		"all":      {"--tui", "--no-tui", "--no-interaction", "--version", "-h, --help", "ENVCTL_TUI", "ENVCTL_DIR", "ENVCTL_SERVICE", "ENVCTL_TERMINAL", "~/.config/envctl", "\n  0   ", "\n  1   ", "\n  2   ", "\n  3   "},
	}
	flat := func(text string) string {
		return regexp.MustCompile(` +`).ReplaceAllString(regexp.MustCompile(`\n *(\S)`).ReplaceAllString(text, " $1"), " ")
	}
	for name, text := range helpPages() {
		if name != "" && facts[name] == nil {
			t.Errorf("no facts are held for help %s", name)
		}
		for _, fact := range facts[name] {
			stated := strings.Contains(text, fact) || strings.Contains(flat(text), fact)
			if strings.HasPrefix(fact, "--") { // an option stands in the list, and not only in the usage line
				stated = strings.Contains(text, "\n  "+fact)
			}
			if !stated {
				t.Errorf("help %s no longer says %q", name, fact)
			}
		}
	}
}

// Every command that envctl runs can be suggested and has its help.
func TestCommandNamesMatchTheCommands(t *testing.T) {
	source, err := os.ReadFile(filepath.Join("internal", "cli", "run.go"))
	if err != nil {
		t.Fatal(err)
	}
	_, body, _ := strings.Cut(string(source), "	switch args[0] {\n	case \"set\":\n")
	var found []string
	for _, line := range regexp.MustCompile(`(?m)^\tcase (.*):$`).FindAllStringSubmatch("\tcase \"set\":\n"+body, -1) {
		for _, name := range strings.Split(line[1], ", ") {
			found = append(found, strings.Trim(name, `"`))
		}
	}
	want := slices.Clone(commandNames[:len(commandNames)-1])
	slices.Sort(found)
	slices.Sort(want)
	if !slices.Equal(found, want) {
		t.Errorf("envctl runs %v, and suggests %v", found, want)
	}
}

package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"filippo.io/age"
	"github.com/rcverse/envctl/internal/archive"
	"github.com/rcverse/envctl/internal/render"
	"github.com/rcverse/envctl/internal/store"
)

var terminalStep = regexp.MustCompile("^\x1b\\[([0-9;?]*)([A-Za-z])")

// settle is what a terminal of the given width shows after everything written to it, redrawn menus and
// its own breaking of long lines included.
func settle(written string, width int) string {
	rows, row, col := [][]rune{nil}, 0, 0
	down := func() {
		if row++; row == len(rows) {
			rows = append(rows, nil)
		}
	}
	for written != "" {
		if code := terminalStep.FindStringSubmatch(written); code != nil {
			written = written[len(code[0]):]
			count, _ := strconv.Atoi(code[1])
			switch code[2] {
			case "A":
				row = max(0, row-max(1, count))
			case "G":
				col = max(1, count) - 1
			case "H":
				row, col = 0, 0
			case "J":
				if count == 2 {
					rows, row = [][]rune{nil}, 0
				} else if count == 0 {
					rows = rows[:row+1]
					rows[row] = rows[row][:min(col, len(rows[row]))]
				}
			}
			continue
		}
		char := []rune(written)[0]
		written = written[len(string(char)):]
		switch char {
		case '\r':
			col = 0
		case '\n': // driveMenu has taken the carriage return before it
			down()
			col = 0
		case '\b':
			col = max(0, col-1)
		default:
			if col >= width {
				down()
				col = 0
			}
			for len(rows[row]) <= col {
				rows[row] = append(rows[row], ' ')
			}
			rows[row][col] = char
			col += max(1, render.Width(string(char)))
		}
	}
	var screen strings.Builder
	for _, line := range rows {
		screen.WriteString(strings.TrimRight(string(line), " ") + "\n")
	}
	return strings.TrimRight(screen.String(), "\n") + "\n"
}

func TestSettleShowsWhatATerminalShows(t *testing.T) {
	for _, tc := range []struct{ written, want string }{
		{"one\r\ntwo\r\n\x1b[2A\x1b[Jthree\r\n", "three\n"},
		{"ab\x7f\b \bc\r\n", "ac\n"},
		{"abcdefghij\r\nk\r\n", "abcdefghij\nk\n"},
		{"abcdefghijkl\r\n", "abcdefghij\nkl\n"},
		{"gone\r\n\x1b[2J\x1b[3J\x1b[Hhere\r\n", "here\n"},
	} {
		if got := settle(strings.ReplaceAll(tc.written, "\x7f", ""), 10); got != tc.want {
			t.Errorf("settle(%q) = %q, want %q", tc.written, got, tc.want)
		}
	}
}

type screenRun struct {
	label, args string
	steps       []menuStep
	raw         string // what follows the page and is not envctl's
	zshrc       string // in place of the usual startup file
	setup       func(screenFixture)
	early       bool   // the answer stands above the page
	whole       string // text that no line may break, at 80 columns
	repeats     bool   // doctor explains what the home page has said
	secrets     string // a file it loads, whose folder and name have spaces
}

// screens lists at least one run of every command, by the ways a run can go. A new command fails
// TestEveryScreenFollowsThePage until it is here.
var screens = []screenRun{
	{label: "home, left", args: "", steps: []menuStep{{wait: "envctl --help\r\n", input: "q"}}},
	{label: "home, doctor", args: "", steps: []menuStep{{wait: "envctl --help\r\n", input: arrowDown + "\r"}}, repeats: true},
	{label: "home, a name", args: "", steps: []menuStep{{wait: "envctl --help\r\n", input: strings.Repeat(arrowDown, 2) + "\r"}, {wait: "Name: ", input: "not-a-name\r"}, {wait: "Name: ", input: "NEW_KEY\r"}, {wait: atMenu, input: "\r"}, {wait: atValue, input: "ky-synthetic\r"}, {wait: "Enter saves.", input: "\r"}},
		setup: func(f screenFixture) { os.Remove(filepath.Join(f.store.Dir, "backup-stamp")) }}, // its warning would come twice
	{label: "home, use a key", args: "", steps: []menuStep{{wait: "envctl --help\r\n", input: strings.Repeat(arrowDown, 3) + "\r"}, {wait: "  TWO_KEY\r\n", input: arrowDown + "\r"}}},
	{label: "home, a backup, cancelled", args: "", steps: []menuStep{{wait: "envctl --help\r\n", input: arrowDown + "\r"}, {wait: "Passphrase: ", input: "\x03"}}, setup: func(f screenFixture) { f.save("LOST_KEY") }},
	{label: "home, no menu", args: "--no-interaction"},
	{label: "a mistyped command", args: "lsit"},
	{label: "no such command", args: "frobnicate"},
	{label: "list", args: "list"},
	{label: "a very long name", args: "list", setup: func(f screenFixture) { f.save(veryLongName) }},
	{label: "a very long name, removed", args: "remove " + veryLongName + " --yes", setup: func(f screenFixture) { f.save(veryLongName) }},
	{label: "scope", args: "scope ONE_KEY command"},
	{label: "scope of a missing key", args: "scope NO_KEY command"},
	{label: "hide", args: "hide ONE_KEY"},
	{label: "unhide", args: "unhide TWO_KEY"},
	{label: "remove, yes", args: "remove ONE_KEY", steps: []menuStep{{wait: "[y/N] ", input: "y\r"}}},
	{label: "remove, answered early", args: "remove ONE_KEY", steps: []menuStep{{wait: "", input: "y\r"}}, early: true},
	{label: "remove, no", args: "remove ONE_KEY", steps: []menuStep{{wait: "[y/N] ", input: "\r"}}},
	{label: "doctor", args: "doctor"},
	{label: "manifest", args: "manifest --output HOME/names"},
	{label: "manifest nowhere", args: "manifest --output HOME/no/names"},
	{label: "export", args: "export", raw: "export "},
	{label: "run", args: "run -- /bin/echo raw", raw: "raw"},
	{label: "run nothing", args: "run -- HOME/none"},
	{label: "skill, dry run", args: "skill --dry-run"},
	{label: "skill, no", args: "skill", steps: []menuStep{{wait: "[y/N] ", input: "n\r"}}},
	{label: "skill, yes", args: "skill --agent agents", steps: []menuStep{{wait: "[y/N] ", input: "y\r"}}},
	{label: "backup", args: "backup --only ONE_KEY --recipient RECIPIENT --output HOME/new.age"},
	{label: "backup, two passphrases", args: "backup --only ONE_KEY", steps: []menuStep{{wait: "Passphrase: ", input: "made up\r"}, {wait: "again: ", input: "other\r"}}},
	{label: "backup, cancelled", args: "backup --only ONE_KEY", steps: []menuStep{{wait: "Passphrase: ", input: "made\x03"}}},
	{label: "load", args: "load HOME/keys.age --identity HOME/identity --only NEW_KEY,NO_KEY", raw: "export "},
	{label: "load, no file", args: "load HOME/none.age"},
	{label: "restore, dry run", args: "restore HOME/keys.age --identity HOME/identity --dry-run --keep ONE_KEY,TWO_KEY"},
	{label: "restore, unsettled", args: "restore HOME/keys.age --identity HOME/identity --dry-run"},
	{label: "restore, choices", args: "restore HOME/keys.age --identity HOME/identity", steps: []menuStep{{wait: "q Cancel\r\n  ONE_KEY   ", input: "x"}, {wait: "", input: "o"}, {wait: "the backup's\r\n  TWO_KEY   ", input: "k"}, {wait: "[y/N] ", input: "y"}}},
	{label: "restore, quit", args: "restore HOME/keys.age --identity HOME/identity", steps: []menuStep{{wait: "q Cancel\r\n  ONE_KEY   ", input: "q"}}},
	{label: "restore, no", args: "restore HOME/keys.age --identity HOME/identity --overwrite", steps: []menuStep{{wait: "[y/N] ", input: "n\r"}}},
	{label: "migrate, all of it", args: "migrate", steps: []menuStep{{wait: "to show 1 variable", input: arrowDown + "s\r"}, {wait: "[y/N] ", input: "y"}, {wait: "lines?", input: ""}, {wait: "[y/N] ", input: "y"}}},
	{label: "migrate, no removal", args: "migrate", steps: []menuStep{{wait: "to show 1 variable", input: "\r"}, {wait: "[y/N] ", input: "y"}, {wait: "lines?", input: ""}, {wait: "[y/N] ", input: "n"}}},
	{label: "migrate, quit", args: "migrate", steps: []menuStep{{wait: "to show 1 variable", input: "q"}}},
	{label: "migrate, no keys", args: "migrate", zshrc: "export EDITOR=vim\n", steps: []menuStep{{wait: "Q Quit", input: "q"}}},
	{label: "migrate, a path with spaces", args: "migrate", zshrc: "source \"$HOME/my own settings/private and secret keys for work and home.zsh\"\n", secrets: "export ONE_KEY=synthetic-one\n",
		steps: []menuStep{{wait: "Enter Next", input: "\r"}, {wait: "[y/N] ", input: "y"}, {wait: "lines?", input: ""}, {wait: "[y/N] ", input: "y"}},
		setup: func(f screenFixture) { os.Chmod(filepath.Join(f.home, "my own settings"), 0o500) },
		whole: "~/my own settings/private and secret keys for work and home.zsh"},
	{label: "migrate, nothing to undo", args: "migrate --undo"},
	{label: "scan, all of it", args: "scan HOME/Dev", setup: putProjects, steps: []menuStep{{wait: "Press A to show", input: "s" + arrowDown + " \r"}, {wait: "[y/N] ", input: "y"}}},
	{label: "scan, no", args: "scan HOME/Dev", setup: putProjects, steps: []menuStep{{wait: "Press A to show", input: "\r"}, {wait: "[y/N] ", input: "n"}}},
	{label: "scan, every key", args: "scan HOME/Dev", setup: putProjects, steps: []menuStep{{wait: "Press A to show", input: "a"}, {wait: "[ ] SOLO_KEY", input: "q"}}},
	{label: "scan, nothing there", args: "scan HOME", steps: nil},
	{label: "scan, no folder", args: "scan HOME/nowhere"},
	{label: "scan, only saved keys", args: "scan HOME/Dev", setup: func(f screenFixture) { f.project("a", "ONE_KEY=synthetic-saved\n") }},
	{label: "set", args: "set NEW_KEY", steps: []menuStep{{wait: atMenu, input: "a paste"}, {wait: "First choose", input: "\r"}, {wait: atValue, input: strings.Repeat("ky-synthetic", 6) + "\r"}, {wait: "Enter saves.", input: "\r"}}},
	{label: "set, replaced", args: "set ONE_KEY", steps: []menuStep{{wait: atValue, input: "ky-synthetic\r"}, {wait: "Enter saves.", input: "\r"}}},
	{label: "set, cancelled", args: "set NEW_KEY", steps: []menuStep{{wait: atMenu, input: "\r"}, {wait: atValue, input: "ky-\x03"}}},
	// These open no window here, because the terminal they ask for does not exist. The page a window
	// opens on has its own tests.
	{label: "ask, no window", args: "ask NEW_KEY"},
	{label: "peek, no window", args: "peek ONE_KEY"},
}

// putProjects makes projects with something for every part of scan's page.
func putProjects(f screenFixture) {
	f.project("app", "NEW_KEY=synthetic-new-1\nONE_KEY=synthetic-other\nOLD=synthetic-saved\nTIED_KEY=synthetic-tied-1\nSOLO_KEY=synthetic-solo\n")
	f.project("a name/with spaces", "ALT=synthetic-new-1\nTIED_KEY=synthetic-tied-1\nODD_KEY=`synthetic-odd`\n")
	f.project("shop", "NEW_KEY=synthetic-new-1\nTIED_KEY=synthetic-tied-2\n"+veryLongName+"=synthetic-long-1\n")
	f.project("tools", "TIED_KEY=synthetic-tied-2\n"+veryLongName+"=synthetic-long-1\n")
}

func (f screenFixture) project(name, env string) {
	f.t.Helper()
	if err := os.MkdirAll(filepath.Join(f.home, "Dev", name), 0o755); err != nil {
		f.t.Fatal(err)
	}
	f.write(filepath.Join("Dev", name, ".env"), env)
}

const veryLongName = "A_KEY_WITH_A_NAME_THAT_IS_FAR_TOO_LONG_FOR_A_NARROW_WINDOW"

func TestEveryScreenFollowsThePage(t *testing.T) {
	for _, name := range commandNames[:len(commandNames)-1] { // help keeps its own layout
		if !slices.ContainsFunc(screens, func(s screenRun) bool { return strings.HasPrefix(s.args+" ", name+" ") }) {
			t.Errorf("no screen of %q is held to the page's rules", name)
		}
	}
	for _, screen := range screens {
		for _, width := range []int{80, 44} {
			t.Run(fmt.Sprintf("%s at %d", screen.label, width), func(t *testing.T) {
				t.Parallel()
				f := newScreenFixture(t, strings.HasPrefix(screen.args, "migrate"))
				if screen.zshrc != "" {
					f.write(".zshrc", screen.zshrc)
				}
				if screen.secrets != "" {
					folder := filepath.Join(f.home, "my own settings")
					if err := os.Mkdir(folder, 0o755); err != nil {
						t.Fatal(err)
					}
					f.write("my own settings/private and secret keys for work and home.zsh", screen.secrets)
					t.Cleanup(func() { os.Chmod(folder, 0o755) })
				}
				if screen.setup != nil {
					screen.setup(f)
				}
				args := strings.NewReplacer("HOME", f.home, "RECIPIENT", f.recipient).Replace(screen.args)
				env := []string{"ENVCTL_TERMINAL=none", "ENVCTL_TEST_MIGRATE_COLUMNS=" + strconv.Itoa(width)}
				if screen.early {
					env = append(env, "ENVCTL_TEST_MIGRATE_DELAY=300ms")
				}
				shown, code := f.run(args, env, screen.steps...)
				// The terminal breaks a name or a path wider than itself. What envctl does around it is checked here.
				shown = strings.ReplaceAll(shown, veryLongName, "LONG_NAME")
				if screen.whole != "" && width < render.Width(screen.whole) {
					shown = strings.ReplaceAll(shown, screen.whole, "~/A PATH")
				}
				shown = settle(shown, width)
				if screen.early {
					_, page, _ := strings.Cut(shown, "✦")
					shown = "✦" + page
				}
				if screen.raw != "" {
					page, _, found := strings.Cut(shown, "\n\n"+screen.raw)
					if !found {
						t.Fatalf("the page does not end with one blank line before what follows it:\n%s", shown)
					}
					shown = page + "\n"
				}
				if screen.repeats {
					_, report, found := strings.Cut(shown, "\n\n  Check envctl's health\n")
					if !found {
						t.Fatalf("doctor's own page is missing:\n%s", shown)
					}
					shown = "✦ ENVCTL\n  Check envctl's health\n" + report
				}
				wantLayout(t, fmt.Sprintf("exit %d", code), shown, width)
				if flat := strings.Join(strings.Fields(shown), " "); screen.whole != "" && width == 80 && (strings.Count(shown, screen.whole) < 2 || strings.Count(flat, screen.whole) != strings.Count(shown, screen.whole)) {
					t.Errorf("a line breaks inside %q:\n%s", screen.whole, shown)
				}
				if strings.Contains(shown, "synthetic") {
					t.Error("the screen shows a value")
				}
			})
		}
	}
}

type screenFixture struct {
	*migrateFixture
	recipient string
}

func (f screenFixture) save(name string) {
	f.t.Helper()
	if err := f.store.Set(name, "synthetic-saved"); err != nil {
		f.t.Fatal(err)
	}
}

// newScreenFixture has a key of each scope, a listed key that the Keychain lost, and a backup in which
// one key is new and two differ.
func newScreenFixture(t *testing.T, empty bool) screenFixture {
	t.Helper()
	f := newMigrateFixture(t, map[string]string{".zshrc": twoKeys})
	identity, err := age.GenerateX25519Identity()
	if err != nil {
		t.Fatal(err)
	}
	if empty {
		return screenFixture{f, identity.Recipient().String()}
	}
	for name, policy := range map[string]store.Policy{"ONE_KEY": store.Export, "TWO_KEY": store.Hidden} {
		if _, err := f.store.SetWithPolicy(name, "synthetic-saved", policy); err != nil {
			t.Fatal(err)
		}
	}
	index := "envctl-index v1\nLOST_KEY export\nONE_KEY export\nTWO_KEY hidden\n"
	if err := os.WriteFile(f.store.NamesPath(), []byte(index), 0o600); err != nil {
		t.Fatal(err)
	}
	stamp := archiveStamp([]archiveRecord{{name: "ONE_KEY", policy: store.Export}}, time.Now())
	if err := os.WriteFile(filepath.Join(f.store.Dir, "backup-stamp"), stamp, 0o600); err != nil {
		t.Fatal(err)
	}
	plaintext, err := encodeArchive([]archiveRecord{
		{name: "NEW_KEY", policy: store.Export, value: "synthetic-loaded"},
		{name: "ONE_KEY", policy: store.Hidden, value: "synthetic-other"},
		{name: "TWO_KEY", policy: store.Export, value: "synthetic-saved"},
	}, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	ciphertext, err := archive.Encrypt(plaintext, identity.Recipient())
	if err != nil {
		t.Fatal(err)
	}
	f.write("keys.age", string(ciphertext))
	f.write("identity", identity.String()+"\n")
	return screenFixture{f, identity.Recipient().String()}
}

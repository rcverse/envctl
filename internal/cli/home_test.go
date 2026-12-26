package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/rcverse/envctl/internal/store"
)

func commandsOf(steps []homeStep) string {
	var out []string
	for _, step := range steps {
		out = append(out, strings.TrimPrefix(step.command, "envctl "))
	}
	return strings.Join(out, " | ")
}

func TestAttentionAndNextSteps(t *testing.T) {
	index := map[string]store.Policy{"A_KEY": store.Export}
	optional := doctorFinding{section: doctorSetup, kind: "warn", summary: "hook", next: commandStep("See how to load Shell keys", "doctor")}
	path := doctorFinding{section: doctorSetup, kind: "FAIL", summary: "path"}
	lost := doctorFinding{section: doctorCredentials, kind: "FAIL", summary: "lost", next: commandStep("Type A_KEY in again", "set", "A_KEY")}
	stale := doctorFinding{section: doctorBackup, kind: "warn", summary: "stale", next: commandStep("Make a new backup", "backup")}
	fine := doctorFinding{section: doctorSetup, kind: "ok", summary: "fine"}
	const everyday = "set NAME | run --only NAME -- COMMAND | list"
	for _, tc := range []struct {
		label        string
		index        map[string]store.Policy
		findings     []doctorFinding
		shown, steps string
	}{
		{"all well", index, []doctorFinding{fine}, "", everyday + " | backup | --help"},
		{"a failure stands before a warning", index, []doctorFinding{fine, optional, stale, lost}, "lost stale hook", "set A_KEY | backup | doctor | " + everyday + " | --help"},
		{"two for doctor", index, []doctorFinding{path, optional}, "path hook", "doctor | " + everyday + " | backup | --help"},
		{"four", index, []doctorFinding{lost, path, optional, stale}, "lost path stale hook", "set A_KEY | doctor | backup | " + everyday + " | --help"},
		{"no keys", map[string]store.Policy{}, []doctorFinding{stale}, "", "set NAME | migrate | restore FILE | --help"},
		{"no list", nil, []doctorFinding{path, stale}, "path", "doctor | set NAME | migrate | restore FILE | --help"},
	} {
		alerts := attention(doctorReport{index: tc.index, findings: tc.findings})
		var shown []string
		for _, alert := range alerts {
			shown = append(shown, alert.summary)
		}
		if got := strings.Join(shown, " "); got != tc.shown {
			t.Errorf("%s: shows %q, want %q", tc.label, got, tc.shown)
		}
		if got := commandsOf(nextSteps(alerts, len(tc.index) > 0)); got != tc.steps {
			t.Errorf("%s: next is\n%s\nwant\n%s", tc.label, got, tc.steps)
		}
	}
	if steps := nextSteps([]doctorFinding{path, optional}, true); steps[0].text != "See how to repair these" {
		t.Errorf("two problems share the step %q", steps[0].text)
	}
	if steps := nextSteps([]doctorFinding{optional}, true); steps[0].text != "See how to load Shell keys" {
		t.Errorf("one problem has the step %q", steps[0].text)
	}
}

func TestDayAndTypedPath(t *testing.T) {
	now := time.Date(2027, 1, 2, 12, 0, 0, 0, time.Local)
	for date, want := range map[time.Time]string{now: "2 January", now.AddDate(0, 0, -5): "28 December 2026"} {
		if got := day(date, now); got != want {
			t.Errorf("day = %q, want %q", got, want)
		}
	}
	t.Setenv("HOME", "/tmp/made-up")
	for typed, want := range map[string]string{
		`/tmp/my\ keys\ \(1\).age`: "/tmp/my keys (1).age", `'/tmp/my keys.age'`: "/tmp/my keys.age", `"/tmp/a'b.age"`: "/tmp/a'b.age",
		"~/Documents/a.age": "/tmp/made-up/Documents/a.age", "~other/a.age": "~other/a.age", "/tmp/a~b.age": "/tmp/a~b.age", "keys.age": "keys.age", `/tmp/été.age`: "/tmp/été.age",
	} {
		if got := typedPath(typed); got != want {
			t.Errorf("typedPath(%s) = %q, want %q", typed, got, want)
		}
	}
}

// healthy is a fixture in which doctor finds nothing wrong, after a backup on 23 December 2025.
func healthy(t *testing.T) screenFixture {
	t.Helper()
	f := newScreenFixture(t, false)
	f.save("LOST_KEY")
	f.write(".zshrc", "eval \"$(envctl export)\"\n")
	path := filepath.Join(filepath.Dir(f.store.SecurityBin), "envctl")
	if err := os.WriteFile(path, []byte("#!/bin/sh\necho envctl "+envctlVersion+"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	f.backedUp("LOST_KEY", "ONE_KEY", "TWO_KEY")
	return f
}

func (f screenFixture) backedUp(names ...string) {
	f.t.Helper()
	index, err := f.store.ReadIndex()
	if err != nil {
		f.t.Fatal(err)
	}
	var records []archiveRecord
	for _, name := range names {
		records = append(records, archiveRecord{name: name, policy: index[name]})
	}
	os.Remove(filepath.Join(f.store.Dir, "value-changes"))
	stamp := archiveStamp(records, time.Date(2025, 12, 23, 12, 0, 0, 0, time.UTC))
	if err := os.WriteFile(filepath.Join(f.store.Dir, "backup-stamp"), stamp, 0o600); err != nil {
		f.t.Fatal(err)
	}
}

const lastRow = "envctl --help\r\n"

func press(keys string) menuStep { return menuStep{wait: lastRow, input: keys} }

func TestHomePages(t *testing.T) {
	for _, tc := range []struct {
		label    string
		fixture  func(*testing.T) screenFixture
		has, not []string
	}{
		{"all well", healthy, []string{"✦ ENVCTL\n  3 keys saved on this Mac\n\n  ✓ Nothing needs your attention. Your last backup is from 23 December 2025 and\n    covers every key.\n\n→ Next   ↑↓"}, []string{"⚠", "✗", "envctl doctor"}},
		{"nothing saved", func(t *testing.T) screenFixture {
			f := healthy(t)
			os.WriteFile(f.store.NamesPath(), []byte("envctl-index v1\n"), 0o600)
			os.RemoveAll(f.keychain)
			return f
		}, []string{"No keys saved yet\n\n  A key is a password", "> Save your first key        envctl set NAME", "envctl migrate", "envctl restore FILE"}, []string{"⚠", "✗", "✓", "envctl backup"}},
		{"a damaged list", func(t *testing.T) screenFixture {
			f := healthy(t)
			os.WriteFile(f.store.NamesPath(), []byte("envctl-index v1\nnot a name export\n"), 0o600)
			return f
		}, []string{"  Your keys on this Mac\n\n  ✗ The file with envctl's list is damaged.", "envctl doctor"}, []string{"✓", "No keys saved"}},
		{"a Keychain that does not open", func(t *testing.T) screenFixture {
			f := healthy(t)
			os.WriteFile(f.store.SecurityBin, []byte("#!/bin/sh\nexit 51\n"), 0o755)
			return f
		}, []string{"3 keys saved", "✗ Your Keychain could not be opened."}, []string{"✓"}},
		{"checks that cannot run", func(t *testing.T) screenFixture {
			f := healthy(t)
			os.Remove(filepath.Join(f.home, ".zshrc"))
			os.Mkdir(filepath.Join(f.home, ".zshrc"), 0o755)
			return f
		}, []string{"3 keys saved", "⚠ Some checks could not run, so there may be more."}, []string{"✓"}},
	} {
		t.Run(tc.label, func(t *testing.T) {
			t.Parallel()
			f := tc.fixture(t)
			screen, code := f.run("", []string{"ENVCTL_TEST_MIGRATE_COLUMNS=80"}, press("q"))
			first, _, _ := strings.Cut(screen, "\x1b[")
			if code != exitOK {
				t.Errorf("exit %d", code)
			}
			for _, want := range tc.has {
				if !strings.Contains(first, want) {
					t.Errorf("no %q in\n%s", want, first)
				}
			}
			for _, not := range tc.not {
				if strings.Contains(first, not) {
					t.Errorf("%q in\n%s", not, first)
				}
			}
			wantLayout(t, tc.label, settle(screen, 80), 80)
		})
	}
}

func TestHomeRunsTheChosenStep(t *testing.T) {
	down := func(n int) string { return strings.Repeat(arrowDown, n) + "\r" }
	for _, tc := range []struct {
		label string
		steps []menuStep
		code  int
		has   []string
	}{
		{"list", []menuStep{press(down(2))}, exitOK, []string{"\n  3 saved keys\n", "◆ Shell\n  LOST_KEY\n  ONE_KEY\n"}},
		{"up from the first row", []menuStep{press(arrowUp + "\r")}, exitOK, []string{"envctl COMMAND [flags]"}},
		{"backup", []menuStep{press(down(3)), {wait: "Passphrase: ", input: "made up\r"}, {wait: "again: ", input: "made up\r"}}, exitOK, []string{"Nobody can\n  open the backup without it.\n\n  Make an encrypted backup\n\n  ✎ Passphrase:", "✓ Saved an encrypted backup of all 3 keys."}},
		{"backup, two passphrases", []menuStep{press(down(3)), {wait: "Passphrase: ", input: "made up\r"}, {wait: "again: ", input: "other\r"}}, exitUsage, []string{"✗ "}},
		{"a program", []menuStep{press(down(1)), {wait: "  TWO_KEY\r\n", input: down(1)}}, exitOK, []string{"• This starts a program with ONE_KEY.", "\n    envctl run --only ONE_KEY -- COMMAND\n"}},
		{"back from the keys", []menuStep{press(down(1)), {wait: "  TWO_KEY\r\n", input: "q"}, press("q")}, exitOK, nil},
		{"set, with no window", []menuStep{press("\r"), {wait: "Name: ", input: "a-pasted-synthetic-key\r"}, {wait: "Name: ", input: "NEW_KEY\r"}}, exitSystem, []string{"⚠ A key's name holds letters, digits and _"}},
		{"back from the name", []menuStep{press("\r"), {wait: "Name: ", input: "\r"}, press("q")}, exitOK, nil},
	} {
		t.Run(tc.label, func(t *testing.T) {
			t.Parallel()
			f := healthy(t)
			screen, code := f.run("", []string{"ENVCTL_TERMINAL=none", "ENVCTL_TEST_MIGRATE_COLUMNS=80"}, tc.steps...)
			if code != tc.code && !(tc.code == exitSystem && code != exitOK) {
				t.Errorf("exit %d, want %d\n%s", code, tc.code, screen)
			}
			for _, want := range tc.has {
				if !strings.Contains(screen, want) {
					t.Errorf("no %q in\n%s", want, screen)
				}
			}
			if strings.Count(screen, "a-pasted") > 1 {
				t.Errorf("a pasted key is repeated:\n%s", screen)
			}
			if strings.Count(screen, "✦ ENVCTL") != 1 {
				t.Errorf("more than one title in\n%s", screen)
			}
		})
	}
}

func TestHomeRestoresFromAFile(t *testing.T) {
	f := healthy(t)
	os.WriteFile(f.store.NamesPath(), []byte("envctl-index v1\n"), 0o600)
	os.RemoveAll(f.keychain)
	os.Rename(filepath.Join(f.home, "keys.age"), filepath.Join(f.home, "my keys.age"))
	screen, code := f.run("", nil, press(strings.Repeat(arrowDown, 2)+"\r"),
		menuStep{wait: "Backup file: ", input: "/no/such/file\r"}, menuStep{wait: "Backup file: ", input: f.home + "/my\\ keys.age \r"}, menuStep{wait: "Passphrase: ", input: "wrong\r"})
	if code != exitUsage || !strings.Contains(screen, "⚠ There is no file at that path.") || !strings.Contains(screen, "✗ ") {
		t.Errorf("exit %d\n%s", code, screen)
	}
}

// However the menu ends, the shell gets its terminal back as it was.
func TestHomeLeavesTheTerminalAsItWas(t *testing.T) {
	for label, end := range map[string]menuStep{
		"q": press("q"), "Escape": press("\x1b"), "Ctrl-C": press("\x03"), "time": press(""),
		"a signal": {wait: lastRow, before: func() {}},
	} {
		t.Run(label, func(t *testing.T) {
			t.Parallel()
			f := healthy(t)
			pid := filepath.Join(f.home, "pid")
			if label == "a signal" {
				end.before = func() {
					raw, _ := os.ReadFile(pid)
					if n, err := strconv.Atoi(string(raw)); err != nil || syscall.Kill(n, syscall.SIGTERM) != nil {
						t.Error("no signal sent")
					}
				}
			}
			cmd := ptyCommand(t.Context(), "/bin/zsh", "-fc", `$ENVCTL; print -r -- "exit $?"; stty -a | grep -oE -- "-?(icanon|echo) " | sort -u | tr -d "\n"; print "[ready]"`)
			cmd.Env = append(f.env, "ENVCTL="+os.Args[0], "ENVCTL_TEST_MIGRATE_ARGS=", "ENVCTL_TEST_MIGRATE_PID="+pid, "ENVCTL_TEST_MIGRATE_TIMEOUT="+map[bool]string{true: "300ms", false: "20s"}[label == "time"])
			screen, _ := driveMenu(t, cmd, end)
			if !strings.Contains(screen, "exit 0\necho icanon [ready]") {
				t.Errorf("after the menu: %q", screen[max(0, len(screen)-200):])
			}
			if after := screen[strings.LastIndex(screen, "→ Next"):]; !strings.HasPrefix(after, "→ Next\n    ") || strings.Contains(after, ">") {
				t.Errorf("the page still offers a choice:\n%s", after)
			}
		})
	}
}

// Moving the cursor up works only for lines that are still on the screen.
func TestHomeMenusFitTheWindow(t *testing.T) {
	f := newScreenFixture(t, false)
	for i := range 30 {
		f.save(fmt.Sprintf("SOME_KEY_%02d", i))
	}
	screen, _ := f.run("", []string{"ENVCTL_TEST_MIGRATE_COLUMNS=44", "ENVCTL_TEST_MIGRATE_ROWS=12"},
		menuStep{wait: "envctl set LOST_KEY\r\n", input: strings.Repeat(arrowDown, 4) + "\r"}, menuStep{wait: "Q Back\r\n", input: strings.Repeat(arrowDown, 25) + "\r"})
	ups := regexp.MustCompile(`\x1b\[(\d+)A`).FindAllStringSubmatch(screen, -1)
	if len(ups) < 25 {
		t.Fatalf("the menus moved %d times:\n%s", len(ups), screen)
	}
	for _, up := range ups {
		if lines, _ := strconv.Atoi(up[1]); lines > 11 {
			t.Fatalf("a menu of %d lines in a window of 12", lines)
		}
	}
	if !strings.Contains(screen, "of 33)") || !strings.Contains(screen, "This starts a program with SOME_KEY_23.") {
		t.Errorf("the chosen key is not the marked one:\n%s", screen[max(0, len(screen)-900):])
	}
}

func TestHomeWithoutAMenu(t *testing.T) {
	f := healthy(t)
	for _, args := range []string{"--no-interaction", "--no-interaction --tui"} {
		screen, code := f.run(args, []string{"ENVCTL_TEST_MIGRATE_COLUMNS=80"})
		if code != exitOK || !strings.Contains(screen, "→ Next\n  Save or replace a key    envctl set NAME\n") {
			t.Errorf("%s: exit %d\n%s", args, code, screen)
		}
	}
	supported := homeSupported
	defer func() { homeSupported = supported }()
	t.Setenv("ENVCTL_TUI", "always")
	t.Setenv("NO_COLOR", "1")
	t.Setenv("HOME", f.home)
	t.Setenv("PATH", filepath.Dir(f.store.SecurityBin)+":/usr/bin:/bin")
	homeSupported = true
	if code, stdout, stderr := runStoreCapture(f.store); code != exitOK || stderr != "" || !strings.HasPrefix(stdout, "✦ ENVCTL\n  3 keys saved on this Mac\n") || strings.Contains(stdout, "Choose") {
		t.Errorf("into a pipe: exit %d, stderr %q\n%s", code, stderr, stdout)
	}
	homeSupported = false
	if _, stdout, _ := runStoreCapture(f.store); !strings.HasPrefix(stdout, "✦ ENVCTL / HELP\n") {
		t.Errorf("away from a Mac:\n%s", stdout)
	}
}

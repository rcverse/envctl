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

	"github.com/rcverse/envctl/internal/archive"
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
	lost := doctorFinding{section: doctorCredentials, kind: "FAIL", summary: "lost", next: commandStep("Type A_KEY again", "set", "A_KEY")}
	stale := doctorFinding{section: doctorBackup, kind: "warn", summary: "stale", next: commandStep("Make a new backup", "backup")}
	fine := doctorFinding{section: doctorSetup, kind: "ok", summary: "fine"}
	const everyday = "set NAME | run --only NAME -- COMMAND | list"
	for _, tc := range []struct {
		label        string
		index        map[string]store.Policy
		findings     []doctorFinding
		shown, steps string
		missing      []string
		closed       bool
	}{
		{"all well", index, []doctorFinding{fine}, "", everyday + " | backup | --help", nil, false},
		{"a failure stands before a warning", index, []doctorFinding{fine, optional, stale, lost}, "lost stale hook", "set A_KEY | backup | doctor | " + everyday + " | --help", nil, false},
		{"two for doctor", index, []doctorFinding{path, optional}, "path hook", "doctor | " + everyday + " | backup | --help", nil, false},
		{"four", index, []doctorFinding{lost, path, optional, stale}, "lost path stale hook", "set A_KEY | doctor | backup | " + everyday + " | --help", nil, false},
		{"no keys", map[string]store.Policy{}, []doctorFinding{stale}, "", "set NAME | migrate | scan FOLDER | restore FILE | --help", nil, false},
		{"no list", nil, []doctorFinding{path}, "path", "doctor | --help", nil, false},
		{"the only key is missing", index, []doctorFinding{lost, stale}, "lost stale", "set A_KEY | set NAME | list | --help", []string{"A_KEY"}, false},
		{"one of two is missing", map[string]store.Policy{"A_KEY": store.Export, "B_KEY": store.Export}, []doctorFinding{lost, stale}, "lost stale", "set A_KEY | " + everyday + " | --help", []string{"A_KEY"}, false},
		{"a closed Keychain", index, []doctorFinding{path}, "path", "doctor | list | --help", nil, true},
	} {
		alerts := attention(doctorReport{index: tc.index, findings: tc.findings})
		var shown []string
		for _, alert := range alerts {
			shown = append(shown, alert.summary)
		}
		if got := strings.Join(shown, " "); got != tc.shown {
			t.Errorf("%s: shows %q, want %q", tc.label, got, tc.shown)
		}
		if got := commandsOf(nextSteps(doctorReport{index: tc.index, missing: tc.missing, closed: tc.closed}, alerts)); got != tc.steps {
			t.Errorf("%s: next is\n%s\nwant\n%s", tc.label, got, tc.steps)
		}
	}
	if steps := nextSteps(doctorReport{index: index}, []doctorFinding{path, optional}); steps[0].text != "See how to repair these" {
		t.Errorf("two problems share the step %q", steps[0].text)
	}
	if steps := nextSteps(doctorReport{index: index}, []doctorFinding{optional}); steps[0].text != "See how to load Shell keys" {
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
		{"all well", healthy, []string{"✦ ENVCTL\n  3 keys saved on this Mac\n  ✓ Nothing needs your attention.\n    Your last backup is from 23 December 2025 and has every key in it. envctl\n    cannot see whether you still have the file.\n\n→ Next   ↑↓"}, []string{"⚠", "✗", "envctl doctor"}},
		{"nothing saved", func(t *testing.T) screenFixture {
			f := healthy(t)
			os.WriteFile(f.store.NamesPath(), []byte("envctl-index v1\n"), 0o600)
			os.RemoveAll(f.keychain)
			return f
		}, []string{"No keys saved yet\n  envctl keeps your API keys in your Mac's Keychain", "> Save your first key               envctl set NAME", "envctl migrate", "Find your keys in your projects   envctl scan FOLDER", "envctl restore FILE"}, []string{"⚠", "✗", "✓", "envctl backup"}},
		{"a damaged list", func(t *testing.T) screenFixture {
			f := healthy(t)
			os.WriteFile(f.store.NamesPath(), []byte("envctl-index v1\nnot a name export\n"), 0o600)
			return f
		}, []string{"  Your keys on this Mac\n  ✗ envctl's list of your keys' names is damaged, so envctl cannot use it.", "envctl cannot check your backup until", "envctl doctor"}, []string{"✓", "No keys saved", "envctl set"}},
		{"a Keychain that does not open", func(t *testing.T) screenFixture {
			f := healthy(t)
			os.WriteFile(f.store.SecurityBin, []byte("#!/bin/sh\nexit 51\n"), 0o755)
			return f
		}, []string{"3 keys saved", "✗ envctl could not open your Keychain."}, []string{"✓", "envctl set", "envctl backup"}},
		{"a missing key", func(t *testing.T) screenFixture { return newScreenFixture(t, false) }, []string{"✗ envctl knows the name LOST_KEY", "⚠ Your last backup does not match the keys you have now.\n    Before you can back up every key, save LOST_KEY again."}, []string{"envctl backup"}},
		{"two missing keys", func(t *testing.T) screenFixture {
			f := newScreenFixture(t, false)
			names, err := os.ReadFile(f.store.NamesPath())
			if err != nil {
				t.Fatal(err)
			}
			os.WriteFile(f.store.NamesPath(), append(names, "ZOO_KEY export\n"...), 0o600)
			return f
		}, []string{"✗ envctl knows the names LOST_KEY, ZOO_KEY, but their keys are missing"}, []string{"envctl backup"}},
		{"checks that cannot run", func(t *testing.T) screenFixture {
			f := healthy(t)
			os.Remove(filepath.Join(f.home, ".zshrc"))
			os.Mkdir(filepath.Join(f.home, ".zshrc"), 0o755)
			return f
		}, []string{"3 keys saved", "⚠ envctl could not finish its checks, so something else may need your"}, []string{"✓"}},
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
		{"list", []menuStep{press(down(2))}, exitOK, []string{"\n  3 saved keys\n", "◆ Shell   for terminals that load Shell keys\n  LOST_KEY\n  ONE_KEY\n"}},
		{"up from the first row", []menuStep{press(arrowUp + "\r")}, exitOK, []string{"envctl COMMAND [flags]"}},
		{"backup", []menuStep{press(down(3)), {wait: "Passphrase: ", input: "made up\r"}, {wait: "again: ", input: "made up\r"}}, exitOK, []string{"\n\n  Make an encrypted backup\n  Choose a passphrase that locks this backup, and keep it somewhere safe. Nobody\n  can open the backup without it, and envctl cannot recover it.\n  ✎ Passphrase:", "✓ Saved an encrypted backup of all 3 keys."}},
		{"backup, two passphrases", []menuStep{press(down(3)), {wait: "Passphrase: ", input: "made up\r"}, {wait: "again: ", input: "other\r"}}, exitUsage, []string{"✗ "}},
		{"a program", []menuStep{press(down(1)), {wait: "  TWO_KEY\r\n", input: down(1)}}, exitOK, []string{"• This starts a program with ONE_KEY.", "\n    envctl run --only ONE_KEY -- COMMAND\n"}},
		{"back from the keys", []menuStep{press(down(1)), {wait: "  TWO_KEY\r\n", input: "q"}, press("q")}, exitOK, nil},
		{"set, with no window", []menuStep{press("\r"), {wait: "Name: ", input: "NEW_KEY\r"}}, exitSystem, []string{"✎ Name: NEW_KEY\n"}},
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
			if strings.Count(screen, "✦ ENVCTL") != 1 {
				t.Errorf("more than one title in\n%s", screen)
			}
		})
	}
}

// A key pasted where the name goes never shows. A name does, typed or pasted.
func TestHomeNameField(t *testing.T) {
	refused, bad := "⚠ That looked like a key, so envctl did not show it.", "⚠ A key's name can have letters, digits and _"
	typed := func(text string) (steps []menuStep) {
		for _, char := range text {
			steps = append(steps, after(15*time.Millisecond, string(char)))
		}
		return steps
	}
	for _, tc := range []struct {
		label  string
		steps  []menuStep
		has    []string
		hidden string
	}{
		{"a pasted key", []menuStep{{wait: "Name: ", input: "a-synthetic-key-0123456789"}}, []string{refused}, "synthetic"},
		{"with a line break", []menuStep{{wait: "Name: ", input: "a-synthetic-key-0123456789\r"}}, []string{refused}, "synthetic"},
		{"one that could be a name", []menuStep{{wait: "Name: ", input: "ghp_synthetic0123456789\r"}}, []string{refused}, "ghp_"},
		{"in two parts", []menuStep{{wait: "Name: ", input: "ghp_synth"}, after(20*time.Millisecond, "etic0123456789\r")}, []string{refused}, "etic"},
		{"after the start of a name", []menuStep{{wait: "Name: ", input: "M"}, after(30*time.Millisecond, "Y-synthetic-key\r")}, []string{refused}, "synthetic"},
		{"a pasted name", []menuStep{{wait: "Name: ", input: "OPENAI_API_KEY"}, after(50*time.Millisecond, "\r")}, []string{"✎ Name: OPENAI_API_KEY\n"}, ""},
		{"a typed name", append([]menuStep{{wait: "Name: "}}, typed("my_quick_KEyy\x7f\r")...), []string{"✎ Name: my_quick_KEyy\b \b\n"}, ""},
		{"a typed space", append([]menuStep{{wait: "Name: "}}, typed("MY KEY")...), []string{bad}, ""},
	} {
		t.Run(tc.label, func(t *testing.T) {
			t.Parallel()
			f := healthy(t)
			steps := append([]menuStep{press("\r")}, tc.steps...)
			if strings.HasPrefix(tc.has[0], "⚠") {
				steps = append(steps, menuStep{wait: "Name: ", input: "\r"}, press("q"))
			}
			screen, _ := f.run("", []string{"ENVCTL_TERMINAL=none", "ENVCTL_TEST_MIGRATE_COLUMNS=80"}, steps...)
			for _, want := range tc.has {
				if !strings.Contains(screen, want) {
					t.Errorf("no %q in\n%q", want, screen)
				}
			}
			if tc.hidden != "" && strings.Contains(screen, tc.hidden) {
				t.Errorf("%q shows in\n%s", tc.hidden, screen)
			}
		})
	}
}

func TestHomeRestoreTakesTheFileAsItIs(t *testing.T) {
	f := healthy(t)
	plain, err := os.ReadFile(filepath.Join(f.home, "keys.age"))
	if err != nil {
		t.Fatal(err)
	}
	f.write("my'keys.age", string(plain))
	f.write("my keys.age", string(plain))
	os.WriteFile(f.store.NamesPath(), []byte("envctl-index v1\n"), 0o600)
	os.RemoveAll(f.keychain)
	for typed, path := range map[string]string{"my'keys.age": `'my'\''keys.age'`, `my\ keys.age`: `'my keys.age'`} {
		screen, code := f.run("", nil, press(strings.Repeat(arrowDown, 3)+"\r"), menuStep{wait: "Backup file: ", input: f.home + "/" + typed + "\r"})
		want := "envctl restore '" + f.home + "/" + strings.TrimPrefix(path, "'") + " --identity IDENTITY"
		if code != exitOK || !strings.Contains(screen, "This backup was locked with a key file") || !strings.Contains(screen, want) {
			t.Errorf("%s: exit %d, no %q in\n%s", typed, code, want, screen)
		}
	}
	// A backup with a passphrase goes on to the passphrase, whatever its name is.
	recipient, err := archive.PassphraseRecipient("made up")
	if err != nil {
		t.Fatal(err)
	}
	locked, err := archive.Encrypt([]byte("synthetic"), recipient)
	if err != nil {
		t.Fatal(err)
	}
	f.write("--help", string(locked))
	cmd := ptyCommand(limited(t), "/bin/zsh", "-fc", "cd "+f.home+"; $ENVCTL")
	cmd.Env = append(f.env, "ENVCTL="+os.Args[0], "ENVCTL_TEST_MIGRATE_ARGS=")
	screen, _ := driveMenu(t, cmd, press(strings.Repeat(arrowDown, 3)+"\r"), menuStep{wait: "Backup file: ", input: "--help\r"}, menuStep{wait: "Passphrase: ", input: "\x03"})
	if strings.Contains(screen, "Usage:") {
		t.Errorf("a file named --help opened the help:\n%s", screen)
	}
}

// What a person may copy is never cut short, and the menu still redraws in place.
func TestHomeShowsLongNamesWhole(t *testing.T) {
	f := newScreenFixture(t, false)
	index := "envctl-index v1\nONE_KEY export\n" + veryLongName + " export\n"
	if err := os.WriteFile(f.store.NamesPath(), []byte(index), 0o600); err != nil {
		t.Fatal(err)
	}
	screen, _ := f.run("", []string{"ENVCTL_TEST_MIGRATE_COLUMNS=44", "ENVCTL_TEST_MIGRATE_ROWS=24"}, press(strings.Repeat(arrowDown, 5)+"q"))
	if strings.Contains(screen, "…") || !strings.Contains(screen, "envctl set "+veryLongName+"\n") {
		t.Errorf("a name is cut:\n%s", screen)
	}
	if shown := settle(screen, 44); strings.Count(shown, "→ Next") != 1 || strings.Count(shown, "envctl --help") != 1 {
		t.Errorf("the menu left a part of itself behind:\n%s", shown)
	}
}

func TestHomeRestoresFromAFile(t *testing.T) {
	f := healthy(t)
	os.WriteFile(f.store.NamesPath(), []byte("envctl-index v1\n"), 0o600)
	os.RemoveAll(f.keychain)
	os.Rename(filepath.Join(f.home, "keys.age"), filepath.Join(f.home, "my keys.age"))
	screen, code := f.run("", nil, press(strings.Repeat(arrowDown, 3)+"\r"),
		menuStep{wait: "Backup file: ", input: "/no/such/file\r"}, menuStep{wait: "Backup file: ", input: f.home + "/my\\ keys.age \r"})
	if code != exitOK || !strings.Contains(screen, "⚠ There is no file at that path.") || !strings.Contains(screen, "--identity IDENTITY") {
		t.Errorf("exit %d\n%s", code, screen)
	}
}

func TestHomeScansAFolder(t *testing.T) {
	f := healthy(t)
	os.WriteFile(f.store.NamesPath(), []byte("envctl-index v1\n"), 0o600)
	os.RemoveAll(f.keychain)
	f.project("a", "NEW_KEY=synthetic-new-1\n")
	f.project("b", "NEW_KEY=synthetic-new-1\n")
	os.Rename(filepath.Join(f.home, "Dev"), filepath.Join(f.home, "my projects"))
	scan := press(strings.Repeat(arrowDown, 2) + "\r")
	screen, code := f.run("", []string{"ENVCTL_TEST_MIGRATE_COLUMNS=80"}, scan, menuStep{wait: "Folder: ", input: "/no/such/folder\r"}, menuStep{wait: "Folder: ", input: f.home + "/keys.age\r"},
		menuStep{wait: "Folder: ", input: f.home + "/my\\ projects \r"}, menuStep{wait: "envctl run --only NAME", input: "\r"}, menuStep{wait: "Save this key?", input: "y"})
	if code != exitOK || strings.Count(screen, "⚠ There is no folder at that path.") != 2 || !strings.Contains(screen, "\n\n  Find your own keys in your projects\n") || strings.Count(screen, "✦ ENVCTL") != 1 {
		t.Errorf("exit %d\n%s", code, screen)
	}
	f.wantSaved("NEW_KEY", "synthetic-new-1", store.Hidden)
	os.WriteFile(f.store.NamesPath(), []byte("envctl-index v1\n"), 0o600)
	os.RemoveAll(f.keychain)
	if screen, code := f.run("", nil, scan, menuStep{wait: "Folder: ", input: "\r"}, press("q")); code != exitOK || strings.Contains(screen, "Looking for") {
		t.Errorf("back from the folder: exit %d\n%s", code, screen)
	}
}

// However the menu ends, the shell gets its terminal back as it was.
func TestHomeLeavesTheTerminalAsItWas(t *testing.T) {
	for label, end := range map[string]menuStep{
		"quit": {wait: lastRow, before: func() {}}, "q": press("q"), "Escape": press("\x1b"), "Ctrl-C": press("\x03"), "time": press(""),
		"a signal": {wait: lastRow, before: func() {}},
	} {
		t.Run(label, func(t *testing.T) {
			t.Parallel()
			f := healthy(t)
			pid := filepath.Join(f.home, "pid")
			if number := map[string]syscall.Signal{"a signal": syscall.SIGTERM, "quit": syscall.SIGQUIT}[label]; number != 0 {
				end.before = func() {
					raw, _ := os.ReadFile(pid)
					if n, err := strconv.Atoi(string(raw)); err != nil || syscall.Kill(n, number) != nil {
						t.Error("no signal sent")
					}
				}
			}
			cmd := ptyCommand(limited(t), "/bin/zsh", "-fc", `$ENVCTL; print -r -- "exit $?"; stty -a | grep -oE -- "-?(icanon|echo) " | sort -u | tr -d "\n"; print "[ready]"`)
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
		menuStep{wait: "envctl set LOST_KEY\r\n", input: strings.Repeat(arrowDown, 3) + "\r"}, menuStep{wait: "Q Back\r\n", input: strings.Repeat(arrowDown, 25) + "\r"})
	ups := regexp.MustCompile(`\x1b\[(\d+)A`).FindAllStringSubmatch(screen, -1)
	if len(ups) < 25 {
		t.Fatalf("the menus moved %d times:\n%s", len(ups), screen)
	}
	for _, up := range ups {
		if lines, _ := strconv.Atoi(up[1]); lines > 11 {
			t.Fatalf("a menu of %d lines in a window of 12", lines)
		}
	}
	if !strings.Contains(screen, "of 32)") || !strings.Contains(screen, "This starts a program with SOME_KEY_24.") {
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

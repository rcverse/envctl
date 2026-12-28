package cli

import (
	"bufio"
	"bytes"
	"cmp"
	"context"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/rcverse/envctl/internal/store"
)

const (
	migrateHook = "\n# Load envctl's Shell keys.\neval \"$(envctl export)\"\n"
	arrowDown   = "\x1b[B"
	arrowUp     = "\x1b[A"
)

func movedNote(name string) string {
	return "# envctl moved " + name + " to your Keychain. To undo: envctl migrate --undo\n"
}

type menuStep struct {
	wait   string // text that must appear after the previous step
	before func()
	input  string
}

// driveMenu runs a command on a pseudo-terminal and types each step once its text has appeared.
func driveMenu(t *testing.T, cmd *exec.Cmd, steps ...menuStep) (screen string, code int) {
	t.Helper()
	input, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	output, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer input.Close()
	reader := bufio.NewReader(output)
	var captured bytes.Buffer
	from := 0
	for _, step := range steps {
		for !bytes.Contains(captured.Bytes()[from:], []byte(step.wait)) {
			one, err := reader.ReadByte()
			if err != nil {
				t.Fatalf("the screen did not reach %q: %v\n%s", step.wait, err, captured.String())
			}
			captured.WriteByte(one)
		}
		from = captured.Len()
		if strings.HasSuffix(step.wait, "[y/N] ") {
			time.Sleep(100 * time.Millisecond) // the question is on the screen just before envctl looks for an early answer
		}
		if step.before != nil {
			step.before()
		}
		io.WriteString(input, step.input)
	}
	rest, _ := io.ReadAll(reader)
	captured.Write(rest)
	cmd.Wait()
	return strings.ReplaceAll(captured.String(), "\r\n", "\n"), cmd.ProcessState.ExitCode()
}

// The test binary runs envctl itself when a test starts it on a pseudo-terminal. init comes before the
// acceptance build's TestMain, which would compile the program again.
func init() {
	if os.Getenv("ENVCTL_TEST_MIGRATE_HELPER") != "1" {
		return
	}
	migrateSupported, homeSupported = true, true
	if path := os.Getenv("ENVCTL_TEST_MIGRATE_PID"); path != "" {
		os.WriteFile(path, []byte(strconv.Itoa(os.Getpid())), 0o600)
	}
	migrateHome = func() (string, error) { return os.Getenv("ENVCTL_TEST_MIGRATE_HOME"), nil }
	migrateManaged = func(path string) bool { return filepath.Base(path) == os.Getenv("ENVCTL_TEST_MIGRATE_MANAGED") }
	if raw := os.Getenv("ENVCTL_TEST_MIGRATE_TIMEOUT"); raw != "" {
		migrateTimeout, _ = time.ParseDuration(raw)
		homeTimeout = migrateTimeout
	}
	if raw := os.Getenv("ENVCTL_TEST_MIGRATE_OPENED"); raw != "" {
		ago, _ := time.ParseDuration(raw)
		terminalOpened = func() (time.Time, bool) { return time.Now().Add(-ago), true }
	}
	if columns := os.Getenv("ENVCTL_TEST_MIGRATE_COLUMNS"); columns != "" {
		size := exec.Command("/bin/stty", "cols", columns, "rows", cmp.Or(os.Getenv("ENVCTL_TEST_MIGRATE_ROWS"), "60"))
		size.Stdin = os.Stdin
		size.Run()
	}
	if delay, err := time.ParseDuration(os.Getenv("ENVCTL_TEST_MIGRATE_DELAY")); err == nil {
		time.Sleep(delay) // so that what a test types comes before anything envctl shows
	}
	s := store.New(store.Config{Dir: os.Getenv("ENVCTL_DIR"), Service: "envctl-test"})
	s.SecurityBin = os.Getenv("ENVCTL_TEST_MIGRATE_SECURITY")
	os.Exit(runStore(s, strings.Fields(os.Getenv("ENVCTL_TEST_MIGRATE_ARGS")), os.Stdout, os.Stderr))
}

type migrateFixture struct {
	t        *testing.T
	home     string
	store    *store.Store
	keychain string
	env      []string
}

func newMigrateFixture(t *testing.T, files map[string]string) *migrateFixture {
	t.Helper()
	// The stand-in Keychain's folder is written into it, not passed by the environment, so that these
	// tests can run side by side.
	bin, keychain := t.TempDir(), t.TempDir()
	fake := strings.Replace(fakeSecurity, "dir=${FAKE_SECURITY_DIR:?FAKE_SECURITY_DIR not set}", "dir='"+keychain+"'", 1)
	for name, script := range map[string]string{"security": fake, "envctl": "#!/bin/sh\n"} {
		if err := os.WriteFile(filepath.Join(bin, name), []byte(script), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	s := store.New(store.Config{Dir: t.TempDir(), Service: "envctl-test"})
	s.SecurityBin = filepath.Join(bin, "security")
	f := &migrateFixture{t: t, home: t.TempDir(), store: s, keychain: filepath.Join(keychain, "envctl-test")}
	f.env = []string{
		"PATH=" + bin + ":/usr/bin:/bin", "HOME=" + f.home, "TERM=xterm", "NO_COLOR=1",
		"ENVCTL_TEST_MIGRATE_HELPER=1", "ENVCTL_TEST_MIGRATE_HOME=" + f.home, "ENVCTL_TEST_MIGRATE_SECURITY=" + s.SecurityBin, "ENVCTL_DIR=" + s.Dir,
		// The terminal has run the startup files, so it has their keys.
		"ONE_KEY=synthetic-one", "TWO_KEY=synthetic-two", "EDITOR=vim",
	}
	for name, content := range files {
		f.write(name, content)
	}
	return f
}

func (f *migrateFixture) write(name, content string) {
	f.t.Helper()
	if err := os.WriteFile(filepath.Join(f.home, name), []byte(content), 0o644); err != nil {
		f.t.Fatal(err)
	}
	f.age(name)
}

// age makes a file older than any terminal opened from here on.
func (f *migrateFixture) age(name string) {
	hourAgo := time.Now().Add(-time.Hour)
	os.Chtimes(filepath.Join(f.home, name), hourAgo, hourAgo)
}

func (f *migrateFixture) run(args string, env []string, steps ...menuStep) (string, int) {
	f.t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cmd := ptyCommand(ctx, os.Args[0])
	cmd.Env = append(append(f.env, "ENVCTL_TEST_MIGRATE_ARGS="+args), env...)
	screen, code := driveMenu(f.t, cmd, steps...)
	filepath.WalkDir(f.home, func(path string, _ fs.DirEntry, _ error) error {
		if strings.HasPrefix(filepath.Base(path), ".envctl-") {
			f.t.Errorf("working folder left behind: %s", path)
		}
		return nil
	})
	for _, value := range []string{"synthetic-one", "synthetic-two", "synthetic-old", "synthetic-new"} {
		if strings.Contains(screen, value) {
			f.t.Errorf("the screen shows the value %q", value)
		}
	}
	return screen, code
}

func (f *migrateFixture) wantFile(name, want string) {
	f.t.Helper()
	data, err := os.ReadFile(filepath.Join(f.home, name))
	if err != nil || string(data) != want {
		f.t.Errorf("%s is\n%s\nwant\n%s (%v)", name, data, want, err)
	}
}

func (f *migrateFixture) wantSaved(name, value string, policy store.Policy) {
	f.t.Helper()
	index, err := f.store.ReadIndex()
	if err != nil {
		f.t.Fatal(err)
	}
	got, err := f.store.Get(name)
	if value == "" {
		if _, listed := index[name]; err == nil || listed {
			f.t.Errorf("%s was saved", name)
		}
		return
	}
	if err != nil || got != value || index[name] != policy {
		f.t.Errorf("%s: value right %v, policy %q, error %v", name, got == value, index[name], err)
	}
}

// wantScreen looks for text on the screen. A text without a line's end may stand wrapped.
func wantScreen(t *testing.T, screen string, wants ...string) {
	t.Helper()
	flat := func(text string) string { return strings.Join(strings.Fields(text), " ") }
	for _, want := range wants {
		if !strings.Contains(screen, want) && (strings.Contains(want, "\n") || !strings.Contains(flat(screen), flat(want))) {
			t.Errorf("the screen lacks %q:\n%s", want, screen)
		}
	}
}

const twoKeys = "export ONE_KEY=synthetic-one\nexport EDITOR=vim\nexport TWO_KEY='synthetic-two' # work\n"

func TestMigrateMovesAndUndoes(t *testing.T) {
	t.Parallel()
	f := newMigrateFixture(t, map[string]string{".zshrc": twoKeys})
	screen, code := f.run("migrate", nil,
		menuStep{wait: "to show 1 variable", input: arrowDown + "s\r"},
		menuStep{wait: "Copy now?", before: func() { f.wantFile(".zshrc", twoKeys); f.wantSaved("ONE_KEY", "", "") }, input: "y"},
		menuStep{wait: "Remove these lines?", before: func() { f.wantFile(".zshrc", twoKeys) }, input: "y"},
	)
	if code != exitOK {
		t.Errorf("exit %d", code)
	}
	wantScreen(t, screen, "2 keys found", "  ONE_KEY   ◆ Shell\n  TWO_KEY   ◇ Command\n", "  ✓ ONE_KEY   copied and checked\n  ✓ TWO_KEY   copied and checked\n", "  TWO_KEY   ~/.zshrc, line 3\n",
		"  • This line goes at the end of ~/.zshrc, so new terminals load your Shell\n    keys:\n    eval \"$(envctl export)\"\n", "2 keys moved. The old lines are gone.", "\n\n→ Next\n", "    envctl run --only TWO_KEY -- COMMAND\n", "    envctl migrate --undo\n", "replace each one")
	moved := movedNote("ONE_KEY") + "export EDITOR=vim\n" + strings.TrimSuffix(movedNote("TWO_KEY"), "\n") + "  # work\n" + migrateHook
	f.wantFile(".zshrc", moved)
	f.wantSaved("ONE_KEY", "synthetic-one", store.Export)
	f.wantSaved("TWO_KEY", "synthetic-two", store.Hidden)

	f.age(".zshrc")
	screen, code = f.run("migrate", []string{"SHLVL=1"}, menuStep{wait: "◇ Look further   A Show   Q Quit\r\n  1 variable is probably not a key.", input: "q"})
	wantScreen(t, screen, "No keys to move", "1 moved key loads in this terminal.")
	if code != exitOK || strings.Contains(screen, "Cancelled") || strings.Contains(screen, "Space Tick") {
		t.Errorf("only checking: exit %d\n%s", code, screen)
	}

	screen, code = f.run("migrate --undo", nil,
		menuStep{wait: "[ ] TWO_KEY", input: " " + arrowDown + " \r"},
		menuStep{wait: "Write these keys back?", before: func() { f.wantFile(".zshrc", moved) }, input: "y"},
	)
	if code != exitOK {
		t.Errorf("undo: exit %d", code)
	}
	wantScreen(t, screen, "2 keys can go back", "as plain text", "✓ 2 keys put back.\n", "envctl scope ONE_KEY command")
	if strings.Contains(screen, "envctl scope TWO_KEY") {
		t.Error("undo warns about a Command key, which envctl does not load")
	}
	f.wantFile(".zshrc", strings.ReplaceAll(twoKeys, "=synthetic-one", "='synthetic-one'")+migrateHook)
	f.wantSaved("ONE_KEY", "synthetic-one", store.Export)
}

func TestMigrateSaysWhatDidNotHappen(t *testing.T) {
	t.Parallel()
	f := newMigrateFixture(t, map[string]string{".zshrc": "export EDITOR=vim\n"})
	screen, code := f.run("migrate --undo", nil)
	wantScreen(t, screen, "  • Nothing to put back. envctl has moved no keys out of these files.\n")
	if code != exitOK || strings.Contains(screen, "◇") {
		t.Errorf("undo with nothing to undo: exit %d\n%s", code, screen)
	}
	f = newMigrateFixture(t, map[string]string{".zshrc": movedNote("ONE_KEY")})
	if err := f.store.Set("ONE_KEY", "synthetic-one"); err != nil {
		t.Fatal(err)
	}
	for _, steps := range [][]menuStep{
		{{wait: "[ ] ONE_KEY", input: "q"}},
		{{wait: "[ ] ONE_KEY", input: " \r"}, {wait: "Write these keys back?", input: "n"}},
	} {
		screen, code = f.run("migrate --undo", nil, steps...)
		wantScreen(t, screen, "\n  • Cancelled. No file was changed.\n")
		if code != exitUsage || strings.Contains(screen, "copied") || strings.Count(screen, "ENVCTL") != 1 {
			t.Errorf("a stopped undo: exit %d\n%s", code, screen)
		}
	}
}

func TestMigrateStopsWithoutLoss(t *testing.T) {
	t.Parallel()
	for _, stop := range []struct{ name, key string }{{"no", "n"}, {"enter", "\r"}, {"PastedWord", "maybe\r"}, {"q", "q"}, {"control-c", "\x03"}, {"escape", "\x1b"}} {
		t.Run(stop.name, func(t *testing.T) {
			t.Parallel()
			f := newMigrateFixture(t, map[string]string{".zshrc": twoKeys})
			if stop.name != "no" && stop.name != "enter" && stop.name != "PastedWord" {
				screen, code := f.run("migrate", nil, menuStep{wait: "to show 1 variable", input: stop.key})
				wantScreen(t, screen, "• Cancelled. Nothing was copied and no file was changed.")
				if code != exitUsage {
					t.Errorf("at the list: exit %d", code)
				}
			}
			screen, code := f.run("migrate", nil, menuStep{wait: "to show 1 variable", input: "\r"}, menuStep{wait: "Copy now?", input: stop.key})
			wantScreen(t, screen, "• Cancelled. Nothing was copied and no file was changed.")
			f.wantSaved("ONE_KEY", "", "")
			if code != exitUsage {
				t.Errorf("before copying: exit %d", code)
			}
			screen, code = f.run("migrate", nil, menuStep{wait: "to show 1 variable", input: "\r"}, menuStep{wait: "Copy now?", input: "y"}, menuStep{wait: "Remove these lines?", input: stop.key})
			wantScreen(t, screen, "• Cancelled. Your files are unchanged. envctl also holds the 2 keys you copied.", "move the keys: envctl migrate", "replace each one")
			f.wantSaved("ONE_KEY", "synthetic-one", store.Export)
			f.wantFile(".zshrc", twoKeys)
			if code != exitOK || strings.Contains(screen, "moved. The old lines are gone") {
				t.Errorf("before removing: exit %d", code)
			}
			// Running again picks up where it stopped, with nothing left to copy.
			screen, code = f.run("migrate", nil, menuStep{wait: "to show 1 variable", input: "\r"}, menuStep{wait: "Remove these lines?", input: "y"})
			wantScreen(t, screen, "  ONE_KEY   ◆ Shell   is already saved\n", "2 keys moved")
			if code != exitOK || strings.Contains(screen, "Copy now?") {
				t.Errorf("second run: exit %d", code)
			}
		})
	}
	t.Run("time", func(t *testing.T) {
		t.Parallel()
		f := newMigrateFixture(t, map[string]string{".zshrc": twoKeys})
		screen, code := f.run("migrate", []string{"ENVCTL_TEST_MIGRATE_TIMEOUT=200ms"})
		wantScreen(t, screen, "✗ Time ran out. Nothing was copied")
		if code != exitUsage {
			t.Errorf("exit %d", code)
		}
	})
}

// One long press must not answer both questions.
func TestMigrateAsksTwiceOfAHeldKey(t *testing.T) {
	t.Parallel()
	f := newMigrateFixture(t, map[string]string{".zshrc": twoKeys})
	steps := []menuStep{{wait: "to show 1 variable", input: "\r"}, {wait: "Copy now?", input: "y"}, after(200*time.Millisecond, "y")}
	for range 20 {
		steps = append(steps, after(90*time.Millisecond, "y"))
	}
	screen, _ := f.run("migrate", nil, append(steps, menuStep{wait: "Remove these lines?", input: "n"})...)
	wantScreen(t, screen, "Your files are unchanged.")
	f.wantFile(".zshrc", twoKeys)
}

func TestMigrateKeepsADifferentSavedValue(t *testing.T) {
	t.Parallel()
	file := "export ONE_KEY=synthetic-new\n"
	f := newMigrateFixture(t, map[string]string{".zshrc": file})
	f.env = append(f.env, "ONE_KEY=synthetic-new")
	if _, err := f.store.SetWithPolicy("ONE_KEY", "synthetic-old", store.Hidden); err != nil {
		t.Fatal(err)
	}
	screen, _ := f.run("migrate", nil, menuStep{wait: "Press U to use this one", input: "s\r"})
	wantScreen(t, screen, "stays as envctl has it", "ONE_KEY is still in ~/.zshrc, line 1. envctl holds a different value.")
	f.wantSaved("ONE_KEY", "synthetic-old", store.Hidden)
	f.wantFile(".zshrc", file)

	screen, code := f.run("migrate", nil, menuStep{wait: "Press U to use this one", input: "u\r"}, menuStep{wait: "◇ Command   will replace envctl's value", input: ""},
		menuStep{wait: "Copy now?", input: "y"}, menuStep{wait: "Remove these lines?", input: "y"})
	f.wantSaved("ONE_KEY", "synthetic-new", store.Hidden)
	f.wantFile(".zshrc", movedNote("ONE_KEY"))
	if code != exitOK {
		t.Errorf("exit %d\n%s", code, screen)
	}
}

func TestMigrateFailuresKeepTheLines(t *testing.T) {
	t.Parallel()
	choose, copyKeys := menuStep{wait: "Enter Next", input: "\r"}, menuStep{wait: "Copy now?", input: "y"}
	one := map[string]string{".zshrc": "export ONE_KEY=synthetic-one\n"}

	t.Run("a Keychain that alters the value", func(t *testing.T) {
		t.Parallel()
		f := newMigrateFixture(t, one)
		screen, code := f.run("migrate", []string{"FAKE_SECURITY_MANGLE_ADD=1"}, choose, copyKeys)
		wantScreen(t, screen, "✗ ONE_KEY   not copied\n    envctl could not save ONE_KEY. Your Keychain is as it was before.\n", "ONE_KEY is still in ~/.zshrc, line 1. It was not copied.")
		f.wantFile(".zshrc", one[".zshrc"])
		f.wantSaved("ONE_KEY", "", "")
		if code != exitSystem {
			t.Errorf("exit %d", code)
		}
	})
	t.Run("a Keychain that refuses", func(t *testing.T) {
		t.Parallel()
		f := newMigrateFixture(t, one)
		_, code := f.run("migrate", []string{"FAKE_SECURITY_EXIT_ADD=1"}, choose, copyKeys)
		f.wantFile(".zshrc", one[".zshrc"])
		if code != exitSystem {
			t.Errorf("exit %d", code)
		}
	})
	t.Run("a value changed after copying", func(t *testing.T) {
		t.Parallel()
		f := newMigrateFixture(t, one)
		change := func() { os.WriteFile(filepath.Join(f.keychain, "ONE_KEY"), []byte("synthetic-new\n"), 0o600) }
		screen, code := f.run("migrate", nil, choose, copyKeys, menuStep{wait: "Remove these lines?", before: change, input: "y"})
		wantScreen(t, screen, "ONE_KEY is still in ~/.zshrc, line 1. Your Keychain does not hold its value now.")
		f.wantFile(".zshrc", one[".zshrc"])
		if code != exitSystem {
			t.Errorf("exit %d", code)
		}
	})
	t.Run("a file edited after reading", func(t *testing.T) {
		t.Parallel()
		f := newMigrateFixture(t, one)
		edited := one[".zshrc"] + "# my edit\n"
		screen, code := f.run("migrate", nil, choose, copyKeys, menuStep{wait: "Remove these lines?", before: func() { f.write(".zshrc", edited) }, input: "y"})
		wantScreen(t, screen, "envctl did not change ~/.zshrc: it changed while envctl was running")
		f.wantFile(".zshrc", edited)
		f.wantSaved("ONE_KEY", "synthetic-one", store.Export)
		if code != exitSystem {
			t.Errorf("exit %d", code)
		}
	})
	t.Run("a loading line that cannot be added", func(t *testing.T) {
		t.Parallel()
		f := newMigrateFixture(t, map[string]string{".zshrc": "source ~/.secrets\n", ".secrets": "export ONE_KEY=synthetic-one\nexport TWO_KEY=synthetic-two\n"})
		screen, code := f.run("migrate", nil, menuStep{wait: "Enter Next", input: arrowDown + "s\r"}, copyKeys,
			menuStep{wait: "Remove these lines?", before: func() { f.write(".zshrc", "source ~/.secrets\n# my edit\n") }, input: "y"})
		wantScreen(t, screen, "ONE_KEY is still in ~/.secrets, line 1. envctl could not add its loading line")
		f.wantFile(".secrets", "export ONE_KEY=synthetic-one\nexport TWO_KEY=synthetic-two\n")
		if code != exitSystem {
			t.Errorf("exit %d", code)
		}
	})
	t.Run("one of a key's two files", func(t *testing.T) {
		t.Parallel()
		f := newMigrateFixture(t, map[string]string{".zshrc": "source ~/.secrets\nexport ONE_KEY=synthetic-one\n", ".secrets": "export ONE_KEY=synthetic-one\n"})
		edited := "export ONE_KEY=synthetic-one\n# my edit\n"
		screen, code := f.run("migrate", nil, choose, copyKeys, menuStep{wait: "Remove these lines?", before: func() { f.write(".secrets", edited) }, input: "y"})
		wantScreen(t, screen, "ONE_KEY is still in ~/.secrets, line 1. envctl did not change ~/.secrets")
		f.wantFile(".secrets", edited)
		if code != exitSystem || strings.Contains(screen, "still in ~/.zshrc") {
			t.Errorf("exit %d", code)
		}
	})
	t.Run("a file chezmoi manages", func(t *testing.T) {
		t.Parallel()
		f := newMigrateFixture(t, one)
		screen, code := f.run("migrate", []string{"ENVCTL_TEST_MIGRATE_MANAGED=.zshrc"}, choose, copyKeys)
		wantScreen(t, screen, "ONE_KEY is still in ~/.zshrc, line 1. envctl does not change ~/.zshrc, because chezmoi manages this file.")
		f.wantFile(".zshrc", one[".zshrc"])
		f.wantSaved("ONE_KEY", "synthetic-one", store.Export)
		if code != exitOK || strings.Contains(screen, "Remove these lines?") {
			t.Errorf("exit %d", code)
		}
	})
}

func TestMigrateScreen(t *testing.T) {
	t.Parallel()
	var many strings.Builder
	for _, letter := range "ABCDEFGHIJKLMNOPQRSTUVWXYZ" {
		many.WriteString("export " + string(letter) + "_KEY=synthetic-one\n")
	}
	f := newMigrateFixture(t, map[string]string{".zshrc": many.String()})
	f.env = append(f.env, "ONE_KEY=")
	for _, letter := range "ABCDEFGHIJKLMNOPQRSTUVWXYZ" {
		f.env = append(f.env, string(letter)+"_KEY=synthetic-one")
	}
	screen, _ := f.run("migrate", nil, menuStep{wait: "Choose what to move (1 to ", input: arrowUp}, menuStep{wait: "to 26 of 26)", input: "q"})
	for _, drawing := range strings.Split(screen, "\x1b[J")[1:] {
		if lines := strings.Count(strings.Split(drawing, "Cancelled.")[0], "\n"); lines > 23 {
			t.Errorf("a drawing of %d lines does not fit 24", lines)
		}
	}

	f = newMigrateFixture(t, map[string]string{".zshrc": "export EDITOR=vim\n", ".zshenv": "export ONE_KEY=synthetic-one\n"})
	os.MkdirAll(f.keychain, 0o700)
	os.WriteFile(filepath.Join(f.keychain, "LOST_KEY"), []byte("synthetic-two\n"), 0o600)
	f.write(".zprofile", "export LOST_KEY=synthetic-two\n")
	f.env = append(f.env, "LOST_KEY=synthetic-two", "TWO_KEY=")
	screen, code := f.run("migrate", nil, menuStep{wait: "[ ] ONE_KEY", input: "a"}, menuStep{wait: "[ ] EDITOR", input: "\r"})
	wantScreen(t, screen, "If you move the key, they lose it.", "Run: envctl doctor", "You ticked no keys.")
	if code != exitUsage {
		t.Errorf("nothing ticked: exit %d", code)
	}
}

// A terminal that falls behind still gets every drawing whole.
func TestMigrateScreenOnASlowTerminal(t *testing.T) {
	t.Parallel()
	var file strings.Builder
	f := newMigrateFixture(t, nil)
	f.env = append(f.env, "ONE_KEY=", "TWO_KEY=")
	for i := range 12 {
		name := "SLOW" + strconv.Itoa(i) + "_KEY"
		file.WriteString("export " + name + "=synthetic-one\n")
		f.env = append(f.env, name+"=synthetic-one")
	}
	f.write(".zshrc", file.String())
	const presses = 150
	screen, _ := f.run("migrate", nil, menuStep{wait: "envctl run --only NAME", input: strings.Repeat(arrowDown, presses)},
		menuStep{before: func() { time.Sleep(time.Second) }}, menuStep{input: "q"})
	drawings := strings.Split(screen, "\x1b[J")[1:]
	if len(drawings) != presses {
		t.Errorf("%d drawings for %d presses", len(drawings), presses)
	}
	for i, drawing := range drawings {
		if rows := strings.Count(drawing, "_KEY"); rows != 12 || !strings.Contains(drawing, "envctl run --only NAME") {
			t.Fatalf("drawing %d has %d of 12 rows", i+1, rows)
		}
	}
}

func TestMigrateUndoSkipsWhatItCannotRestore(t *testing.T) {
	t.Parallel()
	before := movedNote("GONE_KEY") + movedNote("ONE_KEY") + "export ONE_KEY=synthetic-new\n"
	f := newMigrateFixture(t, map[string]string{".zshrc": before})
	if err := f.store.Set("ONE_KEY", "synthetic-one"); err != nil {
		t.Fatal(err)
	}
	screen, code := f.run("migrate --undo", nil)
	wantScreen(t, screen, "No keys can go back.", "envctl no longer holds this key.", "Another line may set it: ~/.zshrc, line 3.")
	f.wantFile(".zshrc", before)
	if code != exitOK {
		t.Errorf("exit %d", code)
	}
}

// refusedHere reports whether envctl said, plainly or on a screen, that a person has to do this in their own terminal.
func refusedHere(said string) bool {
	return strings.Contains(said, "is a screen for you to use in your own terminal") || strings.Contains(said, "so this command runs only in your own")
}

func TestMigrateRefusesAnyoneButAPerson(t *testing.T) {
	supported := migrateSupported
	defer func() { migrateSupported = supported }()
	migrateSupported = true
	f := newMigrateFixture(t, map[string]string{".zshrc": twoKeys})
	for _, args := range []string{"--no-tui migrate", "--no-interaction migrate", "--no-interaction --tui migrate --undo"} {
		screen, code := f.run(args, nil)
		if code != exitUsage || !refusedHere(screen) || strings.Contains(screen, "ONE_KEY") {
			t.Errorf("%s: exit %d, screen %q", args, code, screen)
		}
	}
	for _, args := range [][]string{{"migrate"}, {"--tui", "migrate"}, {"--tui", "migrate", "--undo"}} {
		code, stdout, stderr := runStoreCapture(f.store, args...)
		if code != exitUsage || stdout != "" || !refusedHere(stderr) {
			t.Errorf("%v in a pipe: exit %d, stdout %q, stderr %q", args, code, stdout, stderr)
		}
	}
	if code, _, stderr := runStoreCapture(f.store, "migrate", "~/.env"); code != exitUsage || !strings.Contains(stderr, "accepts only --undo") {
		t.Errorf("a path: exit %d, stderr %q", code, stderr)
	}
}

func TestChezmoiAnswers(t *testing.T) {
	bin := t.TempDir()
	t.Setenv("PATH", bin)
	if chezmoiManages("/x") {
		t.Error("without chezmoi, a file was called managed")
	}
	for answer, want := range map[string]bool{
		"echo /src; exit 0": true, "echo 'chezmoi: /x: not managed' >&2; exit 1": false,
		"echo 'chezmoi: /x: not in destination directory (/h)' >&2; exit 1": false, "echo 'chezmoi: invalid config' >&2; exit 1": true,
	} {
		os.WriteFile(filepath.Join(bin, "chezmoi"), []byte("#!/bin/sh\n"+answer+"\n"), 0o755)
		if got := chezmoiManages("/x"); got != want {
			t.Errorf("%q: managed %v, want %v", answer, got, want)
		}
	}
}

// While the list is on the screen, another envctl command may save a newer value or change a scope.
func TestMigrateNoticesOtherChanges(t *testing.T) {
	t.Parallel()
	file := "export ONE_KEY=synthetic-one\n"
	choose, copyKeys, remove := menuStep{wait: "Enter Next", input: "\r"}, menuStep{wait: "Copy now?", input: "y"}, menuStep{wait: "Remove these lines?", input: "y"}
	t.Run("a missing value is saved again", func(t *testing.T) {
		t.Parallel()
		f := newMigrateFixture(t, map[string]string{".zshrc": file})
		f.store.Set("ONE_KEY", "synthetic-old")
		os.Remove(filepath.Join(f.keychain, "ONE_KEY"))
		copyKeys := copyKeys
		copyKeys.before = func() { f.store.Set("ONE_KEY", "synthetic-new") }
		screen, code := f.run("migrate", nil, choose, copyKeys)
		wantScreen(t, screen, "✗ ONE_KEY   not copied\n    Something changed ONE_KEY in your Keychain while envctl was running, so")
		f.wantSaved("ONE_KEY", "synthetic-new", store.Export)
		f.wantFile(".zshrc", file)
		if code != exitSystem {
			t.Errorf("exit %d", code)
		}
	})
	t.Run("a different value is replaced again", func(t *testing.T) {
		t.Parallel()
		f := newMigrateFixture(t, map[string]string{".zshrc": file})
		f.store.Set("ONE_KEY", "synthetic-old")
		copyKeys := copyKeys
		copyKeys.before = func() { f.store.Set("ONE_KEY", "synthetic-new") }
		f.run("migrate", nil, menuStep{wait: "Press U to use this one", input: "u\r"}, copyKeys)
		f.wantSaved("ONE_KEY", "synthetic-new", store.Export)
		f.wantFile(".zshrc", file)
	})
	t.Run("a new name is saved first", func(t *testing.T) {
		t.Parallel()
		f := newMigrateFixture(t, map[string]string{".zshrc": file})
		copyKeys := copyKeys
		copyKeys.before = func() { f.store.Set("ONE_KEY", "synthetic-new") }
		f.run("migrate", nil, choose, copyKeys)
		f.wantSaved("ONE_KEY", "synthetic-new", store.Export)
		f.wantFile(".zshrc", file)
	})
	t.Run("a scope changes after the plan", func(t *testing.T) {
		t.Parallel()
		f := newMigrateFixture(t, map[string]string{".zshrc": file})
		remove := remove
		remove.before = func() { f.store.SetPolicy("ONE_KEY", store.Export) }
		screen, code := f.run("migrate", nil, menuStep{wait: "Enter Next", input: "s\r"}, copyKeys, remove)
		wantScreen(t, screen, "It changed between Shell and Command while envctl was running.")
		f.wantFile(".zshrc", file)
		if code != exitSystem || strings.Contains(screen, "goes at the end") {
			t.Errorf("exit %d", code)
		}
	})
	t.Run("undo after the name is gone", func(t *testing.T) {
		t.Parallel()
		f := newMigrateFixture(t, map[string]string{".zshrc": movedNote("ONE_KEY")})
		f.store.Set("ONE_KEY", "synthetic-one")
		forget := func() { f.store.WriteIndex(map[string]store.Policy{}) }
		screen, code := f.run("migrate --undo", nil, menuStep{wait: "[ ] ONE_KEY", input: " \r"}, menuStep{wait: "Write these keys back?", before: forget, input: "y"})
		wantScreen(t, screen, "ONE_KEY was not put back.")
		f.wantFile(".zshrc", movedNote("ONE_KEY"))
		if code != exitSystem {
			t.Errorf("exit %d", code)
		}
	})
	t.Run("undo in two files", func(t *testing.T) {
		t.Parallel()
		f := newMigrateFixture(t, map[string]string{".zshrc": movedNote("ONE_KEY"), ".zshenv": movedNote("ONE_KEY")})
		f.store.Set("ONE_KEY", "synthetic-one")
		screen, _ := f.run("migrate --undo", nil, menuStep{wait: "[ ] ONE_KEY", input: " " + arrowDown + " \r"}, menuStep{wait: "Write these keys back?", input: "y"})
		wantScreen(t, screen, "✓ 1 key put back.")
		if strings.Count(screen, "envctl scope ONE_KEY command") != 1 {
			t.Error("the hint is repeated")
		}
	})
}

// A signal during the work finishes the key or file in hand, starts no other, and says what is left.
func TestMigrateStopSignals(t *testing.T) {
	t.Parallel()
	two := map[string]string{".zshrc": "export ONE_KEY=synthetic-one\nsource ~/.secrets\n", ".secrets": "export TWO_KEY=synthetic-two\n"}
	stop := func(t *testing.T, pidFile string, signal syscall.Signal) {
		data, err := os.ReadFile(pidFile)
		pid, convErr := strconv.Atoi(string(data))
		if err != nil || convErr != nil {
			t.Errorf("no process to signal: %v %v", err, convErr)
			return
		}
		syscall.Kill(pid, signal)
		time.Sleep(100 * time.Millisecond)
	}
	waitFor := func(path string) {
		for range 400 {
			if _, err := os.Stat(path); err == nil {
				return
			}
			time.Sleep(10 * time.Millisecond)
		}
	}
	for _, signal := range []syscall.Signal{syscall.SIGINT, syscall.SIGTERM, syscall.SIGHUP} {
		t.Run("copying, "+signal.String(), func(t *testing.T) {
			t.Parallel()
			f := newMigrateFixture(t, two)
			pid, control := filepath.Join(t.TempDir(), "pid"), filepath.Dir(f.keychain)
			go func() {
				waitFor(filepath.Join(control, "mutation-ready"))
				stop(t, pid, signal)
				os.WriteFile(filepath.Join(control, "mutation-release"), nil, 0o600)
			}()
			screen, code := f.run("migrate", []string{"FAKE_SECURITY_PAUSE_ADD=1", "ENVCTL_TEST_MIGRATE_PID=" + pid}, menuStep{wait: "Enter Next", input: "\r"}, menuStep{wait: "Copy now?", input: "y"})
			wantScreen(t, screen, "✓ ONE_KEY   copied and checked", "⚠ TWO_KEY   not copied, because you stopped envctl")
			f.wantSaved("ONE_KEY", "synthetic-one", store.Export)
			f.wantSaved("TWO_KEY", "", "")
			f.wantFile(".zshrc", two[".zshrc"])
			f.wantFile(".secrets", two[".secrets"])
			if code != exitSystem || strings.Contains(screen, "Remove these lines?") {
				t.Errorf("exit %d", code)
			}
		})
	}
	for _, args := range []string{"migrate", "migrate --undo"} {
		t.Run("changing files, "+args, func(t *testing.T) {
			t.Parallel()
			f := newMigrateFixture(t, two)
			question, steps := "Remove these lines?", []menuStep{{wait: "Enter Next", input: "\r"}, {wait: "Copy now?", input: "y"}}
			if args != "migrate" {
				question, steps = "Write these keys back?", []menuStep{{wait: "Enter Next", input: " " + arrowDown + " \r"}}
				f.write(".zshrc", movedNote("ONE_KEY")+"source ~/.secrets\n")
				f.write(".secrets", movedNote("TWO_KEY"))
				f.store.Set("ONE_KEY", "synthetic-one")
				f.store.Set("TWO_KEY", "synthetic-two")
			}
			before := map[string]string{}
			for _, name := range []string{".zshrc", ".secrets"} {
				data, _ := os.ReadFile(filepath.Join(f.home, name))
				before[name] = string(data)
			}
			pid := filepath.Join(t.TempDir(), "pid")
			// Holding envctl's lock keeps it waiting just before it changes the files.
			hold := func() {
				lock, err := f.store.LockIndex(syscall.LOCK_EX)
				if err != nil {
					t.Error(err)
					return
				}
				go func() {
					time.Sleep(400 * time.Millisecond)
					stop(t, pid, syscall.SIGHUP)
					lock.Close()
				}()
			}
			screen, code := f.run(args, []string{"ENVCTL_TEST_MIGRATE_PID=" + pid}, append(steps, menuStep{wait: question, before: hold, input: "y"})...)
			wantScreen(t, screen, "You stopped envctl before it changed ~/.zshrc.", "You stopped envctl before it changed ~/.secrets.")
			for name, want := range before {
				f.wantFile(name, want)
			}
			if code != exitSystem {
				t.Errorf("exit %d", code)
			}
		})
	}
}

// A line envctl cannot see set a newer value. Copying the old one would already bring it back, because
// the loading line is there.
func TestMigrateBelievesTheTerminal(t *testing.T) {
	t.Parallel()
	file := "export ONE_KEY=synthetic-one\nexport TWO_KEY=synthetic-two\nexport EDITOR=vim\n" + migrateHook
	f := newMigrateFixture(t, map[string]string{".zshrc": file})
	screen, code := f.run("migrate", []string{"ONE_KEY=synthetic-new", "AUTH=Bearer synthetic-two", "EDITOR=nano"})
	wantScreen(t, screen, "No keys to move", "Check these yourself (2)", "ONE_KEY   ~/.zshrc, line 1\n    This terminal has a different value for it.", "AUTH holds its value too in this terminal")
	f.wantSaved("ONE_KEY", "", "")
	f.wantSaved("TWO_KEY", "", "")
	f.wantFile(".zshrc", file)
	if code != exitOK || strings.Contains(screen, "Choose what to move") {
		t.Errorf("exit %d\n%s", code, screen)
	}

	// envctl's own values are no surprise: the loading line runs after the file's line.
	f.store.Set("ONE_KEY", "synthetic-new")
	f.store.Set("OTHER_KEY", "synthetic-two")
	screen, _ = f.run("migrate", []string{"ONE_KEY=synthetic-new", "OTHER_KEY=synthetic-two"}, menuStep{wait: "Press U to use this one", input: "q"})
	wantScreen(t, screen, "2 keys found")
}

// After a move, the next run says whether the keys load. Only a terminal opened since then can tell.
func TestMigrateChecksMovedKeys(t *testing.T) {
	t.Parallel()
	const loads, missing, differs = "1 moved key loads in this terminal.", "You moved ONE_KEY, but this terminal does not have it.", "You moved ONE_KEY, but this terminal has a different value."
	const older, nested = "Your startup files changed after this terminal opened.", "may have been passed on"
	for name, c := range map[string]struct {
		opened time.Duration // after the last change to the files
		env    []string
		want   string
	}{
		"it loads":            {time.Hour, []string{"SHLVL=1"}, loads},
		"an empty value":      {time.Hour, []string{"SHLVL=1", "ONE_KEY="}, differs},
		"another value":       {time.Hour, []string{"SHLVL=1", "ONE_KEY=synthetic-new"}, differs},
		"an old terminal":     {-time.Hour, []string{"SHLVL=1"}, older},
		"an old one, another": {-time.Hour, []string{"SHLVL=1", "ONE_KEY=synthetic-new"}, older},
		"a shell in a shell":  {time.Hour, []string{"SHLVL=2"}, nested},
		"level unknown":       {time.Hour, []string{"SHLVL="}, nested},
		"a tmux pane":         {time.Hour, []string{"SHLVL=1", "TMUX=/tmp/tmux-1/default,1,0"}, nested},
		"a screen window":     {time.Hour, []string{"SHLVL=1", "STY=1.x"}, nested},
		"an editor":           {time.Hour, []string{"SHLVL=1", "TERM_PROGRAM=vscode"}, nested},
		"a plain terminal":    {time.Hour, []string{"SHLVL=1", "TERM_PROGRAM=ghostty"}, loads},
		"an odd time zone":    {-30 * time.Minute, []string{"SHLVL=1", "TZ=/usr/share/zoneinfo/Pacific/Kiritimati"}, older},
		"another time zone":   {30 * time.Minute, []string{"SHLVL=1", "TZ=America/New_York"}, loads},
		"nested, another":     {time.Hour, []string{"SHLVL=2", "ONE_KEY=synthetic-new"}, differs},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newMigrateFixture(t, map[string]string{".zshrc": movedNote("ONE_KEY") + movedNote("TWO_KEY") + movedNote("GONE_KEY") + migrateHook})
			f.store.Set("ONE_KEY", "synthetic-one")
			f.store.SetWithPolicy("TWO_KEY", "synthetic-two", store.Hidden)
			when := time.Now().Add(-c.opened)
			os.Chtimes(filepath.Join(f.home, ".zshrc"), when, when)
			screen, code := f.run("migrate", c.env)
			wantScreen(t, screen, c.want)
			for _, other := range []string{loads, missing, differs, older, nested, "TWO_KEY", "GONE_KEY"} {
				if other != c.want && strings.Contains(screen, other) {
					t.Errorf("the screen also says %q", other)
				}
			}
			if (c.want == differs) != strings.Contains(screen, "envctl migrate --undo") {
				t.Error("the way back is shown at the wrong time")
			}
			if want := map[bool]int{true: exitUsage, false: exitOK}[c.want == older]; code != want {
				t.Errorf("exit %d, want %d", code, want)
			}
		})
	}
	t.Run("not in the Keychain", func(t *testing.T) {
		t.Parallel()
		f := newMigrateFixture(t, map[string]string{".zshrc": movedNote("ONE_KEY") + movedNote("TWO_KEY") + migrateHook})
		f.store.Set("ONE_KEY", "synthetic-one")
		f.store.Set("TWO_KEY", "synthetic-two")
		os.Remove(filepath.Join(f.keychain, "TWO_KEY"))
		when := time.Now().Add(-time.Hour)
		os.Chtimes(filepath.Join(f.home, ".zshrc"), when, when)
		screen, _ := f.run("migrate", []string{"SHLVL=1"})
		wantScreen(t, screen, loads, "You moved TWO_KEY, but your Keychain does not have it now.", "envctl doctor")
	})
	t.Run("not in the terminal", func(t *testing.T) {
		t.Parallel()
		f := newMigrateFixture(t, map[string]string{".zshrc": movedNote("LOST_KEY") + migrateHook})
		f.store.Set("LOST_KEY", "synthetic-one")
		when := time.Now().Add(-time.Hour)
		os.Chtimes(filepath.Join(f.home, ".zshrc"), when, when)
		screen, _ := f.run("migrate", []string{"SHLVL=1"})
		wantScreen(t, screen, strings.Replace(missing, "ONE_KEY", "LOST_KEY", 1), "envctl migrate --undo")
	})
}

// A terminal shows what the files said when it opened, so nothing is offered in one older than they are.
func TestMigrateRefusesATerminalOlderThanTheFiles(t *testing.T) {
	t.Parallel()
	f := newMigrateFixture(t, map[string]string{".zshrc": twoKeys})
	screen, code := f.run("migrate", []string{"ENVCTL_TEST_MIGRATE_OPENED=2h"})
	wantScreen(t, screen, "Your startup files changed after this terminal opened.", "Open a new terminal window")
	if code != exitUsage || strings.Contains(screen, "ONE_KEY") {
		t.Errorf("exit %d\n%s", code, screen)
	}
	f.wantSaved("ONE_KEY", "", "")
}

func TestMigrateSaysWhenTheTerminalIsOld(t *testing.T) {
	t.Parallel()
	const old = "This terminal has been open for a while."
	for opened, want := range map[string]bool{"1m": false, "30m": true} {
		f := newMigrateFixture(t, map[string]string{".zshrc": twoKeys})
		screen, _ := f.run("migrate", []string{"ENVCTL_TEST_MIGRATE_OPENED=" + opened}, menuStep{wait: "to show 1 variable", input: "q"})
		if strings.Contains(screen, old) != want {
			t.Errorf("opened %s ago:\n%s", opened, screen)
		}
	}
}

func TestMigrateNeedsMacOS(t *testing.T) {
	supported := migrateSupported
	defer func() { migrateSupported = supported }()
	migrateSupported = false
	s, _ := newFakeStore(t)
	if code, _, stderr := runStoreCapture(s, "migrate"); code != exitUsage || !strings.Contains(stderr, "migrate works on macOS only") {
		t.Errorf("exit %d, stderr %q", code, stderr)
	}
}

// Keys stay on Shell unless the user changes them, because they load in every terminal today. The screen says
// what that means before anything is agreed.
func TestMigrateSaysWhoCanReadAShellKey(t *testing.T) {
	for _, width := range []string{"80", "44"} {
		f := newMigrateFixture(t, map[string]string{".zshrc": "export ONE_KEY=synthetic-one\nexport TWO_KEY=synthetic-two\n"})
		screen, _ := f.run("migrate", []string{"NO_COLOR=1", "ENVCTL_TEST_MIGRATE_COLUMNS=" + width}, menuStep{wait: "envctl run --only NAME", input: "q"})
		flat := strings.Join(strings.Fields(screen), " ")
		if !strings.Contains(flat, "◆ Shell every program and agent in a new terminal gets it, and so does every program started with envctl run alone ◇ Command envctl gives it only to a program started with envctl run --only NAME") {
			t.Errorf("at %s columns:\n%s", width, screen)
		}
		if strings.Count(flat, "_KEY ◆ Shell") != 2 {
			t.Errorf("at %s columns the keys do not start on Shell:\n%s", width, screen)
		}
	}
}

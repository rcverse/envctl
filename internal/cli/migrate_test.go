package cli

import (
	"bufio"
	"bytes"
	"context"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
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
	migrateHome = func() (string, error) { return os.Getenv("ENVCTL_TEST_MIGRATE_HOME"), nil }
	migrateManaged = func(path string) bool { return filepath.Base(path) == os.Getenv("ENVCTL_TEST_MIGRATE_MANAGED") }
	if raw := os.Getenv("ENVCTL_TEST_MIGRATE_TIMEOUT"); raw != "" {
		migrateTimeout, _ = time.ParseDuration(raw)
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

func wantScreen(t *testing.T, screen string, wants ...string) {
	t.Helper()
	for _, want := range wants {
		if !strings.Contains(screen, want) {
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
	wantScreen(t, screen, "2 keys found", "ONE_KEY copied and checked. Shell", "TWO_KEY copied and checked. Command", "~/.zshrc, line 3",
		"Add to the end of ~/.zshrc: eval \"$(envctl export)\"", "2 keys moved. The old lines are gone.", "envctl run --only TWO_KEY -- COMMAND", "envctl migrate --undo", "replace each one")
	moved := movedNote("ONE_KEY") + "export EDITOR=vim\n" + strings.TrimSuffix(movedNote("TWO_KEY"), "\n") + "  # work\n" + migrateHook
	f.wantFile(".zshrc", moved)
	f.wantSaved("ONE_KEY", "synthetic-one", store.Export)
	f.wantSaved("TWO_KEY", "synthetic-two", store.Hidden)

	screen, code = f.run("migrate", nil, menuStep{wait: "to show 1 variable", input: "q"})
	wantScreen(t, screen, "No keys to move")
	if code != exitUsage {
		t.Errorf("stopping: exit %d", code)
	}

	screen, code = f.run("migrate --undo", nil,
		menuStep{wait: "[ ] TWO_KEY", input: " " + arrowDown + " \r"},
		menuStep{wait: "Write these keys back?", before: func() { f.wantFile(".zshrc", moved) }, input: "y"},
	)
	if code != exitOK {
		t.Errorf("undo: exit %d", code)
	}
	wantScreen(t, screen, "2 keys can go back", "as plain text", "2 keys put back", "envctl scope ONE_KEY command")
	if strings.Contains(screen, "envctl scope TWO_KEY") {
		t.Error("undo warns about a Command key, which envctl does not load")
	}
	f.wantFile(".zshrc", strings.ReplaceAll(twoKeys, "=synthetic-one", "='synthetic-one'")+migrateHook)
	f.wantSaved("ONE_KEY", "synthetic-one", store.Export)
}

func TestMigrateStopsWithoutLoss(t *testing.T) {
	t.Parallel()
	for _, stop := range []struct{ name, key string }{{"no", "n"}, {"enter", "\r"}, {"q", "q"}, {"control-c", "\x03"}, {"escape", "\x1b"}} {
		t.Run(stop.name, func(t *testing.T) {
			t.Parallel()
			f := newMigrateFixture(t, map[string]string{".zshrc": twoKeys})
			if stop.name != "no" && stop.name != "enter" {
				screen, code := f.run("migrate", nil, menuStep{wait: "to show 1 variable", input: stop.key})
				wantScreen(t, screen, "Nothing was copied and no file was changed.")
				if code != exitUsage {
					t.Errorf("at the list: exit %d", code)
				}
			}
			screen, code := f.run("migrate", nil, menuStep{wait: "to show 1 variable", input: "\r"}, menuStep{wait: "Copy now?", input: stop.key})
			wantScreen(t, screen, "Nothing was copied and no file was changed.")
			f.wantSaved("ONE_KEY", "", "")
			if code != exitUsage {
				t.Errorf("before copying: exit %d", code)
			}
			screen, code = f.run("migrate", nil, menuStep{wait: "to show 1 variable", input: "\r"}, menuStep{wait: "Copy now?", input: "y"}, menuStep{wait: "Remove these lines?", input: stop.key})
			wantScreen(t, screen, "ONE_KEY is still in ~/.zshrc, line 1. You kept it.", "run: envctl migrate")
			f.wantSaved("ONE_KEY", "synthetic-one", store.Export)
			f.wantFile(".zshrc", twoKeys)
			if code != exitOK || strings.Contains(screen, "moved. The old lines are gone") {
				t.Errorf("before removing: exit %d", code)
			}
			// Running again picks up where it stopped, with nothing left to copy.
			screen, code = f.run("migrate", nil, menuStep{wait: "to show 1 variable", input: "\r"}, menuStep{wait: "Remove these lines?", input: "y"})
			wantScreen(t, screen, "already saved, Shell", "2 keys moved")
			if code != exitOK || strings.Contains(screen, "Copy now?") {
				t.Errorf("second run: exit %d", code)
			}
		})
	}
	t.Run("time", func(t *testing.T) {
		t.Parallel()
		f := newMigrateFixture(t, map[string]string{".zshrc": twoKeys})
		screen, code := f.run("migrate", []string{"ENVCTL_TEST_MIGRATE_TIMEOUT=200ms"})
		wantScreen(t, screen, "Time ran out. Nothing was copied")
		if code != exitUsage {
			t.Errorf("exit %d", code)
		}
	})
}

func TestMigrateKeepsADifferentSavedValue(t *testing.T) {
	t.Parallel()
	file := "export ONE_KEY=synthetic-new\n"
	f := newMigrateFixture(t, map[string]string{".zshrc": file})
	if _, err := f.store.SetWithPolicy("ONE_KEY", "synthetic-old", store.Hidden); err != nil {
		t.Fatal(err)
	}
	screen, _ := f.run("migrate", nil, menuStep{wait: "Press U to use this one", input: "s\r"})
	wantScreen(t, screen, "keep envctl's value", "ONE_KEY is still in ~/.zshrc, line 1. envctl holds a different value.")
	f.wantSaved("ONE_KEY", "synthetic-old", store.Hidden)
	f.wantFile(".zshrc", file)

	screen, code := f.run("migrate", nil, menuStep{wait: "Press U to use this one", input: "u\r"}, menuStep{wait: "replace envctl's value, Command", input: ""},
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
		wantScreen(t, screen, "ONE_KEY was not copied: read-back mismatch", "ONE_KEY is still in ~/.zshrc, line 1. It was not copied.")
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
	screen, _ := f.run("migrate", nil, menuStep{wait: "Choose what to move (1 to ", input: arrowUp}, menuStep{wait: "to 26 of 26)", input: "q"})
	for _, drawing := range strings.Split(screen, "\x1b[J")[1:] {
		if lines := strings.Count(strings.Split(drawing, "Stopped.")[0], "\n"); lines > 23 {
			t.Errorf("a drawing of %d lines does not fit 24", lines)
		}
	}

	f = newMigrateFixture(t, map[string]string{".zshrc": "export EDITOR=vim\n", ".zshenv": "export ONE_KEY=synthetic-one\n"})
	os.MkdirAll(f.keychain, 0o700)
	os.WriteFile(filepath.Join(f.keychain, "LOST_KEY"), []byte("synthetic-two\n"), 0o600)
	f.write(".zprofile", "export LOST_KEY=synthetic-two\n")
	screen, code := f.run("migrate", nil, menuStep{wait: "[ ] ONE_KEY", input: "a"}, menuStep{wait: "[ ] EDITOR", input: "\r"})
	wantScreen(t, screen, "They would lose the key.", "Run: envctl doctor", "You ticked no keys.")
	if code != exitUsage {
		t.Errorf("nothing ticked: exit %d", code)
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
	wantScreen(t, screen, "0 keys can go back", "envctl no longer holds this key.", "It is set again at ~/.zshrc, line 3.")
	f.wantFile(".zshrc", before)
	if code != exitOK {
		t.Errorf("exit %d", code)
	}
}

func TestMigrateRefusesAnyoneButAPerson(t *testing.T) {
	t.Parallel()
	f := newMigrateFixture(t, map[string]string{".zshrc": twoKeys})
	refusal := "migrate is a screen for you to use in your own terminal"
	for _, args := range []string{"--no-tui migrate", "--no-interaction migrate", "--no-interaction --tui migrate --undo"} {
		screen, code := f.run(args, nil)
		wantScreen(t, screen, refusal)
		if code != exitUsage || strings.Contains(screen, "ONE_KEY") {
			t.Errorf("%s: exit %d, screen %q", args, code, screen)
		}
	}
	for _, args := range [][]string{{"migrate"}, {"--tui", "migrate"}, {"--tui", "migrate", "--undo"}} {
		code, stdout, stderr := runStoreCapture(f.store, args...)
		if code != exitUsage || stdout != "" || !strings.Contains(stderr, refusal) {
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

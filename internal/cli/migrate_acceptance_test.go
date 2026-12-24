//go:build acceptance

package cli

import (
	"bytes"
	"context"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

// migrateHomeFixture is a made-up home folder with the real binary, a throwaway Keychain service and
// a working envctl for the zsh that is started there.
type migrateHomeFixture struct {
	t    *testing.T
	home string
	bin  string
	dir  string
	env  []string
}

func newMigrateHome(t *testing.T, home string, names ...string) (*migrateHomeFixture, *throwawayService) {
	t.Helper()
	ts := newThrowawayService(t)
	for _, name := range names {
		ts.track(name)
	}
	env, dir := acceptanceEnv(t, ts)
	bin := t.TempDir()
	// Only envctl needs the real home, to find the login Keychain.
	wrapper := fmt.Sprintf("#!/bin/sh\nHOME='%s' ENVCTL_DIR='%s' ENVCTL_SERVICE='%s' exec '%s' \"$@\"\n", os.Getenv("HOME"), dir, ts.name, acceptanceBin)
	if err := os.WriteFile(filepath.Join(bin, "envctl"), []byte(wrapper), 0o755); err != nil {
		t.Fatal(err)
	}
	// macOS puts its own order on PATH in a login zsh, which could find the user's installed envctl.
	if err := os.WriteFile(filepath.Join(home, ".zprofile"), []byte("path=('"+bin+"' $path)\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	env = append(env, "HOME="+os.Getenv("HOME"), "ENVCTL_TEST_DOCTOR_HOME="+home, "PATH="+bin+":/usr/bin:/bin", "TERM=xterm", "NO_COLOR=1")
	f := &migrateHomeFixture{t: t, home: home, bin: bin, dir: dir, env: env}
	if out := f.zsh("-lc", "whence -p envctl"); strings.TrimSpace(out) != filepath.Join(bin, "envctl") {
		t.Fatalf("a new terminal would run another envctl: %q", out)
	}
	return f, ts
}

func (f *migrateHomeFixture) write(name, content string) {
	f.t.Helper()
	if err := os.WriteFile(filepath.Join(f.home, name), []byte(content), 0o644); err != nil {
		f.t.Fatal(err)
	}
}

func (f *migrateHomeFixture) read(name string) string {
	data, _ := os.ReadFile(filepath.Join(f.home, name))
	return string(data)
}

func (f *migrateHomeFixture) command(args ...string) *exec.Cmd {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	f.t.Cleanup(cancel)
	cmd := ptyCommand(ctx, acceptanceBin, args...)
	cmd.Env = f.env
	return cmd
}

func (f *migrateHomeFixture) zsh(flags, script string) string {
	f.t.Helper()
	cmd := exec.Command("/bin/zsh", flags, script)
	cmd.Env = []string{"HOME=" + f.home, "TERM=dumb", "PATH=" + f.bin + ":/usr/bin:/bin"}
	out, err := cmd.Output()
	if err != nil {
		f.t.Fatalf("zsh %s: %v", flags, err)
	}
	return string(out)
}

// newTerminal reports a variable as a fresh login or script zsh in the made-up home sees it.
func (f *migrateHomeFixture) newTerminal(flags, name string) string {
	return f.zsh(flags, `print -rn -- "<${`+name+`}>"`)
}

func TestAcceptanceMigrateRoundTrip(t *testing.T) {
	t.Parallel()
	shell, command, tricky := "synthetic-shell-value", "synthetic-command-value", `it's a "test" \ with $dollar`
	f, ts := newMigrateHome(t, t.TempDir(), "SHELL_KEY", "COMMAND_KEY", "TRICKY_TOKEN", "LATE_KEY")
	f.write(".zshrc", "path+=(~/bin)\nexport SHELL_KEY="+shell+"\nsource ~/.secrets\nalias ll='ls -l'\n")
	f.write(".secrets", "export COMMAND_KEY=\""+command+"\"\nexport TRICKY_TOKEN='it'\\''s a \"test\" \\ with $dollar'\n")
	before := map[string]string{".zshrc": f.read(".zshrc"), ".secrets": f.read(".secrets")}
	for name, value := range map[string]string{"SHELL_KEY": shell, "COMMAND_KEY": command, "TRICKY_TOKEN": tricky} {
		if f.newTerminal("-lic", name) != "<"+value+">" {
			t.Fatalf("before: a new terminal does not get %s", name)
		}
	}

	// "s" twice on the second key checks that the choice can be changed back and forth.
	screen, code := driveMenu(t, f.command("migrate"),
		menuStep{wait: "3 keys found", input: ""},
		menuStep{wait: "Enter Next", input: arrowDown + "sss\r"},
		menuStep{wait: "Copy now?", input: "y"},
		menuStep{wait: "Remove these lines?", input: "y"})
	if code != exitOK {
		t.Fatalf("migrate: exit %d\n%s", code, screen)
	}
	for name, value := range map[string]string{"SHELL_KEY": shell, "COMMAND_KEY": command, "TRICKY_TOKEN": tricky} {
		if acceptanceKeychainValue(t, ts.name, name) != value {
			t.Errorf("the Keychain does not hold %s", name)
		}
	}
	if got := indexContent(t, f.dir); got != "envctl-index v1\nCOMMAND_KEY hidden\nSHELL_KEY export\nTRICKY_TOKEN export\n" {
		t.Errorf("names index: %q", got)
	}
	if f.newTerminal("-lic", "SHELL_KEY") != "<"+shell+">" || f.newTerminal("-lic", "TRICKY_TOKEN") != "<"+tricky+">" {
		t.Error("after: a new terminal does not get the Shell keys")
	}
	if f.newTerminal("-lic", "COMMAND_KEY") != "<>" {
		t.Error("after: a new terminal still gets the Command key")
	}
	run := runBinary(t, f.env, "", "run", "--only", "COMMAND_KEY", "--", "/bin/sh", "-c", `test "$COMMAND_KEY" = "`+command+`"`)
	if run.code != exitOK {
		t.Error("run --only does not deliver the Command key")
	}

	// Nothing envctl showed or kept outside the Keychain holds a value.
	leaks := func(where string, text []byte) {
		for _, value := range []string{shell, command, tricky, "dollar"} {
			if bytes.Contains(text, []byte(value)) {
				t.Errorf("%s holds a value", where)
			}
		}
	}
	leaks("the screen", []byte(screen))
	for _, folder := range []string{f.home, f.dir} {
		filepath.WalkDir(folder, func(path string, entry fs.DirEntry, _ error) error {
			if strings.HasPrefix(entry.Name(), ".envctl-") {
				t.Errorf("a working folder is left: %s", entry.Name())
			}
			if entry.Type().IsRegular() {
				data, _ := os.ReadFile(path)
				leaks(entry.Name(), data)
			}
			return nil
		})
	}

	screen, code = driveMenu(t, f.command("migrate", "--undo"),
		menuStep{wait: "Enter Next", input: " " + arrowDown + " " + arrowDown + " \r"},
		menuStep{wait: "Write these keys back?", input: "y"})
	if code != exitOK {
		t.Fatalf("undo: exit %d\n%s", code, screen)
	}
	leaks("the undo screen", []byte(screen))
	if got := f.read(".secrets"); got != strings.Replace(before[".secrets"], `"`+command+`"`, "'"+command+"'", 1) {
		t.Error("undo did not bring ~/.secrets back")
	}
	if got := f.read(".zshrc"); got != strings.Replace(before[".zshrc"], shell, "'"+shell+"'", 1)+migrateHook {
		t.Error("undo did not bring ~/.zshrc back")
	}
	for name, value := range map[string]string{"SHELL_KEY": shell, "COMMAND_KEY": command, "TRICKY_TOKEN": tricky} {
		if f.newTerminal("-lic", name) != "<"+value+">" {
			t.Errorf("after undo: a new terminal does not get %s", name)
		}
	}
}

func TestAcceptanceMigrateClosedWindow(t *testing.T) {
	t.Parallel()
	f, ts := newMigrateHome(t, t.TempDir(), "ONE_KEY")
	file := "export ONE_KEY=synthetic-window-value\n"
	f.write(".zshrc", file)
	cmd := f.command("migrate")
	driveMenu(t, cmd, menuStep{wait: "Enter Next", input: "\r"}, menuStep{wait: "Copy now?", input: "y"},
		menuStep{wait: "Remove these lines?", before: func() { cmd.Process.Kill() }})
	if f.read(".zshrc") != file || acceptanceKeychainValue(t, ts.name, "ONE_KEY") != "synthetic-window-value" {
		t.Fatal("closing the window lost the line or the copy")
	}
	screen, code := driveMenu(t, f.command("migrate"), menuStep{wait: "Enter Next", input: "\r"}, menuStep{wait: "Remove these lines?", input: "y"})
	if code != exitOK || !strings.Contains(screen, "1 key moved") || f.read(".zshrc") != movedNote("ONE_KEY")+migrateHook {
		t.Errorf("running again did not finish the move: exit %d\n%s", code, screen)
	}
}

func TestAcceptanceMigrateFullDisk(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("needs a macOS disk image")
	}
	t.Parallel()
	image, home := filepath.Join(t.TempDir(), "small.dmg"), t.TempDir()
	if out, err := exec.Command("/usr/bin/hdiutil", "create", "-quiet", "-size", "2m", "-fs", "HFS+", "-volname", "envctl-test", image).CombinedOutput(); err != nil {
		t.Fatalf("create a small disk: %v %s", err, out)
	}
	if out, err := exec.Command("/usr/bin/hdiutil", "attach", "-quiet", "-nobrowse", "-mountpoint", home, image).CombinedOutput(); err != nil {
		t.Fatalf("attach the small disk: %v %s", err, out)
	}
	t.Cleanup(func() { exec.Command("/usr/bin/hdiutil", "detach", "-quiet", "-force", home).Run() })
	f, ts := newMigrateHome(t, home, "ONE_KEY")
	file := "export ONE_KEY=synthetic-disk-value\n" + strings.Repeat("# filler line\n", 3000)
	f.write(".zshrc", file)
	full := func() {
		filler, err := os.Create(filepath.Join(home, "filler"))
		if err != nil {
			t.Error(err)
			return
		}
		defer filler.Close()
		for _, size := range []int{65536, 4096, 512} {
			for block := make([]byte, size); ; {
				if _, err := filler.Write(block); err != nil {
					break
				}
			}
		}
	}
	screen, code := driveMenu(t, f.command("migrate"), menuStep{wait: "Enter Next", input: "\r"}, menuStep{wait: "Copy now?", input: "y"},
		menuStep{wait: "Remove these lines?", before: full, input: "y"})
	if code != exitSystem || !strings.Contains(screen, "envctl did not change ~/.zshrc") {
		t.Errorf("a full disk: exit %d\n%s", code, screen)
	}
	if f.read(".zshrc") != file || acceptanceKeychainValue(t, ts.name, "ONE_KEY") != "synthetic-disk-value" {
		t.Error("a full disk lost the line or the copy")
	}
	if left, _ := filepath.Glob(filepath.Join(home, ".envctl-*")); len(left) != 0 {
		t.Errorf("working folders left on the full disk: %v", left)
	}
}

// A key moved from ~/.zshenv would stop reaching scripts, so it is never ticked for the user.
func TestAcceptanceMigrateLeavesScriptKeysUnticked(t *testing.T) {
	t.Parallel()
	f, _ := newMigrateHome(t, t.TempDir(), "SCRIPT_KEY")
	f.write(".zshenv", "export SCRIPT_KEY=synthetic-script-value\n")
	screen, _ := driveMenu(t, f.command("migrate"), menuStep{wait: "[ ] SCRIPT_KEY", input: "\r"})
	if !strings.Contains(screen, "They would lose the key.") || f.newTerminal("-c", "SCRIPT_KEY") != "<synthetic-script-value>" {
		t.Errorf("a script lost its key, or the warning is missing\n%s", screen)
	}
}

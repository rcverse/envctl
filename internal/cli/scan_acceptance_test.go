//go:build acceptance

package cli

import (
	"context"
	"crypto/sha256"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/rcverse/envctl/internal/store"
)

// Made-up values without a word in them, so that five letters of one on a screen can come from nowhere else.
var scanValues = map[string]string{
	"shared": "qZvKxWbJtRmHcNfGpLsD", "shop": "XkQwVzJhBtYrMnCgFpLd", "blog": "WjZxQkVbHgTfRmNcPdLs", "tools": "VqXjKzWyGbHnTmRfCsPl", "notes": "JxZqWvKkYgBhMtNrFcDp",
	"sample": "KzQxJwVvTgHbRnYmCfSl", "open": "ZwXqKjVyBgMhTrNnFdPc", "after": "QvJzXwKyHbGtNmRrCpFs", "steered": "YzWxQjKvGhBtMnRkFcLd", "name": "ghp_XwZqJvKyBhGtNmRf", "held": "HqZxWjVkTbGyMnRrCdFp", "newer": "BxQzJwKvYhGtRmNnPcFs", "other": "GqXzVwJkTyHbRmMnCdLp",
}

func scanFolder(t *testing.T, home string) {
	t.Helper()
	v := scanValues
	for path, text := range map[string]string{
		"shop/.env":            "PORT=3000\nOPENAI_API_KEY=" + v["shared"] + "\nAPI_KEY=" + v["shop"] + "\n",
		"shop/.env.example":    "SAMPLE_KEY=" + v["sample"] + "\n",
		"blog/.env":            "OPENAI_API_KEY=\"" + v["shared"] + "\" # work\nAPI_KEY=" + v["blog"] + "\nHELD_KEY=" + v["newer"] + "\n",
		"blog/.env.local":      "OPEN_KEY=\"" + v["open"] + "\nAFTER_KEY=" + v["after"] + "\n",
		"tools/part/.env":      "export OPENAI_API_KEY='" + v["shared"] + "'\nAPI_KEY=" + v["tools"] + "\nOLD_URL=https://me:" + v["other"] + "@h.acme.dev/x\n",
		"notes/.env":           "OPENAI_KEY=" + v["shared"] + "\nNOTES_TOKEN=" + v["notes"] + "\n",
		"x\x1b]0;owned\a/.env": "ODD_KEY=$(touch " + home + "/ran)" + v["steered"] + "\nODD_TOKEN=" + v["steered"] + ";touch " + home + "/ran\n" + v["name"] + "=" + v["steered"] + "\n",
	} {
		full := filepath.Join(home, "Dev", path)
		os.MkdirAll(filepath.Dir(full), 0o755)
		if err := os.WriteFile(full, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for _, args := range [][]string{{"init", "-q"}, {"commit", "-q", "--allow-empty", "-m", "start"}, {"worktree", "add", "-q", "../notes-new"}} {
		cmd := exec.Command("git", append([]string{"-C", filepath.Join(home, "Dev/notes"), "-c", "user.name=made up", "-c", "user.email=made-up@example.com"}, args...)...)
		cmd.Env = []string{"PATH=" + os.Getenv("PATH"), "HOME=" + home, "GIT_CONFIG_NOSYSTEM=1"}
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v %s", args, err, out)
		}
	}
	os.WriteFile(filepath.Join(home, "Dev/notes-new/.env"), []byte("OPENAI_KEY="+v["shared"]+"\nNOTES_TOKEN="+v["notes"]+"\n"), 0o644)
}

// everyFile is each file under a folder with its bytes, its times apart from the last reading, and its place on the disk.
func everyFile(t *testing.T, folder string) string {
	t.Helper()
	var out strings.Builder
	filepath.WalkDir(folder, func(path string, entry fs.DirEntry, err error) error {
		info, infoErr := os.Lstat(path)
		if err != nil || infoErr != nil {
			t.Fatal(err, infoErr)
		}
		stat, sum := info.Sys().(*syscall.Stat_t), [32]byte{}
		if entry.Type().IsRegular() {
			data, _ := os.ReadFile(path)
			sum = sha256.Sum256(data)
		}
		fmt.Fprintf(&out, "%q %v %d %d %v %v %x\n", path, info.Mode(), stat.Ino, stat.Uid, stat.Mtimespec, stat.Ctimespec, sum)
		return nil
	})
	return out.String()
}

const scanPage = `✦ ENVCTL / SCAN
  Find your own keys in your projects
  • Looking for .env files in ~/Dev. To stop, press Ctrl-C.
  • envctl read 7 files in 5 projects, and changes nothing there.
  • 1 key has the same value in several projects. That usually means a key is
    yours, not the project's, and worth saving in envctl.

▤ Your saved keys, also in these files
  OTHER_NAME
    ~/Dev/tools/part/.env, line 3

▤ Names in your files with another value
  HELD_KEY   blog
  • envctl already has a key with this name, but with a different value. That
    key stays as it is.

▤ Check these yourself (3)
  OPEN_KEY    ~/Dev/blog/.env.local, line 1
    It is not clear where the value on this line ends, often because a quote or
    bracket is still open. So envctl offers no keys from here to the end of the
    file. If you find one open, close it and scan again.
  ODD_TOKEN   ~/Dev/x�]0;owned�/.env, line 2
    Some programs read this value differently from others, so envctl did not use
    it. To save it yourself, run: envctl set ODD_TOKEN
  ~/Dev/x�]0;owned�/.env, line 3
    The name on this line looks like a secret, so envctl does not show it.

◇ Choose what to save
  ↑↓ Go   Space Tick   S Who gets it   Enter Next   Q Quit
  > [x] OPENAI_API_KEY   ◇ Command   4 projects: blog, notes, shop, tools/part
    Your files also call it OPENAI_KEY.

  ◆ Shell     every program started with envctl run alone gets it, and so does
              every program and agent in a new terminal, once ~/.zshrc has
              envctl's loading line
  ◇ Command   envctl gives it only to a program started with
              envctl run --only NAME
  Press A to show 5 keys that only one project uses.

▤ Save to your Keychain
  OPENAI_API_KEY   ◇ Command
    From 4 projects: blog, notes, shop, tools/part
  ? Save this key? Your projects stay as they are. [y/N] y
  ✓ OPENAI_API_KEY   saved and checked

▤ Old copies still in your files
  OPENAI_API_KEY
    ~/Dev/blog/.env, line 1
    ~/Dev/notes/.env, line 1
    ~/Dev/notes-new/.env, line 1
    ~/Dev/shop/.env, line 2
    ~/Dev/tools/part/.env, line 1

→ Next
  Start a program with the saved key. In place of COMMAND, put the one command
  that starts it, such as npm start:
    envctl run --only OPENAI_API_KEY -- COMMAND
`

func TestAcceptanceScan(t *testing.T) {
	t.Parallel()
	home, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	scanFolder(t, home)
	ts := newThrowawayService(t)
	for _, name := range []string{"OPENAI_API_KEY", "HELD_KEY", "OTHER_NAME", "API_KEY", "NOTES_TOKEN"} {
		ts.track(name)
	}
	env, dir := acceptanceEnv(t, ts)
	saved := store.New(store.Config{Dir: dir, Service: ts.name})
	for name, value := range map[string]string{"HELD_KEY": scanValues["held"], "OTHER_NAME": scanValues["other"]} {
		if _, err := saved.SetWithPolicy(name, value, store.Hidden); err != nil {
			t.Fatal(err)
		}
	}
	// This stands before the real Keychain tool and writes down what a list of processes would show of it.
	temp, tools := t.TempDir(), t.TempDir()
	seen := filepath.Join(tools, "arguments")
	os.WriteFile(filepath.Join(tools, "security"), []byte("#!/bin/sh\nprintf '%s\\n' \"$*\" >> '"+seen+"'\nexec /usr/bin/security \"$@\"\n"), 0o755)
	env = append(env, "HOME="+os.Getenv("HOME"), "ENVCTL_TEST_DOCTOR_HOME="+home, "ENVCTL_TEST_SECURITY="+tools+"/security", "TMPDIR="+temp, "PATH=/usr/bin:/bin", "TERM=xterm", "NO_COLOR=1")
	before := everyFile(t, filepath.Join(home, "Dev"))

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cmd := ptyCommand(ctx, "/bin/sh", "-c", `stty cols 80 rows 60; exec "$0" scan "$1"`, acceptanceBin, filepath.Join(home, "Dev"))
	cmd.Env = env
	screen, code := driveMenu(t, cmd, menuStep{wait: "only one project uses.", input: "\r"}, menuStep{wait: "Save this key?", input: "y"})
	if shown := settle(screen, 80); code != exitOK || !strings.HasPrefix(shown, scanPage) {
		t.Errorf("exit %d, the page is\n%s\nand should start with\n%s", code, shown, scanPage)
	}
	if after := everyFile(t, filepath.Join(home, "Dev")); after != before {
		t.Errorf("the projects changed:\n%s\nwas\n%s", after, before)
	}
	if _, err := os.Stat(filepath.Join(home, "ran")); err == nil {
		t.Error("a line of a project's file was run")
	}
	if acceptanceKeychainValue(t, ts.name, "OPENAI_API_KEY") != scanValues["shared"] || acceptanceKeychainValue(t, ts.name, "HELD_KEY") != scanValues["held"] {
		t.Error("the Keychain does not hold the right values")
	}
	if got := indexContent(t, dir); got != "envctl-index v1\nHELD_KEY hidden\nOPENAI_API_KEY hidden\nOTHER_NAME hidden\n" {
		t.Errorf("envctl's list: %q", got)
	}

	// The command that the page gives works, under the project's own name for the key too.
	run := runBinary(t, env, "", "run", "--only", "OPENAI_KEY=OPENAI_API_KEY", "--", "/bin/sh", "-c", `test "$OPENAI_KEY" = "`+scanValues["shared"]+`"`)
	if run.code != exitOK {
		t.Error("run --only does not deliver the saved key")
	}

	// Nothing that envctl printed, wrote or passed on holds five letters of any value.
	texts := map[string]string{"the screen": screen}
	for _, folder := range []string{dir, temp, tools} {
		filepath.WalkDir(folder, func(path string, entry fs.DirEntry, _ error) error {
			if entry.Type().IsRegular() {
				data, _ := os.ReadFile(path)
				texts[path] = string(data)
			}
			return nil
		})
	}
	if !strings.Contains(texts[seen], "find-generic-password") {
		t.Error("the arguments of the Keychain tool were not seen")
	}
	for where, text := range texts {
		if part := leakedPart(text); part {
			t.Errorf("%s holds part of a value", where)
		}
	}
	if !leakedPart("a line with "+scanValues["notes"][7:12]) || strings.ContainsAny(strings.ReplaceAll(screen, "\x1b[", ""), "\x1b\a") {
		t.Error("the search for values cannot see one, or a folder's name reached the terminal as it is")
	}
}

func leakedPart(text string) bool {
	for _, value := range scanValues {
		for i := range len(value) - 4 {
			if strings.Contains(text, value[i:i+5]) {
				return true
			}
		}
	}
	return false
}

# Review — D-016 T2 and T3: envctl asks the terminal for its background

Read at `b4cc0fb`, against `4c282bf`. Reviewer: Claude Opus 5.6, in a throwaway clone, with made-up keys.

## The answer

**Yes, in narrow windows of time.** The question never shows a saved key, and I found no way for it to send one to the shell. But these do happen:

- **Show.** A backup passphrase typed while the question is open appears on the screen in clear text (finding 1).
- **Cut.** The entry window can save a key without its first characters (finding 3). In one rare case it saves one character too many (finding 6).
- **Keep.** I found no place where the question leaves a part of a key behind.
- **Into the shell.** What was typed can come back in another order, in part, or without its arrow keys, and the shell then runs it (findings 2
  and 5). The terminal's own answer can also reach the shell or a started program (findings 4 and 7).

"Open" means from the question until the answer: under 5 ms in Terminal.app by the spec's own measurement, a full round trip over SSH, and one
second when nothing answers. So on a local Mac these are rare. They matter because the user gets no sign of them, or a sign that is easy to miss.

I would repair 1, 2, 3 and 5 before anything is built on this. One change to `background.go` repairs 1, 2 and 5; I tried it, and it is below.

| # | Finding | Seriousness |
|---|---|---|
| 1 | A passphrase typed during the question shows on the screen | Serious |
| 2 | Lines pasted during the question reach the shell out of order, or only in part | Serious |
| 3 | The entry window saves a key without its beginning | Medium |
| 4 | An answer that comes late, or after Ctrl-C, reaches the shell or the started program | Medium |
| 5 | Arrow keys are taken out of a typed command, and the rest still runs | Medium |
| 6 | A late answer can add a backslash to a key | Minor |
| 7 | With output sent to `/dev/tty`, the answer always reaches the shell | Minor |
| 8 | Ctrl-\ during the question leaves the terminal without echo | Minor |
| 9 | A late answer shows in the peek window | Minor |
| 10 | On newer Linux systems, what was typed during the question may be lost (judgement) | Minor |

Every output below comes from the probe at the end of this file, saved as `internal/cli/review_probe_test.go`:

```
go test ./internal/cli -count=1 -v -run TestProbe
```

## Findings

### 1. A passphrase typed during the question shows on the screen — serious

**What happens.** `terminalColours` turns echo on again (`internal/cli/background.go:56`) and then puts the typed keys back (line 64). The
terminal echoes keys that are put back. `backup`, `restore` and `load` ask the question when they draw their title, just before the passphrase
prompt. A passphrase typed or pasted at that moment is printed in clear text. It stays in the scrollback, and the command goes on as normal.

**How to see it.** `TestProbePassphrase` types `correct-horse` and Enter during the question, and the answer comes 150 ms later:

```
exit 0, passphrase on the screen: true
"\x1b]11;?\x1b\\\x1b[ccorrect-horse\n\x1b[1;38;5;94m✦ ENVCTL...
```

Exit 0 means that the backup was made with the passphrase that is now on the screen. At `4c282bf`, the passphrase typed 300 or 400 ms after the
start did not show, because the hidden prompt was already open.

**How bad.** This passphrase opens every key in the backup. `docs/security.md` says that envctl asks for it "hidden".

**Repair.** Put the keys back while echo is still off, then restore the settings. The passphrase prompt then reads them without showing them,
and a shell shows them when it reads them.

### 2. Lines pasted during the question reach the shell out of order, or only in part — serious

**What happens.** There are two causes in `internal/cli/background.go`.

- *Order.* `hear` reads up to 256 bytes at a time (line 71) and stops at the answer (line 89). What it read after the answer goes back **behind**
  what still waits. The end of a paste then comes before its beginning.
- *Loss.* The terminal's input queue holds about 1024 bytes. `putBack` ignores the error and the loss when more than that goes back.

**How to see it.** `TestProbePaste` pastes numbered lines of 53 bytes:

```
8 lines pasted, 0 of them before the answer; the shell reads: broken 06 07 08 01 02 03 04
40 lines pasted, 40 of them before the answer; the shell reads: 01 02 03 ... 16 17 18
40 lines pasted, 10 of them before the answer; the shell reads: broken 15 16 17 18 broken 34 35 36 37 38 39 40
```

At `4c282bf`, with the same paste while envctl ran, all 8 and all 40 lines arrived in order.

**How bad.** The shell runs these lines. `cd build` and then `rm -r *` in the other order is a different action. The paste must begin while the
question is open, which is why this is rare. No message says that it happened. The tests in `background_test.go` type at most about ten characters, so
they cannot fail on this.

**Repair.** After the answer, read on until nothing waits, and put everything back in one piece. When it is too long for the queue, put nothing
back: whole or not at all, as in the entry window.

### 3. The entry window saves a key without its beginning — medium

**What happens.** When something was typed during the question, the window drops it, and drops what follows until 50 ms pass without a key
(`skip_rest`, `internal/entry/scripts.go:191` and `:293`). What comes after that pause goes into the value. With the scope given, or when a key is
replaced, the window goes straight to the value prompt and says nothing: `early=1` only has a message at the menu.

**How to see it.** `TestProbeWindow`:

```
typed by hand: sent 33 characters, saved 30, error <nil>: "Rr-synthetic-pasted-0123456789"
a paste in two parts, 80 ms apart: sent 33 characters, saved 24, error <nil>: "thetic-pasted-0123456789"
```

At `4c282bf` the same paste in two parts was saved whole, 33 of 33.

**How bad.** Acceptance 12 says "kept whole or dropped whole". A cut key replaces a good one. The only sign is the count, "24 characters. Save this
key?", and the user must know the right number. A person who types by hand nearly always leaves more than 50 ms between two keys.

**Repair.** The best one keeps the key: when the scope is given, let `read_masked` begin with what is in `typed_early`, in order, before it reads the
terminal. The smaller one: wait for a longer pause, about 0.3 seconds, and say above the prompt that what was typed too early was dropped
and that the whole key must be pasted again. I did not try either.

### 4. A late answer reaches the shell or the started program — medium

**What happens.** After one second, envctl stops listening. It also stops at once on Ctrl-C. An answer that is still on its way then goes to
whatever reads the terminal next.

**How to see it.** `TestProbeShell`. In an interactive zsh, the answer comes 1.2 seconds after the question, and then the user types
`echo hello`:

```
zsh: command not found: 11
zsh: no such file or directory: rgb:1e1e/1e1e/1e1e1
zsh: command not found: 2cecho
```

With `envctl run`, `cat -v` received `^[]11;rgb:ffff/ffff/ffff^G^[[?1;2c`. With Ctrl-C during the question and the answer 60 ms later, the shell's
next line held the same text. An earlier probe with Ctrl-Z gave the same result. With `EDITOR=vim`, where zsh uses vi keys, the answer opened zsh's
`execute:` prompt, and the next command went into that.

**How bad.** Acceptance 11 says "never reaches the shell or a started program". The answer has no Enter in it, so it runs nothing by itself, but it
becomes part of the user's next command. It needs a terminal slower than one second, or a Ctrl-C or Ctrl-Z within the round trip.

**Repair (judgement).** Remember that an answer is still due. Look for it once more, with echo off, before envctl ends and before `run` starts its
program, and wait a short time for it after Ctrl-C. That makes the gap smaller and does not close it, so Acceptance 11 should also state the
limit in place of "never".

### 5. Arrow keys are taken out of a typed command, and the rest still runs — medium

**What happens.** `anyAnswer` (`internal/cli/background.go:25`) matches every key that sends an escape sequence, not only answers. `putBack` removes
those keys and puts the others back, Enter included.

**How to see it.** `TestProbeShell` types `rm ab`, Left, Backspace, Enter. In zsh that means `rm b`. The shell gets:

```
next line: rm\ a
```

**How bad.** The shell runs a command that nobody typed, on another file. It needs an edited line inside the open question, so it is rare.
The test "with the answer" (`internal/cli/background_test.go:105`) expects the arrow to be dropped, so it protects the fault.

**Repair.** Match only answers, and put every other key back as it came. When an answer was begun and not finished, put nothing back.

### The repair I tried for 1, 2 and 5

In `internal/cli/background.go`:

```diff
-	anyAnswer        = regexp.MustCompile(`\x1b[\]PX^_][^\x07\x1b]*(?:\x07|\x1b\\)|\x1b\[[0-?]*[ -/]*[@-~]|\x1bO.`)
+	unfinishedAnswer = regexp.MustCompile(`\x1b[\]PX^_]`)
+	anyAnswer        = regexp.MustCompile(`\x1b[\]PX^_][^\x07\x1b]*(?:\x07|\x1b\\)|\x1b\[\?[0-9;]*c`)
@@ terminalColours
+	if len(interrupted) == 0 {
+		putBack(fd, heard)
+	}
 	unix.IoctlSetTermios(fd, ioctlSetTermios, old)
@@ and after the select
-	putBack(fd, heard)
@@ hear, with known := false before the loop
 		if n, err := unix.Select(fd+1, &ready, nil, nil, &pause); n < 1 {
+			if known && err == nil {
+				break
+			}
@@
-		if heard = append(heard, some[:n]...); kindAnswer.Match(heard) {
-			break
-		}
+		heard = append(heard, some[:n]...)
+		known = known || kindAnswer.Match(heard)
@@ putBack
-	typed, _, _ := strings.Cut(string(anyAnswer.ReplaceAll(heard, nil)), "\x1b")
+	typed := string(anyAnswer.ReplaceAll(heard, nil))
+	if unfinishedAnswer.MatchString(typed) || len(typed) > 1000 {
+		return
+	}
```

With it, the passphrase does not show and still reaches the prompt, the 8 lines arrive in order, the 40 lines are dropped whole, and the arrow
arrives as it does at `4c282bf`. In the request's tests, only "with the answer" fails, for the reason in finding 5; its expected line must change.
Two things remain. A key that arrives in the instant between the last read and the first key put back can still come out of order. And the long
paste that is dropped is a limit that Acceptance 11 should name.

### 6. A late answer can add a backslash to a key — minor

**What happens.** An answer can end in two bytes, Escape and `\`. When a late answer arrives during the entry and the `\` comes more than 100 ms after
the Escape, `escape_sequence` (`internal/entry/scripts.go:173`) returns as if the answer were complete. The `\` becomes part of the key.

**How to see it.** `TestProbeWindow`:

```
a late answer, its last byte 150 ms late: sent 33 characters, saved 34, error <nil>: "ky-Rr-synthetic-pasted-0123456789\\"
```

**How bad.** Acceptance 12 says that a late answer "cannot become part of a value". It needs a very unlucky break, and the count is one too high. An
answer cut in its middle is safe: the entry ends and nothing is saved.

**Repair.** End the entry when the `\` does not come: `IFS= read -rs -t 0.1 -k 1 -u 0 _ || sequence=`. I tried it. Nothing was saved, and the
existing entry window and paste tests passed.

### 7. With output sent to `/dev/tty`, the answer always reaches the shell — minor

**What happens.** The shell opens `/dev/tty` for writing only. envctl can ask there, but it cannot read the answer or put keys back.

**How to see it.** `envctl list >/dev/tty`, answered at once, in `TestProbeShell`:

```
next line: $'\033'\]11\;rgb:ffff/ffff/ffff$'\a'$'\033'\[\?1\;2c
```

**How bad.** It happens every time, but few people run envctl this way.

**Repair (judgement).** Ask only when the file is open for reading and writing (`F_GETFL`), and use the basic colours otherwise.

### 8. Ctrl-\ during the question leaves the terminal without echo — minor

**What happens.** The question catches Ctrl-C, but not Ctrl-\. envctl ends before it restores the settings.

**How to see it.** `TestProbeShell`: `exit 2`, then `-echo -icanon`. At `4c282bf`, `list` does not change the settings at all.

**How bad.** An interactive zsh sets its own modes again. A script that goes on reads without echo.

**Repair (judgement).** Add `syscall.SIGQUIT` to the signals in `internal/cli/background.go:41`.

### 9. A late answer shows in the peek window — minor

**What happens.** The peek window turns echo on again before it shows the key's eight characters. An answer after one second is printed under them.

**How to see it.** `TestProbePeek`:

```
"Press Enter to finish. Ctrl-C cancels.\n^[]11;rgb:ffff/ffff/ffff^G^[[?1;2c\n\x1b[2J\x1b[3J\x1b[H...
```

**How bad.** It shows nothing of a key, and the clearing still works. It breaks "the answer never shows" in Acceptance 11.

**Repair (judgement).** Keep echo off until the window ends. `end_peek` already calls `show_typing`.

### 10. On newer Linux systems, typed keys may be lost — minor, judgement only

Linux 6.2 and later can refuse TIOCSTI (`dev.tty.legacy_tiocsti=0`), and `putBack` ignores the error. A passphrase typed during the question of
`envctl load` would then lose its beginning. I had no Linux system to try it on. Repair: test on one, and when the system refuses, say so in
Acceptance 11 or do not ask there.

## What held

- `eval "$(envctl export)"` does not ask, even with `ENVCTL_TUI=always` and a warning to show.
- A finished answer never became part of a key in the entry window: before, inside and after a paste, with both endings, at the menu and at the
  last question. An answer in 8-bit form ended the entry with nothing saved.
- Ctrl-C during the question in the entry window cancels, and nothing is saved.
- The window scripts pass nothing that they heard to another program or a file. The colour figures are checked as hexadecimal before zsh
  calculates with them, so an odd answer cannot run anything.
- In a real terminal program, tmux 3.8a with no window attached, `list` and `backup` worked, and nothing was left at the prompt.

## What I read and ran

- Read: the quality baseline, the request, the whole diff `4c282bf..b4cc0fb`, the spec, `docs/design.md`, the first part of `docs/security.md`, and the
  code around the change: `tui.go`, `run.go`, `delivery.go`, `commands.go`, `passphrase.go`, `load.go`, `remove.go`, `restore_menu.go`,
  `migrate_picker.go`, `entry.go`, `peek.go`, part of `mask.go`, and `internal/entry/scripts.go`.
- Ran: `go vet ./...`, clean. `go test ./internal/cli -run 'Background|Question|Window|Past|Peek|Entry'`, passed. The probe below, at `b4cc0fb`. Earlier
  forms of the passphrase, paste, Ctrl-\ and split-paste probes at `4c282bf`, for the comparisons above. The repairs, where I say so.
- Not run: the full test suite, the acceptance tests, Linux, SSH, and any desktop window. The slow and split answers are played by a test, not by a
  real terminal.

## The probe

```go
package cli

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/rcverse/envctl/internal/store"
)

const answered = saysWhite + saysKind

func after(d time.Duration, input string) menuStep {
	return menuStep{before: func() { time.Sleep(d) }, input: input}
}

func asked(input string) menuStep { return menuStep{wait: backgroundQuestion, input: input} }

// inShell runs a zsh script on one terminal. $ENVCTL in it is envctl with args.
func inShell(t *testing.T, script, args string, steps ...menuStep) string {
	f := inColour(t)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	cmd := ptyCommand(ctx, "/bin/zsh", "-fc", script)
	cmd.Env = append(f.env, "ENVCTL="+os.Args[0], "ENVCTL_TEST_MIGRATE_ARGS="+args)
	screen, _ := driveMenu(t, cmd, steps...)
	return regexp.MustCompile(`\x1b\[[0-?]*[ -/]*[@-~]|\r`).ReplaceAllString(screen, "")
}

func TestProbePassphrase(t *testing.T) {
	f := inColour(t)
	screen, code := f.run("backup --only ONE_KEY --output "+f.home+"/out.age", nil, asked("correct-horse\r"),
		after(150*time.Millisecond, answered), menuStep{wait: "again: ", input: "correct-horse\r"})
	t.Logf("exit %d, passphrase on the screen: %t\n%.60q", code, strings.Contains(screen, "correct-horse"), screen)
}

func TestProbePaste(t *testing.T) {
	for _, tc := range []struct{ lines, before int }{{8, 0}, {40, 40}, {40, 10}} {
		var paste, got string
		for n := range tc.lines {
			paste += fmt.Sprintf("echo line-%02d %s\n", n+1, strings.Repeat("x", 40))
		}
		out := filepath.Join(t.TempDir(), "got")
		cut := tc.before * len(paste) / tc.lines
		inShell(t, `$ENVCTL; sleep 0.5; while IFS= read -r -t 1 line; do print -r -- "$line"; done > `+out, "list", asked(paste[:cut]+answered+paste[cut:]))
		data, _ := os.ReadFile(out)
		for line := range strings.Lines(string(data)) {
			if m := regexp.MustCompile(`^echo line-(\d\d) x{40}\n$`).FindStringSubmatch(line); m != nil {
				got += " " + m[1]
			} else {
				got += " broken"
			}
		}
		t.Logf("%d lines pasted, %d of them before the answer; the shell reads:%s", tc.lines, tc.before, got)
	}
}

func TestProbeShell(t *testing.T) {
	read := `; print -r -- "exit $?"; stty -a | grep -oE -- "-?(icanon|echo) " | sort -u | tr -d "\n"; print "[ready]"; IFS= read -r -t 3 line; print -r -- "next line: ${(q)line}"`
	enter := after(400*time.Millisecond, "\n")
	for _, tc := range []struct {
		label, script, args string
		steps               []menuStep
	}{
		{"left and backspace typed", "$ENVCTL" + read, "list", []menuStep{asked("rm ab\x1b[D\x7f\n" + answered)}},
		{"answer after 1.2 s", "$ENVCTL" + read, "list", []menuStep{asked(""), after(1200*time.Millisecond, answered), enter}},
		{"Ctrl-C, then the answer", "trap : INT; $ENVCTL" + read, "list", []menuStep{asked("\x03"), after(60*time.Millisecond, answered), enter}},
		{"output to /dev/tty", "$ENVCTL >/dev/tty" + read, "list", []menuStep{asked(answered), enter}},
		{"Ctrl-backslash", "$ENVCTL 2>/dev/null" + read, "list", []menuStep{asked("\x1c"), enter}},
		{"a program, answer after 1.2 s", "$ENVCTL", "run --only LOST_KEY,ONE_KEY -- /bin/cat -v", []menuStep{asked(""), after(1200*time.Millisecond, answered+"\n"), after(300*time.Millisecond, "\x04")}},
		{"interactive, answer after 1.2 s", "unset EDITOR; PS1='%% ' exec /bin/zsh -fi", "list", []menuStep{after(300*time.Millisecond, "$ENVCTL\n"), asked(""), after(1200*time.Millisecond, saysDark+saysKind), after(300*time.Millisecond, "echo hello\n"), after(300*time.Millisecond, "exit\n")}},
		{"eval of export, forced structure", `export ENVCTL_TUI=always; eval "$($ENVCTL)"; print "exit $?"`, "export", nil},
	} {
		screen := inShell(t, tc.script, tc.args, tc.steps...)
		t.Logf("%s: asked %t\n%q", tc.label, strings.Contains(screen, "]11;?"), screen[max(0, len(screen)-190):])
	}
}

func TestProbeWindow(t *testing.T) {
	const key = "ky-Rr-synthetic-pasted-0123456789"
	var byHand []menuStep
	for i, c := range key {
		if i == 3 {
			byHand = append(byHand, menuStep{input: answered})
		}
		byHand = append(byHand, after(120*time.Millisecond, string(c)))
	}
	save := []menuStep{after(300*time.Millisecond, "\r"), {wait: "Ctrl-C cancels."}, after(300*time.Millisecond, "\r")}
	for label, steps := range map[string][]menuStep{
		"a paste in two parts, 80 ms apart":        {asked(key[:9] + answered), after(80*time.Millisecond, key[9:])},
		"typed by hand":                            append([]menuStep{asked("")}, byHand...),
		"a late answer, its last byte 150 ms late": {asked(""), {wait: "  Value     ", input: key + strings.TrimSuffix(saysDark, "\\")}, after(150*time.Millisecond, "\\")},
	} {
		got, _ := promptOnATerminal(t, store.Export, nil, append(steps, save...)...)
		t.Logf("%s: sent %d characters, saved %d, error %v: %q", label, len(key), len(got.value), got.err, got.value)
	}
}

func TestProbePeek(t *testing.T) {
	launcher := make(scriptLauncher, 1)
	go (&Entry{launcher: launcher, timeout: 8 * time.Second, poll: 5 * time.Millisecond}).Peek("MY_TOKEN", "abcdefghijkl")
	cmd := ptyCommand(t.Context(), "/bin/zsh", <-launcher)
	cmd.Env = []string{"PATH=/usr/bin:/bin", "TERM=xterm-256color"}
	screen, _ := driveMenu(t, cmd, asked(""), menuStep{wait: "abcd…ijkl"}, after(200*time.Millisecond, answered), after(300*time.Millisecond, "\n"))
	from := strings.Index(screen, "Press Enter")
	t.Logf("%.100q", screen[from:])
}
```

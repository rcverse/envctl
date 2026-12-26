# Review — D-016 T3-2: what changed near keys since the security review

Read at `a908d2f`, against `b4cc0fb`. Reviewer: Claude Opus 5.6, in a throwaway clone, with made-up keys.

## The answer

**Yes, in rare cases. The question can show a key or a passphrase in a gap of less than a millisecond, and can still put text into the shell. The name
field can show a key that comes in pieces.**

- **Show, the question.** What was typed during the question goes back hidden. If one more character then comes in about the next 0.2 ms, before the
  hidden prompt opens, the terminal prints all of it: a passphrase, or a key pasted while `envctl` starts (finding 2).
- **Show, the name field.** A key that arrives all at once does not show. A key that arrives in pieces can show a piece, and one that arrives one
  character at a time shows whole (finding 5).
- **Cut.** I found no way to save a key in part. The entry window kept every key whole. A passphrase can reach its prompt in the wrong order,
  and the second typing then stops the backup (finding 3).
- **Keep.** Neither the question nor the name field keeps a part of a key, apart from the known case of a key that has the form of a name.
- **Into the shell.** The question can still give the shell a paste in the wrong order (finding 3), the end of a long paste (finding 4), or the
  terminal's answer after Ctrl-Z (finding 7). A key pasted just after the name goes to the shell too (finding 6).

The heaviest thing I found is beside the question. **A key pasted at the new menu, one step before the name field, closes the menu at its first
"q". The shell shows the rest and, after a line break, runs it and keeps it in its history (finding 1).** I would repair 1, 2 and 4 before acceptance.

| # | Finding | Seriousness |
|---|---|---|
| 1 | A key pasted at the home menu reaches the shell from its first "q" on | Serious |
| 2 | One more character shows a passphrase, or an early key, that was put back hidden | Medium |
| 3 | What comes while keys go back lands between them | Minor |
| 4 | The end of a paste of more than 1,000 characters reaches the shell alone | Medium |
| 5 | A key that comes in pieces shows in part in the name field | Minor |
| 6 | A key pasted just after the name and Enter shows, and goes to the shell | Minor |
| 7 | After Ctrl-Z during the question, the answer reaches the shell | Minor |
| 8 | After five minutes at "Backup file", the menu loses keys and can pass its own limit | Minor |
| 9 | A request to end envctl at the name field goes back to the menu | Minor |

Unless a finding says otherwise, its output comes from the probe at the end of this file, saved as `internal/cli/review_probe_test.go`:

```
go test ./internal/cli -count=1 -v -run TestProbe
```

## Findings

### 1. A key pasted at the home menu reaches the shell — serious

**What happens.** The menu ignores letters, but `q` and `Q` close it at once (`internal/cli/migrate_picker.go:130`). The rest of the paste stays in
the terminal, and the shell reads it.

**How to see it.** `TestProbeMenu` pastes `ky-Rq7-synthetic-Zz0123456789`, first alone and then with a line break:

```
"[ready]\n7-synthetic-Zz0123456789q\nnext line: 7-synthetic-Zz0123456789q\n"
with a line break: "[ready]\n7-synthetic-Zz0123456789\nnext line: 7-synthetic-Zz0123456789\n"
```

(The last `q` of the first line is the probe's own.) I also did it in a real zsh, with `scripts/play` in a private tmux and a line break at the end:

```
% 7-synthetic-Zz0123456789
zsh: command not found: 7-synthetic-Zz0123456789
```

After that, `grep -c synthetic .zsh_history` in the made-up home gave `1`: the rest of the key was in the shell's history file.

**How bad.** A random key of 40 letters and digits holds a `q` or `Q` about 73 times in 100. The page speaks to people who have never saved a key, and
the name field already expects them to paste it too soon. The same mistake one step earlier has no guard. The key stays on the screen, and with a
line break also in a file. In 0.8.0 there was no menu, and a key pasted at the prompt went to the shell whole.

**Repair.** Follow the rule that the entry window has: what arrives all at once is a paste, not an answer. When more waits behind the `q`, drop the paste
and keep the menu open. I tried it (below): nothing reached the shell in either case, and `q` alone still closes the menu.

### 2. One more character shows what was put back hidden — medium

**What happens.** `putBack` works while echo is off, and that part of the first repair holds. Then `internal/cli/background.go:69` turns echo and line
mode on again, and the hidden prompt or the menu opens a moment later. If a character arrives in that moment, macOS prints everything that waits,
not only that character. That macOS goes through the waiting text again at this point is my inference; the output is what I saw.

**How to see it.** `TestProbePassphraseGap` types `correct-` with the answer, and `horse` and Enter 4 to 7 ms later. `TestProbeHomeGap` pastes a key with
the answer, and types `x` 4 to 7 ms later:

```
19 times: exit 0, passphrase on the screen: false
7 times: exit 1, passphrase on the screen: false
4 times: exit 0, passphrase on the screen: true
```
```
22 times: key on the screen: false
8 times: key on the screen: true
```

Without the extra character, the key showed 0 times in 10.

**How bad.** The effect is that of the first review's finding 1: the passphrase stays in the scrollback, and exit 0 says that the backup was made with it.
The chance is far smaller. I timed the gap before the passphrase prompt in 12 runs: 0.16 to 0.40 ms, and mostly about 0.18. The probe hits it often because its own
timer and envctl's end together, so its counts are not a rate for real use.

**Repair.** For the passphrase prompts, open the hidden prompt first and draw the title inside it. Echo then never comes on in between. I tried it
(below): 0 of 30 showed at 4 to 7 ms, and 0 of 30 at 52 to 58 ms, where the repair of finding 3 moves the gap. For the home page, keep echo off from
before the title until the menu opens, and turn it on again when a signal ends envctl. I did not try that. Without it, the key still showed 7 times in 30
at 52 to 58 ms.

### 3. What comes while keys go back lands between them — minor

**What happens.** `putBack` returns one character at a time. What the terminal sends in that time goes in between or in front.

**How to see it.** `TestProbePasteGap` pastes the lines `one` and `two` with the answer, and `three` and `four` 4.5 to 6.6 ms later. In 18 of 45 runs the
order was wrong. Some of them:

```
6 times: the shell reads ... three four one two
3 times: the shell reads ... one twthree four o
2 times: the shell reads ... othree four ne two
```

In finding 2, the 7 runs with exit 1 are "The two did not match. No backup was made.", most likely for the same reason.

**How bad.** The shell runs lines that nobody typed, and Acceptance 11 says "in its order". But putting 14 characters back took 0.07 to 0.12 ms, so a real
paste must continue in just that instant. The first review named this remainder. The request's list of known limits and Acceptance 11 do not.

**Repair.** When something was typed, wait until nothing has come for 50 ms before it goes back. I tried it (below): 45 of 45 in order. This makes the case
rarer and does not close it, because the same instant then comes 50 ms later. Name it in Acceptance 11 as a limit.

### 4. The end of a long paste reaches the shell alone — medium

**What happens.** More than 1,000 characters are dropped, as the contract says. But envctl stops listening about 5 ms after the answer when the terminal is
quiet. If the paste pauses for longer than that, its beginning is dropped and its end stays for the shell.

**How to see it.** `TestProbeLongPaste` pastes 24 numbered lines, about 1,270 characters, and then 4 more:

```
24 lines, a pause of 0 ms, 4 lines; the shell reads:
24 lines, a pause of 20 ms, 4 lines; the shell reads: 25 26 27 28
```

**How bad.** "Dropped whole" is the known limit, and this is not whole. The comment on `putBack` gives the reason itself: a part "could be another
command". It needs a long paste during the question with a pause in it, which I would expect over SSH and not in a local window (judgement).

**Repair.** After dropping, go on dropping until nothing has come for 50 ms, as the name field and the entry window do. I tried it (below): the shell read
nothing in both cases. A paste of 14 lines with the same pause still arrived whole and in order.

### 5. A key that comes in pieces shows in part in the name field — minor

**What happens.** `typeName` judges each piece alone. After a refusal it drops the rest for only 50 ms and starts an empty field, which does not know that
a key was being pasted. A piece made of capitals, digits and `_` then shows, and so does a piece of one character.

**How to see it.** `TestProbeName`:

```
pieces of 16, 125 ms apart:   ✎ Name: ABCDEFGHJKLMNOPQR7   then: No window opened for ABCDEFGHJKLMNOPQR7.
capitals in the first piece:  ✎ Name: KYSYNTH              then: That looked like a key
one at a time, 5 ms apart:    ✎ Name: ky_synthetic0123456789
```

In the first case the line break of the paste also accepted that piece as the name.

**How bad.** A normal paste comes in one piece: 40 pastes of 19 to 955 characters, each in one write, showed nothing. Pieces come from a "paste slowly" command or a
bad connection, and single characters from a password manager that types for the user (judgement). The person sees it on their own screen.

**Repair.** Drop for 300 ms after a refusal in place of 50. I tried it (below), and the first case showed nothing. The cost: a key press in that time is lost.
The other two cases cannot be told from typing, so add them to the known limit about capitals.

### 6. A key pasted just after the name shows, and goes to the shell — minor

**What happens.** After the name and Enter, `set` opens the entry window and waits. The first window shows what is typed there, and leaves it for the shell.

**How to see it.** `TestProbeName`. Name and key in one piece are refused, and nothing shows. With the key 20 ms after the name:

```
"[ready]\nky-Rq7-synthetic-Zz0123456789\nnext line: ky-Rq7-synthetic-Zz0123456789\n"
```

In the tmux window, with `set` waiting, the pasted key stood in clear text under "A new window is open. Type the value there."

**How bad.** `envctl set NAME` does this in 0.8.0 too; that code did not change. The home page brings newcomers to it, and its text does say that the
key goes into the next window.

**Repair (judgement).** Hide typing while the entry window is open, and drop what came when it closes. That changes `set`, `ask` and `peek`, so the owner
may prefer to put it in `docs/deferrals.md`.

### 7. After Ctrl-Z during the question, the answer reaches the shell — minor

**What happens.** The question catches Ctrl-C and Ctrl-\, but not Ctrl-Z. envctl stops while the answer is on its way, and the shell gets it.

**How to see it.** `TestProbeStop`, with the answer 60 ms later, and then `echo hello`:

```
zsh: command not found: 1
zsh: command not found: 2cecho
```

**How bad.** Acceptance 11 promises this for any answer within a second. The first review named Ctrl-Z under its finding 4. Nobody presses it in the first
milliseconds on purpose, and the answer holds no Enter.

**Repair.** I added `syscall.SIGTSTP` to the signals in `internal/cli/background.go:49`. The answer then stayed out of the shell, but envctl went on and did
not stop. I did not look for the reason, so this repair is not finished. Or name the limit.

### 8. After five minutes at "Backup file", the menu loses keys — minor

**What happens.** `ask` leaves its reader running when the time is up (`readAnswer`, `internal/cli/remove.go`). The menu comes back, and the old reader takes
what is typed there. When it takes a key that the menu has seen coming, the menu waits for another one, past its own limit.

**How to see it.** `TestProbeFileLimit` has a limit of 2 s in place of five minutes. It presses `q` at 2.2 s, and again after 6 more seconds:

```
file field, q at 2.2 s: ended after 8.4 s
name field, q at 2.2 s: ended after 2.4 s
```

An envctl from an earlier form of this probe was still there 34 minutes later, with its limit of 2 s. It waited in `read`, and SIGTERM did not end it.

**How bad.** No key shows. A name typed next can lose its first letters. The user must press keys again to leave, and until then envctl does not end by itself.

**Repair (judgement).** In `ask`, wait with `waits` until a line is there, and only then read it, so that no reader stays behind.

### 9. A request to end envctl at the name field goes back to the menu — minor

**What happens.** `typeName` turns every error into "go back", a signal included (`internal/cli/home.go:352`). After `kill` with SIGTERM at the name field,
the menu came back and envctl ran on until `q`. This was a separate probe that is not in the file below; it counted one menu after the signal.

**How bad.** The terminal is left as it was, as Acceptance 5 asks. A second signal ends envctl.

**Repair (judgement).** Leave envctl when a signal ended the field, and go back only for Enter, Escape, Ctrl-C and the time limit.

## The repairs I tried, for 1, 2 (passphrase), 3, 4 and 5

With them, the whole test suite of `internal/cli` passed, without the acceptance tests.

```diff
diff --git a/internal/cli/background.go b/internal/cli/background.go
index 2fdabf1..3ca128d 100644
--- a/internal/cli/background.go
+++ b/internal/cli/background.go
@@ -83,6 +83,7 @@ func hear(fd int, interrupted chan os.Signal) []byte {
 	var heard []byte
 	some := make([]byte, 256)
 	known, ending, extra := false, false, false
+	var last time.Time
 	for deadline := time.Now().Add(backgroundLimit); time.Now().Before(deadline); {
 		if len(interrupted) > 0 && !ending {
 			deadline, ending = time.Now().Add(100*time.Millisecond), true
@@ -91,7 +92,8 @@ func hear(fd int, interrupted chan os.Signal) []byte {
 		ready.Set(fd)
 		pause := unix.NsecToTimeval(int64(5 * time.Millisecond))
 		if n, err := unix.Select(fd+1, &ready, nil, nil, &pause); n < 1 {
-			if known && backgroundAnswer.Match(heard) || err != nil && err != unix.EINTR {
+			quiet := len(typedIn(heard)) == 0 || time.Since(last) > 50*time.Millisecond // the rest of a paste
+			if known && quiet && backgroundAnswer.Match(heard) || err != nil && err != unix.EINTR {
 				break
 			}
 			continue
@@ -103,7 +105,7 @@ func hear(fd int, interrupted chan os.Signal) []byte {
 		if err != nil || n < 1 {
 			break
 		}
-		heard = append(heard, some[:n]...)
+		heard, last = append(heard, some[:n]...), time.Now()
 		known = known || kindAnswer.Match(heard)
 		if known && !extra {
 			extra = true
@@ -115,11 +117,25 @@ func hear(fd int, interrupted chan os.Signal) []byte {
 	return heard
 }
 
+func typedIn(heard []byte) []byte {
+	return bytes.ReplaceAll(anyAnswer.ReplaceAll(heard, nil), []byte{0}, nil)
+}
+
+// dropPaste drops what comes until nothing has come for a time.
+func dropPaste(fd int, quiet time.Duration) {
+	for rest := make([]byte, 256); waits(fd, quiet); {
+		if n, err := unix.Read(fd, rest); n < 1 || err != nil {
+			return
+		}
+	}
+}
+
 // putBack gives keys typed during the question to whatever reads the terminal next, in their order. An answer
 // never goes back, and neither does a part of what was typed: it could be another command.
 func putBack(fd int, heard []byte) {
-	typed := bytes.ReplaceAll(anyAnswer.ReplaceAll(heard, nil), []byte{0}, nil)
+	typed := typedIn(heard)
 	if unfinishedAnswer.Match(typed) || len(typed) > putBackLimit {
+		dropPaste(fd, 50*time.Millisecond)
 		return
 	}
 	for _, key := range typed {
diff --git a/internal/cli/home.go b/internal/cli/home.go
index 0e60d2e..6801358 100644
--- a/internal/cli/home.go
+++ b/internal/cli/home.go
@@ -16,7 +16,6 @@ import (
 	"github.com/rcverse/envctl/internal/entry"
 	"github.com/rcverse/envctl/internal/render"
 	"github.com/rcverse/envctl/internal/store"
-	"golang.org/x/sys/unix"
 )
 
 // Keys are managed on a Mac, so other systems keep the help page.
@@ -342,11 +341,7 @@ func (h homePage) typeName() (name, refused string) {
 			return typed != text
 		}
 		// The rest of a paste must not show either, once the terminal is as it was.
-		for rest := make([]byte, 256); waits(fd, 50*time.Millisecond); {
-			if n, err := unix.Read(fd, rest); n < 1 || err != nil {
-				break
-			}
-		}
+		dropPaste(fd, 300*time.Millisecond)
 		return true
 	})
 	if err != nil {
diff --git a/internal/cli/migrate_picker.go b/internal/cli/migrate_picker.go
index b4d89b2..be1cfa0 100644
--- a/internal/cli/migrate_picker.go
+++ b/internal/cli/migrate_picker.go
@@ -127,6 +127,10 @@ func readKeys(stdin *os.File, timeout time.Duration, quits string, show func(),
 				continue
 			}
 		}
+		if key == keyOther && strings.IndexByte(quits, char) >= 0 && lineWaiting(fd) {
+			dropPaste(fd, 50*time.Millisecond) // more at once is a paste, not an answer
+			continue
+		}
 		if key == keyQuit || strings.IndexByte(quits, char) >= 0 && key == keyOther {
 			return errMenuStopped
 		}
diff --git a/internal/cli/passphrase.go b/internal/cli/passphrase.go
index 70ed980..ce97046 100644
--- a/internal/cli/passphrase.go
+++ b/internal/cli/passphrase.go
@@ -20,11 +20,14 @@ func promptArchivePassphrase(command, title string, confirm bool, stdin *os.File
 	if stdin == nil || !term.IsTerminal(int(stdin.Fd())) {
 		return "", exit.New(exitUsage, "%s requires a real terminal for passphrase entry", command)
 	}
+	prompt := state.typing(stdout, "Passphrase: ", "Passphrase")
 	if state.enabled {
-		state.page.Title(command, title)
+		// The title asks for the background, and typing stays hidden from there to the prompt.
+		show, page := prompt.show, state.page.On(rawLines{stdout})
+		prompt.show = func() error { page.Title(command, title); return show() }
 	}
 	deadline := time.Now().Add(timeout)
-	passphrase, err := readMaskedLine(command, stdin, state.typing(stdout, "Passphrase: ", "Passphrase"), deadline)
+	passphrase, err := readMaskedLine(command, stdin, prompt, deadline)
 	if err != nil {
 		return "", err
 	}
```

## What held

- **The repairs of the first review.** A passphrase typed during the question stays hidden, apart from finding 2. A paste reaches the shell in order, apart
  from findings 3 and 4. The arrows stay. `> /dev/tty` is not asked. Ctrl-C and Ctrl-\ leave the terminal as it was.
- **The entry window.** `TestProbeWindow` sent keys around the question in seven ways: with every kind of character, typed by hand across the time limit, with
  answers cut in two at the limit, and with 4,000 characters. Each was saved whole and unchanged, and none showed.
- **The name field prints only checked text.** What it refuses is not in its message. A late answer from the terminal is refused there like a key, together with what was
  typed of the name, and the menu ignores it. In both cases nothing of it reached the shell.
- **What a step hands on.** A name passes `ValidateName`. A file goes on as an absolute path or with `./` in front, and stands quoted in the command to copy.
  Nothing goes through a shell.
- **The tests of the name field can fail.** With the refusal turned off, five cases of `TestHomeNameField` failed. With the dropping turned off, two did.
- **Peek (judgement).** After the question, echo is on for the time that two `stty` commands take (`internal/entry/scripts.go`, `peekBody`). A late answer in just that
  time would show until the window clears. It shows nothing of a key.

## What I read and ran

- Read: the quality baseline, the request, the first review, the spec, the log, the diff `b4cc0fb..HEAD` of the files that the request names, `home.go`, and
  the three test files. Around them: `passphrase.go`, `entry.go`, `load.go`, parts of `remove.go`, `commands.go`, `backup.go`, `restore.go` and
  `internal/render/page.go`, and `internal/store/validate.go`.
- Ran at `a908d2f`: `go vet ./internal/cli`, clean. The tests for the background, windows, pastes, peek, entry and home, passed. The probe below, and earlier forms
  of it. The timing of finding 2, with temporary lines in `background.go` and `passphrase.go`. `scripts/play` in a private tmux 3.8a with no window attached.
- Ran with the repairs: the probe, and all tests of `internal/cli` without the acceptance tag.
- Not run: the acceptance tests, Linux, SSH, Ghostty, Terminal.app, and any desktop window. Pauses and slow answers are played by a test, not by a real
  connection.

## The probe

```go
package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/rcverse/envctl/internal/store"
)

const (
	answered = saysWhite + saysKind
	fake     = "ky-Rq7-synthetic-Zz0123456789"
	thenRead = `; print "[ready]"; IFS= read -r -t 3 line; print -r -- "next line: ${(q)line}"`
)

var codes = regexp.MustCompile(`\x1b\[[0-?]*[ -/]*[@-~]|\r`)

func ms(n float64, input string) menuStep {
	return after(time.Duration(n*float64(time.Millisecond)), input)
}

// inShell runs a zsh script on one terminal. $ENVCTL in it is envctl with args.
func inShell(t *testing.T, env []string, script, args string, steps ...menuStep) string {
	cmd := ptyCommand(t.Context(), "/bin/zsh", "-fc", script)
	cmd.Env = append(env, "ENVCTL="+os.Args[0], "ENVCTL_TEST_MIGRATE_ARGS="+args)
	screen, _ := driveMenu(t, cmd, steps...)
	return codes.ReplaceAllString(screen, "")
}

func atHome(t *testing.T, steps ...menuStep) string {
	return inShell(t, append(healthy(t).env, "ENVCTL_TERMINAL=none", "ENVCTL_TEST_MIGRATE_COLUMNS=80"), "$ENVCTL"+thenRead, "", steps...)
}

func from(screen, mark string) string {
	screen = screen[strings.Index(screen, mark):]
	return screen[:min(len(screen), 330)]
}

func tally(t *testing.T, count map[string]int) {
	for what, n := range count {
		t.Logf("%d times: %s", n, what)
	}
}

// 1: a key at the menu.
func TestProbeMenu(t *testing.T) {
	t.Logf("%q", from(atHome(t, press(fake), ms(1000, "q"), ms(500, "\n")), "[ready]"))
	t.Logf("with a line break: %q", from(atHome(t, press(fake+"\r"), ms(1000, "q"), ms(500, "\n")), "[ready]"))
}

// 2 and 3: what comes a few ms after the answer, when something was typed during the question.
func TestProbePassphraseGap(t *testing.T) {
	count := map[string]int{}
	for i := range 30 {
		f := inColour(t)
		screen, code := f.run("backup --only ONE_KEY --output "+f.home+"/out.age", nil, menuStep{wait: backgroundQuestion, input: "correct-" + answered}, ms(4+float64(i)/10, "horse\r"), menuStep{wait: "again: ", input: "correct-horse\r"})
		count[fmt.Sprintf("exit %d, passphrase on the screen: %t", code, strings.Contains(screen, "correct-horse"))]++
	}
	tally(t, count)
}

func TestProbeHomeGap(t *testing.T) {
	count := map[string]int{}
	for i := range 30 {
		f := inColour(t)
		screen, _ := f.run("", nil, menuStep{wait: backgroundQuestion, input: fake + answered}, ms(4+float64(i)/10, "x"), menuStep{wait: "--help"}, ms(200, "q"))
		count[fmt.Sprintf("key on the screen: %t", strings.Contains(screen, fake))]++
	}
	tally(t, count)
}

func TestProbePasteGap(t *testing.T) {
	count := map[string]int{}
	for i := range 45 {
		screen := inShell(t, inColour(t).env, `$ENVCTL; sleep 0.1; print -n "[read]"; while IFS= read -r -t 0.2 line; do print -rn -- " $line"; done; print "[end]"`, "list",
			menuStep{wait: backgroundQuestion, input: "one\ntwo\n" + answered}, ms(4.5+0.15*float64(i%15), "three\nfour\n"))
		_, got, _ := strings.Cut(screen, "[read]")
		count["the shell reads "+strings.ReplaceAll(got, "\n", "")]++
	}
	tally(t, count)
}

// 4: a paste of more than 1,000 characters that pauses.
func TestProbeLongPaste(t *testing.T) {
	line := func(n int) string { return fmt.Sprintf("echo line-%02d %s\n", n+1, strings.Repeat("x", 40)) }
	for _, pause := range []float64{0, 20} {
		var first, rest, got string
		for n := range 28 {
			if n < 24 {
				first += line(n)
			} else {
				rest += line(n)
			}
		}
		f := inColour(t)
		out := filepath.Join(f.home, "got")
		inShell(t, f.env, `$ENVCTL; sleep 0.5; while IFS= read -r -t 1 line; do print -r -- "$line"; done > `+out, "list", menuStep{wait: backgroundQuestion, input: answered + first}, ms(pause, rest))
		data, _ := os.ReadFile(out)
		for _, m := range regexp.MustCompile(`(?m)^echo line-(\d\d) x{40}$`).FindAllStringSubmatch(string(data), -1) {
			got += " " + m[1]
		}
		t.Logf("24 lines, a pause of %v ms, 4 lines; the shell reads:%s", pause, got)
	}
}

// 5 and 6: the name field.
func TestProbeName(t *testing.T) {
	var single []menuStep
	for _, c := range "ky_synthetic0123456789" {
		single = append(single, ms(5, string(c)))
	}
	leave := []menuStep{ms(600, "\x03"), ms(300, "q"), ms(500, "\n")}
	for _, tc := range []struct {
		label string
		steps []menuStep
	}{
		{"pieces of 16, 125 ms apart", []menuStep{ms(0, "ky-synthetic-012"), ms(125, "ABCDEFGHJKLMNOPQ"), ms(125, "R7\r")}},
		{"capitals in the first piece", []menuStep{ms(0, "KYSYNTH"), ms(20, "etic-0123456789")}},
		{"one at a time, 5 ms apart", single},
		{"name and key in one piece", []menuStep{ms(0, "MY_KEY\r"+fake+"\r")}},
		{"name, then key 20 ms later", []menuStep{ms(0, "MY_KEY\r"), ms(20, fake+"\r")}},
	} {
		t.Run(tc.label, func(t *testing.T) {
			t.Parallel()
			screen := atHome(t, append(append([]menuStep{press("\r"), {wait: "Name: "}}, tc.steps...), leave...)...)
			t.Logf("%q\n%q", from(screen, "Name: "), from(screen, "[ready]"))
		})
	}
}

// 7: Ctrl-Z during the question.
func TestProbeStop(t *testing.T) {
	screen := inShell(t, inColour(t).env, "unset EDITOR; PS1='%% ' exec /bin/zsh -fi", "list", ms(300, "$ENVCTL\n"), menuStep{wait: backgroundQuestion, input: "\x1a"}, ms(60, answered), ms(300, "echo hello\n"), ms(300, "fg\n"), ms(1500, "exit\n"))
	t.Logf("%q", regexp.MustCompile(` {20,}`).ReplaceAllString(from(screen, "suspended"), " "))
}

// 8: the file field after its limit of five minutes, here 2 s.
func TestProbeFileLimit(t *testing.T) {
	for label, steps := range map[string][]menuStep{
		"file": {press(strings.Repeat(arrowDown, 2) + "\r"), {wait: "Backup file: "}},
		"name": {press("\r"), {wait: "Name: "}},
	} {
		f := healthy(t)
		os.WriteFile(f.store.NamesPath(), []byte("envctl-index v1\n"), 0o600)
		os.RemoveAll(f.keychain)
		steps = append(steps, press(""), ms(200, "q"), ms(6000, "q"), ms(200, "q"), ms(200, "q"), ms(200, "\n"))
		screen := inShell(t, append(f.env, "ENVCTL_TEST_MIGRATE_TIMEOUT=2s"), `typeset -F SECONDS; $ENVCTL; print "ended after $SECONDS s"`+thenRead, "", steps...)
		t.Logf("%s field, q at 2.2 s: %.24s", label, from(screen, "ended after"))
	}
}

// What held: the entry window.
func TestProbeWindow(t *testing.T) {
	const odd = "a*b?c[d]e\\f$g\"h'i~j#k%l&m(n)o{p}q|r;s<t>u`v!w^x=y -z:,./@+_0"
	const key = "ky-Rr-synthetic-pasted-0123456789"
	var byHand []menuStep
	for _, c := range key {
		byHand = append(byHand, ms(70, string(c)))
	}
	for label, tc := range map[string]struct {
		want  string
		early string
		more  []menuStep
	}{
		"every kind of character, early": {odd, odd + answered, nil},
		"every kind of character, round": {odd, odd[:20] + saysDark + odd[20:40] + saysKind + odd[40:], nil},
		"typed by hand, never an answer": {key, "", byHand},
		"half a colour before the limit": {key, "ky-Rr-", []menuStep{ms(970, "\x1b]11;rgb:ff"), ms(60, "ff/ffff/ffff\x07"+saysKind+key[6:])}},
		"half a kind before the limit":   {key, "ky-Rr-", []menuStep{ms(970, "\x1b[?1"), ms(60, ";2c"+key[6:])}},
		"kind, key, colour":              {key, saysKind + key[:12] + saysWhite + key[12:], nil},
		"4,000 characters":               {strings.Repeat("k0", 2000), strings.Repeat("k0", 2000) + answered, []menuStep{ms(1500, "")}},
	} {
		t.Run(label, func(t *testing.T) {
			t.Parallel()
			steps := append([]menuStep{{wait: backgroundQuestion, input: tc.early}}, tc.more...)
			got, screen := promptOnATerminal(t, store.Export, nil, append(steps, ms(300, "\r"), menuStep{wait: "Ctrl-C cancels."}, ms(300, "\r"))...)
			t.Logf("sent %d, saved %d, the same: %t, shown: %t", len(tc.want), len(got.value), got.value == tc.want, strings.Contains(screen, "synthetic") || strings.Contains(screen, "rgb:"))
		})
	}
}
```

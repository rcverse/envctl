# Review reply: D-017, `2204cc5` to `574779d`

## The critic's question

**Can a key typed or pasted in the first window, while `set`, `ask` or `peek` waits, still show, stay, or reach the shell?**

In ordinary use, no. I ran 34 endings, `set` and `ask` in a real bash and `peek` in a real zsh, with one key and with 1,860 characters: saved
(`set` and `ask`), time ran out, Ctrl-C, Ctrl-\\, SIGTERM and SIGHUP. No key showed, none reached the shell, the settings came back and no folder stayed. Ctrl-Z, `fg` and a second
paste were clean too, in both shells and inside a script.

There is one path I would repair before acceptance. A key that is pasted a moment before typing is hidden is kept, and envctl gives it back
at every end. After **Ctrl-C**, the new version hands that key to the shell, which runs it as a command and keeps it in its history. 0.8.0
threw it away. The same fault lets other pasted commands run after Ctrl-C (finding B1).

A few narrow moments also leave a key visible: before the hold begins, while the key is being saved, and in rare pauses (B2 to B4).

## Findings

| | Finding | Seriousness | Known from |
|---|---|---|---|
| B1 | After Ctrl-C, Ctrl-\\ or Ctrl-Z, what waited goes to the shell and runs. In 0.8.0 it was dropped | **High** | runs, old and new |
| A1 | While the window is still opening, Ctrl-Z is lost, and Ctrl-C after a long paste has to wait | **Medium** | runs, old and new |
| A2 | After a forced kill, Ctrl-Z stays off in that zsh window | **Medium** | runs, old and new |
| B2 | Typing still shows just before the hold, and while the key is being saved | Low | runs |
| B3 | A slow paste that starts just as the wait ends still leaks its tail | Low | runs |
| B4 | Two rare pauses leave typing visible while envctl waits | Low | runs |
| A3 | Two ends can hang: while a key repeats, and when the window's value never comes | Low | runs |
| A4 | Three contract lines have no test that fails | Low | planted faults |
| A5 | Two demonstrations say more than they show | Low | runs |

**How I ran them.** "Old" and "0.8.0" mean the code at `2204cc5`, and "new" means `574779d`. I built both with `-tags acceptance` and drove real shells on a made-up terminal, with made-up keys and the
Keychain stand-in. In a scratch copy, the stand-in for the window can take longer to open, and the Keychain stand-in can answer more
slowly. I say where I used that. The scripts are in `work/`, beside the clone.

I tried repairs for B1, B3 and A1 in a scratch copy. The failing cases then passed, and so did the first-window and entry tests.

## Part A: the contract

### A1. While the window is opening, Ctrl-Z is lost and Ctrl-C can have to wait. Medium

**What happens.** `open` in `internal/cli/entry.go` starts the launch and waits for it without reading the terminal. When the launch is over it
calls `first.drop()`, which reports a Ctrl-Z, but nobody uses that answer. So:

- A Ctrl-Z pressed during the opening does nothing. A second one, later, works.
- After a long paste the terminal's queue is full, so Ctrl-C cannot get in until the launch is over.

Contract items 2 and 6 promise both keys. In 0.8.0 Ctrl-Z worked here.

**How to see it** (the stand-in window takes 1.5 s, then 4 s, to open):

```
old Ctrl-Z during launch: suspended = True
new Ctrl-Z during launch: suspended = False
new 31 characters then Ctrl-C during a 4 s launch: envctl gone 0.4 s after the paste began
new 1860 characters then Ctrl-C during a 4 s launch: envctl gone 4.2 s after the paste began
```

**How bad.** No key leaks. The user presses a key and nothing happens. The real opening time decides how often; I did not measure it.

**Repair, tried.** Take a turn of the wait while the window opens. Both cases then work (Ctrl-Z suspends; Ctrl-C ends it in 0.7 s).

```go
for opening := true; opening; {
	select {
	case err := <-launched:
		if err != nil {
			return err
		}
		opening = false
	case <-time.After(e.poll):
	}
	if first.tend() {
		return errEntryStopped
	}
}
```

### A2. After a forced kill, Ctrl-Z stays off in that zsh window. Medium

**What happens.** The hold turns off the terminal's Ctrl-Z and Ctrl-Y keys. If envctl is killed with SIGKILL, it cannot turn them on again.
zsh brings back echo but keeps the two keys off, for every later program in that window. bash brings back everything.

The same happens in zsh without a kill, if envctl writes to a pipe that has closed. With `envctl --tui set A_KEY | head -1`, one key typed
in the first window makes envctl write its ⚠ line, and that write ends it. In 0.8.0 envctl went on waiting.

**How to see it.** Compare `stty -a` before and after, then try Ctrl-Z on `sleep 3`:

```
SIGKILL old zsh:      changed=[]                                     Ctrl-Z suspends the next program=True
SIGKILL new zsh:      changed=[('^Y','<undef>'), ('^Z','<undef>')]   Ctrl-Z suspends the next program=False
SIGKILL new bash:     changed=[]                                     Ctrl-Z suspends the next program=True
closed pipe new zsh:  changed=[('^Y','<undef>'), ('^Z','<undef>')]   Ctrl-Z suspends the next program=False
```

**How bad.** Forced kills are rare, and `stty susp '^Z' dsusp '^Y'` or a new window repairs it. But the brief says "However the command ends, your
terminal shows what you type again, exactly as before". Decision 4 records only that typing shows again.

**Repair.** At least correct Decision 4, tell the owner, and add the `stty` line to `docs/troubleshooting.md`. For the closed pipe, catch SIGPIPE
during the hold. Leaving the Ctrl-Z key alone would remove the cause: envctl would catch the suspend signal, give the terminal back and
stop itself with SIGSTOP. That needs care where no shell could start it again. I did not try it.

### A3. Two ends can hang. Low

**What happens.**

- `release` drops input until the terminal is quiet, with no limit. While a key repeats, SIGTERM does not end envctl.
- After the window reports its result, `waitEntryValue` does not look at signals. If the value never comes, Ctrl-C does nothing until the
  five-minute limit.

Contract item 5 promises that these signals end envctl.

**How to see it:**

```
old: a key repeats, SIGTERM: ended=True  after 0.0 s
new: a key repeats, SIGTERM: ended=False after 4.0 s   (I stopped looking then)
old: result written, no value, Ctrl-C: alive after 4 s = False
new: result written, no value, Ctrl-C: alive after 4 s = True
```

**How bad.** Both are unlikely. For the second I wrote the result file by hand; I know no ordinary way to get there.

**Repair.** After a signal, stop dropping after about 2 seconds and flush the queue. Let `waitEntryValue` also wait on `first.stops`.

### A4. Three contract lines have no test that fails. Low

I planted three faults with `scripts/plant-faults` and ran the first-window tests. None was caught:

| Fault | Contract line |
|---|---|
| Take a signal that was ignored at the start | 5: "A signal ignored at the start stays ignored" |
| Throw away what waited whenever a signal ends envctl | 3: tested only for a saved key |
| No quiet time when nothing was typed before the end | 2: the end of a paste |

The product does keep the first promise: with Ctrl-C ignored at the start, both versions ignored it. The second gap is why B1 was not seen.

**Repair.** One test for each. The test under B1 covers the second.

### A5. Two demonstrations say more than they show. Low

- **"Two commands sent together: the second runs afterwards, in both versions."** This is true after a save. After Ctrl-C or Ctrl-Z the
  versions differ (B1).
- **"The settings afterwards are as before in all eleven."** The tests take one flag, `pendin`, out of the comparison (`aroundWindow` in
  `internal/cli/first_window_test.go`). Right after `--no-tui set` the old version leaves it off and the new one leaves it on. It means "read
  the waiting text again", and in an interactive shell it was gone at the next prompt. It is harmless, but the claim should say so.

**Repair.** Change the two sentences before the owner reads them.

### The four questions in short

1. **Does the product keep the contract?** Yes in the ordinary cases. Not for Ctrl-Z during the opening (A1), nor in the two hanging ends (A3).
2. **Does the contract deliver the brief?** Two gaps. "As today" in call 1 is not true after Ctrl-C (B1). "However the command ends" is not true
   after a forced kill in zsh (A2).
3. **Do the demonstrations show what they say?** See A4 and A5.
4. **Would the owner be surprised?** Yes, by B1 and A2.

The contract also names `docs/product.md`, `docs/design.md` and `docs/deferrals.md`. They are not changed yet. I take that as work for the close.

## Part B: the critic

### B1. After Ctrl-C, Ctrl-\\ or Ctrl-Z, what waited goes to the shell and runs. High

**What happens.** When the hold begins, envctl takes out what was already waiting and keeps it in `ahead`. `release` puts it back at every end.
In 0.8.0 the text stayed in the terminal, and the terminal itself throws waiting text away at Ctrl-C, Ctrl-\\ and Ctrl-Z. So the change brings
back what those keys used to discard. This has two results.

**A key reaches the shell and its history.** The user starts `envctl set A_KEY` and pastes the key too early, before typing is hidden. They see
it on the screen and press Ctrl-C.

```
old bash: shell ran the key = False; key in history = False
new bash: shell ran the key = True;  key in history = True
old zsh:  shell ran the key = False; key in history = False
new zsh:  shell ran the key = True;  key in history = True
```

The new version, in bash:

```
PROMPT> envctl set A_KEY
ky-synthetic-pasted-0123456789
  ✎ A new window is open. Type the value there.
PROMPT> ky-synthetic-pasted-0123456789
bash: ky-synthetic-pasted-0123456789: command not found
```

**Ctrl-C no longer stops a pasted list of commands.** I sent three lines together, then one Ctrl-C:

```
old: envctl still waits for = None
new: envctl still waits for = ['B_KEY']      (the second command opened its own window)
```

After Ctrl-Z, the next command runs while the first is suspended. In 0.8.0 it did not.

**How to see it.** Add this test to `internal/cli`. It fails at `574779d` and passes with the repair.

```go
func TestCtrlCDropsWhatWaited(t *testing.T) {
	r := newFirstWindow(t, "set NEW_KEY", "print '[go]'; sleep 0.3; "+aroundWindow)
	screen, _ := driveMenu(t, r.cmd, menuStep{wait: "[go]", input: pastedKey + "\n"}, r.opened(""), after(100*time.Millisecond, "\x03"))
	if strings.Contains(screen, "next line:") {
		t.Errorf("after Ctrl-C the shell gets what waited:\n%s", screen)
	}
	r.restored(screen)
}
```

**How bad.** Ctrl-C is what a careful user presses after a wrong paste, and here it makes things worse than before the change. The early moment
is short (see B2), which limits how often a key is caught in it. For the shell runs I made the Keychain stand-in slower, so that the paste
landed in time. The list of commands needs no such timing.

**Repair, tried.** Do what the terminal did. Forget `ahead` in `pause`, and in `end` after SIGINT or SIGQUIT, before `release`:

```go
// forget drops what waited before, as the terminal itself does at Ctrl-C, Ctrl-\ and Ctrl-Z.
func (w *firstWindow) forget() {
	if w.before.Lflag&unix.NOFLSH == 0 {
		w.ahead = nil
	}
}
```

After a save the second command still ran, as ruled. Contract item 3 and the sentence in `docs/usage.md` ("Commands you pasted together with this one
still run afterwards") need "unless you press Ctrl-C or Ctrl-Z". **The owner should confirm this**, because call 1 was ruled without this case.
I recommend it: the call says "as today", and this is what today does.

### B2. Typing still shows just before the hold, and while the key is being saved. Low

**What happens.** `Prompt` begins the hold after envctl has looked in the Keychain, and ends it before the key is stored. A paste in either gap
shows, and the shell runs it afterwards. From the home page, a key pasted right after the name does the same.

**How to see it.** Time from Enter until typing is hidden, and from the end of the wait until the receipt, with the programs started once before:

```
stand-in Keychain as it is:           0.030 to 0.032 s before;  0.107 to 0.119 s after
0.05 s added to each Keychain call:   0.094 to 0.102 s before;  0.309 to 0.334 s after
```

**How bad.** It is no worse than 0.8.0, and the contract promises only the wait. The gaps are short. A Keychain that waits to be unlocked would
make the first one long; that is my judgement, not a run.

**Repair.** Begin the hold before the first Keychain lookup, and end it after the key is stored. If the owner prefers it as it is, one line in the
contract should say so.

### B3. A slow paste that starts just as the wait ends still leaks its tail. Low

**What happens.** `release` waits 300 ms for more of a paste only if `drop` saw typing in the last second. A paste that starts after the last `drop` gets
50 ms. Its first piece is dropped, and the next piece shows.

**How to see it.** Pieces 120 ms apart, started within 50 ms after the window's script ended: part of the key showed in 4 of 6 runs.

**Repair, tried.** Once anything has been dropped at the end, wait 300 ms for the rest. Then 0 of 6.

```go
if waits(w.fd, quiet) {
	dropPaste(w.fd, 300*time.Millisecond)
}
```

### B4. Two rare pauses leave typing visible while envctl waits. Low

**What happens.**

- Another program stops envctl with SIGSTOP or SIGTSTP, and the user types `fg`. The shell has turned echo on, but envctl still believes that it
  holds the terminal (`held`). A paste then shows. This happened in bash and zsh.
- envctl is the terminal's own program, with no shell that could start it again. Ctrl-Z cannot stop it, and typing shows for about 0.2 s. A
  paste 0.35 to 0.5 s after Ctrl-Z showed. One at 0.3 s or at 0.55 s did not.

**How bad.** Both need unusual steps. In the first case the shell did not get the key.

**Repair.** In each turn of the wait, read the settings again and hide typing if echo is back on. I would accept the second case, with one line in the
contract.

## What I did not check

- **Real windows.** I opened none, and I did not use the real Keychain.
- **Ctrl-C right after Enter, with the real `open`.** `open` now survives that Ctrl-C, and envctl removes the folder at once. A window could then open on a
  script that is gone, and could not say that nothing is saved. I suggest the owner tries this once in the real-window test. A window that was
  already open does say so; I ran that for `set` and `peek`.
- The full suites, `scripts/compare-plain`, the 22 planted faults and the captures of the eleven cases. I did not rerun or see them.
- Linux, fish, tmux and a real SSH connection.
- Copies of dropped keys in envctl's own memory. I saw nothing in the code that writes them to a file.

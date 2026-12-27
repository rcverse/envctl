# D-018 T3: security review of `envctl set` in the user's own terminal

Range read: `e18b9a5..75b8cfa`. Made-up keys and the stand-in Keychain only. The clone is unchanged.

## The answer

**Yes, in three cases that I could produce, and each breaks the brief or the contract.** All three need unusual timing or a stop from outside. In ordinary use I found no way
for the key to show, stay, or reach the shell or a file.

- **Show:** after a stop from outside and `fg` while the Keychain waits, typing is visible (finding 1).
- **Reach the shell:** the rest of a slow marked paste does, when a signal ends `set` at any step, or when time runs out at the menu or at the save question (finding 2). A
  key of more than 1,000 characters that comes less than a millisecond after the name on the home page also does (finding 3).
- **Stay, or reach a file:** I found no case. The script passes the key only through zsh built-ins and the socket, and the status file holds fixed words. I read this in the
  code, and the change's own test for files and arguments passes.

A fourth case follows the contract, but the owner should know it: a key pasted before envctl has hidden typing shows, and runs as a command after the save (finding 4).

| | Finding | Verdict | How likely |
| --- | --- | --- | --- |
| 1 | A stop and `fg` while the Keychain waits leaves typing visible | must-fix | low: another program has to stop envctl |
| 2 | A slow marked paste reaches the shell after a signal, or after the time limit at two steps | must-fix | low: needs pauses over 0.3 s, or a paste that goes on for over 2 s after a signal |
| 3 | A long key right behind the name on the home page shows and goes to the shell | must-fix | very low: a gap of 0.1 to 0.2 ms did it, and 0.5 ms or more did not |
| 4 | A key pasted before typing is hidden | noted | the contract allows it |
| 5 | A key pasted in the first terminal while a long list of commands waits | noted | settled in the log, but `docs/security.md` says otherwise |
| 6 | Ctrl-C does not work behind a long paste while the Keychain waits | noted | |
| 7 | Ctrl-C while the Keychain saves prints a line that the log says is not printed | noted | |
| 8 | A timer process stays after a signal in the middle of a marked paste | noted | |
| 9 | Escape at the value is a refusal, and the log says that it cancels | noted | |
| 10 | Two guards have no test that notices their loss | noted | |

## Must-fix

### 1. After a stop from outside and `fg` while the Keychain waits, typing is visible
`internal/cli/own_terminal.go`, `watch`. Breaks acceptance 4: "Typing is hidden from before the first question until the receipt or refusal."

`ask` listens for SIGCONT and hides typing again. `watch`, which covers the time before the first question and the time of the save, waits for the four ending signals only.
After `fg` the shell has turned typing on, and nothing turns it off until the script starts, or at all during the save.

I ran `set` in an interactive shell with a Keychain that waits 5 seconds, sent SIGSTOP to envctl, typed `fg`, then typed a second made-up key:

```
hidden first: ECHO off, ICANON off
after fg: ECHO on, ICANON on
== before the first question
'mk-second-key-0000'
== while it saves
'mk-second-key-0000'
```

The same steps in the repository's own test harness fail in both places:

```go
steps = append(steps, menuStep{before: r.keychainWaits}, r.sends("", syscall.SIGSTOP), menuStep{wait: "suspended"},
    typed("fg\n"), menuStep{wait: "continued"}, typed("ky-second"), typed("\x03"), typed("exit\n"))
```
```
--- FAIL: .../before_the_question   "continued  $ENVCTL\nky-second^C✦ ENVCTL / ERROR ..."
--- FAIL: .../while_it_saves        "continued  $ENVCTL\nky-second^C  ✗ Your Keychain did not take NEW_KEY (code -1)..."
```

Stops at the menu, the value and the question are right: with SIGSTOP and SIGTSTP nothing showed, and the settings afterwards were the same.

**Proposal:** let `watch` also listen for SIGCONT and call `hide`, as `ask` does. Extend `TestAStopFromOutsideWhileSetAsks` with the two Keychain waits.

### 2. A slow marked paste reaches the shell when a signal or the time limit ends `set`
`internal/entry/scripts.go`, `end_entry`; `internal/cli/own_terminal.go`, `ask`; `internal/cli/first_window.go`, `release`. Breaks the brief ("nothing of it reaches your
shell, however the command ends") and acceptance 4 ("The rest of a paste is dropped at every end").

`75b8cfa` drops a marked paste to its end when the paste itself stops the entry. Other ends are not covered, for three reasons:
- `end_entry` looks at `pasting`, which only `read_masked` sets. At the menu and at the question a paste is read by `skip_paste`, and `end_entry` does not know about it.
- After a signal, `ask` kills the script after 1 second, while `skip_paste` can need longer.
- `release` then waits for a pause of 0.3 seconds only, and after a signal it stops waiting after 2 seconds even if the paste still comes.

A marked paste in parts 600 ms apart, which is the gap that `TestAMarkedPasteIsDroppedToItsEnd` uses:

| Ended by | Menu | Value | Question |
| --- | --- | --- | --- |
| SIGTERM | reaches the shell | reaches the shell | reaches the shell |
| SIGINT from outside | not run | reaches the shell | not run |
| Time ran out | reaches the shell | dropped | reaches the shell |

```
== TERM, at the menu
zsh: command not found: mk-part-1mk-part-2mk-part-3mk-part-4mk-part-5
== TERM, at the value
zsh: command not found: mk-part-3mk-part-4mk-part-5
== TERM, value, 200 ms apart for 4 s
zsh: command not found: mk-part-16mk-part-17mk-part-18mk-part-19
== time runs out, menu
zsh: command not found: mk-part-3mk-part-4mk-part-5mk-part-6mk-part-7
```

What reaches the shell is shown, and a line break at the end of the paste runs it.

To repeat it, take that test, send SIGTERM (`r.sends("", syscall.SIGTERM)`) after the first part in place of the tab, and send four more parts. For the time limit, use
`ENVCTL_TEST_WINDOW_LIMIT=1500ms` and start the paste at the menu or the question.

Two limits of the drop itself, also shown by running them: a refused paste whose parts are 1.6 seconds apart reaches the shell, and so does one at the menu whose opening
mark comes in two parts, with later parts 0.4 seconds apart, because Escape alone cancels. Judgement: the first is a limit you may accept, but "dropped to its end" is true only for pauses under about a second.

**Proposal:** give the rule one home in Go. `release` could look for the closing mark in what it drops, and wait longer for it when a paste is open. The script would have to say
that a paste is open, for example by a word in the status file. If you accept a limit after a signal, write it in the contract.

### 3. On the home page, a long key right behind the name shows and goes to the shell
`internal/cli/own_terminal.go`, `hold` and `setHere`. Breaks the brief: "nothing of it reaches your shell."

When 1,000 characters or more wait, `hold` leaves them all and a window asks. That is right for commands pasted with `set`. On the home page nothing that waits is a command,
and `setHere` says so and drops it, but only when `hold` succeeds.

I chose "Save or replace a key", sent a name and Enter, and 0.15 ms later 1,303 characters:

```
typing in the first window: ECHO on, ICANON on
✎ A new window is open. Type the value there.
...
zsh: command too long: mk-zzzz...
```

This needs the first part of the paste to arrive before `hold` looks, and after the name was read. Gaps of 0.1, 0.15 and 0.2 ms did it. Gaps of 0.5 ms or more asked in place
and showed nothing. A person cannot do this by hand. A name and a key pasted together over a connection that splits them could.

**Proposal:** at home, let `hold` drop what waits, whatever its length.

## Noted

**4. A key pasted before typing is hidden shows, and runs after the save.** Typing stayed visible for 4.3 to 7.1 ms after the shell started envctl (four runs). A key sent 2 ms
after Enter showed at once. After the save the shell got it: `zsh: command not found: mk-madeup-0123456789-abcdef`. Acceptance 4 asks for this, because envctl cannot tell a key
from a command that waited. Judgement: the first start after an install can be slower, and an interactive shell can also write such a line to its history file. `docs/security.md`
should tell people to wait for the question before they paste.

**5. While a long list of commands waits, the first terminal is not protected.** With 1,320 characters of commands waiting, the page said "A new window is open" and typing was
visible (`ECHO on, ICANON on`). A key sent straight after the list reached the shell when `set` ended: `command not found: mk-madeup-0123456789-abcdef`. The log settles that
envctl leaves the list alone, so this is no fault in the build. But `docs/security.md` says that the first terminal "hides and drops what is typed there" while the window is
open. The planned change to the documents should name this exception, and the page could say it too.

**6. Ctrl-C does not work behind a long paste while the Keychain waits.** Nothing reads the terminal then, so a full queue holds Ctrl-C back. With 30 characters pasted first,
envctl ended 0.3 s after Ctrl-C. With 3,000 it ended after 7.1 s, the whole wait, and the key was saved: `✓ Saved P4_B.` and then `status 130`. Nothing of the paste showed.
`drop` in `internal/cli/first_window.go` exists for this reason. The change that repairs finding 1 could also read the terminal during the save.

**7. Ctrl-C while the Keychain saves prints a line.** In five of five runs: `✗ Your Keychain did not take P11_0 (code -1).` `D-018-status.md` says that this end has no line,
"because envctl cannot know then whether the key was saved". Ctrl-C also stops the Keychain's program, and the main flow reports that before envctl ends. A signal to envctl
alone prints nothing, as the log says. Judgement: the line could be untrue if the program had just saved the key.

**8. A timer process stays behind.** After SIGTERM in the middle of a marked paste, one `/bin/zsh -f .../entry.command` was still there 4 seconds later with parent 1, because
`ask` had killed the script before it could stop its timer. The private folder was gone. The timer starts before any key is typed, so it holds none. Judgement: it lives until
the five-minute limit and then sends USR1 to the script's old process number, which another program could have by then. Finding 2's repair may remove most of this.

**9. Escape at the value is a refusal.** The log says that Escape cancels and drops the commands that waited. That is true at the menu. At the value it says "The value had a
character envctl does not take", and the command that waited ran. This matches the window, as acceptance 3 asks, so I would correct the log and not the code.

**10. Two guards have no test that notices their loss.** I removed each one in a separate build and ran the tests for `set` and the home page. Without `own.ahead = nil` for the
home page, and without the `late` limit in `ask`, all of them still passed. Removing the new hiding after `fg`, or the drop in `end_entry`, did make tests fail. The first gap
sits beside finding 3.

## What held

- **Ends:** INT, TERM, HUP and QUIT, both at the colour question and while the Keychain waits, with a paste on its way. Nothing showed or ran, and the status was the signal's.
  The settings were the same, apart from one run of QUIT at the colour question where my comparison differed. Four repeats were equal, so I take that for my probe's timing.
- **Closed terminal:** at the value and during the save, envctl and the script ended, and no folder stayed.
- **A key pasted at the colour question** with the scope given did not show, and was saved whole.
- **The change's own tests** pass, with and without the race detector.

I did not try the real Keychain, Ghostty or Terminal.app, a real slow connection, or macOS crash reports. I did not run the whole test suite. The probes sent to a pseudo-terminal
what a terminal would send.

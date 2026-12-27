# D-018 T3-2: security review of the repairs, reply

Read: `4f1a75f..f05bb31` in the four files the request names, the delta's folder with both earlier replies, `docs/security.md`, the quality baseline. Made-up keys and the stand-in Keychain only. The clone
is unchanged. Outputs below are shortened. The probes `s1.py` to `s11.py` and `fuzz.py` are mine and lie in the probes folder.

## The answer

**Show: no. Stay, or reach a file: no. Reach the shell: only in the middle of a very slow paste, and T8 opened one new way to that.**

- After T6, T7 and T8 I found no way for a key to show while `set` asks, and none for it to stay behind or reach a file.
- The two earlier reviews had seven must-fix findings. Six needed a repair: I ran them again, and all six hold. The seventh, commands that arrive late, was the owner's ruling, and the brief now says it.
- **T8 opened a new way (finding 1).** Since T8 a cancel counts as a signal, and after a signal envctl stops dropping a paste after 10 seconds, or after 2 seconds when the terminal marks no pastes. What still comes then
  reaches the shell. Before T8 all of it was dropped.
- **Ctrl-\ just after the outcome (finding 2)** prints about 180 lines of Go's own report and gives the wrong status. No part of the key was in it.

In ordinary use, also in tmux with real marks, nothing showed and nothing reached the shell.

| | Finding | Verdict | How likely |
| --- | --- | --- | --- |
| 1 | After a cancel, the end of a paste that goes on reaches the shell | must-fix, from T8 | very low: the cancel has to come inside a paste that lasts over 10 s, or over 2 s without marks |
| 2 | Ctrl-\ while the terminal is given back: a long report, and status 2 | must-fix, older than T7 | low: 0.3 s after each outcome, longer while a paste is dropped |
| 3 | A paste behind the last Enter, its opening mark cut after 2 to 5 characters | noted, worse than the log says | very low |
| 4 | "10 seconds after a signal" is counted from another moment | noted, worse than the log says | very low |
| 5 | A stop from outside while the terminal is given back | noted | very low |
| 6 | Ctrl-\ does not stop a list that zsh holds | noted | low, and it is about commands, not keys |
| 7 | A cancel where the caller ignores Ctrl-C | noted | very low |

## Must-fix

### 1. After a cancel, the end of a paste that goes on reaches the shell
`internal/cli/own_terminal.go`, `setHere`, and `internal/cli/first_window.go`, `release`. It breaks the brief ("nothing of it reaches your shell, however the command ends") and A4 ("The rest of a paste is dropped at every end").

T8 sets `own.stop = syscall.SIGINT` before `own.end()`. `release` then sees a signal, and its limit for signals begins to count: 10 seconds for a marked paste, 2 seconds for one without marks. The log settles that limit for a
signal, not for a cancel.

`python3 s2.py BINARY value ctrlc|tab marked|none GAP SECONDS` starts a paste at the value, ends `set` inside it, and lets the paste go on. `envctl-t7` is built from `03162eb`:

```
envctl     ctrlc no marks, parts 0.1 s apart for 4.0 s  | REACHES THE SHELL: 5 lines, the first mk-part-21mk-part-22mk-part-23mk-part-24mk-part-25   [exit 130]
envctl     ctrlc marked,   parts 0.2 s apart for 13.0 s | REACHES THE SHELL: 3 lines, the first mk-part-51mk-part-52mk-part-53mk-part-54mk-part-55   [exit 130]
envctl-t7  ctrlc no marks, parts 0.1 s apart for 4.0 s  | dropped   [exit 1]
envctl-t7  ctrlc marked,   parts 0.2 s apart for 13.0 s | dropped   [exit 1]
envctl     tab   no marks, the same                     | dropped   [exit 1]
envctl     tab   marked, the same                       | dropped   [exit 1]
```

"A terminal that marks no pastes" is a settled limit, but this part is worse than that: a steady paste without marks was dropped before T8. Most terminals send a typed Ctrl-C after the whole paste, so I rate it very low (judgement).
No test covers it: the cancel in `TestAMarkedPasteIsDroppedToItsEnd` lasts about 2 seconds.

**Proposal:** give the terminal back first, and choose the signal after that. This also repairs finding 2:

```go
	if own.left {
		own.forget()
	}
	own.release()
	if own.left && !own.stopped() {
		own.stop = syscall.SIGINT // a shell drops the rest of a pasted list only when a command ends as Ctrl-C ends it
	}
	own.stopped()
	own.end()
```

In a scratch copy with this change, both cancel cases above were dropped with status 130, a list that zsh holds still stopped at Ctrl-C, and the tests for `set` pass (114 results, no failure).

### 2. Ctrl-\ while the terminal is given back prints Go's report, and the status is 2
`internal/cli/own_terminal.go`, `end`. It breaks A5: "After a signal the caller sees that signal's status", with SIGQUIT named.

`end` looks for SIGQUIT before `release`. One that comes during `release` goes on to `firstWindow.end`, which sends it to envctl, and Go answers with its report. T7 made signals count in this time, but
`TestASignalWhileTheTerminalIsGivenBack` tries INT and TERM only. The fault is older than T7. `python3 s1.py KEY MS`:

```
typed 20.0 ms after 'Saved'  | GOROUTINE DUMP, 201 lines on the screen | [exit 2] [settings the same]
typed 100.0 ms after 'Saved' | GOROUTINE DUMP, 201 lines on the screen | [exit 2] [settings the same]
QUIT 100.0 ms after 'Saved'  | GOROUTINE DUMP, 201 lines on the screen | [exit 2] [settings the same]
TERM 100.0 ms after 'Saved'  | clean, 20 lines on the screen           | [exit 143] [settings the same]
HUP 100.0 ms after 'Saved'   | clean, 20 lines on the screen           | [exit 129] [settings the same]
```

**Does the report hold the key?** I found no part of it. `python3 s11.py` saved six random keys and got five reports. It read every hex number in them as characters, in both directions, and looked for any four characters of the key: none.

**Proposal:** the change under finding 1. With it, Ctrl-\ and QUIT at 20, 100 and 250 ms gave status 131 and no report. Add QUIT to that test.

## Noted

**3. A mark cut after 2 to 5 characters, behind the Enter that saves.** The log accepts a mark cut right after its Escape. The script also knows a mark that is cut later (`tell`), but `release` does not. `python3 s9.py CUT GAP`:

```
mark cut after 2 for 0.5 s | REACHES THE SHELL ['200~mk-part-1mk-part-2', 'mk-part-3']   ✓ Saved [exit 0]
mark cut after 3 for 0.5 s | REACHES THE SHELL ['00~mk-part-1mk-part-2', 'mk-part-3']    ✓ Saved [exit 0]
mark cut after 5 for 0.5 s | REACHES THE SHELL ['\\~mk-part-1mk-part-2', 'mk-part-3']    ✓ Saved [exit 0]
mark cut after 3 for 0.2 s | dropped                                                     ✓ Saved [exit 0]
```

The paste has to begin within 0.3 s of the last Enter, and its mark has to pause for more than 0.3 s. Either widen the log's sentence, or let `release` treat a tail that ends in a part of the mark as an open paste, as `tell` does (I
did not build that).

**4. The limit after a signal counts from the moment the give-back began.** The log says "10 seconds after a signal". `release` compares with `began`, so a signal that comes late in a long drop ends it at once. `python3 s8.py envctl marked|none BEFORE AFTER`,
a refused paste that goes on, then TERM:

```
marked, TERM after 11.0 s  | envctl ended 0.4 s after TERM | REACHES THE SHELL: 19 parts [exit 143]
no marks, TERM after 4.0 s | envctl ended 0.4 s after TERM | REACHES THE SHELL: 18 parts [exit 143]
```

Without marks the limit is 2 seconds, which the log does not say. Proposal: count from the signal, and add the 2 seconds to the log. `docs/security.md` says that the rest of a paste is dropped "however the command
ends"; judgement: one clause about a paste that pauses for long, or goes on long after Ctrl-C, would make that true.

**5. A stop from outside while the terminal is given back.** With a marked paste open after "Saved", I stopped envctl with SIGSTOP, and with SIGTSTP, and typed `fg`. The wait ended at once and the later parts reached the shell, 3 of 3 runs
(`python3 s7.py STOP`): `zsh: command not found: mk-part-3`. `release` does not hide typing again, as `watch` and `ask` do. It needs another program to stop envctl within those seconds, and a slow paste as well.

**6. Ctrl-\ does not stop a list that zsh holds.** The log says that "Ctrl-C and Ctrl-\ drop them". envctl ends with status 131 but not by the signal, and zsh then goes on. `python3 s10.py`, the key pressed while the Keychain waits:

```
sleep, quit | the rest was dropped
set, quit   | THE REST RAN
set, c      | the rest was dropped
```

These are commands and not a key. Correct the log's sentence, or leave it as a limit.

**7. A cancel where the caller ignores SIGINT.** After `trap '' INT`, a cancel takes 1.3 s and not 0.3 s, and gives 1 and not 130, because the signal that envctl sends itself does nothing (`python3 s4.py envctl menu c`). The commands that waited are
dropped and the settings are right. The brief says 130. Returning 130 there would repair the status.

## What held

- **The earlier must-fix cases.** T3: `q1.py`, a slow marked paste at the menu, the value and the question, ended by TERM, INT, HUP, QUIT and the time limit, 15 of 15 dropped with the right status; `p1.py 1` and `p1.py 3`, nothing shows and nothing
  reaches the shell. Final review: `q2.py` A to E, a pause of 1.3 s is no answer and saves nothing; `q3.py ctrlc` at 100, 200 and 280 ms, the shell got nothing; `q3.py steady`, envctl ends about 1 s after TERM or Ctrl-C; `tm2.sh`, Ctrl-C at the
  menu and the value stops a list pasted into real zsh in tmux; `p3.py b`, commands that waited run after TERM and HUP.
- **The 2-second limits of the script and of envctl.** They add up and do not cut each other short: envctl's begins again when the script ends. `fuzz.py` ran 140 marked pastes, cut at random places with pauses up to 1.8 s, at each step and
  behind the save, ended by a signal, Ctrl-C, a refusal or nothing: 137 held, two were finding 3, and one was my probe's own fault (its Ctrl-C fell inside the closing mark, and nothing leaked).
- **A signal while the terminal is given back:** TERM, HUP and Ctrl-C after "Saved" gave their status, with the settings the same.
- **A cancel at each step.** On the home page, by Ctrl-C, Ctrl-D and Escape at the menu, Ctrl-C and Ctrl-D at the value, Ctrl-C and Escape at the question: 130, the settings the same, marks off, and a paste right behind it dropped. Ctrl-C 2 to 80 ms after
  the last Enter works; one sent in the same moment as that Enter is lost, and the key is saved.
- **The first window of `ask` and `peek`:** slow marked pastes past the outcome, past a cancel in the window, with TERM, with Ctrl-Z and `fg`, and TERM while Ctrl-Z drops a paste: nothing showed or reached the shell. Its Ctrl-\ gives status 2 and Go's
  report too, which its own test expects.
- **A signal during the question about colours:** INT, TERM, HUP and QUIT, with an answer, a late one and none: the settings were the same.
- **The change's own terminal tests:** 295 results, no failure, four at a time.
- **Settings and leftovers:** no probe of `set` left changed settings, a process or a folder.
- **The settled limits** are as the log says, apart from findings 1, 3 and 4.

Not tried: the real Keychain, Ghostty or Terminal.app, a real slow connection, the race detector, and the whole suites. My scratch copy with the repair is the folder `scratch` beside the clone.

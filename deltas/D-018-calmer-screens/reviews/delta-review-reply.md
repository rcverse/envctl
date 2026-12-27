# D-018: final review, reply

Read: `c510fa3..df9c7bc`, the delta's folder, the documents the request names, the quality baseline. Made-up keys and the stand-in Keychain only. The clone is
unchanged. Probes named below are in the probes folder; `q1.py` to `q5.py`, `tm.sh`, `tm2.sh` and `par.py` are mine.

## Verdict

**Four must-fix findings, two in each part.** Two need a code repair that is small (tried in a scratch copy, see part 2). One needs a choice about a status or a
corrected sentence. One needs the owner's ruling and a corrected sentence, and no code.

**Can a key typed at `set` still show or reach the shell?** I found no way for it to show once typing is hidden. It can still reach the shell, or be saved in part, when a marked
paste pauses for more than one second (part 2, finding 1), and when a paste's opening mark is cut right after its first character for about half a second (part 2, finding 3).
In ordinary use, with a real terminal program (tmux) as well, nothing showed and nothing leaked. All three must-fix findings of the T3 review are repaired.

| | Finding | Verdict | How likely |
| --- | --- | --- | --- |
| 1.1 | Ctrl-C at `set` does not stop the commands pasted with it, in zsh | must-fix | every time that a pasted list is cancelled in zsh |
| 1.2 | Commands that arrive a moment late are taken for the key | must-fix: a ruling, no code | low: slow connection |
| 1.3 to 1.7 | Help's gap, design text, `ask`'s window, the next command, the demonstrations and a test | noted | |
| 2.1 | A pause of 1 to 2 seconds in a paste: its own Enter saves, and the rest reaches the shell | must-fix | low: slow connection |
| 2.2 | Ctrl-C and signals are not seen while the terminal is given back | must-fix | low: 0.3 s after each save |
| 2.3 to 2.6 | A mark cut after Escape, marks at the shell's prompt, needless and untested guards, traps | noted | |

## Part 1: the contract

### 1.1 must-fix. In zsh, Ctrl-C at `set` does not drop the commands that were pasted with it
Contract A4 says that what waited "is dropped at Ctrl-C". `docs/usage.md` says the commands run "unless you cancel", `docs/design.md` says "a cancel drops them", and the log settles
the same for Escape and Ctrl-D. That holds only for lines that wait in the terminal. zsh, the Mac's own shell, takes a marked paste whole and keeps the later lines itself.
`set` then ends with status 1, so zsh goes on with the next line.

`bash tm2.sh`: `scripts/play`'s shell in tmux, three lines pasted at once, then Ctrl-C (shortened; the words in brackets are mine):

```
---- zsh, marked paste, Ctrl-C at the menu
  • Cancelled. Nothing was saved.
after-one
after-two
---- zsh, marked paste, Ctrl-C at 'envctl ask' (the first window)
  ✎ A new window is open. Type the value there.
(prompt; nothing ran)
---- zsh, marked paste, Ctrl-C at sleep 20
^C
(prompt; nothing ran)
---- zsh, no marks, Ctrl-C at the menu
  • Cancelled. Nothing was saved.
(prompt; nothing ran)
```

`ask` and `sleep` stop the list because the signal ends them. The demonstration "The same commands, then Ctrl-C … The shell got nothing" puts the lines in the terminal's queue, so it
does not show what the owner will see in their own zsh.

**Proposal:** let Ctrl-C at `set` end envctl as Ctrl-C ends `ask`, with status 130. I did not build this for `set`; the `ask` run above is the evidence that zsh then drops the list. The brief says
that exit codes do not change, and a cancel in the window gave 1, so the owner chooses. The other way is to correct the contract line and the two documents.

### 1.2 must-fix, a ruling and no code. "None of them is taken for the key" is not always true
The log parks this under `waits`, so it was found before me. But it makes a line of the approved brief untrue, and only the owner may change such a line. `python3 p3.py a a2`:

```
a. set NEW_KEY --scope command, the rest 0 ms later | kept back
a. set NEW_KEY --scope command, the rest 20 ms later | TAKEN AS THE KEY
a. set OLD_KEY, the rest 20 ms later | TAKEN AS THE KEY
a2. … ? 11 characters. Save this key?  (Enter)  ✓ Saved NEW_KEY.   saved: envctl list
```

For a replacement, an Enter there puts a command in place of a good key. The dots and the count are the only warning. I agree with the log that envctl cannot tell the two apart.

**Proposal:** put it to the owner at acceptance as an exception to the brief's line, not only as a parked item. Correct `docs/design.md`, which says "They are read as nothing else, because envctl waits for
a pasted list to be whole before it asks."

### Noted
- **1.3 Help keeps a gap that starts no section.** `envctl set --help` and `envctl --help` (`python3 q5.py`) end with a blank line above "• Need plain output? Add --no-tui.", from `page.Gap()` in
  `internal/cli/help.go`. A1 lists four places for a gap, and this is none of them. The layout check leaves help out, and the demonstration has no help page. `docs/design.md` calls migrate's gap "the one exception".
  Name help as the second, or drop the gap.
- **1.4 `docs/design.md` contradicts itself and the code.** "A command cannot ask for a gap", but four places call `page.Gap()` (`delivery.go` twice, `load.go`, `help.go`). The older bullet "Space. One blank
  line between parts" stands beside the new rule and gives another one. Judgement, from reading.
- **1.5 `ask`'s window changed beyond spacing.** A7 says that it does not. The T6 commit message says that the window "too drops a marked paste to its end at every step". The change is good, but no `settled` line tells the owner.
- **1.6 The next command is lost if you type it at once.** After "Saved", each key within 0.3 s of the last one is hidden and dropped, with no upper limit. `python3 q3.py next GAP FIRST`:
  ```
  first key 0.1 s after 'Saved', 0.15 s per key | the shell got []
  first key 0.2 s after 'Saved', 0.25 s per key | the shell got []
  first key 0.4 s after 'Saved', 0.15 s per key | the shell got ['envctl\\ list']
  ```
  The contract asks for the drop, but a fast typist will be surprised, and no document says it. One sentence in `docs/usage.md` would do.
- **1.7 The demonstrations and the suite.** `endings.py` again: 13 of 13 ok. `scripts/compare-plain c510fa3` again: 217 cases, the same 6 differ. `scripts/check-site` again: 35 of 35 at six widths. `migrate` goes from 12
  gaps to 5. The brief promises every screen at two widths, but the six home-page screens and "The window of ask, whole" are at 80 columns only. `scripts/run-suites` again: all ok but
  `TestAcceptanceHealthConcurrentSnapshot`, which failed under load and passed 5 of 5 alone. It is not this change's fault, but `docs/deferrals.md` says it is due "when it fails again", so it is due.

## Part 2: the critic

### 2.1 must-fix. A paste that pauses for more than a second answers the question itself, and its rest reaches the shell
`internal/entry/scripts.go`, `skip_rest`, the menu, `keep_value`, and the status line after a save. The brief says that nothing of the key reaches the shell, and the log settles that only "a pause of more than 2
seconds" ends the wait. The script waits **1** second (`take ${${marked:+1}:-0.05}`). After that it still knows that a paste is open (`marked=1`), but the menu and the question do not look at it. A line
break from the paste is then an Enter. The save writes a status without the word `pasting`, so `release` in `first_window.go` waits 0.3 s only.

`python3 par.py < l2q.txt` runs `q2.py`, which sends a marked paste in parts. The pause is 1.3 s, and the later parts are 0.6 s apart:

```
A question: pause, then the paste's line break alone, then the rest
      REACHES THE SHELL ['mk-part-2mk-part-3', 'mk-part-4']  ✓ Saved [exit 0]  saved mk-madeup-0123456789-abcdef
C menu: the same
      REACHES THE SHELL ['mk-part-4']  ? 9 characters. Save this key?  ✓ Saved [exit 0]  saved mk-part-2
D right behind the value's Enter: the same
      REACHES THE SHELL ['mk-part-2mk-part-3', 'mk-part-4']  ✓ Saved [exit 0]
E control: A with a pause of 0.8 s
      shell got nothing  • Cancelled. (my Ctrl-C)  saved None
```

In C nobody pressed Enter, and a piece of the paste was saved as the key. A and C gave the same result when run alone. The tests stop at pauses of 0.6 s here, and of 1.6 s only at the value.

**Proposal:** wait 2 seconds in `skip_rest`, and add the `pasting` word to the status after a save. In a scratch copy with those two changes, A to D dropped
the whole paste and the question still waited for the user. I did not run a pause of over 2 seconds followed by a save there.

### 2.2 must-fix. While the terminal is given back, Ctrl-C and signals are not seen
`internal/cli/first_window.go`, `release` and `giveBack`. `giveBack` decides before `release` whether to drop the commands that waited, and `release` never looks at `stops`. So Ctrl-C in the 0.3 s after "Saved" ends
envctl with 130, and the commands run all the same. The log settles that "Ctrl-C and Ctrl-\ drop them". `python3 q3.py ctrlc MS`, and `plainctrlc` for a program without envctl:

```
Ctrl-C 100.0 ms after 'Saved', commands waited | the shell got ['envctl\\ list', 'echo\\ done'] ['[exit 130]']
Ctrl-C at a plain sleep, commands waited | the shell got [] ['[exit 130]']
```

The same gap makes the comment "a key that repeats must not keep envctl from ending" untrue when the signal comes during the wait. `python3 q3.py steady SIG`, a key every 0.1 s until I stopped at 14 s:

```
steady keys after the save, TERM at 1 s | envctl ended 13.0 s after it ['[exit 143]']
steady keys after the save, ctrlc at 1 s | envctl ended 13.0 s after it ['[exit 130]']
```

**Proposal:** take a waiting signal on each turn of the loop in `release`, and call `forget` there for INT and QUIT. In the scratch copy the shell then got nothing after Ctrl-C, and TERM and Ctrl-C ended envctl
within about a second. With this and the repair of 2.1, the tests for `set`, pastes and both windows pass (191 results, no failure).

### Noted
- **2.3 A mark cut right after its Escape, with 0.5 s before the rest, reaches the shell.** `q2.py` cases F (menu) and G (value): `REACHES THE SHELL ['\\[200~mk-part-1mk-part-2', 'mk-part-3']`. `end_entry` knows a mark
  that is cut after two or more characters (case H holds), but not after Escape alone, because that is also the Escape key. At 0.2 s it holds. T6's task says "wherever its mark … falls". A limit you may accept: write it beside the
  2-second line in the log.
- **2.4 envctl switches off the marks at the shell's own prompt.** Stop envctl from outside, then `kill %1`. `release` writes `\e[?2004l` even when it has just found that the shell has the terminal. `python3 q3.py marks zsh`: the last thing
  sent is marks-off, after zsh's own marks-on. A list pasted at that one prompt would then run line by line (judgement). Skip that write when envctl is not in the foreground.
- **2.5 Needless, or without a test.** I removed guards one at a time with `scripts/plant-faults` and the tests for `set`. Not caught: the SIGCONT channel in `ask`; the `hide` on each turn in `ask`; the SIGCONT to the script before it is
  ended; `|| len(outcome) == 0` for `paste`; the `inForeground` check in `release`; the latch of `asked` in `watch`. The first two do the same work, because a turn comes every 25 ms, so the channel can go. The `len(outcome)` and
  `inForeground` guards protect the shell, and each deserves a test.
- **2.6 Traps for the next change (judgement).** The status file is a protocol by line number (`said[0]`, `said[1]`, `said[2]`), written in two places in the script. Finding 2.1 comes from the second place, so give it one writer. The length of a pause has
  two homes, 1 s in the script and 2 s in Go. `Prompt` calls `e.opened()` without a check when `own` is set, and `open` checks it: a second caller that sets `own` alone would crash.

## What held
- **T3's three must-fix cases.** `p1.py 1`: nothing shows after a stop and `fg` while the Keychain waits, in both places. `q1.py`: a slow marked paste at the menu, the value and the question, ended by TERM, INT, HUP, QUIT and
  the time limit, 15 of 15 dropped, each with the right status. `p1.py 3`: a long key 0 to 10 ms behind the home page's name, 7 of 7 hidden and dropped.
- **T6's cases.** `p2.py a c d f`: a paste right behind each Enter, with a slow Keychain, TERM and the limit: dropped. `p2.py e`: a mark cut after 1, 2 and 3 characters at each step, and after 5 at the menu: dropped. My limit of a minute cut the last two
  off, and the change's own tests cover them. `p3.py b`: commands that waited run after TERM and HUP.
- **Settings and leftovers.** No probe left changed settings, a process or a folder behind.
- **The change's own terminal tests:** 130 results, no failure, four at a time.
- **In tmux with real marks** (`tm.sh`): a key pasted at the menu, at the value and again at the question, then saved. Nothing showed, and three pasted lines ran in order after the save.

Not tried: the real Keychain, Ghostty or Terminal.app, a real slow connection, `scripts/play --window`, and the race detector.

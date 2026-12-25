# S4 review: can a key's value get out in a way it could not in 0.6.0?

Reviewed: branch D-014 at 9c8a222 against v0.6.0, both built from `git archive` copies in /tmp/s4-review. Made-up values only.

## Answer

**A whole value: no.** I found no new way for one to reach the screen, a file, the caller's output or a process list.

**The peeked fragment: yes, in one rare case.** The first and last four characters can stay on the peek window after Enter. This
happens if a signal lands in the moment before the window clears. 0.6.0 cleared the window in that case. It is a one-line fix, and I
would make it before moving on.

## Finding

### 1. A signal just after Enter leaves the peeked fragment on the screen. New since 0.6.0. Low severity.

`internal/entry/scripts.go:299`, in `end_peek`: `trap - INT TERM HUP` runs before `clear_peek` on line 301.

`trap -` puts the signals back to their default, which is to kill the script. In 0.6.0 only the cancel and time-limit endings did
this. The Enter ending kept its traps, so a late signal still cleared the window. Now every ending goes through `end_peek`, so the
normal one has the gap too. The signal can be the window's own time limit (its timer sends TERM) or an INT.

What I ran:

- **The gap made wide**, with a 0.3 s pause before `clear_peek` in both versions, then Enter, then a signal (`tools/widen.py`):

      SIGTERM just after Enter, old: rc=0   status=timeout    LEFT ON SCREEN=False
      SIGINT  just after Enter, old: rc=0   status=cancelled  LEFT ON SCREEN=False
      SIGTERM just after Enter, new: rc=-15 status=None       LEFT ON SCREEN=True
      SIGINT  just after Enter, new: rc=-2  status=None       LEFT ON SCREEN=True

- **The scripts unaltered**, 300 tries each, signal sent 0 to 1.5 ms after Enter (`tools/race.py`):

  | Signal | Version | Fragment left | Cleared, but no status written |
  |---|---|---|---|
  | TERM | 0.6.0 | 0 | 0 |
  | TERM | new | 11 | 46 |
  | INT | 0.6.0 | 0 | 0 |
  | INT | new | 15 | 49 |

  With no status file, `envctl peek` waits out the rest of its limit, up to five minutes, and then reports a time-out.

How likely it is: low. The hits came at 40 to 320 microseconds after Enter.
- With Ctrl-C typed after Enter, the fragment was never left in 240 tries. In 3 of them envctl was never told.
- With Enter sent close to the window's real time limit, and no signal from me, 860 tries in two runs did not hit it. The first run was
  poorly aimed: only 11 of its 360 tries ended by Enter.

What is exposed is at most eight characters, in the user's own window, until it is closed.

**Fix:** `trap '' INT TERM HUP` on line 299, which ignores the signals while the window clears. With that change, both checks above were
clean: 300 of 300 for TERM and for INT, with the status written. It also closes a gap 0.6.0 already had: HUP followed by TERM left the
fragment 6 times in 300 in 0.6.0, 5 in the new version, and 0 with the fix.

**Test gap:** `TestPeekWindowEndings` sends one ending at a time, so it cannot see this. A test can put a pause before `clear_peek` in
the generated script and signal during it, as `widen.py` does.

## Also seen

### 2. Three new helper names can stop either window from opening. New. Not a leak. Low severity.

`scripts.go:55, 70, 96` define `say`, `heading` and `closing`. The script reads the user's `~/.zshenv`. An alias there with one of
those names, or a read-only `columns` or `window`, stops the script before any prompt. I ran all five on the entry window, where
0.6.0 worked each time (`tools/env1.py`), and two of them on the peek window, which also stopped (`tools/last.py`):

    entry.command:50: defining function based on alias `say'
    entry.command:50: parse error near `()'          status=None rc=1

No prompt appears, so nothing is typed. The caller then waits out its limit. `say` is also a macOS command, so it is the likeliest to
be aliased. A first line of `#!/bin/zsh -f`, which skips `~/.zshenv`, let both windows finish normally when I ran the script through
that line. The acceptance launcher runs `/bin/zsh SCRIPT`, so it ignores the first line and would need `-f` as well.

### 3. Weak spots that 0.6.0 already had, unchanged

- **Tracing.** `setopt xtrace` in `~/.zshenv` prints the typed value in the entry window, in both versions. `emulate -L zsh` does not
  turn it off. With `-f` as in finding 2, the value did not appear.
- **The rest of a paste.** If a paste ends the entry early (a tab inside it, a paste into the scope menu, Ctrl-C, a mismatch or the time
  limit), the unread part stays in the terminal's queue. When I ran `cat` after the script, it showed all of that
  unread part, the same in both versions. When the shell simply exited, nothing showed. The passphrase prompt already discards such input
  (`discardTerminalInput`); the entry window does not. Whether Ghostty or Terminal.app would ever show it is judgement: I did not open
  real windows.
- **Ctrl-\ in the peek window** did not clear the fragment, in both versions.

### 4. Typed keys echo for slightly longer as the entry window opens

The script now asks for the window size before it turns echo off. Echo went off at a median of 12.4 to 12.7 ms after opening, against
10.9 to 11.0 ms in 0.6.0. The exposure is the same kind as before, about 1.5 ms longer. I would not act on it.

### 5. One thing got safer

On attended screens, a value typed where a name belongs is no longer repeated back for `set KEY=<value>`, `set <value>`,
`peek <value>`, `remove <value>` and `hide <value>`. 0.6.0 printed it. Of 34 such mistakes I tried, none showed a value that 0.6.0 hid.
Both versions still repeat an unknown command, option or agent name.

## What was checked and came back clean

"Clean" for the entry window means that no three characters in a row of the value were on the screen, in the script, the status file or
any other file in the shared or home folder, or in `ps` with arguments and environment. A value planted in each of those places was
found. `ps` was sampled at set moments, not watched all the time.

- **Entry window**, 64 cases in each version: five terminal and colour settings, ten widths from 0 to 300, five locales. Then seven
  signals, Ctrl-C, Ctrl-D, a tab and an accent, each at four moments: before typing, after typing, between prompts and during the second.
- **Entry, further cases:** 240 characters typed and 235 erased across line breaks at 40, 41, 44 and 80 columns; the folder gone; envctl
  no longer listening; three signals at once. The value that arrived was always the one typed.
- **Peek window:** Enter, Ctrl-C, Ctrl-D, INT, TERM, HUP, the time limit, the folder gone before each kind of ending, a value too short,
  nothing listening, six terminal and locale settings, seven widths. The fragment was cleared each time. USR1, ALRM and QUIT leave it in
  both versions.
- **Passphrase prompt**, seven endings, typing once the prompt was up: clean.
- **The caller's screens:** I captured `set`, `ask`, `peek`, `load`, `scope`, `remove`, `backup`, `export`, `run`, `restore`, `doctor`,
  `manifest`, `migrate` and the colour modes with the staging sweep, 190 text files. Made-up values appear only in `export` and `load`
  output, where they belong. Failing Keychain calls and stored values with a tab or a line break showed nothing new.
- **Error arguments, by reading:** an attended message is built from the same arguments as the plain one, or from names and paths given
  to `Say`. `ValidateValue` never includes the value. `load` and `export` write values straight to stdout, not through the page.
- **Tests:** `go test -run 'Peek|Entry|Passphrase|Load|Export' ./internal/cli` passes in the copy.

## Not checked

- Real Ghostty or Terminal.app windows. The scripts ran on a pseudo-terminal and, for the sweep, in tmux.
- The real Keychain. A stand-in was used; by reading, `store.go` changed only in one message.
- The full test suites and the byte comparison of plain output, which are outside this question.

Two of my early results were faults in my own tests, and I dropped them: the fragment "left" by Ctrl-C while my reader was blocked, and
passphrases "shown" because I typed before the prompt was up.

The repository was not changed. Scripts and logs are in /tmp/s4-review; the sweep also left throwaway homes in /tmp/s4r-* and reused
/tmp/ec14-set, -ask, -peek and -load.

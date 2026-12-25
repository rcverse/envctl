# D-014 — screens: one visual system for envctl's screens
D-014-screens · depth: normal · 2026-12-25 · source: the owner's ask

After `envctl skill --force` the owner said: "it's awkward, double title, uneven line break, weird alignment - it is
just visually weird, especially when there are more than one steps." They asked for one system, investigated in full
before any design. What every screen does today, and why, is in [findings.md](findings.md).

The owner approved this brief on 2026-12-25, with plain words: "envctl is designed for more users rather than just
hard cores - given the agent-led nature".

## The brief

**What you will get**
- One run is one page. The title appears once, at the top, whatever happens after it: a passphrase, a question, a
  warning, an error.
- Everything sits on one grid. A question starts where its answer starts, and one blank line separates parts.
- Lists are columns. In `restore`, `skill` and `migrate` you read across: the name, its scope, and what will happen to
  it in plain words, such as "stays as it is" or "will be replaced by the backup's value".
- What differs, or will change, is in soft yellow. Blue stays for headings and for what you choose or type.
- Screens say "key", not "credential", and "backup", not "archive", in short everyday sentences.
- Five marks, each beside its words: `?` needs your answer, `✎` type here, `→` what to do next, `◆` Shell and `◇`
  Command.
- Long lines break between words and continue under their own text, in a narrow window too.
- After your yes you see only what is new. What failed is named.
- When you say no, or cancel, envctl says what it did not do, without calling it a failure.
- `set`, `ask` and `peek` tell the terminal you typed in that a window has opened.
- Every screen says Shell and Command for scopes, and "envctl's list" for its list of names.
- Three faults go: an error printed on the question's own line in `remove`, a shell error in the `peek` window at its
  time limit, and an empty list to choose from in `migrate`.

**What it will not do**
- Change plain, JSON, `export`, `load` or `manifest` output. Agents and scripts read the same bytes as in 0.6.0. The one
  exception, which the owner allowed on 2026-12-25: `envctl skill --print` prints the agent skill, whose six lines that name the
  entry window's labels follow the window.
- Change what a question asks, which keys answer it, what counts as yes, the time limits or the exit codes.
- Drop a safety sentence. `restore` still shows the full plan before you choose and the settled plan before you apply.
- Change the colours, or what ✓ ⚠ ✗ • mean. `list` and `doctor` keep their groups and their order.
- Change the help text's own words, because `--help` gives scripts the same text.
- Change what any command does to your keys, or release anything.

**How you will be shown that it works**
- Every screen captured again in the same way, old beside new, in your terminal. You judge the look.
- The same counts as in the findings, on the new screens: each must be zero.
- Every plain, JSON and `export` case run with 0.6.0 and with the new version, and the bytes compared.
- The website's windows compared with real output by its test, and shown to you.

**Your calls**
1. Do single questions and results keep a heading of their own, such as "Confirmation" and "Result"? I recommended no:
   a heading stands over a list, never over one line.
   **Ruled:** as recommended ("all looks good to me", on the first drawing).
2. May `restore` give the settled plan as one short line per key, in place of printing the whole plan again? I
   recommended yes.
   **Ruled:** as recommended.
3. May envctl add one line to the calling terminal while a window is open? I recommended yes.
   **Ruled:** as recommended.
4. How should a plan read: in plain words, or with the signs `+ ~ - =`? I recommended plain words, after the owner
   asked for something more natural and played the demo.
   **Ruled:** plain words. With it, two changes of theirs: differences in a yellow or orange instead of blue, and
   "backup" for "archive".
5. Which marks stand for the scopes? I recommended `◆` Shell and `◇` Command: filled means every new terminal has the
   key, hollow means only when you name it.
   **Ruled:** yes.
6. May I approve the build plan myself? I recommended yes.
   **Ruled:** yes.

## The working contract

### Acceptance
Attended screens only, unless a line says otherwise. Columns count from 0.
1. A run prints the header and task title at most once, first. A warning, error, cancel, time-out or partial failure
   after it joins the page. An error before any page opens prints `✦ ENVCTL / ERROR`, one blank line and the error.
   Clearing the peek window ends its page, so its closing line has the header again.
2. One grid. Emblems stand at column 0. The task title, heading text, names and marks start at column 2. The text
   after a mark, and details, start at column 4. Questions, passphrase prompts, `restore`'s choices and `migrate`'s
   chooser rows follow this.
3. Exactly one blank line stands between parts and none inside a part. An unfinished line, such as a question that ran
   out of time or a masked value, is ended before anything else prints.
4. A heading stands over a list or a menu, never over a single question or outcome. The Confirmation, Result and
   Passphrase headings go. A question starts with `?` and is bold; a place to type starts with `✎`. The entry window
   keeps `✎ Value` over both prompts, with their bullets lined up. A heading with keys shows them beside it, or below
   when they do not fit, and a key stays with its meaning.
5. After a yes, or with `--yes` after the plan, the result is an outcome line with its counts. Names or targets appear
   again only when they did not go as planned. When nothing needed changing, `skill` still lists its targets.
6. `restore` first shows what is in the backup as one table: name, scope in the backup, and how it compares with this
   Mac. A key that differs says whether the value, the scope or both differ. Each conflict takes one line, showing the
   choice in words after the key press; the legend is printed once and marks the default. A second table says what
   will happen to every key, with the scope it will have, before the question. A key that will be overwritten is said
   to be replaced or changed. What differs or will change is in the warning colour. A listed key with no Keychain
   value is still named as that fault.
7. Both of `restore`'s ways to apply print the same question. Each keeps the input it takes today.
8. A no, a Q or a Ctrl-C that envctl catches prints `• Cancelled.` and what was not done. Time-outs, mismatches and
   refused input stay ✗. Exit codes and streams stay.
9. Long text wraps between words at the window's width and continues at its own text's column. envctl never breaks or
   shortens a command, path or name in running text. With no known width it uses 80; below 40 it leaves wrapping to
   the terminal. Both fresh windows do the same.
10. Paths in the home folder show `~`, as `migrate` does today.
11. Shell and Command name the scopes, "envctl's list" names the list, "key" replaces "credential", "backup" replaces
    "archive", sentences start with a capital and end with a full stop, and a key's name is never altered. A plan says
    what will happen, and a dry run says it made no changes. "Replacement requires --force" appears only when
    `--force` was not given.
12. `set`, `ask` and `peek` print the title, and `✎ A new window is open. Type the value there.` or its `peek` form,
    once the window has opened.
13. `run`, `export` and `load` end their warnings with one blank line on stderr. Their stdout is unchanged.
14. `migrate` with no keys to move offers only A and Q; `--undo` with nothing to put back says so, and a stopped undo
    says no file was changed.
15. At its time limit the peek window prints only envctl's own lines.
16. Help prints the header, then its text, whose first line is the title. The rest of the text keeps its layout.
17. Plain, JSON, `export`, `load` and `manifest` bytes, stderr included, exit codes and prompts match 0.6.0 in every
    case the suites and a side-by-side run cover.
18. 256-colour, basic and no-colour forms give the same layout. `CI`, `TERM=dumb` and pipes give plain output.
19. The website, README clips and guides that show attended output match the new output.
20. A list with more than one fact per item is set in columns, padded to its longest entry, three spaces apart:
    `restore`'s plans and choices, `skill`'s targets, `migrate`'s lists and chooser, `doctor`'s counts. Labels and
    values under a result line up the same way. A last column that does not fit goes under its row at column 4.
21. `?` needs an answer, `✎` is a place to type, `→` heads next steps, `◆` is Shell and `◇` is Command, also as the
    group heads in `list`. The word is always beside the mark, so no meaning rests on a mark or a colour alone.
    Commands to copy keep a line of their own with nothing in front.

### Decisions
1. One page per run owns the title, the blank lines, the columns and the wrapping; commands hand it parts. Fixing each
   command by hand would leave the cause in place, and the next command would repeat it.
2. A question or prompt is a part of the page. Its attended text is separate from the plain text, which stays fixed.
3. An error keeps its plain message and may carry an attended one. Messages that say credential or archive, name the
   list or a scope, or say the user stopped need one.
4. The fresh windows keep their own scripts and follow the same page rules, held to them by tests.
5. Every plan is told the same way: the thing, then what will happen to it. Words carry the meaning and colour only
   draws the eye, so nothing is lost without colour.
6. The layout rules become checks that run over every attended screen, so a new command cannot drift.

### Touched seams
- The renderer; every attended command surface and its questions; the passphrase prompt; `restore`'s menu and
  `migrate`'s chooser; the entry and peek windows; help.
- Tests that name attended layout: about 135 lines in 16 files.
- Website windows `set`, `list`, `entry`, `backup` and `restore`; the two README clips, drawn from the website; the
  guides on recovery, usage and troubleshooting, which quote messages and explain that a credential is a key and an
  archive a backup.
- At close: docs/product.md also gains who envctl is for, as the owner put it; docs/design.md (Design grammar gains
  the page rules, grid, columns and marks, and loses the dropped headings), and docs/deferrals.md.

### Deferrals
- "Credential" and "archive" in help and plain messages — the next approved change to the plain output.
- `remove` reports a name that was never saved as removed, as its help says — the next change to what `remove` does.
- Colour codes reach a file when only stderr is redirected — the next change to how envctl detects a terminal. Ledger:
  "Scope names in restore" settled here. "Palette and theme configurability" and "Third terminal-flow duplication" are
  not due. No other item is due.

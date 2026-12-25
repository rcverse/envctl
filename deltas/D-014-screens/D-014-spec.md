# D-014 — screens: one visual system for envctl's screens
D-014-screens · depth: normal · 2026-12-25 · source: the owner's ask

After `envctl skill --force` the owner said: "it's awkward, double title, uneven line break, weird alignment - it is
just visually weird, especially when there are more than one steps." They asked for one system, investigated in full
before any design. What every screen does today, and why, is in [findings.md](findings.md).

**Draft.** The look waits for the owner's rulings on the preview; the brief goes to them after that.

## The brief

**What you will get**
- One run is one page. The title appears once, at the top, whatever happens after it: a passphrase, a question, a
  warning, an error.
- Everything under a heading starts at the same place, questions and prompts included. One blank line separates parts.
- Long lines break between words and continue under their own text, in a narrow window too.
- After your yes you see only what is new. A plan that went as shown ends in one line; what failed is named.
- `restore` says each fact once. A run with two conflicts takes about half the lines, and the plan you agree to still
  names every key.
- When you say no, or cancel, envctl says what it did not do, without calling it a failure.
- `set`, `ask` and `peek` tell the terminal you typed in that a window has opened.
- Every screen says Shell and Command for scopes, and "credential list" for envctl's list of names.
- Three faults go: an error printed on the question's own line in `remove`, a shell error in the `peek` window at its
  time limit, and an empty list to choose from in `migrate`.

**What it will not do**
- Change plain, JSON, `export`, `load` or `manifest` output. Agents and scripts read the same bytes as in 0.6.0.
- Change what a question asks, which keys answer it, what counts as yes, the time limits or the exit codes.
- Drop a safety sentence. `restore` still shows the full plan before you choose and the settled plan before you apply.
- Change the colours, the marks, or how `list` and `doctor` are laid out.
- Rename "credential" to "key" on screens, change what any command does to your keys, or release anything.

**How you will be shown that it works**
- Every screen captured again in the same way, old beside new, in your terminal. You judge the look.
- The same counts as in the findings, on the new screens: each must be zero.
- Every plain, JSON and `export` case run with 0.6.0 and with the new version, and the bytes compared.
- The website's windows compared with real output by its test, and shown to you.

**Your calls**
1. Do single questions and results keep a heading of their own, such as "Confirmation" and "Result"? I recommend no:
   a heading stands over a list, never over one line. `list`, `doctor` and `migrate`'s questions already work this way,
   so short and long screens follow one rule. Keeping them gives more landmarks in a long run and costs a line at
   each question and result.
2. May `restore` give the settled plan as one short line per action, with every name, in place of printing the whole
   plan again? I recommend yes. Keeping the full second plan repeats every fact you just read, and hides the question
   under it.
3. May envctl add one line to the calling terminal while a window is open? I recommend yes. Without it the terminal
   looks stuck for up to five minutes.
4. May I approve the build plan myself? I recommend yes: it only settles the order of the work, and you see the
   screens before the merge.

## The working contract

### Acceptance
Attended screens only, unless a line says otherwise. Columns count from 0.
1. A run prints the header and task title at most once, first. A warning, error, cancel, time-out or partial failure
   after it joins the page. An error before any page opens prints `✦ ENVCTL / ERROR`, one blank line and the error.
   Clearing the peek window ends its page, so its closing line has the header again.
2. Titles and headings start at column 0. Names, messages, questions, prompts and choices start at column 2. Details
   start at column 4. The passphrase prompts, `restore`'s choices and `migrate`'s chooser rows follow this.
3. Exactly one blank line stands between parts and none inside a part. An unfinished line, such as a question that ran
   out of time or a masked value, is ended before anything else prints.
4. Headings follow call 1. If it is ruled as recommended, `↻ Confirmation`, `✧ Result` and `✎ Passphrase` go, the
   entry window keeps `✎ Value` over both prompts with their bullets lined up, and questions are bold.
5. After a yes, or with `--yes` after the plan, the result is an outcome line with its counts. Names or targets appear
   again only when they did not go as planned. When nothing needed changing, `skill` still lists its targets.
6. `restore`'s plan gives each added, matching or overwritten key on one line with its scope. A key that differs says
   whether its value differs, and gives both scopes only when they differ. Each conflict takes one line, showing the
   choice in words after the key press; the legend is printed once and marks the default. The resolved plan names every
   key under Add, Overwrite, Keep, No change or Update the list (call 2), before the question. "Keychain value missing"
   still marks that fault.
7. Both of `restore`'s ways to apply print the same question. Each keeps the input it takes today.
8. A no, a Q or a Ctrl-C that envctl catches prints `• Cancelled.` and what was not done. Time-outs, mismatches and
   refused input stay ✗. Exit codes and streams stay.
9. Long text wraps between words at the window's width and continues at its own text's column. envctl never breaks or
   shortens a command, path or name in running text. With no known width it uses 80; below 40 it leaves wrapping to the
   terminal. Both fresh windows do the same.
10. Paths in the home folder show `~`, as `migrate` does today.
11. Shell and Command name the scopes, "credential list" names the list, sentences start with a capital and end with a
    full stop, and a key's name is never altered. A plan about to run says Will; a dry run says Would. "Replacement
    requires --force" appears only when `--force` was not given.
12. `set`, `ask` and `peek` print the title, and `• Type the value in the window that just opened.` or its `peek` form,
    once the window has opened (call 3).
13. `run`, `export` and `load` end their warnings with one blank line on stderr. Their stdout is unchanged.
14. `migrate` with no keys to move offers only A and Q; `--undo` with nothing to put back says so, and a stopped undo
    says no file was changed.
15. At its time limit the peek window prints only envctl's own lines.
16. Help prints the header, then its text, whose first line is the title.
17. Plain, JSON, `export`, `load` and `manifest` bytes, stderr included, exit codes and prompts match 0.6.0 in every
    case the suites and a side-by-side run cover.
18. 256-colour, basic and no-colour forms give the same layout. `CI`, `TERM=dumb` and pipes give plain output.
19. The website, README clips and guides that show attended output match the new output.

### Decisions
1. One page per run owns the title, the blank lines, the columns and the wrapping; commands hand it parts. Fixing each
   command by hand would leave the cause in place, and the next command would repeat it.
2. A question or prompt is a part of the page. Its attended text is separate from the plain text, which stays fixed.
3. An error keeps its plain message and may carry an attended one. Only messages that name the list or a scope, or say
   the user stopped, need one.
4. The fresh windows keep their own scripts and follow the same page rules, held to them by tests.
5. The layout rules become checks that run over every attended screen, so a new command cannot drift.

### Touched seams
- The renderer; every attended command surface and its questions; the passphrase prompt; `restore`'s menu and
  `migrate`'s chooser; the entry and peek windows; help.
- Tests that name attended layout: about 135 lines in 16 files.
- Website windows `set`, `entry`, `backup` and `restore`; the two README clips, drawn from the website; the guides on
  recovery, usage and troubleshooting.
- At close: docs/design.md (Design grammar gains the page rules and loses what call 1 drops), docs/product.md,
  docs/deferrals.md.

### Deferrals
- "Credential" on most screens and "key" in `migrate` and the guides — the next change to the words on the website.
- `remove` reports a name that was never saved as removed, as its help says — the next change to what `remove` does.
- Colour codes reach a file when only stderr is redirected — the next change to how envctl detects a terminal.
Ledger: "Scope names in restore" settled here. "Palette and theme configurability" and "Third terminal-flow
duplication" are not due. No other item is due.

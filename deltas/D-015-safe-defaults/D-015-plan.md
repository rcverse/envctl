# D-015 — plan
D-015-safe-defaults · governed by: D-015-spec.md

## Tasks

- [x] T1 Reads need no write access: an existing lock is opened read-only, a missing one means no writer, and the folder is left as it
  is — serves A11 · respects Decision 4 · boundary: the store's lock and folder checks, their tests · method: TDD · check: store and
  command tests on a read-only folder and an absent one — red on a read that changes the mode, creates a file, or stops waiting for a
  writer; then `run` and `list` in Claude Code's sandbox component
- [x] T2 envctl knows which values changed since the last backup — serves A12 · respects Decision 3 · boundary: the store's save, the
  backup record, restore, doctor and the change warning · method: TDD · check: tests of set, remove and add again, restore with a kept
  value, and a change during a backup — red on a replaced value that still reads as covered, and on a value or digest in any state file
- [x] T3 `run --only A=B` — serves A13 · boundary: delivery selection, help · method: TDD · check: delivery tests — red on two sources
  for one variable reaching the Keychain, and on `export` or `backup` taking the form
- [x] T4 Masking in `run`: per stream, split at any byte, both streams in order, inherited keys, short values, the line that names them,
  `--raw-output` — serves A1, A2, A3, A5, A6 · respects Decisions 1, 6 · boundary: `run` delivery, help · method: TDD · check: tests over
  every split point and with real child programs — red on a value split across writes, changed order, a changed exit code, and one byte of
  difference when nothing is masked
- [x] T5 A program left running keeps running and stays masked — serves A4 · respects Decision 2 · boundary: `run` delivery, a private
  reader mode · check: a test with a child that leaves a writer behind — red on `run` waiting, on the writer being stopped, and on a
  value in the reader's arguments, environment or files
- [x] T6 The entry window starts on Command, takes a paste once and shows its length — serves A7, A8, A9 · respects Decision 5 ·
  boundary: the entry script, its caller, their tests · check: terminal tests with typed and pasted input — red on an early paste that
  ends the entry or chooses a scope, on any pasted character shown, and on a save without the final Enter
- [x] T7 `migrate` says who can read a Shell key — serves A10 · boundary: migrate's chooser · check: its screen tests at 80 and 44
  columns — red on the sentence missing or a changed default
  review: a security auditor — can a key reach anywhere it could not in 0.7.0, through `run`, its reader, the entry window or the state
  files?
- [x] T8 Guides, skill, website and pictures match — serves A6, A14 · boundary: `docs/`, README, `operator-skill/`, `site/`, their tests ·
  check: documentation and site tests, `scripts/check-site`, `scripts/draw-images`, and a search for each old statement
- [x] T10 The security review's findings, repaired: a piece of a key is held while anything can still write, a caller's stream closes with
  its pipe, overlapping keys and odd bytes are masked, a caller made non-blocking is waited for, reads secure a loose folder again and refuse one
  that others can write, a change is noted before the Keychain write, a restore never records a time in the future, and an unmarked paste that starts
  with a line break chooses nothing — serves A1, A4, A8, A11, A12 · boundary: masking, the store, restore, the entry script, their tests ·
  method: TDD · check: a test for each finding, red on commit `8a7594a`; the two tests the review found weak, red on the faults they are named for
- [x] T9 0.7.0 beside the new version: each promise shown, everything else the same — serves every item · boundary: none in the product ·
  check: the plain-output comparison against 0.7.0, with only named differences, and `scripts/run-suites`
  poke: does the new entry window look and feel right?
- [x] T11 The last review's findings, repaired: a program that writes and leaves at once loses nothing, output that cannot be written is an error, the
  0.7.0 skill's directions still end on Command, `ask` and `backup` refuse a folder they cannot write before they begin, `backup` clears a damaged record,
  `doctor` and help say what is true, and the guides, skill and conformance matrix are corrected — serves A2, A3, A7, A9, A11, A12, A14 · boundary: masking, the
  entry script, the store, backup, doctor, help, guides, skill, website, conformance · method: TDD · check: a test for each fault in the program, red on
  `b3438b8`; documentation and site tests for the rest
- [x] T12 With basic colours, as in Ghostty, details take the terminal's own text colour, so every theme keeps them readable — serves A9, A10 ·
  boundary: the colours in the renderer and the fresh windows, their tests, `docs/design.md` · check: the three colour tests — red on the basic grey;
  then real `migrate` in a terminal that calls itself `xterm-ghostty`, before and after
  review T7-2: a security auditor — do the changes to the entry window since the last review let any of a key be shown, kept or sent elsewhere?
  (one reading, after the owner has ruled on the window, so that it covers what they ask for)

notes: every task is done, the owner has ruled on the entry window, and every review is answered. What is left is acceptance, then the close: `docs/product.md`, `docs/design.md`,
`docs/deferrals.md` and `docs/decisions/` still describe 0.7.0. For acceptance, `.harness/staging/D-015/show.sh` shows each promise beside 0.7.0
(its output is in `show.txt`), and `play.sh` opens the new entry window with made-up keys. `plain.py OLD NEW` and `server.py BINARY` need the stand-ins that
`.harness/staging/D-014/README.md` says how to build. Not run: the tests on Linux, which GitHub runs after a push, real Terminal.app and Ghostty windows, and Claude
Code itself with its sandbox on.

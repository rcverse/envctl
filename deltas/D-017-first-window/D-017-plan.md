# D-017 — plan
D-017-first-window · governed by: D-017-spec.md

## Tasks

- [x] T1 The test of a value that arrives before the deadline passes every time — respects Decision 5 · serves A9 · boundary: that test · check: 200 runs of it
  — red on a run in which the window's own 10 ms limit ends first
- [x] T2 While the new window is open, the first terminal hides and drops what is typed, and has its settings back however the command ends — serves A1, A2,
  A3, A5, A6, A7, A8, A9 · respects Decisions 1, 2, 3, 4 · boundary: the entry window's wait, its launch, the terminal helpers, their tests · method: TDD ·
  check: tests in a made-up terminal round a shell — red on a pasted key that shows or reaches the shell, on Ctrl-C lost after a long paste, on a waiting
  command lost, on settings left changed, on a folder left behind, and on a terminal touched from the background
- [x] T3 One line on the page says that typing there goes nowhere — serves A4, A10 · boundary: the page of `set`, `ask` and `peek`, their tests · method: TDD ·
  check: the same tests — red on a second line, on a line for the terminal's own late answer, and on any new byte in plain output
- [x] T4 The guides say what the first window does, and what it cannot do — serves the brief's limits · boundary: `docs/`, their tests · check: documentation tests, and
  each statement read against the product
- [x] T6 The comparison of plain output and the planting of faults are repo scripts, because this is the fourth and third delta to use them — serves A9 ·
  boundary: `scripts/`, `internal/rehearsal/`, `AGENTS.md` §Commands · check: the comparison against the version before this delta, and against a planted
  change of a plain message — red on the change missed
- [x] T7 The end of a paste that pauses goes nowhere, and a paste right after `fg` stays hidden — serves A1, A2, A6 · boundary: the first window's code, its
  tests · method: TDD · check: a test for each — red on a tail that the shell reads, and on a key that shows
- [x] T8 The review's findings, repaired: stopping forgets what waited, keys work while the window opens, a signal always ends the wait, and a stop from
  outside does not leave typing visible — serves A1, A2, A3, A5, A6, A7 · boundary: the first window's code, the entry window's wait, their tests, the guides ·
  method: TDD · check: a test for each finding, red on `574779d`
- [x] T5 The version of today beside the new one — serves every item · boundary: none in the product · check: the brief's demonstrations, captured, and both suites
  poke: paste into the wrong window. Does the first window do and say the right thing?
  review: a security auditor — can a key typed in the first window still show, stay, or reach the shell?

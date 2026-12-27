# D-018 — tasks

## Tasks
- [x] T1 A blank line stands only above a new section, on every page and in both windows — serves A1, A7 · respects Decision 1 · boundary: the page, every command's
  calls for a gap, the menu and migrate's order of lines, the window scripts' blank lines, the layout checks and the tests that hold old spacing, `scripts/check-site`'s
  pictures of a page · check: `go test ./internal/render ./internal/cli` with the layout check holding every screen at 80 and 44 columns, and
  `scripts/compare-plain c510fa3` — red on a blank line under a title, before a question, or between a question and its result
- [x] T2 `set` asks in the user's own terminal, from the shell and from the home page, with the window's steps, words and refusals — serves A2, A3, A6 · respects
  Decisions 2, 3, 4 · boundary: the entry flow and its script, `set`, the home page's step, their tests · check: real-terminal tests of each step and each refusal beside
  the window's, and `scripts/compare-plain c510fa3` — red on a second title, a second outcome line, words that differ from the window's, or a window that opens
- [x] T3 The terminal is hidden before the first question and given back whole at every end — serves A4, A5, A6, A7 · respects Decision 4 · boundary: the first window's
  rules, the entry flow, their tests · check: real-terminal tests for save, cancel, refusal, time, INT, TERM, HUP, QUIT, Ctrl-Z, a stop from outside, pasted commands, a paste
  that goes on, and a Keychain that waits — red on a key that shows, a key or a part of a paste at the shell, a lost or changed command, settings that changed, or a wrong status
  - review T3: a security auditor — can a key typed at `set` show, stay, or reach the shell or a file?
- [x] T4 Help, guides, README, website, pictures, skill and records say where `set` asks — serves A8 · respects Decisions 2, 3 · boundary: `internal/cli/help.go`, `docs/`, `README.md`,
  `site/`, `operator-skill/` · check: `scripts/check-site`, the documentation and wording tests, and each changed sentence read against a run — red on a page that says `set`
  opens a window in the user's own terminal
- [x] T5 The acceptance tests leave no folder behind — serves the proof of A1 to A8, found because it had filled the owner's disk · boundary: `TestMain` in `internal/cli/acceptance_test.go` ·
  check: `scripts/run-suites`, then count `envctl-acceptance-*` in its temporary folder — red on one that stays
- [x] T6 No part of a marked paste reaches the shell or answers a question, wherever its mark or an Enter falls — serves A4, A5 · respects Decision 4 · boundary: the entry script's
  reading, the first window's reading and release, `ask` in `internal/cli/own_terminal.go`, their tests · check: real-terminal tests of a mark cut in two at each step, a paste right behind each
  Enter with a signal, the limit, Ctrl-C and a slow Keychain, and commands that waited behind a TERM — red on a part at the shell, a key saved by the paste's own Enter, or a lost command
- [x] T7 A pause of up to 2 seconds in a marked paste is no answer, what follows a save stays off the shell, and signals count until the terminal is given back — serves A4, A5 · respects
  Decision 4 · boundary: the entry script's reading and its status file, the first window's release and pause, `ask` in `internal/cli/own_terminal.go`, their tests, the lines on gaps in
  `docs/design.md`, one sentence in `docs/usage.md` · check: real-terminal tests of a line break after a pause at each step, a signal after the outcome, and a key that repeats — red on a key
  saved by the paste's own Enter, a part at the shell, a command that runs after Ctrl-C, or a signal that waits
- [x] T8 A cancel of `set` in place ends as Ctrl-C ends a command, and the guides say so and name the commands that come late — serves A4, A5, A8 · respects Decision 2 · boundary: `setHere` and
  `ask` in `internal/cli/own_terminal.go`, their tests, set's help, usage, troubleshooting, design · check: a list pasted into a real interactive zsh, cancelled at each step, with a refusal as
  the control, and `scripts/compare-plain c510fa3` — red on a later line that runs after a cancel, or a plain exit code that changed
  - review T3-2: a security auditor — after T6, T7 and T8, can a key typed at `set` show, stay, or reach the shell or a file?
- [x] T9 What the last security review found: a cancel sets no limit to the drop, a signal's limit counts from the signal, Ctrl-\ counts while the terminal is given back, and a mark cut behind the last
  Enter is known — serves A4, A5 · boundary: `end` and `ask` in `internal/cli/own_terminal.go`, `release` in `internal/cli/first_window.go`, their tests, one sentence in `docs/security.md` · check:
  real-terminal tests of a paste that goes on after a cancel, a refusal and a signal, of Ctrl-\ after the outcome, of a caller that ignores Ctrl-C, and of the cut mark — red on a part at the shell, Go's
  report, or a wrong status

poke: the website's "In the terminal" tab shows `set` in the same terminal — does it read right?
notes: `scripts/run-suites` needs about 3 GB for a cold Go cache and its temporary files. On 2026-12-27 the disk was full, and a memory disk held both.

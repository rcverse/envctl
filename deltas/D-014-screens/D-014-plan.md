# D-014 — plan
D-014-screens · governed by: D-014-spec.md

## Arrangement
Linear. The page comes first, because every screen is drawn on it; the command screens follow in two groups, then the
fresh windows, then the public pages that quote them all. 0.6.0's plain output is recorded before the first change and
compared after every slice.

notes: the tools are in `.harness/staging/D-014/`, on this Mac only; its README says how to run each and names the
traps. The owner approved the demo's plain-words version there, so its text (`demo-approved-words.txt`) and colours are
the reference for wording and look; a screen the demo does not show takes the same voice. The plain comparison ran clean
on 0.6.0 against itself: 211 cases, 0 differ.

## Slices
- S1 The page and the words — serves A1, A2, A3, A4, A9, A10, A11, A18, A20, A21 · slice check: a made-up run drawn on
  the page keeps one title, the grid, single blank lines and whole words at 80 and 44 columns, and every plain case
  still matches 0.6.0
  tasks: T1, T2
- S2 One-step screens — serves A1, A5, A8, A11, A12, A13, A15, A16, A21 · slice check: `list`, `scope`, `remove`,
  `doctor`, `manifest`, help, errors, warnings and the callers of the fresh windows, captured, read as in the demo
  tasks: T3, T4
- S3 Runs with several steps — serves A1, A3, A5, A6, A7, A8, A13, A14, A20 · slice check: `skill`, `backup`,
  `restore`, `load` and `migrate`, captured with yes, no, cancel, partial failure and conflicts, read as in the demo
  tasks: T5, T6, T7
- S4 The fresh windows — serves A1, A2, A3, A4, A8, A9, A15, A18, A21 · slice check: every way an entry or a peek can
  end, captured at 80 and 44 columns, reads as in the demo, and no made-up value shows
  review: a security auditor — can a value reach the screen, a file, the caller's output or a process list in a way it
  could not in 0.6.0?
  tasks: T8
- S5 Checks over every screen, and the public pages — serves A17, A19 and every layout rule · slice check: the fault
  counts are zero on a full capture, the plain comparison is clean, and the website's windows match real output
  poke: do the finished screens look and feel right in your terminal, and the windows on the website?
  tasks: T9, T10, T11

## Tasks

- [x] T1 One page per run in the renderer: it prints the title once, keeps the grid, puts one blank line between parts,
  ends an unfinished line, wraps at words, sets columns, and draws the marks — serves A1, A2, A3, A4, A9, A18, A20, A21 ·
  respects Decisions 1, 2, 5 · boundary: the render package · method: TDD · check: `go test -count=1 ./internal/render` —
  red on a second title, a message printed on a question's line, a command broken across lines, and a column that shifts
  with its neighbour
- [x] T2 Attended words for errors, apart from the plain message — serves A8, A10, A11, A17 · respects Decision 3 ·
  boundary: the exit package, a wording file in the command package · method: TDD · check: `go test -count=1 -run Wording
  ./internal/cli` over every message in the source, and the plain comparison — red on a message that still says
  credential, archive or index, on a key or path that contains one of those words being changed, and on one plain byte
- [x] T3 `list`, `scope`, `hide`, `unhide`, `remove`, `doctor`, `manifest`, help, errors and the warnings of `run` and `export`
  move onto the page, in everyday words; a no is no failure — serves A1, A5, A8, A11, A13, A16, A21 · respects Decisions 1, 2, 3 ·
  boundary: those commands, the shared state and question, their tests · check: their tests, red on a page title after a question, on a
  no marked ✗, on a warning with no blank line before the program's output, and the plain comparison
- [x] T4 `set`, `ask` and `peek` say that a window opened, once it has, then what came of it — serves A5, A8, A12 · boundary: the entry
  caller and its commands · check: tests of the caller's screen at each ending — red on the line printed before the window opened, or
  after a launch that failed — and the slice's captures
- [x] T5 `skill`, `backup` and `load`, with the passphrase prompt they share — serves A1, A3, A4, A5, A8, A10, A13, A20 · boundary:
  those commands and the prompt · check: whole-screen tests of each ending — red on a second title, on a target listed again after a
  yes, on `--force` asked for when it was given, on a prompt line left open under a message — and the plain comparison
- [x] T6 `restore`: what is in the backup, a choice in words, what will happen to every key, one line of result — serves A1, A5, A6,
  A7, A8, A20 · boundary: `restore` and its menu · check: whole-screen tests with conflicts, flags, a dry run, a failure — red on a
  difference that does not say value or scope, on a scope that is not the one the key will have, and on a fault that is not named
- [x] T7 `migrate` and `--undo` on the page; the old renderer goes — serves A1, A3, A4, A5, A8, A9, A14, A20 · boundary: `migrate`,
  its chooser, the render package · check: its screen tests — red on a chooser with no rows, on "Nothing was copied" after a stopped
  undo, on a no without what was not done
- [x] T8 The entry and peek windows follow the page, with one set of page rules in both scripts — serves A1, A2, A3, A4, A8, A9,
  A15, A18, A21 · respects Decision 4 · boundary: the window scripts and their tests, and the layout check the tests use · check: every
  ending at 80 and 44 columns through the layout check — red on a heading over a closing line, on a shell error at the time limit, on dots
  that go back to the far left — and no made-up value in any transcript
- [x] T9 Every command's real screens are held to the page's rules in the suite, and one repository script runs both suites in parallel
  parts — serves every layout rule, A17 · respects Decision 6 · boundary: tests, `scripts/` · check: the new test at 80 and 44 columns — red
  on a screen with a planted fault and on a command that has no screen there — and the script's part lists hold every test once
- [ ] T10 The website's windows, the README and its clips, and the guides show the new output — serves A19 · boundary: `site/`, `docs/`,
  `README.md`, `scripts/draw-images`, the site test · check: the site test against real output, `scripts/check-site`, and the clips looked at
- [ ] T11 Every screen captured again as in the findings, with the same counts, and a viewer with 0.6.0 beside the new screens — serves
  every layout rule · boundary: `.harness/staging/D-014/` · check: each count is zero, by a counter that still finds 0.6.0's own faults

notes, until S5: `TestAcceptanceSiteShowsRealOutput` is red, because the website still shows 0.6.0's windows; S5 redraws them. No
other test may be red at a commit.

Coverage: every criterion, A1 to A21, is served by a slice, and every slice serves at least one.

notes, for T1: one page is shared by stdout and stderr, because both land in the same terminal. What the last line was
(title, heading, list or message, question, typing prompt) decides whether a blank line comes before the next; an outcome
after a list needs the caller to ask for a new part. A question or prompt leaves its line open, and the page ends it
before anything else unless the caller says Enter was pressed. Raw output between two parts, such as `load`'s exports,
gets its blank line on stderr. A terminal of unknown width counts as 80 columns.

notes, for T2: change words in the message's format, before the names and paths go in. A key may be called `my_archive`,
and a path may hold `archive`. A few common messages deserve a sentence of their own; the rest follow the three word
swaps, a capital and a full stop.

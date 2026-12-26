# D-016 — plan
D-016-home-screen · governed by: D-016-spec.md

## Tasks

- [x] T1 Terminal.app's answer about its background, tried for real in Dark and Light — serves A10 · respects Decision 4 · boundary: none in the
  product · check: a probe in the profiles Basic, Clear Dark and Clear Light, before and after a switch of the system's appearance
- [x] T2 Pages and menus use the darker colours on a light background — serves A10, A11 · respects Decisions 2, 3 · boundary: the page's palette,
  terminal detection, their tests · method: TDD · check: tests with a made-up terminal that answers light, dark, late, oddly or not at all, and one
  with text typed ahead — red on the pale title on white, on a typed letter lost, on an answer left for the shell, and on a background job stopped
- [x] T3 The entry and peek windows do the same — serves A10, A12 · boundary: the window scripts, their tests · check: the same made-up terminal
  round the real scripts, with early pastes and late answers — red on part of an early paste saved, on an answer inside a value, and on an entry that a
  late answer ends
  review: a security auditor — can asking the terminal for its background show, cut or keep any part of a key, or put anything into the shell?
- [x] T10 The security review's findings, repaired: keys go back unseen, in order and whole, the entry window keeps an early key whole, and a late or cut
  answer is dropped or ends the entry — serves A11, A12 · boundary: the question in both places, their tests · method: TDD · check: a test for each finding,
  red on `b4cc0fb`
- [x] T4 Errors sent alone to a file have no colour codes — serves A13 · boundary: the page's use of stderr, its tests · check: a run with stdout on a
  terminal and stderr in a file — red on 0.8.0's codes
- [x] T5 The short help page, `help all`, `help COMMAND`, and a suggestion for a mistyped command — serves A8, A9 · respects Decision 6 · boundary: root
  help, unknown-command errors, their tests · method: TDD for the suggestion · check: tests that every command stands on the first page, that `help all` holds every
  line of 0.8.0's page, and of near and far names — red on `get` leading to `set`, and on a guess that runs
- [x] T6 `envctl` alone shows keys, attention and next steps — serves A1, A2, A3, A4, A7 · respects Decisions 1, 5 · boundary: a home page, doctor's
  findings, the backup's date, their tests · check: screen tests for each situation at 80 and 44 columns — red on a check that did not run read as passed, on
  a repeated command, and on a warning above a failure
- [x] T7 The menu acts on a step — serves A5, A6, A14 · boundary: the home page, the menu reader, their tests · check: real runs in a made-up terminal of
  each step, of going back, leaving, a signal and a window of 24 lines — red on a terminal left changed, a lost exit code, and a pasted key repeated
  on the screen
- [x] T8 Guides, skill and website match — serves A15 · boundary: `docs/` guides, README, `operator-skill/`, `site/`, their tests · check: documentation and
  site tests, `scripts/check-site`, and a search for each old statement
- [x] T9 0.8.0 beside the new version — serves every item · boundary: none in the product · check: the plain-output comparison against 0.8.0 with only named
  differences, each situation side by side, pictures in Terminal.app, and `scripts/run-suites`
  poke: as someone who does not know envctl: make a new backup. Then: does the home screen look and feel right?
- [x] T11 The last review's findings, repaired: a pasted key never shows in the name field, the backup line claims only what envctl knows, steps that cannot
  work yet are not offered, a backup with an identity gets its command, files are taken as typed, names stay whole, a colour may follow the kind, and a
  system that refuses keys back is found by trying — serves A1, A2, A3, A4, A5, A11, A13 · boundary: the home page, the question, the menu reader, their
  tests · method: TDD · check: a test for each fault in the program, and eleven planted faults
  review T3-2: a security auditor — can the changed question, or the new name field, show, cut or keep any part of a key, or put anything into the shell?
- [x] T12 The follow-up review's findings, repaired: a paste at the menu chooses nothing, typing stays hidden from before the question until the prompt, a paste
  that pauses stays together, a key in pieces stays hidden, Ctrl-Z waits for the answer, and the fields end with their time or a signal — serves A5, A11 ·
  boundary: the question, the menu reader, the passphrase prompt, the home page, their tests · method: TDD · check: a test for each finding, red on `a908d2f`

notes: for acceptance, `.harness/staging/D-016/try.sh` opens the owner's try-out, `show.txt` holds the five situations beside 0.8.0, and `pictures/` the
Terminal.app windows on white. `.harness/staging/D-016/clean.sh COMMAND` runs a check on what is staged alone, because an unexplained
`.claude/hooks/__pycache__/` in the working tree fails the public scan; the owner has been told of it.

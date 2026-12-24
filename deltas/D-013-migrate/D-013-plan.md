# D-013 — tasks

## Tasks

- [x] T1 Read startup files: which files load, which lines can move, and why the rest cannot — serves A2, A3, A4, A5,
  A7 · respects Decisions 1, 4, 6 · boundary: a new startup-file package, `public-files.txt` · method: TDD · check:
  `go test -count=1 ./internal/startup` — red on a value decoded differently from zsh, a line inside a block offered,
  and an opened `.env`
- [x] T2 Rewrite startup files: notes in place of lines, the loading line, and undo — serves A10, A11, A12, A13, A14 ·
  respects Decisions 2, 3 · boundary: the startup-file package · method: TDD · check: `go test -count=1
  ./internal/startup` — red on a changed file overwritten, a lost permission or attribute, a file altered by a failed
  write, and any other byte changed
- [x] T3 The command: choosing screen, copy, compare, remove, undo and result — serves A1, A5, A6, A8, A9, A13, A15,
  A16, A17 · respects Decisions 1, 2, 5 · boundary: CLI command table, help, renderer's command list, new command
  files and their tests · check: `go test -count=1 -run Migrate ./internal/cli` — red on a line removed when the
  Keychain holds another value, and a value on screen
- [x] T4 End to end on the real binary and Keychain, with made-up keys and home: before, after, new terminal, undo,
  every stopping point, and a search for the values — serves A8 to A17 · boundary: acceptance tests · check:
  `go test -tags=acceptance -count=1 -run Migrate ./internal/cli` — red with the comparison before removal taken out
  review: a security auditor — can this lose a key, save a wrong one, or leak one?
- [x] T5 Guides, website line, README and skill — serves A18 · boundary: the public pages, the skill and their tests ·
  check: `go test -count=1 ./...` and `scripts/check-site`; each page read against the real command

poke: try `envctl migrate` and its undo in the made-up home folder. Does it feel clear and safe?
notes: built, reviewed and green at 39a1376; the next step is acceptance, which is the owner's. The trial for the poke is
`.harness/staging/D-013/trial.sh`, and `trial.sh clean` removes what it made. The captured walk is `walk.txt` beside it.
After acceptance, the close writes docs/product.md (envctl does not manage project environments), docs/design.md,
docs/deferrals.md and the decision record, then merges on this Mac without a push. `/release` follows.

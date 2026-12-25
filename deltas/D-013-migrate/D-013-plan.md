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
- [x] T5 Guides, website line, README and skill — serves A20 · boundary: the public pages, the skill and their tests ·
  check: `go test -count=1 ./...` and `scripts/check-site`; each page read against the real command
- [x] T6 Compare each key with the running terminal before offering it; `logout` and `bye` count as leaving the shell —
  serves A7, A10, A18 · respects Decisions 2, 7 · boundary: the startup-file package, `internal/cli/migrate.go` and its
  tests · method: TDD · check: `go test -count=1 ./internal/startup` and `go test -count=1 -run Migrate ./internal/cli` —
  red on a key moved whose newer value, or a variable built from it, comes from a file loaded in a loop, and on an old
  value copied while a loading line already exists
- [x] T7 Say on the next run whether moved Shell keys load in this terminal — serves A17, A19 · respects Decision 7 ·
  boundary: `internal/cli/migrate.go`, its unit and acceptance tests · check: `go test -count=1 -run Migrate
  ./internal/cli` and `go test -tags=acceptance -count=1 -run Migrate ./internal/cli`, started from a real zsh — red on
  "loads" shown in a terminal older than the move, and on a missing key passed over
- [x] T9 The choosing screen is drawn whole on a slow terminal — serves A6 · boundary: `internal/cli/migrate_picker.go` and
  its tests · check: `go test -count=1 -run Migrate ./internal/cli` — red on a drawing with a row missing
- [x] T8 Guides and help say what the two checks do and what they cannot see — serves A17, A20 · boundary: help, usage,
  troubleshooting, security, the captured walk · check: `go test -count=1 ./...`; each page read against the real command
  review, T6 to T9: a security auditor and the developer with the old `~/.zshrc` — can the two checks let a wrong key through, stop
  a good one for no reason, or show part of a value?

poke: try `envctl migrate` and its undo in the made-up home folder. Does it feel clear and safe?
notes: built, reviewed and green; the next step is acceptance, which is the owner's. The trial for the poke is
`.harness/staging/D-013/trial.sh`; `trial.sh again` opens a second terminal in it, and `trial.sh clean` removes it. The
captured walk is `walk.txt` beside it. After acceptance, the close writes docs/product.md (envctl does not manage project
environments), docs/design.md, docs/deferrals.md and the decision record, then merges on this Mac without a push.
`/release` follows.

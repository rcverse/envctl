# D-019 — tasks

## Tasks

- [x] T1 A reader for one `.env` file: which lines hold a value that every common reader gives, which hold one that readers disagree on, and what is no key
  (a placeholder, a reference, a public setting) — serves {A3, A8} · respects {Decision 1, 4, 5} · boundary: `internal/projects/` line reader and its test, the
  shared likely-key check in `internal/startup` · check: `go test ./internal/projects -run 'Line|File|NoKey'`, its expected values taken from ten real readers —
  red on a value that two readers give differently, and on a name taken from inside a longer value
- [ ] T2 The search: which files and folders are read, which project each belongs to, keys grouped by value, and every line that holds a given value — serves
  {A1, A2, A3, A5, A6, A8, A10} · respects {Decision 1, 2} · boundary: `internal/projects/` · check: `go test ./internal/projects`, on real folders with a real Git
  worktree — red on two worktrees counted as two projects, a followed link, a pipe that blocks, and a changed file
- [ ] T3 `envctl scan [FOLDER]`: the screen, the tick list and save step that `migrate` uses, the copies, the refusals, its help and its suggestion — serves {A4, A5,
  A6, A7, A9, A11, A12, A13} · respects {Decision 2, 3, 5, 6} · boundary: `internal/cli/`, `internal/render/render.go` command words · check: `go test ./internal/cli
  -run 'Scan|Migrate|Screen|Help|Command'` — red on both of two groups with one name chosen, a held key offered, a save before `y`, a file opened before a refusal
- [ ] T4 The home page offers it when no keys are saved, and asks for the folder; the play script's made-up home has projects — serves {A13} · boundary:
  `internal/cli/home.go`, its tests, `scripts/play` · check: `go test ./internal/cli -run Home`, then the page in `scripts/play` — red on a pasted key shown, and on a
  step offered when keys are saved
- [ ] T5 The brief's own proof with the real program: the made-up folder, the screen beside what the files hold, the folder before and after, and a search for every
  value — serves {A1–A12} · boundary: an acceptance test beside `migrate_acceptance_test.go` · check: `go test -tags=acceptance ./internal/cli -run
  AcceptanceScan` — red on a planted value in the output and on a planted write in the folder
  - review T5: a security auditor — can a value reach the screen, a file or a log, and can a file in a project steer envctl or the terminal? By `gate-reviewer`
- [ ] T6 The documents say what it does and does not do, and the decision to open `.env` files is recorded — serves {A13} · respects {Decision 1, 2, 3, 6} ·
  boundary: `docs/`, README, `site/index.html`, `operator-skill/SKILL.md` · check: each claim read against the built command; `go test ./internal/cli -run
  'Documentation|Site|Skill|Public'` and `scripts/check-site`
  - poke: one try with made-up projects — is it clear what is recommended and why, and what to do with the old lines?

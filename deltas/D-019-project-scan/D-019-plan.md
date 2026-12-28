# D-019 — tasks

## Tasks

- [x] T1 A reader for one `.env` file: which lines hold a value that every common reader gives, which hold one that readers disagree on, and what is no key
  (a placeholder, a reference, a public setting) — serves {A3, A8} · respects {Decision 1, 4, 5} · boundary: `internal/projects/` line reader and its test, the
  shared likely-key check in `internal/startup` · check: `go test ./internal/projects -run 'Line|File|NoKey'`, its expected values taken from ten real readers —
  red on a value that two readers give differently, and on a name taken from inside a longer value
- [x] T2 The search: which files and folders are read, which project each belongs to, keys grouped by value, and every line that holds a given value — serves
  {A1, A2, A3, A5, A6, A8, A10} · respects {Decision 1, 2} · boundary: `internal/projects/` · check: `go test ./internal/projects`, on real folders with a real Git
  worktree — red on two worktrees counted as two projects, a followed link, a pipe that blocks, and a changed file
- [x] T3 `envctl scan [FOLDER]`: the screen, the tick list and save step that `migrate` uses, the copies, the refusals, its help and its suggestion — serves {A4, A5,
  A6, A7, A9, A11, A12, A13} · respects {Decision 2, 3, 5, 6} · boundary: `internal/cli/`, `internal/render/render.go` command words · check: `go test ./internal/cli
  -run 'Scan|Migrate|Screen|Help|Command'` — red on both of two groups with one name chosen, a held key offered, a save before `y`, a file opened before a refusal
- [x] T4 The home page offers it when no keys are saved, and asks for the folder; the play script's made-up home has projects — serves {A13} · boundary:
  `internal/cli/home.go`, its tests, `scripts/play` · check: `go test ./internal/cli -run Home`, then the page in `scripts/play` — red on a file taken for a folder, and on
  the step missing
- [x] T5 The brief's own proof with the real program: the made-up folder, the screen beside what the files hold, the folder before and after, and a search for every
  value — serves {A1–A12} · boundary: an acceptance test beside `migrate_acceptance_test.go` · check: `go test -tags=acceptance ./internal/cli -run
  AcceptanceScan` — red on a planted value in the output and on a planted write in the folder
  - review T5: a security auditor — can a value reach the screen, a file or a log, and can a file in a project steer envctl or the terminal? By `gate-reviewer`
- [x] T6 No value or name is too long for the Keychain tool, which takes 4,095 characters as one command and runs the rest as the next: envctl refuses it before
  the tool starts — serves {A3, A7, A8} · boundary: `internal/store/`, `internal/projects/read.go`, the stand-in Keychains, `internal/cli/` wording · check: `go
  test ./internal/store ./internal/cli -run 'TooLong|Scan'`, with a stand-in that splits as the real tool does — red on another key's value replaced
- [x] T7 What several lines hold together is never read as lines of their own, and a file that cannot be read on says so — serves {A8, A9} · respects {Decision 4} ·
  boundary: `internal/projects/read.go` · check: `go test ./internal/projects`, with the reviewer's files — red on part of a value shown as a name
- [x] T8 A project is shown by the folder that holds the file, whatever its `.git` says; one repository is one project in each of Git's forms; `~/Library` in any
  capitals; names that load code are no keys — serves {A1, A2, A3} · boundary: `internal/projects/` · check: `go test ./internal/projects`, with the reviewer's
  folders and a pipe, a link and another disk — red on the user's own project named for somebody else's key
- [x] T9 A folder's name cannot pass for envctl's words or break the list, and many names do not hold up other commands — serves {A4, A9} · boundary:
  `internal/projects/find.go`, `internal/render/page.go`, `internal/cli/` list and scan · check: `go test ./internal/render ./internal/cli -run 'Width|Scan'` — red on
  a drawing taller or wider than the window
- [x] T10 The documents say what it does and does not do, and the decision to open `.env` files is recorded — serves {A13} · respects {Decision 1, 2, 3, 6} ·
  boundary: `docs/`, README, `site/index.html`, `operator-skill/SKILL.md` · check: each claim read against the built command; `go test ./internal/cli -run
  'Documentation|Site|Skill|Public'` and `scripts/check-site`
- [x] T11 The reader against thousands of random files, beside the ten real readers — serves {A8} · respects {Decision 4} · boundary: `internal/projects/read.go` ·
  check: 6,000 random files through all of them, compared with the values envctl takes — red on any value that one of them reads differently
- [x] T12 At the question, only a y pressed by itself is a yes, in `scan` and `migrate` — serves {A4} · boundary: `internal/cli/migrate_picker.go` · check: `go test
  ./internal/cli -run 'WithoutAYes|PastedWord'` — red on "maybe" that saves
- [x] T13 What the search takes for a key: no line that Node joins to an empty one, no vote from a public setting, no password beside a local host, dependency
  folders in any capitals, repositories in a folder called worktrees, and one pass over a line that goes on — serves {A1, A2, A3, A8} · boundary:
  `internal/projects/` · check: `go test ./internal/projects`, with the reviewer's cases — red on each
- [x] T14 The save rests on what is there: the files are read again after the yes, the question names the projects, other names that envctl holds are said, a value the
  service cannot take is not offered, a Keychain that cannot be listed stops the scan, and the list fits a small window — serves {A3, A5, A7, A12} · boundary:
  `internal/cli/` scan and list · check: `go test ./internal/cli -run 'Scan|Screen'` — red on an old value saved
- [x] T15 Help, page, README, website and guides say exactly that — serves {A13} · boundary: the texts the review names · check: the document and website tests
  - review T15-2: a security auditor — do the repairs of T6 to T15 hold, and can a value or a project's file still get past them? By `gate-reviewer`
- [x] T16 The reader takes only what is surely plain, and steps over a line only when it closes under every way to read its quotes — serves {A3, A8, A9} · respects
  {Decision 4} · boundary: `internal/projects/read.go` · check: `go test ./internal/projects` with the reviewer's files, and random files through ten real readers —
  red on part of a value shown, on terminal codes shown, and on a value read differently
- [x] T17 A yes is one press, a save needs a line that sets the value now, and the tests see the limits — serves {A4, A7} · boundary: `internal/cli/`,
  `internal/store/store.go`, `internal/projects/find.go`, `internal/render/page.go` · check: `go test ./internal/cli -run 'TestScan|TestMigrate|TestStoreRef'` — red on a
  held key that answers twice and on an old value saved
  - poke: one try with made-up projects — is it clear what is recommended and why, and what to do with the old lines?
- [x] T18 The words of `scan`, and of the list it shares with `migrate`, say who does what and what the user does next — serves {A4, A8, A12} · boundary:
  `internal/projects/read.go`, `internal/cli/` scan, list and scan help, their tests, `docs/troubleshooting.md` · check: `scripts/run-suites`, and the real screen at
  100 and 44 columns — red on each old sentence
  - review T18-2: a security auditor — do the new words of `scan` and `migrate` stay true in every case that shows them, and does none show more than before? By
    `gate-reviewer`
- [x] T19 The new words stay true in every case, and no advice leads to a saved key being replaced — serves {A5, A8, A12} · boundary: `internal/projects/read.go`,
  `internal/cli/` scan, list and scan help, their tests, `docs/troubleshooting.md` · check: `go test ./internal/cli -run TestScanSendsNobodyToReplaceAKey`, then both suites —
  red on `envctl set` beside a name that envctl holds, in its list or only in the Keychain, or that the list offers

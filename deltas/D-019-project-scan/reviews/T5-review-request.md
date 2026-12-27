# D-019 T5 — review request

You review a change to envctl, a macOS command-line tool that keeps a developer's own API keys in their login Keychain. This is a quality check that its
maintainers asked for before the change is documented and merged. Read as **a security auditor** and answer one question:

> Can a value reach the screen, a file or a log, and can a file in a project steer envctl or the terminal?

## What to read
- Commits `8d04a23..1eb0b7e` (tasks T1 to T5). `git diff 8d04a23 1eb0b7e`.
- `deltas/D-019-project-scan/D-019-spec.md`: the brief, acceptance 1 to 12 and decisions 1 to 6. `D-019-status.md` holds what was settled on the way.
- `AGENTS.md` for the repository's rules, `docs/security.md` for what envctl promises, and the quality baseline whose path the prompt gives, read whole.

## The path of a value at `envctl scan FOLDER`
1. `internal/cli/scan.go` refuses anyone but a person in a terminal, then calls `Find` in `internal/projects/find.go`. That walks the folder, opens each `.env`
   file, and finds the project it belongs to from `.git`.
2. `internal/projects/read.go` reads the lines: which hold a value that every common program reads alike, which are only named, and which are no key.
   `LikelyKey` in `internal/startup/parse.go` is shared with `migrate`.
3. `scan.go` reads every saved key from the Keychain to know what envctl holds, and lists the lines that still hold one.
4. The user chooses in the list that `migrate` has (`internal/cli/migrate_picker.go`), answers one question, and `save` in `internal/cli/migrate.go` stores
   each key through `internal/store/store.go`.
5. `internal/cli/home.go` asks for the folder when no keys are saved.

What reaches the screen from a project: names of variables, paths, names of folders, line numbers. No value, and no part of one, may.

## What to try
Think as somebody who controls one project under the folder, and as somebody whose files are odd without any bad intent. File contents that make part of a value
look like a name; files, folders, links, pipes and `.git` files that make envctl open, run, wait for or change something; names that steer the terminal or
imitate envctl's own page; a value that is recommended when it should not be, or saved under a name that does harm later; a change while envctl runs.
`scripts/play` builds the program with made-up keys, made-up projects, a made-up home and a stand-in Keychain, and prints a shell to run in a pseudo-terminal such as
`tmux`. The tests are `internal/projects/*_test.go`, `internal/cli/scan_test.go` and `internal/cli/scan_acceptance_test.go`:
`go test ./internal/projects`, `go test ./internal/cli -run TestScan`, `go test -tags=acceptance ./internal/cli -run AcceptanceScan`. Leave the whole suite out: it is
long, and it has run. Use made-up keys and made-up folders only, and never open a real `.env` file on this machine.

## How to answer
- Prove each finding by running it in this copy, and give the command and its output. Label anything else as judgement.
- Say for each finding whether it is **must-fix** (it breaks a promise of the brief or the contract, or the baseline's correctness floor) or **noted**.
- Answer the question first. Then list anything else you saw beneath it, a test that cannot fail among them.
- Name files by their path in the repository, and leave this machine's own paths out of what you quote.
- Propose, and do not change the work. No findings is a valid answer.

# D-019 T15-2 — review request

You review the repairs to a change to envctl, a macOS command-line tool that keeps a developer's own API keys in their login Keychain. This is a quality check that its maintainers asked for before
the owner accepts the change. Read as **a security auditor** and answer one question:

> Do the repairs of T6 to T15 hold, and can a value, or a file in a project, still get past them?

## What to read
- `git diff 1eb0b7e HEAD` (tasks T6 to T15), beside the whole of `internal/projects/`, `internal/cli/scan.go`, `internal/cli/migrate_picker.go` and `save` in `internal/cli/migrate.go`.
- `deltas/D-019-project-scan/D-019-spec.md`: the brief, acceptance 1 to 13 and decisions 1 to 6. `D-019-status.md` holds what was settled on the way and what waits for the owner.
- `reviews/T5-review-reply.md` and `reviews/delta-review-reply.md`: the findings that the repairs answer.
- `AGENTS.md` for the repository's rules, `docs/security.md` for what envctl promises, and the quality baseline whose path the prompt gives, read whole.

## What to try
- The reader, `internal/projects/read.go`: does any file make part of a longer value a name on the screen, or a value that a common program reads differently? Which programs were compared stands in
  `read_test.go`. Node, bash and zsh are on this Mac.
- The limit in `internal/store/store.go`: can any command that envctl gives `security -i` still be read as two, through any command and any name, value or service?
- The question before a save, in `scan` and `migrate`: can anything but a deliberate `y` be taken for a yes, and does a deliberate one always count?
- The files read again after the yes, the Keychain listed once, `.git` files, names of folders, and small windows.
- `scripts/play` builds the program with made-up keys, made-up projects and a stand-in Keychain, and prints a shell to run in a pseudo-terminal such as `tmux`. The tests are
  `go test ./internal/projects`, `go test ./internal/cli -run 'TestScan|TestMigrate|TestStoreRefuses'` and `go test -tags=acceptance ./internal/cli -run AcceptanceScan`. Leave the whole suite out: it
  is long, and it has run. Use made-up keys and folders only, and never open a real `.env` file on this machine.

## How to answer
- Prove each finding by running it in this copy, and give the command and its output. Label anything else as judgement.
- Say for each finding whether it is **must-fix** (it breaks a promise of the brief or the contract, or the baseline's correctness floor) or **noted**.
- Answer the question first, with one line for each earlier finding that is not closed. Then list anything else beneath it.
- Name files by their path in the repository, and leave this machine's own paths out of what you quote. Write findings down as you go.
- Propose, and do not change the work. No findings is a valid answer.

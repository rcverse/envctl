# Review request: D-013, the terminal checks, T6 to T9

Read as two people: a security auditor hostile to this work, and the developer whose fifteen-year-old `~/.zshrc` it will
run on. The one question: **can the two checks let a wrong key through, stop a good one for no reason, or show part of a
value?** Answer it first. List anything else you saw beneath the answer.

Subject: `git diff f312331..2f67b62 -- internal docs` in this repository. `envctl migrate` moves API keys from zsh startup
files to the macOS Keychain. This change compares each key with the terminal envctl runs in before offering it, and on
the next run says whether moved keys load. It also changes how the choosing screen waits for keys.

- What it must do: `deltas/D-013-migrate/D-013-spec.md`, the brief first, then Acceptance 7, 10, 17, 18 and 19 and
  Decision 7. The tasks are T6 to T9 in `D-013-plan.md`; the `settled` lines are in `D-013-status.md`.
- Repository rules: `AGENTS.md`, `docs/security.md`, `docs/design.md`. Skip what `go vet` and `gofmt` catch.
- The paths to follow: `Disagrees`, `ChangedSince` and the `leaves` patterns in `internal/startup`; `move`, `checkMoved`
  and `terminalOpened` in `internal/cli/migrate.go`; `readMenu` in `internal/cli/migrate_picker.go`.
- Terminals to think about: a login and a non-login shell, tmux, an editor's built-in terminal, ssh, a terminal opened
  before the move, and one opened from an app that was running before it.
- Of the tests, ask: does each one fail when the behaviour it names is broken?
- Of the guides, ask: does each message and step match what the command does?

Prove findings by running them, in a scratch copy outside this repository. These take seconds:
`go test -count=1 ./internal/startup`, `go test -count=1 -run Migrate ./internal/cli`, and
`go test -tags=acceptance -count=1 -run AcceptanceMigrate ./internal/cli`, which uses made-up keys under a throwaway
Keychain service. Label anything you did not run as judgement.

Read the harness's quality baseline whole first; the prompt gives its path. It is the floor for correctness, safety and
test honesty.

Limits: review the commit, not the tree. Do not edit, commit or delete anything in this repository. Never read the real
`~/.z*` files, real secret files, the real environment's values, or Keychain items under the service `envctl`. Use
made-up values only.

Answer in Markdown: a verdict of one sentence; findings by severity (critical: a key lost, wrong or leaked; high; medium;
low), each with `file:line`, what triggers it, the evidence, and the smallest repair; then what you checked and found
sound; then what you could not verify.

# Review request: `envctl migrate`, T1 to T4

Read as a security auditor hostile to this work. The one question: **can this lose a key, save a wrong one, or leak
one?** Answer it first. List anything else you saw beneath the answer.

Subject: `git diff 9aa1037..7bcbad5 -- internal` in this repository. `envctl migrate` finds API keys in a person's zsh
startup files, copies them to the macOS Keychain, then removes the old lines. `--undo` puts lines back.

- What it must do: `deltas/D-013-migrate/D-013-spec.md`, the brief first, then Acceptance 1 to 17.
- Repository rules: `AGENTS.md`, `docs/security.md`, `docs/design.md`. Skip what `go vet` and `gofmt` catch.
- The path a value travels: a startup file, `internal/startup/scan.go` and `parse.go`, `internal/cli/migrate.go`,
  `internal/store/store.go`, the Keychain; and back through `internal/startup/edit.go` for undo.
- Also ask of the tests: does each one fail when the behaviour it names is broken?

Prove findings by running them, in a scratch copy outside this repository:
`go test -count=1 ./internal/startup` and `go test -count=1 -run Migrate ./internal/cli` take seconds, and
`go test -tags=acceptance -count=1 -run AcceptanceMigrate ./internal/cli` uses made-up keys under a throwaway Keychain
service. Try odd but realistic zsh files, file-system states, signals, and envctl's own state changing between steps.
Label anything you did not run as judgement.

Limits: the working tree has unrelated documentation edits in progress; review the commit, not the tree. Do not edit,
commit or delete anything in this repository. Never read the real `~/.z*` files, real secret files, the real
environment, or Keychain items under the service `envctl`. Use made-up values only.

Answer in Markdown: a verdict of one sentence; findings by severity (critical: a key lost, wrong or leaked; high; medium;
low), each with `file:line`, the input or sequence that triggers it, the evidence, and the smallest repair; then what you
checked and found sound; then what you could not verify.

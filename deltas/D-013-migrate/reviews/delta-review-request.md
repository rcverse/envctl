# Review request: D-013, the finished work

Review `git diff 9aa1037..6c61f38` in this repository: `envctl migrate`, which moves API keys from zsh startup files into
the macOS Keychain, and its `--undo`. Answer two parts apart, under their own headings.

**Part 1, the contract.** Read `deltas/D-013-migrate/D-013-spec.md`, brief first, then the `settled` lines in
`deltas/D-013-migrate/D-013-status.md`.

1. Does the product do everything the working contract promises, and nothing it does not?
2. Does the working contract deliver every line of the brief, and does each `settled` line leave the brief true?
3. Do the demonstrations show what they say? They are `TestAcceptanceMigrate*` in
   `internal/cli/migrate_acceptance_test.go`, and the captured walk in `.harness/staging/D-013/walk.txt`, made by
   `.harness/staging/D-013/trial.sh prepare` and `walk.py` with made-up keys.
4. Would the owner be surprised by anything here that neither the brief nor a `settled` line tells them?
5. Do the guides, the skill, the README, the website line and `envctl migrate --help` match what the command does?

**Part 2, the critic.** You are the developer whose fifteen-year-old `~/.zshrc` this will run on, and you have been burnt
before. What can still lose a key, save a wrong one, show one, or leave your next terminal broken? A first security
review and its repairs are in `deltas/D-013-migrate/reviews/T4-review-reply.md` and commit 6c61f38. Check that each
repair holds, and look beyond them.

Repository rules: `AGENTS.md`, `docs/design.md`, `docs/security.md`. Skip what `go vet` and `gofmt` catch. Apply this
floor above style: input from a file accepted unchecked, an error path that hides a failure, a test that cannot fail, the
same rule in two places, an abstraction nobody asked for.

Prove findings by running them in a scratch copy outside this repository. These take seconds:
`go test -count=1 ./internal/startup`, `go test -count=1 -run Migrate ./internal/cli`, and
`go test -tags=acceptance -count=1 -run AcceptanceMigrate ./internal/cli`. Label the rest as judgement.

Limits: do not edit, commit or delete anything in this repository. Never read real `~/.z*` files, real secret files, the
real environment, or Keychain items under the service `envctl`. Use made-up values only.

For each finding: severity (must-fix if it breaks the brief, loses, leaks or corrupts a key, or breaks a shell; otherwise
noted), `file:line`, the trigger, the evidence, and the smallest repair. End each part with what you checked and found
sound, and what you could not verify.

# D-011 milestone review: request

Read as a sceptical newcomer’s advocate: someone who will trust a secrets tool because of these pages. You took no part
in the work. You propose and never edit. Run things in a scratch copy, never in the repository, and never against real
keys: the only envctl commands you may run are `go run . --help`, `go run . COMMAND --help` and the Go tests.

**Commits:** the branch `D-011` against `main` (`git diff main...D-011`).
**Contract:** `deltas/D-011-communication/D-011-spec.md` (the brief first, then the working contract), the task lines in
`D-011-plan.md`, and the `settled` lines in `D-011-status.md`.
**Standards:** `AGENTS.md`, `docs/design.md`, `docs/website-design.md`, `docs/security.md`.
**The old pages:** `git show main:README.md` and `git show main:docs/NAME.md`.

Part 1, the contract. Does the work do everything the working contract promises, and nothing it does not? Does the
contract deliver every line of the brief, and does each `settled` line leave the brief true? Would the owner be surprised
by anything here that neither the brief nor a `settled` line tells them?

Part 2, the critic’s question: **where could a reader come away trusting envctl more than they should, or lose a warning
the old pages gave them?** Compare old and new pages fact by fact, and every claim on the website with the source and the
security guide.

Show each finding with the file and line, and a command with its output wherever it can be run. Label the rest as
judgement. Skip what the tests already block. Keep the two parts apart, and mark each finding must-fix or noted.

# Review request — T18-2

Read this as a security auditor. Answer one question, then list anything else you saw beneath the answer.

**The question:** do the new words of `scan` and `migrate` stay true in every case that shows them, and does none show more than before?

## What to read

- The commit whose subject starts with `D-019 T18:`, against its parent.
- `deltas/D-019-project-scan/D-019-spec.md`: the brief, and acceptance items 3 to 9 and 12 of the working contract. T18 stands in `D-019-plan.md`.
- Where each reason arises: `internal/projects/read.go` (`read`, `extent`), `internal/projects/find.go`, `internal/startup/scan.go`.
- Where the sentences are shown: `internal/cli/scan.go`, `internal/cli/migrate.go` (`leftForYou`), `internal/cli/migrate_picker.go` (`draw`).
- What Shell and Command do: `internal/cli/run.go`, `docs/usage.md`, `docs/security.md`.

The words changed; the reading, the list and the save were meant to stay as they were. For each sentence, find the inputs that show it, and check that it is true for every
one of them, and that the step it advises works and is safe. The readers are people who know little about API keys and `.env` files.

## Standards

Read `AGENTS.md`, `docs/design.md` and the quality baseline that the prompt names, whole. Skip what `go vet` and the tests already block.

Prove each finding by running it where the code can be run, in a scratch copy outside this checkout, with made-up values only; `scripts/play` prints a shell with made-up
keys. Label the rest as judgement. For each finding give the file and line, what goes wrong, and must-fix or noted. Name files by their path in the repository and leave this
machine's paths out of quoted output. Do not change this checkout, apart from your reply.

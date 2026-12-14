# D-007 milestone review — brief

You are the milestone reviewer for delta D-007 (the cutover from the zsh envctl to the Go envctl) in the
repository at `~/Dev/envctl-go`. Read as its harshest critic. You propose and never edit: run read-only
commands only, change no file, and do not rerun the delta's checks. Your final message is filed verbatim
as `deltas/D-007-cutover/reviews/delta-review-reply.md`, a public file.

First read `~/.claude/skills/harness-build/references/disciplines/quality-baseline.md` whole: it is the
correctness, safety and test-honesty floor you read against. The repository's own rules are in
`AGENTS.md`.

## The work, pinned

- Branch `D-007`, base `cfd087d` (on `main`), head `6c3ba4a`: `git log cfd087d..6c3ba4a` and
  `git diff cfd087d..6c3ba4a`. If the branch head has moved past `6c3ba4a`, review `6c3ba4a` and say so.
- The delta's records: `deltas/D-007-cutover/` — `D-007-spec.md` (the contract, with its amendment),
  `D-007-plan.md` (slices, tasks and their status slots, which hold the evidence), `D-007-status.md`
  (dated events), and the three earlier review replies with their triage in status.
- Documentation the delta changed: `docs/cutover.md`, `docs/product.md`, `docs/release.md`,
  `docs/deferrals.md`; the public file manifest `public-files.txt` and its tests (`manifest_test.go`,
  `public_safety_test.go`, `documentation_test.go`).
- Untracked machinery the delta ran on the owner's machine, in the gitignored
  `.harness/staging/D-007/`: `cutover` (save · parity · switch · rollback), `rehearse`, `shell-names`,
  `e2e` (the everyday-use run and rollback drill), and the logs in `evidence/` named `rehearsal-*.log`
  and `e2e-*.log`.

## Part 1 — the contract

Does the delivered work do everything the contract promises, and nothing it does not? The contract is
`deltas/D-007-cutover/D-007-spec.md`: Delivers, the ten Acceptance criteria (A8 as amended), the
Non-goals and the ten Decisions. Check each criterion against the evidence the plan's status slots and
the status events record, and against the repository's tree at the head. Look across the slice seams
no slice review could see: whether a later slice undid or weakened what an earlier one proved, whether
the amendment (A8 and Decisions 7 and 10) is carried through consistently, and whether any delivered
change reaches a Non-goal. For each criterion, say met, partly met or not met, with the evidence you
relied on.

## Part 2 — the critic: a security auditor

**Could any step of this delta have put a real secret value or a real credential name into output, a
record, or the public tree?** The public tree is every file `public-files.txt` lists; the delta's
records under `deltas/` are among them. Consider what the agent's tools printed during the work, as the
records and logs show it; every committed file on the branch, including the review replies; the paths
a value travels in `cutover`, `shell-names` and `e2e`; and whether a later reader of the public files
could reconstruct a real credential name or a private absolute path from them.

## Rules

- The owner's real store is off limits. Never read anything under `~/.config/envctl` or
  `~/.local/share/envctl`, the backup archives in `~/Documents`, the files named `S2-names-*` in
  `.harness/staging/D-007/evidence/`, or the Keychain. Never run `security`, any `envctl` binary,
  `~/Dev/envctl/envctl`, or the scripts in `.harness/staging/D-007/`.
- If you find a real credential name or an absolute home path in a public file, cite the file and line
  and describe it; do not repeat the name or the path in your reply.
- Your reply is public: use home-relative paths (`~/…`) and synthetic names only.

## Reply

Markdown, with the two parts kept apart under their own headings and never merged or reranked across
them. In each part: a two-line answer to its question, then findings, each marked **must-fix** or
**noted**, with file and line, the concrete failure, and a proposed fix. Then a short list of what you
checked and found sound, the counts per part, and what you ran and what you only read.

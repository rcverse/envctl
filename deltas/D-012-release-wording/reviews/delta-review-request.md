# D-012 — milestone review request

You took no part in this work. Read it as its harshest critic. Propose; never edit the work.

**Commits:** base `53a46b6` (main), head `dd94c0a` on branch `D-012` in this repository. Read `git diff 53a46b6..dd94c0a`.

**Read first:** `AGENTS.md`; `deltas/D-012-release-wording/D-012-spec.md` whole (the owner's brief, then the working
contract); `D-012-plan.md` and `D-012-status.md` beside it (there are no `settled` lines); `operator-skill/SKILL.md` whole;
`docs/security.md`; and the harness-build skill’s `references/disciplines/quality-baseline.md` whole.
The repository's own rules control style and structure. Skip what its tests already block.

**Answer in two parts, kept apart.**

*Part 1, the contract.* Does the product do everything the working contract promises, and nothing it does not? Does the
contract deliver every line of the brief? Does each demonstration below show what it says? Would the owner be surprised by
anything here that the brief does not tell them?

*Part 2, the critic: a security auditor.* Can any new line in the skill, read with the rest of it, lead an agent to
read, repeat or keep a key's value? Follow the linked guides as an agent would.

**Demonstrations**
- Restore, 0.5.0 against this build on one made-up archive: `.harness/staging/D-012/{old,new}-{new,mixed,fault}.txt`
  (new Mac, mixed plan, a listed name whose value is gone), and `.plain` for the script-facing output. The script is
  `restore-compare.sh` beside them.
- The skill, 0.5.0 against this version: `.harness/staging/D-012/trial/situations.md` and `replies.md`, a summary of one
  run each.
- Homebrew: the formula generated from the published checksums passed `brew style` and differed from the published one in
  the description alone.
- At `dd94c0a`: `go vet ./...`, `go test -count=1 ./...` and `go test -tags=acceptance -count=1 ./...` all exited 0.
  `scripts/check-site` passed at 8a7eaea, and nothing under site/ has changed since.

**Proof.** Show each finding with a command and its output where it can be run, in a scratch copy outside the repository
(`git worktree` is not needed; use `git archive`). Label the rest as judgement. Do not run envctl against the real
Keychain or the default configuration, do not start envctl's entry window, and do not re-run the full suites. No findings
is a valid result. Label each finding must-fix (breaks correctness or safety, or misses the brief or contract) or noted.

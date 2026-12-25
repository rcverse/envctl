# Review request — D-015, the whole delta

Two parts, answered apart in one reply. Commits: `v0.7.0..b3438b8` on branch `D-015`; 0.7.0 is tag `v0.7.0`.

## Part 1 — the contract
Read `deltas/D-015-safe-defaults/D-015-spec.md` whole (the brief is the owner's, with their rulings; the working contract is what build
worked from), `D-015-status.md` (each `settled` line was decided along the way; the `waits` line is open for the owner) and `D-015-plan.md`.

- Does the product do everything the 14 acceptance items and 6 decisions promise, and nothing they do not?
- Does the contract deliver every line of the brief, and does each `settled` line leave the brief true?
- Does each demonstration below show what it says?
- Would the owner be surprised by anything here that neither the brief nor a `settled` or `waits` line tells them?

**The demonstrations**, on `b3438b8`
1. Each promise with 0.7.0 and then the new version: `.harness/staging/D-015/show.sh`, its output in `show.txt`. The program behind it is a stand-in
   Keychain with made-up keys.
2. Plain, JSON, `export`, `load` and `manifest` output compared byte for byte with 0.7.0 by `.harness/staging/D-015/plain.py OLD NEW`: 211 cases, 7
   differ: `run --help`, two runs that print a key, the two cases of two different entries, and the agent skill twice.
3. The entry window for the owner to try: `.harness/staging/D-015/play.sh` (it opens a window on this Mac; use `--no-window` to prepare it only).
4. In Claude Code's sandbox component, `@anthropic-ai/sandbox-runtime` 0.0.84: `run` and `list` work and a change is refused, once with a throwaway item in the
   real Keychain; 0.7.0's `run` fails there. A buffered server left running showed a whole key in 16 of 72 runs before the repair and 0 of 72 after.
5. Both suites, `scripts/run-suites`: every part passes, 338 plain and 398 acceptance tests in `internal/cli`. `scripts/check-site`: 35 of 35 at six sizes, on
   `bf75cc0`; the website has not changed since.

## Part 2 — the critic
Read as **someone who uses envctl 0.7.0 every day, with scripts and agents that call it, and upgrades tonight**: what stops working, behaves
differently without saying so, or tells me something untrue?

Worth trying: scripts that capture, pipe, redirect or tee `envctl run`; programs that write binary data, progress bars or very long lines, read standard
input, or start servers; `set` and `ask` from an agent with the 0.7.0 skill still installed; state files written by 0.7.0 read by the new version and
the other way round; every guide's commands and sentences against what the program does, the new sections above all: `docs/usage.md`,
`docs/security.md`, `docs/recovery.md`, `docs/agent-setup.md`, `docs/troubleshooting.md`, `operator-skill/SKILL.md`, `site/index.html`.
Masking had a security review of its own (`T7-review-reply.md`); check that its findings are repaired as `D-015-status.md` says, and spend no more on it than that.

## How to answer
Standards: `AGENTS.md`, `docs/design.md`, `docs/context.md`, and the baseline whose path your prompt gives. Truth files (`docs/product.md`,
`docs/design.md`, `docs/deferrals.md`, `docs/decisions/`) are written back after acceptance, so their old wording is no finding, and neither is the version number,
which the release sets. Show each finding with a file and line, what you ran and what it printed; label the rest as judgement. For each, say whether it is new since 0.7.0
and what a user would meet. Keep the parts under their own headings, with no shared ranking. No findings is a valid answer.

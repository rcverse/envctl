# D-007 cutover — closed 2026-12-14
normal · opened 2026-12-13 · 3 slices ·
full record: tag `archive/D-007` (`git show archive/D-007:deltas/D-007-cutover/D-007-status.md`)

**Delivered.** The owner's shells and agents run the accepted Go envctl 0.4.0 against the
credentials they already held, every value proven identical before the switch, with a rehearsed and
live-drilled way back; the zsh repository is renamed `envctl-zsh` and archived.

**How it went.** Three security reviews of the cutover helper (Sonnet, Kimi, an Opus re-read) drove
a strict non-executing parity parser and a locked rollback that refuses while Go commands run. The
owner reverted an `envctl skill` install in favour of `npx skills`. The S2 operations review showed
rollback depends on a runbook nobody would find; the owner then replaced the seven days of daily use
with a planned everyday-use run and a live rollback drill (amendment to A8, Decisions 7 and 10). A
premature acceptance was withdrawn and asked again after a live typed-entry check. The Codex
milestone review made the run re-check a fresh shell, `list` and `doctor` after every step, aligned
the runbook with the in-place route, and recorded the A1 order as a variance.

**Where the results live.** `docs/cutover.md` (route, record, rollback); `docs/product.md` (the
owner's daily envctl); `docs/release.md`; `docs/decisions/2026-12-14-adopt-live-store-in-place.md`;
`docs/deferrals.md` §Cutover follow-ups and the release entry.

**Left out.** The going-public work (release number, channel, the Go repository, the README's
`npx skills` route) and the cutover follow-ups in `docs/deferrals.md`, the product fixes among them
taken up by the next delta.

# D-008 — status
D-008-cutover-fixes · governed by: D-008-intent.md · depth: normal · opened: 2026-12-14

- 2026-12-14 · mode announced: New delta
- 2026-12-14 · render approved — depth normal, confirmed by the owner
- 2026-12-14 · stops: as AGENTS.md, except plan approval is delegated (the owner, 2026-12-14)
- 2026-12-14 · plan approved — delegated (stops line, 2026-12-14)
- 2026-12-14 · entry: fresh — duties run: branch cut (D-008 from main at 8cf2c0d), clean tree, no baseline needed · reconciled: none
- 2026-12-14 · S1 closed: T1–T7 verified, candidate 0.4.1 built twice identical with every mechanical gate passing · S2 unfolded into T8 (upgrade), T9 (skill at 0.4.1), T10 (records), all inline · poke offered: S2 — go-ahead for the upgrade and the skill, then the owner's passphrase check with Ctrl-U at a restore dry run
- 2026-12-14 · S2 closed (T8–T10 verified; carry-forward: none) · suite: `go test -count=1 ./...` and `go test -tags=acceptance -count=1 ./...` → ok, at a6435e8 (main contained) · milestone reviewer: Codex headless, gpt-6.2-sol at high (owner-named) · brief committed at reviews/delta-review-brief.md, pinned to 8cf2c0d..a6435e8 · the owner's passphrase check is pending
- 2026-12-14 · review: delta — Codex headless, gpt-6.2-sol at high (owner-named) — contract part: 6 must-fix, 2 noted (3 met, 6 partly met); security part: 3 must-fix, 2 noted
- 2026-12-14 · triage delta review: A1 (Ctrl-H erases one byte at `age`'s prompt, and the prompt should follow the terminal's own erase, word-erase and kill characters) → escalation below; A2 and security 1 (signal handling must cover the whole raw-mode span, a late signal must not be swallowed, unread input must be discarded on abort) → T2 reset; A3 (no hybrid `load` test) → T3 reset; A4 (a trailing comment or quoted text counted as the hook) → T4 reset; A6 and security 3 (link text compared instead of the directory reached) → T6 reset; A5 and security 2 (a dry run's index lock can create the state folder and `.index-lock`) triaged noted — every Go read takes that lock and D-007 accepted the side effect — and entered in docs/deferrals.md; noted: the test's Darwin-only termios call, docs/security.md naming the Linux evidence's version, wiping the prompt's discarded bytes, the stamp assertion's ignored read errors → fixed in the reset tasks; T7, T8, T9 reset — the fixed build replaces the uninstalled-elsewhere 0.4.1 file and is checked again
- 2026-12-14 · escalation: A1 — at `age`'s prompt Ctrl-H erases one byte and the terminal's own control characters decide the editing keys; A1 promises Ctrl-H erases a whole character → harness-spec
- 2026-12-14 · amendment: A1 — the prompt follows the terminal's own line-kill, word-erase and erase characters as `age`'s prompt does, and Ctrl-H erases one byte; owner approved 2026-12-14
- 2026-12-14 · re-sync: A1 — T1 reset to follow the terminal's control characters; T7–T9 already reset by the review triage — covered by amendment 2026-12-14

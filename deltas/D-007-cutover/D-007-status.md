# D-007 — status
D-007-cutover · governed by: D-007-intent.md · depth: normal · opened: 2026-12-13

- 2026-12-13 · mode announced: New delta
- 2026-12-13 · render approved
- 2026-12-13 · stops: as AGENTS.md, except plan approval delegated to the agent
- 2026-12-13 · plan approved — delegated (2026-12-13)
- 2026-12-13 · entry: fresh — duties run: branch cut (clean tree, no baseline needed) · reconciled: none
- 2026-12-13 · review: S1 — cold helper · standard (Sonnet) — 4 must-fix, 10 noted — triage pending the second reviewer
- 2026-12-13 · second reviewer named by the owner for S1: Kimi K3.1 Pro through pi, read-only — reply pending
- 2026-12-13 · review: S1 — Kimi K3.1 Pro via pi (owner-named second reviewer) — 6 must-fix, 1 noted — triaged 2026-12-13
- 2026-12-13 · triage S1: Sonnet M1–M4 fixed, N1–N5 and N7–N10 fixed, N6 accepted (Go reads create an empty .index-lock); Kimi 1–6 fixed, 7 fixed; verified by a full synthetic rehearsal on the final helper
- 2026-12-13 · poke offered: S1 — accept the 0.4.0 candidate, install it, make the zsh backup, Go dry run on the live store, save, parity
- 2026-12-14 · entry: resume — duties run: none · reconciled: none — clean tree; no walkthrough step run yet (Go binary not installed, no recovery snapshot)
- 2026-12-14 · poke offered: S1 — again, in two stages: install, zsh backup and Go dry run first; save and parity after the owner settles the second reviewer's re-read of the final helper
- 2026-12-14 · third reviewer named by the owner for S1: a fresh Opus helper (in place of a Kimi re-read), re-reading the final cutover helper (sha256 52eaa944…) before the owner's save and parity — reply pending
- 2026-12-14 · Opus reviewer stopped at a usage limit before reading; resumed after the reset — reply pending
- 2026-12-14 · owner go-ahead for the agent to run walkthrough steps 1–3: step 1 done — Go binary copied to ~/.local/share/envctl/bin/envctl-0.4.0, sha256 e0251d8c… identical to the candidate, PATH link still the zsh tool · steps 2–3 (zsh backup, then the Go dry run) started in a Terminal window of the owner's, passphrase entered by the owner — counts pending
- 2026-12-14 · review: S1 re-read — fresh Opus helper (owner-named third reviewer) on the final cutover helper (sha256 52eaa944…) — 1 must-fix, 5 noted — triage below
- 2026-12-14 · triage S1 re-read: Opus must-fix 1 fixed (rollback refuses while a Go envctl process runs, and checks again after the link swap); noted 1 fixed (inherited settings count only in the rehearsal), noted 2 fixed (switch and rollback targets checked before any change; a disk failure's leftovers named in the error), noted 3 fixed (Go removals reported; a missing index restored), noted 4 fixed (rehearsal cases added), noted 5 → walkthrough asks for the backup's K of N and cross-checks four counts · T4 reset and redone: red on the reviewed helper, green on helper 251549d2…, value scan 0
- 2026-12-14 · slip: the Terminal window's dry-run half picks the archive with `ls -t`, which the owner's shell aliases to eza, so it stops with a usage error before any read; corrected line given to the owner and written into the walkthrough (zsh glob for the newest archive)
- 2026-12-14 · walkthrough step 2 done by the owner: zsh backup complete, K = N = 10, new archive in ~/Documents (UTC stamp 20261214-013825) · the window's dry-run half stopped with the predicted usage error before any read · step 3 re-run in a fresh Terminal window of the owner's, on that archive by its full name, passphrase entered by the owner — skip= count and candidate acceptance pending
- 2026-12-14 · walkthrough step 3, first try: the Go dry run could not decrypt the new archive · synthetic probe (age 1.4.0 `-p` archive, throwaway state, service envctl-d007-probe, driven through a pseudo-terminal): right passphrase → plan add=1; wrong → the same error; a slip fixed with Delete or Ctrl-H → plan add=1; so the cause is the passphrase as typed, not the format or the prompt · noted for the checkpoint: the Go prompt reads keys raw, so Ctrl-U and Ctrl-W do not clear what was typed as they do at age's own prompt · step 3 retry pending, owner's hands
- 2026-12-14 · walkthrough step 3 done by the owner on the retry: Go dry run plan add=0 skip=10 overwrite=0 keep=0 conflict=0 — skip= equals the backup's K = N = 10 · stage 1 counts agree · candidate acceptance and stage 2 (save, parity) pending, owner's hands
- 2026-12-14 · walkthrough stage 2 done by the owner: `cutover save` → saved: 10 names (snapshot index and backup-state byte-identical to live, mode 600; previous link recorded) · `cutover parity` → 10 indexed names, all same · all four counts agree (backup 10, dry-run skip 10, saved 10, parity 10) · PATH link still the zsh tool · candidate acceptance asked
- 2026-12-14 · poke ruled: S1 — the owner accepted the 0.4.0 candidate (darwin arm64 sha256 e0251d8c…); walkthrough passed with all four counts at 10 (backup 10 of 10, dry-run skip=10, saved 10, parity all same)
- 2026-12-14 · S1 closed: carry-forward written · S2 unfolded into T5–T9, all inline; skill dry run with the accepted binary shown (source version 0.4.0; both skill targets `create`) · reviewer for S2 and the switch go-ahead asked
- 2026-12-14 · poke ruled: S2 — go-ahead for the switch and the checks after it; skill install approved, to run after the switch checks pass; S2 reviewer: a fresh Opus helper · the `run --only` command not yet chosen (the owner asked what it is for)

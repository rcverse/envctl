# D-008 — plan
D-008-cutover-fixes · governed by: D-008-spec.md · depth: normal · approved: 2026-12-14 (delegated)

## Arrangement
Linear: the fixes and the 0.4.1 candidate first, in the repository alone; then the upgrade of the
owner's installation and the records. Commits on the delta branch `D-008` under this plan's standing
permission; the upgrade, which changes the owner's installation, waits for the owner's go-ahead.
milestone review: the contract · a security auditor — can any changed path let a passphrase or a
credential value reach output, disk or logs, or weaken an archive's encryption? · reviewer: —

## Slices — one working set each
- S1 fixes and candidate — serves A1, A2, A3, A4, A5, A6, A7 · slice check: each fix has a test that
  fails on the 0.4.0 behaviour and passes after; the full trusted check passes; two 0.4.1 candidate
  builds match byte for byte with every mechanical gate passing · one working set: the Go source,
  its tests and the version metadata
  review: none — the milestone review covers it before acceptance
  sketch: passphrase line editing and signal restoration in the masked prompt; post-quantum and
  mixed-kind recipient handling in backup; the guarded hook match in doctor; the dry-run option rule
  in restore; link resolution in skill-target inspection; version 0.4.1 in binary and skill; two
  candidate builds and the release gates
  carry-forward: open
- S2 upgrade and records — serves A8, A9 · slice check: `envctl` resolves to the 0.4.1 binary
  beside 0.4.0; a fresh shell gets every credential; `list` and `doctor` agree, with no hook warning;
  the skill reads 0.4.1 through `npx skills`; the deferrals and install records name what changed ·
  one working set: the owner's installation and the truth files
  poke: go-ahead for the upgrade · this needs your hands: type at the new passphrase prompt, using
  Ctrl-U and Ctrl-W, to make and open a throwaway backup
  review: none — the milestone review covers it
  sketch: copy the accepted darwin binary beside 0.4.0, move the link, fresh-shell, list and doctor
  checks; re-add the skill with `npx skills`; the owner's prompt check on a throwaway archive;
  deferrals crossed off, install records updated
  carry-forward: open

## Tasks — each slice's join here when it unfolds

## Coverage
Every criterion is served: A1–A7 by S1, A8–A9 by S2; every slice serves at least one. No slice
check reaches a non-goal: none publishes, pushes, creates the Go repository, runs release acceptance
or the Linux rehearsal, or changes the store format, service, state directory or shell line.

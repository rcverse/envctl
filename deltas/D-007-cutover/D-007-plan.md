# D-007 — plan
D-007-cutover · governed by: D-007-spec.md · depth: normal · approved: 2026-12-13 (delegated)

## Arrangement
Linear: each stage needs the one before it — nothing switches before the recovery point and parity
hold, and nothing retires before the seven days of daily use. Commits on the delta branch `D-007`
under this plan's standing permission; every step that reads or writes real credentials, writes
outside this repository, or touches GitHub still waits for the owner's go-ahead (Decision 8,
`docs/irreversibles.md`). Helper scripts that touch live state live under `.harness/staging/D-007/`
(gitignored), so cutover machinery never enters the public tree.
milestone review: the contract · a security auditor — could any step have put a real value or a
real credential name into output, a record, or the public tree? · reviewer: Codex headless, gpt-6.2-sol at high effort (owner-named)

## Slices — one working set each
- S1 prove and prepare — serves A1, A2, A3, A4 · slice check: the owner has accepted the 0.4.0
  candidate; on synthetic state the switch → Go write → rollback sequence leaves the zsh tool listing
  and exporting every name, and the parity check reports `same` and `different` correctly for a
  planted mismatch; on live state the zsh backup's dry run lists exactly the live names and parity
  reports `same` for every name · one working set: the candidate, the rehearsal and the three
  owner-run scripts (recovery point, parity, rollback), all before any live write
  poke: accept the candidate · this needs your hands: make the zsh backup with your passphrase, and
  run the parity check on your live secrets
  review: a security auditor — can the parity, backup or rollback scripts let a secret value reach
  the terminal, disk, logs or the agent? · reviewer: cold helper · standard
  tasks: T1, T2, T3, T4
  carry-forward: the accepted candidate (darwin arm64 0.4.0, sha256 e0251d8c…) is already at
  ~/.local/share/envctl/bin/envctl-0.4.0, so S2 checks its checksum and does not copy again. Live
  recovery point: zsh backup of 10 of 10 names (archive in ~/Documents, UTC stamp 20261214-013825);
  `cutover save` snapshot in ~/.local/share/envctl/cutover-recovery, equal to the live index and
  backup-state; parity 10 same; the PATH link still names the zsh tool. The cutover helper is the one
  at sha256 251549d2…; `cutover switch` refuses when the link or the index changed since save — then
  move the snapshot aside and save again. Rollback runbook: stop every Go envctl process first,
  including `envctl run` wrappers and open entry windows (rollback refuses while one runs), then run
  rollback a second time to see `left as it is`. Accepted side effect: Go reads create an empty
  `.index-lock` in the state folder. The owner's `ls` is eza: commands handed to the owner pick files
  with zsh globs or `/bin/ls`. The Go passphrase prompt reads keys raw, so Ctrl-U and Ctrl-W do not
  erase — say so before the owner's Go backup. Product quirks for the deferrals list at close: that
  prompt; `restore --dry-run --no-interaction` demands `--yes` although a dry run writes nothing.
- S2 switch, agent surface and everyday-use run — serves A4, A5, A6, A7, A8 · slice check: `envctl` resolves to the versioned
  Go binary; a new shell exports the same names as the pre-switch list (names-only comparison);
  `list` shows every live name; `doctor` reports no drift and, after the owner's Go backup, full
  coverage; the owner's chosen `run --only` command succeeds; the skill dry run was shown and the
  install matches the binary version; a search of shell and agent configuration finds no direct call
  to the zsh tool's path; the everyday-use run passes every step on synthetic names, the live
  rollback drill gives a new shell every pre-switch name from the zsh tool and the switch forward
  gives them back, and afterwards no synthetic name, file or state change remains · one working set:
  the owner's installation and live store from the switch onward
  poke: go-ahead for the switch · choose the `run --only` command · this needs your hands: make the
  Go backup · approve the skill install after its dry run
  review: an operations engineer — after this slice, does the one-step rollback still bring every
  shell's exports back? · reviewer: cold helper · strong (Opus), owner-named
  tasks: T5, T6, T7, T8, T9, T10, T11
  carry-forward: live state after S2: `envctl` → the Go 0.4.0 binary (sha256 e0251d8c…); the index
  is still in the zsh format and equal to the snapshot (the drill restored it); the Go backup stamp
  covers all 10 names; the envctl skill is installed with `npx skills` from the local repo (a local
  source `npx skills update` skips — add it again from GitHub when going public). The zsh repository
  is rcverse/envctl on GitHub, private, not archived; the zsh checkout's remote is
  git@github.com:rcverse/envctl.git. Acceptance evidence is T10's live run; it did not exercise
  `set`'s typed-entry window. For the deferrals list at close: the Go passphrase prompt ignores
  Ctrl-U and Ctrl-W; `restore --dry-run --no-interaction` demands `--yes`; doctor's hook check
  matches only the bare `eval "$(envctl export)"` line; `envctl skill` reads the relative link that
  `npx skills` makes as `would_replace`; `backup --recipient` rejects age 1.4's default post-quantum
  keys; the README's `npx skills` route (going public); the S2 review's noted 1–8 (reviews/S2-review-reply.md).
- S3 acceptance, retirement and records — serves A8, A9, A10 · slice check: after the everyday-use
  run and the rollback drill the owner accepts the live installation; `gh` shows `envctl-zsh` archived and no `envctl` repository on
  the account; the local zsh checkout's remote names `envctl-zsh`; the product docs and runbooks
  describe the Go version as the owner's tool with the installed checksum; the public-tree scans
  pass · one working set: GitHub, the zsh checkout's remote, and the truth files
  poke: accept the live installation · go-ahead for the rename and archive · go-ahead
  to change the zsh checkout's remote
  review: none — the milestone review covers it
  tasks: T12, T13
  carry-forward: none — the milestone close follows

## Tasks — each slice's join here when it unfolds
- T1 candidate and gates — serves A1 · boundary: `.harness/staging/D-007/` candidates; no source
  change · check: two `scripts/release-candidate` builds match byte for byte, their SHA256SUMS
  equals the D-006 staged set (Linux arm64 `f2b4bebc…`), and the release-runbook gate commands pass ·
  venue: inline
  status: done · two release-candidate builds → identical; SHA256SUMS = D-006 set, Linux arm64 f2b4bebc…; build, vet, unit, acceptance, public, conformance and reproduction gates → all ok · files: .harness/staging/D-007/candidate-{a,b} · owner acceptance is the slice walkthrough
- T2 recovery-point script — serves A2 · respects Decision 2, Decision 8 · boundary:
  `.harness/staging/D-007/` · check: on synthetic state it copies the names and backup-state files to
  a dated folder at mode 0700/0600, and its names comparison reports equal and unequal name sets
  correctly, printing names only · venue: inline
  status: done · rehearsal: save → 3 names, recovery files 0600 in a 0700 folder, refuses a Go-format index or an existing snapshot; zsh recipient backup + Go `restore --dry-run` on the same store → skip=3, and after one changed value → conflict=1, index bytes unchanged · files: .harness/staging/D-007/cutover · deviation: the names comparison became Go's own dry run, which also proves values
- T3 value-parity script — serves A3 · respects Decision 2, Decision 8 · boundary:
  `.harness/staging/D-007/` · check: on a synthetic Keychain service with one planted mismatch it
  prints `same` for matching names and `different` for the planted one, never a value or hash, and
  the Go side leaves the state directory's index bytes unchanged · venue: inline
  status: done · rehearsal with spaces, quotes, $, backslash and backticks in values: parity → 3 same, exit 0; planted mismatch → SYNTH_C different, exit 1; value scan of all output → 0 hits; Go reads left the index bytes unchanged (an empty .index-lock appears) · files: .harness/staging/D-007/cutover · deviation: first run printed a synthetic value in a zsh eval error; decoding rewritten without eval, decoder stderr discarded
- T4 switch and rollback scripts, rehearsed — serves A4 · respects Decision 3, Decision 4 ·
  boundary: `.harness/staging/D-007/` · check: on synthetic state and a disposable PATH link, switch
  → Go policy write → rollback ends with the zsh tool listing and exporting every original name, and
  the rollback names a credential the restored index no longer lists · venue: inline
  status: done (redone 2026-12-14 after the Opus re-read) · red: rehearse with new cases on the reviewed helper (sha256 52eaa944…) → a Go command still running when rollback started wrote the Go index after `rolled back`, so zsh exported 0 names; a planted setting's value printed; switch accepted a directory; a bad saved target changed index and link; no report of a Go-removed name; a missing index not restored · green: rehearse on helper 251549d2… → rollback refuses while a Go envctl process runs, nothing changed; then reports SYNTH_NEW kept, SYNTH_D removed in Go, SYNTH_B and SYNTH_C hidden; zsh lists and exports all 5 original names; a missing index is restored; every earlier save, parity and switch case unchanged; value scan of the log → 0 · files: .harness/staging/D-007/cutover, rehearse, evidence/rehearsal-{4-red,5}.log · synthetic Keychain items deleted · deviation: the second Go-process check, after the link swap, is not rehearsed (its window is milliseconds); a disk failure partway through rollback can leave a temporary link or index copy, named in the error
- T5 switch — serves A5 · respects Decision 4, Decision 8 · boundary: the PATH link
  ~/.local/bin/envctl, changed only by `cutover switch`; the live store read only · check: before
  the switch, a fresh `zsh -i` started from an empty environment (`env -i` with HOME, PATH and TERM)
  prints `NAME set|unset` for each snapshot name, never a value — the pre-switch list; the versioned
  binary's sha256 is e0251d8c…; `cutover switch` → `switched:`; the link then resolves to the
  versioned binary and `envctl version` reports 0.4.0 — red on the pre-switch state (the link
  resolves to the zsh tool) · venue: inline, on the owner's go-ahead
  status: done · red: the link before the switch → the zsh tool's binary · green: fresh login shell from an empty environment → 10 set, 0 unset (the pre-switch list, kept in gitignored staging evidence); versioned binary sha256 e0251d8c… = accepted; `cutover switch` → `switched:`, exit 0; link → ~/.local/share/envctl/bin/envctl-0.4.0; `envctl --version` → envctl 0.4.0 · files: ~/.local/bin/envctl (link), .harness/staging/D-007/shell-names, evidence/S2-names-before.txt · deviation: the probe's first run printed nothing (a `#` pattern that needs extended_glob), fixed to a regex before the recorded run
- T6 live checks after the switch — serves A5 · respects Decision 5, Decision 8 · boundary: reads
  only — a fresh shell, `envctl list`, `envctl doctor`, the owner's `run --only` command · check: the
  fresh-shell list equals T5's pre-switch list; `envctl list` shows exactly the snapshot names
  (compared in the pipeline, printed as counts and any difference); `envctl doctor` reports no
  Keychain/index drift; the owner's `envctl run --only NAME -- COMMAND`, started from an empty
  environment, exits 0 — red on the list comparison with one planted extra name (reported missing),
  and on the owner's command run from the same empty environment without `envctl run` · venue:
  inline, on the owner's go-ahead
  status: done · red: the list comparison with one planted extra name → reported missing; the owner-approved test command run from an empty environment without `envctl run` → exit 1 · green: fresh login shell after the switch → 10 set, byte-identical to the pre-switch list; `envctl list` → exactly the 10 snapshot names; `envctl doctor` → Keychain and index consistent (10 names), envctl 0.4.0 on PATH; `envctl run --only NAME -- sh -c 'test -n "$NAME"'` for one name, from an empty environment → exit 0, and a second name stays absent in that child · doctor also warns `shell export hook is missing`: it matches only the bare `eval "$(envctl export)"` line, and ~/.zshrc guards that line with `command -v envctl`; the fresh-shell check shows the hook works, so ~/.zshrc stays (Decision 5) and the strict match goes to the deferrals list at close · files: .harness/staging/D-007/evidence/S2-names-after.txt
- T7 Go backup coverage — serves A6 · respects Decision 8 · boundary: the owner's Go backup (the
  owner's hands, with their passphrase; the first Go write to live state, after which rollback
  restores the snapshot index); the agent reads `envctl doctor` only · check: `envctl doctor`
  reports that the backup covers the current name-and-policy set — red on the doctor run before the
  Go backup, or, if the zsh-era stamp already reads as covering, on synthetic state whose stamp
  predates a policy change · venue: inline
  status: done · red: `envctl doctor` after the switch, before the Go backup → `no backup stamp` (Go keeps its own backup-stamp; the zsh backup-state does not count) · green: the owner's `envctl backup` in their own terminal → Backup created, 10 names, service envctl; `envctl doctor` → backup covers the current name-and-policy set, Keychain and index consistent (10 names) · files: the owner's archive in ~/Documents (UTC stamp 20261214-030413); ~/.config/envctl/backup-stamp · deviation: the Go backup wrote only backup-stamp — the index is still in the zsh format, byte-identical to the snapshot, so the first Go write to the index is still ahead; opening the backup window in Ghostty by AppleScript timed out (likely an unanswered macOS Automation prompt), so the owner ran it by hand
- T8 operator skill — serves A7 · boundary: ~/.agents/skills/envctl, ~/.claude/skills/envctl and
  the owner's `npx skills` lock (chezmoi manages none) · check: the owner sees the
  `npx skills add ~/Dev/envctl-go/operator-skill --list` preview; after the install, the lock lists
  envctl from that local path and `envctl skill --dry-run` reports `source version: 0.4.0` with the
  copy `current` — red before the install (no lock entry; the copy `create`) · venue: inline, after
  the owner approves the preview · note: re-cut 2026-12-14 — the owner manages every skill with
  `npx skills`; after going public the skill is added again from GitHub
  status: done · red: after the owner's revert of the `envctl skill` install → no envctl entry in the lock, `envctl skill --dry-run` → copy `create` · green: preview shown to the owner (1 skill found, nothing installed); `npx skills add ~/Dev/envctl-go/operator-skill -g -s envctl -y` (telemetry off) → installed ~/.agents/skills/envctl, symlinked for Claude Code; lock entry sourceType local; installed SKILL.md byte-identical to operator-skill/SKILL.md; `envctl skill --dry-run` → source version 0.4.0, copy `current` · files: ~/.agents/skills/envctl/SKILL.md, ~/.claude/skills/envctl (relative link), ~/.agents/.skill-lock.json · deviation: `envctl skill` reads the relative Claude Code link that `npx skills` makes as `would_replace` (it expects an absolute link) — for the deferrals list at close
- T9 configuration search — serves A7 · boundary: reads the shell start-up files, ~/.config, the
  agent homes (~/.claude without transcripts and caches, ~/.agents, ~/.codex) and the chezmoi
  source; a hit changes only through chezmoi, on the owner's go-ahead · check: a search for the zsh
  tool's path (`Dev/envctl/envctl`, `Dev/envctl/`) finds no file — red on the same search over a
  scratch copy with one planted reference · venue: inline
  status: done · red: the search over a scratch copy of ~/.zshrc plus one planted alias to the zsh tool's path → finds the planted file · green: the same search over the shell start-up files, ~/.config, ~/.claude (without transcripts and caches), ~/.agents, ~/.codex and the chezmoi source, after the skill install → 0 files · files: none changed

- T10 everyday-use run and rollback drill — serves A8, A4 · respects Decision 3, Decision 8,
  Decision 10 · boundary: the live installation, with synthetic names only (`ENVCTL_E2E_*`) — the
  Keychain service `envctl`, the state directory, the PATH link through `cutover rollback` and
  `cutover switch`; files it creates go to the Trash · check: a script, first run whole on synthetic
  state and a synthetic service, then live: before it starts, a fingerprint of the state directory
  and the recovery folder (names, modes, sha256) and the fresh-shell list; then add, rotate, hide,
  show again and remove a synthetic credential, deliver it with `run --only` and with `run`, back it
  up alone to a throwaway key and dry-run its restore — after each step a fresh shell, `envctl list`
  and `envctl doctor` show the expected result, and no synthetic value appears in any output; then
  `cutover rollback` → a fresh shell gets every pre-switch name from the zsh tool, and `cutover
  switch` → the same names from the Go version; at the end the fingerprint matches the one taken
  before (the backup stamp saved and put back), no synthetic name is in the Keychain or the index,
  and every created file is in the Trash — red on the synthetic-state run with one step planted
  wrong (the hidden name still exported; a stamp not put back) · venue: inline, live part on the
  owner's go-ahead given 2026-12-14
  status: done · red: `FAULT=hide,stamp ./e2e synthetic` → exactly the 5 planted failures (hidden mark, fresh shell, default run, stamp, fingerprint) · green: `./e2e synthetic` → 31 ok, 0 failed, rehearsal folder, temp folder and synthetic Keychain items gone; `./e2e live` (script sha256 c026fef2…) → 0 failed: before, a fresh shell got all 10; one synthetic credential added and rotated (restore of throwaway-key archives), hidden (out of new shells and default `run`, still in `run --only`), shown again, backed up alone and dry-run restored (skip=1), removed (gone from list and Keychain); after each step doctor consistent and the 10 real credentials still set; rollback drill → zsh tool, fresh shell 10 of 10, second rollback `left as it is`, switch forward → Go, fresh shell 10 of 10; the state folder, the recovery folder and the link match the fingerprint from before; independently: index = snapshot, no synthetic name in Keychain or index, no temp files, doctor consistent with full coverage; value scan of all four logs → 0 · files: .harness/staging/D-007/e2e, evidence/e2e-{1-red,2,3,4-red,5-live}.log · deviation: add and rotate use `restore` (the same Keychain and index writes) because `set` takes typed entry in a terminal window that a script cannot drive; the rollback's kept Go index (names only) went to the Trash; finding for the deferrals list: `backup --recipient` rejects age 1.4's default post-quantum keys (`age-keygen` now makes them; only X25519 is parsed)
- T11 rollback step in the runbook — serves A4 · boundary: the Rollback section of docs/cutover.md
  · check: the section says the pre-switch names file is restored in the same step as the PATH link,
  because the zsh tool cannot read the Go index, and names no path or credential — red on the current
  text (relink only) · venue: inline · note: the S2 review's must-fix 1; the rollback card it
  proposed is superseded by T10's live drill (owner, 2026-12-14)
  status: done · red: the Rollback section's names-file check on the old text → step 2 relinks only · green: step 2 restores the pre-switch names file in the same step and says why; the check passes; public and documentation tests ok · files: docs/cutover.md

- T12 retire the zsh repository — serves A9 · respects Decision 7 · boundary: the GitHub
  repository rcverse/envctl (rename, then archive, with `gh`) and the zsh checkout's `origin` remote;
  nothing on disk is deleted · check: `gh repo view rcverse/envctl-zsh` → archived; `gh repo view
  rcverse/envctl` → not found; `git -C ~/Dev/envctl remote get-url origin` names envctl-zsh — red on
  the current state (rcverse/envctl, not archived; remote names envctl) · venue: inline, on the
  owner's go-ahead
  status: done · red: rcverse/envctl not archived; rcverse/envctl-zsh not found; the checkout's origin → rcverse/envctl · green: `gh repo rename` and `gh repo archive` → exit 0; `gh repo view rcverse/envctl-zsh` → archived, private; the account's repository list holds envctl-zsh and no `envctl` (the old name only redirects); origin → git@github.com:rcverse/envctl-zsh.git, `ls-remote` reaches main; nothing on disk changed, the checkout's own uncommitted manifest.txt change left as it is · files: none in this repo
- T13 records — serves A10 · boundary: docs/cutover.md, docs/product.md, docs/release.md,
  docs/deferrals.md · check: the docs describe the Go version as the owner's tool, with the installed
  checksum, and the cutover as done; docs/deferrals.md holds each finding the S2 carry-forward lists,
  with its moment; the public-tree tests pass and no record names a real credential or an absolute
  home path — red on the current docs (product.md says the zsh envctl stays authoritative until
  cutover) · venue: inline
  status: done · red: product.md said the zsh envctl stays authoritative until cutover; no installed checksum in cutover.md or product.md · green: cutover.md opens on the completed cutover and ends with its record (route, installed binary and full checksum, evidence, retirement, the way back); product.md names the 0.4.0 build as the owner's daily envctl and the zsh product as retired; release.md records the cutover before publication; deferrals.md drops the zsh-migration entry, updates the name and release entries (the `npx skills` README route) and gains six cutover follow-ups; public, manifest and documentation tests ok; no absolute home path · deviation: the first full suite failed TestReleaseRunbooks — the intro had dropped the pinned "does not perform" safety statement; restored in true form (the runbook performs no step on its own) · files: docs/cutover.md, docs/product.md, docs/release.md, docs/deferrals.md

## Coverage
Every criterion is served: A1–A4 by S1, A4 (the live rollback) and A5–A8 by S2, A8–A10 by S3; every slice serves at least one.
No slice check reaches a non-goal: none creates the Go GitHub repository, pushes, copies values,
rotates, changes the service name or state directory, or deletes anything from the zsh era.

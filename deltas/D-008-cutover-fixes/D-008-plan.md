# D-008 — plan
D-008-cutover-fixes · governed by: D-008-spec.md · depth: normal · approved: 2026-12-14 (delegated)

## Arrangement
Linear: the fixes and the 0.4.1 candidate first, in the repository alone; then the upgrade of the
owner's installation and the records. Commits on the delta branch `D-008` under this plan's standing
permission; the upgrade, which changes the owner's installation, waits for the owner's go-ahead.
milestone review: the contract · a security auditor — can any changed path let a passphrase or a
credential value reach output, disk or logs, or weaken an archive's encryption? · reviewer: Codex headless, gpt-6.2-sol at high effort (owner-named)

## Slices — one working set each
- S1 fixes and candidate — serves A1, A2, A3, A4, A5, A6, A7 · slice check: each fix has a test that
  fails on the 0.4.0 behaviour and passes after; the full trusted check passes; two 0.4.1 candidate
  builds match byte for byte with every mechanical gate passing · one working set: the Go source,
  its tests and the version metadata
  review: none — the milestone review covers it before acceptance
  tasks: T1, T2, T3, T4, T5, T6, T7
  carry-forward: the candidate to install is .harness/staging/D-008/candidate-a/envctl_0.4.1_darwin_arm64, sha256
  c42b0990f0cdb3a33da5f68174bb61c5986cf0d05e18a5a9eab6074f5a421b26; the owner's skill must be added again from
  the local checkout, or it stays at 0.4.0; docs/product.md still says the owner runs "this 0.4.0 build" and
  the Linux rehearsal sentence there refers to 0.4.0 — both settle with the upgrade
- S2 upgrade and records — serves A8, A9 · slice check: `envctl` resolves to the 0.4.1 binary
  beside 0.4.0; a fresh shell gets every credential; `list` and `doctor` agree, with no hook warning;
  the skill reads 0.4.1 through `npx skills`; the deferrals and install records name what changed ·
  one working set: the owner's installation and the truth files
  poke: go-ahead for the upgrade · this needs your hands: type at the new passphrase prompt, using
  Ctrl-U and Ctrl-W, to make and open a throwaway backup
  review: none — the milestone review covers it
  tasks: T8, T9, T10
  carry-forward: none — the milestone close follows

## Tasks — each slice's join here when it unfolds
- T1 passphrase line editing — serves A1 · respects Decision 1 · boundary: the masked prompt
  (passphrase.go) · check: `go test -run TestPassphraseLineEditingMatchesAgePrompt` — an entry edited
  with Ctrl-U, Ctrl-W, or Delete/Ctrl-H after a multi-byte character must equal its plain confirmation
  — red on 0.4.0 (the keys add bytes) · venue: inline
  status: done · red: the test on 0.4.0 → all 5 cases `the two passphrases did not match` · green: same test → ok; all TestPassphrase tests ok · files: passphrase.go, passphrase_test.go
- T2 terminal restored on signals — serves A2 · boundary: the masked prompt · check: a PTY test
  sends SIGTERM, then SIGHUP, to the prompting process — it must report the entry interrupted and
  leave the terminal echoing — red on 0.4.0 (the process dies with the terminal raw) · venue: inline
  status: done (redone after the delta review) · red: TestPassphraseSignalRestoresTerminal on 0.4.0 → SIGTERM and SIGHUP each killed the prompt at `Passphrase:` with the terminal raw · green: signals caught from before raw mode until after restoration; a signal racing a completed entry ends it as interrupted; unread input discarded on every abort; discarded bytes and the working buffer cleared; restoration errors reported; same test (now also requiring canonical mode back) → ok three runs in a row; all TestPassphrase tests ok; `GOOS=linux go vet .` ok (the test's termios probe is per-platform) · files: passphrase.go, passphrase_test.go, terminal_darwin.go, terminal_linux.go · deviation: the race windows and the input discard have no deterministic test — a queued-input check raced in both directions and was dropped; they rest on reading the code
- T3 post-quantum recipients — serves A3 · respects Decision 2 · boundary: backup recipient parsing
  and archive encryption · check: tests — an `age1pq1` recipient backs up and restores and loads with
  its identity; mixed kinds exit 1 with the mixing message and write no archive or stamp; classic
  round trips unchanged — red on 0.4.0 (`invalid age recipient`) · venue: inline
  status: done (redone after the delta review) · red: TestBackupPostQuantumRecipient on 0.4.0 → `invalid age recipient` · green: same test → a post-quantum backup dry-run restores (skip=1) and `load` with the hybrid identity prints exactly `export ALPHA='synthetic-alpha'` without creating state; mixed kinds exit 1 `cannot be mixed`, no archive, and a sentinel stamp stays byte-identical, read errors failing the test; backup, archive, restore and load tests ok · files: archive_crypt.go, backup_test.go, help.go
- T4 guarded shell line in doctor — serves A4 · respects Decision 3 · boundary: doctor's hook check
  · check: tests — a guarded line reads present; a bare line present; a commented line missing — red
  on 0.4.0 (guarded line warns) · venue: inline
  status: done (redone after the delta review) · red: TestDoctorHookGuardedAndCommentedLines on 0.4.0 → the guarded line warned; with the review's cases on the first fix → a trailing comment (`: # eval …`) and quoted text (`echo 'eval …'`) read as present · green: a line matches only when it runs the export call, alone or after a guard ending in `&&`, optionally followed by a comment → guarded, bare and guarded-with-comment present; commented, commented-guarded, trailing-comment and quoted lines missing; all TestDoctor tests ok · files: doctor.go, doctor_test.go
- T5 dry-run restore without interaction — serves A5 · respects Decision 4 · boundary: restore's
  option rules · check: tests — `--no-interaction restore --dry-run --identity` prints the plan
  without `--yes`; applying without `--yes` still exits 1 — red on 0.4.0 (`requires --yes`) · venue:
  inline
  status: done · red: TestRestoreDryRunNoInteractionWithoutYes on the T4 tree → `restore requires --yes with --no-interaction` · green: same test → the dry run prints `add=1 …` and writes nothing; applying without `--yes` still exits 1; restore, help and documentation tests ok · files: restore.go, restore_test.go, help.go (restore help states the rule)
- T6 relative skill links — serves A6 · boundary: skill-target inspection · check: tests — a
  relative link resolving to the installed copy reads `current`; a relative link elsewhere reads
  `would_replace` — red on 0.4.0 (relative link reads `would_replace`) · venue: inline
  status: done (redone after the delta review) · red: TestSkillDryRunRelativeSymlink on 0.4.0 → a relative link to the installed copy read `would_replace`; with the review's cases on the first fix → a chain through an intermediate link to the copy read `would_replace`, and link text naming the copy but landing in a foreign tree read `current` · green: a link is current only when the directory the filesystem reaches is the installed copy itself (same file identity; dangling links are not) → direct relative, chained and absolute links to the copy current, elsewhere and foreign landings `would_replace`; all TestSkill tests ok · files: skill.go, skill_test.go
- T7 version 0.4.1 and candidate — serves A7 · respects Decision 5 · boundary: version metadata in
  the binary, the operator skill and the tests and docs that pin it; `.harness/staging/D-008/`
  candidates · check: `envctl --version` and the skill metadata read 0.4.1; the full trusted check
  passes; two `scripts/release-candidate` builds match byte for byte and the release-runbook gate
  commands pass — red on the tree before the bump (0.4.0) · venue: inline
  status: done · red: `go run . --version` before the bump → envctl 0.4.0 · green: → envctl 0.4.1; skill metadata 0.4.1; `go test -count=1 ./...` and `-tags=acceptance` ok; build, vet, public documentation and security, conformance, manifest, tree scan, canary, reproduction and package smoke gates ok; two `scripts/release-candidate` builds identical, darwin arm64 sha256 c42b0990…, linux arm64 213d1a3a… · files: skill.go, operator-skill/SKILL.md, operator_test.go, release_test.go, skill_test.go, acceptance_test.go, scripts/release-candidate, scripts/package-smoke, README.md, docs/release.md, docs/product.md, docs/linux-rehearsal.md; .harness/staging/D-008/candidate-{a,b} · deviation: historical 0.4.0 mentions (the cutover record, the 0.4.0 Linux evidence) stay as they are

- T8 upgrade — serves A8 · respects Decision 6 · boundary: ~/.local/share/envctl/bin (0.4.1 beside
  0.4.0) and the ~/.local/bin/envctl link; the live store read only · check: the installed file's
  sha256 equals the candidate's; the link resolves to envctl-0.4.1 and `envctl --version` reads
  0.4.1; a fresh login shell sets every credential (counts only); `envctl list` count equals the
  index; `envctl doctor` consistent with no hook warning — red on the state before (link → 0.4.0,
  doctor warns about the hook) · venue: inline, on the owner's go-ahead
  status: done · red: before → link to envctl-0.4.0, doctor `shell export hook is missing` · green: 0.4.1 copied beside 0.4.0, sha256 c42b0990… = the candidate; link moved atomically with no 0.4.0 process running → envctl-0.4.1, `envctl --version` → 0.4.1 (also in a fresh login shell); fresh login shell set=10 unset=0; `envctl list` → 10; `envctl doctor` → consistent (10), 0.4.1 on PATH, shell export hook present, backup covers, exit 0 · files: ~/.local/share/envctl/bin/envctl-0.4.1, ~/.local/bin/envctl (link)
- T9 skill at 0.4.1 — serves A8 · boundary: the owner's `npx skills` install of envctl · check:
  after `npx skills add ~/Dev/envctl-go/operator-skill -g -s envctl -y`, the installed SKILL.md is
  byte-identical to the repository's 0.4.1 copy and `envctl skill --dry-run` reports the copy and the
  link `current` — red before (the copy reads 0.4.0, `would_replace`) · venue: inline, on the owner's
  go-ahead
  status: done · red: before the upgrade, `envctl skill --dry-run` → source version 0.4.0, the npx-skills relative link `would_replace` · green: `npx skills add ~/Dev/envctl-go/operator-skill -g -s envctl -y` (telemetry off) → installed; ~/.agents/skills/envctl/SKILL.md byte-identical to the repository's, envctl-version 0.4.1; `envctl skill --dry-run` → source version 0.4.1, copy `current`, symlink `current` · files: ~/.agents/skills/envctl/SKILL.md, ~/.agents/.skill-lock.json · deviation: the state between the binary upgrade and the re-add (copy at 0.4.0 under a 0.4.1 binary) was not captured; the red shown is the pre-upgrade link reading
- T10 records — serves A9 · boundary: docs/deferrals.md, docs/product.md, docs/cutover.md,
  docs/release.md · check: the six settled items are gone from docs/deferrals.md; the docs naming the
  owner's installed build name 0.4.1 and its checksum; the public-tree tests pass — red on the current
  docs (deferrals list the six; product.md names the 0.4.0 build) · venue: inline
  status: done · red: docs/deferrals.md listed all 6 settled items; product.md named the 0.4.0 build · green: the 6 entries are gone (the rollback follow-up stays, pointing at tag archive/D-007); the release entry carries the Linux re-run on the published candidate; product.md, release.md and cutover.md name the 0.4.1 upgrade and its checksum; public, manifest, documentation and runbook tests ok · files: docs/deferrals.md, docs/product.md, docs/release.md, docs/cutover.md

## Coverage
Every criterion is served: A1–A7 by S1, A8–A9 by S2; every slice serves at least one. No slice
check reaches a non-goal: none publishes, pushes, creates the Go repository, runs release acceptance
or the Linux rehearsal, or changes the store format, service, state directory or shell line.

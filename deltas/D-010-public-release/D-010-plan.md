# D-010 — plan
D-010-public-release · governed by: D-010-spec.md · depth: normal · approved: 2026-12-14 (delegated)

## Arrangement
Linear — each slice consumes the one before: the release commit, then the checked bytes built from
it, then their publication. Commits go on branch `D-010` under the standing permission; every GitHub
action in S3 and the final push of `main` wait for the owner's go-ahead (`docs/irreversibles.md`).
The tag sits on the commit the candidates were built from. Later records-only commits on the branch
change no binary byte, so a rebuild from the pushed head still reproduces `SHA256SUMS`.
Design: the faces this delta changes (README, release page, formula) are settled in the contract's
words; the owner sees them rendered on the private repository before anything turns public.
milestone review: the contract · a first-time user on a fresh Mac — does every documented install
and verification route work exactly as written? · reviewer: —

## Slices — one working set each
- S1 release source — serves A1, A8, A9, A10 · slice check: on the branch, `envctl --version` from a
  fresh build prints `envctl 0.5.0`, the skill metadata says 0.5.0, both trusted suites and the public
  documentation, manifest and tree scans pass, and no public document says the release number, host
  or channel is undecided · one working set: the repository's source, tests and public documents
  review: none
  tasks: T1, T2, T3, T4 — the cutover runbook's record of the owner's installation moves to S3,
  written after the switch; the release notes move to S2, where their checksums exist
  carry-forward: open
- S2 checked release files — serves A2, A3, A5, A7 · slice check: two candidate sets from the release
  commit match byte for byte; the private five-class scan passes on that tree and those files; the
  headless-load rehearsal passes on both Linux files in local Lima virtual machines (amd64 under
  emulation); the tap formula, pointing at the coming release URLs with these checksums, passes
  `brew audit` in a local tap · one working set: the candidate files and everything that inspects them,
  all outside the tracked tree
  review: a publication-security auditor — can any private identifier, path or secret reach the public
  repository or the release files, and are the files to ship exactly the files checked? · reviewer: —
  sketch: port the private acceptance scan from the private archive into a private directory outside
  both repositories (path recorded in `.harness/` only) · build candidates A and B from the release
  commit · run every gate in `docs/release.md` · rehearse `linux_arm64` and `linux_amd64` in Lima ·
  draft the formula in a local tap · finish the release notes with the rehearsed checksums and the Go
  version
  carry-forward: open
- S3 publication — serves A4, A5, A6, A7, A8, A9, A11 · slice check: the public repository, tag and
  release match the checked commit and files; a fresh clone of the tag reproduces `SHA256SUMS`;
  `brew install rcverse/tap/envctl`, `brew test`, `brew uninstall` behave as promised; `go install
  …@v0.5.0` and `npx skills add rcverse/envctl` work; private reporting is on · one working set: GitHub
  and the owner's installation
  poke: the private repository page, README as rendered, the draft release and the check evidence —
  go public? · this needs your hands: switch your daily envctl to the Homebrew one with the commands
  handed over, then open a fresh shell
  review: none — S2's review stands before the first irreversible step
  sketch: record the owner's Homebrew installation in `docs/cutover.md` after the switch · go-ahead 1 — create `rcverse/envctl` private, push the branch head as `main` and tag
  `v0.5.0`, watch CI, stage the draft release with the checked files · the owner's look · go-ahead 2 —
  make the repository public, enable private reporting, publish the release, create and push
  `rcverse/homebrew-tap` · post-publication checks · the owner's switch · fixes after publication go
  forward as v0.5.1
  carry-forward: open

## Tasks — each slice's join here when it unfolds
- T1 version 0.5.0 — serves A1 · boundary: the version constant, the operator skill's metadata, the
  candidate script's version, and the tests that pin the version · check: a fresh build's
  `--version` prints `envctl 0.5.0`, then `go test -count=1 ./...` and `go test -tags=acceptance
  -count=1 ./...` pass (the operator tests compare skill metadata with the binary) — red on the
  build still printing `envctl 0.4.1` · venue: inline
  status: done · red: fresh build `--version` → `envctl 0.4.1` · green: fresh build `--version` →
  `envctl 0.5.0`, skill metadata `envctl-version: 0.5.0`; `go test -count=1 ./...` → ok;
  `go test -tags=acceptance -count=1 ./...` → ok · files: skill.go, operator-skill/SKILL.md,
  scripts/release-candidate, scripts/package-smoke, operator_test.go, skill_test.go,
  acceptance_test.go, release_test.go, public-files.txt · deviation: the package smoke script also
  pinned the version; `public-files.txt` gained this delta's four records, which the manifest test
  requires of every tracked file (as in D-009)
- T2 module path — serves A8 · respects Decision 6 · boundary: `go.mod` · check: `go list -m` prints
  `github.com/rcverse/envctl`, `go vet ./...` passes, and `go install .` into a scratch `GOBIN`
  yields an `envctl` that prints `envctl 0.5.0` — red on `go list -m` printing `envctl` · venue: inline
  status: done · red: `go list -m` → `envctl` · green: `go list -m` → `github.com/rcverse/envctl`;
  `go vet ./...` → clean; `go install .` into a scratch GOBIN → `envctl`, prints `envctl 0.5.0`;
  `go test -count=1 ./...` → ok · files: go.mod
- T3 user documents — serves A9, A10 · respects Decisions 2, 4, 5, 8, 11 · boundary: `README.md`,
  `SECURITY.md`, `docs/recovery.md`, `docs/security.md`, and the documentation tests that pin their
  release wording · check: `go test -count=1 -run 'TestPublic|TestReleaseRunbooks' ./...` passes with
  the tests requiring the Homebrew command, the release download with checksum steps, both skill
  routes and private reporting, and `grep -n -E 'not yet chosen|No repository host|remain
  publication decisions|private advisories are not enabled'` over the user documents finds nothing —
  red on the current README's "not yet chosen" line · venue: inline
  status: done · red: `go test -count=1 -run 'TestPublic|TestReleaseRunbooks' ./...` → FAIL, README
  missing the Homebrew, release-download, checksum, `go install`, `npx skills` and clone lines and
  holding "not yet chosen"; SECURITY.md missing the advisory form · green: same command → ok; the
  undecided-wording grep over README, SECURITY.md, docs/recovery.md, docs/security.md → no match ·
  files: README.md, SECURITY.md, docs/recovery.md, docs/security.md, documentation_test.go ·
  deviation: the README test builds its versioned strings from the binary's version, so the next
  version bump fails it until the README follows; docs/security.md gained a release-binaries
  bullet (ad-hoc signature, not notarised, checksums and rebuild) for Decision 4; the README and
  security guide link `docs/release.md#reproduce-a-release`, which T4 creates
- T4 maintainer documents — serves A10 · respects Decisions 3, 7, 9, 10 · boundary:
  `docs/release.md`, `docs/linux-rehearsal.md`, and the runbook test · check: `go test -count=1 -run
  'TestReleaseRunbooks|TestPublicSecurityDocumentation' ./...` passes and `grep -n -E 'Do not
  publish|0\.4\.1|unpublished'` over both guides finds nothing — red on the current release
  guide's prohibition line · venue: inline
  status: done · red: `go test -count=1 -run 'TestReleaseRunbooks' ./...` → FAIL, the release guide
  missing the reproduction, draft-release, tap, private-scan and never-replaced steps and the
  rehearsal guide missing the virtual-machine and fixture-generator lines; the grep found the
  "Do not publish", 0.4.1 and "unpublished" lines · green: `go test -count=1 -run
  'TestReleaseRunbooks|TestPublicSecurityDocumentation|TestPublic' ./...` → ok; `go test -count=1
  ./...` → ok; the grep → no match · files: docs/release.md, docs/linux-rehearsal.md,
  documentation_test.go · deviation: the guides name the version as `X.Y.Z`, so they hold for the
  next release unchanged

## Coverage
Every criterion is served: A1 S1 · A2 S2 · A3 S2 · A4 S3 · A5 S2 (bytes, notes) and S3 (page) · A6 S3
· A7 S2 (formula, audit) and S3 (install, test, uninstall) · A8 S1 (module path) and S3 (go install,
npx skills) · A9 S1 (SECURITY.md) and S3 (enablement) · A10 S1 · A11 S3. Every slice serves at least
one criterion. Non-goals hold: CI runs only the existing checks, the formula is macOS-only, and no CLI
behaviour changes beyond the version and module path. Task-scale coverage is checked as each slice
unfolds.

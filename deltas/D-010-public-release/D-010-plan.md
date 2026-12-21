# D-010 — plan
D-010-public-release · governed by: D-010-spec.md · depth: normal · approved: 2026-12-14 (delegated)

## Arrangement
Staged — after S2 and the private repository setup, settle the list renderer interface
and qualify the worker on an isolated candidate. Keep that candidate outside the tracked build
until the structural comparison passes. Then integrate scopes, update onboarding and resume S3
at T16. Commits go on branch `D-010`
under the standing permission; every GitHub action in S3 and the final push of `main` wait for the
owner's go-ahead (`docs/irreversibles.md`). The release workflow builds from `main` at the pushed
branch head; only publication creates the tag. Records-only commits change no binary byte, so a
rebuild from any later commit reproduces `SHA256SUMS`.
Design: docs/design.md and Decisions 16–25 govern the attended views and README. The owner
sees the private repository and public file list before publication and approves release notes.
Delegation: one owner-approved paid DeepSeek Flash pilot via headless Pi RPC. No tools or
workspace access for the pilot. Supply only the list interface, renderer and synthetic examples.
Check model and session before prompting. Drain events until settled, report progress, retries
and usage without raw content. Codex inspects and runs the returned tests red and green.
Only a scoped return passing independent checks without substantial repair qualifies for later
work. Up to three concurrent workers on disjoint staged candidates. Integrate features after the layout move, with shared
files serialised. No worker uses Git, real credentials, private history or release services.
Codex owns the package boundaries, entry transaction, integration, Git and final checks.
milestone review: the contract · security and first-time installation — can a change expose values,
alter stored settings or break installation, compatibility or release checks? · reviewer: fresh
GPT-6.2-Sol high, one consolidated review before acceptance, approved 2026-12-19.

## Slices — one working set each
- S1 release source — serves A1, A8, A9, A10 · slice check: on the branch, `envctl --version` from a
  fresh build prints `envctl 0.5.0`, the skill metadata says 0.5.0, both trusted suites and the public
  documentation, manifest and tree scans pass, and no public document says the release number, host
  or channel is undecided · one working set: the repository's source, tests and public documents
  review: none
  tasks: T1, T2, T3, T4 — the cutover runbook's record of the owner's installation moves to S3,
  written after the switch; the release notes move to S2, where their checksums exist
  carry-forward: the version lives in seven places (version constant, skill metadata, both release
  scripts, three test files) and the README test follows the binary's version · the release guide
  and README link `docs/release.md#reproduce-a-release`, whose example names `go1.27.5`, this Mac's
  toolchain; if the candidates are built with another version, that line and the notes change ·
  only Go sources and the embedded operator skill reach the binaries, so records-only commits after
  the release commit leave `SHA256SUMS` unchanged · settled in the guides and due for removal from
  the deferrals list at close: Linux rehearsal host wording, Linux fixture preparation
- S2 release machinery — serves A2, A3, A5, A7, A10, A12, A13 · slice check: the private scan
  catches every planted identifier and passes the clean tree; the version script moves every
  version string in a scratch clone and that clone's suites pass; the release workflow passes
  `actionlint`, and its guard steps, run locally, refuse a mismatched version and an existing tag;
  the formula script's output passes `brew audit --strict` and `brew style` in a scratch tap; the
  release skill names only workflow inputs, scripts and steps that exist; the release and rehearsal
  guides describe the workflow and the skill · one working set: the release tooling, the skill and
  the maintainer guides. The workflow's full proof is its first dry run, in S3
  review: waived by the owner, 2026-12-14 — the private scan with planted canaries, the public scans
  and the owner's look at the private repository, file list included, stand in for it; the waiver
  carries over to the re-cut slice, whose workflow publishes only behind the owner's approval in
  GitHub after a dry run
  tasks: T5, T6, T7, T8, T9, T4
  carry-forward: three GitHub behaviours wait for S3's first runs — reading the `release`
  environment's rules with the workflow token (`actions: read`), staging a draft whose tag only
  publication creates, and `gh release download` of a draft by tag in `publish` · the private scan
  lives where `.harness/private-scan.md` says; run it with `-git . -range` over what is pushed,
  since history is published too · Homebrew 7 trusts a formula installed by its full name; the
  README says so · `npx skills` sees both repository skills, so the README names `--skill envctl` ·
  `backup/D-010-pre-scrub` and `refs/original/` hold the unscrubbed branch and must never be
  pushed; neither must the stray `refs/codex/…` checkpoint — push named refs only
- S2a list pilot — serves A20 · slice check: run the candidate against the CLI through a Go
  overlay with isolated names. Mixed and single scopes, sorting and empty state render correctly.
  Plain and JSON bytes match the baseline. Production source stays unchanged for A14.
  review: none
  tasks: T17
  carry-forward: qualified for bounded work. Keep the candidate outside the product during
  S2b. In S2c port the renderer and tests from .harness/staging/D-010/pilot into the moved
  rendering package, updating the attended expectations in TestRenderedList and
  TestAcceptancePolicyWorkflow. Keep names globally sorted before grouping. The local RPC
  session reference is in pilot/accepted. Replay checks against the pre-move tree only.
- S2b package layout — serves A1, A2, A8, A14 · slice check: root main.go only, scratch
  go install, both trusted suites, version script, manifest, public scans, vet and exact
  stdout, stderr and status comparison of compiled binaries before and after the move for
  help, errors, names, delivery, diagnostics and synthetic entry. Require a known mismatch
  to fail the comparator. Public tag install remains T14.
  review: waived by owner 2026-12-19 — consolidated review before acceptance
  tasks: T18, T19
  carry-forward: the embedded skill lives beside its Markdown. CLI fixtures run from the
  module root, including re-executed helpers. The release scripts read internal/cli/skill.go.
  Scope and hook candidates are staged under .harness/staging/D-010 for S2c.
- S2c scope and terminal behaviour — serves A18–22 · slice check: both trusted suites plus
  synthetic terminal runs verify both choices, aliases, unchanged machine bytes except A21
  and A22, no value leaks, failure atomicity and archive compatibility.
  poke: do the entry window, grouped list and diagnostic advice make both scopes clear?
  review: waived by owner 2026-12-19 — consolidated review before acceptance
  tasks: T20, T21, T22
  carry-forward: the working terminal walkthrough is .harness/staging/D-010/live.html.
  Reuse live.gif and live-checkout.gif in S2d if the owner keeps this presentation.
  The right panel is real, the left scripted. The original preview clips predate scope.
  Align operator instructions and documentation with scope before publication.
- S2d onboarding — serves A2, A9, A10, A15–18 · slice check: documentation and operator tests,
  install rehearsals with a disposable home, link and manifest checks, public scans, both
  trusted suites and visual inspection of both synthetic captures in the rendered README.
  poke: does the full README show both delivery choices and install routes clearly?
  review: waived by owner 2026-12-19 — consolidated review before acceptance
  tasks: T23, T24, T25
  carry-forward: readme-preview.html and agent-guide.html under .harness/staging/D-010
  render the local documents. The sequence diagram uses a local illustration in the preview.
  The published Markdown uses Mermaid. The paired clip combines the real entry program
  with a scripted agent recommending Command. Verify the public routes and GitHub rendering
  with the owner at S3. T16 still needs remote CI evidence.
- S3 publication — serves A2, A3, A4, A5, A6, A7, A8, A9, A11, A12, A13 · slice check: the public
  repository holds the pushed tree; the workflow's dry run and real run pass every gate and both
  rehearsals; the private scan and the local rebuild pass on the draft's files; the published
  release is immutable and byte-identical to the draft; a fresh clone of the tag reproduces
  `SHA256SUMS`; `brew install rcverse/tap/envctl`, `brew test` and `brew uninstall` behave as
  promised; `go install …@v0.5.0` and `npx skills add rcverse/envctl` work; private reporting is
  on · one working set: GitHub and the owner's installation
  poke: the private repository page and the full public file list — go public? · the release notes
  and version in `/release`, then the approval in GitHub · this needs your hands: switch your daily
  envctl to the Homebrew one with the commands handed over, then open a fresh shell
  review: none — the milestone review follows at close
  tasks: T10, T16, T11, T12, T13, T14, T15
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
- T4 maintainer documents — serves A10, A12, A13 · respects Decisions 3, 7, 8, 9, 10, 12–15 ·
  boundary: `docs/release.md`, `docs/linux-rehearsal.md`, and the runbook test · check: `go test
  -count=1 -run 'TestReleaseRunbooks|TestPublicSecurityDocumentation' ./...` passes with the runbook
  test requiring the workflow, the `/release` skill, the version script, the `release` approval,
  immutable releases and the local tap push, and `grep -n -E 'gh release create|candidate-a/\*'`
  over the release guide finds nothing — red on the current guide's by-hand upload · venue: inline
  deviation: moved from S1 into S2 and reset by the re-sync of 2026-12-14; its earlier evidence is
  in git history (commit bc83ab2)
  status: done · red: `go test -count=1 -run TestReleaseRunbooks ./...` → FAIL, the release guide
  missing the workflow, version script, formula script, `release` environment and immutable
  releases, the rehearsal guide missing the hosted ARM machine; the grep found the by-hand `gh
  release create` upload · green: `go test -count=1 -run
  'TestReleaseRunbooks|TestPublicSecurityDocumentation|TestPublic|TestReleaseSkill' ./...` → ok;
  the grep → no match; `go test -count=1 ./...` → ok · files: docs/release.md,
  docs/linux-rehearsal.md, documentation_test.go
- T5 private acceptance scan — serves A2 · respects Decision 9 · boundary: a new private directory
  outside both repositories, ported from the private archive's scan and its tests; its path
  recorded in `.harness/` only · check: the scan run over a scratch copy of the tree with planted
  canaries — each known identifier in exact, hex, base64 and split form, plus each generic class —
  reports every plant, and run over the clean release tree reports nothing — red on any plant
  passing · venue: inline
  status: done · red: a scratch copy with hex detection disabled → 8 canary failures; the real scan
  over the branch history → FAILED, 1 finding (an earlier version of the contract held a guarded
  project name) · green: `go test -count=1 .` in the scan folder → ok (every identifier caught in
  exact, upper-case, split, concatenated, hex and base64 forms; the generic classes caught; clean
  synthetic content passes; source, release and history modes each catch a plant); the scan over
  the tree and the whole `D-010` history → passed, 883 items, no findings · files: the private scan
  folder (outside both repositories, no remote), `.harness/private-scan.md`; in this repository the
  contract's Decision 15 wording · deviation: the scan also covers every commit to be pushed —
  messages, authors and every historical file version — because history is published too; the
  branch's own unpushed commits were rewritten to drop the name from that earlier contract version,
  final tree unchanged, the previous branch kept as `backup/D-010-pre-scrub` (and git's own
  `refs/original/`) until close; the identifier list adds the owner's email name
- T6 version script — serves A12 · respects Decision 12 · boundary: a new `scripts/set-version`
  and the manifest · check: in a scratch clone, `scripts/set-version 9.9.9` leaves no `0.5.0`
  outside the docs and records, a fresh build prints `envctl 9.9.9`, and `go test -count=1 ./...`
  passes there; `scripts/set-version 9.9` and `v9.9.9` are refused — red on a run that misses one
  place, failing that clone's suite · venue: inline
  status: done · red: in a scratch clone, the script with `scripts/package-smoke` left off its list,
  then `go test -run TestReleaseCandidateReproductionAndPackageSmoke` → FAIL · green: in a fresh
  clone, `9.9`, `v9.9.9` and the current `0.5.0` refused (exit 1); `scripts/set-version 9.9.9` →
  no `0.5.0` left outside docs, records and `go.sum`; fresh build prints `envctl 9.9.9`; `go test
  -count=1 ./...` → ok and `go test -tags=acceptance -count=1 ./...` → ok in that clone · files:
  scripts/set-version, public-files.txt, README.md · deviation: the README's version line drops
  "the first public release", which the script would carry into every later release
- T7 release workflow — serves A2, A3, A5, A12 · respects Decisions 3, 8, 10, 12, 13 · boundary: a
  new `.github/workflows/release.yml` and the manifest · check: `actionlint` passes; the guard
  steps' shell, run locally, refuses a version that differs from the tree, an existing tag and an
  environment without a required reviewer — red on a guard that lets a mismatched version through
  · venue: inline
  deviation: verification completes at S3's dry run, the first place the workflow can run
  status: done-with-concerns · red: a copy of the guard with its tree comparison removed → passes
  `0.5.1` against a 0.5.0 tree (exit 0); actionlint → SC2337, the existing-release check piped `gh
  api` into `grep -q`, which under pipefail could read as "no release" · green: `actionlint` on
  both workflows → clean; in a scratch clone with a local bare origin, `scripts/release-guard`
  refuses `0.5` (format), `0.5.1` (tree at 0.5.0), `0.5.0` once tagged on origin, and a missing
  origin, and passes `0.5.0` untagged; the approval-gate rule check refuses none, `wait_timer` and
  `branch_policy` and passes any list holding `required_reviewers` · files:
  .github/workflows/release.yml, scripts/release-guard, public-files.txt · deviation: the guard's
  version and tag checks live in `scripts/release-guard` so they run locally; actionlint installed
  from Homebrew with the owner's approval · concern: three GitHub behaviours are first exercised by
  S3's dry and real runs — reading the environment's rules with the workflow token, staging a draft
  whose tag is created only by publication, and downloading a draft's files by tag in `publish`
- T8 formula script — serves A7 · respects Decisions 2, 4, 5 · boundary: a new
  `scripts/homebrew-formula` and the manifest; a scratch local tap removed afterwards · check: its
  output for 0.5.0 and a synthetic `SHA256SUMS` passes `brew audit --strict` and `brew style` in a
  scratch tap and carries both darwin checksums from that file — red on a `SHA256SUMS` missing a
  darwin line, which must refuse · venue: inline
  status: done · red: a synthetic `SHA256SUMS` without the `darwin_arm64` line → refused, exit 1;
  the first `brew style` → 4 offences (Homebrew 7 forbids `url` and `sha256` inside `on_arm` and
  `on_intel`); a copy without its `test do` block → `brew audit --strict` exit 1 · green: formula
  from a complete synthetic file carries both darwin checksums; in a scratch tap, `brew style` →
  no offences, `brew audit --strict` → exit 0 · files: scripts/homebrew-formula, public-files.txt,
  README.md · deviation: the formula picks its download with an `if` on the CPU; Homebrew 7 loads
  non-official taps only once trusted, and its Tap Trust guide says installing a fully qualified
  name trusts that one formula, so the README says what `brew install rcverse/tap/envctl` trusts;
  the scratch tap and its trust entry are removed · note for the cc-watch deferral: formula trust
  is by canonical name and does not follow a move, so cc-watch users re-trust after the migration
- T9 release skill — serves A13 · respects Decisions 9, 14, 15 · boundary: a new
  `.claude/skills/release/SKILL.md`, the documentation test that checks it, and the manifest ·
  check: `go test -count=1 -run TestReleaseSkill ./...` passes, requiring owner-only invocation and
  that every script, workflow input and document the skill names exists — red on the skill naming a
  workflow input the workflow does not have · venue: inline
  status: done · red: `go test -run TestReleaseSkill ./...` → FAIL with no skill; a copy passing an
  undeclared `-f bump=` input → FAIL ("which the release workflow does not declare") · green: same
  command → ok; `gh release view --help` lists `isDraft` and `isImmutable`, which step 7 reads;
  `npx skills add <this checkout> --list` → finds `envctl` and `release`; the private scan over the
  tree → passed · files: .claude/skills/release/SKILL.md, documentation_test.go, README.md,
  public-files.txt · deviation: `npx skills` discovers the maintainer skill too and installs
  non-interactively when an agent runs it, so the README's route names `--skill envctl` and the
  test requires it

- T10 private repository — serves A4 · respects Decision 7 · boundary: the new GitHub repository
  `rcverse/envctl`, private, and this checkout's `origin` remote · check: `gh repo view` reports it
  private; its `main` equals the local `D-010` head; it holds no other branch or tag; the `check`
  workflow passes on it — red on a remote `main` that differs from the local head · venue: inline
  status: done-with-concerns · red: before creation, `gh repo view rcverse/envctl` resolved to the
  archived zsh repository through GitHub's rename redirect; the only local checkout using it points
  at `envctl-zsh` · green: `gh repo create … --private` → new, empty, private `rcverse/envctl`;
  `git push origin D-010:refs/heads/main` → remote `main` 869e568 = local `D-010`; `git ls-remote`
  → `HEAD` and `refs/heads/main` only · files: none in the tree; `origin` remote added · concern:
  the first `check` run failed on Linux only (no zsh on GitHub's Ubuntu image) — T16 carries the
  fix; the pushed tree equals the 114-file manifest
- T16 Linux CI has zsh — serves A4 · boundary: `.github/workflows/check.yml` · check: `actionlint`
  passes and the `check` workflow passes on the pushed commit, its Linux unit job included — red on
  the first run, 49312545042, where every entry and `peek` test timed out on Ubuntu · venue: inline
  deviation: added by the re-sync of 2026-12-14 — GitHub's Ubuntu 24.04 image has no zsh, which the
  entry tests run; this workflow had never run before the first push
  status: done · red: Linux run 49312545042 lacked zsh; run 49317189723 exposed the macOS-only
  pseudo-terminal command. Green: check run 50742115832 on private main at 1e9c00b passed
  Ubuntu unit, macOS unit, macOS acceptance and release reproduction.
- T11 going public — serves A4, A9, A12 · respects Decisions 7, 8, 11, 13 · boundary: the
  repository's visibility and settings · check: `gh api` reports the repository public, private
  vulnerability reporting enabled, immutable releases enabled, and the `release` environment's
  rules holding `required_reviewers` with the owner — red on the environment lacking that rule ·
  venue: inline
  status: done · GitHub reports public, main at 1e9c00b, private reporting and immutable
  releases enabled, and rcverse as sole required reviewer.
- T12 v0.5.0 through `/release` — serves A2, A3, A5, A12, A13 · respects Decisions 3, 8, 9, 10, 12–15
  · boundary: the release workflow's runs, the draft and the published release · check: the dry run
  and the real run pass every job; the private scan and the local rebuild pass on the draft's files;
  after the owner's approval `gh release view v0.5.0` shows it published and immutable, its files
  identical to the draft's, and the tag on the release commit — red on any difference between the
  draft's files and the local rebuild · venue: inline
  status: done · dry run 50742682359 and real run 50743732405 passed on 1e9c00b.
  Owner approved deployment in GitHub. GitHub reports v0.5.0 published and immutable, its tag
  resolves to 1e9c00b and all five published downloads match the verified draft byte for byte.
- T13 the tap — serves A7 · respects Decisions 2, 5, 14 · boundary: the new GitHub repository
  `rcverse/homebrew-tap` and its `Formula/envctl.rb` · check: `brew audit --strict --online
  rcverse/tap/envctl` passes, and the formula's two checksums equal the published darwin lines in
  `SHA256SUMS` — red on a formula checksum that differs · venue: inline
  status: done · published the owner's approved formula at 048e134 in rcverse/homebrew-tap.
  Strict online audit passed on the exact formula. A fresh isolated tap cloned it from GitHub.
- T14 public routes — serves A5, A6, A7, A8 · boundary: scratch directories, and Homebrew's
  install of envctl on this Mac · check: `brew install rcverse/tap/envctl` installs 0.5.0 and `brew
  test envctl` passes; the published `darwin_amd64` file prints `envctl 0.5.0` under Rosetta; `go
  install github.com/rcverse/envctl@v0.5.0` prints `envctl 0.5.0`; `npx skills add rcverse/envctl
  --list` lists `envctl`; a fresh clone of the tag rebuilds `SHA256SUMS` exactly; `brew uninstall`
  on a synthetic state directory leaves it untouched — red on any route reporting another version
  · venue: inline
  status: done-with-concerns · isolated Homebrew install and test passed at 0.5.0. The Cellar package
  and bin link were removed by uninstall, with exact preservation of synthetic config and a
  uniquely scoped Keychain item, which was cleaned up after verification. Public Go install
  reports 0.5.0, npx skill discovery lists envctl, and a fresh v0.5.0 tag rebuild with Go 1.27.5
  matches all published files. Intel URL, checksum and Mach-O architecture verified. Intel
  runtime verification remains open because this Apple silicon Mac lacks working Rosetta.
- T15 the owner's switch — serves A11 · boundary: the owner's installation (their hands) and
  `docs/cutover.md` · check: after the owner's steps, `command -v envctl` resolves to Homebrew's,
  `envctl --version` prints 0.5.0, `envctl doctor` passes, and the owner reports the same names in
  a fresh shell; the cutover runbook records it — red on `command -v envctl` still resolving to the
  versioned link · venue: inline (the owner's hands)
  status: done · owner authorised the daily binary and skill switch. Fresh login zsh resolves to
  Homebrew envctl 0.5.0, with the same ten loaded names and unchanged names and delivery scopes.
  Doctor returned 0 with four healthy checks and no warnings. The previous symlink is preserved
  as envctl.pre-homebrew. Codex and Claude resolve to the published operator skill, byte-identical
  to Homebrew’s bundled copy, and npx skills update envctl --global reports it up to date.
- T17 grouped list pilot — serves A20 · respects Decision 23 · boundary: staged list renderer
  and tests under .harness/staging/D-010/pilot, integrated via overlay only · check: run the
  returned Go tests against the old and proposed renderer and compare real compiled list output
  on synthetic mixed, single and empty inputs — red on a misplaced name, empty group or changed
  plain or JSON bytes · venue: delegated — economy · DeepSeek Flash through Pi RPC, approved
  2026-12-19. Codex runs red and green because the helper has no tools.
  status: done · red: python3 .harness/staging/D-010/pilot/check.py red → old renderer
  failed mixed, Shell-only and Command-only headings and grouping, empty passed · green:
  same script with green → all four passed. With cli → 30 compiled checks across six
  synthetic lists, 12 attended colour/plain views and 18 byte comparisons for plain,
  JSON and forced JSON, including exit codes and stderr. No code repair or gofmt changes.
  Files: ignored pilot/list.go, list_test.go, commands.go adapter and local verification
  materials. No production changes. Deviation: tested the isolated renderer by overlay
  before the full package move so its intentional output cannot affect A14.
- T18 renderer package — serves A14 · respects Decision 16 · boundary: internal/render, callers,
  render tests and public manifest · check: Go renderer tests, list and help comparison against
  baseline — red on any changed ANSI or text · venue: delegated — economy · DeepSeek Flash
  renderer candidate, Codex integrates and runs checks
  status: done · red: compare.py with a changed list byte → mismatch list. Initial manifest
  check also caught the unstaged old paths. Green: go test -count=1 -run
  'TestPalette|TestRender|TestList|TestAttendedList|TestPublicFileManifest' ./... passed.
  python3 .harness/staging/D-010/compare.py → 64 exact matches. Files: internal/render,
  former root render files, renderer callers and tests, public-files.txt. Skill links have a
  nonempty shared target by construction.
- T19 product packages — serves A1, A2, A8, A14 · respects Decision 16 · boundary: remaining
  Go source and tests, fixture paths, embedding, version script, inventories and release checks ·
  check: S2b comparison and suites — red on root Go files beyond main.go, changed binary behaviour
  or missing public files · venue: inline
  status: done · red: original root held Go files beyond main.go, acceptance caught helper
  processes changing directory twice. Green: go vet ./..., go test -count=1 ./... and
  go test -tags=acceptance -count=1 ./... passed, including manifest and public scans.
  Corrected helper startup and reran the affected tests and acceptance suite. compare.py
  confirmed 64 identical results plus 12 synthetic entry, policy, delivery and doctor cases.
  TestMovedVersionScript via local overlay built and installed 9.9.9 in a scratch fixture.
  Files: main.go, internal packages and tests, operator-skill/embed.go, release-guard,
  set-version and public-files.txt. The zsh inventory contains no Go paths.
- T20 list and health — serves A20–21 · respects Decisions 23–24 · boundary: list renderer,
  hook diagnostics, attended views and tests, public manifest · check: go test -run
  'List|Doctor|Hook|PolicyWorkflow' -tags=acceptance ./... and compiled synthetic cases —
  red on mixed grouping or false missing-hook warning · venue: delegated — economy · DeepSeek
  Flash candidates, Codex integration and tests
  status: done · red: go test -run 'TestRenderedList|TestDoctorEnvironmentMissingHookWarns'
  ./internal/cli failed on hidden markers, absent counts and false warnings. Green:
  go test -count=1 -run 'List|Doctor|Hook|PolicyWorkflow' -tags=acceptance ./... passed,
  plus 30 compiled list checks against the original binary. Files: internal/render/list,
  internal/doctor/hook, CLI commands, doctor and acceptance tests and public manifest.
- T21 delivery selection — serves A18–19, A22 · respects Decisions 21–23, 25 · boundary:
  command handling, entry program and transaction, CLI help, tests and manifest · check:
  targeted Go and PTY checks and both trusted suites — red on wrong scope, changing scope on
  rotation, leaking a value or mutating on cancellation · venue: inline with staged DeepSeek
  Flash parser candidate
  status: done · red: TestScopeEntryAndRotation rejected Command creation. The existing
  concurrent ask test caught an incorrect refusal. TestCommandRotationCannotBecomeShellDuringEntry
  reproduced a removed Command key being recreated as Shell. Green: all three passed, then
  go vet ./..., go test -count=1 ./... and go test -tags=acceptance -count=1 ./... passed.
  terminal_check.py drove the compiled test CLI with a pseudo-terminal and isolated store:
  Down + Enter selected Command, Enter selected Shell, cancellation left no name, rotation
  preserved Command, export excluded it, run --only delivered it and doctor reflected both
  states. VHS captured real entry with synthetic input. Files: CLI scope, commands, entry,
  run, help and tests, entry script, store transaction, public manifest. Deviation: simplified
  the worker’s option loop to fixed accepted forms and condensed the test cases.
- T22 scope menu and command emphasis — serves A18–21 · respects Decisions 22–24 · boundary:
  attended renderer, fresh entry script, presentation checks and staged captures · check:
  rendered command tests and compiled pseudo-terminal selection in both directions — red on
  a detached marker, missing command styling or changes to plain or JSON output · venue: inline
  status: done · red: go test -run TestCommandEmphasis ./internal/render failed on missing
  colour in command examples. Green: focused acceptance-tagged renderer, entry, doctor, scope
  and caller checks passed. The staged style_test.py drove Down and Down/Up through a PTY.
  Twenty-one comparisons matched plain, JSON and NO_COLOR bytes and exit codes. The VHS
  overlay verified both selections. Shortened the shortcut hint after inspecting the paired
  recording. Files: internal/entry/scripts.go, internal/render/render.go and its test,
  internal/cli/entry_test.go, staged recordings and walkthrough.
- T23 guided setup and everyday use — serves A16–18 · respects Decisions 17, 18, 20–25 ·
  boundary: operator skill, usage, troubleshooting, recovery and security guides, operator tests ·
  check: run the printed-skill tests and rehearse preview and install in a disposable home —
  red on missing scope, instruction consent or a mismatched installed copy · venue: inline
  status: done · red: TestOperatorM3SkillProtocolAndVersion flagged missing scope and consent
  guidance. Green: go test -count=1 -run 'TestOperator|TestSkillPrint|TestSkillInstallYes|TestSkillDryRunDefault|TestPublicSecurityDocumentation'
  ./internal/cli passed. Compiled CLI rehearsal in a disposable home verified version, printed
  skill, dry run without writes, installation, link, current state and no shell edits.
  Files: operator skill, operator test, usage, troubleshooting, recovery and security guides.
- T24 newcomer README and install routes — serves A2, A9, A10, A15–18 · respects Decisions
  17–25 · boundary: README, paired and single GIFs, docs/for-agents.md, usage backlinks,
  documentation checks and public manifest · check: render locally, check links, media, examples,
  install and instruction parity and both trusted suites — red on stale examples, missing media,
  undiscoverable agent guide or a mismatched snippet · venue: inline
  status: done · red: TestPublicDocumentationCoverage and TestPublicDocumentationAgentInstruction
  caught missing media, guide and snippet. The public scan flagged the generated agent install
  anchor, resolved by shortening the heading. Green: go test -count=1 ./... and
  go test -tags=acceptance -count=1 ./... passed. Private manifest scan passed 130 items.
  Local render checked links and anchors. Inspected both clips and exercised the first-run
  example using a synthetic PTY and test store, including confirmation and removal. Files:
  README.md, docs/for-agents.md, docs/images/*.gif, docs/recovery.md, documentation test
  and public-files.txt. Public Homebrew and remote installation remain S3 checks.
- T25 entry coaching — serves A15–18 · boundary: operator skill, README dialogue, setup guide
  and checkout GIF · check: compare the printed skill and dialogue with the actual new-key
  and rotation prompts, inspect timed frames and test installation in a disposable home —
  red if the agent names a menu choice without explaining its effect and keystrokes or
  claims completion before the verified receipt · venue: inline
  status: done · red: the previous skill lacked first-use directions and the first VHS pass
  dropped the arrow glyph. Green: printed and installed skill matched the checked-in copy,
  all three checkout paragraphs matched the README and tape, focused acceptance-tagged
  operator, public, installation and entry tests passed. Inspected selection, masked entry,
  completion and resumption frames. Files: operator-skill/SKILL.md, README.md,
  docs/for-agents.md and docs/images/command.gif.
## Coverage
Every criterion is served: A1 S1 · A2 S2 (T5, T7) and S3 · A3 S2 (T7) and S3 · A4 S3 · A5 S2 (T7)
and S3 · A6 S3 · A7 S2 (T8) and S3 · A8 S1 and S3 · A9 S1 and S3 · A10 S1 and S2 (T4) · A11 S3 ·
A12 S2 (T6, T7) and S3 · A13 S2 (T9) and S3. A14 S2b · A15–17 S2d ·
A18 S2c and S2d · A19 S2c · A20 S2a and S2c · A21–22 S2c. A1, A2, A8–10 also receive
regression checks in the inserted slices. All tasks serve a criterion. The package move
preserves behaviour. Changes are confined to approved scope handling, terminal output, help
and documentation. No credential migration, automatic shell setup or publication in S2a–d.

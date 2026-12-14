# D-010 — spec
D-010-public-release · governed by: D-010-intent.md · depth: normal · 2026-12-14

## Delivers
envctl's first public release: the repository `github.com/rcverse/envctl`, release v0.5.0 with
reproducible macOS and Linux binaries and their checksums, and a Homebrew tap through which a Mac user
installs it with `brew install rcverse/tap/envctl`. Releases run through a hand-started GitHub
workflow and the owner's local release skill, v0.5.0 first. The owner's own installation moves to
that tap.

## Depth
normal — one outcome reached through a fixed sequence of private preparation and gated publication
steps; no stage has its own product-visible acceptance apart from the release as a whole.
Owner's confirm: confirmed 2026-12-14.

## Acceptance
1. **Version.** `envctl --version` prints `envctl 0.5.0`, and the bundled operator skill's metadata
   says `envctl-version: 0.5.0`.
2. **Checks before publication.** In the release workflow, on the release commit: both trusted Go
   suites, the public documentation, security, conformance, manifest and tree scans, the twin-build
   comparison and the package smoke pass. On this Mac, before the owner approves: the private
   five-class acceptance scan passes on the release commit's tree and the draft's files, and a
   local rebuild reproduces the draft's files byte for byte.
3. **Linux rehearsal on the shipped bytes.** The headless-load rehearsal passes on the exact
   `linux_amd64` and `linux_arm64` files the draft carries, run by the release workflow on GitHub's
   hosted Linux machines of each architecture with synthetic fixtures; the release notes name the
   checksums rehearsed.
4. **Repository.** `github.com/rcverse/envctl` is public and its `main` holds exactly the release
   commit's tracked tree and history, with tag `v0.5.0` on the release commit. Every commit carries
   the GitHub noreply identity. The CI checks pass on it.
5. **Release page.** Release v0.5.0 carries the four binaries (`darwin` and `linux`, `amd64` and
   `arm64`) and `SHA256SUMS`, byte-identical to the files checked in 2 and 3. Its notes state the
   platforms, that Linux is read-only, that the binaries are not Apple-notarised, how to verify the
   checksums, and the Go toolchain version that reproduces them. GitHub marks it immutable.
6. **Reproducible from the public tag.** A fresh clone of the public tag, built with the named Go
   version, reproduces `SHA256SUMS` byte for byte.
7. **Homebrew.** `brew install rcverse/tap/envctl` on this Mac installs 0.5.0, and `brew test`
   and `brew audit` pass on the formula. The formula's Intel URL and checksum match the published
   `darwin_amd64` file, which prints its version under Rosetta. `brew uninstall` removes the binary
   and leaves `~/.config/envctl` and the Keychain untouched.
8. **Other public routes.** `go install github.com/rcverse/envctl@v0.5.0` builds a binary that
   prints `envctl 0.5.0`. `npx skills add rcverse/envctl` finds the envctl operator skill.
9. **Private security reports.** Private vulnerability reporting is on for the public repository,
   and `SECURITY.md` points to it without the "if not enabled" fallback.
10. **Documentation.** The README's install section leads with the Homebrew command, keeps the source
    build, gives Linux users the release download with checksum verification, and offers both skill
    routes: `envctl skill` installs the copy matching the installed binary, `npx skills` the
    repository's current one. No public document says the release number, host or channel is
    undecided. `docs/release.md` describes the release procedure as it was run.
11. **The owner's installation.** The owner's daily envctl is the Homebrew one: a fresh login shell
    exports the same names as before the switch, `envctl doctor` passes, the earlier versioned link
    no longer shadows it, and the owner's operator skill is added from GitHub so `npx skills update`
    tracks it.
12. **Release workflow.** A hand-started GitHub workflow takes a version. It refuses a version that
    differs from the tree's or is already tagged, and refuses to start when the `release`
    environment does not require the owner's approval. A dry run runs every gate, builds the files
    twice and compares them, runs both Linux rehearsals, and publishes nothing. A real run stages the
    draft release; the release is published, and its tag created, only after the owner approves in
    GitHub. The workflow never pushes to `main`.
13. **Release skill.** The owner's `/release` command in Claude Code carries a release from proposal
    to public checks: it proposes the version and notes for the owner's approval, runs the dry run
    and then the real run, runs the private scan and the local rebuild on the draft's files before
    the owner approves publication, pushes the tap with the owner's login, and runs the checks in
    6–8. v0.5.0 is released through it.

## Non-goals
- Submission to Homebrew's main catalogue (homebrew-core).
- Apple Developer ID signing or notarisation.
- Per-binary build attestations beyond the release attestation GitHub generates; tap updates from
  GitHub Actions.
- A Homebrew formula for Linux; packages for any other manager; Windows.
- Any change to CLI behaviour beyond the version number and the Go module path.
- Publishing or un-archiving `envctl-zsh`; rotating or assessing historical credential exposures.

## Touched seams
- Release tooling: the candidate builder, the version constant and skill metadata, the Go module
  path, and the tests that pin them; the release workflow, a version-setting script and the release
  skill.
- Public documents: `README.md`, `SECURITY.md`, `docs/release.md`, `docs/linux-rehearsal.md`,
  `docs/cutover.md` where it describes the owner's installation.
- Truth files: `docs/product.md`, `docs/deferrals.md`, `docs/decisions/`.
- Outside this repository: the GitHub repository `rcverse/envctl` and its release, the tap
  repository `rcverse/homebrew-tap`, the private acceptance scan's directory, the repository's `release`
  environment and release settings, and the owner's installed envctl and operator skill.

## Decisions
1. **Release number v0.5.0** — the published binary differs from the owner's 0.4.1 build, so it needs
   its own number; a minor step marks the first public release, and staying below 1.0 keeps the CLI
   and agent contract open to change on first public feedback. *Owner's choice, 2026-12-14.*
2. **A shared tap installing prebuilt binaries** — repository `rcverse/homebrew-tap`, the one tap for
   all the owner's command-line tools, whose `envctl` formula downloads the release's `darwin_arm64`
   or `darwin_amd64` file by URL and SHA-256 and installs it as `envctl`. Users get the exact bytes
   that were scanned, rehearsed and checksummed, in seconds and without Go. A separate tap repository
   named `homebrew-tap` is the community's common shape and Homebrew's own guide's example; it keeps
   the one-command install that a formula inside the project's repository loses. *Owner's choice,
   2026-12-14.*
3. **GitHub builds the release; this Mac confirms it** — the release workflow builds the files twice
   on GitHub's macOS machine with an exact, pinned Go version and stages them as the draft, raw
   binaries plus `SHA256SUMS`. Before the owner approves, the release skill rebuilds them on this
   Mac and requires byte-identical results. The draft's files are the ones published, so the bytes
   checked are the bytes shipped, confirmed by two machines.
4. **No Apple signing** — binaries carry only Go's automatic ad-hoc signature. Homebrew formula
   installs are not quarantined, so Gatekeeper does not block them (the owner's cc-watch install
   shows this). Trust rests on GitHub's HTTPS, the checksums and the reproducible rebuild, and the
   release notes say so.
5. **The formula is macOS-only** — Linux is a read-only consumer, served by the release download.
6. **Go module path `github.com/rcverse/envctl`** — Go users expect `go install` to work from a
   public Go repository, and the change is mechanical before the first tag exists.
7. **Nothing turns public until the owner has looked** — the repository is created private and
   pushed, and CI runs. The owner sees the repository page and the full list of public files, then
   gives the go-ahead to make it public and turn on private reporting. The release runs only after
   that, because GitHub's approval gate needs a public repository on a free plan. Every repository
   creation, push, visibility change, release run and tap push waits for the owner's go-ahead at
   that moment, with its consequences stated; one go-ahead may cover several steps named together.
8. **Releases are immutable, and failures are fixed forward** — the repository turns on GitHub's
   immutable releases, so a published release's tag and files cannot change, and GitHub attaches a
   release attestation. Published files may already be cached elsewhere, so a defect becomes v0.5.1
   rather than a withdrawn or replaced v0.5.0.
9. **The private acceptance scan lives outside both repositories** — in a private local directory
   with no git remote, ported from the private archive's tests. It takes a source directory and a
   release directory and checks the owner's identifiers in exact, encoded and split forms. Its path
   is recorded only in private notes, never in the public repository.
10. **The Linux rehearsal runs on GitHub's hosted Linux machines** — native `amd64` and `arm64`
    machines are real Linux, so every release rehearses both architectures without emulation. A
    local Linux virtual machine still qualifies for a rehearsal run by hand, as it did for the 0.4.0
    acceptance; the rehearsal guide says so.
11. **Private vulnerability reporting** — GitHub's private reporting is the one security channel.
12. **The workflow releases what is on `main` and never writes to it** — the version is set beforehand
    by an ordinary reviewed commit, through one script that writes it everywhere it appears; the
    workflow takes the version as input and checks it against the tree. Nothing a bot writes lands
    on `main`, and only publication creates the tag.
13. **Publication waits for the owner in GitHub** — the publishing job runs in a `release`
    environment with the owner as required reviewer. The workflow refuses to start if that rule is
    missing, because GitHub creates a missing environment with no protection.
14. **The tap is pushed from the owner's Mac** — after publication the release skill writes the
    formula from the published checksums, shows the change and pushes with the owner's existing
    GitHub login. No stored key can write the tap, whose formula runs as code on every user's Mac;
    a workflow's own token cannot write another repository, so automating the push would need one.
    *Owner's choice, 2026-12-14.*
15. **The release skill lives in the repository and only the owner starts it** — a project skill, like the
    owner's other release skills, never invoked on the model's own initiative. It finds the private scan
    through a setting outside the repository, so the public skill names no private path.

## Deferrals
- **Per-binary build attestations** — if users or a supply-chain review ask for more than the release
  attestation.
- **Apple Developer ID signing and notarisation** — if a direct-download or cask route needs
  Gatekeeper approval, or users report being blocked.
- **homebrew-core submission** — when envctl meets its notability rules and users ask for it.
- **Homebrew on Linux** — if Linux consumers ask to install through Homebrew.
- **cc-watch into the shared tap** — move its formula from `rcverse/homebrew-cc-watch` into
  `rcverse/homebrew-tap`, with a tap migration so existing installs follow, then archive the old tap.
  Decide then whether both tools' tap updates stay on the owner's Mac or move to a stored key in
  GitHub. Due: once `rcverse/homebrew-tap` is public; work in the cc-watch project, outside this
  repository.
Ledger: settled — release versioning and distribution route (number, channel, signing, publication,
private advisories, `npx skills` route, Linux rehearsal on the published candidate), private
acceptance scan home, Linux rehearsal host wording, Linux fixture preparation · postponed — public
scan unknown-name blind spot (this release relies on the owner's file-list review, as at migration),
version-row and conflict-exit conformance notes (no conformance-matrix change here) · none other due.

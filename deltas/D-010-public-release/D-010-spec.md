# D-010 — spec
D-010-public-release · governed by: D-010-intent.md · depth: normal · 2026-12-14

## Delivers
envctl's first public release: the repository `github.com/rcverse/envctl`, release v0.5.0 with
reproducible macOS and Linux binaries and their checksums, and a Homebrew tap through which a Mac user
installs it with `brew install rcverse/tap/envctl`. The owner's own installation moves to that tap.

## Depth
normal — one outcome reached through a fixed sequence of private preparation and gated publication
steps; no stage has its own product-visible acceptance apart from the release as a whole.
Owner's confirm: confirmed 2026-12-14.

## Acceptance
1. **Version.** `envctl --version` prints `envctl 0.5.0`, and the bundled operator skill's metadata
   says `envctl-version: 0.5.0`.
2. **Checks before anything turns public.** On the release commit's tree and the exact release
   files: both trusted Go suites, the public documentation, security, conformance, manifest and
   tree scans, the reproduction and package smoke, and the private five-class acceptance scan all
   pass.
3. **Linux rehearsal on the shipped bytes.** The headless-load rehearsal passes on the exact
   `linux_arm64` and `linux_amd64` files that are published, run in local Linux virtual machines
   with synthetic fixtures; the release notes name the checksums rehearsed.
4. **Repository.** `github.com/rcverse/envctl` is public and its `main` holds exactly the release
   commit's tracked tree and history, with tag `v0.5.0` on the release commit. Every commit carries
   the GitHub noreply identity. The CI checks pass on it.
5. **Release page.** Release v0.5.0 carries the four binaries (`darwin` and `linux`, `amd64` and
   `arm64`) and `SHA256SUMS`, byte-identical to the files checked in 2 and 3. Its notes state the
   platforms, that Linux is read-only, that the binaries are not Apple-notarised, how to verify the
   checksums, and the Go toolchain version that reproduces them.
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

## Non-goals
- Submission to Homebrew's main catalogue (homebrew-core).
- Apple Developer ID signing or notarisation.
- Release builds or attestations produced in GitHub Actions, and automatic tap updates.
- A Homebrew formula for Linux; packages for any other manager; Windows.
- Any change to CLI behaviour beyond the version number and the Go module path.
- Publishing or un-archiving `envctl-zsh`; rotating or assessing historical credential exposures.

## Touched seams
- Release tooling: the candidate builder, the version constant and skill metadata, the Go module
  path, and the tests that pin them.
- Public documents: `README.md`, `SECURITY.md`, `docs/release.md`, `docs/linux-rehearsal.md`,
  `docs/cutover.md` where it describes the owner's installation.
- Truth files: `docs/product.md`, `docs/deferrals.md`, `docs/decisions/`.
- Outside this repository: the GitHub repository `rcverse/envctl` and its release, the tap
  repository `rcverse/homebrew-tap`, the private acceptance scan's directory, local Linux virtual
  machines, and the owner's installed envctl and operator skill.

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
3. **The published files are the local reproducible candidates** — built by the existing candidate
   script from the release commit, checked, and uploaded unchanged as raw binaries plus
   `SHA256SUMS`, so the bytes checked are the bytes shipped.
4. **No Apple signing** — binaries carry only Go's automatic ad-hoc signature. Homebrew formula
   installs are not quarantined, so Gatekeeper does not block them (the owner's cc-watch install
   shows this). Trust rests on GitHub's HTTPS, the checksums and the reproducible rebuild, and the
   release notes say so.
5. **The formula is macOS-only** — Linux is a read-only consumer, served by the release download.
6. **Go module path `github.com/rcverse/envctl`** — Go users expect `go install` to work from a
   public Go repository, and the change is mechanical before the first tag exists.
7. **Nothing turns public until the owner has looked** — the repository is created private and
   pushed, CI runs, and the release is staged as a draft. The owner sees the repository page, the
   staged release and the check evidence, then gives the go-ahead to make it public, publish the
   release and push the tap. Every repository creation, push, visibility change, publication and
   tap push waits for the owner's go-ahead at that moment, with its consequences stated; one
   go-ahead may cover several steps named together.
8. **A failure found after publication is fixed forward** — published files may already be cached,
   so a defect becomes v0.5.1 rather than a withdrawn or replaced v0.5.0.
9. **The private acceptance scan lives outside both repositories** — in a private local directory
   with no git remote, ported from the private archive's tests. It takes a source directory and a
   release directory and checks the owner's identifiers in exact, encoded and split forms. Its path
   is recorded only in private notes, never in the public repository.
10. **A local Linux virtual machine counts as real Linux** — as it did for the 0.4.0 acceptance;
    `amd64` runs under emulation on this Apple silicon Mac. The rehearsal guide says so.
11. **Private vulnerability reporting** — GitHub's private reporting is the one security channel.

## Deferrals
- **Release automation** (CI-built releases, build attestations, automatic tap updates) — the second
  public release, or sooner if a hand step goes wrong.
- **Apple Developer ID signing and notarisation** — if a direct-download or cask route needs
  Gatekeeper approval, or users report being blocked.
- **homebrew-core submission** — when envctl meets its notability rules and users ask for it.
- **Homebrew on Linux** — if Linux consumers ask to install through Homebrew.
- **cc-watch into the shared tap** — move its formula from `rcverse/homebrew-cc-watch` into
  `rcverse/homebrew-tap`, with a tap migration so existing installs follow, then archive the old tap.
  Due: once `rcverse/homebrew-tap` is public; work in the cc-watch project, outside this repository.
Ledger: settled — release versioning and distribution route (number, channel, signing, publication,
private advisories, `npx skills` route, Linux rehearsal on the published candidate), private
acceptance scan home, Linux rehearsal host wording, Linux fixture preparation · postponed — public
scan unknown-name blind spot (this release relies on the owner's file-list review, as at migration),
version-row and conflict-exit conformance notes (no conformance-matrix change here) · none other due.

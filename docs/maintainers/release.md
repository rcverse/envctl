# Release runbook

This runbook describes how an envctl release is checked, published and reproduced. Version
**0.5.0**, the first public release, followed it.

A release has two halves. The release workflow, [`.github/workflows/release.yml`](../../.github/workflows/release.yml),
does the mechanics on GitHub's machines. The owner's `/release` skill,
[`.claude/skills/release/SKILL.md`](../../.claude/skills/release/SKILL.md), walks the owner through the
judgement and the steps that run only on the owner's Mac: the private acceptance scan, the local
rebuild and the Homebrew tap push.

The **owner** accepts every release. Every outward step—pushing `main`, a real workflow run,
approving publication and pushing the tap—waits for the owner. Releases are not Apple-notarised;
the [security guide](../security.md) explains what the checksums and the reproducible rebuild
establish. A published release is never replaced: the repository has GitHub's immutable releases
turned on, so a release's files and tag cannot change once published, and GitHub attaches a release
attestation. A defect found after publication ships as a new patch release.

Throughout, `X.Y.Z` is the version being released.

## Repository setup

The first release set these once on `github.com/rcverse/envctl`. Check them before a release:

- **`release` environment** with the repository owner as its sole required reviewer. The workflow refuses to start
  without that rule, because GitHub creates a missing environment with no protection.
- **Immutable releases** on.
- **Private vulnerability reporting** on; [the security policy](../../SECURITY.md) points to it.

## 1. Set the version

The workflow releases what is on `main` and never writes to it. Set the version with an ordinary
commit first:

```sh
scripts/set-version X.Y.Z
```

The script writes the version everywhere it appears: the version constant, the operator skill's
metadata, the release scripts, the README's install commands and the tests that pin it. It refuses
a malformed version and an unclean tree. Run both trusted suites, commit `release: X.Y.Z` and push
`main`.

## 2. Gates, in the release workflow

```sh
gh workflow run release.yml -f version=X.Y.Z -f dry_run=true
```

Every run, dry or real, does the following:

1. **Guard.** It refuses to run from anything but `main`. It refuses a `release` environment
   without the repository owner as the sole reviewer. Through `scripts/release-guard`, it refuses a malformed version,
   a version that differs from the tree's, and a version already tagged.
2. **Code, conformance, documentation and public-tree scans.** These run on GitHub's macOS machine
   with the Go version pinned in the workflow:

   ```sh
   go vet ./...
   go test -count=1 ./...
   go test -tags=acceptance -count=1 ./...
   go test -count=1 -run 'TestPublic(Documentation|Security)|TestConformance' ./...
   go test -count=1 -run 'TestPublicFileManifest|TestPublicTreeScan|TestPublicScanCanary' ./...
   go test -count=1 -run 'TestReleaseCandidateReproductionAndPackageSmoke' ./...
   ```

3. **Reproducible build.** `scripts/release-candidate` builds the release files twice, and
   `diff -r` must find them identical. Each set holds four static binaries (`darwin` and `linux`
   for `amd64` and `arm64`) and `SHA256SUMS`. Candidate construction refuses an uncommitted source
   tree and compiles an export of the committed `HEAD` tree, so ignored or untracked files cannot
   reach a release. `TestPublicArtifactScan` scans the built files.
4. **Real Linux headless-load rehearsal (mandatory).** The real Linux headless-load rehearsal from
   [the Linux rehearsal guide](linux-rehearsal.md) runs on GitHub's Linux machines, one `amd64` and
   one `arm64`, against the exact files built in step 3. A Linux cross-build, local preparation or
   macOS test is **not** Linux runtime evidence.

5. **Intel start.** The `darwin_amd64` file from step 3 runs on one of GitHub's Intel Macs and must report
   the version and print its skill. The owner's Mac cannot run it.

Keep two limits of `TestPublicTreeScan` in mind:

- **Pattern scope:** The public tree and artifact scan checks three generic exposure classes:
  private-machine path shapes and common key or token formats. The private acceptance scan covers
  all five classes, including known identifiers. Neither scan can catch arbitrary unknown personal
  credential names or unformatted secrets.
- **Manifest coverage:** Every tracked file is explicitly listed in `public-files.txt`, and every
  tracked file there is scanned, including harness and governance files. New files, including
  delta and archive records, need a manifest entry, and `TestPublicTreeScan` scans every tracked
  file.

The jobs exchange the digest of `SHA256SUMS` through the workflow. The Linux and Intel
runners rebuild from the same commit and verify their files against that digest first. A dry run
stops after them. Build logs and checksums are visible in the workflow output.

## 3. Stage, confirm, publish

```sh
gh workflow run release.yml -f version=X.Y.Z -f dry_run=false
```

A real run repeats every gate, then rebuilds and checks the files against the original digest.
It stages the verified files as a draft release with notes that state the platforms, that
Linux is read-only, that the binaries are not
Apple-notarised, how to verify `SHA256SUMS`, and the Go version that reproduces them. The draft has
no tag yet.

Before the owner approves, the `/release` skill confirms the draft on the owner's Mac:

- **Private acceptance scan.** It checks the release commit's tree, every commit being published
  (messages, authors and every historical file version) and the draft's files for the five exposure
  classes, including the owner's known identifiers in exact, encoded and split forms. It lives
  outside this repository and is never published, because it carries those identifiers.
- **Local rebuild.** `scripts/release-candidate`, run with the workflow's Go version from the
  release commit, must reproduce the draft's files byte for byte.

The owner then approves the `release` environment's deployment in GitHub. The `publish` job checks
the draft's files against the built ones and publishes the release, which creates the tag
`vX.Y.Z` on the release commit. A release is **not accepted** until every gate, both rehearsals,
the private acceptance scan, the local rebuild and the owner's approval have passed.

## 4. Update the tap

The formula lives in `rcverse/homebrew-tap` as `Formula/envctl.rb`, and the skill writes it from the
published checksums:

```sh
scripts/homebrew-formula X.Y.Z SHA256SUMS > "$(brew --repository rcverse/tap)/Formula/envctl.rb"
brew audit --strict --online rcverse/tap/envctl
```

The owner sees the formula's diff, and the push uses the owner's own GitHub login. No stored key
can write the tap, because the formula runs as code on every user's Mac.

## 5. Check the public routes

Check each route on a Mac: `brew update`, then `brew install rcverse/tap/envctl` (or `brew upgrade
envctl`), then `brew test envctl` and `envctl --version`. Also check `go install
github.com/rcverse/envctl@vX.Y.Z`, `npx skills add rcverse/envctl --list`, and a rebuild from the
public tag as below. Verify the Intel URL and checksum against the published
`darwin_amd64` file, which the workflow started on an Intel Mac. In a disposable installation,
verify that `brew uninstall envctl` removes the binary and preserves the config and a
synthetic Keychain item. The owner’s cutover is a separate step.

## Reproduce a release

Anyone can rebuild a release from its tag and compare the result with the published checksums. Use
the Go version named in the release notes; `GOTOOLCHAIN` fetches it if needed:

```sh
git clone https://github.com/rcverse/envctl.git
cd envctl
git checkout vX.Y.Z
GOTOOLCHAIN=go1.27.5 scripts/release-candidate ../envctl-rebuild
curl -fL -o ../published-SHA256SUMS https://github.com/rcverse/envctl/releases/download/vX.Y.Z/SHA256SUMS
diff ../envctl-rebuild/SHA256SUMS ../published-SHA256SUMS
```

Replace `go1.27.5` with the version the release notes name. If `diff` prints nothing, the rebuilt
files are byte-identical to the published ones.

## Clean-repository provenance

The private `TestCleanRepositoryMigration` check verified the one-time migration boundary. It
checked these points:

- explicit public attribution;
- a clean committed source and exact manifest copying;
- safe commit metadata;
- one root commit, with no remotes or extra refs;
- a fresh object store with no historical objects or alternates.

Repeating the migration for the same source and attribution produced the same tracked tree. The
migration tooling and its known-identifier patterns remain only in the private archive; the public
repository's own scan covers generic private-path, key and token shapes without carrying those
identifiers. The owner reviewed the complete public file list and final migration diff when
accepting the clean repository. Pattern checks and owner review do not establish absolute absence
of every possible secret or personal detail.

## When something fails

- **Before staging:** nothing has left GitHub's runners. Fix the cause on `main` with a new
  reviewed commit and run again.
- **A staged draft the owner declines:** the draft stays a draft and no tag exists. Delete the
  draft only with the owner's consent, then fix and run again.
- **After publication:** fix forward. Release `X.Y.(Z+1)` through every step above and point the
  tap at it. The defective release's files and tag stay as published, and its notes are edited to
  say which release replaces it.

Replacing an existing zsh `envctl` installation is governed by [the zsh cutover runbook](cutover.md).

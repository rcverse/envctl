# Release runbook

This runbook checks, publishes and reproduces an envctl release. Version **0.5.0**, the first public
release, followed it.

The **owner** accepts every release, and every outward step—pushing to `github.com/rcverse/envctl`,
changing its visibility, publishing a release and pushing the tap—waits for the owner's go-ahead.
Releases are not Apple-notarised; the [security guide](security.md) explains what the checksums and
the reproducible rebuild establish. A published release is never replaced: its files stay as
published, its tag never moves, and a defect found after publication ships as a new patch release.

Throughout, `X.Y.Z` is the version being released.

## Release gates

Run every check from a clean, committed source tree using synthetic credentials and isolated state—never live Keychain data or live `~/.config/envctl` files.

### 1. Prepare the release commit

Set `X.Y.Z` in the version constant (`skill.go`), the operator skill's `envctl-version` metadata, `scripts/release-candidate`, `scripts/package-smoke` and the tests that pin the version. The README's install commands name the version too; its documentation test reads the binary's version, so it fails until they match. Commit, leaving a clean tree.

### 2. Code, conformance, documentation, and public-tree scans

```sh
go build ./...
go vet ./...
go test -count=1 ./...
go test -tags=acceptance -count=1 ./...
go test -count=1 -run 'TestPublic(Documentation|Security)|TestConformance' ./...
go test -count=1 -run 'TestPublicFileManifest|TestPublicTreeScan|TestPublicScanCanary' ./...
go test -count=1 -run 'TestReleaseCandidateReproductionAndPackageSmoke' ./...
```

Keep two limits of `TestPublicTreeScan` in mind:

- **Pattern scope:** The public tree and artifact scan checks three generic exposure classes (private-machine path shapes and common key or token formats), while the private acceptance scan (gate 5) covers all five classes, including known identifiers. Neither scan can catch arbitrary unknown personal credential names or unformatted secrets.
- **Manifest coverage:** Every tracked file is explicitly listed in `public-files.txt`, and every tracked file there is scanned, including harness and governance files. New files, including delta and archive records, need a manifest entry, and `TestPublicTreeScan` scans every tracked file.

### 3. Clean-repository provenance

The private `TestCleanRepositoryMigration` check verified the one-time migration boundary: explicit public attribution, a clean committed source, exact manifest copying, safe commit metadata, one root commit, no remotes or extra refs, and a fresh object store with no historical objects or alternates. Repeating the migration for the same source and attribution produced the same tracked tree. The migration tooling and its known-identifier patterns remain only in the private archive; the public repository's own scan covers generic private-path, key and token shapes without carrying those identifiers.

The owner reviewed the complete public file list and final migration diff when accepting the clean repository. Pattern checks and owner review do not establish absolute absence of every possible secret or personal detail.

### 4. Reproducible build and package smoke

Build two independent candidate sets from the release commit and verify they match byte for byte:

```sh
scripts/release-candidate .harness/staging/candidate-a
scripts/release-candidate .harness/staging/candidate-b
diff -r .harness/staging/candidate-a .harness/staging/candidate-b
go version
```

Each directory holds four static binaries (`darwin` and `linux` for `amd64` and `arm64`) and `SHA256SUMS`. Record the `go version` output for the release notes: the same toolchain reproduces the files. Checksums prove **artifact identity, not who built the files**. `TestReleaseCandidateReproductionAndPackageSmoke` also scans every generated binary for private material and verifies host package smoke (`--version`, root help, names-only operator output, and read-only `load` with hidden filtering and no write-back). Candidate construction refuses an uncommitted source tree and compiles an export of the committed `HEAD` tree, so ignored or untracked files cannot reach a candidate.

### 5. Private acceptance scan

The owner's private acceptance scan checks the release commit's tree and the candidate directory for the five exposure classes, including the owner's known identifiers in exact, encoded and split forms. It lives outside this repository and is never published, because it carries those identifiers. A release does not proceed without its passing result.

### 6. Real Linux headless-load rehearsal (mandatory)

Run the real Linux headless-load rehearsal from [the Linux rehearsal guide](linux-rehearsal.md) for **both** `linux_amd64` and `linux_arm64` candidates, with disposable age identities and synthetic archives. A Linux cross-build, local preparation, or macOS test is **not** Linux runtime evidence. Record each rehearsed binary's SHA-256; the release notes list them.

### 7. Owner acceptance

The owner reviews the README, the [security guide](security.md), the public file manifest and the diff since the previous release, every gate's output, and the draft release notes. A candidate is **not accepted** until every mechanical gate, the private acceptance scan, both Linux rehearsals and explicit owner acceptance have passed.

## Publication

Each step below waits for the owner's go-ahead; one go-ahead may cover several steps named together.

1. **Push and tag.** Push the release commit to `main` at `github.com/rcverse/envctl` and tag the commit the candidates were built from as `vX.Y.Z`. The `check` workflow must pass on it.
2. **Stage the release.** Upload exactly the accepted `candidate-a` files as a draft:

   ```sh
   gh release create vX.Y.Z --draft --verify-tag --title "envctl X.Y.Z" --notes-file NOTES.md .harness/staging/candidate-a/*
   ```

   The notes state the platforms, that Linux is read-only, that the binaries are not Apple-notarised, how to verify `SHA256SUMS`, the `go version` that reproduces them and the Linux checksums rehearsed.
3. **Publish.** After the owner has seen the draft, publish it with `gh release edit vX.Y.Z --draft=false`.
4. **Update the tap.** In `rcverse/homebrew-tap`, set `Formula/envctl.rb` to the new version, with the `darwin_arm64` and `darwin_amd64` release URLs and their SHA-256 values from `SHA256SUMS`. Run `brew audit --strict --online rcverse/tap/envctl` before pushing.
5. **Check the public routes.** On a Mac: `brew update`, `brew install rcverse/tap/envctl` (or `brew upgrade envctl`), `brew test envctl` and `envctl --version`. Also check `go install github.com/rcverse/envctl@vX.Y.Z`, `npx skills add rcverse/envctl` and a rebuild from the public tag as below.

## Reproduce a release

Anyone can rebuild a release from its tag and compare the result with the published checksums. Use the Go version named in the release notes; `GOTOOLCHAIN` fetches it if needed:

```sh
git clone https://github.com/rcverse/envctl.git
cd envctl
git checkout vX.Y.Z
GOTOOLCHAIN=go1.27.5 scripts/release-candidate ../envctl-rebuild
curl -fL -o ../published-SHA256SUMS https://github.com/rcverse/envctl/releases/download/vX.Y.Z/SHA256SUMS
diff ../envctl-rebuild/SHA256SUMS ../published-SHA256SUMS
```

Replace `go1.27.5` with the version the release notes name. No output from `diff` means the rebuilt files are byte-identical to the published ones.

## Candidate handling and rollback

- **Keep candidates local until staging:** candidate directories and `SHA256SUMS` leave this machine only as the draft release in publication step 2.
- **If a gate fails before acceptance:** A failed gate invalidates the candidate, not the git source history. Fix the cause in a new reviewed commit and rebuild fresh candidates from the new committed tree. Deleting a local candidate directory discards no credentials or installed product, though deletion still requires owner approval.
- **If a published release is defective:** fix forward. Release `X.Y.(Z+1)` through every gate above and point the tap at it; the defective release's files and tag stay as published, with its notes marked to say which release replaces it.

Replacing an existing zsh `envctl` installation is governed by [the zsh cutover runbook](cutover.md).

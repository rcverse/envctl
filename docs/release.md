# Release-candidate runbook

This runbook verifies local, unpublished release candidates for development version **0.4.1**.

**What is prohibited at this stage:** Do not publish, run `git push`, sign or configure distribution channels, rewrite git history, migrate real credentials, or replace an installed zsh `envctl`. Choosing the final release number, repository host, distribution route, signing method and publication date are separate **owner** decisions.

The clean working repository began with one root commit containing only the approved files in `public-files.txt`. The earlier repository remains a private archive; its history, archived deltas and private audit are not release inputs. Development continues only in the clean working repository.

## Release-candidate gates

Run every check from a clean, committed source tree using synthetic credentials and isolated state—never live Keychain data or live `~/.config/envctl` files.

### 1. Code, conformance, documentation, and public-tree scans

```sh
go build ./...
go vet ./...
go test -count=1 ./...
go test -tags=acceptance -count=1 ./...
go test -count=1 -run 'TestPublic(Documentation|Security)|TestConformance' ./...
go test -count=1 -run 'TestPublicFileManifest|TestPublicTreeScan|TestPublicScanCanary' ./...
go test -count=1 -run 'TestReleaseCandidateReproductionAndPackageSmoke' ./...
```

Keep two limits of `TestPublicTreeScan` in mind before any later publication:

- **Pattern scope:** The public tree and artifact scan checks three generic exposure classes (private-machine path shapes and common key or token formats), while the private acceptance scan covers all five classes, including known identifiers. Neither scan can catch arbitrary unknown personal credential names or unformatted secrets.
- **Manifest coverage:** Every file copied into the clean repository is explicitly listed in `public-files.txt`, and every tracked file there is scanned, including harness and governance files. The migration checks reject unclassified files and verify that the repository's tracked paths exactly match the manifest. In the clean working repository every tracked file is public: new files, including delta and archive records, need a manifest entry, and `TestPublicTreeScan` scans every tracked file.

### 2. Clean-repository provenance

The private `TestCleanRepositoryMigration` check verified the one-time migration boundary: explicit public attribution, a clean committed source, exact manifest copying, safe commit metadata, one root commit, no remotes or extra refs, and a fresh object store with no historical objects or alternates. Repeating the migration for the same source and attribution produced the same tracked tree. The migration tooling and its known-identifier patterns remain only in the private archive; the public repository's own scan covers generic private-path, key and token shapes without carrying those identifiers.

The owner reviewed the complete public file list and final migration diff when accepting the clean repository. The private history audit and five-class acceptance scan remain only in the retained private archive. Pattern checks and owner review do not establish absolute absence of every possible secret or personal detail.

### 3. Reproducible local build and package smoke

Build two independent local candidate sets from the same committed tree and verify they match byte for byte:

```sh
scripts/release-candidate .harness/staging/candidate-a
scripts/release-candidate .harness/staging/candidate-b
diff -r .harness/staging/candidate-a .harness/staging/candidate-b
```

Each directory holds four static binaries (`darwin` and `linux` for `amd64` and `arm64`) and `SHA256SUMS`. Checksums prove **artifact identity, not cryptographic authenticity**; signing and distribution remain outside the clean-repository migration. `TestReleaseCandidateReproductionAndPackageSmoke` also scans every generated binary for private material and verifies host package smoke (`--version`, root help, names-only operator output, and read-only `load` with hidden filtering and no write-back). Candidate construction refuses an uncommitted source tree and compiles an export of the committed `HEAD` tree, so ignored or untracked files cannot reach a candidate.

### 4. Real Linux headless-load rehearsal (mandatory)

Follow [the Linux rehearsal guide](linux-rehearsal.md) on a real Linux machine with a disposable age identity and synthetic archive. *(Generating synthetic fixtures directly on the Linux box requires Go; otherwise pre-build the fixtures and pass their directory as the second argument.)*

A Linux cross-build, local preparation, or macOS test is **not** Linux runtime evidence. The local `envctl_0.4.0_linux_arm64` candidate passed this rehearsal on Linux aarch64 on 2026-12-12 with SHA-256 `f2b4bebc6719b69541f2032daf7154f7f3c88b0aa0704ce8cffbefca885f85ae`. The clean migration preserves that evidence only when its binaries match the accepted candidates byte for byte; a differing Linux artifact requires a fresh rehearsal. Owner release acceptance remains separate.

### 5. Owner review and acceptance

The owner reviews the public [README](../README.md), [security guide](security.md), public file manifest and final migration diff, all mechanical gate outputs, and any accumulated walkthroughs. A candidate is **not accepted** until every mechanical gate, the required real Linux headless-load rehearsal, and explicit owner acceptance have passed.

## Candidate handling and rollback

- **Keep candidates local:** Do not publish or upload local candidate directories or `SHA256SUMS`.
- **If a gate fails before acceptance:** A failed gate invalidates the candidate, not the git source history. Fix the cause in a new reviewed commit and rebuild fresh candidates from the new committed tree. Deleting a local candidate directory discards no credentials or installed product, though deletion still requires owner approval.
- **If a future published release must roll back:** After acceptance and publication, rollback follows the chosen distribution channel's owner-approved procedure, using `SHA256SUMS` to identify the exact artifact set to withdraw or replace.

Replacing an existing zsh `envctl` installation is governed by [the zsh cutover runbook](cutover.md). The owner's installation was cut over to the 0.4.0 candidate on 2026-12-14, before publication, and upgraded the same day to 0.4.1 by its versioned link; the public release reaches it later as an ordinary upgrade.

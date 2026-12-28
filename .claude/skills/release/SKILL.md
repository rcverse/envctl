---
name: release
description: Release envctl with the owner — propose the version and notes, run the release workflow, confirm its files on this Mac, publish behind the owner's approval, update the Homebrew tap, and check the public install routes.
disable-model-invocation: true
---

# Release envctl

The release workflow (`.github/workflows/release.yml`) owns the mechanics: guard, gates, two
builds compared byte for byte, the Linux headless-load rehearsal on GitHub's amd64 and arm64
machines, the Intel file's start on an Intel Mac, the draft release, and publication once the owner approves the `release` environment.
This skill owns the judgement around it and the steps that only this Mac can do: the private
acceptance scan, the local rebuild, and the Homebrew tap push. [The release runbook](../../../docs/maintainers/release.md)
is the reference; this skill walks it.

Every outward action — pushing `main`, a real workflow run, the tap push — waits for the owner's
yes, given after you have said what it will do. The owner approves the `release` deployment in
GitHub themselves; never approve it for them. Run envctl only against synthetic state; the owner's
shell holds live credentials.

## 1. Orient

Fetch, then find the last release tag (`git describe --tags --abbrev=0 origin/main`; none before
the first release) and list the commits on `origin/main` since it. Read `docs/deferrals.md` for
items due at a release.

Done when: the local `main` is clean and equal to `origin/main`, the `check` workflow is green on
that commit (`gh run list --workflow check.yml --commit "$(git rev-parse origin/main)"`),
and you hold the commit list since the tag.

## 2. Classify and propose the version

Mark each commit as an **observable change** (commands, flags, output, the operator skill, anything
README or the guides describe) or internal. Recommend the bump: patch for fixes and wording; minor
for new or changed observable behaviour, including any change an agent operator must adapt to
while the version is below 1.0; major is the owner's call. With nothing a user would notice,
recommend no release.

Draft the notes for people who use envctl, in README's voice: what changed for them, then the
install line `brew install rcverse/tap/envctl`. Keep them in `.harness/release-notes-X.Y.Z.md`;
the workflow adds the platforms, checksums, Go version and rehearsal facts beneath them.

Done when: the owner has approved the version and the notes, in one message that showed both.

## 3. Set the version and check the source

If the tree is not already at `X.Y.Z`, run `scripts/set-version X.Y.Z`, then both trusted suites
(`go test -count=1 ./...` and `go test -tags=acceptance -count=1 ./...`), and commit
`release: X.Y.Z`. Run the private acceptance scan over the tree and every commit that will be
pushed; its location and command are in `.harness/private-scan.md`, which is never copied into a
tracked file. If that note is missing, stop and ask the owner.

Push `main` with the owner's go-ahead, then wait for the `check` workflow.

Done when: `origin/main` holds the version commit, the private scan passed on it, and `check` is
green.

## 4. Run the workflow, to the draft

Look at whether the workflow itself changed since the last release tag:
`git diff --stat TAG origin/main -- .github/workflows/release.yml`. If that prints anything, or there is no
tag yet, do a dry run first. It reports checksums and keeps the binaries on the build and rehearsal runners.

```sh
gh workflow run release.yml -f version=X.Y.Z -f dry_run=true
gh run watch RUN --exit-status
```

Then, with the owner's go-ahead: `gh workflow run release.yml -f version=X.Y.Z -f dry_run=false`, and
watch it until the `publish` job waits for approval. Fix a failure in either run on `main` through
step 3 and run again.

Done when: the draft release `vX.Y.Z` exists and `publish` is waiting.

## 5. Confirm the draft on this Mac

1. Download the draft's files: `gh release download vX.Y.Z --dir DRAFT_DIR`.
2. Run the private acceptance scan over `DRAFT_DIR` as a release directory.
3. Rebuild from the release commit with the workflow's Go version (`GO_VERSION` in the workflow):
   `GOTOOLCHAIN=goGO_VERSION scripts/release-candidate REBUILD_DIR` from a clean checkout of that
   commit, then `diff -r DRAFT_DIR REBUILD_DIR`. Any difference stops the release.
4. Put the approved notes above the workflow's facts:
   `gh release edit vX.Y.Z --notes-file COMBINED_NOTES`.
5. Tell the owner that the `release` environment is waiting for their approval in the run's page,
   with its link and the results of 2 and 3.

Done when: the scan and the rebuild passed, the notes are in place, and the owner has the link.
If the owner declines, the draft stays a draft and no tag exists; delete the draft only with
their consent.

## 6. After publication: the tap

Confirm the release is published and immutable: `gh release view vX.Y.Z --json isDraft,isImmutable`.
Then, in the tap's checkout (`brew tap rcverse/tap`, then `brew --repository rcverse/tap`), pull,
download the published `SHA256SUMS`, and write the formula:

```sh
scripts/homebrew-formula X.Y.Z SHA256SUMS > "$(brew --repository rcverse/tap)/Formula/envctl.rb"
brew audit --strict --online rcverse/tap/envctl
brew style rcverse/tap/envctl
```

Show the owner the formula's diff, then commit and push to `rcverse/homebrew-tap` with their
go-ahead, using their own GitHub login. No stored key writes the tap.

Done when: `rcverse/homebrew-tap` holds the new formula and its audit passed.

## 7. Check the public routes

- `brew update`, then `brew upgrade envctl` (or `brew install rcverse/tap/envctl`), `brew test
  envctl` and `envctl --version`.
- Verify the formula’s Intel URL and checksum against the published `darwin_amd64` file.
- Check `brew uninstall envctl` on a disposable Mac installation. Compare the binary,
  config and synthetic Keychain item before and after. Uninstall removes the binary
  and preserves the config and the item. Leave the owner’s installation for their cutover.
- `go install github.com/rcverse/envctl@vX.Y.Z` into a scratch `GOBIN`, then its `--version`.
- `npx skills add rcverse/envctl --list` lists the `envctl` operator skill.
- A fresh clone of the tag rebuilds `SHA256SUMS` exactly, as [the runbook](../../../docs/maintainers/release.md#reproduce-a-release) shows.

Done when: every route reports `X.Y.Z`. A failure found now is fixed forward as the next patch
release; a published release is never replaced. Update `docs/deferrals.md` with anything this
release left open, and commit it.

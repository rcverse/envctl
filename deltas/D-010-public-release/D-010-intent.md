# D-010 — intent
D-010-public-release · depth: normal · 2026-12-14 · source: the ask, with the ledger's first-public-release items

## What
Take envctl public: a public GitHub repository under the name `envctl`, a first numbered release
whose binaries anyone can download and verify, and a Homebrew tap so a Mac user installs it with
`brew install`.

## Why
envctl exists only on the owner's machine. The owner runs 0.4.1 from a local build, the repository
has no remote and nothing is published. The ledger has parked every release question until this
moment: the release number and distribution route, signing, private security reporting, where the
private acceptance scan lives, a fresh Linux rehearsal of the binaries that ship, and the README's
`npx skills` route. A public release tests the product's riskiest assumption, that developers will
adopt human-in-the-loop entry, and it lets the owner's own installation update like anyone else's.

## What changes for the user
Before: envctl can only be built from a source checkout that nobody else has. After: a Mac user runs
one Homebrew command and gets a version-matched binary. A Linux user downloads the read-only binary
from the release page. Anyone can check every download against published checksums and a rebuild
from the tagged source. Security reports have a private route. The owner's own envctl comes from the
same tap.

# Zsh cutover runbook

This runbook guides replacing an installed zsh `envctl` with the Go version. It does not perform any step on its own: every step that touches real credentials, the installation or the zsh repository waits for **explicit owner approval**.

## Preconditions

Do not start cutover while any of these four conditions is unmet:

1. The owner has accepted a release candidate after all gates in [the release runbook](release.md). The final release number, distribution channel and publication are not preconditions: a public release reaches the installation later as an ordinary upgrade.
2. The real Linux headless-load rehearsal has passed on that candidate's exact `SHA256SUMS` checksum.
3. The full conformance matrix (`conformance/matrix.tsv`), including every approved adaptation, has been reviewed.
4. A current, human-created encrypted backup of live state exists, made with the zsh tool, and a names-only `envctl restore ARCHIVE --dry-run` with the candidate lists every live name as identical. **Warning:** the backup stamp checks only names and delivery policies—it does not prove that stored values match recent rotations.

## Ordered human decisions and steps

1. **Approve the authoritative boundary.**
   Confirm which binary, shell hook, and operator skill will be authoritative. Keep the existing zsh installation intact and recoverable until live Go verification succeeds.
2. **Rehearse end-to-end on synthetic state.**
   Install the accepted candidate into a disposable `PATH` directory and disposable home (`ENVCTL_DIR`, `ENVCTL_SERVICE`). Verify `--version`, `--help`, `doctor`, operator-skill parity, `run --only`, `backup`, `restore`, Linux `load`, and the sequence switch → Go write → rollback. Never point this rehearsal at the live Keychain service.
3. **Adopt the live store in place.**
   The Go version reads the zsh tool's Keychain entries and names file directly, so no value is copied or re-entered. Before the switch, compare the value each version delivers for every name, printing only `same` or `different`, and save copies of the names file, the backup state and the `PATH` link target. The Go version's first write converts the names file to its versioned format, which the zsh tool cannot read; the saved copy is the way back.
4. **Approve installation replacement.**
   Copy the accepted binary to a versioned location and point the `PATH` entry at it. The shell line `eval "$(envctl export)"` works for both versions and stays as it is. Install the version-matched operator skill after showing its dry run (`envctl skill --dry-run`, or the preview of the skill manager in use). **Warning:** if foreign skill content exists at a target path, replacing it requires a fresh dry run and separate explicit `--force` approval.
5. **Verify live operation with names only.**
   Run `envctl --version`, `envctl list`, and `envctl doctor`, checking names and policies without printing secret values, and test one owner-selected child command with `envctl run --only NAME -- ...`. Then run everyday use with one synthetic credential—enter, rotate, hide, show again, back up, remove—checking a fresh shell, `list` and `doctor` after each step, and drill one real rollback and switch forward.
6. **Record completion—or roll back.**
   Record the accepted binary's `SHA256SUMS` checksum, installation paths, and outcome. Never declare cutover complete over failed or partially verified checks.
7. **Retire the zsh repository after the owner accepts the live installation.**
   Rename it first, then archive it, then point the zsh checkout's remote at the new name. Keep the zsh tool, its checkout and the recovery copies on disk.

## Recovery route: deliberate real-credential migration from an archive

On a machine without the live store, or after losing it, credentials come back by intentional import of an encrypted archive—a separate owner decision. Preview each archive first:

```sh
envctl restore ARCHIVE --dry-run
```

**Before applying:** zsh `v1` records have no Go delivery policy, so `restore` imports every record as **export-visible**. Review every imported name and run `envctl hide NAME` where shell export is too broad. Never paste values into chat, commands, or agent-visible terminals.

## Rollback

Keep the zsh checkout, prior binary, prior operator-skill targets, and recovery archives intact until the owner explicitly accepts the live Go installation so a rollback stays clean and non-destructive.

If any live verification check fails:

1. Stop all new mutations immediately.
2. Restore the previous `PATH` entry and shell hook in `~/.zshrc`, and in the same step restore the pre-switch names file. Once the Go version has written the names index, the zsh tool cannot read it and exports nothing, so a new shell would get no credentials from the `PATH` entry alone.
3. Restore any previous operator-skill targets from their named recovery locations.
4. Run a fresh `envctl restore ARCHIVE --dry-run` before attempting any credential recovery.
5. Never delete old credentials, local state, or history to make an incomplete cutover look finished.

Retiring the old zsh product is a separate owner decision made only after all release, Linux, and migration evidence is complete—not merely because a development build works.

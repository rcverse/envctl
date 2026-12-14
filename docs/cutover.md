# Zsh cutover runbook

This runbook **does not perform** cutover, migrate real credentials, replace an installed zsh `envctl`, rename or archive the zsh repository, or publish envctl. Every one of those steps waits for **explicit owner approval** after a release candidate is accepted.

## Preconditions

Do not start cutover while any of these five conditions is unmet:

1. The owner has accepted a release candidate after all gates in [the release runbook](release.md).
2. The real Linux headless-load rehearsal has passed on that candidate's exact `SHA256SUMS` checksum.
3. The full conformance matrix (`conformance/matrix.tsv`), including every approved adaptation, has been reviewed.
4. The clean-repository migration has been accepted, and separate owner decisions exist for the final release number, repository host and distribution channel.
5. A current, human-created encrypted backup of live state exists and its coverage has been reviewed. **Warning:** the backup stamp checks only names and delivery policies—it does not prove that stored values match recent rotations.

## Ordered human decisions and steps

1. **Approve the authoritative boundary.**
   Confirm which binary, shell hook, and operator skill will be authoritative. Keep the existing zsh installation intact and recoverable until live Go verification succeeds.
2. **Rehearse end-to-end on synthetic state.**
   Install the accepted candidate into a disposable `PATH` directory and disposable home (`ENVCTL_DIR`, `ENVCTL_SERVICE`). Verify `--version`, `--help`, `doctor`, operator-skill parity, `run --only`, `backup`, `restore`, and Linux `load`. Never point this rehearsal at the live Keychain service.
3. **Approve and perform intentional real-credential migration (separate decision).**
   Preview each intentionally imported zsh `envctl-backup v1` archive first:

   ```sh
   envctl restore ARCHIVE --dry-run
   ```

   **Before applying:** zsh `v1` records have no Go delivery policy, so `restore` imports every record as **export-visible**. Review every imported name and run `envctl hide NAME` where shell export is too broad. Never paste values into chat, commands, or agent-visible terminals. This is manual, intentional import—not an automatic migration step.
4. **Approve repository location and zsh retirement naming.**
   Choose the new Go repository location and any rename or archive plan for the zsh repository. Record the chosen names and keep a recoverable zsh checkout before changing anything.
5. **Approve installation replacement.**
   Place the accepted binary in the chosen `PATH` directory, deliberately update the shell hook in `~/.zshrc`, and run `envctl skill --dry-run` before installing the version-matched operator skill. **Warning:** if foreign skill content exists at a target path, replacing it requires a fresh dry run and separate explicit `--force` approval.
6. **Verify live operation with names only.**
   Run `envctl --version`, `envctl list`, and `envctl doctor`, checking names and policies without printing secret values. Then test one owner-selected child command with `envctl run --only NAME -- ...`.
7. **Record completion—or roll back.**
   Record the accepted binary's `SHA256SUMS` checksum, installation paths, and migration outcome. Never declare cutover complete over failed or partially verified checks.

## Rollback

Keep the zsh checkout, prior binary, prior operator-skill targets, and recovery archives intact until the owner explicitly accepts the live Go installation so a rollback stays clean and non-destructive.

If any live verification check fails:

1. Stop all new mutations immediately.
2. Restore the previous `PATH` entry and shell hook in `~/.zshrc`, and in the same step restore the pre-switch names file. Once the Go version has written the names index, the zsh tool cannot read it and exports nothing, so a new shell would get no credentials from the `PATH` entry alone.
3. Restore any previous operator-skill targets from their named recovery locations.
4. Run a fresh `envctl restore ARCHIVE --dry-run` before attempting any credential recovery.
5. Never delete old credentials, local state, or history to make an incomplete cutover look finished.

Retiring the old zsh product is a separate owner decision made only after all release, Linux, and migration evidence is complete—not merely because a development build works.

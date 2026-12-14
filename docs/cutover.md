# Zsh cutover runbook

This runbook guides replacing an installed zsh `envctl` with the Go version. It does not perform any step on its own: every step that touches real credentials, the installation or the zsh repository waits for **explicit owner approval**. The owner's own cutover is complete; [its record](#record-the-owners-cutover-2026-12-14) is at the end.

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

## Record: the owner's cutover, 2026-12-14

- **Route:** the Go version adopted the live store in place — the same Keychain service `envctl` and state directory `~/.config/envctl` — so no value was copied or re-entered.
- **Installed binary:** development version 0.4.0, `envctl_0.4.0_darwin_arm64`, SHA-256 `e0251d8cdf62cea3c424c3d31f8ccdf6d821063166bd0f8ab0d50c7202955bb8`, copied to `~/.local/share/envctl/bin/envctl-0.4.0`; `~/.local/bin/envctl` links to it. The `~/.zshrc` export line is unchanged.
- **Before the switch:** a zsh backup of every live credential, a names-only Go dry run of it listing every name as identical, and a value-parity check reporting `same` for every name.
- **After the switch:** a fresh login shell exports the same names; `list`, `doctor` and `run --only` pass; a Go backup covers every name; the version-matched operator skill is installed with `npx skills`.
- **Everyday-use run and rollback drill:** on the live installation, one synthetic credential was entered in the fresh-terminal window, added and rotated by restore, hidden, shown again, delivered with `run --only` and `run`, backed up, dry-run restored and removed, with every check passing; a real rollback to the zsh tool and switch forward each left a fresh shell with every credential; the state and recovery files ended byte-identical to their state before the run.
- **Retirement:** the zsh repository is renamed `envctl-zsh` and archived on GitHub, and the zsh checkout's remote follows it. The zsh tool, its checkout, the recovery snapshot in `~/.local/share/envctl/cutover-recovery` and the backup archives stay on disk.
- **The way back:** point `~/.local/bin/envctl` at the zsh tool and, in the same step, copy `~/.local/share/envctl/cutover-recovery/names` over `~/.config/envctl/names`, with no envctl command running; then open a fresh shell. Credentials added through the Go version since the cutover stay in the Keychain and must be listed in that file again.


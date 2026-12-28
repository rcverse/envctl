# Zsh cutover runbook

This runbook guides replacing an installed zsh `envctl` with the Go version. It does not perform any step on its own: every step that touches real credentials, the installation or the zsh repository waits for **explicit owner approval**. The owner's own cutover is complete; [its record](#record-the-owners-cutover-2026-12-14) is at the end.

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

## Record: the owner's cutover, 2026-12-14

- **Route:** the Go version adopted the live store in place — the same Keychain service `envctl` and state directory `~/.config/envctl` — so no value was copied or re-entered.
- **Installed binary:** development version 0.4.0, `envctl_0.4.0_darwin_arm64`, SHA-256 `e0251d8cdf62cea3c424c3d31f8ccdf6d821063166bd0f8ab0d50c7202955bb8`, copied to `~/.local/share/envctl/bin/envctl-0.4.0`; `~/.local/bin/envctl` linked to it. The `~/.zshrc` export line is unchanged.
- **Upgrade:** the same day the link moved to development version 0.4.1, `envctl_0.4.1_darwin_arm64`, SHA-256 `c42b0990f0cdb3a33da5f68174bb61c5986cf0d05e18a5a9eab6074f5a421b26`, at `~/.local/share/envctl/bin/envctl-0.4.1`; 0.4.0 stays beside it, one link away.
- **Before the switch:** a zsh backup of every live credential, a names-only Go dry run of it listing every name as identical, and a value-parity check reporting `same` for every name.
- **After the switch:** a fresh login shell exports the same names; `list`, `doctor` and `run --only` pass; a Go backup covers every name; the version-matched operator skill is installed with `npx skills`.
- **Everyday-use run and rollback drill:** on the live installation, one synthetic credential was entered in the fresh-terminal window and removed; another was added and rotated by restore, hidden, shown again, delivered with `run --only` and `run`, backed up, dry-run restored and removed, with a fresh shell, `list` and `doctor` checked after every step; a real rollback to the zsh tool and switch forward each left a fresh shell with every credential; the state and recovery files ended byte-identical to their state before the run.
- **Retirement:** the zsh repository is renamed `envctl-zsh` and archived on GitHub, and the zsh checkout's remote follows it. The zsh tool, its checkout, the recovery snapshot in `~/.local/share/envctl/cutover-recovery` and the backup archives stay on disk.
- **The way back:** point `~/.local/bin/envctl` at the zsh tool and, in the same step, copy `~/.local/share/envctl/cutover-recovery/names` over `~/.config/envctl/names`, with no envctl command running; then open a fresh shell. Credentials added through the Go version since the cutover stay in the Keychain and must be listed in that file again.


## Record: the owner’s Homebrew upgrade, 2026-12-21

- **Installed binary** — Homebrew envctl 0.5.0, resolved through `/opt/homebrew/bin/envctl` in a fresh login zsh. The installed binary matches the published Apple silicon SHA-256.
- **Verification** — Comparison of fresh login shells before and after found the same ten loaded credential names and identical saved names and delivery scopes. `envctl doctor` exited zero with four healthy checks and no warnings. The startup hook, store and operator skill were untouched.
- **Rollback** — The old 0.4.1 link is saved as `~/.local/bin/envctl.pre-homebrew`. Move it back to `~/.local/bin/envctl` and open a fresh shell to use the previous binary again.
- **Operator skill** — With separate approval, installed the v0.5.0 skill from `rcverse/envctl` through `npx skills`. The default branch and v0.5.0 tag pointed to the same commit. The shared copy and Claude’s link matched `envctl skill --print` byte for byte, and `npx skills update envctl --global` fetched the source and reported the skill up to date.

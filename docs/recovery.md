# Backup, recovery and Linux consumption

Archives are the human-operated recovery and portability boundary. Agents never execute these
commands or read, copy or transmit archive and identity files. Use synthetic values when rehearsing.

## Create an encrypted backup

```sh
envctl backup
envctl backup --only API_TOKEN,DATABASE_URL
envctl backup --output "$HOME/Documents/envctl-recovery.age"
```

By default, backup reads every indexed credential, including hidden credentials, from one consistent
snapshot. It asks for a masked, matching passphrase twice in your real terminal. Use a strong
generated passphrase from a password manager. Cancellation, mismatch, empty entry and timeout leave
the previous output and backup stamp unchanged.

For recipient-only encryption without a passphrase prompt:

```sh
envctl backup --output "$HOME/Documents/envctl-recovery.age" --recipient "$AGE_RECIPIENT"
```

Repeat `--recipient` for multiple recipients. Recipient mode works with `--no-interaction`; it does
not make the operation agent-safe. Envctl uses in-process age encryption and writes the archive
atomically with mode 0600. No external `age` executable is required.

A successful backup records its archive time and exact name-and-policy coverage. Backup coverage
values are not checked: rotating a value without changing its name or policy does not make the stamp
stale, so use archive dates and your own recovery rehearsal to judge value freshness.

## Preview and apply a restore

Always start with a dry run:

```sh
envctl restore ARCHIVE --dry-run
```

The names-only plan classifies each record as add, skip or conflict. Restore never deletes
credentials or index entries absent from the archive. Unresolved conflicts print the full plan and
stop before writes, including during a dry run.

Resolve conflicts deliberately:

```sh
envctl restore ARCHIVE --dry-run --overwrite API_TOKEN
envctl restore ARCHIVE --dry-run --keep DATABASE_URL
envctl restore ARCHIVE --overwrite API_TOKEN --keep DATABASE_URL --yes
```

Bare `--overwrite` permits every conflict; a named selection permits only the listed names. The
attended application also offers a keep-first menu. Application requires confirmation or `--yes`.
Identity decryption with `--identity PATH` works headlessly; otherwise a real terminal asks for the
passphrase once. `--no-interaction` requires both `--yes` and `--identity`.

Restore verifies each write and reports added, skipped, overwritten, kept and failed items. A partial
failure is not a successful restore; re-run the dry run before retrying. Dry runs, conflict stops and
partial failures do not change the backup stamp.

## Migrate a zsh v1 archive

Restore accepts both Go `envctl-backup v2` and zsh `envctl-backup v1` archives. Validate and preview
the old archive exactly as above:

```sh
envctl restore ZSH_ARCHIVE --dry-run
```

A zsh v1 record has no Go delivery policy, so restore imports it as export-visible. Review every
name and use `envctl hide API_TOKEN` afterwards where that delivery is too broad. Go v2 archives
preserve hidden and export-visible policy. New backups always use v2.

This is archive import, not zsh product cutover. It does not migrate live credentials, rename the
old repository or replace an installed zsh envctl.

## Load on Linux without write-back

Linux supports read-only archive consumption, not credential management. Download the release
binary for the machine's architecture and verify it against the release's `SHA256SUMS`, as the
[README](../README.md#1-install-the-binary) shows, or build envctl from source. No Keychain, envctl
configuration state or external `age` executable is needed for loading.

Use a recipient-encrypted archive and its age identity file:

```sh
envctl load --identity PATH ARCHIVE
eval "$(envctl load --identity PATH ARCHIVE)"
envctl load --identity PATH --only API_TOKEN ARCHIVE
```

Load validates the whole archive before printing sorted, eval-safe exports. Only export-visible
records enter stdout; hidden records never enter this boundary. Unknown or hidden explicit
selections warn and are skipped. Corrupt input, a wrong identity and invalid records fail with empty
stdout. Loading does not write back to macOS, the Keychain, the names index or the backup stamp.

Passphrase-protected archives can also be loaded with `envctl load ARCHIVE` in a real terminal. On
headless Linux, use the identity form. Exported values are visible to the consuming shell and its
programs; protect terminal logs and process environments accordingly.

Real Linux headless-load execution is a release gate: each release's Linux binaries pass it before
publication, and the release notes list the checksums rehearsed. A cross-built binary alone is not
runtime evidence.

## Check recovery health

```sh
envctl doctor
```

Doctor reports missing or stale name-and-policy coverage and never repairs state. A missing,
malformed or unreadable coverage stamp is a warning; Keychain/index inconsistency and a malformed
index are failures. Restore or re-enter credentials only after reviewing the specific remedy and its
effect.

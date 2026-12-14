# D-008 — spec
D-008-cutover-fixes · governed by: D-008-intent.md · depth: normal · 2026-12-14

## Delivers
The rough edges the cutover exposed are gone: passphrase prompts edit like `age`'s own, backups
encrypt to post-quantum `age` keys, `doctor` recognises a guarded shell line, a dry-run restore needs
no `--yes`, and the skill installer accepts a relative link to the same copy. The owner's installation
runs the resulting development version 0.4.1, reached by its versioned link.

## Depth
Normal — five small independent fixes and one upgrade; no stage needs its own contract. Owner confirmed normal, 2026-12-14.

## Acceptance
1. **Passphrase editing.** At every masked passphrase prompt (`backup`, `restore`, `load`), the
   terminal's own line-kill, word-erase and erase characters — by default Ctrl-U, Ctrl-W and Delete —
   clear what was typed, erase the previous word, and erase the last character (a whole multi-byte
   character when the terminal reads UTF-8), and Ctrl-H erases the last byte, so the same keystrokes
   give the same passphrase as at `age`'s own prompt. Ctrl-C and Ctrl-D cancel as before.
2. **Terminal restored on signals.** When a passphrase prompt ends by SIGTERM or SIGHUP, the
   terminal is back in its normal mode, echo included, and nothing is written.
3. **Post-quantum recipients.** `backup --recipient` accepts post-quantum (`age1pq1…`) recipients as
   well as classic ones, and `restore` and `load` open the archive with the matching identity file.
   One backup that names both kinds is refused before any archive or stamp is written, with a message
   saying the kinds cannot be mixed. Classic-recipient and passphrase archives behave as before.
4. **Guarded shell line.** `doctor` reports the shell export hook present when `~/.zshrc` runs
   `eval "$(envctl export)"` on an uncommented line, alone or after a guard such as
   `command -v envctl >/dev/null 2>&1 &&`. A commented-out line still counts as missing.
5. **Dry-run restore without interaction.** `restore ARCHIVE --dry-run --no-interaction --identity
   PATH` prints the plan without `--yes`. Applying without interaction still requires `--yes`.
6. **Relative skill links.** `envctl skill --dry-run` reports a target that is a symlink resolving
   to the installed copy as `current`, whether the link is relative or absolute; a link that resolves
   elsewhere still reads `would_replace`.
7. **Version and gates.** The binary and the operator skill's metadata read 0.4.1. Two candidate
   builds from the committed tree match byte for byte, and every mechanical release gate passes.
8. **Upgrade.** On the owner's go-ahead, 0.4.1 is placed beside 0.4.0 in the versioned folder and
   the `PATH` link moves to it. A fresh shell gets every credential, `list` and `doctor` agree with
   the Keychain, `doctor` shows no hook warning, and the operator skill is added again with
   `npx skills` from the local checkout at version 0.4.1. 0.4.0 stays on disk as the one-link way
   back.
9. **Records.** `docs/deferrals.md` crosses off the six items this delta settles; the docs that name
   the owner's installed version and checksum name 0.4.1's. No record names a real credential or an
   absolute home path.

## Non-goals
- Publication, any push, the Go repository on GitHub, release acceptance and the real Linux
  headless-load rehearsal — the going-public delta.
- The README's `npx skills` route and the rollback-helper follow-ups — they keep their recorded moments.
- New commands, flags or output beyond what the criteria name.
- Any change to the store format, the Keychain service, the state directory or the shell line.

## Touched seams
- Passphrase entry (the masked prompt shared by backup, restore and load).
- Archive encryption: backup recipients.
- `doctor`'s installation checks.
- `restore` option rules.
- Operator-skill installation: target inspection.
- Version metadata: the binary and the operator skill.
- The owner's installation: the versioned folder, the `PATH` link, the skill homes.
- Truth files: `docs/deferrals.md`, `docs/product.md`, `docs/cutover.md`, `docs/release.md`.

## Decisions
1. **`age`'s prompt is the reference.** Line editing follows the keys a terminal's normal line
   discipline gives `age`'s own prompt, so a passphrase made at one prompt opens at the other.
2. **No mixed recipient kinds.** One archive takes classic or post-quantum recipients, never both:
   `age` refuses the mix because the classic key would leave the file open to a future quantum
   attack; envctl says so as a usage error before writing.
3. **The hook check reads what a line runs, not its shape.** A guard before the export call keeps
   shells working when envctl is absent, so it counts.
4. **A dry run is not a write**, so it needs no write confirmation.
5. **0.4.1 is a development version.** The release number stays with the going-public delta.
6. **Upgrade by the versioned link.** 0.4.1 sits beside 0.4.0 and the link moves; both read the same
   store, so the way back is moving the link again.
7. **The Linux rehearsal waits for the release candidate.** The owner's installation is macOS; the
   release gate re-runs the Linux headless-load rehearsal on whatever candidate is published.

## Deferrals
- Linux headless-load rehearsal on a changed Linux binary — the first public release.
Ledger: settled — Passphrase line editing; Terminal restoration on unhandled signals; Post-quantum age
recipients; Guarded shell hook in `doctor`; Dry-run restore without interaction; Relative skill links.
Postponed — Release versioning and distribution route (going public); Rollback after Go changes
(before any return to the zsh tool). None other due.

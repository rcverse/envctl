# D-008 cutover-fixes — closed 2026-12-14
normal · opened 2026-12-14 · 2 slices ·
full record: tag `archive/D-008` (`git show archive/D-008:deltas/D-008-cutover-fixes/D-008-status.md`)

**Delivered.** The flaws met at the cutover are fixed: the passphrase prompt edits as `age`'s does and
survives signals, backups take post-quantum `age` recipients, `doctor` recognises a guarded export
line, a dry-run restore needs no `--yes`, and the skill installer accepts a link that reaches the
installed copy. The owner's installation runs development version 0.4.1 by its versioned link.

**How it went.** The five fixes landed test-first in one slice. The Codex milestone review found
gaps in four — signal windows and queued input, a hybrid `load` test, comments and quotes fooling the
hook check, link text instead of link destination — and showed that `age`'s prompt erases one byte
for Ctrl-H, which amended A1 so the prompt follows the terminal's own editing characters. The
repaired build replaced the first 0.4.1 on the owner's machine; a cross-check against `age`'s own
prompt and the owner's Ctrl-U check confirmed it.

**Where the results live.** `docs/product.md` (backup and the prompt); `docs/cutover.md` (the
upgrade record and checksum); `docs/deferrals.md` (six entries crossed off, read-only lock path
added); `docs/security.md` and `docs/release.md`.

**Left out.** Going public, including the Linux rehearsal on 0.4.1, and the human-facing rewrite of
attended output the owner asked for at acceptance — both for later deltas.

# D-009 attended-output — closed 2026-12-14
normal · opened 2026-12-14 · 2 slices ·
full record: tag `archive/D-009` (`git show archive/D-009:deltas/D-009-attended-output/D-009-status.md`)

**Delivered.** Attended plans, receipts and warnings lead with the outcome and show names,
paths and actions in everyday language. Restore shows the full plan before conflict choices and
explains the actual results. Plain and explicit machine output retain their contract.

**How it went.** The owner chose the outcome-first layout and accepted seven before-and-after
captures from the compiled binaries in place of an independent agent review. Both trusted Go
suites passed. Forty-seven synthetic CLI comparisons against 0.4.1 matched stdout, stderr and exit
status exactly. The source manifest check caught the restore view and delta records missing from
the file list, and the manifest was brought into line with the tree.

**Where the results live.** `docs/product.md` §Current implementation, `docs/design.md` §Design
grammar and `docs/deferrals.md`. The tag holds the intent, contract, plan and acceptance record.

**Left out.** Product installation and release, along with the deferred changes to restore
selection, store locking, backup naming and installer safeguards.

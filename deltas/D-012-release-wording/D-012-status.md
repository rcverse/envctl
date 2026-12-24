# D-012 — log
D-012-release-wording · opened 2026-12-24

- 2026-12-24 · brief approved · next: harness-build
- 2026-12-24 · review: delta — fresh Opus — contract: 0 must-fix, 4 noted; critic (a security auditor): 1 must-fix, 1 noted; all repaired in T5, the trial's small difference reported to the owner as it is
- 2026-12-24 · settled: after a program prints a key, the agent does not run it with a key again until it stops printing one — otherwise the replacement key would leak the same way
- 2026-12-24 · settled: if the output does not say which key it shows, the agent lists the keys it passed and does not look for a match — looking would mean reading values
- 2026-12-24 · settled: the agent skips the old-copy reminder when the user says the copy is already gone — it would be untrue
- 2026-12-24 · acceptance: approved at 76abcb2 — "accept"
- 2026-12-24 · close: delta — ready to merge

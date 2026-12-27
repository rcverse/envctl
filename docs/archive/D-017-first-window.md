# D-017 First window — closed 2026-12-27

Normal depth · opened 2026-12-27. The complete record is at the tag `archive/D-017`. Use
`git show archive/D-017:deltas/D-017-first-window/D-017-status.md` for the log, and `git log archive/D-017` for each
task's evidence.

**Delivered.** While `set`, `ask` or `peek` waits for its new window, what is typed or pasted in the first one is hidden and dropped, and one line
says so. Ctrl-C works after a long paste too, and stopping the command leaves no temporary folder behind.

**How it went.** The brief did not change. Taking over a terminal for a moment also takes over what the terminal did by itself: the first version
kept commands that were already waiting, and so ran them after Ctrl-C, which used to drop them. The security review found that and two
more faults that had to be repaired, and each is a test. Codex's provider stopped its review, so a fresh Opus reviewer did it. The repairs were
proved by their own tests and had no second review. The owner accepted without a report on the try-out in real windows.

**Where the results live.** See [product](../product.md#current-implementation) and [design](../design.md#the-users-own-terminal).
`scripts/compare-plain` and `scripts/plant-faults` joined the repository here.

**Left out.** A window that opens after a very early Ctrl-C, the short moments in which typing still shows, and Ctrl-Z after a forced kill have
their due moments in [deferrals](../deferrals.md#screens). Importing `.env` files is
[there too](../deferrals.md#your-keys-in-one-place).

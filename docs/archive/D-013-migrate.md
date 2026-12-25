# D-013 Migrate — closed 2026-12-25

Normal depth · opened 2026-12-25. The complete record is at the tag `archive/D-013`. Use
`git show archive/D-013:deltas/D-013-migrate/D-013-status.md` for the log, and `git log archive/D-013` for each
task's evidence.

**Delivered.** `envctl migrate` moves keys from zsh startup files into the Keychain: the user chooses keys and
scopes on one screen, and agrees separately to the copy and to the removal. `--undo` puts lines back. envctl compares
each key with the running terminal before a move, and says in a new terminal whether moved keys load.

**How it went.** The brief held throughout. Two reviews found many ways in which zsh does more than its files show.
When the owner asked how to make it robust, a folder loaded in a loop turned out to bring back an old key without a
word. Real terminals became the check, where each round had added one more rule to the reading. A third review then
showed an old terminal vouching for an old key, so the terminal must be newer than the files. Loading the machine while
capturing the screen exposed lost rows in the choosing list on a slow terminal.

**Where the results live.** See [product](../product.md), [design](../design.md) and the decision
[to edit startup files without running them](../decisions/2026-12-25-edit-startup-files-in-place.md).

**Left out.** Project `.env` files, by decision. Other shells, `ZDOTDIR` and the reviews' remaining notes have their due
moments in [deferrals](../deferrals.md#moving-keys-from-startup-files). Publishing follows with `/release`.

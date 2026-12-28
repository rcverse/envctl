# D-019 Project scan — closed 2026-12-28

Normal depth · opened 2026-12-27. The complete record is at the tag `archive/D-019`. Use
`git show archive/D-019:deltas/D-019-project-scan/D-019-status.md` for the log, and `git log archive/D-019` for each
task's evidence.

**Delivered.** `envctl scan FOLDER` finds the keys that several projects share in their `.env` files, saves each chosen one once, and lists every line that
still has a copy. It changes no project file. The home page offers it to someone with no keys.

**How it went.** The brief held from start to end. The reader of `.env` lines first listed what is wrong with a line, and three reviews each found new forms
that got past it. Turned round, to accept only what is surely plain, it held against 12,000 random files read by ten real programs beside it. A review also found
that macOS's Keychain tool runs the rest of a long value as a second command, so every command that saves a key refuses one over about 4,000 characters. At the
owner's try two lines were opaque. The plainer words were then true in fewer cases than the old ones, and one told the user to replace a saved key, until a
last review and its repairs.

**Where the results live.** See [product](../product.md#current-implementation), [design](../design.md#design-grammar),
[where values are stored](../security.md#where-values-are-stored), [everyday use](../usage.md#keys-in-your-projects-env-files) and the decision to
[read a project's `.env` files](../decisions/2026-12-27-read-project-env-files.md).

**Left out.** Removing old lines, `.envrc` files, a list for scripts, and a download that counts as several projects are in
[deferrals](../deferrals.md#your-keys-in-one-place). Plain words on every other surface are the work of D-020.

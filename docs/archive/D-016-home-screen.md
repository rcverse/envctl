# D-016 Home screen — closed 2026-12-27

Normal depth · opened 2026-12-26. The complete record is at the tag `archive/D-016`. Use
`git show archive/D-016:deltas/D-016-home-screen/D-016-status.md` for the log, and `git log archive/D-016` for each
task's evidence.

**Delivered.** `envctl` alone shows the keys, what needs attention and what to do next, and does the step the user chooses. The first help
page is short, a mistyped command gets a suggestion, and envctl's colours can be read on a white background.

**How it went.** The owner chose a page with a menu from three screens they could play, and the brief did not change. Reading the
terminal's background was the hard part: envctl then shares the keyboard with the user, and the first design showed a hidden passphrase and
handed lines to the shell out of order. Two security reviews and the final one found 29 problems. The worst was in the menu itself, where a pasted key reached
the shell from its first "q". Those findings are tests now. The owner played a newcomer who has to make a backup, and accepted.

**Where the results live.** See [product](../product.md#current-implementation) and [design](../design.md#design-grammar), which
holds the home page, both sets of colours and the rules for what is typed early.

**Left out.** Typing in the first window while the entry window is open comes next. That, theme settings, a screen that stays open and the older words
in each command's help have their due moments in [deferrals](../deferrals.md#your-keys-in-one-place). Publishing follows with `/release`.

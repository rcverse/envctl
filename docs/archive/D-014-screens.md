# D-014 Screens — closed 2026-12-25

Normal depth · opened 2026-12-25. The complete record is at the tag `archive/D-014`. Use
`git show archive/D-014:deltas/D-014-screens/D-014-status.md` for the log, and `git log archive/D-014` for each
task's evidence.

**Delivered.** One run of envctl on a terminal is one page: one title, one grid, lists in columns, and everyday words
that say what will happen and what did not. The entry and peek windows, the website, the clips and the guides follow it.

**How it went.** The owner's complaint about one screen led to a capture of every screen of 0.6.0, and the causes
found there shaped the work: each step drew its own page, and nobody owned the space. The owner chose plain words over
signs after playing a demo. The brief changed once, at acceptance: the agent skill had to name the window's new labels,
so six lines of `envctl skill --print` differ from 0.6.0. A security review found that a signal just after Enter could
leave a peeked fragment on the screen. The final review found small screen faults that the layout check could not see,
so the check learnt them too.

**Where the results live.** See [design](../design.md#design-grammar) for the page's rules and
[product](../product.md) for who the screens are for.

**Left out.** The older words in help and plain output, and four smaller notes, have their due moments in
[deferrals](../deferrals.md#screens). Publishing follows with `/release`.

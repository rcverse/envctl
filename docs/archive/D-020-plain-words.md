# D-020 Plain words — closed 2026-12-28

Normal depth · opened 2026-12-28. The complete record is at the tag `archive/D-020`. Use
`git show archive/D-020:deltas/D-020-plain-words/D-020-status.md` for the log, and `git log archive/D-020` for each
task's evidence.

**Delivered.** Every screen, message, help page, guide, the README, the website and what the skill has an agent say follow one rule for words, for someone who has never set
up a secrets manager. The README opens on installing and is complete by itself; the website shows what envctl is, why and how it feels. The guides have a list, a first-key page,
and pages of their own for moving keys and for scripts.

**How it went.** The brief changed twice, each time by the owner: the README and the website got different jobs and envctl stays a command-line tool, and at acceptance the README took the
usual shape, with installing first. Two fresh readers got lost in 14 places, and a third gave the right answers after the repairs. Three reviews found 15 must-fix faults, all in words that promised more
than envctl does, or told a reader to do something harmful: one piece of advice, followed to its end, emptied the list of names.

**Where the results live.** See [words for the reader](../design.md#words-for-the-reader), the [page map](../design.md#public-documentation), [the guides](../README.md),
[the website's design](../maintainers/website-design.md), the [glossary](../context.md) and the decision to [stay a command-line tool](../decisions/2026-12-28-stays-a-command-line-tool.md).

**Left out.** The older words in messages that scripts read, a translation, and the delta on security, which is next, are in [deferrals](../deferrals.md).

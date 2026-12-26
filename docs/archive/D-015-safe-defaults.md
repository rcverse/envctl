# D-015 Safe defaults — closed 2026-12-26

Normal depth · opened 2026-12-26. The complete record is at the tag `archive/D-015`. Use
`git show archive/D-015:deltas/D-015-safe-defaults/D-015-status.md` for the log, and `git log archive/D-015` for each
task's evidence.

**Delivered.** The work for 0.8.0. A key that a program prints reaches an agent as `[NAME masked]`. A new key starts on Command
and is pasted once, with a count of its characters. envctl works where it cannot write its own folder, knows when a backup holds
an older value, and can give a program a saved key under another name.

**How it went.** The brief came from a comparison of envctl with other tools and did not change. The build ran overnight. The hard
part was a program that keeps running after `run` returns, which is why a second process masks the output. The security
review found that part of a key could slip through as a program ended, and that a caller could be kept waiting. The final review
found that a program which leaves at once lost output, and that directions from the 0.7.0 skill led to Shell. All were repaired.
At the walkthrough the owner could hardly read the details in Ghostty: the theme's grey was close to the background, so
with basic colours details take the terminal's own text colour.

**Where the results live.** See [product](../product.md#current-implementation), [design](../design.md#the-users-own-terminal), and the
decisions on [masked output](../decisions/2026-12-26-masked-program-output.md) and
[value changes](../decisions/2026-12-26-value-changes-without-digests.md).

**Left out.** Masking for an agent in a terminal of its own, changed forms of a key, the home screen, pale colours on white and
`.env` import have their due moments in [deferrals](../deferrals.md#your-keys-in-one-place). Publishing follows with `/release`.

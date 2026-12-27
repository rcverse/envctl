# D-018 Calmer screens — closed 2026-12-27

Normal depth · opened 2026-12-27. The complete record is at the tag `archive/D-018`. Use
`git show archive/D-018:deltas/D-018-calmer-screens/D-018-status.md` for the log, and `git log archive/D-018` for each
task's evidence.

**Delivered.** A blank line on any screen means that a new section starts. `envctl set` asks for the key in the terminal it was started in, with the
steps of the entry window, and gives that terminal back whole.

**How it went.** The brief changed twice near the end, both times with the owner's agreement: a cancel of `set` in place ends with exit code 130,
because zsh otherwise runs the rest of a pasted list, and a command that arrives after `set` has begun to ask may be read as typed. Three full reviews
by fresh Opus reviewers found nine faults that had to be repaired or ruled on, most of them ways for the rest of a slow paste to reach the shell. The
rule got one home on each side, the script and envctl, before the repairs held. The repairs of the last review were proved by their own tests. The
owner accepted without a report on the try-out.

**Where the results live.** See [product](../product.md#current-implementation), [design](../design.md#the-users-own-terminal),
[how a typed key travels](../security.md#how-a-typed-key-travels) and the decision on [where `set` asks](../decisions/2026-12-27-set-asks-in-place.md).

**Left out.** The lost end of a long list of commands behind `ask` and `peek`, and a doctor test that fails under load, are in
[deferrals](../deferrals.md#screens). Importing `.env` files is [there too](../deferrals.md#your-keys-in-one-place).

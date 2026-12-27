# D-018 — final review request

You review the whole of a change to envctl, a macOS command-line tool that keeps a developer's own API keys in their login Keychain, before its owner accepts it. This is a quality check
that the owner asked for. Answer two parts apart, in one reply.

## What to read
- Commits `c510fa3..df9c7bc`, on the branch `D-018`. `git diff c510fa3 df9c7bc`.
- `deltas/D-018-calmer-screens/`: the spec (the owner's brief, then the working contract), the plan, the log with each `settled` and `waits` line, and the T3 review with its reply. The commit
  messages hold each task's evidence.
- `AGENTS.md`, `docs/design.md`, `docs/security.md`, `docs/decisions/README.md`, and the quality baseline whose path the prompt gives, read whole.

## The suite
`scripts/run-suites` at the code of `df9c7bc`: 412 plain and 472 acceptance tests in `internal/cli`, every one ok but the list of
public files, which did not hold this request. It does in the commit after `df9c7bc`, and that test passes. `scripts/compare-plain c510fa3`: 217 cases, 6 differ, and each is a help page or the printed
skill. `scripts/check-site`: 35 of 35 at six widths.

## The demonstrations for the owner
The folder that the prompt names holds them.
- `before-and-after.html`, part 1: `set` from the built program in a real zsh, 13 ways it can go, each with the screen, what the shell got, the settings and the status. `endings.py` made it.
- The same page, part 2: every command's screens and both windows, the version before beside this one, at 80 and 44 columns.
- The plain comparison above, and the T3 security review.
- One try by the owner with made-up keys: `scripts/play --window`. Do not run it with `--window`, because it opens a window on the owner's desktop.

## Part 1: the contract
- Does the product do everything the working contract promises, and nothing it does not?
- Does the working contract deliver every line of the brief, and does each `settled` line leave the brief true?
- Does each demonstration show what it says?
- Would the owner be surprised by anything here that neither the brief nor a `settled` line tells them?

## Part 2: the critic
Read as **the person who will maintain this terminal code next year**, and answer:

> After the repairs of the T3 review and of T6, can a key typed at `set` still show or reach the shell, and what in `internal/cli/own_terminal.go`, `internal/cli/first_window.go`,
> `internal/cli/entry.go` and `internal/entry/scripts.go` is wrong, needless, or a trap for the next change?

Check that each of the T3 review's three must-fix findings is repaired, by running its cases again. An earlier reader of this change was cut off without a reply. The log's `review: delta`
line says what its probes showed, and T6 repairs that. Check those repairs in the same way. The prompt names the folder with the probes, which you can use and extend.

## How to answer
- Prove each finding by running it in this copy where the code can be run, and give the command and its output. Label anything else as judgement.
- Say for each finding whether it is **must-fix** (it breaks a promise of the brief or the contract, or the baseline's correctness floor) or **noted**. Keep the two parts' findings apart.
- Name files by their path in the repository, and leave this machine's own paths out of what you quote.
- Propose, and do not change the work. No findings is a valid answer.

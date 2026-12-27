# D-019 — final review request

You review the whole of a change to envctl, a macOS command-line tool that keeps a developer's own API keys in their login Keychain, before its owner accepts it. This is a quality check that the
owner asked for. Answer two parts apart, in one reply.

## What to read
- Commits from `8d04a23` to the head of the branch `D-019`. `git diff 8d04a23 HEAD`.
- `deltas/D-019-project-scan/`: the spec (the owner's brief, then the working contract), the plan, the log with each `settled` and `waits` line, and the T5 review with its reply. The commit
  messages hold each task's evidence.
- `AGENTS.md`, `docs/design.md`, `docs/security.md`, `docs/decisions/README.md`, and the quality baseline whose path the prompt gives, read whole.

## The suite
Both trusted suites, in the parts that `scripts/run-suites` makes, and `go vet` with and without the acceptance tag: the prompt gives the commit and the result. `scripts/compare-plain main`: 223 cases, 11 differ, and each is a
help page, the printed skill or `scan` itself. `scripts/check-site`: 35 of 35 at six widths.

## The demonstrations for the owner
The folder that the prompt names holds them, made with `scripts/play` and `envctl scan ~/Dev`.
- `1-files.txt` and `2-screen.txt`: what is really in the made-up files, and the whole page beside it. One key is in four projects, `API_KEY` differs in each, two folders are worktrees of one
  project, one file is a sample and one is damaged.
- `3-use.txt`: a program gets the saved key under the name that a project uses, and the key stands on Command.
- `before.txt`, `after.txt`, `4-unchanged.txt`: every file and folder before and after, by its number, times, mode and bytes, and the search for values.
- `TestAcceptanceScan` does the same with the real Keychain tool and a throwaway service, and looks for five letters of any value in everything envctl printed, wrote or passed on.
- One try by the owner with made-up projects: `scripts/play --window`. Do not run it with `--window`, because it opens a window on the owner's desktop.

## Part 1: the contract
- Does the product do everything the working contract promises, and nothing it does not?
- Does the working contract deliver every line of the brief, and does each `settled` line leave the brief true?
- Does each demonstration show what it says?
- Would the owner be surprised by anything here that neither the brief nor a `settled` line tells them? Read the documents that changed as a new user would, and compare them with the program.

## Part 2: the critic
Read as **the person who will maintain this next year**, and answer:

> After the repairs of T6 to T11, does each finding of the T5 review stay closed, and what in `internal/projects/`, `internal/cli/scan.go`, the parts that `migrate` and `scan` share, and the limit in
> `internal/store/store.go` is wrong, needless, or a trap for the next change?

## How to answer
- Prove each finding by running it in this copy where the code can be run, and give the command and its output. Label anything else as judgement.
- Use made-up keys and folders only. Never open a real `.env` file on this machine. Keep to the tests the change touches: the whole suite is long, and it has run.
- Write findings to the reply as you go, so that nothing is lost if you are cut off.
- Say for each finding whether it is **must-fix** (it breaks a promise of the brief or the contract, or the baseline's correctness floor) or **noted**. Keep the two parts' findings apart.
- Name files by their path in the repository, and leave this machine's own paths out of what you quote.
- Propose, and do not change the work. No findings is a valid answer.

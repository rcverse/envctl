# Review request — D-016, the whole delta

Read the branch from `58b12cb` to `ecbf33e`: `git diff 58b12cb..ecbf33e`. Two parts, answered apart in one reply. Part B is read as its critic.

## A. The contract

`deltas/D-016-home-screen/D-016-spec.md` holds the owner's brief and, under it, the working contract. `D-016-status.md` holds the `settled` lines.

1. Does the product do everything the working contract promises, and nothing it does not?
2. Does the working contract deliver every line of the brief, and does each `settled` line leave the brief true?
3. Does each demonstration below show what it says?
4. Would the owner be surprised by anything here that neither the brief nor a `settled` line tells them?

## B. The critic

Read as **someone who has just updated from 0.8.0, rarely uses a terminal, and types `envctl`**. The one question: **where does the new screen mislead them,
trap them, or leave them worse off than before?** Try it: a Mac with no keys, one with several problems, a narrow window, a wrong name, a wrong file, a
change of mind at each step, and each command it starts.

## The demonstrations, with what each showed

- `envctl` alone in 0.8.0 and the new version, in five situations (no keys, all well, an old backup, three problems, 22 keys): each shows its keys, alerts and
  first step.
- Plain output against 0.8.0, 211 cases: 7 differ — the help page three times, the mistyped command twice, the printed skill twice.
- Coloured screens on a dark terminal, 21 cases: the same bytes as 0.8.0. The same on white: the same words, no pale colour.
- Terminal.app on white: the home page, doctor and the entry window, before and after, as pictures.
- `scripts/run-suites` at `ecbf33e`: every part passes, 369 plain and 429 acceptance tests in `internal/cli`.
- A security review of the question that finds the background: `reviews/T3-review-reply.md`, repaired in the commit of T10.

## How to work

- Read the quality baseline whole first; its path is in your prompt. The rules for screens are in `docs/design.md`.
- Prove each finding with a command and its output, in your copy. Label the rest as judgement.
- `scripts/play` builds envctl with made-up keys, a made-up home and a stand-in for the Keychain, and prints a shell to run in `tmux`. The tests' helpers
  (`newScreenFixture`, `healthy`, `driveMenu`) do the same in Go. Never use a real key, the real Keychain or a desktop window.
- For each finding: what happens, how to see it, how bad it is, and the repair you would make. Sort by part, then by seriousness.

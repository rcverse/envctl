# Review request — D-017, the whole delta

Read the branch from `2204cc5` to `574779d`: `git diff 2204cc5..574779d`. Two parts, answered apart in one reply. Part B is read as its critic.

## A. The contract

`deltas/D-017-first-window/D-017-spec.md` holds the owner's brief and, under it, the working contract. There are no `settled` lines yet.

1. Does the product do everything the working contract promises, and nothing it does not?
2. Does the working contract deliver every line of the brief?
3. Does each demonstration below show what it says?
4. Would the owner be surprised by anything here that neither the brief nor a `settled` line tells them?

## B. The critic

Read as **a security auditor** of a tool that keeps API keys on its user's own Mac. The one question: **can a key that the user types or pastes in the first
window, while `set`, `ask` or `peek` waits, still show there, stay anywhere, or reach the shell?** The paths to follow: from the moment before the new
window is asked for to the moment the command is gone; each way out and each pause; the terminal's own answer about its background; and the terminal's
settings at every step. The code is `internal/cli/first_window.go`, with `entry.go`, `peek.go`, `launch.go`, and `background.go`, which shares the terminal.

## The demonstrations, with what each showed

- The real program in a real zsh on a made-up terminal, the version before this delta beside the new one, in eleven cases: saved with `set`, `ask` and `peek`; 1,680
  characters; cancelled; time ran out; Ctrl-C; Ctrl-C after 1,680 characters; Ctrl-\\; Ctrl-Z, `fg` and a second paste; ended by a signal. Before: the key is on the
  screen in all eleven, and reaches the shell or its history in eight. New: neither, in any. The settings afterwards are as before in all eleven. The folder stays
  behind in four cases before, and in none now.
- Two commands sent together: the second runs afterwards, in both versions.
- `scripts/compare-plain 2204cc5`: 217 plain cases, 0 differ.
- `scripts/run-suites` at `574779d`: every part passes, 388 plain and 448 acceptance tests in `internal/cli`.
- 22 planted faults, each caught by a test.

An earlier review of this delta by another tool stopped before it gave a reply. Its notes led to the commit of T7: the end of a paste that pauses reached the
shell, and a paste right after `fg` showed.

## How to work

- Read the quality baseline whole first; its path is in your prompt. The rules for screens are in `docs/design.md`.
- Prove each finding with a command and its output, in your copy. Label the rest as judgement.
- `scripts/play` builds envctl with made-up keys, a made-up home and a stand-in for the Keychain, and prints a shell to run in `tmux`. The tests' helpers
  (`newFirstWindow`, `driveMenu`) do the same in Go. Never use a real key, the real Keychain or a desktop window.
- For each finding: what happens, how to see it, how bad it is, and the repair you would make. Sort by part, then by seriousness.

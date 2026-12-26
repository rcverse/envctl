# Review request — D-016 T3-2: what changed near keys since the security review

Read as a security auditor. **The one question: can the changed question about the background, or the new name field, show, cut or keep any part of a
key, or put anything into the shell?** Answer it first. List anything else you saw beneath the answer.

## What to read

- `git diff b4cc0fb..HEAD` for `internal/cli/background.go`, `internal/entry/scripts.go`, `internal/cli/terminal_*.go`, `internal/cli/tui.go` and
  `internal/cli/migrate_picker.go`. The findings of the first review and the repairs it asked for: `reviews/T3-review-reply.md`.
- `internal/cli/home.go`: `typeName`, where a newcomer may paste a key in place of its name, `fileToRestore`, and what each step hands to a command.
- Tests: `background_test.go`, `window_background_test.go`, `home_test.go` in `internal/cli`.
- The contract: `D-016-spec.md`, Acceptance 5, 11, 12 and 13, and the `settled` lines in `D-016-status.md`, which name the limits the owner is told of.

## What is known, and needs no finding

- An answer that takes longer than a second, and one that follows the terminal's kind by more than 0.1 seconds, can still reach the shell.
- More than 1,000 characters pasted during the question are dropped whole.
- A pasted secret made only of capitals, digits and `_` has the form of a name, and shows.

## How to work

- Read the quality baseline whole first; its path is in your prompt.
- Prove each finding with a command and its output, in your copy, with made-up keys. Label the rest as judgement. `ptyCommand`, `driveMenu` and
  `promptOnATerminal` in the tests play the terminal.
- For each finding: what happens, how to see it, how bad it is, and the repair you would make.

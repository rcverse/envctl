# Review request — D-016 T2 and T3: envctl asks the terminal for its background

Read as a security auditor. **The one question: can asking the terminal for its background show, cut or keep any part of a key, or put anything
into the shell?** Answer it first. List anything else you saw beneath the answer.

## What to read

- Commits after `4c282bf`, up to and including the commit named in your prompt. `git diff 4c282bf..HEAD`.
- `internal/cli/background.go`: the question in the caller's terminal, and keys put back with TIOCSTI.
- `internal/cli/tui.go` (`onPage`) and `internal/render/page.go`, `render.go`: when the question is asked.
- `internal/entry/scripts.go`: the zsh scripts of the two fresh windows. `ask_background`, `escape_sequence`, and where they are called. The entry
  window takes a key's value; the peek window shows its first and last four characters.
- Tests: `internal/cli/background_test.go`, `window_background_test.go`, `paste_test.go`.
- The contract: `deltas/D-016-home-screen/D-016-spec.md`, Acceptance 10, 11 and 12, Decisions 2, 3 and 4. The rules for values:
  `docs/design.md`, "Value boundaries" and "The user's own terminal".

## The paths a value travels

- A person types or pastes a key in the entry window: terminal input → `read_masked` → a private socket → envctl. An early paste can arrive before,
  during or after the question.
- The peek window shows eight characters of a key and clears them.
- `envctl export` runs inside `eval` in shell startup files. `envctl run` starts a program that then reads the same terminal.
- What a person types ahead in their own shell while envctl runs can be anything, a password included.

## How to work

- Read the quality baseline whole first; its path is in your prompt.
- Prove each finding with a command and its output, in your copy. Label the rest as judgement. Use only made-up keys. `ptyCommand` and `driveMenu`
  in the tests play the terminal.
- `go test ./internal/cli -run 'Background|Question|Window|Past|Peek|Entry'` runs the tests that matter here.
- Do not repeat what `go vet` or the tests already block. For each finding: what happens, how to see it, how bad it is, and the repair you would make.

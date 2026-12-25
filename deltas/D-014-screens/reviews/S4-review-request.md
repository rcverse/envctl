# Review request — the fresh windows (S4)

Read as **a security auditor**. Your one question: **can a key's value reach the screen, a file, the caller's output or a
process list in a way it could not in 0.6.0?**

## What to read
- The change: `git diff e9c61e6..HEAD` for the windows, and `git diff 6d6eca4..HEAD -- internal/cli internal/exit internal/render`
  for the callers. 0.6.0 is tag `v0.6.0` (or commit `e1ce61e`).
- The paths a value travels: `internal/entry/scripts.go` (typed in the entry window, sent over a private unix socket; the peek window
  receives a redacted fragment), `internal/cli/entry.go`, `internal/cli/peek.go`, `internal/cli/passphrase.go`,
  `internal/cli/load.go`, `internal/cli/delivery.go`, `internal/cli/migrate.go`, `internal/cli/restore*.go`, and the error text in
  `internal/exit/exit.go` and `internal/cli/wording.go`, which keeps an error's arguments apart from its words.
- The task and what it promised, in `deltas/D-014-screens/D-014-plan.md` (T8) and `deltas/D-014-screens/D-014-spec.md`: acceptance
  items 1, 2, 3, 4, 8, 9, 15, 18, 21 and Decision 4.
- Standards: `AGENTS.md`, `docs/design.md` (Value boundaries, The user's own terminal), and the baseline whose path your prompt gives.

## What to try
Run what you can in a scratch copy, with made-up values only. Never touch the real Keychain, the real home folder's startup files or
installed skill folders. Things worth trying: every way an entry or a peek can end, at the prompt and between prompts; a long value
erased across a line break; an odd window width, no width, `TERM=dumb`; a locale other than UTF-8; the shared folder gone; a
signal at each step; what `ps`, the script file and the status file hold.

## How to answer
Answer the question first. Then list each finding with a file and line, what you ran and what it printed, and whether it is new since
0.6.0. Label what you could not run as judgement. Below that, list anything else you saw. No findings is a valid answer. Change
nothing in the repository.

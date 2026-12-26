# Review request — the entry window since the last review (T7-2)

Read as **a security auditor**. Your one question: **do the changes to the entry window since the last review let any of a key be shown, kept or
sent elsewhere?**

## What to read
- The change: `git diff 634c9e6..623d033 -- internal`. It is small: a colour in `internal/entry/scripts.go` and in `internal/render/render.go`, and
  their tests. An unset colour is an empty variable in the window's script, so read each place that uses `meta` and `kind_colour`, in `Script` and in
  `PeekScript`, with that value.
- Its task: T12 in `deltas/D-015-safe-defaults/D-015-plan.md`. It serves acceptance items 9 and 10 in `D-015-spec.md`.
- Standards: `AGENTS.md`, `docs/design.md` (Value boundaries, The user's own terminal, Design grammar), and the baseline whose path your prompt gives.

## What to try
Work in a scratch copy of commit `623d033`, with made-up values only. Never touch the real Keychain, the real home folder's startup files or
installed skill folders; the tests hold a stand-in launcher and Keychain. Run the entry and peek windows with `TERM=xterm-ghostty`, `xterm`,
`xterm-256color`, `dumb` and with `NO_COLOR`: a save, a replacement, a cancel, a time limit, an early paste, and starting again. Tests take under a
minute; run only those the question needs.

## How to answer
Answer the question first. Then list each finding with a file and line, what you ran and what it printed. Label what you could not run as judgement.
Below that, list anything else you saw in the change, a weak test included. No findings is a valid answer. Change nothing in the repository except
the reply file your prompt names.

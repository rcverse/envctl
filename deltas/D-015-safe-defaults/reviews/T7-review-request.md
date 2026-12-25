# Review request — masking, the entry window and the state files (T1 to T7)

Read as **a security auditor**. Your one question: **can a key reach anywhere it could not in 0.7.0, through `run`, its reader, the entry
window or the state files?** A key that masking promises to hide and shows counts as yes.

## What to read
- The change: `git diff v0.7.0..8a7594a -- internal main.go`. Work from a copy of commit `8a7594a` (`git archive 8a7594a`), because the guides
  are being written in the working tree at the same time.
- The paths a value travels:
  - `internal/cli/mask.go` and `cmdRun` in `internal/cli/delivery.go`: a second envctl process, started before the program, takes the values
    from a private pipe and replaces them in the program's output. It outlives envctl.
  - `internal/entry/scripts.go` and `internal/cli/entry.go`: one masked entry, marked and unmarked pastes, a question before saving.
  - `internal/store/changes.go`, `internal/store/store.go`, `internal/cli/freshness.go`, `internal/cli/restore.go`: a new private file with names
    and times, and reads that no longer secure or create the folder.
- What it promises: `deltas/D-015-safe-defaults/D-015-spec.md`, the brief and acceptance items 1 to 13 with Decisions 1 to 5, the tasks
  in `D-015-plan.md`, and the `settled` lines in `D-015-status.md`.
- Standards: `AGENTS.md`, `docs/design.md` (Value boundaries, The user's own terminal), `docs/security.md` (it still describes 0.7.0; its new
  text is being written), and the baseline whose path your prompt gives.

## What to try
Run what you can in a scratch copy, with made-up values only. Never touch the real Keychain, the real home folder's startup files or installed
skill folders; the tests hold a stand-in Keychain (`fakeSecurity`). Things worth trying: a value split, repeated, overlapping or inside another; many keys and very
long values; a program that closes, reopens, duplicates or never closes its output, ends before the reader is ready, or leaves others
running; an interrupt, a kill or a crash of envctl, of the reader, or of the program at each step; a caller that stops reading; what `ps`, the
environment and open files of the reader show; what a program could do to its reader; every way to paste, in a terminal that marks pastes and one that
does not; a restore, a removal, two writers at once or a damaged file against the backup record; a folder or lock that belongs to
someone else or has a loose mode.

## How to answer
Answer the question first. Then list each finding with a file and line, what you ran and what it printed, and whether it is new since 0.7.0.
Label what you could not run as judgement. Below that, list anything else you saw, wrong behaviour and dishonest tests included. No findings is
a valid answer. Change nothing in the repository except the reply file your prompt names.

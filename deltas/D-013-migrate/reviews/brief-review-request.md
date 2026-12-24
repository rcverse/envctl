# Review request: the D-013 brief and working contract, before any code

The owner's request, verbatim: "run /agy:reviewer neon to get fresh-eye suggestion before implementing".

Subject: `deltas/D-013-migrate/D-013-spec.md`. It specifies `envctl migrate`, which moves API keys out of a person's
zsh startup files into the macOS Keychain, then rewrites those files. The owner has approved the brief. The working
contract under it can still be corrected, and that is where your suggestions help most. No product code exists yet.

Context to read: `AGENTS.md`, `docs/product.md`, `docs/security.md`, `docs/decisions/`, `internal/store/store.go`
(the verified save), `internal/cli/restore.go` and `internal/cli/restore_menu.go` (the nearest existing attended flow),
`internal/cli/doctor.go` and `internal/doctor/hook.go` (the loading-line check). A throwaway preview of the screens is
at `.harness/staging/D-013/preview/main.go`.

Read as two people in turn: a security auditor who asks "can this lose a key, save a wrong one, or leak one?", and a
developer with a messy fifteen-year-old `~/.zshrc` who asks "will this break my shell?"

Challenge the subject from independent angles. Do not summarise or grade it.

- First principles: does the design follow from the problem?
- Hidden assumptions: what must be true of zsh, macOS, the Keychain or the user's files that is not stated?
- Simpler alternatives: which part could be dropped or made smaller while every line of the brief stays true?
- Failure modes: under what realistic conditions does this lose, corrupt or leak a value, or break a shell?
- Evidence: check what can be checked. Run zsh on made-up files in a temporary folder with `env -i HOME=...` where
  that settles a question.

Limits: do not edit, commit or delete anything in this repository. Do not read real startup files, real secret files,
the real environment or the Keychain. Use made-up values in a temporary folder only.

Deliverable, in Markdown: numbered findings, most serious first. For each, give the contract item it touches, the
concrete input or situation, what goes wrong, the evidence (a command and its output where you ran one, otherwise
"judgement"), and the smallest change to the contract that repairs it. Then a short list of what you checked and found
sound. If a finding would make a line of the brief untrue, say so.

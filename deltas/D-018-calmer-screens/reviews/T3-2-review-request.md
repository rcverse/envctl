# D-018 T3-2 — security review request

envctl is a macOS command-line tool that keeps a developer's own API keys in their login Keychain. `envctl set NAME` asks for a key in the user's own terminal. Two reviews have found ways for
a part of a key to reach the shell, and each was repaired. This one reads the repairs, before the owner accepts the change. The owner asked for it.

## What to read
- Commits `4f1a75f..f05bb31`, and in them `internal/entry/scripts.go`, `internal/cli/own_terminal.go`, `internal/cli/first_window.go` and `internal/cli/own_terminal_test.go`. The commit messages of
  T6, T7 and T8 hold their evidence.
- `deltas/D-018-calmer-screens/`: the spec, whose brief the owner amended on 2026-12-27, the log with its `settled` and `amendment` lines, and in `reviews/` the replies `T3-review-reply.md` and
  `delta-review-reply.md`.
- `docs/security.md`, the section "How a typed key travels", and the quality baseline whose path the prompt gives, read whole.

## The path of a key
The terminal → the entry script (`take`, `read_masked`) → a private memory-only socket → envctl → the Keychain. The script's status file holds fixed words. `release` in
`internal/cli/first_window.go` drops what is left in the terminal and gives it back.

## The question
Read as **a security auditor** and answer:

> After T6, T7 and T8, can a key typed or pasted at `set` show, stay, or reach the shell or a file, and did a repair open a new way?

Run the must-fix cases of both earlier replies again. Then look for what they did not try: how the 2-second limits of the script and of envctl meet, a signal that comes while the terminal is given back,
a cancel that ends by SIGINT at each step and on the home page, and the first window of `ask` and `peek`, which shares `read`, `release`, `tend` and `pause`.

These limits are settled, and need no finding: a pause of more than 2 seconds in a paste, a mark cut right after its Escape with more than 0.3 seconds before the rest, a terminal that marks no pastes, commands that
arrive after `set` has begun to ask, and what reaches the terminal before envctl has started. Say so if one of them is worse than the log says.

## How to answer
- Prove each finding by running it where the code can be run, and give the command and its output. Label anything else as judgement.
- Mark each finding **must-fix** (it breaks a promise of the brief or the contract, or the baseline's correctness floor) or **noted**, and say how likely it is.
- Name files by their path in the repository, and leave this machine's own paths out of what you quote.
- Propose, and do not change the work. No findings is a valid answer.

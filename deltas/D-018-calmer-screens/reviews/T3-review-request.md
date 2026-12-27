# D-018 T3 — review request

You review a change to envctl, a macOS command-line tool that keeps a developer's own API keys in their login Keychain. This is a quality check that its
maintainers asked for before the change is merged. Read as **a security auditor** and answer one question:

> Can a key typed at `envctl set` show, stay, or reach the shell or a file?

## What to read
- Commits `e18b9a5..75b8cfa` (tasks T2 and T3). `git diff e18b9a5 75b8cfa`.
- `deltas/D-018-calmer-screens/D-018-spec.md`: the brief, and acceptance 2 to 7 with decisions 2 to 4. `D-018-status.md` holds what was settled on the way.
- `AGENTS.md` for the repository's rules, `docs/security.md` for what envctl promises, and the quality baseline whose path the prompt gives, read whole.

## The path of a key at `set`
1. `internal/cli/run.go` sends `set` to `setHere` in `internal/cli/own_terminal.go` when the page is on, stdin and stdout are terminals and envctl is in the foreground.
2. `hold` hides typing and reads what already waited in the terminal. `internal/cli/first_window.go` holds the shared rules.
3. `Prompt` in `internal/cli/entry.go` writes a names-only script to a private folder, and `ask` runs it with `/bin/zsh -f` in the same terminal. The script is in
   `internal/entry/scripts.go`; its variable `here` marks this place. It reads the key and sends it over a Unix socket in that folder.
4. envctl saves the key with `/usr/bin/security`, writes the outcome, drops the rest of a paste, puts back the commands that waited, and restores the settings.

## What to try
Each way it can end: saved, started again, cancelled at each step, refused, out of time, INT, TERM, HUP and QUIT at each step and while the Keychain waits, a stop from
outside and fg, a paste that is long, slow, marked, unmarked, or at the wrong step, commands pasted together with `set`, and the home page's own step.
`scripts/play` builds the program with made-up keys, a made-up home and a stand-in Keychain, and prints a shell to run in a pseudo-terminal. The tests are
`internal/cli/own_terminal_test.go`; run them with `go test -run 'OwnTerminal|AtSet|WithSet|SetAsks|SetHere|AMarkedPaste' ./internal/cli`. Use made-up keys only.

## How to answer
- Prove each finding by running it in this copy, and give the command and its output. Label anything else as judgement.
- Say for each finding whether it is **must-fix** (it breaks a promise of the brief or the contract, or the baseline's correctness floor) or **noted**.
- Answer the question first. Then list anything else you saw beneath it.
- Name files by their path in the repository, and leave this machine's own paths out of what you quote.
- Propose, and do not change the work. No findings is a valid answer.

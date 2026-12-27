# D-018 — log
D-018-calmer-screens · opened 2026-12-27

- 2026-12-27 · brief approved · next: harness-build
- 2026-12-27 · settled: when more than about 1,000 characters of commands wait behind `set`, all of them stay untouched and a new window asks — a macOS terminal takes back 1,024
  characters at most, measured, and a part of a list could be a different command
- 2026-12-27 · settled: `set` started as a background job opens a window — the terminal is the shell's then, and the system would stop the job at the first question
- 2026-12-27 · settled: Escape and Ctrl-D cancel as Ctrl-C does and drop the commands that waited; after a refusal or when time ran out those commands run, as they do after any command
  that fails — the contract named only a save and Ctrl-C
- 2026-12-27 · settled: a stop from outside ends the page with "Something stopped envctl. Nothing was saved." while a question waits, and with no line while the Keychain is asked —
  envctl cannot know then whether the key was saved
- 2026-12-27 · waits: `ask` and `peek` lose the rest of a list of commands when more than about 1,000 characters wait behind them (lines 24 to 60 of 60 in a test) — the brief leaves those
  two commands as they are

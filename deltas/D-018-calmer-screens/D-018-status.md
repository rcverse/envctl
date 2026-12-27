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
- 2026-12-27 · review: T3, commits e18b9a5..75b8cfa — Codex gpt-6.2-sol began, and its provider stopped it with no answer; a lead in its log was reproduced and repaired in 75b8cfa. Then a fresh
  Opus reviewer (`gate-reviewer`) — the security question: 3 must-fix, 7 noted. All 3 repaired, each with a test that failed before; of the noted, 6, 7, 8 and 10 repaired, 9 corrected
  below, 4 and 5 go into the documents with T4
- 2026-12-27 · settled: Escape cancels at the menu and at the last question; at the value it is a character that a key cannot have, as in the window, so the entry is refused and the commands that
  waited run — this corrects the line above about Escape
- 2026-12-27 · settled: the rest of a marked paste is dropped to its closing mark, and a pause of more than 2 seconds, or 10 seconds after a signal, ends the wait — a terminal that never sends the mark must not
  keep envctl
- 2026-12-27 · settled: what is typed while the Keychain is asked is hidden and dropped — nothing reads it otherwise, and a full terminal holds Ctrl-C back
- 2026-12-27 · review: delta, commits c510fa3..5ae3749 — a fresh Opus reviewer (`gate-reviewer`), stopped after nine minutes by the usage limit, with no reply. Its probes had confirmed the T3 repairs and shown
  four faults: three ways for the rest of a slow marked paste to reach the shell, and commands lost behind a TERM. T6 repairs them; the review starts again on the repaired work
- 2026-12-27 · ruled: start the repairs, and move the 2,148 old test folders to the Trash — "yes" → T6; the folders are in the Trash as one item
- 2026-12-27 · settled: when TERM or HUP ends `set`, the commands that waited behind it run, as they do after any command that is ended; Ctrl-C and Ctrl-\ drop them
- 2026-12-27 · waits: commands that reach the terminal a moment after `set` has started (20 ms in a test, as on a slow connection) are read as what the user types: the menu drops them with its warning, and with
  a known scope they stand as dots and a count, and are saved only at Enter — envctl cannot tell them from a key, and waiting longer for them would send a key pasted early to the shell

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
- 2026-12-27 · review: delta, commits c510fa3..df9c7bc — a fresh Opus reviewer (`gate-reviewer`) — the contract: 2 must-fix, 5 noted; the critic: 2 must-fix, 4 noted. The critic's two go into T7, with the
  gap lines of `docs/design.md` (1.3, 1.4), the sentence on typing too soon (1.6), and the needless channel, the untested guard and the one writer of the status file (2.5, 2.6). The contract's two are the
  escalations below. Left as they are: a mark cut right after its Escape with more than 0.3 seconds before the rest (2.3), because Escape alone is a key; and the marks that envctl switches off after a stop from
  outside (2.4), because a shell without marks of its own would keep them for good, and zsh puts its own back at the next prompt
- 2026-12-27 · settled: the entry window of `ask` drops a marked paste to its end at every step, as `set` does — both places share one script
- 2026-12-27 · settled: a signal counts until the terminal is given back, so Ctrl-C just after "Saved" drops the commands that waited, and the key stays saved
- 2026-12-27 · escalation: "Change … exit codes" is ruled out, and a cancel drops the commands that waited — in zsh a list pasted at once goes on after a cancel, because zsh holds the later lines itself
  and `set` ends with status 1. Ending as `ask` does at Ctrl-C, by the signal (130), stops the list; tried in a throwaway copy in real zsh
- 2026-12-27 · escalation: "None of them is taken for the key" — a command that arrives after `set` has begun to ask cannot be told from a key; this replaces the `waits` line above on the same find
- 2026-12-27 · waits: `TestAcceptanceHealthConcurrentSnapshot` failed once more under load and passed 5 of 5 alone, so its entry in `docs/deferrals.md` is due — it is about doctor's Keychain listing, which
  this delta does not touch
- 2026-12-27 · ruled: both escalations — "agree both" → the brief's two lines, contract A4 and A5, T8
- 2026-12-27 · amendment: "None of them is taken for the key" → the same, unless they arrive after `set` has begun to ask, and then nothing is saved until Enter
- 2026-12-27 · amendment: "Change … exit codes" is ruled out → the same, but a cancel of `set` in the user's own terminal gives 130, where it gave 1, and stops the rest of a pasted list
- 2026-12-27 · review: T3-2, commits 4f1a75f..f05bb31 — a fresh Opus reviewer (`gate-reviewer`) — the security question: 2 must-fix, 5 noted. No way was found for a key to show, stay or reach a file. Both must-fix, and
  the noted 3, 4 and 7, are repaired in T9, each with a test that failed before. Left as limits: a stop from outside in the moment the terminal is given back, with a slow paste on its way (5), and the next line
- 2026-12-27 · settled: Ctrl-\ at `set` drops the commands that wait in the terminal, but zsh goes on with a list that it holds itself, because envctl ends with the signal's status and not by the signal, which Go
  would answer with a long report; Ctrl-C stops both
- 2026-12-27 · settled: after a signal, envctl goes on dropping a paste for up to 10 seconds, or 2 seconds where the terminal marks no pastes, counted from the signal; after a cancel or a refusal, for as long as the
  paste goes on. This completes the line above on a pause of more than 2 seconds
- 2026-12-27 · ruled: the lost end of a long list behind `ask` and `peek`, and `TestAcceptanceHealthConcurrentSnapshot` — both wait, as recommended → `docs/deferrals.md`. The owner reported nothing from the try-out
- 2026-12-27 · acceptance: approved at e2db5d3
- 2026-12-27 · close: delta — ready to merge

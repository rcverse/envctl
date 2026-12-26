# D-016 — log
D-016-home-screen · opened 2026-12-26

- 2026-12-26 · brief approved · next: harness-build
- 2026-12-26 · settled: Terminal.app is asked for its background and believed — tried in Light and Dark; the wrong answer that a report from 2021 describes
  no longer comes
- 2026-12-26 · review: T3, can the question about the background show, cut or keep a key, or put anything into the shell — a fresh Opus gate-reviewer,
  because the filter of Codex's provider stopped it as a possible security risk — 5 must-fix, 5 noted, all repaired: a passphrase typed during the question
  showed on the screen, a paste reached the shell out of order or in part, the entry window could save a key without its beginning, a late answer
  reached the shell after Ctrl-C, arrows were lost from a typed command; a late answer could add a backslash, `> /dev/tty` left the answer for the
  shell, Ctrl-\ left echo off, a late answer showed in the peek window, some Linux systems refuse to take keys back
- 2026-12-26 · settled: an answer that takes longer than a second can still reach the shell, and more than 1,000 characters pasted during the question are
  dropped — a terminal gives no way to take back what it has not sent yet, and part of a paste could be another command
- 2026-12-26 · settled: away from a Mac, `envctl` alone shows the help page — keys are managed on a Mac only
- 2026-12-26 · settled: before a backup, the home screen says to keep the passphrase safe — a newcomer met a bare "Passphrase:" in the first try
- 2026-12-26 · settled: `envctl get` leads to no suggestion — the nearest command is `set`, which would replace the key that the user wants to see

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
- 2026-12-26 · review: delta, contract and a newcomer who updates from 0.8.0 — Codex, gpt-6.2-sol at high effort — contract: 5 must-fix, 1 noted; critic: 5
  must-fix. All repaired or stated in the contract: a colour that follows the terminal's kind could reach the shell, SIGQUIT left the menu's terminal raw, a skipped
  check was not named, long names were cut; a key pasted as a name stayed on the screen, the line about the backup claimed more than envctl knows, steps were offered
  that could not work, a backup with an identity met a passphrase prompt, and some file names were misread
- 2026-12-26 · settled: `envctl help` with an unknown word is an error, where 0.8.0 showed the help page — a mistyped command there gets the same suggestion
- 2026-12-26 · settled: the home page gives the last backup on record and says that envctl cannot see whether the file is still there — its record holds no path
- 2026-12-26 · settled: text pasted into the name field shows only when it has the form of a name, capitals with digits and _ — someone may paste the key there
- 2026-12-26 · settled: while a key is missing, no backup is offered, and the page says what it waits for — a full backup needs every key
- 2026-12-27 · review: T3-2, can the changed question or the name field show, cut or keep a key, or put anything into the shell — a fresh Opus gate-reviewer — 3
  must-fix, 6 noted; 8 repaired: a key pasted at the menu went to the shell from its first q, one more character could show a hidden passphrase, the end of
  a long paste went on alone, and five smaller ones; 1 waits for the owner
- 2026-12-27 · settled: three small gaps stay — a key that arrives one character at a time cannot be told from typing, so it shows in the name field; so does a piece made of
  capitals alone; and a key pressed in the tenth of a millisecond while others go back can land between them
- 2026-12-27 · waits: while the entry window is open, the first window shows what is typed there and leaves it for the shell, so a key pasted into the wrong window
  shows — the same in 0.8.0, and the repair changes how `set`, `ask` and `peek` wait
- 2026-12-27 · settled: a terminal that does not say what its background is gets its theme's own basic colours, on a dark background too — envctl cannot know
  whether the pale ones can be read there; so does a system, such as a sandbox, that would not let envctl hand typed keys back
- 2026-12-27 · settled: a backup made for an age identity file is not opened from the menu, which gives the command to copy — the menu asks for a passphrase only
- 2026-12-27 · ruled: the try-out, the pictures and the finished work — "lgtm": the home page looks and feels right (nothing changes) · a key typed or pasted in the
  first window while the entry window is open gets its own piece of work, before the `.env` import (→ `docs/deferrals.md`)
- 2026-12-27 · acceptance: approved at 1648bc6
- 2026-12-27 · close: delta — ready to merge

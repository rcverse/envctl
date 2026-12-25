# D-014 — log
D-014-screens · opened 2026-12-25

- 2026-12-25 · brief approved · next: harness-plan — a small structural move, one page that owns title, space and wrapping,
  comes before the screens
- 2026-12-25 · stops: as AGENTS.md, except the build plan's approval is delegated
- 2026-12-25 · plan approved — delegated (2026-12-25)
- 2026-12-25 · settled: a `restore` with nothing to choose shows one table, what will happen, instead of two — the first
  table exists to help a choice
- 2026-12-25 · stops: as AGENTS.md, except the build plan's approval is delegated and the owner is away while a new thread
  builds: everything up to acceptance continues under Next. What needs the owner is logged, the work that does not depend
  on it goes on, and the thread ends at acceptance with a short brief. Reviews go to Codex headless (gpt-6.2-sol, high),
  or a fresh Opus reviewer when Codex cannot run
- 2026-12-25 · settled: a wrong option after `list --json`, typed at a terminal, gets an error page like every other error — it is a
  screen for a person; the JSON itself, and the error a script or an agent reads, keep every byte
- 2026-12-25 · review: S4, can a value reach anywhere it could not in 0.6.0 — a fresh Opus gate-reviewer, because Codex had reached its
  usage limit — no whole value can; 2 must-fix, both repaired: a signal just after Enter could leave the peeked fragment on the screen,
  and a user's own zsh settings could stop the window; 3 noted, older than this work: 2 repaired in the same lines (tracing, the rest
  of a paste, and Ctrl-\ in the peek window), 1 left (typed keys can echo for about 12 ms while the window starts, as before)
- 2026-12-25 · settled: the windows start without reading the user's `~/.zshenv` — nothing in it can stop them or show what is typed
- 2026-12-25 · settled: a value longer than the window goes on under its own first dot — 0.6.0 ran back to the far left
- 2026-12-25 · open for the owner: the bundled agent skill still tells people to look for "Delivery scope", "Confirm" and "Entry
  complete", and the window now says "Who gets it", "Again" and "Got it". `envctl skill --print` prints that file, so changing it changes
  plain output, which the brief rules out. Left alone; recommended: allow this one change
- 2026-12-25 · settled: a short remedy keeps its command at the end of its sentence, as in the approved demo ("To make a new one: envctl
  backup"); a command that does not fit there gets a line of its own
- 2026-12-25 · settled: on a screen, `load` gives its warnings before the export lines, so the page comes first — plain output keeps its order
- 2026-12-25 · settled: in `restore`, a key whose scope alone changes is counted as "changed", not "replaced" — its value stays; and when
  options have settled every choice, the one table says how a kept key's backup differs
- 2026-12-25 · settled: a no at `migrate`'s second step says "Cancelled." like every other no, then the demo's words, and still warns
  that the keys were in plain text
- 2026-12-25 · settled: `migrate` with no keys to move shows "Look further" with A and Q, in place of an empty chooser
- 2026-12-25 · settled: `peek`'s caller line carries •, not ✎, because nothing is typed there; and the peek window's own closing line
  says that the key is no longer shown
- 2026-12-25 · settled: text typed where a name belongs is not repeated on the screen — it could be a value
- 2026-12-25 · settled: `backup`'s success line says how many keys, and `doctor` counts keys per scope in words
- 2026-12-25 · settled: help keeps its words; lines wider than the window break between words, and the note about plain output stays
- 2026-12-25 · settled: the website's windows show envctl's output at 60 columns, which is about their width; the banner and the social
  image drop the colon after "Value", as the window has
- 2026-12-25 · settled: `scripts/run-suites` runs both trusted suites in parallel parts, in about 40 seconds
- 2026-12-25 · review: delta — a fresh Opus gate-reviewer, because Codex had reached its usage limit — contract: 3 must-fix, 2 noted;
  critic: nothing a machine reads differs, 0 must-fix, 4 noted. All nine repaired, each held by a test
- 2026-12-25 · settled: pressing Enter with nothing typed says "You typed nothing, so nothing was saved.", in the window and in the terminal
- 2026-12-25 · settled: a help paragraph with a line too wide for the window breaks again as a whole, so no short line is left in its middle —
  every word stays
- 2026-12-25 · ruled: do the finished screens look and feel right, in the terminal and on the website (shown at df09688) — "all look very
  good" → the S5 poke is answered, nothing to change · open: may the bundled skill's window labels change, which changes what
  `envctl skill --print` prints; and the go-ahead to merge, after those lines are seen
- 2026-12-25 · amendment: "Change plain … output" → the same, except six lines of the agent skill that `envctl skill --print` prints, so that
  an agent names the labels the window has — the owner: "yes, all approve", after seeing the lines
- 2026-12-25 · acceptance: approved at 0a3af65 — the screens as shown at df09688 ("all look very good"), then the six skill lines and
  the merge ("yes, all approve")
- 2026-12-25 · close: delta — ready to merge

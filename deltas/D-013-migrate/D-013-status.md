# D-013 — log
D-013-migrate · opened 2026-12-25

- 2026-12-25 · brief approved · next: harness-build
- 2026-12-25 · ruled: the five calls — "approve", as recommended → written beside each call in the brief
- 2026-12-25 · stops: as AGENTS.md, except the owner is asleep and wants the build to run without them: everything up to
  acceptance continues under Next, reviews go to /agy:reviewer (neon or carbon), one of them before the first code, and
  the thread ends with a short brief and a prompt for a new thread that takes acceptance
- 2026-12-25 · review: the brief and working contract, before code — agy reviewer (neon) — 9 findings, all accepted; the
  detail is corrected and every line of the brief still holds
- 2026-12-25 · settled: a key is left alone when any line sets it another way or unsets it — moving it could save an old
  value and overrule the current one
- 2026-12-25 · settled: keys from `~/.zshenv`, `~/.zprofile` and `~/.zlogin` start unticked with a warning — scripts and
  some editors read those files without `~/.zshrc`
- 2026-12-25 · settled: `migrate` needs the structured screen and refuses `--no-tui` — it is a screen for a person, and
  this keeps agents out
- 2026-12-25 · settled: a saved key's scope is shown and stays as it is — `envctl scope` changes it
- 2026-12-25 · settled: a file with hard links, another owner or no write permission is copied from and never changed
- 2026-12-25 · settled: a key written after a startup file stops, at a top-level `return`, is left alone — it has no effect
  today, and moving it would switch it on
- 2026-12-25 · review: T1 to T4 — agy reviewer (carbon), security — 5 critical, 2 high, 3 medium, 2 low; all accepted and
  repaired, each with a test that fails without its repair
- 2026-12-25 · settled: envctl names a refused line by its number alone when the name might be part of a key — carbon
  showed a value ending in `==` being listed as a name
- 2026-12-25 · settled: any mention of a key's name that is not plainly a read leaves the key alone — safer than listing
  every way zsh can set a variable
- 2026-12-25 · settled: if `~/.zshrc` may stop early, by a guarded `exec tmux` for example, envctl copies Shell keys and
  asks the user to place the loading line above that point
- 2026-12-25 · review: delta — agy reviewer (neon) — contract: 0 must-fix, 4 noted; critic: 5 must-fix, 2 noted; all
  repaired, except that the product record is written at close, after acceptance
- 2026-12-25 · settled: a function that ends the shell counts when `~/.zshrc` also calls it — moving a key above it would
  leave that shell without the key
- 2026-12-25 · ruled: does `envctl migrate` and its undo feel clear and safe — "lgtm, but how do we make this robust?" →
  the trial passes; not acceptance · open: before removal, compare each key with the terminal envctl runs in, and on the
  next run say whether moved keys load. Found: a folder loaded in a loop, or a path in a variable, can hold a later value
  or a use of the key, and envctl removes the line without a word
- 2026-12-25 · ruled: add the two checks before acceptance — "go" → T6, T7 and T8, and the working contract's points 18
  and 19
- 2026-12-25 · settled: a key is offered only when the terminal envctl runs in agrees with the file — that terminal has
  run every startup file, and an old value is stopped before it is copied, because an existing loading line would load it
- 2026-12-25 · settled: running migrate again checks that moved Shell keys load, and only a terminal opened after the move
  counts — an older one, or a tmux pane, still has the keys from before
- 2026-12-25 · review: T6 to T9 — agy reviewer (carbon), security — 3 critical, 2 high, 3 medium, 4 low; no value shown.
  All repaired, each with a test, except two noted: `exit` or `return` as a plain word, as in `trap ':' exit`, still
  leaves keys alone, which is safe; and an editor envctl does not know by name could pass old keys on
- 2026-12-25 · settled: migrate stops in a terminal opened before the startup files last changed, and asks for a new one —
  carbon showed an old terminal vouching for an old key
- 2026-12-25 · ruled: the two terminal checks and the trial — "accept, and /release ?" → accepted; `/release` follows the
  merge, and each outward step waits for its own yes
- 2026-12-25 · acceptance: approved at 9cabd36
- 2026-12-25 · close: delta — ready to merge

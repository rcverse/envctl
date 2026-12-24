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

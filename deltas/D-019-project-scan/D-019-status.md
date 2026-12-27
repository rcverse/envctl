# D-019 — log
D-019-project-scan · opened 2026-12-27

- 2026-12-27 · brief approved · next: harness-build · build: in a new thread
- 2026-12-27 · settled: a value under 8 characters, and a password for a database on this Mac or in a container, is a setting and not a key — `dev` and
  `postgres` stand in many projects, and envctl would recommend them
- 2026-12-27 · settled: a line that programs read differently is named only if it looks like a key — any other would bury the ones that matter
- 2026-12-27 · settled: a home folder kept in Git does not count as one big project — otherwise nobody who keeps their settings that way would get a
  recommendation
- 2026-12-27 · review: T5 — gate-reviewer — the critic's question: 5 must-fix, 7 noted; tests: 1 gap. All but finding 6 go into T6 to T9
- 2026-12-27 · waits: a download without Git whose folders each hold a `.env` file counts as several projects, so its key can be ticked (finding 6) — the brief's
  own rule for what a project is; the list names the folders
- 2026-12-27 · settled: `set`, `ask`, `migrate` and `restore` refuse a key over about 4,000 characters with a sentence that says so — macOS's Keychain tool ran the
  rest of a longer one as a second command, which could change another saved key
- 2026-12-27 · settled: a line with an open quote or bracket ends the search in that file, and is always listed — some programs take what follows for part of
  the value
- 2026-12-27 · settled: names such as `BASH_ENV` and `HTTPS_PROXY` are never offered as keys — a stranger's project could use them to change what a program runs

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
- 2026-12-27 · review: delta — Codex gpt-6.2-sol, stopped by its provider after it had written its whole reply — contract: 8 must-fix, 3 noted; critic: 3 must-fix, 3 noted.
  All go into T12 to T15, apart from what the next lines settle
- 2026-12-27 · settled: envctl's own folder is the one thing a save may change when it lies inside the folder that was searched, as `~/.config/envctl` does when the
  user searches the home folder — the promise is about projects
- 2026-12-27 · settled: an open quote on the last line of a file is not listed, because it hides nothing — this narrows the line above on open quotes
- 2026-12-27 · settled: a carriage return at the end of a line, as Windows writes it, is dropped, though a shell keeps it — nobody means it as part of a key
- 2026-12-27 · review: T15-2 — gate-reviewer — the critic's question: 4 must-fix, 5 noted, 1 gap in the tests; all go into T16 and T17
- 2026-12-27 · settled: `restore` refuses a value that is too long before the tool starts and lists the key as not restored, without the reason — this corrects the
  line above. envctl itself cannot have made a backup with such a value
- 2026-12-28 · settled: at a yes-or-no question in `migrate` too, any key but a single y is a no, where some keys used to be ignored — "maybe" counted as a yes
- 2026-12-28 · ruled: the try with made-up projects — "some copy are just..opaque": the line on an open quote, and "only when you name it" for Command, where the owner
  offered "only expose to the program ran with envctl run". envctl is "for general people who does not know much about api keys" → T18. The line for Command names
  `--only NAME`, because `envctl run` alone gives a program the Shell keys and no Command key · open: is it clear what is recommended and why, and what to do with the old
  lines?
- 2026-12-28 · ruled: the owner asks for the same care everywhere: other screens, help, the skill, README and the order of the guides → proposed as a delta of its own,
  D-020, because it would be judged and undone apart from `scan`
- 2026-12-28 · review: T18-2 — gate-reviewer — the critic's question: 4 must-fix, 6 noted. All go into T19, except that `envctl set` is still advised for a value it may then
  refuse with a clear reason (finding 6), and that `cd one && myapp` after `envctl run` starts `myapp` without the key (part of finding 7), which T19 meets only with the words
  "the one command"
- 2026-12-28 · ruled: the second try with made-up projects, on the repaired screen — "lgtm": it is clear what is recommended and why, and what to do with the old lines → nothing
  to change
- 2026-12-28 · ruled: a download without Git counts as several projects (finding 6) — waits, as recommended → `docs/deferrals.md`
- 2026-12-28 · acceptance: approved at a59a352
- 2026-12-28 · close: delta — ready to merge

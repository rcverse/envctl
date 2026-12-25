# D-015 — log
D-015-safe-defaults · opened 2026-12-26

- 2026-12-26 · brief approved · next: harness-build
- 2026-12-26 · stops: as AGENTS.md, except the owner is away overnight: everything up to acceptance continues under Next. What
  needs the owner is logged and the work that does not depend on it goes on. No merge, push or publication. The thread ends
  at acceptance with a debrief and a prompt for a new thread. Reviews go to a fresh Opus reviewer
- 2026-12-26 · settled: a key that appears elsewhere while its entry window is open is replaced when it has the scope chosen in the window, and
  refused when it has the other one — 0.7.0 did this for Shell alone, which was the usual choice then
- 2026-12-26 · settled: the reader that masks output is a second envctl process, `envctl __mask`, which a process list can show — output can
  arrive after envctl itself has gone
- 2026-12-26 · review: T7, can a key reach anywhere it could not in 0.7.0 — a fresh Opus gate-reviewer, because Codex had reached its usage
  limit — no new route, but masking hid less than it promised: 2 must-fix, both repaired: a key split across the end of the started program
  while another kept writing was shown whole (16 of 72 runs with a buffered server, 0 of 72 after), and a caller could wait for a server that
  kept its other stream; 9 noted: 8 repaired (overlapping keys, odd bytes, loose folder, a kill, a fast clock, non-blocking output, a paste that
  starts with a line break, two weak tests), 1 waits for the owner
- 2026-12-26 · waits: an agent that runs `envctl run` in a terminal of its own sees keys unmasked, because envctl cannot tell it from a person —
  what should happen there is a product decision. The skill now tells agents not to use a terminal, and help and guides say it. An option that
  masks in a terminal too, which the skill would always use, is the repair to consider
- 2026-12-26 · settled: `run` and `export` still close envctl's folder when others can open it, as 0.7.0 did, and refuse one that others can write
  and envctl cannot close — a sandbox that only forbids writing passes
- 2026-12-26 · settled: the last characters of an unfinished line can arrive late when they could begin a key — otherwise half a key could slip out

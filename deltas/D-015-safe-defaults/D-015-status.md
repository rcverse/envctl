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
- 2026-12-26 · review: delta, contract and someone who upgrades from 0.7.0 — a fresh Opus gate-reviewer — contract: 2 must-fix, 1 noted; critic: 7
  noted. All repaired: a Node program that ends at once lost output that went to a file; output that could not be written went unreported; help,
  doctor and guides said things that were no longer or never true; the 0.7.0 skill led to Shell instead of Command; `ask` took a key it
  could not save; a damaged record could not be cleared
- 2026-12-26 · settled: a program that must move about in its output file, such as ffmpeg making an MP4, needs `--raw-output` — masking has to read the
  output in order, and the program itself says what is wrong
- 2026-12-26 · settled: `run` exits with 2 and says why when output could not be written and the program did not know — otherwise a cut file looks whole
- 2026-12-26 · settled: in the scope menu Command is below Shell, already selected, and arrows stop at the ends — an agent that still has the 0.7.0 skill says
  "down, then Enter" for Command, and that stays right
- 2026-12-26 · ruled: the first try of the play window — "the migrate lines are difficult to see (due to my ghostty setting)", fix first → T12 · open: the
  owner asked why the window takes a key once; the brief's call 1 says once, and nothing was changed: keep it, or ask twice again? · open: does the new entry
  window look and feel right?
- 2026-12-26 · waits: in a terminal with 256 colours and a white background, such as Terminal.app in light mode, the title (1.35 to 1), details (1.9 to 1)
  and emblems (1.5 to 1) are too pale to read well, by calculation — older than this delta, and the repair changes the colours the owner chose
- 2026-12-26 · ruled: the second try and three decisions — "lgtm yes to all": the entry window looks and feels right, and takes a key once (nothing changes) ·
  an agent that uses a terminal of its own sees keys unmasked in 0.8.0, and an option that masks there too comes later (→ `docs/deferrals.md` at the close) ·
  pale colours on a white background are repaired with the home screen (→ `docs/deferrals.md` at the close)
- 2026-12-26 · review: T7-2, can the changed entry window show, keep or send any of a key — a fresh Opus gate-reviewer — 0 must-fix, 0 noted
- 2026-12-26 · acceptance: approved at 1cd8d91
- 2026-12-26 · close: delta — ready to merge

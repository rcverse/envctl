# D-020 — log
D-020-plain-words · opened 2026-12-28

- 2026-12-28 · brief approved · next: harness-build · build: in a new thread
- 2026-12-28 · ruled: the five calls — yes to each. "our websites need refinment as well" → the brief's line on the website and acceptance 14: its content and order are reworked and its
  look stays. The owner sees it beside the old one before acceptance
- 2026-12-28 · ruled: what the README and the website are each for — "The README and the website have different jobs. Don't make one a copy of the other." The README is for people who may never
  open the website, and keeps its moving picture; the website mainly communicates, and links to the rest. They share the headline, the voice-memo example, the facts and the limits; tests
  compare only what is really shared → the brief's lines on both, acceptance 8, 14 and 15, decision 7, T5, T8 and T9
- 2026-12-28 · ruled: a signed app — "envctl stays a CLI. It will not become a signed app, now or later." → the brief's "will not do", decision 8, `docs/product.md`; the security delta asks what a
  CLI can promise and whether an optional question is worth having as a guard; Developer ID signing for downloads stays in the ledger as it is
- 2026-12-28 · amendment: "One headline and one promise on the README and the website" → one headline, shared example, facts and limits | "its sections follow the same four uses" → the website shows
  what envctl is, why and how it feels, light on detail | "A README that shows … in three steps" → a README complete by itself | "That is a delta of its own" → the security delta weighs an
  optional question, and envctl does not become a signed app
- 2026-12-28 · ruled: where the rest is built — "yes" to a new thread once the security review of T3 to T5 is in and its must-fix findings are repaired → T6 to T11 run there, from `/harness-build D-020`
- 2026-12-28 · review: T3 to T5, a security auditor — fresh Opus `gate-reviewer` — 3 must-fix, 9 noted; all 12 repaired, with three of the smaller things it saw
- 2026-12-28 · settled: every place that explains Command says that envctl gives the key only to a program started with its name, in place of "only that program gets it" — other software on the Mac
  can still get a saved key. This touches words the owner saw in both previews: the entry window, the README and what the agent says
- 2026-12-28 · settled: the README says "envctl helps to prevent accidents" and that it relies on the agent to follow the skill, in place of the preview's "envctl prevents accidents" — a program or an
  agent can still let a key out
- 2026-12-28 · settled: the instruction to paste into an agent's own file names API keys, tokens and passwords — "API keys" alone left out a database password
- 2026-12-28 · settled: more sentences of the README differ from the approved preview, after two fresh readers and the review — it says "without pasting it into a chat" in place of "without showing it to your agent";
  it says which shell and Macs envctl is for, and that envctl never connects to the internet; it links to a list of all the guides; it says that a sandbox alone does not keep a key from an agent; and that Linux
  loads only Shell keys
- 2026-12-28 · settled: the website no longer shows the skill's two commands or the standing instruction, because the README and the agent guide have them; it has two new sections, on a key in five places and on
  looking after keys — so that it shows why and how it feels, and stays light on detail
- 2026-12-28 · settled: the home page counts only keys that are really in the Keychain, and names each key that is missing — it counted a lost key as saved
- 2026-12-28 · settled: the examples in help for `export` and `load` no longer print keys on the screen — someone who copied one would have seen them
- 2026-12-28 · review: delta — fresh Opus `gate-reviewer`, because Codex had reached its usage limit — contract: 2 must-fix, 3 noted; critic: 9 must-fix, 10 noted; all 24 repaired
- 2026-12-28 · ruled: the README's shape — install methods first, Homebrew and then "OR ask your agent", with the skill offered by the agent after the user's permission; then how envctl works, with a coding agent and
  in your terminal: "yes" to the preview `.harness/staging/D-020/README-preview-2.md` and to the change of the brief → the brief's line on the README, acceptance 8, T12 · open: acceptance of D-020; the website beside
  the old one; a made-up key saved from the new window
- 2026-12-28 · amendment: "setting up an agent in three steps, the commands themselves" → "with or without your agent, how it works with an agent and in your own terminal, the commands themselves"
- 2026-12-28 · review: T5-2, the README's new shape — fresh Opus `gate-reviewer` — 1 must-fix, 5 noted; the must-fix and four of the noted repaired, the fifth is the next line
- 2026-12-28 · waits: the README and the website describe envctl as it is on main, and `brew install` gives 0.8.0, which has no `envctl scan` and opens a window for `envctl set` — a release is the owner's decision
- 2026-12-28 · ruled: acceptance, the find that waited, and the release — "accept, and i approve the /release , then /be-right-back 3h" → the push waits for the next release, which is next; the version and its
  notes are shown before anything is pushed, as the release skill asks
- 2026-12-28 · acceptance: approved at c2f6646
- 2026-12-28 · close: delta — ready to merge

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

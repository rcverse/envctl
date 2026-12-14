# D-010 — status
D-010-public-release · governed by: D-010-intent.md · depth: normal · opened: 2026-12-14

- 2026-12-14 · mode announced: New delta

Append-only from here — one dated line per event, written only when it happens, never
pre-filled.
- 2026-12-14 · render approved
- 2026-12-14 · stops: as AGENTS.md, except plan approval delegated (the plan is shown, then proceeds); the switch of the owner's own installation (acceptance 11) is the owner's hands step, its commands handed over when it falls due
- 2026-12-14 · plan approved — delegated (2026-12-14 stops line)
- 2026-12-14 · entry: fresh — duties run: branch cut D-010 from 7753439, clean tree, no baseline needed · reconciled: none
- 2026-12-14 · review: S2 — waived by the owner — the owner's look before going public, file list included, carries the judgement
- 2026-12-14 · escalation: the owner folds release automation into D-010 — a hand-run GitHub release workflow (version, gates, twin builds, Linux rehearsal on GitHub's Linux runners, tag, draft release, publication behind the owner's approval) and a local release skill (notes, dry run, private scan on the workflow's files, local byte-for-byte rebuild, tap push with the owner's login, public-route checks); tap updates stay local with no stored key — Non-goals, Decisions 3 and 7, Deferrals, Acceptance 2, 3, 5 → harness-spec
- 2026-12-14 · amendment: Delivers, Acceptance 2, 3, 5, 12, 13, Non-goals, Touched seams, Decisions 3, 7, 8, 10, 12–15, Deferrals — releases run through a hand-started GitHub workflow with publication behind the owner's approval and the owner's local release skill (private scan, local rebuild, tap push with the owner's login); immutable releases; Linux rehearsal on GitHub's hosted Linux machines · approved by the owner
- 2026-12-14 · re-sync: Acceptance 2, 3, 5, 12, 13 and Decisions 3, 7, 8, 10, 12–15 — S2 re-cut as release machinery (T5 kept; T6–T8 replaced by the version script, release workflow and formula script; T9 release skill added); T4 moved into S2 and reset; S3 re-sketched around the workflow and the skill — covered by amendment 2026-12-14
- 2026-12-14 · entry: resume — duties run: none · reconciled: none; T4 invalidated by re-sync 2026-12-14, re-entering as covered by the amendment
- 2026-12-14 · spec wording: Decision 15 no longer names another project, which the private scan guards as a historical identifier; meaning unchanged
- 2026-12-14 · arrangement failure: the first `check` run (49312545042) failed its Linux unit job — every entry and `peek` test timed out because GitHub's Ubuntu image has no zsh, which the entry tests run; the workflow had never run before this delta's first push → S3 needs a CI fix task
- 2026-12-14 · re-sync: arrangement: Linux CI lacks zsh → T16 added to S3 before going public
- 2026-12-14 · escalation: the owner asks, before going public, for the source reorganised into packages and the README rewritten for a newcomer with envctl's position, plus an agent-instruction snippet — Delivers, Acceptance, Non-goals, Touched seams, Decisions, Deferrals → harness-spec
- 2026-12-14 · preview owed: how should the README read to someone who has never heard of envctl?
- 2026-12-14 · preview ruled: how should the README read to someone who has never heard of envctl? → a draft with headline, why, a sequence diagram of ask/run, positioning bullets, a you/agent table, the instruction snippet and a comparison — revise: lead with a clear headline and quick takeaways, then realistic scenarios shown as they happen (the user tells the agent "/envctl I need to add an OpenAI key", the agent runs `envctl ask`, a window pops up and the user fills it in; while developing, the agent needs a key and envctl makes the ask seamless instead of abrupt); capture the fill-in as a short VHS terminal animation; move the sequence diagram later, as the mechanism explanation; a deeper cold-reader rewrite throughout
- 2026-12-14 · handoff: the contract change of 2026-12-14 (layout, README, agent-instruction snippet) awaits approval and is re-presented with the README revised per the ruling above; Acceptance 15, Decision 19, the recorded-demonstration Non-goal and its Deferral change to admit a VHS capture of the fill-in window's own program run with a throwaway Keychain service (the window popping up still needs a real screen recording); draft at .harness/staging/D-010/README-preview.md; T16's pseudo-terminal fix is committed but not pushed (Linux CI unproven); the repository stays private

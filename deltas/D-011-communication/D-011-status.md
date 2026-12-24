# D-011 — log
D-011-communication · opened 2026-12-24

- 2026-12-24 · ruled: which look, after a clickable preview of three layouts, three inks and three headlines — "two sides, sumi, A" → brief, call 1
- 2026-12-24 · ruled: scope — "This is a communication upgrade project - not just website" → the whole brief
- 2026-12-24 · ruled: logo, after four drawn options — "i like 4", the name tag → brief, call 4; contract 16
- 2026-12-24 · ruled: README and guides — a shorter README, new pages where each serves a specific purpose, and guides written from what the user needs to see → brief, calls 5 and 6; contract 11 and 15
- 2026-12-24 · ruled: the public repository description — replace it → done and read back from GitHub the same day
- 2026-12-24 · brief approved · next: harness-build, at the owner's scheduled time of 06:16
- 2026-12-24 · stops: as AGENTS.md, except look-and-feel refinements and previews are settled by the agent during the overnight build and shown at acceptance
- 2026-12-24 · ruled: how the build works — "You can delegate work to subagents when needed - especially doc revisions" → the build; helpers never run git, and the main agent checks and integrates their work
- 2026-12-24 · ruled: proof — "Run visual qa e2e for the page when it's built" → contract 18
- 2026-12-24 · ruled: GitHub automation — "don't forget about github ci and action for page release" → contract 9: site checks in CI, the Pages workflow, and the go-live steps
- 2026-12-24 · settled: the website is a plain folder that needs no build step, so "builds" in contract 1 and 9 means "checks and uploads" — fewer parts to break
- 2026-12-24 · settled: the version script also updates the install guide, because the versioned download commands live there — a release would otherwise leave them behind
- 2026-12-24 · settled: a page for setting up a coding agent joins the guides — that reader had no page of their own
- 2026-12-24 · settled: the agent guide carries the description and the install command, and leaves out the headline and the agent message, because that message is the link to the guide itself
- 2026-12-24 · settled: go-live starts by enabling Pages with GitHub Actions as its source, then the push — in the other order the first publication would fail
- 2026-12-24 · review: delta — fresh Opus — contract: 2 must-fix, 3 noted; critic (a newcomer’s advocate): 2 must-fix, 5 noted; all repaired
- 2026-12-24 · settled: a browser check joins the repo as `scripts/check-site`, because every later change to the page needs it — it fetches its own browser driver through uv, and envctl itself gains no dependency
- 2026-12-24 · review: the page’s look and motion — Impeccable’s two reviewers, two rounds each — final word “fix” from both, with their remaining points repaired afterwards and confirmed by recapture and by the new check, not by a third round
- 2026-12-24 · ruled: six comments on the finished page — sign the footer as GenMaster's is; "doctor says my backup is fine" and "my team can share it" read as opaque, as does "Start with one key"; the backup file should fade out; the opening should load the skill; "agent initiate all actions, even pop out the windows and tell user what to type - just that user does the secrete entering itself" → T10, T11; contract 4
- 2026-12-24 · settled: the agent section also says that export, backup and restore are commands you run yourself — the skill forbids an agent to run them, so "all actions" would promise too much
- 2026-12-24 · ruled: the page after the six comments — "lgtm" → T10 and T11 stand; acceptance of the delta still to be asked
- 2026-12-24 · review: the reworded public pages — fresh Sonnet, a newcomer who sees only those pages — 3 must-fix, 9 noted; the must-fix and most noted points repaired in T12. Left: "4 credentials to update", which is what envctl prints and is on the skill and product list for the next release
- 2026-12-24 · acceptance: approved at f162753 — "yes to both": merge, then go live (Pages, push of main and the archive tag, live check, homepage)
- 2026-12-24 · close: delta — ready to merge

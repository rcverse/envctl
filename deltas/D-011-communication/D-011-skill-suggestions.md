# D-011 — suggested edits to the operator skill

For the next release. The binary carries its own copy of `operator-skill/SKILL.md`, and `npx skills` serves the one on
`main`, so changing it alone would put the two out of step.

1. **Say that a printed key reaches the agent.** Under *Run the requested program*, add: “If the program prints a key, the
   value enters this session. Stop, tell the user, and suggest replacing the key.”
2. **Offer to clear up old copies.** After a save, when the user mentioned a `.env` file or `~/.zshrc`, tell them the old
   copy is still readable, and point to *Move a key out of .env or ~/.zshrc* in the usage guide. Leave the edit to them.
3. **Give terminal users the wording they see.** *Check health and inventory* could name doctor’s terminal headings,
   because the user reads “Your shell cannot find envctl.” where the agent reads “envctl on PATH is missing”.
4. **Link to the guides by reader.** Point setup questions to `docs/agent-setup.md` and moving Macs to `docs/recovery.md`.

Outside the skill, two product texts would help newcomers: restore’s “no credential list entry (Keychain value missing)”
reads like a fault for a new key, and “4 credentials to update” counts additions. The Homebrew description still says
“names-only workflows”.

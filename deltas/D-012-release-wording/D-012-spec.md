# D-012 — 0.5.1: skill, restore and Homebrew wording
D-012-release-wording · depth: normal · 2026-12-24 · source: ledger items "Operator skill and product wording" and "Homebrew description"

D-011 rewrote the public pages and left three texts for the next release, because they ship with the envctl program
or its Homebrew formula: the skill agents load, the restore preview, and the line Homebrew shows. This delta puts
them right for 0.5.1.

## The brief

**What you will get**
- An agent that sees a key in a program's output stops, tells you which key without repeating it, and suggests you
  replace it. The skill will say: "If the output shows a key, the value has entered this session. Stop and tell the
  user which key it was, without repeating the value. Suggest they replace it at the service that issued it, then
  save the new one with envctl."
- An agent that has just helped you save a key reminds you about the old copy, if you mentioned one. The skill will
  say: "If the user mentioned a copy in a `.env` file or `~/.zshrc`, tell them it is still there, and that any program
  or agent that can read the file can read the key. Offer the steps for clearing it up. Leave the edit to them, and do
  not open the file."
- The skill links to the right guide for setting up an agent, moving to another Mac, clearing up old copies, and
  matching doctor's messages in your terminal to the shorter ones your agent sees.
- Restore says what it will do. On a new Mac, "4 credentials to update." becomes "4 credentials to add." A mixed plan
  reads "2 credentials to add. 1 credential to update."
- For a key that is new to the Mac, restore says "Current: not on this Mac" in place of "Current: no credential list
  entry (Keychain value missing)", which reads like a fault.
- Homebrew describes envctl in the words of the website (call 1).

**What it will not do**
- Change what restore does, or the plain text that scripts and agents read. Only the view in your terminal changes.
- Remove the "Keychain value missing" warning where it reports a real fault: a name on envctl's list whose value is gone.
- Loosen any rule in the skill. Agents still never read your secret files, or run backup, restore or load.
- Rename "hidden from shell export" and "included in shell export" to Command and Shell in restore. The recovery guide
  explains them.
- Publish anything, or touch your installed envctl, your installed skill or your real keys (call 2).

**How you will be shown that it works**
- Restore, before and after: the same made-up backup previewed by 0.5.0 and by the new build, for a new Mac, a mixed
  plan and a real fault.
- The skill, before and after: a fresh agent given the old skill and one given the new, each put in the two situations
  with a made-up key. You see both replies.
- My checks: plain output unchanged byte for byte, the website's restore window still matching what envctl prints,
  every link in the skill leading to a real heading, Homebrew's own style check, and both full test suites.

**Your calls**
1. What should Homebrew say? I recommend "Keep API keys in your Keychain; coding agents ask by name, you type the key",
   because it matches the website's headline and says what sets envctl apart. The other choice, "Keep API keys in your
   login Keychain and give them to programs by name", suits people who use no agent, and loses that difference.
   **Ruled:** yes, the recommended line.
2. Where does this work stop? I recommend it ends merged on this Mac and not pushed. You then type `/release`, which
   pushes, publishes 0.5.1 and updates Homebrew, with your yes at each step. Pushing straight after the merge would put
   the new wording on the website, and in the skill people get through `npx skills`, before the program that matches it
   is out.
   **Ruled:** yes, merged on this Mac and not pushed; `/release` follows.

## The working contract

### Acceptance
1. `envctl skill --print` holds the printed-key instruction under *Run the requested program* and the old-copy
   instruction under *Verify the save*, with the meaning and the limits quoted in the brief.
2. The old-copy reminder depends on the user having mentioned the copy. The skill never tells an agent to look for,
   open or edit a secret file, and every existing prohibition and consent gate stays word for word.
3. The skill links, by full GitHub address on `main`, to agent setup, back up and move, *Move a key out of .env or
   ~/.zshrc*, and *Doctor findings*. A test resolves each address to a file and heading in this repository.
4. The attended restore summary counts additions as "credential(s) to add" and every other change (overwrite, list
   update, kept value newly listed) as "credential(s) to update", additions first, then decisions. A zero count is left
   out. The "already match" and "keeps the current credentials" summaries are unchanged.
5. The attended "Current:" line reads "not on this Mac" when a key has neither a Keychain value nor a list entry. A
   listed name with no value keeps its delivery setting and "(Keychain value missing)". An unlisted Keychain value keeps
   "no credential list entry".
6. Plain restore output, exit codes and restore behaviour are unchanged.
7. The recovery guide and the website's restore window show the new text, the guide drops the sentences that explained
   the old text, and the site acceptance test passes. Agent setup tells the user about the two skill behaviours.
8. `scripts/homebrew-formula` writes "Keep API keys in your Keychain; coding agents ask by name, you type the key", and the generated formula passes `brew style`.
9. Both trusted suites and `go vet ./...` pass.

### Decisions
1. Additions and updates are counted apart in the summary, matching the group headings below it.
2. The skill links to guides and copies none of their text, so the wording has one source. Full addresses, because an
   installed skill sits outside this repository.
3. Doctor's two wordings are paired by the troubleshooting guide's existing table, so the skill points there and holds
   no headings of its own.
4. The version stays 0.5.0 here. `/release` proposes the number and sets it, so the version commit and the release
   checks stay together. The changes are wording, which that procedure classes as a patch: 0.5.1.

### Touched seams
- Operator skill; attended restore view and its tests; Homebrew formula script; website restore scene.
- docs/recovery.md, docs/agent-setup.md, `public-files.txt`; docs/deferrals.md at close.

### Deferrals
- Publish 0.5.1, its Homebrew formula and the push of `main` — `/release`, straight after the merge.
- Update the owner's installed envctl and skill — after 0.5.1 is published, with the owner's go-ahead.
- Scope names in restore's delivery lines — the next change to restore's attended view.
Ledger: "Operator skill and product wording" and "Homebrew description" settled. The GitHub social preview and custom
domain keep their moments. No other item is due.

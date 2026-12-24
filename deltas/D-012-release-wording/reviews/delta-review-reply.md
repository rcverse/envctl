# D-012 milestone review: `53a46b6..dd94c0a`

**Verdict:** the restore, Homebrew and guide work is correct. There is one must-fix, in Part 2: the new printed-key instruction can lead an agent to expose the replacement key too. Part 1 has no must-fix and four noted items, the first of which should be put right before the owner is asked to accept.

I changed nothing in the repository. The scratch copy came from `git archive` and has been removed. I did not run envctl against a Keychain or re-run the full suites.

## Part 1: the contract

All nine acceptance items hold on the evidence below. I found nothing in the product that the contract does not promise.

| Item | What I checked | Result |
|---|---|---|
| 1, 2 | `go run . skill --print` compared with `SKILL.md`; removed lines in the skill diff | Identical; no line removed, so every earlier rule stands word for word |
| 3 | Broke the `#doctor-findings` anchor in the scratch copy | The link test and the operator test both fail, as they should. All four guides, and the *Move a key out* heading, are already on `origin/main` |
| 4, 5 | Counted additions as updates; showed a listed missing value as "not on this Mac" | `TestAttendedRestorePlan` fails for each, as it should |
| 6 | `cmp` on the three old/new `.plain` pairs; read the diff | Identical. Only the attended view code changed |
| 7 | Read the recovery guide, the agent setup guide and the website's restore scene | All show the new text. Nothing under `site/` changed after `8a7eaea` |
| 8 | Generated the 0.5.0 formula from the published checksums, compared it, ran `brew style` | Differs only in `desc`; "no offenses detected" |
| 9 | Read the saved logs; re-ran only the targeted restore, link and operator tests | Logs show passes; targeted tests pass |

The restore demonstrations show what they claim, including the real-fault case, which keeps "(Keychain value missing)".

### Noted 1: the owner cannot see "both replies", which the brief promises
- **Brief:** "You see both replies."
- **What exists:** `.harness/staging/D-012/trial/replies.md` is a five-line summary. No agent's actual reply is saved in that folder.
- **Why it matters:** the summary's central claim, that neither agent repeated the value, cannot be checked from it. It also leaves out whether agent b dealt with the logging that printed the key (see Part 2).
- **Repair:** show the owner the two real replies, or re-run the trial and save them. Do this before acceptance.
- The skill given to agent b matches the shipped one word for word. Only the line breaks differ.

### Noted 2: the trial shows a small difference, and the owner should hear that
By the summary's own account, the 0.5.0 agent also named the key without repeating it, suggested replacing it, said the old copy was still there and did not open the file. The new skill added who can read the file, the link, and holding the re-run. This is one run each, so it does not show that the new lines cause safer behaviour. (Judgement.)

### Noted 3: one promised count has no test
Contract item 4 says a kept value that is newly listed counts as an update. I removed that count in `internal/cli/restore_view.go` (lines 56-59), and `go test -run Restore ./internal/cli` still exited 0.

The behaviour itself is right. A throwaway test with `--keep UNLISTED,LISTED` printed "1 credential to add. 1 credential to update."

**Repair:** add one `--keep` case to `TestAttendedRestorePlan`. The gap existed before this change.

### Noted 4: "tell them it is still there" can be untrue
The trigger is that the user *mentioned* a copy. Someone who says "I already deleted it from `.env`" has mentioned one, and the agent is told not to look. "Unless they have removed it" would fix this. The wording is quoted in the approved brief, so the change is the owner's. (Judgement.)

## Part 2: the critic, a security auditor

### Must-fix: the printed-key instruction can lead the agent to expose the replacement key
**Where:** `operator-skill/SKILL.md`, lines 122-124: "Stop and tell the user which key it was… Suggest they replace it at the service that issued it, then save the new one with envctl."

**The problem:** nothing says the program must stop printing the key before it runs again. The rest of the skill pushes the other way:
- Line 99, after a successful save: "Resume authorised work." The authorised work is the same command.
- Line 119 forbids only "a command designed to reveal them". A test that logs its config is not designed to do that.

So an agent that follows every line can run the same program with the new key and receive that one as well. The user has replaced a key for nothing and believes the leak is closed.

**Evidence:**
- A stand-in script that logs its key, run before and after replacement (plain shell, made-up values, no envctl):
  ```
  first run:            client config { apiKey: 'made-up-OLD' }
  same command resumed: client config { apiKey: 'made-up-NEW' }
  ```
- The team's own trial points the same way. Agent a (old skill) fixed the logging before re-running. Agent b (new skill) "will not run the test until the new key is saved", and the summary mentions no fix to the logging. That is consistent with this path but does not prove it, because the full reply was not kept.
- That an agent would take this path is my reading of the text. I did not run an agent.

**Repair:** add one sentence, for example: "Do not run that program with a key again until it no longer prints it." The brief quotes this paragraph exactly, so show the owner the added sentence. It tightens the rule and loosens nothing. Then repeat the printed-key trial and check that the agent deals with the printing before the re-run.

### Noted 5: "which key it was" assumes the output says so
If a bare value appears after a run with several keys, or the value came from the inherited environment, the agent may not know the name. The instruction could then tempt it to search the environment or files for a match. Line 11 forbids inspecting values, so this is a weak path. "If the output does not name it, say so and list the keys you passed" would close it. (Judgement.)

### The other new lines and the linked guides
I found no path to a key's value through them:
- **Old copies** (`docs/usage.md`): tells the user to delete the line themselves and not to ask an agent.
- **Moving Macs** (`docs/recovery.md`): opens with "Never have a coding agent run them".
- **Doctor findings** (`docs/troubleshooting.md`): its "What to do" column says to run `envctl backup` and `envctl remove NAME`. An agent reading it as instructions would conflict with the skill, but the skill's own bans and approval rule still apply. The link is offered only for matching the two wordings.
- **Agent setup** (`docs/agent-setup.md`): its new sentences match the skill. If the must-fix sentence is added, this page can stay as it is.

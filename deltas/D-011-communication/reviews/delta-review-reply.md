# D-011 delta review: branch `D-011` at c9ba1ae against `main`

**Verdict:** four must-fix findings, two in each part, all small. The security guide keeps every warning. The four guides I compared line by line with their old versions (usage, recovery, troubleshooting, security) lost no fact. The remaining trust risk is in the README and on the website, where Command scope reads as stronger than it is.

I edited nothing in the repository. Mutation tests ran in a scratch clone, since deleted.

**Uncommitted change, not mine:** `.github/workflows/check.yml` became modified while I was reviewing. It splits the "Documentation, website and conformance" step into two. It is harmless and covers the same tests, but it is not in the commits I reviewed. Under AGENTS.md "Unexplained change", someone should claim it.

## Part 1: the contract

**1.1 MUST-FIX. The check does not cover the commands and receipt in the agent demo (contract 5).**
- Contract 5 says "A check fails if a shown command or line drifts". `internal/cli/site_acceptance_test.go:102-118` reads only `<p class="l">` lines inside `data-envctl` blocks.
- Not checked:
  - the whole "With your agent" tab, including `STRIPE_API_KEY set`
  - the commands typed in the terminal tab
  - the scope section's command lines
  - the skill install block
- Proof: in the scratch clone I changed `site/index.html` to show four things envctl does not have:
  - `envctl --plain request STRIPE_API_KEY`
  - `STRIPE_API_KEY stored`
  - `envctl run --with STRIPE_API_KEY …`
  - `envctl skill --preview` / `--install`
```
go test -count=1 -run 'TestPublicSite|TestPublicDocumentation' ./internal/cli              -> ok 0.355s
go test -tags=acceptance -count=1 -run 'TestAcceptanceSite' ./internal/cli                 -> ok 3.089s
```
- `docs/product.md` ("tests hold its terminal text to what envctl prints") therefore says more than is true.
- Fix: assert the demo's commands and the `NAME set` receipt. The acceptance test already runs `set`; add `--no-tui ask`, and check the shown flags.

**1.2 MUST-FIX. Two lists the owner was promised are not recorded anywhere I could find.**
- The brief promises "A list of every fact and warning that left the README, with where it lives now". Contract 11 says "a move table proves it". Task T5 is ticked with that table as its check.
- The brief also promises "Suggested skill edits come as a list".
- `git grep -niE "move table|suggested skill|skill edits" -- deltas docs` finds only the promises. I also looked through the notes and drafts in `.harness/staging/D-011` and found neither list.
- If they exist only in a session, write them into the delta folder before acceptance. My own README comparison is in 2.2 and 2.3.

**1.3 Noted. The agent guide does not carry two of the four shared phrases (contract 10).**
- `docs/for-agents.md` has neither the headline nor the agent message. `site_test.go:55-58` checks neither there.
- Leaving them out is sensible, because the message points to that very page. But no `settled` line says so, and `docs/design.md` claims "the agent pages share one headline … one agent message, and tests compare them".
- Add a settled line and correct that sentence.

**1.4 Noted (judgement). The go-live order will produce a red run and a dead link.**
- Contract 9 says push first, then enable Pages. The push to `main` touches `site/**`, so `pages.yml` starts at once. I expect its deploy job to fail while Pages is disabled; I could not test this.
- `README.md:11` "See it work" will also lead nowhere until the deploy succeeds.
- Tell the owner to enable Pages with Actions as its source before pushing, or to expect one failed run and re-run it.

**1.5 Noted (judgement). The "made up" label is far from the demo.** Contract 5 is met, but only by the last line of the footer (`site/index.html`, `.made-up`). The README puts the same note directly under its clip.

**Checked and sound**
- No product code, bundled skill or `SECURITY.md` changes.
- No deleted documentation check: every moved needle has a new home, and link anchors are now checked too.
- The other tool's name appears in no tracked file.
- README is 1,015 words.
- The workflow's new action versions exist, the deploy job has only `pages: write` and `id-token: write`, and it runs only from `main`.
- In Chrome at 390, 768, 1024, 1440 and 1920 px, with motion, with reduced motion and with the script blocked: no sideways overflow and no outside requests. The finished state was readable in the 1440 px reduced-motion capture I viewed.
- My contrast probe flagged only text on the split ink background, which it cannot read, and deliberately covered values.
- The three `settled` lines leave the brief true.
- T8 is still open in the plan, as expected.

I did not re-run the full suites, Safari, or the keyboard and copy-button checks.

## Part 2: where a reader could trust envctl too much, or lose a warning

**2.1 MUST-FIX. The README says only the named program can read a Command key.**
- `README.md:61`, row "Who can read it", column Command: "The program you name".
- `docs/security.md:32` says an agent or tool with unrestricted local execution "Can query Keychain or read files on disk … Whenever it runs, whatever the scope". README line 96 says much the same, so the README contradicts itself in the table a newcomer is most likely to remember.
- The old README had no such claim.
- Fix: make the row about delivery, for example "Who envctl gives it to", or add "and anything that can run any command on your Mac".

**2.2 MUST-FIX. The warning that Command does not ask permission has left the README and never reached the website.**
- Old `README.md:223-225`: "Command scope requires a name each time, without prompting you for permission again. An unrestricted agent can run other commands on your Mac."
- It now lives only at `docs/usage.md:89-90` and `docs/security.md:98-99`. `grep -n "permission again\|without prompting" README.md site/index.html` finds nothing.
- The front pages lean the other way:
  - README: "You name it each time"
  - Website heading: "You decide who gets it"
  - Website Command table: "Your coding agent … not given"
- A newcomer can reasonably conclude that they approve each use. In fact the agent supplies the name, and nothing asks the user.
- Contract 11 technically allows the move. I mark it must-fix because this is the misunderstanding most likely to hurt someone.
- Fix: one sentence in the README's limits or scope section and in the website's Command panel, such as "envctl doesn't ask you again: an agent that can run commands can name the key itself."

**2.3 Noted. Two smaller README warnings now live only in the guides.**
- "Running `envctl export` on its own prints values. Keep this step in your own terminal." The README (line 66) and the website both show the `export` line without it. It is kept at `docs/usage.md:123-124`.
- "The program also inherits its parent's environment", so `--only` does not limit what the program sees. It is kept at `usage.md:87` and `security.md:17`.
- The first deserves a short clause beside the README's `eval` line.

**2.4 Noted (judgement). No page says that a printed key goes back to the agent.**
- The website says "your agent sees the test's output" (step 4) and, separately, that a program can print the key (limits). Nobody joins the two, under a heading that says "The key stays covered".
- The old pages did not join them either.
- Suggested addition to the second limit: "If it prints the key, your agent sees it."

**2.5 Noted. One "Yes" row in the security guide is too broad.**
- `docs/security.md:39`: "envctl's command output shows names only". `export` and `load` print full values, as lines 104-105 of the same page say.
- The old page had the same flaw ("Names-only CLI output"), but the new wording states it more flatly.
- Fix: "apart from `export` and `load`".

**2.6 Noted. The agent guide's location check is softer.**
- Old: "Confirm you are on the user's Mac." New (`docs/for-agents.md:11-16`): "Judge this from what they tell you", with advice for an agent that already knows it is in a container.
- An agent can check this itself, so restore the instruction. Every consent gate is still there.

**2.7 Noted. A restore also resets the backup record, and no guide says so plainly.**
- `docs/recovery.md:137` says "Each successful backup records its time …". `internal/cli/restore.go:390` also writes the record after a successful restore, including one where you kept this Mac's newer value.
- `doctor` can then report the backup as covering a key whose current value is not in the file. The "values are not checked" warning still applies.
- This gap is older than this delta. One clause would close it.

**Claims checked against the source and found accurate**
- The quoted error and doctor messages in troubleshooting exist in the source.
- The entry window's keys, cancel rules and five-minute limit are right.
- The rules for restore conflicts, `--yes` and `--identity` are right.
- `run` skips unknown names and stops on a Keychain read failure, as described.
- The website's four limits agree with the security guide.

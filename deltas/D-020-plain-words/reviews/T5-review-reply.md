# Review reply — D-020, tasks T3, T4 and T5

Read at `cfb48fd`, against `607b6c7`. Trials ran in a scratch copy made by `scripts/play`, with made-up keys and the stand-in for the Keychain.

## Answer

**Yes, in places.** The skill still has every rule on approval and refusal, but the rule on values is narrower in two places: it covered secrets and credentials, and it covers "keys"
(finding 1). Several plainer sentences promise more than envctl does. The two that matter most are "envctl prevents accidents" (finding 2) and "only programs started with this key's name
get it" (finding 3). Six places in the security guide are not true in every case (findings 5 to 9, and 12).

The main contract sentence holds: the README (115) and the security guide (6 to 8) both say that an agent that may run any command can get any saved key, through envctl or `security`, and
that nothing asks first. The README, the skill and the guide give Shell and Command the same explanation.

There are 12 findings: 3 to repair before acceptance (1 to 3), 5 of medium weight (4 to 8), 4 small (9 to 12).

## Findings

### 1. The rule against asking for a value covers fewer values — repair

- **Where:** `operator-skill/SKILL.md` 10 to 13 and 222 to 228. The standing instruction also stands in `README.md` 66 to 72, `docs/agent-setup.md` and `site/index.html`.
- **Sentences:** "Use envctl for my API keys. […] never ask me to paste a key into chat, a file or a command. […] Never look at or print a key." And: "Never request, capture, print, inspect, or
  transmit key values or parts of them."
- **What is wrong:** the old words were "Use envctl for secrets", "never ask me to paste a value", "Never inspect or print values" and "credential values". They covered a database password, a
  token or a connection string. "My API keys" does not, read literally, and nothing in the skill says that "key" includes them. The standing instruction matters most, because it works in every
  project before the agent has loaded the skill. An agent that needs `DATABASE_URL` or `MAIL_PASSWORD` has no instruction there. envctl saves both kinds, and the README (119) says so.
- **How I know:** the diff, and a search of both versions of the skill for "secret", "password", "token" and "credential". At `cfb48fd` no line says what a key is. That an agent would read it
  so narrowly is judgement.
- **Words I would use:** in the standing instruction, in all four files: "Use envctl for my API keys, tokens and passwords. Work with their names, and never ask me to paste one into chat, a
  file or a command. […] Never look at or print one." In the skill, after line 11: "Here a *key* is any secret that a program reads: an API key, a token, a password or a connection string."

### 2. "envctl prevents accidents" has lost its condition — repair

- **Where:** `README.md` 113, `docs/security.md` 3 to 4.
- **Sentence:** "envctl prevents accidents: keys in chats, in files, in the output your agent reads."
- **What is wrong:** the old README said "It **helps** an agent **that follows instructions** work without your keys in the chat", and the old guide said "When your coding agent cooperates". The
  new sentences promise the result with no condition. The guide itself denies each part: a key pasted into the chat, "envctl cannot stop that" (100); output, "Partly" (36); a program that writes
  the key to a file, "No" (38). The README no longer says anywhere that an agent can ignore the skill, and its reader may read nothing else.
- **How I know:** the texts, a search of the README for "ignore" and "follows", and trials. A 7-character key came through a pipe as it was. So did a key in base64. A program wrote its key to a
  file.
- **Words I would use:** README: "envctl helps to prevent accidents: keys in chats, in files, in the output your agent reads. It relies on your agent to follow the skill, and an agent can ignore
  it. **It is not a lock against an agent that may run any command.**" Guide: "envctl helps to prevent accidents: […]". Its line 11 already has the condition.
- **Note:** the README sentence stands in the preview that the owner approved, so the change is the owner's to accept.

### 3. "Only programs started with this key's name get it" is said of the key, and is true only of envctl — repair

- **Where:** `operator-skill/SKILL.md` 21, 75 and 89; `README.md` 46, 98 to 100 and 109.
- **Sentences:** "Press Enter to keep Command, so that only programs started with this key's name get it." "**Command**: only a program started with `envctl run --only NAME` gets the key." "or only
  the ones I start with its name?"
- **What is wrong:** any program that runs as the user can get a Command key through `security`, and any agent can name it. The security guide says so (6 to 8). The user reads the quoted sentence at
  the moment of choosing, often with no other page open. The old words kept the actor: the README's row was "Who **envctl gives it to**", and the skill said "I can give it to the test by name without
  loading it in every terminal". "The ones **I** start" is narrower still, because another agent or program can start one too.
- **A caution has also moved away.** The old README said directly under the table: "**envctl doesn't ask you again each time.** An agent that may run commands on your Mac can name the key itself,
  whichever scope you choose." That is gone from the section. What is left there is line 109: "If you let agents run any command in your terminal, leave the line out and use Command." Alone, it reads as
  if Command keeps the key from such an agent. The limit follows only in the next section, and does not name Command.
- **How I know:** `internal/store/store.go`, `GetLocked`: envctl reads a key with plain `/usr/bin/security find-generic-password … -w`, which any program can run. In the trial,
  `envctl run --only DEPLOY_TOKEN -- …` gave a Command key to a script with no question, and the stand-in for `security` gave the same key without envctl.
- **Words I would use:** make envctl the actor.
  - Skill 89 and README 46: "Press Enter to keep Command, so that envctl gives it only to programs started with this key's name."
  - Skill 21: "**Command**: envctl gives the key only to a program started with `envctl run --only NAME`."
  - Skill 75: "Should every program in a new terminal get this key, or only programs started with its name?"
  - README 98, the heading of the column: "Who envctl gives the key to".
  - README 109, added at the end: "Command does not stop such an agent: it can name the key itself, and envctl does not ask you."
- **Note:** the owner approved this wording in both previews, and the entry window has it too (`internal/entry/scripts.go`, `who_command`, from before `607b6c7`). Change them together or not at all,
  because the contract asks for one explanation.

### 4. The README's example skips the approval that the skill demands — medium

- **Where:** `README.md` 44 to 46.
- **Sentences:** "**You** Transcribe the voice memos in `~/Memos` with OpenAI." … "I'll wait here."
- **What is wrong:** the skill lets an agent use a Command key only if the user "explicitly names that key or confirms its exact name for this use" (42 to 44). In the old example the user named
  `STRIPE_API_KEY`, and the agent said "I'll wait here and run the test once the save is confirmed". Here the user names no key, and the agent never says that it will use the key after the save. The
  skill's own version keeps that sentence (91). The README is the example that most people, and agents that read it, will copy.
- **How I know:** comparison of the texts. That it weakens the rule is judgement.
- **Words I would use:** end with "I'll wait here, and start the script with it once envctl has saved the key."

### 5. "It cannot show a whole key" is false — medium

- **Where:** `docs/security.md` 85 to 86.
- **Sentence:** "It cannot show a whole key, and it takes no key from an option, an environment variable or standard input."
- **What is wrong:** `envctl export` prints whole keys on the screen, and so does `load`. The same page says so (34 and 144 to 145), and the README warns of it (109). The old words, "has no full-value
  display", meant a screen for looking at a key.
- **How I know:** `envctl export` in the trial printed `export GITHUB_TOKEN='made-up-value-0123456789'`.
- **Words I would use:** "It has no screen that shows a whole key: `peek` shows eight characters. But `export` and `load` print whole keys, for a shell to load. envctl takes no key from an option, an
  environment variable or standard input."

### 6. The table says that envctl stops a key on a command line or in a log — medium

- **Where:** `docs/security.md` 34.
- **Sentence:** "A key on a command line, in a log or in JSON | **Yes** | envctl's output has names only […]", under the heading "Does envctl stop it?".
- **What is wrong:** it is true of envctl's own commands and output. The row reads as if envctl stops the danger itself. A program that got the key can put it on a command line or in its own log, and
  row 38 answers "No" to that.
- **How I know:** a script under `envctl run --only OPENAI_API_KEY` started another program with the key as an argument. `ps` showed `perl -e sleep 2 made-up-openai-value-0123`. The claim about envctl
  itself holds: it saves through the standard input of `security -i`, and the process that masks showed only `envctl __mask 2` in `ps`, with an empty environment.
- **Words I would use:** the danger: "envctl itself puts a key on a command line, in a log or in JSON". Add to the reason: "A program that has the key can still do all three."

### 7. `scan` does not find every copy — medium

- **Where:** `README.md` 92, `operator-skill/SKILL.md` 124 to 126, `docs/security.md` 81 to 83.
- **Sentences:** README: "looks through the `.env` files of your projects […] and lists every line that still has a copy." Skill: "lists each line that still has a copy." Guide: "It opens the files named
  `.env` or `.env.something` there", and "does not look in code, in other files or in Git history".
- **What is wrong:** `scan` skips hidden folders, `node_modules`, `vendor` and other dependency folders, samples such as `.env.sample`, `~/Library`, other disks and files over 1 MiB. A user who deletes
  every listed line can believe that no copy is left while an agent can still read one. `docs/usage.md` and the help page list these limits. The security guide does not. The old texts had the same gap.
- **How I know:** `internal/projects/find.go`, `visit` and `envFile`. I put one saved key in `shop/plain/.env`, `shop/.worktree/.env`, `shop/vendor/lib/.env` and `shop/.env.sample`. `scan` listed the first
  and named none of the other three.
- **Words I would use:** README and skill: "lists every line **it finds** that still has a copy". Guide, at the end of the item: "It skips hidden folders, folders of dependencies such as `node_modules`, and
  samples such as `.env.example`, so a copy there does not show."

### 8. Most release files have no signature — medium

- **Where:** `docs/security.md` 168.
- **Sentence:** "The files carry only the signature that Go gives every program, which says nothing about who made it."
- **What is wrong:** Go signs only programs for Macs with Apple silicon. The Intel Mac file and the Linux files have no signature at all. The old sentence had the same fault, and "every program" makes it
  wider.
- **How I know:** I built with `CGO_ENABLED=0 go build`, as `scripts/release-candidate` does, without its `-trimpath`, `-buildvcs` and `-ldflags` options. `codesign -dv` gave: `darwin/arm64`
  "Signature=adhoc"; `darwin/amd64` "code object is not signed at all"; `linux/amd64` the same.
- **Words I would use:** "envctl is not notarised by Apple, and no signature says who made its files. The file for Macs with Apple silicon carries the automatic one that Go adds. The others carry none."

### 9. A saved key under another variable name is not masked — small

- **Where:** `docs/security.md` 130 to 131.
- **Sentence:** "It puts `[NAME masked]` in place of each whole key: the keys that envctl gave the program, and saved keys that the program got from your terminal."
- **What is wrong:** envctl finds the second kind by variable name. A saved key that stands in the terminal under another name goes through as it is. envctl's own `--only API_KEY=SHOP_API_KEY` makes such a
  terminal. The old sentence had the same gap.
- **How I know:** `internal/cli/mask.go`, `masksFor`. Inside `envctl run --only API_KEY=OPENAI_API_KEY`, a second `envctl run --only DEPLOY_TOKEN` printed `$API_KEY` as `made-up-openai-value-0123`. Under
  its own name it came out as `[OPENAI_API_KEY masked]`.
- **Words I would use:** "[…] and saved keys that the program got from your terminal under the same name."

### 10. "Never add it for them" covers one line in one file — small

- **Where:** `operator-skill/SKILL.md` 169 to 170.
- **Sentence:** "adding the line to their own `~/.zshrc`. Never add it for them."
- **What is wrong:** the old rule was "Never enable export for them", which covers any way: `~/.zprofile`, a project's `.envrc`, a tool's settings. The rule at 202 forbids running `export`, not writing it into
  a file.
- **How I know:** the diff; the effect is judgement.
- **Words I would use:** "Never add it for them, there or in any other file."

### 11. One old limit is missing — small

- **Where:** `docs/security.md` 40.
- **Sentence:** "Somebody who gets into your Mac account, guesses a weak passphrase or steals an identity file".
- **What is wrong:** the old row began with "Compromised Keychain". Somebody who has a copy of the Keychain's file and its password does not need your account. The contract asks that every limit is still
  stated.
- **How I know:** the old page, line 45. The new page does not say it elsewhere.
- **Words I would use:** "Somebody who gets into your Mac account or your Keychain, guesses […]".

### 12. `peek` can tell its caller more than "you looked" — small

- **Where:** `docs/security.md` 104.
- **Sentence:** "whoever ran `peek` gets only the message that you looked."
- **What is wrong:** for a short key the caller learns that it has fewer than 12 characters. After a cancel or a time-out it gets that message.
- **How I know:** `envctl --no-tui peek SHORT_PIN` through a pipe answered `envctl: SHORT_PIN is too short to peek safely`, exit 1.
- **Words I would use:** "whoever ran `peek` gets no characters, only a message that you looked, or why you did not, such as a key that is too short."

## Anything else I saw

- `README.md` 46, "press Enter twice": the skill (81 to 83) has the agent tell the user to check the number of characters before the second Enter. The old README did too. "Press Enter, check the number of
  characters, and press Enter again" keeps it.
- `README.md` 92, "`envctl migrate` shows the keys in your zsh startup files": it shows names and never a key. "Lists the keys […] by name" cannot be misread.
- `README.md` 121 dropped the advice to read the security guide "before you give an agent shell access".
- `README.md` 48 to 50: the text describes the voice memos, and the moving picture still shows the checkout test. The plan has this in T9. Until then the two disagree.
- `operator-skill/SKILL.md` 101, "The same programs get it as before": for a Shell key, terminals that are open keep the old key. When a key is replaced because it leaked, the user should hear that.
- `docs/security.md` 147, "`backup` writes every key": with `--only` it writes the named ones.
- Rules that became stronger: no "characters of a key" from `peek`, the warning that `export` prints keys, and the plan shown before approval of an installation.
- The new checks in `documentation_test.go` hold the sentence on agents that may run any command. No test holds the words of findings 1 and 10, so a later edit can narrow them again unseen.

## What I did not check

- The real Keychain. That `security` gives a key with no question rests on envctl's own code, which reads it that way, and on what I know of macOS. A locked Keychain asks for its password first, so
  "nothing asks" is for an unlocked one, the usual state after login.
- Real windows of Ghostty and Terminal.app, the timing of pastes (`docs/security.md` 96 to 101), and what a screen recording keeps. I read that code and did not try it.
- `migrate`, `restore`, `load` and a backup with a passphrase: read in part, not run. Linux and the release workflow: not run.
- The claim about Claude Code's sandbox (`docs/security.md` 137).
- The other guides, and the website beyond its changed lines.
- Tests: I ran those on public documents, the skill and `peek` in the scratch copy. One failed, `TestPublicTreeScan`, because the copy is no Git repository. I did not run the whole suite.

# Report — D-020, the whole delta

Read at `1ade23f` against `fa1b9fe`. Trials ran in a made-up home from `scripts/play`, with made-up keys and the stand-in for the Keychain.

**Verdict:** not ready to accept as it stands. No command changed what it does, and the plain surface holds. But 11 places tell the reader something untrue or unsafe that they will act on, or
break item 1 of the contract. All are repairs of words. The worst is new in this delta: the screen's advice for a damaged list, followed to its end, empties envctl's list of names (2.1).

- Part 1: 2 must-fix, 3 noted.
- Part 2: 9 must-fix, 10 noted.

---

## Part 1 — the contract

### What holds

- **Plain surface (item 6, demonstration 2).** I ran `scripts/compare-plain fa1b9fe`: "223 plain cases, 25 differ". All 25 are help pages or `skill --print`.
- **Website (item 14, demonstration 4).** I ran `scripts/check-site`: 33/33 at each of six widths.
- **Plain tests (demonstration 5, first half).** `internal/cli` has 447 plain tests, as the request says, and they pass, with the 74 in the other packages. Two that check the list of public files failed in the clone only because
  the Go cache stood in it. They pass in a clean copy.
- **Example (item 13).** No page, help text or picture shows the checkout test. I looked at frames of both moving pictures.
- **Skill (item 7).** Since `9832b19` only one link changed.
- **Limits and options (items 5, 12).** I found no option, exit code or limit of the old help pages or guides that is gone. One limit became less exact (2.3), and one repair instruction became worse (2.1).
- **Settled lines.** All three leave the brief true.
- **Item 1 does not hold** in the two places below, nor in 2.1 and 2.4.

### 1.1 Doctor says that new terminals load the keys when they do not — must-fix

- **Where:** `internal/doctor/hook.go:31`
- **Sentence:** "~/.zshrc has envctl's loading line, so new terminals load your Shell keys."
- **Wrong when:** the line is there and never runs: below a `return` or `exec tmux`, or inside an `if`. `HasHook` only looks for a line with that text. Troubleshooting (114) and `migrate` both know this case.
- **How I know:** I put `return` above the line in the made-up `~/.zshrc`. Doctor showed ✓ with this sentence. A new shell printed `loaded=` with nothing after it. The old sentence, "Your ~/.zshrc has the
  line that loads your Shell keys", did not promise the result, so this is new. It breaks "true in every case that shows it", and it sends someone whose program lacks a key away from the cause.
- **Words:** "~/.zshrc has envctl's loading line. It loads your Shell keys in each new terminal, unless something above it ends the file early."

### 1.2 On the home page, "these keys" are not named — must-fix

- **Where:** `internal/cli/doctor.go:191` and `:204`, shown by `internal/cli/home.go:131`
- **Sentences:** "Your Keychain has these keys, but envctl does not use them, because their names are missing from its list." "envctl knows these names, but their keys are missing from your Mac's Keychain."
- **Wrong when:** there are two or more such keys and the user runs `envctl` alone. The home page shows the summary and drops the details, where the names are.
- **How I know:** seen on the screen in both cases. No name follows. In the first case the page also says "No keys saved yet" above it. Item 1 asks that a sentence names the thing.
- **Words:** put the names in the summary, as the backup line there does: "envctl knows the names DEPLOY_TOKEN and NEW_KEY, but their keys are missing from your Mac's Keychain."

### 1.3 T10 changed README sentences that no `settled` line tells the owner about — noted

- **Where:** `README.md:19`, `:91`, `:112`, `:118`, `:121`; `deltas/D-020-plain-words/D-020-status.md`
- **What:** the owner approved the README's preview (call 3). The log settles three changes to it. T10 made more: "without showing it to your agent" became "without pasting it into a chat", and line 118 now recommends
  Claude Code's sandbox. The second is advice on security that the brief does not have, and it is wrong (2.2).
- **How I know:** `git diff 9832b19 HEAD -- README.md`, beside the log.
- **Words:** one `settled` line that lists them, before the owner reads the README.

### 1.4 The pictures and the website leave out the condition on Shell — noted

- **Where:** `docs/images/command.gif`, `docs/images/entry.gif`, `site/index.html:92-94`; the claims at `README.md:50` and `site/index.html:123`
- **Sentences:** "The text in the window on the right is envctl's own." "The envctl text is what envctl prints."
- **Wrong when:** always. The real window has one more line under Shell: "New terminals need envctl's loading line in ~/.zshrc. To see it, run envctl doctor." Without it, Shell reads as if every new terminal gets the key
  at once. Item 4 asks for one explanation. Only the foot of the website (289) says "shortened in places".
- **How I know:** the frames beside the real `envctl set` screen.
- **Words:** add the line to the scene, or write "envctl's own, shortened" in both captions.

### 1.5 Two demonstrations cannot be checked from the repository — noted

- **What:** demonstration 3 (the fresh readers) has only the commit message of `fcd3f5d`: no questions, no answers, no list of the repaired places. The page of demonstration 1 is outside the repository, as the request says.
- **Words:** put the readers' wrong answers and the third reader's answers beside the before-and-after page, so that the owner can see them.

---

## Part 2 — the critic

### Must-fix

### 2.1 The advice for a damaged list makes the user delete their list

- **Where:** `internal/cli/wording.go:211`, used by `:138`; `docs/troubleshooting.md:173`
- **Sentence:** "Line 1 of envctl's list of names is damaged […] Delete that line. Then check your keys: envctl doctor"
- **Wrong when:**
  - *Line 1 is damaged.* It is the header, `envctl-index v1`. Without it, every other line counts as damaged, and always as "line 1". The user is told to delete line after line until none is left.
  - *Another line is damaged.* Deleting it makes envctl drop a key that it could have kept. Doctor then asks the user to type that key again.
- **How I know:** I changed one letter of the header and followed the advice. "line 1" came back five times. The file was then 0 bytes, `envctl list` showed nothing, and doctor said "Keychain items not in the index:
  GITHUB_TOKEN, OPENAI_API_KEY — re-enter". Each choice of Shell or Command was gone. With `OPENAI_API_KEY exprt` in place of `export`, deleting the line cost that key in the same way. The old text said "Restore it from a copy, or
  rebuild it by hand", so this is new.
- **Words:** for a damaged line: "Correct that line, and do not delete it. Line 1 is: envctl-index v1. Every other line is a key's name, a space, and export for Shell or hidden for Command." Keep "Delete that line" only for a name that
  stands there twice (`:139`). Say the same in troubleshooting.

### 2.2 Claude Code's sandbox is offered as the remedy, and it does not keep a key from the agent

- **Where:** `README.md:118`; `docs/agent-setup.md:125`
- **Sentences:** "**An agent that may run any command can get any saved key** […] Limit what your agent may run, for example with Claude Code's sandbox." "Deny `envctl run` to the agent if it must not have that."
- **Wrong when:** a reader turns the sandbox on and believes that the saved keys are out of reach. The linked section says the opposite (124), and so does `docs/security.md:138`. Denying `envctl run` is not enough either:
  `security` still reads the Keychain, and so does `envctl export` for Shell keys.
- **How I know:** the three pages side by side. envctl reads a key by starting `/usr/bin/security`, so where `envctl run` works, `security` works. Claude Code's sandbox reference says of the places that the sandbox hides by default: "Environment
  variables, the macOS Keychain, […] aren't covered." I did not run a sandbox.
- **Words:** README: "Limit which commands your agent may run. A sandbox such as Claude Code's does not do this by itself: a command in it can still read your Keychain." Guide: "If the agent must not have your keys, deny it `envctl` and
  `security`, and any command that can start them."

### 2.3 With Command keys, a backup loads nothing on Linux, and nothing says so

- **Where:** `docs/troubleshooting.md:211`; `README.md:121`; `site/index.html:263`; `docs/recovery.md:3-4`; `internal/cli/help.go:34`
- **Sentences:** "**`envctl load` prints nothing.** The file is damaged, or the passphrase or identity file is the wrong one." "On a Linux computer, envctl can only load your keys from a backup, for the programs you start there."
- **Wrong when:** the reader kept Command, which every page recommends and the window has chosen at first. `load` leaves Command keys out, and without `--only` it does not mention them. Troubleshooting then blames a good file and a good passphrase.
- **How I know:** I set all four made-up keys to Command, ran `envctl backup`, then `envctl load --identity …`: exit 0, 0 bytes on stdout, 0 bytes on stderr. With another identity file, and with a file cut short, envctl gave a message and exit 1.
- **Words:** troubleshooting: "**`envctl load` prints nothing, and no message.** All the keys in the backup are Command keys, and `load` gives only Shell keys. On your Mac, run `envctl scope NAME shell` for each key that Linux needs, and make a new
  backup. If the file is damaged or the passphrase is wrong, envctl says so." README and website: "can only load your **Shell** keys from a backup". `docs/recovery.md`, Load keys on Linux: add the same step with `envctl scope`.

### 2.4 "Gives each one only to the programs you choose"

- **Where:** `internal/cli/home.go:114` (the first screen a newcomer sees); `site/index.html:7`, `:13`, `:126`
- **Sentence:** "envctl keeps your API keys in your Mac's Keychain, and gives each one only to the programs you choose."
- **Wrong when:** an agent runs `envctl run --only NAME`. Then the agent chooses, and envctl does not ask. A Shell key goes to every program in a new terminal. The website says so itself (226, 259).
- **How I know:** `cmdRun` in `internal/cli/delivery.go` asks nothing. The word "only" is new: the old website said "gives them to the programs you choose". It promises the lock that the brief says envctl is not. The weight is judgement.
- **Words:** "envctl keeps your API keys in your Mac's Keychain, and gives them by name to the programs that need them."

### 2.5 "envctl has no way to show a whole key"

- **Where:** `docs/usage.md:224`; `docs/troubleshooting.md:99`; `internal/cli/help.go:68`, `:243`, `:264`
- **Sentences:** "envctl has no way to show a whole key." "envctl has no other way to show it." "envctl cannot show a whole value." "You type it, and envctl never prints it."
- **Wrong when:** the key is a Shell key. `envctl export` prints it whole, and the same guide says so (185).
- **How I know:** `envctl export --only OPENAI_API_KEY` printed `export OPENAI_API_KEY='made-up-openai-value-0123'`. The earlier review found this sentence in the security guide (its finding 5). It was repaired there and not here.
- **Words:** "`peek` never shows a whole key. `envctl export` does print your Shell keys, for a shell to load." In help for `set`: "You type it, and set never prints it."

### 2.6 Apps from the Dock can get Shell keys

- **Where:** `docs/usage.md:171-172`
- **Sentence:** "Apps that you open from the Dock or Finder do not read `~/.zshrc`, so they do not get Shell keys this way."
- **Wrong when:** the app is VS Code, or an editor built on it. It starts a shell to read `~/.zshrc` and takes the environment from it. This reader works with a coding agent every day, often inside such an editor. They will add the loading line and
  believe that the agent there does not have the keys.
- **How I know:** the VS Code FAQ, "Resolving shell environment fails": "when launched via a UI gesture, VS Code will start a small process to run (or "resolve") the shell environment defined in your .bashrc, .zshrc […]". I did not try
  it. The old guide had the same sentence.
- **Words:** "Most apps that you open from the Dock or Finder do not read `~/.zshrc`. Some editors do, such as VS Code: they, and the agents in them, then have your Shell keys too."

### 2.7 Three places have the reader print their keys on the screen

- **Where:** `internal/cli/help.go:187-188` (export), `:610-611` (load); `docs/recovery.md:177`
- **Sentences:** export help says "This shows your keys, so do not run it on its own", and its first two examples are `envctl export` and `envctl export --only API_TOKEN,DATABASE_URL`. Load help does the same. The guide: "For a backup with
  a passphrase, run `envctl load FILE` in a real terminal", six lines under "Do not run it on its own".
- **Wrong when:** someone copies the example, or an agent does.
- **How I know:** `envctl load p.age` in the made-up terminal asked for the passphrase and then showed `export OPENAI_API_KEY='made-up-openai-value-0123'`. `eval "$(envctl load p.age)"` asked in the same way, loaded the key and showed nothing.
- **Words:** put each example inside `eval "$(…)"`. Guide: "For a backup with a passphrase, run `eval "$(envctl load FILE)"` in a real terminal, and envctl asks for it."

### 2.8 `envctl set` never prints `NAME rotated`

- **Where:** `docs/scripts.md:11`
- **Sentence:** "`envctl ask NAME`, `envctl set NAME` | `NAME set`, or `NAME rotated` when it replaced a value"
- **Wrong when:** a script replaces a key with `set` and waits for `rotated`.
- **How I know:** `envctl set NEW_KEY`, twice in a pipe, printed `NEW_KEY set` both times. `envctl ask NEW_KEY` then printed `NEW_KEY rotated`. `cmdSetRender` in `internal/cli/commands.go` always passes "set". The old guide tied `rotated` to `ask`.
- **Words:** two rows. `envctl ask NAME`: "`NAME set`, or `NAME rotated` when it replaced a value". `envctl set NAME`: "`NAME set`, for a new key and for a replaced one".

### 2.9 The website says that `scan` lists every line you can delete

- **Where:** `site/index.html:150`
- **Sentence:** "`envctl scan ~/Dev` finds the key that several projects share, saves it once and lists every line you can then delete."
- **Wrong when:** a copy stands in code, `.envrc`, a hidden folder or `node_modules`, which `scan` does not read. Also when the program reads only its `.env` file: delete the line and it stops working. envctl's own screen says to test first and to
  leave the line if the test fails.
- **How I know:** `docs/move-keys.md:82-86` and `:91-102`, and `afterwards` in `internal/cli/scan.go`. The README and the skill got "every line it finds" after the earlier review (its finding 7). The website did not.
- **Words:** "…saves it once, and lists each line it finds that still has a copy. Test your program without the line, then delete it."

### Noted

- **2.10 "`envctl help all` has every option"** — `docs/usage.md:36`, `docs/scripts.md:22`, `docs/for-agents.md:50`, `internal/cli/help.go:43`. A search of its output finds no `--raw-output`, `--dry-run`, `--overwrite`, `--keep`, `--identity`,
  `--recipient`, `--output`, `--agent` or `--force`, and no exit code 130. The old text had the same fault. *Words:* "every command, setting and general exit code. For a command's own options: `envctl help run`."
- **2.11 A misspelled program gives 2** — `docs/usage.md:116` ("A mistake in the command gives 1") and `internal/cli/help.go:226` ("your Mac or your Keychain did not do what envctl asked"). `envctl run --only OPENAI_API_KEY -- pyhton x` gave "cannot start
  the child command" and exit 2. *Words:* add "or it could not find or start the program" to 2.
- **2.12 The Intel file has no signature** — `docs/install.md:11`, "The binary has Go's ad-hoc signature". I built both: `codesign -dv` says `Signature=adhoc` for arm64 and "code object is not signed at all" for amd64. The security guide (169) was
  corrected after the earlier review, so the two now disagree. *Words:* "The binary is not notarised by Apple, and no signature says who made it."
- **2.13 "To see it, run envctl doctor"** — `internal/entry/scripts.go:365`. At that moment the user is often choosing for their first Shell key. With no Shell key, doctor says "~/.zshrc does not need envctl's loading line" and does not show it (tried). *Words:*
  "Once the key is saved, envctl doctor shows the line."
- **2.14 Exit code 130** — `docs/troubleshooting.md:238`, "pressed Ctrl-C while envctl or your program ran". Ctrl-C at the passphrase of `backup` gave 1. At the question of `remove` it gave 130. By the code, `scan`, `restore` and the first question of `migrate` give 1. Line 235 says that a cancel is 1. *Words:* "You cancelled `envctl set` in your own terminal, or Ctrl-C ended envctl or your program. At some questions, Ctrl-C counts as a no and gives 1."
- **2.15 "With `--dry-run`, envctl asks nothing"** — `docs/recovery.md:105`. It still asks for the passphrase, as line 50 says. *Words:* "With `--dry-run`, envctl does not ask which copy to take."
- **2.16 Masking of keys from your terminal** — `docs/usage.md:141`. It works only when the variable has the saved key's name. With `API_KEY` holding the value of `OPENAI_API_KEY`, the output showed the value. The security guide has the condition (132).
  *Words:* add "under the same name".
- **2.17 A skill installed for one tool** — `docs/install.md:133`. After `envctl skill --agent claude --yes`, a plain `envctl skill --dry-run` says `would_replace` for an up-to-date copy, and the advised `--force --yes` turns the folder into a link and adds a second
  copy (from the plan it printed). *Words:* "If you installed it with `--agent`, add the same option to both commands."
- **2.18 `peek` on a name whose key is missing** — `internal/cli/commands.go:271`, "Your Keychain has no key named DEPLOY_TOKEN. To see the names: envctl list". The list shows that very name (tried). *Words:* add "To check your keys: envctl doctor".
- **2.19 `manifest`: "to keep with a project"** — `internal/cli/help.go:36`, `:694`. It prints the names of all keys, not the project's, and the same page says to treat the file as private (708). A file kept with a project tends to reach Git. *Words:*
  "Print the names of all your keys, for a tool to read."

---

## What I did not check

- The acceptance suite, the real Keychain, real windows of Ghostty and Terminal.app, a real sandbox, and Linux.
- The acceptance half of demonstration 5, and `scripts/run-suites` itself.
- The owner's previews and the before-and-after page, which are outside the repository.
- `migrate`, `scan` and the restore menu: I read their code and screen texts and did not walk through them. Messages for faults that I could not cause (a full disk, a failed rollback, a Keychain that does not open) I only read.
- The JSON example for Claude Code's settings (`docs/agent-setup.md:109-119`): I saw that its keys exist in the settings reference, and did not run it.
- The timing of pastes in `docs/usage.md:75-85`, and whether links on GitHub or in release notes still point at the four moved runbooks.
- `docs/product.md`, `docs/context.md`, `docs/deferrals.md` and most of `docs/design.md`, apart from the section on words.

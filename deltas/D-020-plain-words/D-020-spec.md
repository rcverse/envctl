# D-020 — plain words, everywhere
D-020-plain-words · depth: normal · 2026-12-28 · source: the owner's try of D-019

The owner approved this brief on 2026-12-28, and the same day ruled on the jobs of the README and the website and on what envctl stays.

The owner's words: "some copy are just..opaque", and "envctl is not just for use api keys, but also about manage them". The design asks for short everyday sentences, and most opaque
lines pass that rule: they are short because they leave out who acts, what happens to which thing, and what to do next. The README opens on what an agent does and says little about
managing keys. Both need one reader in view.

## The brief

**Who it is for:** someone who already has several API keys and works with a coding agent every day, and has never set up a secrets manager. They know what a key, a terminal and a
`.env` file are. They do not know what envctl means by Shell, Command, a loading line or a skill. A professional reads the same words without being talked down to.

**What you will get**
- Every sentence on envctl's screens says who does what, and what you can do next when something is wrong. This covers menus, questions, results, warnings and errors.
- envctl's own ideas are explained where they first matter. General ones, such as what an API key is, are not taught. "Scope", "credential" and "archive" go from the screens and from
  every help page, except inside a command to type.
- Your agent talks to you the same way: the skill tells it to say what the key is for, what the window will ask and which key to press.
- One headline on the README and the website, with managing keys first: collect them, use them, keep them in order, take them to another Mac. The two share the example, the facts and
  the limits as well. Each has a job of its own, so their sections, their depth and their words can differ.
- A README for people who may never open the website. It says clearly what envctl is for, and gives the technical side: installing it, with or without your agent, how it works with an agent and in
  your own terminal, the commands themselves, who gets a key, and the limits. It keeps its moving picture, drawn again with the voice memos, so that its readers see envctl work.
- A website that shows what envctl is, why someone would want it and how it feels to use. It is light on technical detail and links to the README and the guides for the rest. Its opening
  scene shows the new example. It keeps its look: colours, type, and paper for the agent's side with ink for yours.
- One example everywhere in place of the checkout test: an agent transcribes voice memos with `OPENAI_API_KEY`, and another project uses the same saved key later.
- A plain sentence on the README, the website and the security guide on what envctl cannot stop: an agent that may run any command can get any saved key.
- Guides in the order a new user needs them, with one page that lists them all: a first key step by step, daily use, moving keys out of files, and the rest when needed. Pages for
  maintainers stand apart.
- A written rule for these words, and a test that fails when a screen uses a word on the list of terms to avoid.

**What it will not do**
- Change what any command does, its name, its options, its exit codes, or the two names Shell and Command.
- Add Touch ID, a password or any other question before a key is used. The delta on security asks whether an optional question is worth having, as a guard against accidents and not as a
  lock.
- Turn envctl into a signed app. It stays a command-line tool, in this delta and after it.
- Change the plain text and JSON that scripts and agents read, apart from help pages.
- Break a link: every address that a released envctl, the website or the skill gives still leads to the right place.
- Give the website a new look. Its sections, text and example change, and the two moving pictures are drawn again.

**How you will be shown that it works**
- Before and after, side by side, for every sentence that changed on a screen.
- Two fresh readers, played by agents without this conversation: the person above, and a professional developer. Each reads the README, the first-key page and the screens, and says what
  each means, what they would do next, and where they were lost or lectured. Each wrong answer is repaired.
- A comparison of everything that scripts read, before and after: only help pages may differ.
- You read the README, look through the website beside the old one, and save one made-up key from the new window.

**Your calls**
1. The reader above. I recommend yes. The research found no count of such people, so this is a judgement: the tools it compared all skip the basics, and the ones for this reader
   sell use and safety, not management.
   **Ruled:** yes.
2. The headline: "One place for your API keys on your Mac. Your coding agent uses them by name." I recommend yes.
   **Ruled:** yes.
3. The README as `.harness/staging/D-020/README-preview.md` has it, voice memos included. I recommend yes.
   **Ruled:** yes.
4. The voice of `.harness/staging/D-020/words-preview.md`, and Shell and Command keep their names. I recommend yes.
   **Ruled:** yes.
5. A delta on envctl's security comes next, before any other feature. I recommend yes.
   **Ruled:** yes.

## The working contract

### Acceptance
1. Each sentence that a person sees, in a page, a window, a menu, a question, an error or a warning, names the actor and the thing, and a fault names the next step where one exists.
   It is true in every case that shows it.
2. The terms to avoid stand in one list, with what to say in place of each. No screen and no help page uses one, apart from a command, an option or a name to type.
3. What is envctl's own is explained where a task first depends on it: Shell, Command, the loading line, the skill, what the Keychain does here, what the passphrase of a backup is for,
   identity files. No page or screen teaches what an API key, a terminal, an environment variable or a `.env` file is.
4. Shell and Command have one explanation each. The entry window, the lists, help, README, website, guides and skill agree with it. It says that `envctl run` alone gives Shell keys
   and that a Command key needs `--only`.
5. Help pages keep every option, exit code and limit they state today.
6. The plain surface and JSON are byte for byte as before, apart from help and the printed skill.
7. The skill keeps each of its rules on values, approval and refusal. What it has the agent say to the user follows items 1 to 4.
8. The README answers, in this order: what it is, how to install it (Homebrew first, or by asking your agent, which offers the skill for a separate yes), how it works with an agent and
   in your own terminal, what you can do, who gets a key, what it cannot do, where to read more. A reader who never opens the website learns there what envctl is for, and sees it work in the moving picture. The approved preview is its starting point.
9. `docs/README.md` lists the guides by when a reader needs them. A first-key page takes a newcomer from nothing to one program that runs with a key. Moving keys out of files, and scripts
   and settings, leave the everyday page for pages of their own.
10. Released addresses keep working, `usage.md#move-a-key-out-of-env-or-zshrc` and `troubleshooting.md#doctor-findings` among them.
11. Troubleshooting quotes each message as the screen shows it, and a test compares them.
12. Every limit in `docs/security.md` and in the README's list today is still stated. The README, the website and the security guide say that an agent that may run any command can get any
    saved key, through envctl or through macOS's `security` tool, and that nothing asks first.
13. The README, website, moving pictures, guides and skill use one example. No page shows the checkout test.
14. A visitor to the website learns what envctl is, why they would want it, how it feels to use, what it cannot do and how to get it. Technical detail stands behind links to the README and
    the guides. Its sections and their order follow that job, not the README's. It works at desktop and phone widths, `scripts/check-site` passes, and the page on its design still
    describes it.
15. The website and the README share the headline, the voice-memo example, the facts and the limits. Tests compare what is the same by design: the headline, the install command, the
    message to an agent, and the standing instruction where both show it. No test asks for the same sections or matching sentences.

### Decisions
1. The rule is about what a sentence must tell the reader, and length comes second: the rule on short sentences let the opaque lines through.
2. One list of terms and one test, on the screens that a test already gathers for every command. A test cannot judge clarity, so the fresh reader does.
3. Guides keep their file names, because released copies of the skill link to them. New pages are added, and a moved section leaves its heading with a link.
4. The files that `AGENTS.md` names as the record stay where they are. The runbooks on release, cutover, the Linux rehearsal and the website's design move to `docs/maintainers/`.
5. The reader decides what is explained: plain words for envctl's own ideas, no lessons on general ones. That serves the person who never set up a secrets manager and the professional
   with one text.
6. The example is a key that many projects use, because that is the kind people keep for themselves, and it shows both using a key and keeping it in one place.
7. The README and the website have different jobs: one is complete for a reader who sees nothing else, the other makes a visitor understand and want envctl. Shared words are held to what
   must not drift apart, so that neither becomes a copy of the other.
8. envctl stays a command-line tool. A Touch ID lock that macOS itself enforces needs an app-like bundle.
9. Messages that scripts read keep "credential" and "archive": they are a contract, and people see the screen's sentence.

### Touched seams
- Screens and their tests in `internal/cli/`, the reasons in `internal/projects/` and `internal/startup/`, the window scripts in `internal/entry/`, help.
- `operator-skill/SKILL.md`, README, every user guide, `site/index.html`, the two moving pictures, `public-files.txt`, the release skill's links.
- `docs/product.md` (users), `docs/design.md` (words, page map), `docs/website-design.md`, `docs/context.md`, `docs/deferrals.md`.
- No other delta is active.

### Deferrals
- "Credential" and "archive" in the messages that scripts read — when that plain text next changes for another reason.
- Security — a delta of its own, next after this one. It asks what a command-line tool can honestly promise to stop, what envctl should say about the rest, and whether an optional question
  before a key is used is worth having, as a guard against accidents and not as a lock. envctl does not become a signed app. The research report is
  `.harness/staging/D-020/research-report.md`; it takes up "Asking before each use of chosen keys" from the ledger. "Apple Developer ID signing and notarisation" is about downloads, a
  separate matter, and stays in the ledger as it is.
- A translation — when a user asks.
Ledger: "“Credential” and “archive” in help and plain output" settled here for help, postponed for plain output; "Asking before each use of chosen keys", due because the owner asked, postponed to the delta on security; "Desktop recording" postponed, as the pictures are drawn; none other due.

### Review
- The skill's rules and the pages on limits: a security auditor — does any plainer sentence promise more, or drop a rule that kept a value from an agent? By `gate-reviewer`.
  The whole delta: the default reviewer.

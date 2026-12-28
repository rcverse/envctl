# D-020 — plain words, everywhere
D-020-plain-words · depth: normal · 2026-12-28 · source: the owner's try of D-019

The owner's words: "some copy are just..opaque", and envctl is "a tool aimed for general people who does not know much about api keys, credentials". The design asks for short everyday
sentences, and most opaque lines pass that rule: they are short because they leave out who acts, what happens to which thing, and what to do next.

## The brief

**What you will get**
- Every sentence on envctl's screens says who does what, and what you can do next when something is wrong. This covers menus, questions, results, warnings and errors.
- A word that a newcomer may not know, such as Keychain, passphrase or `.env`, is explained where it first matters. "Scope", "credential" and "archive" go from the screens and
  from every help page. Only a command to type keeps such a word, as `envctl scope` does.
- Your agent talks to you the same way: the skill tells it to say what the key is for, what the window will ask and which key to press, without envctl's own terms.
- A README that says first what envctl is and why you would want it, then how to use it with an agent in three steps: install it, teach the agent, ask for what you want.
- Guides in the order a new user needs them, with one page that lists them all: a first key step by step, daily use, moving keys out of files, and the rest when needed. Pages for
  maintainers stand apart.
- A written rule for these words, and a test that fails when a screen uses a word on the list of terms to avoid.

**What it will not do**
- Change what any command does, its name, its options, its exit codes, or the two names Shell and Command.
- Change the plain text and JSON that scripts and agents read, apart from help pages.
- Break a link: every address that a released envctl, the website or the skill gives still leads to the right place.
- Promise more than today. What envctl cannot protect stays as clear as it is, in plainer words.
- Give the website a new look. Its text changes where it repeats the README or shows a screen, and the two moving pictures are drawn again.

**How you will be shown that it works**
- Before and after, side by side, for every sentence that changed on a screen.
- A fresh reader, an agent told to know nothing about API keys, reads the README, the first-key page and each screen without help. It says in its own words what each means and
  what it would do next. Each wrong answer is repaired.
- A comparison of everything that scripts read, before and after: only help pages may differ.
- You read the README, and save one made-up key from the new window.

**Your calls**
1. The voice: is `.harness/staging/D-020/words-preview.md` how envctl should sound? I recommend yes. The sentences get longer, so some screens take one or two lines more.
2. The README: is `.harness/staging/D-020/README-preview.md` the right shape? I recommend yes: what it is, then the agent, then using it by hand.
3. Do Shell and Command keep their names? I recommend yes, each with its explanation beside it. New names would be plainer, but would change commands, scripts and the released skill.

## The working contract

### Acceptance
1. Each sentence that a person sees, in a page, a window, a menu, a question, an error or a warning, names the actor and the thing, and a fault names the next step where one exists.
   It is true in every case that shows it.
2. The terms to avoid stand in one list, with what to say in place of each. No screen and no help page uses one, apart from a command, an option or a name to type.
3. A term a newcomer may not know is explained where a task first depends on it: API key, Keychain, terminal window, `~/.zshrc`, `.env` file, passphrase, skill, environment variable.
4. Shell and Command have one explanation each. The entry window, the lists, help, README, website, guides and skill agree with it. It says that `envctl run` alone gives Shell keys
   and that a Command key needs `--only`.
5. Help pages keep every option, exit code and limit they state today.
6. The plain surface and JSON are byte for byte as before, apart from help and the printed skill.
7. The skill keeps each of its rules on values, approval and refusal. What it has the agent say to the user follows items 1 to 4.
8. The README answers, in this order: what it is, how to install, set up and use it with an agent, how to use it by hand, who gets a key, what it cannot do, where to read more.
9. `docs/README.md` lists the guides by when a reader needs them. A first-key page takes a newcomer from nothing to one program that runs with a key. Moving keys out of files, and scripts
   and settings, leave the everyday page for pages of their own.
10. Released addresses keep working, `usage.md#move-a-key-out-of-env-or-zshrc` and `troubleshooting.md#doctor-findings` among them.
11. Troubleshooting quotes each message as the screen shows it, and a test compares them.
12. Every limit in `docs/security.md` and in the README's list today is still stated.

### Decisions
1. The rule is about what a sentence must tell the reader, and length comes second: the rule on short sentences let the opaque lines through.
2. One list of terms and one test, on the screens that a test already gathers for every command. A test cannot judge clarity, so the fresh reader does.
3. Guides keep their file names, because released copies of the skill link to them. New pages are added, and a moved section leaves its heading with a link.
4. The files that `AGENTS.md` names as the record stay where they are. The runbooks on release, cutover, the Linux rehearsal and the website's design move to `docs/maintainers/`.
5. Messages that scripts read keep "credential" and "archive": they are a contract, and people see the screen's sentence.

### Touched seams
- Screens and their tests in `internal/cli/`, the reasons in `internal/projects/` and `internal/startup/`, the window scripts in `internal/entry/`, help.
- `operator-skill/SKILL.md`, README, every user guide, `site/index.html`, the two moving pictures, `public-files.txt`, the release skill's links.
- `docs/product.md` (users), `docs/design.md` (words, page map), `docs/context.md`, `docs/deferrals.md`.
- Overlap: D-019 changes the same screens and guides, so this branch is cut after D-019 merges.

### Deferrals
- "Credential" and "archive" in the messages that scripts read — when that plain text next changes for another reason.
- A translation — when a user asks.
Ledger: "“Credential” and “archive” in help and plain output" settled here for help, postponed for plain output; "Desktop recording" postponed, as the pictures are drawn; none other due.

### Review
- The skill's rules and the pages on limits: a security auditor — does any plainer sentence promise more, or drop a rule that kept a value from an agent? By `gate-reviewer`.
  The whole delta: the default reviewer.

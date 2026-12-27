# D-019 — find your own keys across your projects, and save each one once
D-019-project-scan · depth: normal · 2026-12-27 · source: ledger item "One-time `.env` import, and a search for leftover copies"

The owner approved this brief on 2026-12-27.

The owner's words: "find across projects, and recommend repetitive ones to be imported". A `.env` file is the normal home of a project's own keys, and they stay
there. A key that is the user's own gets pasted into project after project, where every agent that works there can read it. That one belongs in envctl.

## The brief

**What you will get**
- `envctl scan ~/Dev` looks through the `.env` files in a folder you choose and lists your keys by name. It never shows a value.
- A key that has the same value in two or more projects is recommended: it stands first and is already ticked. You untick what you don't want, answer one
  question, and envctl saves each key once and checks the saved copy.
- Keys that only one project uses are counted, and one key press shows them, not ticked. With one project you can still save your own keys.
- Saved keys start on Command, so a program gets one only when you name it.
- For every key that envctl holds, also those you saved long ago, you see each file and line that still has a copy.
- At the end you get the command that runs a program with the saved key, and the advice to delete the old line once that works.
- The home page offers this to someone who has no keys yet.

**What it will not do**
- Change, move or delete anything in your projects. The copies stay readable until you remove them.
- Recommend a key whose value differs from project to project, or ordinary settings such as ports.
- Replace a key that envctl already holds. If a project has another value under that name, envctl keeps its own and says so.
- Load keys when you enter a folder, or look anywhere you did not ask it to.
- Run for an agent. Like `migrate`, it works only in your own terminal.
- Find every copy: it reads files named `.env` or `.env.something`, and no code, other settings files or Git history.

**How you will be shown that it works**
- A made-up folder of projects with one key in four of them, a key that differs in each, two worktrees of one project, a sample file and a damaged file: the
  screen beside what is really in the files.
- The same folder before and after, byte for byte.
- A search of everything envctl printed and wrote for each made-up value: none may appear.
- A second check by a security reviewer: can a value reach the screen, a file or a log, and can a project's file steer envctl?
- One try by you, with made-up projects.

**Your calls**
1. May envctl open `.env` files in a folder you name? Today's product record says it never does. I recommend yes, to read and never to write. The new rule would be:
   "envctl reads a project's `.env` only when you ask it to, to find your own keys. It never changes the file, and never runs a project from it." If you say no,
   there is nothing to build.
   **Ruled:** yes, to read and never to write.
2. The command's name. I recommend `envctl scan`. `find` sounds like looking up a saved key, and `migrate` promises that the old lines go, which this command does
   not do. Another name costs nothing now, and is hard to change after a release.
   **Ruled:** `envctl scan`.

## The working contract

### Acceptance
1. `scan [FOLDER]` reads regular files named `.env` or `.env.*` under FOLDER, or under the current folder when none is given. Names that end in example, sample,
   template, dist, default(s) or tpl are left out. It does not follow links, leave the file system, or enter dependency folders, hidden folders or `~/Library`.
   FOLDER itself may be any of these.
2. A project is the nearest folder upwards that holds `.git`, else the file's own folder. All worktrees of one repository are one project.
   A home folder that is itself in Git is not a project.
   The screen names a project by the folder that holds the file, whatever its `.git` says.
3. Keys are grouped by exact value. A group is recommended when it looks like a key and its value stands in two or more projects. It takes its most common name,
   and names the others. Placeholders, references to another variable or to a vault, public settings (`NEXT_PUBLIC_`, `VITE_` and their like), values under
   8 characters, passwords for a database on this Mac or in a container (in the value, or by a `_HOST` line beside it), names that decide what a program loads or whom it talks to, and values that envctl cannot keep, such as
   those over about 4,000 characters, are never offered.
4. The list is `migrate`'s: arrows, Space, S, Enter, Q, and A for keys that one project uses, which start unticked. New keys start on Command. One yes-or-no question
   comes before any save. It says which projects each key comes from, and anything but a `y` pressed by itself saves nothing.
5. Two groups with one name: the one in more projects is ticked, at a tie neither, and both can never be chosen. A name that envctl holds with another value is
   listed as that and cannot be chosen.
6. A key that envctl holds is never offered again. Every place with its exact value is listed as file and line, if the value has at least 8 characters.
7. Saves are verified as elsewhere. A failure names the key, and the others go on. A key or index that changed since the scan is refused, and so is a
   value that no file holds any more.
8. A line whose meaning differs between `.env` readers, a file over 1 MiB, one that is not text and one that cannot be read are each named with the reason, and the
   scan goes on. A line is named only if it looks like a key, or if it hides the rest of its file behind an open quote or bracket. No such
   line offers a key, and nothing that a program may take for part of a longer value is shown as a name.
9. No value, or part of one, reaches the screen, a file, a log, an argument or an error. Control characters in a path are not passed to the terminal.
10. No file under FOLDER changes, nor its times apart from the time of reading. envctl's own folder is no part of this, should it lie there.
11. A pipe, `--no-tui`, `--no-interaction` or a terminal that cannot draw is refused with `migrate`'s exit code, before any file is opened. Ctrl-C ends the
    search at once, and nothing is saved.
12. Nothing found, no recommended keys, and a folder that does not exist each get a plain sentence and a next step.
13. The home page offers it when no keys are saved, and asks for the folder. Help, the first help page, guides, README, website and skill say what it does and does
    not do. The skill leaves running it to the user.

### Decisions
1. The same value in several projects is the sign that a key is the user's own. A name cannot tell, because one name often has a value for each project.
2. Read, never write. Without its line, a program that reads only its `.env` stops working, and envctl cannot see which programs do. This is also why it is a
   command of its own beside `migrate`.
3. New keys start on Command. `migrate` starts on Shell because those keys already load everywhere; these never did.
4. Its own reader for `.env` lines, stricter than any one library: a value is used only where common readers agree. The zsh reader follows other rules.
5. The check for a likely key and the tick list are shared with `migrate`, so that the two cannot drift.
6. No plain or JSON output yet: it would hand an agent a map of readable keys.

### Touched seams
- A reader for project files beside the startup reader; the likely-key check; the tick list; the save step; the home page's steps; help, name suggestions; their
  tests; the play script's made-up home.
- `docs/product.md` (current implementation, "What it is not"), `docs/design.md`, `docs/security.md`, usage, agent setup, for agents, README, website, the skill,
  `docs/deferrals.md`. A decision entry for call 1. No other delta is active.

### Deferrals
- Removing the old line from a `.env` file — when a user asks for it after a scan.
- `.envrc` files, and files such as `prod.env` — when a user reports a key that was missed there.
- A list of leftover copies for scripts and agents — when a user asks.
- Loading keys on entering a folder — decided against: it shows them to every program in that shell. Due again only if the product takes on project environments.
Ledger: "One-time `.env` import, and a search for leftover copies" settled into this delta; none other due.

### Review
- The scan and its screen, before the documents build on them: a security auditor — can a value reach the screen, a file or a log, and can a file in a project steer
  envctl or the terminal? By the `gate-reviewer` agent, because Codex's provider stopped the last two security reviews. The whole delta: the default reviewer.

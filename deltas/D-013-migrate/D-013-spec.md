# D-013 — migrate: move keys out of the shell's startup files
D-013-migrate · depth: normal · 2026-12-25 · source: the owner's ask

The owner asked for a way to "auto detect and migrate to envctl, let user choose scope, robust, safe, recoverable".
Today envctl saves a key and leaves the old plain-text copy in the file, where any program or agent can read it. The
owner then settled the scope: personal keys that the shell loads, never a project's environment.

## The brief

**What you will get**
- One command, `envctl migrate`, finds keys written in your zsh startup files, and in personal files those load, such
  as `~/.secrets`. It shows names, files and line numbers, and never a value.
- You tick the keys to move and pick Shell or Command for each. Variables that don't look like keys can be shown too.
- It works in two steps, each with its own yes. The first copies the keys to your Keychain and checks each copy. The
  second removes the old lines. Stop after the first and your files are as they were.
- An old line is removed only if your Keychain holds that exact value at that moment. You can stop at any point and
  run the command again.
- `envctl migrate --undo` puts chosen lines back in the same place, with the value envctl holds. envctl makes no
  plain-text backup.
- When it can't move a key safely, it says why and leaves the line alone. This covers values worked out by a command,
  lines inside an `if`, a name set to two different values, and a key that a later startup line uses.
- Agents learn to suggest the command to you. They don't run it.
- The product record says plainly that envctl does not manage project environments. This replaces the parked idea of
  adopting `.env` files.

**What it will not do**
- Open `.env` or `.envrc` files, search your disk or your projects, or import a file you name.
- Run your startup files, or read bash or other shells' files.
- Replace a value envctl already holds, unless you choose that for the key.
- Change a file that chezmoi manages, because chezmoi could put the line back. It copies the key and tells you what to
  remove yourself.
- Clean up Git history, backups or shell history. It tells you to replace keys that were in plain text.
- Change how `set`, `ask`, `run`, `export`, `backup` or `restore` work, or touch your real keys and startup files during
  this work.

**How you will be shown that it works**
- The whole move in a made-up home folder, before and after: the old lines gone, a new terminal still getting the
  Shell keys, then undo bringing the lines back.
- Attempts to break it: stopping at each point, a file edited halfway through, a full disk, a Keychain that fails. Each
  time every key must still be in the file, in the Keychain, or in both.
- A search for the made-up values in everything envctl prints and saves outside the Keychain and the startup files.
- A second check by a fresh security reviewer with one question: can this lose a key or leak one?
- At the end, you try the real command yourself in the made-up home folder. The tests and your try save made-up keys in
  your Keychain under a separate test label, and remove them afterwards.

**Your calls**
1. Choose all keys on one screen, or answer one question per key? I recommend one screen, because you see everything
   before deciding and can change your mind. One at a time is simpler to follow, but slow with ten keys and has no way
   back. Preview: `go run ./.harness/staging/D-013/preview`, and the same with `steps` at the end.
2. Which scope should be chosen at the start? I recommend Shell, because these keys load in every terminal today, so
   nothing breaks. Starting with Command is safer against agents, but each program would stop finding its key until you
   run it with `envctl run --only`.
3. May undo write a key back into your file as plain text? Today envctl never writes a key to a plain file. I recommend
   yes, only for keys you migrated and only after a yes. Without it, a move that breaks something leaves you to put
   the key back by hand.
4. May envctl add its loading line, `eval "$(envctl export)"`, to `~/.zshrc`? Today you add it yourself. I recommend
   yes, shown first and covered by the second yes, because moved Shell keys don't load without it. It also loads every
   other Shell key you have saved. Otherwise the command stops halfway while you add the line and run it again.
5. Where does this work stop? I recommend merged on this Mac and not pushed, as with 0.5.1. You then type `/release`.
   Pushing first would put `migrate` on the website, and in the skill people download, before the program has it.

## The working contract

### Acceptance
1. `envctl migrate` needs a real terminal on stdin and stdout. Without one, or with `--no-interaction`, it exits 1
   before opening any startup file. `--no-tui` keeps the same flow without structure. It is macOS-only.
2. It reads `~/.zshenv`, `~/.zprofile`, `~/.zshrc` and `~/.zlogin`, and regular files those load with a plain
   `source PATH` or `. PATH`, where PATH is literal or starts with `~/` or `$HOME/`, to any depth, each file once. A
   name of `.env`, `.env.*` or `.envrc`, before or after resolving links, is reported and never opened. Missing files
   are skipped, and unreadable ones reported.
3. It never executes or evaluates startup content. If `ZDOTDIR` is set to another folder, in the environment or in a
   startup file, it says so and stops.
4. A movable line is one top-level `export NAME=value`, or `typeset -x`/`declare -x` of one name, whose value is a
   literal the parser decodes exactly as zsh does and which passes envctl's name and value rules. Everything else that
   sets a likely key is listed with its reason, including commented-out assignments, which also hold keys.
5. Likely keys start ticked, judged by name and by well-known value prefixes. Other movable variables are counted and
   shown on request, unticked. Keys found in `~/.zshenv` start unticked with the warning about scripts.
6. Every ticked key has a scope, starting at the owner's ruling. A name already in envctl keeps its scope, and keeps
   its value unless the user chooses the file's for that key. A kept, differing value leaves the line in place.
7. The same name set more than once moves only if every value is identical, and then all its lines are removed.
   Differing values are listed for the user.
8. Copying uses the existing verified save. A failure for one key is reported, the rest continue, and that key's line
   stays.
9. Before removal, each value is read from the Keychain again and compared with the file. A mismatch leaves the line.
10. A Shell key's line is removed only once `~/.zshrc` has the loading line, present already or added in the same
    confirmed step. The line is written before any key's line is removed, at the end of the file. A Shell key that a
    startup line before the loading line refers to keeps its old line.
11. Each file is replaced in one step, keeping mode, owner, links and every other byte. If it changed since it was read,
    that file is left alone and reported. Temporary files are mode 0600 beside the target and removed on every exit.
12. A removed line becomes one comment naming the key and its original form, with no part of the value. Trailing
    comments on the line stay in the file.
13. `--undo` finds those comments in the same files, uses the same choosing screen with nothing ticked, warns that it
    writes plain text, and asks once. It writes a correctly quoted line with the value in the Keychain. A key envctl
    no longer holds is reported and skipped. The Keychain copy and the loading line stay.
14. A file for which `chezmoi source-path` succeeds is read and never written. The user is told which lines to remove at
    the source. Without chezmoi, nothing is run.
15. Cancelling, timing out or failing at any point leaves each key's value in its file, the Keychain or both, and the
    report says which.
16. No value or part of one appears in output, errors, notes, envctl's state or temporary files, except in the
    replacement copies of the user's own startup files.
17. The result tells the user to try a new terminal, how to run Command keys, how to undo, and to replace keys that were
    in plain text. It warns when an existing backup no longer covers the saved names.
18. The skill suggests `envctl migrate` for the user's own terminal when they mention keys in shell startup files. It
    keeps every existing ban on opening secret files, and tells agents not to run the command.
19. Both trusted suites and `go vet ./...` pass.

### Decisions
1. envctl reads values straight from the user's file, in the user's terminal, at their request. No flag, environment
   variable or stdin accepts a value, and no path argument exists, so project files cannot come in that way.
2. Copy, then remove, with a comparison between: a duplicate is harmless and a lost key is not.
3. Undo state lives in the startup file as names-only notes. A state file could drift from the file, and a saved
   copy of the original would be another plain-text leak.
4. An unusual line is refused, not interpreted. A wrong parse could save a wrong value and delete the right one.
5. The command runs in the calling terminal, as restore does, because it shows no value and takes none by hand.
6. The parser is checked against real zsh: made-up lines are run by zsh and the two results compared.

### Touched seams
- CLI: command table, help, renderer's command examples, choosing screen, and a new startup-file module. Store: used
  as it is. Doctor: its loading-line check is reused.
- Operator skill, README, website line on existing keys, and docs: usage, security, agent-setup, for-agents,
  troubleshooting, `public-files.txt`.
- At close: docs/product.md, docs/design.md, docs/deferrals.md, and a decision record for reading and rewriting startup
  files.

### Deferrals
- bash and other shells — when a user asks, with a loading guide for that shell.
- zsh files in another folder (`ZDOTDIR`) — when a user reports the stop, together with doctor's same limit.
- One saved key handed to a program under another name, for two clients' same-named keys — when that clash is felt.
- Publishing — `/release`, straight after the merge.
Ledger: "Project contexts and `.env` adoption" settled as a firm no. "`envctl init` onboarding" postponed. No other item
is due.

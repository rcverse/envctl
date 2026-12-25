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
   **Ruled:** yes, one screen.
2. Which scope should be chosen at the start? I recommend Shell, because these keys load in every terminal today, so
   nothing breaks. Starting with Command is safer against agents, but each program would stop finding its key until you
   run it with `envctl run --only`.
   **Ruled:** yes, Shell.
3. May undo write a key back into your file as plain text? Today envctl never writes a key to a plain file. I recommend
   yes, only for keys you migrated and only after a yes. Without it, a move that breaks something leaves you to put
   the key back by hand.
   **Ruled:** yes, for migrated keys, after a yes.
4. May envctl add its loading line, `eval "$(envctl export)"`, to `~/.zshrc`? Today you add it yourself. I recommend
   yes, shown first and covered by the second yes, because moved Shell keys don't load without it. It also loads every
   other Shell key you have saved. Otherwise the command stops halfway while you add the line and run it again.
   **Ruled:** yes, shown first and covered by the second yes.
5. Where does this work stop? I recommend merged on this Mac and not pushed, as with 0.5.1. You then type `/release`.
   Pushing first would put `migrate` on the website, and in the skill people download, before the program has it.
   **Ruled:** yes, merged on this Mac and not pushed; `/release` follows.

## The working contract

### Acceptance
1. `envctl migrate` needs a real terminal on stdin and stdout and the structured view. Without them, or with
   `--no-interaction` or `--no-tui`, it exits 1 before opening any startup file. It is for macOS.
2. It reads `~/.zshenv`, `~/.zprofile`, `~/.zshrc` and `~/.zlogin`, and regular files inside the home folder that those
   load by a literal path (starting `/`, `~/` or `$HOME/`) with `source` or `.`, alone or behind a one-line check that
   the same file exists. Each file is read once. A file loaded inside a block is named and not followed. A name of
   `.env`, `.env.*` or `.envrc`, before or after resolving links, is named and never opened.
3. It never executes or evaluates startup content; zsh only parses it. If `ZDOTDIR` points to another folder, in the
   environment or in a startup file, the command says so and stops.
4. A movable line is one top-level `export NAME=value`. The value is made of single quotes, double quotes without
   expansions, backslash escapes and plain characters that mean the same under any zsh option, and passes envctl's name
   and value rules. Two single-quoted strings that touch are refused. A line inside a block, a loop or function without
   braces, a here-document, a longer string or a continued line is refused, and so is one the file may stop before.
   Refused likely keys, and commented-out ones, are listed with the reason. A name is shown only where it cannot be part
   of a value; otherwise the line number stands alone.
5. Likely keys are judged by name and by well-known value prefixes and start ticked. Other movable variables are counted
   and shown on request, unticked. Settings of the shell itself and `ENVCTL_*` are never offered. A key found in, or
   loaded from, `~/.zshenv`, `~/.zprofile` or `~/.zlogin` starts unticked, with a warning that programs read that file
   without reading `~/.zshrc`. This holds when `~/.zshrc` loads the same file too.
6. Every ticked new key has a scope, starting at Shell. A saved key keeps its scope, which the screen shows and does not
   change. A saved key with the same value needs no copy and goes on to removal. One with a different value keeps it,
   and its line, unless the user chooses the file's value. A Keychain item missing from envctl's list is left alone,
   with a pointer to `envctl doctor`.
7. A name moves only if every line that sets it, in every file read, is movable and holds the same value. Any other line
   that names it, except to read `$NAME` or `${NAME}`, counts as one that may change it, and the key is left alone. All
   its lines are removed together.
8. Copying uses the existing verified save, and refuses a key whose Keychain value changed after the list was drawn. A
   failure for one key is reported, the rest continue, and that key's line
   stays.
9. Before removal, under envctl's lock, each value is read from the Keychain again and compared with the file. A
   mismatch, or a scope changed since the plan was shown, leaves the line.
10. A Shell key's line is removed, in any file, only once `~/.zshrc` has a working loading line: at top level, guarded
    at most by a check that envctl exists, and not after a point where the file or the shell may stop. A `return`, `exit` or
    `exec` counts, behind a condition too, except inside a function or in the usual guard for shells without a prompt. If it is missing it is
    added at the end of the file, on its own line, in the same write as that file's removals and before any other
    file's. If envctl cannot add it, or the shell cannot find envctl, Shell keys are copied and every line stays. A key
    whose name a startup file uses before the loading line runs keeps its line, and so does a Command key that a
    startup file uses anywhere.
11. Each file is replaced in one step, keeping its mode, attributes and every other byte, and must still parse. A link
    is followed and its target is replaced and named. A file with other hard links, another owner or no write
    permission is read and never written. If a file changed since it was read, it is left alone and reported. Working
    copies live in a private folder beside the target and are removed on every exit.
12. A removed line becomes one comment naming the key, with no part of the value. A trailing comment stays.
13. `--undo` finds those comments in the same files, uses the same choosing screen with nothing ticked, warns that it
    writes plain text, and asks once. It writes a correctly quoted `export` line with the value in the Keychain. A key
    envctl no longer holds, or one that is set again elsewhere, is reported and skipped. The Keychain copy and the
    loading line stay, and the result says that envctl's copy still wins for a Shell key until it is removed.
14. A file that chezmoi manages, or may manage because chezmoi cannot answer, is read and never written. The user is
    told which lines to remove at the source. Without chezmoi, nothing is run.
15. Cancelling, timing out or failing at any point leaves each key's value in its file, the Keychain or both, and the
    report says which.
16. No value or part of one appears in output, errors, notes, envctl's state or temporary files, except in the
    replacement copies of the user's own startup files.
17. The result tells the user to try a new terminal, how to run Command keys, how to undo, and to replace keys that were
    in plain text. It warns when an existing backup no longer covers the saved names.
18. Moving needs a terminal opened after the startup files envctl reads last changed; in an older one the command says so
    and stops. Before the list is drawn, each key is compared with that terminal, which has already run the startup
    files. A key is not offered, and so is neither copied nor removed, when the terminal lacks it, holds a value that is
    neither the file's nor one envctl's loading line gives, or has another exported variable that contains the key's
    value, when that value has 8 or more characters. That variable is no obstacle when a line envctl read accounts for it,
    or envctl loads it. The reason names the variable, never a value. A terminal open for more than 10 minutes gets a
    reminder that a file envctl can't see may have changed.
19. Running `envctl migrate` again reports the moved Shell keys: which load in this terminal, which are missing or differ,
    with the way back, and which the Keychain no longer holds. In a shell started by another shell, tmux, screen or an
    editor, it says that the keys may have been passed on. With no key left to offer, leaving the screen exits 0.
20. The skill suggests `envctl migrate` for the user's own terminal when they mention keys in shell startup files. It
    keeps every existing ban on opening secret files, and tells agents not to run the command.
21. Both trusted suites and `go vet ./...` pass.

### Decisions
1. envctl reads values straight from the user's file, in the user's terminal, at their request. No flag, environment
   variable or stdin accepts a value, and no path argument exists, so project files cannot come in that way.
2. Copy, then remove, with a comparison between: a duplicate is harmless and a lost key is not.
3. Undo state lives in the startup file as names-only notes. A state file could drift from the file, and a saved
   copy of the original would be another plain-text leak.
4. An unusual line is refused, not interpreted. A wrong parse could save a wrong value and delete the right one.
5. The command runs in the calling terminal, as restore does, because it shows no value and takes none by hand.
6. The parser is checked against real zsh: made-up lines are run by zsh and the two results compared.
7. Reading files can't foresee everything zsh does, so a real terminal has the last word: the one envctl runs in before
   a move, and a new one after it. envctl never starts a shell to find out, because that would run the user's files.

### Touched seams
- CLI: command table, help, renderer's command examples, choosing screen, and a new startup-file module. Store: one
  addition, a replacement that refuses if the saved value has changed. Doctor: unchanged; its loading-line check is looser than this needs.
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

---
name: envctl
description: Use envctl when a project needs an API key, a tool reports a missing credential, or a secret is about to go into chat, a file or a command. Guide terminal entry, run a requested program with named keys, manage saved keys and who gets each one, diagnose setup, or help with recovery and skill installation.
metadata:
  envctl-version: 0.9.0
---

# Work with keys by name

Keep values in the user’s own terminal. Use key names in chat and commands.
Never request, capture, print, inspect, or transmit key values or parts of them.
Here a *key* is any secret that a program reads: an API key, a token, a password or a connection string.
Never ask for a value in chat, a file, a command or an agent-visible terminal. Leave
secret files, shell exports and environment variables that hold keys to the user.

## Speak the user’s words

The user knows what a key, a terminal and a `.env` file are, and may never have used envctl. Say what the key is
for, what the window will ask and which key to press. Name who does each step: you, the user, or envctl. Say *key*,
*backup*, *Shell* and *Command*, and explain an envctl word in one sentence when you first use it:

- **Command**: envctl gives the key only to a program started with `envctl run --only NAME`. Right for one program or task, and
  when the user is not sure.
- **Shell**: every program and agent in a new terminal gets the key, once `~/.zshrc` has envctl’s loading line. So does
  every program started with `envctl run` alone.
- **The loading line**: `eval "$(envctl export)"` in `~/.zshrc`. It makes new terminals load the Shell keys.

*Scope*, *credential*, *archive* and *receipt* are words of commands and plain output, for you and not for the user.

## Start with the task

Establish which program needs which key and what the user wants done. If a name is
unclear, ask for the variable name alone. Use `envctl list --json` to check the saved
names and who gets each key. The `hidden` array lists Command keys. Other names in `names` are Shell keys.

- **Use a saved key** — go straight to [run the requested program](#run-the-requested-program).
  If a tool cannot see a saved key, check [health](#check-health-and-inventory) before proposing replacement.
- **Add or replace a key** — identify the screen the user will see below. Replace an
  existing value only when the user wants it replaced.
- **Change who gets a saved key** — [change it](#change-who-gets-a-key) without typing the key again.
- **A task would put a secret in chat, a file or a command** — [offer envctl](#offer-a-standing-instruction).

Before promising to run a program, confirm the user requested it. For a Command
key, proceed only if the user explicitly names that key or confirms its exact
name for this use. If needed, ask “Should I transcribe the memos with your saved `OPENAI_API_KEY`?” A request to save a key ends with the save.

## Add or replace a key

Choose the path before explaining the window. Use `--no-tui` for a plain reply in
your session. The separate entry window keeps its interactive controls.

| Situation | What the user sees | What to run after explaining |
| --- | --- | --- |
| New name, user chooses in the window | Who gets it, with Command selected | `envctl --no-tui ask API_TOKEN` |
| New name, user explicitly asked for Shell or Command | That choice, and Value | `envctl --no-tui ask API_TOKEN --scope command` or `--scope shell` |
| Replacement | The saved choice of Shell or Command, and Value | `envctl --no-tui ask API_TOKEN` |

A recommendation is never permission to bypass the menu. For replacement, preserve
who gets the key. Handle a requested change of that separately. If the user prefers to
start entry themselves, give them `envctl set API_TOKEN` for their own terminal, where it asks for the key in place.
Never run `set` yourself: in a terminal you control, the key would pass through your hands. `ask` always opens a window of the user’s own.

### Help the user choose Shell or Command

For a new key with a menu, explain that both save it on their Mac. Base the
recommendation on which programs need it and how they start.

- Recommend **Command** for a particular script, test or deployment, even a daily one,
  for privileged or production access, or when the use is unclear. New terminals do not
  load the key. A program gets it each time you start it with the key’s name.
- Recommend **Shell** when several trusted tools need it routinely and the user accepts
  broader access. Once `~/.zshrc` has the loading line, new terminals load it, and every
  program and agent started there can read it.

If the trade-off matters, ask “Should every program in a new terminal get this key,
or only programs started with its name?” Respect the user’s choice. They can change it later.

## Walk the user through entry

Give the full directions **before** starting the blocking request. Name the key, what it is for and
the new window. For a menu, explain the recommendation and the exact
keys to press. The user chooses. For a fixed choice, skip the menu directions and say
which one applies. Explain the dots, the number of characters to check before
Enter saves, Ctrl-C to cancel and what happens after saving. Adapt these examples to the task.

**One script**

> The script needs OPENAI_API_KEY to transcribe your memos, and envctl doesn’t have that key yet. I’ll open a new window for it, so the key stays out of this chat.
>
> The window first asks who gets the key. Press Enter to keep Command, so that envctl gives it only to programs started with this key’s name.
>
> Then paste the key and press Enter. You’ll see dots, and then how many characters arrived. Press Enter again to save, or R to start again. Ctrl-C cancels. I’ll wait here, and start the script once envctl has saved the key.

**Several everyday tools**

> Three of your tools use this key, so I’d choose Shell. Every program and agent in a new terminal then gets it, once your `~/.zshrc` has one line from envctl. I can show you the line afterwards.
>
> I’ll open a new window for OPENAI_API_KEY. It first asks who gets the key. Press the up arrow once for Shell, then Enter. Then paste the key and press Enter. You’ll see how many characters arrived. Press Enter again to save, or R to start again. Ctrl-C cancels. I’ll tell you when it’s saved.

**Replacement**

> I’ll open a new window to replace OPENAI_API_KEY. The same programs get it as before, though a terminal that is open keeps the old key, so the window asks only for the new key. Paste it and press Enter. Check the number of characters, then press Enter again to save. Ctrl-C cancels and keeps the old key. I’ll wait here.

### Verify the save

Saving writes to envctl’s own folder and opens a window, so a sandbox can stop it. If `ask` says that it cannot prepare
the entry or secure the state directory, hand the user `envctl set API_TOKEN` for their own terminal.

Run the selected request once and wait for it to finish. Keep the request open and
do not poll. Require exit zero and the exact reply for the expected name and action,
such as `API_TOKEN set` or `API_TOKEN rotated`. The window’s **Got it** means
typing is finished. The reply confirms that envctl saved the key, checked it and listed its name.
A name in `envctl list` cannot prove replacement.

On cancellation, timeout, error or an unexpected reply, pause the task. Report what
happened and retry only on request. On success, tell the user they can close the
window. If a note says that the backup holds an older value, pass it on: they run `envctl backup` themselves. Check who gets the key with `envctl list --json` if it affects the next step.
Resume authorised work or explain how to use the saved key. `envctl run --only NAME` works at once, for Shell and for Command.
For a Shell key, tell the user: “Open a new terminal window first. Programs in the old one don’t have the key yet.” New terminals load it
only once `~/.zshrc` has the loading line, and the user adds that line.

If the user mentioned a copy in a `.env` file or `~/.zshrc`, tell them it is still there, and that
any program or agent that can read the file can read the key. For keys in `~/.zshrc` or another zsh startup
file, suggest they run `envctl migrate` in their own terminal: they choose the keys, and envctl moves them and
removes the old lines once they agree. Never run it yourself. For `.env` files, suggest they run `envctl scan FOLDER`
in their own terminal, with the folder that holds their projects. It finds the keys that several projects share, saves the ones
they choose and lists each line it finds that still has a copy. It changes no file. Never run it yourself: the choice is theirs, and
envctl refuses it in a pipe. They delete the old lines themselves, after the steps for
[clearing it up](https://github.com/rcverse/envctl/blob/main/docs/move-keys.md#keys-in-your-projects-env-files).
Leave the edit to them, and do not open the file.
If they say the copy is already gone, leave this out.

## Run the requested program

Select the smallest set of keys the user authorised. Put the exact names
in `--only`.

```sh
envctl run --only API_TOKEN -- ./my-command
```

For several names, use `envctl run --only API_TOKEN,DATABASE_URL -- ./my-command --verbose`.
Without `--only`, envctl adds every Shell key. The program also inherits the existing
environment and can expose its keys. Never run a command designed to reveal them.
Report the program’s exit status and the result relevant to the user’s request.

When a program expects another variable name, give it the saved key under that name:
`envctl run --only API_KEY=SHOP_API_KEY -- ./my-command`. Do not ask the user to save the key twice.

envctl masks a key that the program prints: you see `[API_TOKEN masked]`, and a note names it. The value did not reach you.
Tell the user that this program prints the key, because it may also reach logs that envctl does not see.
envctl masks nothing in a terminal, because that is where people work. Run `envctl run` through your ordinary command tool, without
a terminal of its own (a PTY). If you must use one, send the output to a file with `> FILE 2>&1` and read the file, so that the exit status stays the program’s.
Add `--raw-output` only when the user asks for unmasked output, or for a command that writes the key into a file they named.
Send that output to the file, never to this session.

If the output shows a key all the same, the value has entered this session. Stop and tell the user which key it
was, without repeating the value. Suggest they replace it at the service that issued it, then save
the new one with envctl.
If the output does not name the key, list the ones you passed and do not look for a match.
Do not run that program with a key again until it no longer prints one.

## Check health and inventory

Run `envctl doctor` to check, by name only, the saved keys, the installation, the loading line and the last backup.
Always name a command: `envctl` on its own opens a menu for the user in a terminal and waits for a key. Suggest it to a
user who wants to see what to do next.
Doctor never repairs anything. Explain findings in terms of the user’s task. A Mac with no Shell
keys needs no loading line. A missing line can explain why a tool that the user starts as usual cannot find
a Shell key. Offer the user the choice of running it with `run --only` or adding the line to their own
`~/.zshrc`. Never add it for them, there or in any other file.
The user’s terminal words these findings differently. The guide to
[doctor findings](https://github.com/rcverse/envctl/blob/main/docs/troubleshooting.md#doctor-findings) pairs the two.

Run `envctl manifest` for a sorted list of the names. It contains `NAME=<configured>` lines, never
values or parts of them. Use `--output PATH` only when the user asks for that file.

## Change who gets a key

On request, `envctl scope API_TOKEN command` keeps an existing key out of new terminals, and
`envctl scope API_TOKEN shell` lets them load it. Expect `API_TOKEN command` or `API_TOKEN shell` and
exit zero. Programs that are already running keep the copy they have.

Older commands remain valid. For creation, `envctl ask API_TOKEN --hide` and the user’s
`envctl set API_TOKEN --hide` select Command. For an existing key,
`envctl --no-interaction hide API_TOKEN` and `envctl --no-interaction unhide API_TOKEN`
report `API_TOKEN hidden` and `API_TOKEN unhidden` respectively.

## Remove a key

After the user explicitly approves deletion of that name from their Keychain and envctl’s list, run
`envctl --no-interaction remove API_TOKEN --yes`. Expect `API_TOKEN removed`.
If removal fails, report the error, which holds only the name, so the user can see where the key or its name is left.

## Let the user check which key is saved

The agent never asks for or receives any characters of a key. Hand the user the exact command
`envctl peek API_TOKEN` to run in their own terminal. A new window shows them the first four and last four
characters; do not ask what it showed. After a short value, a cancel or a timeout, the user has not checked the key.

## Hand export to the user

The agent never executes `envctl export`, `eval` or a shell-export workflow. When the user requests an
export, hand them `eval "$(envctl export --only API_TOKEN)"` to run in their own terminal. For all
Shell keys, hand them `eval "$(envctl export)"`. Command keys stay out of export.
Tell the user that `envctl export` on its own prints the keys. Never ask them to paste its output or their environment.

## Leave backups to the user

The agent never executes backup, restore or load, and never reads, copies or transmits backup or identity files.
When the user wants one of these operations, hand them the exact command to run in their own terminal:
`envctl backup`, `envctl restore FILE --dry-run`, or `envctl load --identity PATH FILE`.
Recipient and identity modes are human non-interactive paths, not agent exceptions.
For moving to another Mac, or choosing what a restore replaces, point them to
[back up and move your keys](https://github.com/rcverse/envctl/blob/main/docs/recovery.md).

## Offer a standing instruction

If you notice a task about to put a key in chat, a project file or a command, offer envctl
and the following wording for the user’s global agent instructions. Keep the offer brief.
Do not look for exposed values, repeat them or make edits on your own.

```markdown
Use envctl for my API keys, tokens and passwords. Work with their names, and never
ask me to paste one into chat, a file or a command. Before you run `envctl ask NAME`,
tell me what the key is for, whether you'd choose Shell or Command and why, and what
to press. Let me choose in the window. Wait until envctl has saved the key, then run
the program I asked for with `envctl run --only NAME -- COMMAND`. Never look at or
print one.
```

Show the user the file path and exact edit before changing anything. Wait for explicit approval
of that edit, even if they already approved skill installation. If they decline, continue
the task without editing their instructions.

## Print, preview or install this skill

`envctl skill --print` prints only the bundled skill. Preview the default shared copy and Claude
symlink with `envctl skill --dry-run`, or select one real copy with
`envctl skill --dry-run --agent agents` or `envctl skill --dry-run --agent claude`.

Installation changes files, so show the user the plan and obtain their approval first. Use
`envctl skill --yes` only for an approved default installation, or add `--agent agents` or
`--agent claude` for the approved selected target. Replacing differing content separately requires
the user's explicit approval for `--force`; never treat installation approval as replacement approval.
Expect `installed` or `current` target lines and a successful exit status. Any other result is not a
successful installation.

If the user would rather set this up themselves, point them to
[set up your coding agent](https://github.com/rcverse/envctl/blob/main/docs/agent-setup.md).

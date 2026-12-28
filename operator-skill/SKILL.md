---
name: envctl
description: Use envctl when a project needs an API key, a tool reports a missing credential, or a secret is about to go into chat, a file or a command. Guide terminal entry, run a requested program with named keys, manage saved keys and delivery scope, diagnose setup, or help with recovery and skill installation.
metadata:
  envctl-version: 0.8.0
---

# Work with keys by name

Keep values in the user’s own terminal. Use credential names in chat and commands.
Never request, capture, print, inspect, or transmit credential values or redacted fragments.
Never ask for a value in chat, a file, a command or an agent-visible terminal. Leave
secret files, shell exports and credential-bearing environment variables to the user.

## Start with the task

Establish which program needs which key and what the user wants done. If a name is
unclear, ask for the variable name alone. Use `envctl list --json` to check the saved
names and scopes. The `hidden` array lists Command keys. Other names in `names` are Shell keys.

- **Use a saved key** — go straight to [run the requested program](#run-the-requested-program).
  If a tool cannot see a saved key, check [health](#check-health-and-inventory) before proposing replacement.
- **Add or replace a key** — identify the screen the user will see below. Replace an
  existing value only when the user wants it replaced.
- **Change how a saved key is delivered** — [change scope](#change-scope-on-request) without re-entry.
- **A task would put a secret in chat, a file or a command** — [offer envctl](#offer-a-standing-instruction).

Before promising to run a program, confirm the user requested it. For a Command
key, proceed only if the user explicitly names that credential or confirms its exact
name for this use. If needed, ask “Should I run the checkout test with `STRIPE_API_KEY`?” A request to save a key ends with the save.

## Add or replace a key

Choose the path before explaining the window. Use `--no-tui` for a plain receipt in
your session. The separate entry window keeps its interactive controls.

| Situation | What the user sees | What to run after explaining |
| --- | --- | --- |
| New name, user chooses in the window | Who gets it, with Command selected | `envctl --no-tui ask API_TOKEN` |
| New name, user explicitly requested a scope | Requested scope and Value | `envctl --no-tui ask API_TOKEN --scope command` or `--scope shell` |
| Replacement | Saved scope and Value | `envctl --no-tui ask API_TOKEN` |

A recommendation is never permission to bypass the menu. For replacement, preserve
the saved scope. Handle any requested scope change separately. If the user prefers to
start entry themselves, give them `envctl set API_TOKEN` for their own terminal, where it asks for the key in place.
Never run `set` yourself: in a terminal you control, the key would pass through your hands. `ask` always opens a window of the user’s own.

### Help the user choose a scope

For a new key with a menu, explain that both options save it on their Mac. Base the
recommendation on which programs need it and how they start.

- Recommend **Command** for a particular test, script or deployment, even a daily one,
  for privileged or production access, or when the use is unclear. The key stays out
  of shell startup. A program can receive it each time it is selected by name.
- Recommend **Shell** when several trusted tools need it routinely and the user accepts
  broader access. With automatic loading configured, future terminals load it and
  programs and agents started there can inherit it.

If the trade-off matters, ask “Do you want this available whenever you open a terminal,
or just when you run this test?” Respect the user’s choice. They can change it later.

## Walk the user through entry

Give the full directions **before** starting the blocking request. Name the key and
the separate terminal window. For a menu, explain the recommendation and the exact
keys to press. The user chooses. For a fixed scope, skip the menu directions and say
which setting applies. Explain the masked prompt, the character count to check before
Enter saves, Ctrl-C to cancel and what happens after saving. Adapt these examples to the task.

**One checkout test**

> I’d choose Command because just the checkout test needs this key. Your Mac saves it for reuse. I can give it to the test by name without loading it in every terminal.
>
> I’ll open a separate terminal for STRIPE_API_KEY. Under Who gets it, the `>` is already beside Command, so press Enter.
>
> Paste the key at Value and press Enter. You’ll see dots, then how many characters arrived. Press Enter again to save, or R to start again. Ctrl-C cancels. I’ll wait here and run the test once the save is confirmed.

**Several everyday tools**

> I’d choose Shell for your three tools. With automatic loading set up, they’ll pick up the key when you start them in a fresh terminal. Other programs you launch there can get it too.
>
> I’ll open a separate terminal for OPENAI_API_KEY. Under Who gets it, press the up arrow once for Shell, then Enter. Paste the key at Value and press Enter. You’ll see how many characters arrived. Press Enter again to save, or R to start again. Ctrl-C cancels. I’ll let you know when it’s saved.

**Replacement**

> I’ll open a separate terminal to replace STRIPE_API_KEY. It keeps its Command setting, so you’ll go straight to Value. Paste the replacement there and press Enter. Check the number of characters, then press Enter again to save. Ctrl-C cancels. I’ll wait for confirmation.

### Verify the save

Saving writes to envctl’s own folder and opens a window, so a sandbox can stop it. If `ask` says that it cannot prepare
the entry or secure the state directory, hand the user `envctl set API_TOKEN` for their own terminal.

Run the selected request once and wait for it to finish. Keep the request open and
do not poll. Require exit zero and the direct receipt for the expected name and action,
such as `API_TOKEN set` or `API_TOKEN rotated`. The window’s **Got it** means
typing is finished. The receipt confirms verified storage and the index update.
A name in `envctl list` cannot prove replacement.

On cancellation, timeout, error or unexpected receipt, pause the task. Report what
happened and retry only on request. On success, tell the user they can close the
window. If a note says that the backup holds an older value, pass it on: they run `envctl backup` themselves. Check the actual scope with `envctl list --json` if it affects the next step.
Resume authorised work or explain how to use the saved key. A Shell key may need a
fresh terminal with automatic loading configured. Either scope works immediately
with explicit selection.

If the user mentioned a copy in a `.env` file or `~/.zshrc`, tell them it is still there, and that
any program or agent that can read the file can read the key. For keys in `~/.zshrc` or another zsh startup
file, suggest they run `envctl migrate` in their own terminal: they choose the keys, and envctl moves them and
removes the old lines once they agree. Never run it yourself. For `.env` files, suggest they run `envctl scan FOLDER`
in their own terminal, with the folder that holds their projects. It finds the keys that several projects share, saves the ones
they choose and lists each line that still has a copy. It changes no file. Never run it yourself: the choice is theirs, and
envctl refuses it in a pipe. They delete the old lines themselves, after the steps for
[clearing it up](https://github.com/rcverse/envctl/blob/main/docs/usage.md#move-a-key-out-of-env-or-zshrc).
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

Run `envctl doctor` for names-only consistency, installation, shell-hook and backup-coverage findings.
Always name a command: `envctl` on its own opens a menu for the user in a terminal and waits for a key. Suggest it to a
user who wants to see what to do next.
Doctor never repairs state. Explain findings in terms of the user’s task. A Mac with no Shell
keys needs no startup hook. A missing hook can explain why a tool launched normally cannot find
a Shell key. Offer the user the choice of running it with `run --only` or setting up their own
shell. Never enable export for them.
The user’s terminal words these findings differently. The guide to
[doctor findings](https://github.com/rcverse/envctl/blob/main/docs/troubleshooting.md#doctor-findings) pairs the two.

Run `envctl manifest` for a sorted names-only inventory. It contains `NAME=<configured>` lines, never
values or fragments. Use `--output PATH` only when the user asks for that file.

## Change scope on request

To keep an existing key out of shell export, use `envctl scope API_TOKEN command`. To include
it, use `envctl scope API_TOKEN shell`. Expect `API_TOKEN command` or `API_TOKEN shell` and
exit zero. Changing scope leaves copies already inherited by running processes untouched.

Older commands remain valid. For creation, `envctl ask API_TOKEN --hide` and the user’s
`envctl set API_TOKEN --hide` select Command. For an existing key,
`envctl --no-interaction hide API_TOKEN` and `envctl --no-interaction unhide API_TOKEN`
report `API_TOKEN hidden` and `API_TOKEN unhidden` respectively.

## Remove a credential

After the user explicitly approves deletion of that name from the Keychain and index, run
`envctl --no-interaction remove API_TOKEN --yes`. Expect `API_TOKEN removed`.
If removal fails, report the names-only error so the user can see which state still needs attention.

## Request identification

The agent never asks for or receives an identification fragment. Hand the user the exact command
`envctl peek API_TOKEN` to run in their own terminal. The fresh terminal shows only the permitted
fragment; do not ask what it showed. A short value, cancellation or timeout is not successful
identification.

## Hand export to the user

The agent never executes `envctl export`, `eval` or a shell-export workflow. When the user requests an
export, hand them `eval "$(envctl export --only API_TOKEN)"` to run in their own terminal. For all
Shell keys, hand them `eval "$(envctl export)"`. Command keys stay out of export.
Never ask the user to paste the resulting assignments or environment.

## Human-operated archive commands

The agent never executes backup, restore or load, and never reads, copies or transmits archive or identity files.
When the user wants one of these operations, hand them the exact command to run in their own terminal:
`envctl backup`, `envctl restore ARCHIVE --dry-run`, or `envctl load --identity PATH ARCHIVE`.
Recipient and identity modes are human non-interactive paths, not agent exceptions.
For moving to another Mac, or choosing what a restore replaces, point them to
[back up and move your keys](https://github.com/rcverse/envctl/blob/main/docs/recovery.md).

## Offer a standing instruction

If you notice a task about to put a key in chat, a project file or a command, offer envctl
and the following wording for the user’s global agent instructions. Keep the offer brief.
Do not look for exposed values, repeat them or make edits on your own.

```markdown
Use envctl for secrets. Work by name and never ask me to paste a value into chat,
a file or a command. Recommend a scope, explain what it means and tell me what
to press before you run `envctl ask NAME`. Let me choose in the window. Wait
for success before running my requested command with
`envctl run --only NAME -- COMMAND`. Never inspect or print values.
```

Show the user the file path and exact edit before changing anything. Wait for explicit approval
of that edit, even if they already approved skill installation. If they decline, continue
the task without editing their instructions.

## Print, preview or install this skill

`envctl skill --print` prints only the bundled skill. Preview the default shared copy and Claude
symlink with `envctl skill --dry-run`, or select one real copy with
`envctl skill --dry-run --agent agents` or `envctl skill --dry-run --agent claude`.

Installation changes files, so obtain the user's approval first and show them the plan. Use
`envctl skill --yes` only for an approved default installation, or add `--agent agents` or
`--agent claude` for the approved selected target. Replacing differing content separately requires
the user's explicit approval for `--force`; never treat installation approval as replacement approval.
Expect `installed` or `current` target lines and a successful exit status. Any other result is not a
successful installation.

If the user would rather set this up themselves, point them to
[set up your coding agent](https://github.com/rcverse/envctl/blob/main/docs/agent-setup.md).

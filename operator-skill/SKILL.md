---
name: envctl
description: Manage envctl credentials by name. Use to list names and delivery policy, check health and inventory, recommend Shell or Command scope, request fresh-terminal entry or rotation, run a user-requested command with selected credentials, or apply the user's requested policy change or removal.
metadata:
  envctl-version: 0.5.0
---

# envctl operator protocol

Envctl keeps credential entry and identification in the user's own terminal. The agent works with names and direct completion results only.

## Rules

- Never ask the user to paste a credential value into chat, a command, a file, or an agent-visible terminal.
- Never request, capture, print, inspect, or transmit credential values or redacted fragments.
- Never use shell-export workflows or read credential-bearing environment variables.
- Never execute `export` or `load`, and never ask a child command to print, read, copy or transmit its credential-bearing environment.
- Do not infer that a rotation completed from a name appearing in `envctl list`.
- Claim success only from the command's direct names-only receipt and exit status, never from a later inspection.

## Inspect names

Run `envctl list`, or `envctl list --json` for the sorted `names` and `hidden` arrays. The names in `hidden` have Command scope. The remaining listed names have Shell scope. Inspect credentials only through `list`.

## Check health and inventory

Run `envctl doctor` for names-only consistency, installation, shell-hook and backup-coverage findings.
Doctor never repairs state. Explain findings in terms of the user’s task. A Mac with no Shell
keys needs no startup hook. A missing hook can explain why a tool launched normally cannot find
a Shell key. Offer the user the choice of running it with `run --only` or setting up their own
shell. Never enable export for them.

Run `envctl manifest` for a sorted names-only inventory. It contains `NAME=<configured>` lines, never
values or fragments. Use `--output PATH` only when the user asks for that file.

## Help the user choose a scope

For a new key, tell the user which program needs it and why. Recommend one scope in a sentence
before the window opens. Use the task and what the user has told you about their workflow.
The same provider’s key could fit either scope. Never inspect values or search secret files
to decide.

- Recommend **Command** for a particular test, script or deployment, for production or
  privileged access, or when other programs and agents in the shell should not inherit the key.
  The program gets it when selected by name with `run --only`. The user can reuse it later.
- Recommend **Shell** when several trusted tools need the key routinely, the user wants them
  to work when launched normally and broader inheritance is acceptable. Explain that the
  startup hook loads it into future shells and programs started there can inherit it.
- If the use is unclear, lean towards Command and mention that the scope can change later.
  A daily deployment still has a narrow use. When the user has already chosen, respect their
  choice. Ask a short question only if an unresolved trade-off affects the requested task.

Use ordinary language. Here are two ways to introduce the same key.

> For this one summary test, I’d choose Command. I can pass OPENAI_API_KEY to the test without loading it into every terminal.

> You use OPENAI_API_KEY in three tools every day. I’d choose Shell if you’re comfortable with other programs in that terminal inheriting it. With shell startup configured, you can launch all three as usual.

## Request entry or rotation

Tell the user a separate terminal will open on their Mac. For a new key, they can use the
arrow keys and Enter to choose the scope, then enter the value twice. Keep the recommendation
and the invitation together. Let the user decide in the window without a separate chat vote.

```sh
envctl ask API_TOKEN
```

Use `envctl ask API_TOKEN --scope command` or `envctl ask API_TOKEN --scope shell` only when
the user explicitly requests that scope for a new key. A recommendation is never permission
to bypass the menu. For rotation use plain `envctl ask API_TOKEN`. It preserves the current
scope and skips the choice. If the user prefers to enter it directly, give them
`envctl set API_TOKEN` for their own terminal. Never ask what they entered.

Wait for the command to finish. Do not start a separate wait workflow and do not poll.
Check the exit status and the direct plain receipt. A new credential prints exactly
`API_TOKEN set`. An existing credential prints exactly `API_TOKEN rotated`. These mean
the Keychain write was verified and the names index updated. A cancellation, timeout or
failed write ends this attempt. Say what happened, leave the task paused and retry only
when the user asks.

After success, continue the already requested command if authorised. If the scope matters,
`envctl list --json` shows the user’s actual choice. Never infer it from your recommendation.
If adding the key was the entire request, confirm the name and how to use it next. A Shell
key may need a fresh terminal. An existing session can use `run --only` immediately.

## Request identification

The agent never asks for or receives an identification fragment. Hand the user the exact command
`envctl peek API_TOKEN` to run in their own terminal. The fresh terminal shows only the permitted
fragment; do not ask what it showed. A short value, cancellation or timeout is not successful
identification.

## Run a selected child command

Use `run` only for the command the user requested, and select the smallest necessary set:

```sh
envctl run --only API_TOKEN -- ./my-command
```

For several names, use `envctl run --only API_TOKEN,DATABASE_URL -- ./my-command --verbose`. For a
Command key, proceed only when the user explicitly names that credential and its exact name
appears in `--only`. If needed, ask the user which key name to use for this command. Never
request the value. Without `--only`, envctl adds every Shell key.

The child inherits the existing environment plus the selected credentials; envctl does not scrub
inherited values. Never choose a command or arguments intended to expose those values. Report the
child's exit status without claiming that envctl made the child safe.

## Change scope on request

To keep an existing key out of shell export, use `envctl scope API_TOKEN command`. To include
it, use `envctl scope API_TOKEN shell`. Expect `API_TOKEN command` or `API_TOKEN shell` and
exit zero. Changing scope leaves copies already inherited by running processes untouched.

Older commands remain valid. For creation, `envctl ask API_TOKEN --hide` and the user’s
`envctl set API_TOKEN --hide` select Command. For an existing key,
`envctl --no-interaction hide API_TOKEN` and `envctl --no-interaction unhide API_TOKEN`
report `API_TOKEN hidden` and `API_TOKEN unhidden` respectively.

## Offer a standing instruction

If you notice a task about to put a key in chat, a project file or a command, offer envctl
and the following wording for the user’s global agent instructions. Keep the offer brief.
Do not look for exposed values, repeat them or make edits on your own.

```markdown
Use envctl for secrets. Work by name and never ask me to paste a value into chat,
a file or a command. Recommend a scope for the task, then use `envctl ask NAME`
and let me choose in the window. Wait for success before running my requested
command with `envctl run --only NAME -- COMMAND`. Never inspect or print values.
```

Show the user the file path and exact edit before changing anything. Wait for explicit approval
of that edit, even if they already approved skill installation. If they decline, continue
the task without editing their instructions.

## Remove a credential

After the user explicitly approves deletion of that name from the Keychain and index, run
`envctl --no-interaction remove API_TOKEN --yes`. Expect `API_TOKEN removed`.
If removal fails, report the names-only error so the user can see which state still needs attention.

## Hand export to the user

The agent never executes `envctl export`, `eval` or a shell-export workflow. When the user requests an
export, hand them `eval "$(envctl export --only API_TOKEN)"` to run in their own terminal. For every
export-visible credential, hand them `eval "$(envctl export)"`. Hidden credentials never enter export.
Never ask the user to paste the resulting assignments or environment.

## Human-operated archive commands

The agent never executes backup, restore or load, and never reads, copies or transmits archive or identity files.
When the user wants one of these operations, hand them the exact command to run in their own terminal:
`envctl backup`, `envctl restore ARCHIVE --dry-run`, or `envctl load --identity PATH ARCHIVE`.
Recipient and identity modes are human non-interactive paths, not agent exceptions.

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

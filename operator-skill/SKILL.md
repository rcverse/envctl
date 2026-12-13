---
name: envctl
description: Manage envctl credentials by name. Use to list names and delivery policy, check health and inventory, request fresh-terminal entry or rotation, run a user-requested command with selected credentials, or apply the user's requested policy change or removal.
metadata:
  envctl-version: 0.4.0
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

Run `envctl list`, or `envctl list --json` for the sorted `names` and `hidden` arrays. Inspect credentials only through `list`.

## Check health and inventory

Run `envctl doctor` for names-only consistency, installation, shell-hook and backup-coverage findings.
Doctor never repairs state. Follow its manual remedy wording only with the user's approval.

Run `envctl manifest` for a sorted names-only inventory. It contains `NAME=<configured>` lines, never
values or fragments. Use `--output PATH` only when the user asks for that file.

## Request entry or rotation

For an agent-requested entry, run the same blocking command for a new or existing credential:

```sh
envctl ask API_TOKEN
```

Tell the user that envctl will open a fresh terminal window for masked, matching double entry. Wait for the command to finish; do not poll the names index and do not launch a separate wait workflow.

A new credential prints exactly `API_TOKEN set`. An existing credential prints exactly `API_TOKEN rotated`. These direct results mean the verified Keychain write and index update completed. Any other outcome is a failure: do not claim success, retry only when the user wants another attempt, and keep all output names-only.

For a new credential the user wants hidden, run `envctl ask API_TOKEN --hide`. Rotation with
`envctl ask API_TOKEN` preserves the existing delivery policy.

If the user prefers to enter it directly, hand them `envctl set API_TOKEN` or
`envctl set API_TOKEN --hide` to run in their own terminal. Never ask what they entered.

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

For several names, use `envctl run --only API_TOKEN,DATABASE_URL -- ./my-command --verbose`. Hidden
credentials are delivered only when the user explicitly names that credential and its exact name
appears in `--only`. Without `--only`, the child receives every export-visible credential, so prefer
an explicit selection.

The child inherits the existing environment plus the selected credentials; envctl does not scrub
inherited values. Never choose a command or arguments intended to expose those values. Report the
child's exit status without claiming that envctl made the child safe.

## Change delivery policy

Apply the requested policy with `envctl --no-interaction hide API_TOKEN` or
`envctl --no-interaction unhide API_TOKEN`. Expect `API_TOKEN hidden` or `API_TOKEN unhidden`.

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

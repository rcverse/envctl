# Help someone install envctl on a Mac

Read the [operator skill](../operator-skill/SKILL.md) before installing anything. It explains how
to work with credential names and how to leave values in the user’s own terminal. You can
complete installation and verify the result without a key. Never search for credentials,
read secret files or ask the user to paste environment variables or terminal output.

## 1. Check where the user works

Confirm you are on the user’s Mac. The entry window needs to open on their desktop. If you
are working on a remote host or in a container, explain where installation needs to happen.
Linux supports [read-only archive loading](recovery.md#load-on-linux-without-write-back),
which the user runs themselves.

Check `command -v envctl` and `command -v brew`. If envctl is present, identify what the shell
would run before proceeding. An alias, shell function or another binary can have the same
name. Preserve it and explain any conflict. If the intended envctl is already installed,
skip installation and check the version.

## 2. Explain the proposed change and wait for agreement

Tell the user what you found. On a Mac with Homebrew and no envctl, you might say

> I can install envctl with Homebrew. That gives you the command-line tool. You can decide
> afterwards whether to save the agent instructions or load keys at shell startup.

Show the command and wait for approval before running it.

```sh
brew install rcverse/tap/envctl
```

If Homebrew is unavailable, offer the [other installation options](../README.md#other-installation-options).
Ask before installing prerequisites. Leave changes to shell configuration to the user.

## 3. Check the installation

Run `envctl --version` and `envctl --help`. Read `envctl skill --print` for the instructions
bundled with this binary. Follow that copy for the installed version. Run `envctl doctor`
and explain any findings separately from whether installation succeeded.

A fresh installation can have no keys and no shell startup line. If the user has Shell keys
and the diagnostic warns about the missing line, explain what it would do. Future interactive
zsh sessions would load those keys and programs launched there could inherit them. The user
can instead select a key with `run --only`. Point them to [shell setup](../README.md#choose-how-to-load-your-keys).
Never run `envctl export` or inspect the resulting environment.

## 4. Offer to save the skill

Saving the skill makes the instructions available in future sessions. Offer it separately.
Run `envctl skill --dry-run` to show the exact destinations. Wait for the user’s agreement
before `envctl skill --yes`. Check for a successful exit and `installed` or `current` for each
target. Follow the bundled skill for a single destination or a conflict. Replacing different
content with `--force` requires separate approval.

Report the version, diagnostics and whether you saved the skill. If setup was the whole
request, finish here. Editing global instructions requires its own preview and consent.

## 5. Return to the task, if there is one

If a key is missing, use the operator skill’s scope guidance. Tell the user which program
needs the key and recommend a scope in the same message that introduces the window.
A single test usually points to Command. Several routinely used tools may justify Shell
if broader inheritance is acceptable. Leave the selection to the user unless they explicitly
requested a scope.

Before running `envctl ask NAME`, follow the [entry walkthrough](../operator-skill/SKILL.md#walk-the-user-through-entry).
Name the key in the separate terminal. Explain that Shell is initially selected and pressing
↓ once moves the marker to Command. Tell the user which to choose and why, how to confirm
with Enter and how to complete the masked Value and Confirm prompts. Skip the menu directions
when replacing a key or using an explicitly requested scope. Wait for verified success,
tell the user they can close the window and resume only the work they requested. Never ask
what they typed.

The [README exercise](../README.md#try-it-in-your-terminal) is for the user to try in their own
terminal. Do not run the environment check on their behalf.

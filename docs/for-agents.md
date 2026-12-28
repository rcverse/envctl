# Set up envctl for someone: a guide for coding agents

envctl is a macOS command-line tool that keeps your API keys in your login Keychain and gives them to the programs you choose.
You work with key names. The user types values in their own terminal window.

Two rules hold from the first step. Never ask for a value, or for pasted environment variables or terminal
output. Never search for credentials, read secret files or run `envctl export`. You can finish setup without a key.

## 1. Check that envctl fits

It fits when the user works on a Mac and has API keys, tokens or passwords that programs read from
environment variables. First confirm that you are running on the user’s Mac. Judge the rest from what they
tell you. Say so plainly, and stop, when they need:

- **Keys managed on Linux or a remote host.** The entry window has to open on the user’s own Mac desktop. If you
  are working in a container or on another machine, explain where installation needs to happen. Linux supports
  [loading a backup](recovery.md#load-on-linux-without-write-back), which the user runs themselves.
- **SSH keys, certificates or other multi-line secrets.** envctl stores single-line printable ASCII.
- **A shared or synced vault.** envctl is for one person and does not sync.
- **A sandbox.** envctl does not stop an agent with unrestricted access to the Mac from reaching keys.

## 2. Read the skill before you install anything

The [operator skill](../operator-skill/SKILL.md) explains how to work with key names, and how to leave values in
the user’s own terminal. It governs everything you do with envctl after this page.

## 3. Look at what is there

Run `command -v envctl` and `command -v brew`. If envctl is present, identify what the shell would run before
you go on, because an alias, a shell function or another program can have the same name. Preserve it and explain
any conflict. If the intended envctl is already installed, skip to step 5.

## 4. Propose the installation and wait for a yes

Tell the user what you found and what would change. With Homebrew and no envctl, you might say:

> I can install envctl with Homebrew. That gives you the command-line tool. You can decide afterwards whether to save the agent instructions or load keys at shell startup.

Show the command, and run it only after they agree.

```sh
brew install rcverse/tap/envctl
```

Without Homebrew, offer the [other ways to install](install.md). Ask before installing prerequisites. Leave
changes to shell configuration to the user.

## 5. Check the installation

Run `envctl --version` and `envctl --help`; `envctl help all` has every command and setting, and `envctl help run` the options of one command. Read `envctl skill --print`, the instructions bundled with this
binary, and follow that copy for the installed version. Run `envctl doctor`, and explain its findings separately
from whether installation succeeded. `envctl` on its own is for the user: in a terminal it opens a menu and waits.

A new installation can have no keys and no startup line in `~/.zshrc`. If the user has Shell keys and doctor
warns about the missing line, explain what the line does: future interactive zsh sessions would load those keys,
and programs started there could read them. The user can select a key with `run --only` instead. Point them to
[loading Shell keys](usage.md#load-shell-keys-in-every-new-terminal). Never run `envctl export` or inspect the
resulting environment.

## 6. Offer to save the skill

Saving it makes the instructions available in later sessions. This is a separate choice, so offer it separately.
Run `envctl skill --dry-run` and show the exact destinations. Wait for agreement before you run
`envctl skill --yes`, then check for a successful exit and `installed` or `current` for each target. Follow the
bundled skill for a single destination or a conflict. Replacing different content with `--force` needs its own approval.

Report the version, what doctor found and whether the skill was saved. If setup was the whole request, stop here.
Editing the user’s global instructions needs its own preview and consent.

If the user says they keep keys in `~/.zshrc` or another zsh startup file, tell them about `envctl migrate`. They run it in
their own terminal and choose what moves. Do not run it, and do not open the file. If they say they paste the same keys into
several projects, tell them about `envctl scan FOLDER`, which finds those keys in `.env` files. They run that themselves too.
[Move keys out of your files](move-keys.md) has the steps for both.

## 7. Return to the task, if there is one

Check `envctl list --json` for the name. If the key is saved, use it for the requested program, or find out why the
program cannot see it. Replace it only on request. Before you promise to run a program with a Command key, make sure
the user has named or confirmed that key for this use.

If the key is missing, follow the installed skill’s [entry walkthrough](../operator-skill/SKILL.md#walk-the-user-through-entry).
Before the window opens, say what the key is for, whether you recommend Shell or Command and why, and what to press. Leave the choice in the window
to the user, unless they explicitly asked for one. Skip the menu directions for a replacement, or when the choice is already made.

Run `envctl --no-tui ask NAME` with the options that apply. Wait for exit status 0 and the matching `NAME set` or
`NAME rotated`. Then tell the user they can close the window, and resume any authorised task. If they cancel or the
save is unconfirmed, pause and explain what happened. Never ask what they typed.

The [practice run with a made-up key](usage.md#try-it-with-a-made-up-key) is for the user to try in their own
terminal. Do not run its environment check for them.

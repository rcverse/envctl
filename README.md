<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/images/banner-dark.png">
  <img alt="envctl. One place for your API keys on your Mac. Your agent asks. You type the key. A name tag reading OPENAI_API_KEY crosses from the agent’s side to yours." src="docs/images/banner-light.png">
</picture>

# envctl

**One place for your API keys on your Mac. Your agent asks. You type the key.**

envctl helps you manage your own keys: save, find, replace, back up and move them, and choose who gets each one. You save a key once, in your Mac’s Keychain, and your scripts, your tools and your agent use it by name.

[Install](#install) · [How it works](#how-it-works) · [What you can do](#what-you-can-do) · [Who gets each key](#choose-who-gets-each-key) · [What it can’t do](#what-it-cant-do) · [Guides](#guides)

## Install

With [Homebrew](https://brew.sh), in your terminal:

```sh
brew install rcverse/tap/envctl
envctl skill
```

The second command adds the skill, a page of instructions that teaches your coding agent to use envctl. It shows where the skill goes and asks before it adds anything. If you don’t use an agent, leave it out.

**Or ask your agent.** Paste this to an agent that runs commands on your Mac, such as Claude Code or Codex:

```text
Read https://github.com/rcverse/envctl/blob/main/docs/for-agents.md
and help me install envctl on this Mac.
Show me what you’ll change before you install anything.
```

That guide tells your agent to install envctl, check it and offer the skill, and to wait for your yes twice: before it installs envctl, and before it adds the skill. [What it can’t do](#what-it-cant-do) says what an agent can still reach.

envctl runs on Apple silicon and Intel. Loading keys into each new terminal and `envctl migrate` are for zsh, the shell that macOS starts with. The binary is not notarised by Apple. Homebrew checks it against the checksum that the release publishes. `envctl --version` should print `envctl 0.9.0`. No Homebrew? [Install the file directly](docs/install.md#install-without-homebrew). The [install guide](docs/install.md) also has Go, a build from source, and Linux.

## How it works

### With your coding agent

This works with agents that run commands on your Mac, such as Claude Code and Codex. You say what you want done, and your agent works with the key’s name:

> **You** Transcribe the voice memos in `~/Memos` with OpenAI.
>
> **Agent** The script needs OPENAI_API_KEY, and envctl doesn’t have it yet. I’ll open a new window for it, so the key stays out of this chat. Press Enter to keep Command, so that envctl gives it only to programs started with this key’s name. Then paste the key, press Enter, check the number of characters, and press Enter again. I’ll wait here, and start the script with the key once envctl has saved it.

![The agent asks for OPENAI_API_KEY and waits. In a separate window, you paste the key, shown as dots, and save it. The agent then runs the script.](docs/images/command.gif)

*The conversation and the key are made up. The text in the window on the right is envctl’s own, shortened.*

Your agent ran two commands. The first opened your window. The second started the script with the key. `--no-tui` gives your agent a plain text reply.

```sh
envctl --no-tui ask OPENAI_API_KEY
envctl run --only OPENAI_API_KEY -- python transcribe.py ~/Memos
```

Next week another of your scripts needs the same key. It is already there, and you paste nothing. [Set up your coding agent](docs/agent-setup.md) says what the skill lets your agent do, and what it leaves to you.

<details>
<summary>Have your agent use envctl in every project</summary>

Add this to `~/.claude/CLAUDE.md`, or to the `AGENTS.md` that your agent reads everywhere:

```markdown
Use envctl for my API keys, tokens and passwords. Work with their names, and never
ask me to paste one into chat, a file or a command. Before you run `envctl ask NAME`,
tell me what the key is for, whether you'd choose Shell or Command and why, and what
to press. Let me choose in the window. Wait until envctl has saved the key, then run
the program I asked for with `envctl run --only NAME -- COMMAND`. Never look at or
print one.
```

</details>

### In your terminal

You can do the same by hand:

```sh
envctl set NAME
envctl run --only NAME -- COMMAND
```

In place of `NAME`, type the name that your program looks for, such as `OPENAI_API_KEY`. In place of `COMMAND`, put the command that you usually start the program with.

![Command is chosen at first. Enter goes on to the key, which shows as dots. envctl says how many characters it has, and Enter saves it.](docs/images/entry.gif)

*The key is made up. The text is envctl’s own, shortened.*

`envctl set` asks for the key right in your terminal and shows a dot for each character. Run it in a terminal of your own, [not one that an agent controls](docs/security.md#how-a-typed-key-travels). `envctl run` starts a program, and the program finds the key in the environment variable with that name. envctl itself never connects to the internet.

Type `envctl` on its own to see what needs your attention and choose what to do next. [Your first key](docs/first-key.md) goes through it step by step.

## What you can do

| | |
|---|---|
| **Collect the keys you already have** | `envctl migrate` moves them out of `~/.zshrc`. `envctl scan ~/Projects` finds the ones you pasted into several projects. |
| **Use a key without pasting it into a chat** | Your agent asks for the key by name. You paste it in a window of your own, and envctl starts the program with it. |
| **Keep them in order** | See every key by name, replace or remove one, change who gets it, and let `envctl doctor` tell you what needs attention. |
| **Take them with you** | `envctl backup` makes one encrypted file, in the `age` format, and `envctl restore` brings your keys back on another Mac. |

**Do you have keys in files already?** `envctl migrate` lists the keys in your zsh startup files by name. You choose, envctl copies them to your Keychain, checks each copy, and removes the old lines after you agree. If a Shell key needs it, envctl then also adds [the line that loads your Shell keys](#choose-who-gets-each-key). `envctl scan ~/Projects` looks through the `.env` files of your projects, saves each key you choose once, and lists every line it finds that still has a copy. It changes nothing in your projects, so [you delete those lines yourself](docs/move-keys.md#keys-in-your-projects-env-files). Until an old copy is gone, your agent can still read it there.

## Choose who gets each key

You choose when you save a key, and you can change it later with `envctl scope NAME shell` or `envctl scope NAME command`.

| | Who envctl gives the key to | Good for |
|---|---|---|
| **Command** (start here) | Only a program started with the key’s name: `envctl run --only NAME -- COMMAND` | A key that one script, test or project needs |
| **Shell** | Every program and agent in a new terminal, once `~/.zshrc` has envctl’s loading line. Also every program started with `envctl run` and no `--only` | A key that many of your tools need |

The loading line makes each new terminal load your Shell keys. You add it once, at the end of `~/.zshrc`:

```sh
eval "$(envctl export)"
```

Don’t run `envctl export` on its own, because it prints your keys. If you let agents run any command in your terminal, leave the line out and use Command, so that your keys are not in the agent’s terminal by accident. That does not stop such an agent: it can name the key itself, and envctl does not ask you.

## What it can’t do

envctl helps to prevent accidents: keys in chats, in files, in the output your agent reads. It relies on your agent to follow the skill, and an agent can ignore it. **It is not a lock against an agent that may run any command.**

- **An agent that may run any command can get any saved key,** through envctl or through macOS’s own `security` tool, and nothing asks you first. Limit which commands your agent may run. A sandbox alone does not do this: a command in it can still read your Keychain.
- **An agent in a terminal that loaded your Shell keys can read them.** So can every other program you start there.
- **A program that gets a key can send it anywhere.** If it prints the key, your agent usually sees `[NAME masked]` instead, [but not always](docs/security.md#how-a-programs-output-is-masked). Give keys only to programs you trust.
- **envctl is for one person on a Mac.** It doesn’t sync keys or share them with a team, and you make the backups yourself. On a Linux computer, envctl can only load your Shell keys from a backup, for the programs you start there.
- **It saves keys, tokens and passwords of one line.** Keep SSH keys in your SSH agent, and certificates in files.

[What envctl protects, and what it doesn’t](docs/security.md) tells you more. Read it before you let an agent run commands on your Mac.

## Guides

| Start | Every day | When you need it |
|---|---|---|
| [Your first key, step by step](docs/first-key.md) | [Save, use, change and remove keys](docs/usage.md) | [Move keys out of your files](docs/move-keys.md) |
| [Set up your agent](docs/agent-setup.md) | | [Back up, or move to a new Mac](docs/recovery.md) |
| [What can still read your keys](docs/security.md) | | [Fix a problem](docs/troubleshooting.md) |

[All the guides](docs/README.md), with the ones for scripts, for other ways to install and for people who work on envctl.

## Development

```sh
go build ./...
go vet ./...
go test -count=1 ./...
go test -tags=acceptance -count=1 ./...
```

The acceptance suite uses made-up values, a throwaway Keychain service and its own temporary folders. Never point development runs, `ENVCTL_DIR` or `ENVCTL_SERVICE` at real keys. Maintainers can follow [the release runbook](docs/maintainers/release.md) to reproduce and publish a build, and [the zsh cutover runbook](docs/maintainers/cutover.md) to replace an existing zsh `envctl`.

envctl is open source under the [MIT licence](LICENSE). Report a suspected vulnerability [privately](https://github.com/rcverse/envctl/security/advisories/new), as [the security policy](SECURITY.md) describes, and never include a real key.

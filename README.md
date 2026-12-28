<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/images/banner-dark.png">
  <img alt="envctl. Your agent asks. You type the key. A name tag reading STRIPE_API_KEY crosses from the agent’s side to yours." src="docs/images/banner-light.png">
</picture>

# envctl

envctl is a macOS command-line tool that keeps your API keys in your login Keychain and gives them to the programs you choose.
Your coding agent asks for a key by name. You type it in a separate window, so it stays out of the chat. The name is the
environment variable your program reads, such as `OPENAI_API_KEY`.

[See it work](https://rcverse.github.io/envctl/) · [Install](#install) · [Set up your agent](#set-up-your-agent) · [What it can’t do](#what-it-cant-do) · [Guides](#guides)

## How it goes

You’re fixing a checkout timeout, and one test needs a Stripe key.

> **You** Run the checkout test with STRIPE_API_KEY and check that it retries just once.
>
> **Agent** I’d choose Command because just the checkout test needs this key. I’ll open a separate terminal. Command is already selected, so press Enter. Paste the key, check its length and press Enter to save. I’ll wait here and run the test once the save is confirmed.

![The agent loads the envctl skill, asks for STRIPE_API_KEY and waits. In a separate window, you keep Command, paste the key, shown as dots, and save it. The agent sees “STRIPE_API_KEY set” and runs the checkout test.](docs/images/command.gif)

*The key, the conversation and the test result are made up. The text in the window on the right is envctl’s own.*

The agent ran two commands. The first opened your window and waited. The second gave the saved key to one program.

```sh
envctl --no-tui ask STRIPE_API_KEY
envctl run --only STRIPE_API_KEY -- npm run test:checkout
```

`--no-tui` gives the agent a plain text reply. The key stays in your Keychain, so next time only the second command is needed. No agent? Run `envctl set STRIPE_API_KEY` yourself, and it asks the same questions right in your terminal.

## Install

### On your Mac

```sh
brew install rcverse/tap/envctl
```

Then run `envctl --version`, which should print `envctl 0.8.0`, and `envctl doctor`, which checks your setup.
Whenever you wonder what to do next, run `envctl` on its own. It shows what needs your attention, and you choose the next step with the arrow keys.
The binary is not notarised by Apple. Homebrew checks it against the release’s published checksum.

### With your coding agent

Paste this into an agent that runs on your Mac.

```text
Read https://github.com/rcverse/envctl/blob/main/docs/for-agents.md
and help me install envctl on this Mac.
Show me what you’ll change before you install anything.
```

### Your first key

Save it, then name it when you run the program that needs it.

```sh
envctl set OPENAI_API_KEY
envctl run --only OPENAI_API_KEY -- your-command
```

Already have keys in `~/.zshrc`? Run `envctl migrate` in your own terminal. You choose the keys, envctl copies them to your Keychain and checks each copy, then it removes the old lines once you agree. Pasted the same key into project after project? Run `envctl scan ~/Dev`, with the folder that holds your projects. It finds the keys that several projects share in their `.env` files, saves each one once, and lists every line that still has a copy. It changes no file, so [you delete those lines yourself](docs/usage.md#move-a-key-out-of-env-or-zshrc). Until an old copy is gone, your agent can still read it there.

The [install guide](docs/install.md) covers Go, building from source, Linux, updating and removing envctl.

## Choose who gets each key

When you save a key, you pick its scope. You can change it later without typing the key again.

| | **Shell** | **Command** |
|---|---|---|
| Good for | A key several of your tools need | A key one test, script or deployment needs |
| How it’s delivered | With automatic loading set up, it loads in every new terminal | You name it each time: `envctl run --only NAME -- COMMAND` |
| Who envctl gives it to | Every program and agent you start in those terminals | The program you name |

**envctl doesn’t ask you again each time.** An agent that may run commands on your Mac can name the key itself, whichever scope you choose.

Automatic loading is one line in `~/.zshrc`. Add it there yourself, and don’t run `envctl export` on its own, because it prints your keys.

```sh
eval "$(envctl export)"
```

If you run unrestricted agents in your terminal, leave that line out and use Command. [Everyday use](docs/usage.md) has the rest, including a practice run with a made-up key.

## Set up your agent

envctl comes with a skill, a short set of instructions that teaches your agent to suggest a scope, tell you what to press, and wait until the key is saved. See where it would go, then install it.

```sh
envctl skill --dry-run
envctl skill --yes
```

You can also give your agent a standing instruction, in `~/.claude/CLAUDE.md` or its `AGENTS.md`:

```markdown
Use envctl for my API keys. Work with their names, and never ask me to paste a key
into chat, a file or a command. Before you run `envctl ask NAME`, tell me what the
key is for, whether you'd choose Shell or Command and why, and what to press. Let
me choose in the window. Wait until envctl has saved the key, then run the program
I asked for with `envctl run --only NAME -- COMMAND`. Never look at or print a key.
```

[Set up your coding agent](docs/agent-setup.md) explains what the skill allows and how to install it for one tool.

## What it can’t do

envctl is not a sandbox. It helps an agent that follows instructions work without your keys in the chat.

- **It can’t hide keys from everything on your Mac.** An agent in a terminal that loaded your Shell keys can read them. So can an agent allowed to run any command.
- **It can’t control a program you give a key to.** That program can send the key anywhere. If it prints the key, your agent usually sees `[NAME masked]` instead ([when it doesn’t](docs/security.md#how-a-programs-output-is-masked)). Give keys only to programs you trust.
- **It doesn’t back up, sync or share keys for you.** You [make an encrypted backup](docs/recovery.md) yourself, and use it to move to another Mac.
- **It manages keys on macOS only.** Linux can load a backup and nothing more.
- **It stores single-line keys, tokens and passwords.** Keep SSH keys in your SSH agent and certificates in files.

Read [what envctl protects, and what it doesn’t](docs/security.md) before you give an agent shell access.

## Guides

| I want to | Read |
|---|---|
| Add, move, use, check, change or remove a key | [Everyday use](docs/usage.md) |
| Get my agent to use envctl | [Set up your coding agent](docs/agent-setup.md) |
| Back up my keys, or move to another Mac | [Back up and move your keys](docs/recovery.md) |
| Install another way, update or uninstall | [Install, update and remove](docs/install.md) |
| Understand a message or fix a problem | [Troubleshooting](docs/troubleshooting.md) |
| Know what can still read my keys | [What envctl protects](docs/security.md) |

## Development

```sh
go build ./...
go vet ./...
go test -count=1 ./...
go test -tags=acceptance -count=1 ./...
```

The acceptance suite uses made-up values, a throwaway Keychain service and its own temporary folders. Never point development runs, `ENVCTL_DIR` or `ENVCTL_SERVICE` at real keys. Maintainers can follow [the release runbook](docs/release.md) to reproduce and publish a build, and [the zsh cutover runbook](docs/cutover.md) to replace an existing zsh `envctl`.

envctl is open source under the [MIT licence](LICENSE). Report a suspected vulnerability [privately](https://github.com/rcverse/envctl/security/advisories/new), as [the security policy](SECURITY.md) describes, and never include a real key.

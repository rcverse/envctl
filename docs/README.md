# Guides

envctl keeps your API keys in your Mac's Keychain and gives them, by name, to the programs you choose. The
[README](../README.md) says what it is for. These guides say how to use it, in the order you are likely to need them.

## Start here

| Guide | What it gives you |
|---|---|
| [Your first key](first-key.md) | From nothing to one program that runs with a saved key, in about five minutes |
| [Set up your coding agent](agent-setup.md) | An agent that asks for keys by name and waits while you type them |
| [What envctl protects, and what it doesn't](security.md) | What can still read your keys. Read it before you let an agent run commands on your Mac |

## Every day

| Guide | What it gives you |
|---|---|
| [Everyday use](usage.md) | How to save, use, check, replace and remove keys, and choose who gets each one |

## When you need it

| Guide | When |
|---|---|
| [Move keys out of your files](move-keys.md) | You have keys in `~/.zshrc` or in your projects' `.env` files |
| [Back up and move your keys](recovery.md) | You want a backup, have a new Mac, or need your keys on a Linux computer |
| [Troubleshooting](troubleshooting.md) | A program can't find its key, or envctl says something you don't expect |
| [Scripts and settings](scripts.md) | You call envctl from a script, or want to change how it behaves |
| [Install, update and remove](install.md) | You don't use Homebrew, want a new version, or want envctl gone |

For a coding agent that sets envctl up for someone, there is [a guide of its own](for-agents.md).

## For people who work on envctl

These pages are not needed to use envctl: [what the product is](product.md), [how it looks and speaks](design.md),
[how a release is made](maintainers/release.md), [the test on Linux](maintainers/linux-rehearsal.md),
[the change from the old zsh version](maintainers/cutover.md) and [the website's design](maintainers/website-design.md).

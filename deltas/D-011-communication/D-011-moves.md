# D-011 — where every fact from the old README went

The old README had 2,508 words. Compared with `git show main:README.md`, section by section.

| Old README | Where it lives |
|---|---|
| Opening: what envctl is, Shell, Command, agents, moving Macs | README opening, *Choose who gets each key*, *Guides* |
| Add a key across several tools: the chat, `--no-tui ask`, the receipt | agent-setup.md, *Ask for what you need* |
| … the window, Ghostty then Terminal, the `>` marker, `shell.gif` | usage.md, *Add a key* |
| … an open terminal keeps its environment | usage.md, *Load Shell keys in every new terminal* |
| Give a key to one checkout test: the chat, `command.gif`, `run --only` | README, *How it goes* |
| … what follows `--` is your usual command | usage.md, *Give a key to one program* |
| Install on macOS: check for an existing copy, checksum, ad-hoc signature, not notarised, `--version`, `doctor` | README, *Install*, and install.md, opening and *Check that it worked* |
| Install with an agent | README, *With your coding agent*, and agent-setup.md |
| … it checks first, asks before installing, needs no key | for-agents.md, steps 3 to 6 |
| Try it in your terminal (`ENVCTL_DEMO`) | usage.md, *Try it with a made-up key* |
| Automatic loading in zsh, after any `PATH` line | README, *Choose who gets each key*, and usage.md |
| **Warning:** `envctl export` on its own prints values; keep it in your own terminal | README, *Choose who gets each key*, and usage.md |
| **Warning:** with unrestricted agents, skip the startup line and select keys per command | README, *Choose who gets each key*, and usage.md |
| A single program; plain `run` adds all Shell keys | usage.md, *Give a key to one program* |
| Changing scope; running programs keep their copies | usage.md, *Change a key's scope* |
| Install the skill, paths, `--agent`, `--force` | README, *Set up your agent*, and agent-setup.md |
| `npx skills`, which can be ahead of the binary; one route per destination | agent-setup.md, *With npx skills* |
| Standing instruction, and when the skill offers it | README and agent-setup.md |
| How the key reaches your program (diagram) | security.md, *How a typed key travels*, and the website |
| **Warning:** run programs you trust; the program can print or send the key | README, *What it can’t do*, security.md, and the website |
| **Warning:** Command does not ask for permission again; an unrestricted agent can run other commands | README, *Choose who gets each key*, usage.md, security.md, and the website |
| **Warning:** `--only` selects what envctl adds, and the program also inherits its parent’s environment | usage.md, *Give a key to one program*, and security.md |
| What you can store | README, *What it can’t do*, and usage.md |
| Go, source, `PATH`, Linux download, reproducible checksums | install.md |
| Update, and reviewing the skill afterwards | install.md, *Update* |
| Uninstall; keys, state and backups stay | install.md, *Uninstall* |
| Development checks; never point runs at live keys | README, *Development* |
| Licence, private vulnerability reports | README, *Development*, and SECURITY.md |

The old `docs/usage.md` section on the skill and its limits is in agent-setup.md, *What the skill tells your agent*.

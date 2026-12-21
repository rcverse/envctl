# envctl — Manage API keys for your Mac’s shell and coding agents

Your app looks for an environment variable called `OPENAI_API_KEY`. Where do you put the key itself?
envctl is a macOS command-line tool that saves it in your login Keychain. You choose how your
programs get it.

- **Shell** lets you load a key automatically when you open a terminal. Programs and coding agents you start there can inherit it.
- **Command** keeps a key out of shell startup. Give it to a specific program by name each time you run it.
- **Working with a coding agent?** It can ask for a key by name and wait while you enter the value in a separate window on your Mac. You never need to paste the key into chat.
- **Moving to another Mac?** [Back up your keys](docs/recovery.md) in an encrypted file and restore them with their scopes intact.

[Install on macOS](#install) · [Ask your agent to install it](#install-with-an-agent) · [Try it in your terminal](#try-it-in-your-terminal)

## Add a key you use across several tools

You’ve built a meeting summariser. It needs the same OpenAI key as two other tools you run
from Terminal. You want to type each tool’s usual command and have it work.

In your own terminal, run `envctl set OPENAI_API_KEY`. Or, if you’re already working with a
coding agent, you can start in chat. This example uses an agent that supports the
[envctl skill](#set-up-your-agent) as a slash command.

> **You** /envctl I need to add an OpenAI key. I’ll use it for the summariser and my other terminal tools.
>
> **Agent** I’d choose Shell for your three tools. With automatic loading set up, they’ll pick up the key when you start them in a fresh terminal. Other programs you launch there can get it too.
>
> I’ll open a separate terminal for OPENAI_API_KEY. Shell is already selected, so press Enter. Type the key at Value, then again at Confirm, pressing Enter each time. You’ll see bullets as you type. Ctrl-C cancels. I’ll let you know when it’s saved.

The agent runs `envctl --no-tui ask OPENAI_API_KEY`. The flag gives the agent a plain text
reply. You still get the interactive menu. By default, envctl tries Ghostty first and falls
back to your Mac’s built-in Terminal app. Look for the `>` next to **Shell** under **Delivery scope**.

![Shell starts selected. Pressing Enter moves to the masked value and confirmation fields. The window then shows Entry complete.](docs/images/shell.gif)

Once envctl verifies the saved key, the agent receives `OPENAI_API_KEY set`. You can close the
entry window. With [shell startup configured](#choose-how-to-load-your-keys), the next terminal
you open loads the key. An already open terminal keeps its existing environment.

## Give a key to one checkout test

You’re fixing a checkout timeout. The local tests pass, but one integration test needs a Stripe
test key. Even if you run that test every day, it’s the only program that needs the key.

> **You** Run the checkout test with STRIPE_API_KEY and check that it retries just once.
>
> **Agent** I’d choose Command because just the checkout test needs this key. Your Mac saves it for reuse. I can give it to the test by name without loading it in every terminal.
>
> I’ll open a separate terminal for STRIPE_API_KEY. Under Delivery scope, the `>` starts beside Shell. Press the down arrow once to highlight Command, then Enter.
>
> Type the key at Value and press Enter. Type it again at Confirm and press Enter. You’ll see bullets as you type. Ctrl-C cancels. I’ll wait here and run the test once the save is confirmed.

In the window on the right, **Command** is the second menu option. Watch the `>` move
down from Shell. On the left, the agent waits for `STRIPE_API_KEY set` and then runs the
test without another message from you.

![The agent waits while you choose Command and confirm the key. After the save succeeds, the agent runs the checkout test with the named key.](docs/images/command.gif)

*The right panel shows envctl’s entry window with synthetic input. The agent conversation and test result on the left illustrate the workflow.*

Here’s the command the agent runs. You can use the same pattern yourself.

```sh
envctl run --only STRIPE_API_KEY -- npm run test:checkout
```

Everything after `--` is the project’s usual test command. envctl adds `STRIPE_API_KEY` to
that program’s environment. The next time you run the test, repeat the command. The key stays
in Keychain, so you can skip entry.

## Install

### Install it yourself on macOS

If you have used envctl before, check `command -v envctl` for an existing installation first.

```sh
brew install rcverse/tap/envctl
```

Homebrew downloads the Apple silicon or Intel binary and checks its checksum. The binary
carries Go’s ad-hoc signature and is not notarised by Apple. If you don’t use Homebrew,
see [other installation options](#other-installation-options).

Run `envctl --version` and `envctl doctor`. For this release, expect `envctl 0.5.0`.
The health check tells you whether your shell can find envctl and whether the saved names
agree with Keychain. An empty installation needs neither a shell startup line nor a backup.

### Install with an agent

If your coding agent runs on your Mac, send it this message.

> Read https://github.com/rcverse/envctl/blob/main/docs/for-agents.md and help me install envctl on this Mac. Show me what you’ll change before you install anything.

The [agent setup guide](docs/for-agents.md) starts by checking for an existing installation.
Your agent asks before installing, checks the result and offers to save the envctl skill
for future sessions. You can finish setup without an API key.

## Try it in your terminal

You can try Command scope with a made-up value. Run `envctl list` first. If `ENVCTL_DEMO`
is already listed, choose another unused name throughout this example.

```sh
envctl set ENVCTL_DEMO
```

In the separate window, press ↓ once to move the `>` from **Shell** to **Command**, then
press Enter. Type a made-up word at **Value** and press Enter. Type it again at **Confirm**
and press Enter. Once the save succeeds, run these commands in your original terminal.

```sh
envctl list
envctl run --only ENVCTL_DEMO -- sh -c 'test -n "$ENVCTL_DEMO" && echo "Key available"'
```

Look for `ENVCTL_DEMO` under **Command** and the message `Key available`. The check
prints the message without displaying the word. To remove the demo afterwards, run
`envctl remove ENVCTL_DEMO` and confirm the name.

## Choose how to load your keys

**For automatic loading in zsh**, add this line to your own `~/.zshrc`, the file zsh reads
when an interactive shell starts. Put it after any line that adds envctl to your `PATH`.

```sh
eval "$(envctl export)"
```

Each interactive shell that runs this line loads all Shell keys. Programs and agents
started from it can inherit them. Running `envctl export` on its own prints values.
Keep this step in your own terminal. If you run unrestricted agents there, skip the startup line and select keys per command.

**For a single program**, use `envctl run --only NAME -- COMMAND`. This works immediately
for either scope. Without `--only`, `envctl run` adds all Shell keys.

**To change your mind**, use `envctl scope`. For example, if you stop using the OpenAI key
across several tools, keep it out of future shell exports with

```sh
envctl scope OPENAI_API_KEY command
```

To include it again, run `envctl scope OPENAI_API_KEY shell`. Neither command changes the
stored value. Programs already running may retain their copies. [Everyday use](docs/usage.md)
covers choosing a scope on the command line, replacing a key and checking which one you saved.

## Set up your agent

An operator skill is a short set of instructions your coding agent can follow. It teaches
the agent to recommend a scope for the task, request entry by name, wait for confirmation
and run the command you asked for. You can use envctl directly without installing a skill.

### Install the skill that matches your binary

Read the skill and preview where it will go.

```sh
envctl skill --print
envctl skill --dry-run
```

By default, envctl copies the skill to `~/.agents/skills/envctl` and links
`~/.claude/skills/envctl` to that copy. If the proposed paths look right, run

```sh
envctl skill --yes
```

For one tool, add `--agent agents` or `--agent claude` to both commands that preview and
apply the installation. Review differing files before using `--force` to replace them.

### If you use npx skills

```sh
npx skills add rcverse/envctl --skill envctl
```

This selects the operator skill from the repository. Its current version can be ahead of
your installed binary. Choose one installation route per destination. Use `npx skills update`
for a copy managed by that tool.

### Give your agent a standing instruction

You can add this to your global instructions, such as `~/.claude/CLAUDE.md` or your agent’s
`AGENTS.md`. If your agent notices a task about to put a secret in a file or chat, the skill
tells it to offer this wording and wait for your approval of the exact edit.

```markdown
Use envctl for secrets. Work by name and never ask me to paste a value into chat,
a file or a command. Recommend a scope, explain what it means and tell me what
to press before you run `envctl ask NAME`. Let me choose in the window. Wait
for success before running my requested command with
`envctl run --only NAME -- COMMAND`. Never inspect or print values.
```

## How the key reaches your program

In the checkout example, the agent uses the name twice. First it asks envctl to save
your key. Then it asks envctl to start the test with that key. The two steps can be
seconds or weeks apart.

```mermaid
sequenceDiagram
    participant A as Coding agent
    participant E as envctl
    participant W as Your terminal window
    participant K as macOS login Keychain
    participant T as Checkout test
    A->>E: envctl --no-tui ask STRIPE_API_KEY
    E->>W: Open a separate window
    Note over W: Choose Command and enter the key twice
    W->>E: Send it over a private local socket
    E->>K: Store and verify the key
    E-->>A: STRIPE_API_KEY set
    A->>E: envctl run --only STRIPE_API_KEY -- npm run test:checkout
    E->>K: Read STRIPE_API_KEY
    K-->>E: Return the value
    E->>T: Start with the key in its environment
    T-->>A: Test output and exit status
```

**Run programs you trust.** The entry window keeps the value out of the agent’s confirmation message.
The program gets the value and can print or transmit it. Command scope requires a name
each time, without prompting you for permission again. An unrestricted agent can run other
commands on your Mac. envctl provides no sandbox.

`--only` selects what envctl adds. The program also inherits its parent’s environment. For the narrowest exposure, skip shell-wide export and use `run --only` with trusted commands. [Read the security guide](docs/security.md) before giving an agent shell access.

### What you can store

Use envctl for single-line API keys, tokens and passwords made up of printable ASCII characters. Keep SSH keys in your SSH agent and multiline certificates in files. You decide when to back up and restore your keys across Macs.

## Other installation options

### With Go 1.27 or later

To build the tagged release directly, run

```sh
go install github.com/rcverse/envctl@v0.5.0
```

`go install` writes the binary to `$(go env GOPATH)/bin`. Add that directory to `PATH` if it is not there already.

### From source

These commands put the binary in `$HOME/.local/bin`.

```sh
git clone https://github.com/rcverse/envctl.git
cd envctl
mkdir -p "$HOME/.local/bin"
go build -trimpath -o "$HOME/.local/bin/envctl" .
```

Add that directory to your current `PATH`. To keep it for future zsh sessions, put the same line in `~/.zshrc`.

```sh
export PATH="$HOME/.local/bin:$PATH"
```

Check the build with `envctl --version` and `envctl --help`.

<details>
<summary>Load an encrypted backup on Linux (read-only)</summary>

Manage your keys on a Mac. On a Linux server or in a container, `envctl load` can read an encrypted backup without writing changes back. See [loading a backup on Linux](docs/recovery.md#load-on-linux-without-write-back).

These commands download the AMD64 binary and [release checksums](https://github.com/rcverse/envctl/releases/download/v0.5.0/SHA256SUMS), then install the verified binary.

```sh
(
  set -e
  download_dir=$(mktemp -d)
  cd "$download_dir"
  release=https://github.com/rcverse/envctl/releases/download/v0.5.0
  binary=envctl_0.5.0_linux_amd64
  curl -fLO "$release/$binary"
  curl -fLO "$release/SHA256SUMS"
  checksum=$(awk -v binary="$binary" '$2 == binary { line = $0; count++ }
    END { if (count != 1) exit 1; print line }' SHA256SUMS)
  printf '%s\n' "$checksum" | sha256sum -c -
  mkdir -p "$HOME/.local/bin"
  install -m 0755 "$binary" "$HOME/.local/bin/envctl"
)
```

On ARM64, use `envctl_0.5.0_linux_arm64` instead.

Every release's `SHA256SUMS` can be reproduced byte for byte from its tag. [The release runbook](docs/release.md#reproduce-a-release) shows how.

</details>

## More help

- [Everyday use](docs/usage.md) explains how to identify, replace and remove a key.
- [Backup and recovery](docs/recovery.md) covers moving to another Mac, importing older backups and using a backup on Linux.
- [Troubleshooting](docs/troubleshooting.md) explains `envctl doctor` findings, terminal or Keychain errors, and exit codes.
- [Security and threat model](docs/security.md) explains which processes can read a key.
- **Maintainers** can follow [the release runbook](docs/release.md) to reproduce and publish a build. See [the zsh cutover runbook](docs/cutover.md) for replacing an existing zsh `envctl`.

## Update

Use the route you installed with. For Homebrew, run

```sh
brew update
brew upgrade envctl
envctl --version
envctl skill --dry-run
```

On Linux, download and verify the new release's binary under [Other installation options](#other-installation-options). With Go, run `go install` again with the new tag. For a source checkout:

```sh
cd envctl
git pull --ff-only
go build -trimpath -o "$HOME/.local/bin/envctl" .
```

For the bundled skill, review `envctl skill --dry-run` after upgrading. If it proposes replacing a copy you want to update, review the differences before running `envctl skill --force --yes`. Existing Keychain credentials and `~/.config/envctl` state are preserved.

## Uninstall

Removing envctl does **not** delete credentials, local state, or encrypted backups. Decide separately whether to remove only the program or also delete stored secrets.

### Optional: delete stored credentials and state

If you also want to remove secrets from the login Keychain, **do so before deleting the binary**:

```sh
envctl list
envctl --no-interaction remove API_TOKEN --yes
```

Repeat for each credential you intend to delete. Delete `~/.config/envctl` yourself only if you also want to remove the remaining names, delivery policies, and backup coverage stamp. Encrypted `.age` archives and age identity files live wherever you saved them. Retain or delete them separately.

### Remove the program, hook, and skill

1. For Homebrew, run

   ```sh
   brew uninstall envctl
   ```

   If you installed into `$HOME/.local/bin` using the commands above, remove that binary.

   ```sh
   rm "$HOME/.local/bin/envctl"
   ```

2. Remove the `eval "$(envctl export)"` line if you added it. Keep shared `PATH` entries used by other tools.
3. If you used the default bundled installation, check that these paths contain only the skill copy and its link before removing them.

   ```sh
   rm -rf "$HOME/.agents/skills/envctl"
   rm -f "$HOME/.claude/skills/envctl"
   ```

## Development checks

```sh
go build ./...
go vet ./...
go test -count=1 ./...
go test -tags=acceptance -count=1 ./...
```

The acceptance suite uses synthetic values, a throwaway Keychain service, isolated state, and disposable homes. Never point development runs or `ENVCTL_DIR` / `ENVCTL_SERVICE` experiments at live credentials.

## Licence and security

envctl is licensed under the [MIT licence](LICENSE). Report suspected vulnerabilities privately through [GitHub's private vulnerability reporting](https://github.com/rcverse/envctl/security/advisories/new) as described in [the security policy](SECURITY.md). Never include real credentials in a report.

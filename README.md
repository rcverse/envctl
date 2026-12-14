# envctl

envctl is a single-user personal secrets CLI for developers who work with coding agents. Your agent can inspect credential names, toggle delivery policy, and launch commands with selected secrets, while typing and identifying secret values stay in a fresh terminal window that belongs only to you.

**Version 0.5.0.** Install it with Homebrew on macOS, or download the read-only Linux binary from the [release page](https://github.com/rcverse/envctl/releases).

## What envctl protects—and what it does not

When you store or check a secret (`set`, `ask`, or `peek`), envctl opens a fresh Ghostty or Terminal.app window and passes the typed value or short prefix/suffix back over a private, memory-only Unix socket. Values live in your macOS login Keychain; local state in `~/.config/envctl` holds only credential names, delivery policies (`export` or `hidden`), and a backup coverage stamp.

envctl is **not a sandbox**, **not a team vault**, and **not an airgap**:

- **Agents are guided by protocol, not isolated by a sandbox.** An agent with unrestricted local execution inside a shell where you ran `eval "$(envctl export)"` can read those exported variables.
- **Selective injection beats ambient shell export.** Keep sensitive keys hidden (`--hide` or `hide`) and pass only what a task needs with `envctl run --only NAME -- ./my-command`.

Read [the security guide](docs/security.md) before relying on envctl around untrusted code or unrestricted agent shells.

## Before you install

Check these constraints before installing:

- **macOS vs Linux:** macOS manages credentials (login Keychain via `/usr/bin/security`, fresh Ghostty or Terminal.app windows). Linux is **read-only**: `envctl load` decrypts recipient-encrypted archives without a Keychain or write-back. Each release's Linux binaries pass the real Linux headless-load rehearsal before publication; cross-building alone is not runtime proof.
- **Terminal requirements:** On macOS, Ghostty or Terminal.app opens entry and `peek` windows. Examples use zsh. No external `age` binary is needed—encryption is built in.
- **Supported secret format:** Non-empty, single-line printable ASCII only (API keys, tokens, passwords, connection strings). envctl does not store SSH keys (`ssh-agent` owns those), multiline PEMs, or file-shaped secrets.

## Install

### 1. Install the binary

**macOS with Homebrew (recommended):**

```sh
brew install rcverse/tap/envctl
```

Installing by this full name also tells Homebrew to trust the `envctl` formula from the `rcverse/tap` tap, and nothing else in that tap. Homebrew downloads the release's prebuilt binary for Apple silicon or Intel and checks it against the SHA-256 in the formula. The binary carries Go's ad-hoc signature and is not notarised by Apple; Homebrew does not quarantine formula installs, so macOS runs it without a Gatekeeper prompt.

**Linux (read-only archive consumption):** download the binary for your architecture and its checksums from the release, verify, and install:

```sh
curl -fLO https://github.com/rcverse/envctl/releases/download/v0.5.0/envctl_0.5.0_linux_amd64
curl -fLO https://github.com/rcverse/envctl/releases/download/v0.5.0/SHA256SUMS
sha256sum --ignore-missing -c SHA256SUMS
mkdir -p "$HOME/.local/bin"
install -m 0755 envctl_0.5.0_linux_amd64 "$HOME/.local/bin/envctl"
```

On ARM64, use `envctl_0.5.0_linux_arm64` instead.

Every release's `SHA256SUMS` can be reproduced byte for byte from its tag; [the release runbook](docs/release.md#reproduce-a-release) shows how.

**With Go 1.27 or later:** build the tagged release on your machine:

```sh
go install github.com/rcverse/envctl@v0.5.0
```

`go install` writes the binary to `$(go env GOPATH)/bin`; add that directory to `PATH` if it is not there already.

**From source:** choose a binary directory you control; the commands below use `$HOME/.local/bin`.

```sh
git clone https://github.com/rcverse/envctl.git
cd envctl
mkdir -p "$HOME/.local/bin"
go build -trimpath -o "$HOME/.local/bin/envctl" .
```

Add that directory to `PATH` for the current shell, and add the same line to `~/.zshrc` so future shells find `envctl`:

```sh
export PATH="$HOME/.local/bin:$PATH"
```

Whichever route you used, verify the binary:

```sh
envctl --version
envctl --help
envctl doctor
```

### 2. Choose how credentials reach your tools

You have two ways to deliver stored secrets to programs:

- **Per-command injection (narrowest exposure):** Skip shell startup export and run commands explicitly with `envctl run --only API_TOKEN -- ./my-command`. You can keep credentials hidden (`--hide`) and still inject them by exact name.
- **Interactive shell export (broader exposure):** To expose export-visible credentials in every new interactive shell, add this hook to `~/.zshrc`:

  ```sh
  eval "$(envctl export)"
  ```

  **Before adding this hook:** Hidden credentials never enter `export`, and this command belongs only in your own shell—never let an agent run it. Because every program and agent started from that shell inherits its environment, skip this hook if you run agents with unrestricted local execution there. See [Everyday use](docs/usage.md) and [the security guide](docs/security.md) before choosing this workflow.

### 3. Install the operator skill (optional)

If you work with a coding agent, install the bundled, version-matched operator skill so it follows the names-only rules and hands entry, `peek`, `export`, and archive commands back to your terminal.

Inspect the skill text and preview the installation plan first:

```sh
envctl skill --print
envctl skill --dry-run
```

By default, envctl writes a real copy at `~/.agents/skills/envctl` and a symlink at `~/.claude/skills/envctl`. After reviewing the plan, apply it:

```sh
envctl skill --yes
```

To install a single real copy for one tool instead, pass `--agent agents` or `--agent claude` to both the preview and install:

```sh
envctl skill --dry-run --agent agents
envctl skill --agent agents --yes
```

**From the repository with `npx skills`:** if you manage agent skills with the `skills` tool, add the operator skill from this repository instead:

```sh
npx skills add rcverse/envctl --skill envctl
```

The repository also holds a maintainer skill for releases; `--skill envctl` installs only the operator skill. The two routes differ in which copy you get. `envctl skill` installs the copy that matches your installed binary. `npx skills` installs the repository's current copy, and `npx skills update` keeps it current, so between releases it can be ahead of your binary. Use one route for each skill target.

**Replacement safeguard:** If a target already holds differing content, envctl refuses to overwrite it unless you run a fresh `envctl skill --dry-run` and pass explicit `--force`. If a target changes on disk between preview and installation, envctl stops rather than replacing under the stale plan.

## Everyday workflow at a glance

```sh
envctl set API_TOKEN
envctl list
envctl hide API_TOKEN
envctl run --only API_TOKEN -- ./my-command
envctl backup
```

- `set` (for you) and `ask` (when an agent requests entry or rotation) open a fresh terminal for masked, double-confirmed entry and block until Keychain storage is verified.
- `peek` displays only the first four and last four characters of values at least 12 characters long in a fresh terminal without returning the fragment to the caller.
- `hide` and `unhide` toggle whether a secret enters shell `export` and default `run` delivery without reading its value.
- `backup` writes an encrypted `.age` snapshot using a masked passphrase or age recipients.

## Where to go next

- **Using envctl daily:** [Everyday use](docs/usage.md) covers `set`, `ask`, `peek`, `list`, `hide`/`unhide`, `remove`, selective `export`, `run --only`, `doctor`, `manifest`, and the operator protocol.
- **Backups, migration, and Linux:** [Backup, recovery and Linux consumption](docs/recovery.md) covers encrypted `backup`, conflict-safe `restore`, importing zsh `envctl-backup v1` archives, and read-only `load` on Linux.
- **Diagnostics and exit codes:** [Troubleshooting](docs/troubleshooting.md) explains `envctl doctor` findings, terminal or Keychain errors, and exit codes.
- **Threat model:** [Security and threat model](docs/security.md) details every boundary, dangerous misunderstanding, and platform limit.
- **Maintainers:** [the release runbook](docs/release.md) documents clean-repository provenance, the release gates and the publication procedure; [the zsh cutover runbook](docs/cutover.md) covers replacing an existing zsh `envctl`.

## Update

Update through the route you installed with, then check that the binary and operator skill versions still match:

```sh
brew update
brew upgrade envctl
envctl --version
envctl skill --dry-run
```

On Linux, download and verify the new release's binary as in [Install](#1-install-the-binary). With Go, run `go install` again with the new tag. For a source checkout:

```sh
cd envctl
git pull --ff-only
go build -trimpath -o "$HOME/.local/bin/envctl" .
```

If you installed the operator skill, review the dry-run plan and reinstall it so the skill stays matched to the binary version. Existing Keychain credentials and `~/.config/envctl` state are preserved; updating does not migrate real credentials or replace another installed envctl product.

## Uninstall

Removing envctl does **not** delete credentials, local state, or encrypted backups. Decide separately whether to remove only the program or also delete stored secrets.

### Remove the program, hook, and skill

1. Remove the binary. With Homebrew:

   ```sh
   brew uninstall envctl
   ```

   For a downloaded or source-built binary, remove it from your `PATH` directory:

   ```sh
   rm "$HOME/.local/bin/envctl"
   ```

2. Remove any `PATH` export line and `eval "$(envctl export)"` hook you added to `~/.zshrc`.
3. Remove the operator-skill copy and Claude symlink:

   ```sh
   rm -rf "$HOME/.agents/skills/envctl"
   rm -f "$HOME/.claude/skills/envctl"
   ```

### Optional: delete stored credentials and state

If you also want to remove secrets from the login Keychain, **do so before deleting the binary**:

```sh
envctl list
envctl --no-interaction remove API_TOKEN --yes
```

Repeat for each credential you intend to delete. Delete `~/.config/envctl` yourself only if you also want to remove the remaining names, delivery policies, and backup coverage stamp. Encrypted `.age` archives and age identity files live wherever you saved them; retain or delete them separately.

## Development checks

```sh
go build ./...
go vet ./...
go test -count=1 ./...
go test -tags=acceptance -count=1 ./...
```

The acceptance suite uses synthetic values, a throwaway Keychain service, isolated state, and disposable homes. Never point development runs or `ENVCTL_DIR` / `ENVCTL_SERVICE` experiments at live credentials.

## Licence and security

envctl is licensed under the [MIT licence](LICENSE). Report suspected vulnerabilities privately through [GitHub's private vulnerability reporting](https://github.com/rcverse/envctl/security/advisories/new) as described in [the security policy](SECURITY.md); never include real credentials in a report.

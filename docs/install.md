# Install, update and remove envctl

On a Mac with [Homebrew](https://brew.sh), this is the whole installation. If you have used envctl before, run
`command -v envctl` first: it prints the path of the copy your shell already finds.

```sh
brew install rcverse/tap/envctl
```

Homebrew downloads the binary for your Mac, Apple silicon or Intel, and checks it against the checksum that the release publishes.
The binary is not notarised by Apple, and no signature says who made it. [What that means for trust](security.md#release-files) is in the security guide.
Then [check that it worked](#check-that-it-worked).

**Jump to:** [Without Homebrew](#install-without-homebrew) · [Go](#install-with-go) · [From source](#build-from-source) · [Linux](#install-on-linux) · [Check it worked](#check-that-it-worked) · [Update](#update) · [Uninstall](#uninstall)

## Install without Homebrew

These lines download the file for your Mac and the list of checksums from the release, and put envctl in `~/.local/bin` only if the two
match. They need nothing that macOS does not have, and they do not ask for your password.

```sh
(
  set -e
  case "$(uname -m)" in arm64) binary=envctl_0.9.0_darwin_arm64 ;; *) binary=envctl_0.9.0_darwin_amd64 ;; esac
  release=https://github.com/rcverse/envctl/releases/download/v0.9.0
  cd "$(mktemp -d)"
  curl -fLO "$release/$binary"
  curl -fLO "$release/SHA256SUMS"
  grep " $binary\$" SHA256SUMS | shasum -a 256 -c -
  mkdir -p "$HOME/.local/bin"
  install -m 0755 "$binary" "$HOME/.local/bin/envctl"
)
```

A line that ends in `OK` means that the file is the published one. Then make sure your terminal finds it: add this line to `~/.zshrc`, the
file zsh reads when a terminal starts, and open a new terminal. If the file has the line `eval "$(envctl export)"`, the new line goes above it.

```sh
export PATH="$HOME/.local/bin:$PATH"
```

Then [check that it worked](#check-that-it-worked).

## Install with Go

With Go 1.27 or later, build the tagged release:

```sh
go install github.com/rcverse/envctl@v0.9.0
```

The binary goes to `$(go env GOPATH)/bin`. Add that folder to your `PATH` (the list of folders
your shell searches for commands) if it is not there already.

## Build from source

This also needs Go 1.27 or later. The commands put the binary in `$HOME/.local/bin`.

```sh
git clone https://github.com/rcverse/envctl.git
cd envctl
mkdir -p "$HOME/.local/bin"
go build -trimpath -o "$HOME/.local/bin/envctl" .
```

Add that folder to your `PATH`. Run this in your current terminal, and put the same line in
`~/.zshrc` (the file zsh reads when a terminal starts) to keep it for later sessions. If you load
keys automatically, the line goes above `eval "$(envctl export)"`.

```sh
export PATH="$HOME/.local/bin:$PATH"
```

Check the build with `envctl --version` and `envctl --help`.

## Install on Linux

On Linux, envctl loads a backup and does nothing else. You save, change and back up keys on a Mac. A Linux server or container can
then [load the encrypted backup](recovery.md#load-keys-on-linux), and nothing goes back to your Mac.

These commands download the AMD64 binary and the
[release checksums](https://github.com/rcverse/envctl/releases/download/v0.9.0/SHA256SUMS), then
install the binary if it matches.

```sh
(
  set -e
  download_dir=$(mktemp -d)
  cd "$download_dir"
  release=https://github.com/rcverse/envctl/releases/download/v0.9.0
  binary=envctl_0.9.0_linux_amd64
  curl -fLO "$release/$binary"
  curl -fLO "$release/SHA256SUMS"
  checksum=$(awk -v binary="$binary" '$2 == binary { line = $0; count++ }
    END { if (count != 1) exit 1; print line }' SHA256SUMS)
  printf '%s\n' "$checksum" | sha256sum -c -
  mkdir -p "$HOME/.local/bin"
  install -m 0755 "$binary" "$HOME/.local/bin/envctl"
)
```

On ARM64, use `envctl_0.9.0_linux_arm64` instead. Make sure `$HOME/.local/bin` is on your `PATH`.

Every release's `SHA256SUMS` can be reproduced byte for byte from its tag.
[The release runbook](maintainers/release.md#reproduce-a-release) shows how.

## Check that it worked

On a Mac, run:

```sh
envctl --version
envctl doctor
```

This release prints `envctl 0.9.0`. `envctl doctor` says whether your shell finds envctl, and whether all is in order. With no keys yet,
you need neither a line in `~/.zshrc` nor a backup. If doctor finds a problem, see [doctor findings](troubleshooting.md#doctor-findings).

On Linux, run `envctl --version`.

Next, [save your first key](first-key.md#2-save-the-key), or [set up your coding agent](agent-setup.md).

## Update

Use the route you installed with. Updating keeps your saved keys and envctl's files in
`~/.config/envctl`.

### Homebrew

```sh
brew update
brew upgrade envctl
envctl --version
```

### Without Homebrew

Run [the same lines](#install-without-homebrew) again, with the new version in place of `0.9.0` in all three places.

### Go

Run `go install` again with the new release tag in place of `v0.9.0`.

### From source

```sh
cd envctl
git pull --ff-only
go build -trimpath -o "$HOME/.local/bin/envctl" .
```

### Linux

Repeat the [Linux download and checksum steps](#install-on-linux) for the new release.

### Then review the bundled skill

The skill is the page of instructions that teaches your agent to use envctl. An older copy describes older windows, so your agent may tell
you to press the wrong key. After each update, look at what a new copy would change:

```sh
envctl skill --dry-run
```

If envctl would replace your copy, and you have changed nothing in it yourself, run `envctl skill --force --yes`. If you installed it with
`--agent`, add the same option to both commands. If you installed the skill with `npx skills`, run `npx skills update` instead.

The [release notes](https://github.com/rcverse/envctl/releases) say what each version changed. If a script reads a key from the output of `envctl run`, add
[`--raw-output`](usage.md#when-a-program-prints-a-key), because envctl masks keys in output that does not go to a terminal.

## Uninstall

When you remove envctl, your keys stay in your Keychain, the encrypted store that macOS has for passwords. It does **not** delete your keys, envctl's own files or your backups. So first decide
whether you want to remove only the program, or your keys as well.

### Delete your keys first (optional)

Do this **before you remove the program**, while you can still use it. Look at the names, then remove each key that you do not want to keep, with its name in place of `NAME`.
envctl asks before it deletes a key from your Keychain.

```sh
envctl list
envctl remove NAME
```

`envctl doctor` also names keys that are in your Keychain and missing from envctl's list.

The folder `~/.config/envctl` has the names of your keys, your choice of Shell or Command for each, and envctl's record of your last backup. Delete it yourself if
you do not want those either. Backup files (`.age`) and identity files stay where you saved them.

### Remove the program

For Homebrew:

```sh
brew uninstall envctl
```

For a source build, or a file you installed directly on a Mac or on Linux:

```sh
rm "$HOME/.local/bin/envctl"
```

For a Go install:

```sh
rm "$(go env GOPATH)/bin/envctl"
```

### Remove the startup line and the skill

If you moved keys with `envctl migrate`, your startup files hold only notes in their place. Before you remove envctl, run
`envctl migrate --undo` if you want the lines back as plain text.

1. If `~/.zshrc` has the line `eval "$(envctl export)"`, remove it. Keep `PATH` entries
   that other tools use.
2. If you installed the bundled skill to its default places, check that these two paths contain
   only the skill copy and its link, then remove them.

   ```sh
   rm -rf "$HOME/.agents/skills/envctl"
   rm -f "$HOME/.claude/skills/envctl"
   ```

   If you installed with `--agent claude`, the second path is a folder, and `rm -f` does not remove it. Look at what is in it before you
   remove the folder.

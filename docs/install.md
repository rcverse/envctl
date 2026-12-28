# Install, update and remove envctl

On a Mac with [Homebrew](https://brew.sh), this is the whole installation. If you have used envctl before, run
`command -v envctl` first: it prints the path of the copy your shell already finds.

```sh
brew install rcverse/tap/envctl
```

Homebrew downloads the Apple silicon or Intel binary and checks its checksum. The binary carries
Go's ad-hoc signature and is not notarised by Apple ([what that means for trust](security.md)).
Then [check that it worked](#check-that-it-worked).

**Jump to:** [Go](#install-with-go) · [From source](#build-from-source) · [Linux](#install-on-linux) · [Check it worked](#check-that-it-worked) · [Update](#update) · [Uninstall](#uninstall)

## Install with Go

With Go 1.27 or later, build the tagged release:

```sh
go install github.com/rcverse/envctl@v0.8.0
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

Linux only loads backups and does not manage keys. You add, change and back up keys on a Mac;
a Linux server or container can then [load an encrypted backup](recovery.md), without writing
changes back.

These commands download the AMD64 binary and the
[release checksums](https://github.com/rcverse/envctl/releases/download/v0.8.0/SHA256SUMS), then
install the binary if it matches.

```sh
(
  set -e
  download_dir=$(mktemp -d)
  cd "$download_dir"
  release=https://github.com/rcverse/envctl/releases/download/v0.8.0
  binary=envctl_0.8.0_linux_amd64
  curl -fLO "$release/$binary"
  curl -fLO "$release/SHA256SUMS"
  checksum=$(awk -v binary="$binary" '$2 == binary { line = $0; count++ }
    END { if (count != 1) exit 1; print line }' SHA256SUMS)
  printf '%s\n' "$checksum" | sha256sum -c -
  mkdir -p "$HOME/.local/bin"
  install -m 0755 "$binary" "$HOME/.local/bin/envctl"
)
```

On ARM64, use `envctl_0.8.0_linux_arm64` instead. Make sure `$HOME/.local/bin` is on your `PATH`.

Every release's `SHA256SUMS` can be reproduced byte for byte from its tag.
[The release runbook](maintainers/release.md#reproduce-a-release) shows how.

## Check that it worked

On a Mac, run:

```sh
envctl --version
envctl doctor
```

For this release, expect `envctl 0.8.0`. `envctl doctor` tells you whether your shell can find
envctl and whether envctl's list of key names agrees with your login Keychain (macOS's encrypted
password store). A new installation with no keys needs neither a shell startup line nor a backup.
If it reports a problem, see [troubleshooting](troubleshooting.md). To see what to do next, run `envctl` on its own.

On Linux, run `envctl --version`.

To let your coding agent use envctl, continue with [agent setup](agent-setup.md). To add your
first key, see [everyday use](usage.md).

## Update

Use the route you installed with. Updating keeps your saved keys and envctl's files in
`~/.config/envctl`.

### Homebrew

```sh
brew update
brew upgrade envctl
envctl --version
```

### Go

Run `go install` again with the new release tag in place of `v0.8.0`.

### From source

```sh
cd envctl
git pull --ff-only
go build -trimpath -o "$HOME/.local/bin/envctl" .
```

### Linux

Repeat the [Linux download and checksum steps](#install-on-linux) for the new release.

### Then review the bundled skill

Do this every time you update. An older copy describes the older windows, so your agent may tell you to press the wrong key. In 0.8.0, a new key
starts on Command, you enter it once, and `envctl run` masks keys in output that does not go to a terminal. A script that reads a key from that output needs
[`--raw-output`](usage.md#when-a-program-prints-a-key).

The skill is the set of instructions your coding agent loads. If you installed the copy bundled
with envctl, preview what an update would change after upgrading:

```sh
envctl skill --dry-run
```

If it proposes replacing a copy you want to update, review the differences, then run
`envctl skill --force --yes`. For a copy installed with `npx skills`, run `npx skills update`
instead.

## Uninstall

Removing envctl does **not** delete credentials (your saved keys), its local files or your
encrypted backups. Decide whether to remove only the program, or your stored keys as well.

### Delete your keys first (optional)

Do this **before you delete the program**, while you can still use it. List the names, then remove
each key you want gone. This deletes it from your login Keychain.

```sh
envctl list
envctl --no-interaction remove API_TOKEN --yes
```

`--yes` deletes without asking, so check each name. `envctl doctor` also reports keys that are in
the Keychain but missing from the list.

Delete `~/.config/envctl` yourself only if you also want to remove the remaining key names, their
scopes and the record of what your last backup covered. Backup files (`.age`) and age identity
files stay wherever you saved them; keep or delete them separately.

### Remove the program

For Homebrew:

```sh
brew uninstall envctl
```

For a source build or the Linux download:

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

   With `--agent claude`, the Claude path is a folder, so `rm -f` does not remove it. Check what
   it holds before removing the folder.

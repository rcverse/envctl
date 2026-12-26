# Back up and move your keys

A backup is one encrypted `.age` file holding your keys and their scopes. envctl's help and its
plain output for scripts call it an "archive", and a key a "credential". Use it to protect your keys, move them to another Mac or load them
on Linux.

**Run `backup`, `restore` and `load` yourself.** Never have a coding agent run them, or read, copy or
send a backup file or an identity file (the private key file that can open one). If you practise these
steps, use made-up values.

## Move your keys to another Mac

Your keys are in this Mac's login Keychain, and that alone does not travel. Since macOS 26.4, a copied login Keychain file
may open on another Mac only together with a [protected system file](https://developer.apple.com/documentation/technotes/tn3137-on-mac-keychains),
so a backup of your home folder may not bring your keys back if this Mac is lost. An envctl backup
opens anywhere with its passphrase. Make one before you need it, and keep it somewhere other than this Mac.

### 1. Back up on this Mac

In your own terminal:

```sh
envctl backup --output "$HOME/Documents/envctl-recovery.age"
```

envctl asks for a passphrase twice, without showing it, and allows five minutes. Use a strong
generated passphrase from a password manager. You will see:

```text
  ✓ Saved an encrypted backup of all 4 keys.
    File:               ~/Documents/envctl-recovery.age
    Keychain service:   envctl
```

### 2. Preview on the other Mac

[Install envctl](install.md) there, copy the file across, and always preview first:

```sh
envctl restore ARCHIVE --dry-run
```

`ARCHIVE` is the path to your backup file. After the passphrase, the preview says how the backup
compares with this Mac, and what will happen to each key. It shows names and scopes, never a value.

```text
  • 4 keys in this backup. All 4 are new here.
    Keychain service: envctl

▤ What will happen
  DEPLOY_TOKEN     ◇ Command   will be added
  GITHUB_TOKEN     ◆ Shell     will be added
  OPENAI_API_KEY   ◆ Shell     will be added
  STRIPE_API_KEY   ◇ Command   will be added

  • This was a dry run. Nothing was changed.
```

### 3. Restore

```sh
envctl restore ARCHIVE
```

Check the plan, then answer `y`:

```text
  ? Restore these keys? [y/N] y

  ✓ Restored. 4 keys added.
```

envctl checks the whole file before it writes anything, verifies each write and counts what it
added, replaced and left. It names every key that failed. **If any key failed, the restore did not succeed.**
Run the preview again before you retry. Restore never deletes keys, or entries in envctl's list of
names, that are absent from the backup.

### 4. Set up the rest

The file holds keys and scopes only. If you want them on this Mac too, add the
[automatic loading line](usage.md#load-shell-keys-in-every-new-terminal) to `~/.zshrc`, and
[set up your agent](agent-setup.md) again.

## Choose what happens to conflicts

A conflict means this Mac and the backup differ. A preview with an unresolved conflict shows what
differs and stops. Nothing is written. Say what to do for each name, preview, then apply:

```sh
envctl restore ARCHIVE --dry-run --overwrite API_TOKEN
envctl restore ARCHIVE --dry-run --keep DATABASE_URL
envctl restore ARCHIVE --overwrite API_TOKEN --keep DATABASE_URL --yes
```

| Option | Effect |
| --- | --- |
| `--overwrite API_TOKEN` | Use the backup's copy of the listed names only (comma-separated) |
| `--overwrite` with no names | Use the backup's copy for **every** conflict. It cannot be combined with `--keep` |
| `--keep DATABASE_URL` | Keep what is on this Mac for the listed names |
| `--yes` | Apply without asking for confirmation |

If you run `restore` without `--dry-run` while conflicts remain, envctl shows how each one differs and asks
"Which do you want?" in your terminal. Keeping this Mac's key is the default. Then it shows what will happen to every key. Applying a plan always needs your confirmation or
`--yes`.

To restore without a passphrase prompt, pass `--identity PATH` (for a backup made with
`--recipient`, below). Without it, envctl asks for the passphrase once in a real terminal. With
`--no-interaction`, you need `--identity`, and also `--yes` unless it is a `--dry-run`.

## Choose what goes into a backup

```sh
envctl backup
envctl backup --only API_TOKEN,DATABASE_URL
```

`envctl backup` includes every saved key, including Command keys, as they are at one moment.
`--only` includes just the names you list. Without `--output`, the file is
`~/Documents/envctl-backup-YYYYMMDD-HHMMSS.age`. The file is written in one step with mode 0600
(only your account can read or write it). If you cancel, mistype the confirmation, enter nothing or
run out of time, the previous file and the backup record stay unchanged.

## Back up without a passphrase

You can encrypt to a **recipient**: an `age` public key, whose matching identity file opens the
backup. (`age` is the encryption format. envctl has it built in, so you need no `age` program.)

```sh
envctl backup --output "$HOME/Documents/envctl-recovery.age" --recipient "$AGE_RECIPIENT"
```

Repeat `--recipient` for several recipients. Use either classic (`age1...`) or post-quantum
(`age1pq1...`) recipients in one backup, not both. This works with `--no-interaction`, but that
does not make it safe for an agent to run.

## Check that your backup is current

```sh
envctl doctor
```

Each successful backup records its time and which names and scopes it covered. A successful restore
writes that record too, even where you kept this Mac's value over the one in the file. `doctor` warns when
that record is missing, unreadable, malformed or no longer matches your keys (including after an
`--only` backup that left some out). It names each key whose value envctl has saved or restored differently
since that backup, because the backup holds the older one. It also fails if your Keychain and envctl's list disagree, or the
list is damaged. It never repairs anything. Read the suggested remedy and its effect before you
restore or re-enter a key.

envctl notes when it replaces a value. The saved **values are not checked** against the backup, so it cannot see a change
made outside envctl, such as in Keychain Access, or one made by envctl before version 0.8.0. If you are unsure, make a new backup.
To be certain that a backup works, practise a restore.

Dry runs, stops on conflicts and partial failures leave the backup record unchanged.

<a id="load-on-linux-without-write-back"></a>

## Load keys on Linux

On Linux, envctl can read a backup but cannot manage keys. [Install the Linux binary](install.md#install-on-linux)
(verify it against the release's `SHA256SUMS`) or build from source. Loading needs no Keychain, no
envctl settings and no `age` program.

Use a backup made with `--recipient`, and its identity file:

```sh
envctl load --identity PATH ARCHIVE
eval "$(envctl load --identity PATH ARCHIVE)"
envctl load --identity PATH --only API_TOKEN ARCHIVE
```

The first prints `export` lines, sorted by name and safe to `eval`. The second sets them in your
current shell. The third selects one key.

- Only Shell keys are printed. If you name a Command key or an unknown name, envctl warns and skips it.
- The whole file is checked first. A damaged file, wrong identity or invalid record fails and prints nothing to stdout.
- There is no write-back: loading changes nothing on your Mac, in Keychain, in envctl's list or in the backup record.
- **The printed values are readable.** Your shell and the programs it starts can see them. Protect terminal logs and process environments.

For a passphrase backup, run `envctl load ARCHIVE` in a real terminal. On a headless Linux machine,
use the identity form.

Each release's Linux binaries pass a real Linux headless-load test before publication, and the
release notes list the checksums tested. Building a Linux binary on another system does not show
that it runs.

## Import an old zsh backup

`restore` accepts the current `envctl-backup v2` format and the older zsh `envctl-backup v1`.
Preview it the same way:

```sh
envctl restore ZSH_ARCHIVE --dry-run
```

A v1 backup has no scopes, so **every imported key gets Shell scope**. Review each name, and run
`envctl scope API_TOKEN command` where that is too broad. v2 backups keep both scopes, and every
new backup is v2.

Importing a file does not move the keys your zsh envctl currently uses, rename its repository or
replace your installed zsh envctl.

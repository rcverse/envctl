# Back up and move your keys

A backup is one encrypted file with your keys, and with your choice of Shell or Command for each. It protects your keys if you lose this Mac,
takes them to another Mac, and lets a Linux computer load the Shell keys.

**Run `envctl backup`, `envctl restore` and `envctl load` yourself.** Never let a coding agent run them, or read, copy or send a backup file or an
identity file, which is a private key file that can open one. To practise, use made-up keys.

| I want to | Go to |
|---|---|
| Protect my keys, or take them to a new Mac | [Move your keys to another Mac](#move-your-keys-to-another-mac) |
| Restore on a Mac that has some of the keys | [Choose what happens to keys that differ](#choose-what-happens-to-keys-that-differ) |
| Back up only some keys, or choose the place | [Choose what goes into a backup](#choose-what-goes-into-a-backup) |
| Back up on a schedule | [Back up without a passphrase](#back-up-without-a-passphrase) |
| Know whether my backup is up to date | [Check that your backup is current](#check-that-your-backup-is-current) |
| Use my keys on Linux | [Load keys on Linux](#load-keys-on-linux) |
| Bring in a backup from the old zsh envctl | [Import an old zsh backup](#import-an-old-zsh-backup) |

## Move your keys to another Mac

Your keys are in the login Keychain of this Mac, and a copy of that file may not open anywhere else. Since macOS 26.4 it can need a
[protected system file](https://developer.apple.com/documentation/technotes/tn3137-on-mac-keychains) from this Mac as well. So a backup of your home folder may not
bring your keys back. An envctl backup opens on any Mac with its passphrase. Make one before you need it, and keep it somewhere other than this Mac.

### 1. Back up on this Mac

In your own terminal:

```sh
envctl backup --output "$HOME/Documents/envctl-recovery.age"
```

envctl asks you to choose a passphrase, and to type it again. The passphrase locks the backup. **Nobody can open the backup without it, and envctl cannot
recover it,** so use a strong one from a password manager. If a file with that name is there already, the new backup replaces it. You do not see what you type, and you have five minutes. Then you see:

```text
  ✓ Saved an encrypted backup of all 4 keys.
    File:   ~/Documents/envctl-recovery.age
    Keep a copy of this file somewhere other than this Mac.
```

### 2. Preview on the other Mac

[Install envctl](install.md) there and copy the file across. Then look at what a restore would do. In place of `FILE`, put the path of your backup:

```sh
envctl restore FILE --dry-run
```

After the passphrase, envctl says how the backup compares with this Mac and what will happen to each key. It shows names, and never a value.

```text
  • 4 keys in this backup. All 4 are new here.

▤ What will happen
  DATABASE_URL     ◇ Command   will be added
  GITHUB_TOKEN     ◆ Shell     will be added
  OPENAI_API_KEY   ◇ Command   will be added
  SHOP_API_KEY     ◇ Command   will be added
  • This was only a preview. Nothing was changed.
```

### 3. Restore

```sh
envctl restore FILE
```

envctl shows the same list and asks. Answer `y`:

```text
  ? Restore these keys? [y/N] y
  ✓ Restored. 4 keys added.
```

envctl checks the whole file before it saves anything, and checks each key after it saves it. **If it says that it could not restore every key, the restore did not
work for the keys it names,** and one of those may still have changed. Look at the preview again before you retry. A restore never deletes a key that is not in the backup.

### 4. Set up the rest

The backup has your keys and nothing else. If you had envctl's [loading line](usage.md#load-shell-keys-in-every-new-terminal) in `~/.zshrc`, add it on this Mac too.
Then [set up your agent](agent-setup.md) again.

<a id="choose-what-happens-to-conflicts"></a>

## Choose what happens to keys that differ

A key can have another value in the backup than on this Mac, or another choice of Shell or Command. envctl then asks "Which do you want?" for each of those keys. Enter keeps
this Mac's. After that it shows what will happen to every key, and asks once more before it changes anything.

You can also choose on the command line. `NAME` stands for a key that you want from the backup, and `OTHER_NAME` for one that stays as it is on this Mac. Look at the preview first:

```sh
envctl restore FILE --dry-run --overwrite NAME --keep OTHER_NAME
envctl restore FILE --overwrite NAME --keep OTHER_NAME
```

| Option | What it does |
| --- | --- |
| `--overwrite NAME` | Takes the backup's copy of the keys you name. Put commas between several names |
| `--overwrite` without names | Takes the backup's copy of **every** key that differs. You cannot add `--keep` to it |
| `--keep OTHER_NAME` | Keeps the keys you name as they are on this Mac |
| `--yes` | Restores without the last question |

With `--dry-run`, envctl does not ask which copy to take. If you did not say which copy to take of a key that differs, it shows how each one differs, changes nothing and exits with 1.

With `--no-interaction`, you need `--identity PATH`, with the path of your identity file, for a backup made with [`--recipient`](#back-up-without-a-passphrase), and also `--yes` unless you use `--dry-run`.

## Choose what goes into a backup

```sh
envctl backup
envctl backup --only NAME,OTHER_NAME
```

`envctl backup` includes every key, Shell and Command, as they are at one moment. With `--only`, it includes the keys you name. Without `--output`, the file is
`~/Documents/envctl-backup-YYYYMMDD-HHMMSS.age`. Only your account can read or write it (mode 0600).

envctl writes the file in one step. If you cancel, type two different passphrases, type nothing or run out of time, an older file at that place stays as it was, and so
does envctl's record of your last backup.

## Back up without a passphrase

A backup on a schedule cannot ask you for a passphrase. You can lock it with a public key instead, called a **recipient**. The matching private key, in an
**identity file**, opens it. Both belong to `age`, the format that envctl encrypts with. envctl has it built in, and [the age program](https://github.com/FiloSottile/age) makes
the two keys.

```sh
envctl backup --output "$HOME/Documents/envctl-scheduled.age" --recipient "$AGE_RECIPIENT"
```

You can repeat `--recipient`. One backup can use classic recipients (`age1...`) or post-quantum ones (`age1pq1...`), but not both. This asks nothing, so it works with
`--no-interaction`. That does not make it safe for an agent to run.

To restore, add `--identity` with the path of the identity file. Keep that file private, and apart from the backup.

## Check that your backup is current

```sh
envctl doctor
```

After each backup, envctl notes the time, the names in it and who gets each key. A restore that worked updates that record too, even where you kept this Mac's value. Doctor then tells you when:

- your last backup has other names than you have now, or another choice of Shell or Command, also after a backup with `--only`;
- envctl has saved another value for a key since, because the backup has the older one;
- the record is missing or damaged. A new backup repairs that.

The **values are not checked** against the backup itself. So envctl cannot see a change made outside envctl, such as in Keychain Access, or one made by envctl
before version 0.8.0. If you are not sure, make a new backup. To be certain that a backup works, practise a restore. A preview, a cancelled restore or one that failed in part leaves the record as it was.

<a id="load-on-linux-without-write-back"></a>

## Load keys on Linux

On Linux, envctl can read a backup and nothing more. You save, change and back up keys on a Mac. [Install the Linux binary](install.md#install-on-linux), which checks it against the
release's `SHA256SUMS`, or build it from source. envctl needs no Keychain, no settings and no `age` program there.

Use a backup made with `--recipient`, and its identity file. `PATH` is the path of the identity file, and `FILE` that of the backup. This loads your Shell keys into the shell you are in:

```sh
eval "$(envctl load --identity PATH FILE)"
```

To load one key, name it:

```sh
eval "$(envctl load --identity PATH --only NAME FILE)"
```

- **Without `eval`, `envctl load --identity PATH FILE` prints your keys** as `export` lines, sorted by name. Do not run it on its own where an agent or a log can see it.
- **envctl loads only Shell keys.** With a backup of Command keys alone, it prints nothing and says nothing. On your Mac, run `envctl scope NAME shell` for each key that Linux needs, and make a new backup. If you name a Command key, or a name that is not in the backup, it leaves that out and says so.
- It checks the whole file first. With a damaged file or the wrong identity file, it prints no key.
- Loading has no write-back. It changes nothing on the Linux computer, on your Mac or in the backup.
- Your shell, and every program you start there, can then read the keys.

For a backup with a passphrase, run `eval "$(envctl load FILE)"` in a real terminal, and envctl asks for it. Where nobody sits at the screen, use an identity file.

Each release's Linux binaries load a test backup on real Linux before they are published, and the release notes list the checksums of the tested files.

## Import an old zsh backup

`envctl restore` reads the format it writes, `envctl-backup v2`, and the older one of the zsh envctl, `envctl-backup v1`. Preview it the same way:

```sh
envctl restore FILE --dry-run
```

An old backup does not say who gets each key, so **every key from it starts on Shell**. Look at each name, and run `envctl scope NAME command` where fewer programs should get it.
Each new backup is v2.

This brings in only the keys. It does not remove your zsh envctl, and does not change the keys that one uses.

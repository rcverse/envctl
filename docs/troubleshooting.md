# Troubleshooting

## Take a first look

```sh
envctl
envctl doctor
```

`envctl` on its own says what needs your attention and offers the next step. `envctl doctor` checks your keys, your installation, `~/.zshrc` and your backup, and
says what you can do about each thing it finds. Doctor only looks. It never repairs, changes or deletes anything, so it is safe to run. Both show the names of your keys, never a value.
Names can still tell others what you use, so look at the text before you share it.

**Jump to:** [My program can't find the key](#my-program-cant-find-the-key) · [Typing a key](#problems-while-you-type-a-key) · [Migrate](#migrate-problems) ·
[Scan](#scan-problems) · [Doctor findings](#doctor-findings) · [Backup, restore and load](#backup-restore-and-load-problems) ·
[Installation and skill](#installation-and-skill-problems) · [Exit codes](#exit-codes)

**How to find a message here.** The bold text is what envctl says in your own terminal, with `NAME` for a key and `FILE` for a file. In a command, `COMMAND` is the one that you usually start your program with. In a pipe, in a script or for an agent, envctl prints a
shorter message. It stands in brackets behind the first.

**`"lst" is not an envctl command.`** (`unknown command "lst"`): look at the spelling. If one command is close, envctl names it. It does not run it.

**Signs such as `]11;rgb:ffff/ffff/ffff` stand at your prompt.** Before its first page in colour, envctl asks your terminal for its background colour, and over a slow connection the answer
came too late. The signs do nothing, so delete them. To stop envctl from asking there, set `NO_COLOR=1` or `TERM=xterm`.

## My program can't find the key

Run `envctl list` and look at the key's name. Then look at where it stands:

- **It is under Command.** envctl gives it only to a program that you start with its name:
  `envctl run --only NAME -- COMMAND`.
- **It is under Shell, and you have just saved it.** A terminal that is already open does not have it. Open a new terminal, if `~/.zshrc` has envctl's loading line, or
  use the `envctl run` command above.
- **It is under Shell, and a new terminal does not have it.** `~/.zshrc` may not have [the loading line](usage.md#load-shell-keys-in-every-new-terminal). Add it only if you accept that
  every program and agent in a new terminal can then read your Shell keys.
- **It is there, but your program looks for another name.** [Give it the key under that name](usage.md#when-the-program-wants-another-name).

**`envctl left out NAME.`**: the program or the shell did not get that key. The reason follows:

- **`envctl has no key with that name.`** (`is not in the names index`): look at the spelling with `envctl list`, or save the key with `envctl set NAME`.
- **`Its key is missing from your Keychain.`** (`is indexed but missing from the Keychain`): envctl's list has the name, but the key itself is gone. Type it again with `envctl set NAME`.
- **`It is ◇ Command, and this command gives only ◆ Shell keys.`** (`is hidden`): use `envctl run --only NAME -- COMMAND`.

**A program does not get another variable that it needs.** envctl adds keys and leaves the rest of the environment as it is, so look at the terminal you started the program in. Do not print an
environment that has keys in it to find out.

**`The program printed NAME.`** (`note: masked NAME in the program's output`): the program printed that key, and its output did not go to a terminal, so you see `[NAME masked]` in the key's place.
If a file or another program needs the key itself, run the command again with [`--raw-output`](usage.md#when-a-program-prints-a-key). Think first about who can read the result.

**`envctl could not get ready to hide your keys in the program's output, so it did not start the program.`** (`cannot mask the program's output; it was not started`): your Mac did not let envctl start another
process, for example because too many are running. Try again. With `--raw-output`, the program runs and nothing is masked.

**`envctl could not write some of the program's output, so what you have is not complete.`** (`the program's output could not be written`): the reason follows, such as a full disk. Do not use the file or
the result. Repair the cause and run the program again.

**A program says that its output is not seekable.** It has to move back and forth in the file it writes, and it cannot while envctl passes its output on. Run it with `--raw-output`, and think about who can read the file.

<a id="entry-window-problems"></a>

## Problems while you type a key

`envctl set` asks in your own terminal. `envctl ask` and `envctl peek` open a new window.

**`envctl could not open a window for NAME.`** (`cannot open a terminal window to enter NAME`): the reason follows. See whether Terminal, or Ghostty if you have it, starts. If you set `ENVCTL_TERMINAL`, it has to be
`auto`, `ghostty` or `terminal`. To save a key without a window, run `envctl set NAME`.

**`This command opens a window for you, so it cannot run with --no-interaction.`** or **`You type the key yourself, so set cannot run with --no-interaction.`** (`requires interaction in a fresh terminal window`): run the
command again without `--no-interaction`.

**`set` opens a window and does not ask in your terminal.** It does that when plain output is on (`--no-tui`, `ENVCTL_TUI=never`, `CI` or `TERM=dumb`), when its output goes to a file or another program, when it runs
in the background, or when you pasted a long list of commands behind it.

**`First choose with the arrow keys and Enter. Then paste your key.`**: you pasted or typed before you chose who gets the key. envctl dropped what you typed and showed none of it. Choose, press Enter, and
paste again.

**`Nothing you type here is used. Type in the new window that envctl opened.`**: you typed or pasted in the terminal where you started envctl. envctl dropped it and showed none of it. Paste the key in the new window.

**envctl counts more or fewer characters than you expect.** The paste was cut short, or brought something extra. Press R to start again.

**`The paste had more than one line, and a key has only one.`**: copy only the key, and try again. Nothing was saved.

**`The key has a character that envctl cannot save, such as a tab or an accented letter.`** (`invalid value for NAME: use printable ASCII`): copy only the key, and try again. A key can have ordinary English letters, digits,
signs and spaces. Nothing was saved.

**`The value for NAME is too long.`** (`the value for NAME is too long to store`): your Mac's Keychain takes about 4,000 characters. Keep a longer secret, such as a certificate, in a file.

**`Cancelled. Nothing was saved.`** or **`Time ran out. Nothing was saved.`** (`entry cancelled for NAME`, `timed out waiting for entry of NAME`): you have five minutes to type a key. To try again, run the
command again.

**`Something stopped envctl. Nothing was saved.`** (`entry interrupted`), **`envctl could not finish asking for NAME, so nothing was saved.`** or **`The window for NAME did not finish, so nothing was saved.`** (`entry for NAME did not complete`): another
program ended envctl, or you closed the window too soon. Run the command again. Until envctl says that it saved the key, it is not saved.

**`NAME is already saved, so envctl changed nothing.`** (`NAME already exists; use envctl scope NAME`): you said who gets the key, and there is a key with that name. To replace its value, run
`envctl set NAME` without `--scope` or `--hide`. To change who gets it, run `envctl scope NAME command` or `envctl scope NAME shell`.

**`Another command removed NAME, or changed who gets it, while you typed.`** (`NAME was removed or its scope changed during entry`): nothing was saved. Look at `envctl list`, then try again.

**`NAME has fewer than 12 characters, so envctl shows none of it.`** (`NAME is too short to peek safely`): eight characters of so short a key would give too much away. `peek` has no other way to show it.

**After `kill -9` on envctl, your terminal behaves oddly.** envctl had no time to put the terminal's settings back. Open a new one. To repair this one, type `stty sane` and press Enter if you cannot see
what you type, and run `stty susp '^Z' dsusp '^Y'` if Ctrl-Z does nothing.

## Migrate problems

Until you answer `y` to the second question, `envctl migrate` changes none of your files. After that, a key it could not finish is still in its file, in your Keychain or in both, and the result
says which file still has it.

**`You choose the keys yourself here, so this command runs only in your own terminal window.`** (`migrate is a screen for you to use in your own terminal`): it does not run in a pipe, for an agent, or with `--no-tui` or
`--no-interaction`. If you turned pages off with `ENVCTL_TUI`, add `--tui`. `envctl scan` says the same for the same reasons.

**`NAME is still in FILE.`**: the reason follows on the same line. If a file changed while envctl was running, or the key changed in your Keychain, run `envctl migrate` again. If a startup file uses the
key itself, move that use below the loading line, or change the line by hand.

**`~/.zshrc can stop at line …`** or **`~/.zshrc does not end cleanly, so envctl can't add its loading line.`**: a loading line at the end might not run. A line such as `exec tmux`, or `return` after a condition, can end the
file early. Put `eval "$(envctl export)"` above that line yourself, then run `envctl migrate` again.

**A key that you know is there does not show.** It may be in a file that envctl does not follow, such as one whose path comes from another variable. Save the key with `envctl set NAME`, then delete the line
yourself.

**`Another line may set or unset it in a way envctl can't move:`**: your files name this key in one more place, and envctl can't tell which value counts. Decide which one you want, remove the rest by hand, then run
`envctl migrate` again.

**`Your startup files changed after this terminal opened.`**: this terminal still has the keys as your files set them before. Open a new terminal window and run `envctl migrate` there.

**`This terminal has a different value for it.`** or **`This terminal doesn't have it.`**: a file that envctl can't follow sets or removes the key, such as one loaded in a loop, or the file changed after this terminal
opened. First try a new terminal window. If it says the same, find that file, keep the line you want, and remove the other by hand.

**`Only a login terminal reads this file.`**: that is so for `~/.zprofile` and `~/.zlogin`. Start a login shell with `zsh -l`, and run `envctl migrate` in it.

**`NAME holds its value too in this terminal, and envctl can't see what sets NAME.`**: another variable is made from the key, in a place envctl can't see. If the line moved, that variable could lose the key. Leave the
line, or set that variable in `~/.zshrc` below the loading line.

**`You moved NAME, but this terminal does not have it.`** or **`You moved NAME, but this terminal has a different value.`**: something in your startup files ends them early or sets the key again. Put the line back with
`envctl migrate --undo`, or find that place and change it. If you replaced the key a moment ago, only a new terminal has the new value.

**`they may have been passed on by the program this shell runs in`**: tmux, an editor or another shell can hand on keys that it had before the move, so this terminal can't show that they load. Open a new window in your terminal app.

**`your zsh files are in another folder (ZDOTDIR), which migrate does not support`**: save those keys with `envctl set NAME`, and remove the lines by hand.

**A program that runs while your terminal starts stopped working.** It may use a key without naming it in your files, and envctl can't see that. Put the line back with `envctl migrate --undo`.

**A program can't find its key after the move.** First open a new terminal. If a script or an editor starts the program, it may not read `~/.zshrc`. Start it with `envctl run --only NAME -- COMMAND`, or put the line back with
`envctl migrate --undo`.

## Scan problems

`envctl scan` changes none of your files, so you can stop it and run it again at any time.

**A key that you know is there does not show.** Press A, because a key that only one project uses is hidden at first. If it still does not show, its file may have another name, such as `prod.env`, or its value may be
[one that envctl leaves out](move-keys.md#what-scan-leaves-out). Save it with `envctl set NAME`.

**`Some programs read this value differently from others, so envctl did not use it.`**: the value has a sign such as `$`, `\` or `;`. Some programs take that sign as it is, and others do not. Look at the line, and save the key
yourself with `envctl set NAME`. If envctl already has a key with that name, `set` replaces it, so choose another name.

**`It is not clear where the value on this line ends, often because a quote or bracket is still open.`**: some programs then take the lines below as part of the same value. If a quote or bracket is open, close it. If the value itself
has a quote in it, put quotes round the whole value. Then run `envctl scan` again.

**`2 different values have this name. Look at the projects to tell them apart, and save one.`**: your projects use one name for different keys. Save the other under a name of its own with `envctl set`, and
[give it to its program under the name it looks for](usage.md#when-the-program-wants-another-name).

**`NAME was not saved. Your files no longer hold that value.`**: the files changed while the list stood there. Run `envctl scan` again.

**`It is too long for your Keychain.`**: your Mac's Keychain takes about 4,000 characters. Keep a longer secret in a file.

**`envctl could not read the folder FILE.`**: your Mac may not let your terminal open it, as with Documents or Downloads. Allow it in System Settings, under Privacy & Security, or scan a folder inside it.

## Doctor findings

| In your terminal | In a script or for an agent | What it means, and what to do |
|---|---|---|
| `envctl knows the name NAME, but its key is missing from your Mac's Keychain.` | `indexed but missing from Keychain` | Type the key again with `envctl set NAME`, or [restore it from a backup](recovery.md). If you no longer need it, run `envctl remove NAME`. |
| `Your Keychain has a key named NAME, but envctl does not use it, because the name is missing from its list.` | `Keychain items not in the index` | To use it, type the key again with `envctl set NAME`. To delete it, run `envctl remove NAME`. |
| `envctl's list of your keys' names is damaged, so envctl cannot use it.` | `names index is malformed` | Run `envctl list` to see which line is wrong. The list is the file `names` in `~/.config/envctl`. Correct that line, and do not delete it: the first line is `envctl-index v1`, and each other line is a key's name, a space, and `export` for Shell or `hidden` for Command. Delete a line only if envctl says that it repeats a name. Then run `envctl doctor` again. Until then, doctor cannot check your names or your backup. |
| `envctl could not open your Keychain.` | `Keychain is inaccessible` | Unlock the login keychain in the Keychain Access app, then try again. If it is unlocked, the program you run envctl in may not be allowed to use it. If you set `ENVCTL_SERVICE`, look at that too. |
| `Your shell cannot find a command named envctl, so new terminals and your programs cannot use it.` | `envctl on PATH is missing` | [Install envctl](install.md) in a folder that your shell searches. |
| `Your shell finds another copy of envctl, which is not version … or does not work.` | `envctl on PATH does not match this binary` | Run `command -v envctl` to see where that one is, and update or remove it. |
| `envctl did not find its loading line in ~/.zshrc.` | `shell export hook is missing` | New terminals do not load your Shell keys. Add [the loading line](usage.md#load-shell-keys-in-every-new-terminal) if you want that, or leave it out and use `envctl run --only NAME`. |
| `envctl has no record of a backup of your keys.` | `no backup stamp` | Run `envctl backup`. |
| `envctl cannot read its record of your last backup, so it cannot tell whether that backup is up to date.` | `backup stamp is unreadable or malformed` | Run `envctl backup`, which writes a new record. |
| `Your last backup does not match the keys you have now.` | `backup does not cover the current name-and-policy set` | It lacks a key you have now, has one you removed, or has another choice of Shell or Command for one. Run `envctl backup`. |
| `Your last backup has an older value for NAME.` | `backup holds an older value for NAME` | envctl saved another value for that key since. Run `envctl backup`. |

The findings about your backup can also show after another command. In a script they are a line that starts with `note:`. Doctor compares names, who gets each key, and which values envctl has replaced since. The
**values are not checked** against the backup itself, so a change made outside envctl does not show.

**`Another envctl command may still be running, so this one stopped.`** (`index lock unavailable`): another envctl command is changing your keys, or a restore is waiting for your answer. Finish or cancel it, then try again.

**`envctl could not save NAME.`** (`read-back failed`, `read-back mismatch` or `index update failed`): the rest of the message says whether your Keychain has its old value again. If envctl could not undo its change, run `envctl doctor`.

## Backup, restore and load problems

The steps are in [Back up and move your keys](recovery.md). In plain messages, a backup is an "archive".

**`You have no keys to back up.`** (`cannot back up an empty names index`): save a key first.

**`The two passphrases were not the same.`**, **`You typed no passphrase.`**, **`Cancelled.`** or **`Time ran out.`**: envctl made no backup, or restored nothing, and an older backup is as it was. Try again. Never put a passphrase in a command, a chat or
a log.

**`envctl cannot ask for the passphrase here. Run this command in your own terminal window.`** (`requires a real terminal for passphrase entry`): that is what to do. An agent or a script cannot type it for you.

**`The backup did not open.`** (`cannot decrypt archive`): the passphrase or the identity file may be the wrong one, or the file is damaged. Try another copy of the file if you have one.

**`Nothing was restored, because this Mac and the backup differ on these keys:`** (`unresolved restore conflicts`): [choose for each key](recovery.md#choose-what-happens-to-keys-that-differ) with `--keep NAME` or `--overwrite NAME`. A restore
never deletes a key that is not in the backup.

**`envctl could not restore every key.`**: the result names each one that failed, and that key may still have changed. Repair the cause and look at a new preview before you try again.

**`The backup is saved at FILE, but envctl could not make a note of it.`** or **`Your keys are restored, but envctl could not make a note of it.`** (`coverage stamp could not be written`): the work is done, but doctor does not know about it and may still
tell you to make a backup.

**`envctl load` prints nothing, and no message.** Every key in the backup is a Command key, and `load` gives only Shell keys. On your Mac, run `envctl scope NAME shell` for each key that Linux needs, and make a new backup. If the file is
damaged, or the passphrase or identity file is the wrong one, envctl says so. If it says that it left a key out, that key is not in the backup, or you chose Command for it.

## Installation and skill problems

**`Something else is already at FILE, so envctl installed nothing.`** (`skill installation would replace FILE`): there is another copy of the skill, or something of yours. Run `envctl skill --dry-run` to see it. Add `--force` only if you
want envctl to replace it.

**`Something changed at FILE after envctl showed its plan, so envctl left it alone.`** (`skill target changed since the installation plan`): run `envctl skill --dry-run` again, and look at what is there before you use `--force`.

**`With --no-interaction envctl asks nothing. If you want to install the skill, add --yes.`** (`skill installation requires --yes with --no-interaction`): look at the preview first.

**`envctl could not install the skill at FILE.`** (`cannot install skill target FILE`): check that your account can write there. If envctl could not put back what was there before (`rollback failed`), the message says where
that is safe.

**`envctl could not delete its working folder, FILE. You can delete it.`** (`cleanup failed`): the message also says whether the skill was installed. Delete that folder yourself, then run `envctl skill --dry-run` to
see what is there.

To check or reinstall envctl itself, see [Install, update and remove](install.md).

## Exit codes

| Code | What it means |
|---|---|
| 0 | It worked. A preview, and a doctor with only warnings, give 0 too. |
| 1 | Something in the command was wrong, you said no, cancelled or ran out of time, envctl refused to replace something, a restore needs your choice, or doctor found something that needs repair. |
| 2 | Your Mac, your Keychain or a file did not do what envctl asked. |
| 3 | Kept for when a person has to do something. No command gives it yet. |
| 130 | You cancelled `envctl set` in your own terminal, or Ctrl-C ended envctl or your program. At some questions, Ctrl-C counts as a no and gives 1. |

Once `envctl run` has started your program, you get the program's own code, or 128 plus the signal's number if a signal ended it. With any code other than 0, do not count on the change.

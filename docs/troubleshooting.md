# Troubleshooting

## Take a first look

```sh
envctl
envctl doctor
envctl list
envctl --version
```

`envctl` on its own shows what needs attention and offers the next step. `envctl doctor` checks your keys, installation, shell setup and backup coverage. It never repairs
anything, takes over a stray Keychain item's value or deletes anything, so it is safe to run. Read
each finding and its remedy before you act. These commands show key names, never values. Names
can still reveal what you use, so check the output before you share it.

**Jump to:** [My program can't find the key](#my-program-cant-find-the-key) ·
[Typing a key](#problems-while-you-type-a-key) · [Migrate](#migrate-problems) · [Scan](#scan-problems) · [Doctor findings](#doctor-findings) ·
[Backup, restore and load](#backup-restore-and-load-problems) ·
[Installation and skill](#installation-and-skill-problems) · [Exit codes](#exit-codes)

In your own terminal envctl answers in whole sentences. In a pipe, a script or an agent's session it prints a
shorter message, given here in brackets.

**`"lst" is not an envctl command.`** (`unknown command "lst"`): check the spelling. When one command is close, envctl
names it and does not run it.

**Characters such as `]11;rgb:ffff/ffff/ffff` appear at your prompt:** before its first coloured page, envctl asks the terminal for its
background colour, and a slow connection answered after more than a second. They do nothing; delete them. Set `NO_COLOR=1` or
`TERM=xterm` there to stop envctl from asking.

## My program can't find the key

Check the key's name and **Scope** with `envctl list`.

- **The key is under Command.** New terminals do not get it. Name it when you run the program:
  `envctl run --only API_TOKEN -- ./my-command`.
- **The key is under Shell, but you just saved it.** Saving leaves open terminals unchanged. Open a
  fresh terminal if you have set up automatic loading, or use the `envctl run` command above.
- **A fresh terminal does not have your Shell keys.** Add `eval "$(envctl export)"` to `~/.zshrc`
  (the file zsh reads when a terminal starts) only if you accept that programs and agents in that
  terminal can read them. See [everyday use](usage.md).

**`Skipped NAME. It is not in envctl's list.`** (`NAME is not in the names index; skipping`) or
**`Skipped NAME. It is in envctl's list, but not in your Keychain.`** (`NAME is indexed but missing from
the Keychain; skipping`): the key was not passed on. envctl's list holds key names and scopes. Check `envctl list` and
`envctl doctor`. If the Keychain cannot be read at all, envctl stops before it prints exports or
starts your program.

**A program did not receive a variable it should have inherited:** envctl adds keys and leaves the
rest of the environment as it is, so look at the terminal that started the program. Never print an
environment that holds keys in order to debug it.

**The output says `[NAME masked]`** (`note: masked NAME in the program's output`): the program printed that key, and its
output was not going to a terminal. envctl put the name there instead. If a file or another program needs the real value,
run the command again with [`--raw-output`](usage.md#when-a-program-prints-a-key), and mind who can read the result.

**`The program was not started, because envctl could not get ready to mask its output.`** (`cannot mask the program's
output; it was not started`): your Mac refused to start another process, for example because too many are running. Try
again. `--raw-output` runs the program without masking.

**`Some of the program's output could not be written.`** (`the program's output could not be written`): the reason follows, such as a full disk. Do not
trust the file or result you have. Fix the cause and run the program again.

**A program says that its output is not seekable:** it needs to move about in the file it writes, and envctl stands between them. Run it with `--raw-output`,
and mind who can read the file.

## Problems while you type a key

`set` asks in your own terminal. `ask` and `peek` open a separate one, the entry window, and wait for it, so you
do not need your own polling.

**`No window opened for NAME`** (`cannot open a terminal window to enter NAME`), or no fresh terminal appears: check that Ghostty
or Terminal.app works. `ENVCTL_TERMINAL` must be `auto`, `ghostty` or `terminal`.

**`This opens a window for you, so it cannot run with --no-interaction.`**, or for `set` **`You type the key yourself, so set cannot run with
--no-interaction.`** (`set requires interaction in a fresh terminal window`; also `ask` and `peek`): remove
`--no-interaction`.

**`set` opens a window and does not ask in your terminal:** plain output is on (`--no-tui`, `ENVCTL_TUI=never`, `CI` or `TERM=dumb`), its output goes to a file or
another program, it runs in the background, or a long list of commands was pasted behind it.

**`Something stopped envctl. Nothing was saved.`**: another program ended envctl while it asked. Run `envctl set NAME` again.

**envctl says that it could not finish asking for a key:** the questions ended early, and nothing was saved. Try again.

**`First choose with the arrow keys and Enter. Then paste your key.`**: you pasted or typed at the scope menu. envctl
dropped it and showed none of it. Choose, press Enter, and paste again.

**`What you type here goes nowhere. Use the new window.`**: you typed or pasted in the terminal where you started
envctl. envctl dropped it and showed none of it. Paste it in the new window.

**Ctrl-Z does nothing after envctl was force-stopped:** `kill -9` gives envctl no time to put the terminal's settings back.
Open a new window, or run `stty susp '^Z' dsusp '^Y'` in this one. If typing stays hidden after a forced stop of `set`, type `stty sane` and press Enter.

**The number of characters is not what you expect:** the paste was cut short, or it brought something extra. Press R to
start again.

**`The paste had more than one line.`**: a key is a single line. Copy the key alone. Nothing was saved.

**`Cancelled.`** or **`Time ran out.`** (the limit is five minutes), each
followed by **`Nothing was saved.`** (`entry cancelled`, `timed out waiting for entry`): run `envctl set NAME` or
`envctl ask NAME` again if you want another try.

**`The value for NAME is too long.`** (`the value for NAME is too long to store`): macOS's Keychain tool takes about 4,000 characters. Keep a longer secret, such as a
certificate, in a file.

**`The value had a character envctl does not take`** (`invalid value for NAME: use printable ASCII`): a
value is a single line of letters, digits and the signs on an English keyboard. Nothing was saved.

**`The window for NAME did not finish.`** (`entry for NAME did not complete`), or the window closed and you got no `NAME set` or
`NAME rotated` confirmation: do not treat the key as saved. Try again.

**`NAME is already saved.`** (`NAME already exists; use envctl scope NAME ...`): you gave a scope for a saved key. To replace
the value, run `envctl set NAME` with no `--scope` or `--hide`. To change only the scope, run
`envctl scope NAME command` or `envctl scope NAME shell`.

**`NAME was removed or changed scope while you typed.`** (`NAME was removed or its scope changed during
entry; try again`): something else changed the key
while you typed. Check `envctl list` first.

**`NAME is too short to show any of it safely.`** (`NAME is too short to peek safely`): values shorter than 12 characters show no fragment, and
envctl has no way to display a full value. A `peek` that was cancelled, timed out, failed to open
or did not complete has not identified the key.

## Migrate problems

Until you answer `y` to the second question, `envctl migrate` changes none of your files. After that, a key it could not
finish is still in its file, in your Keychain, or in both, and the result says which file still has it.

**`This is a screen for you to use in your own terminal.`** (`migrate is a screen for you to use in your own
terminal`): it does not run in a pipe, in an agent's session, or with
`--no-tui` or `--no-interaction`. If you turned structured output off with `ENVCTL_TUI`, add `--tui`.

**`NAME is still in ~/.zshrc ...`**: the reason follows on the same line. A file that changed while envctl was running, or
a value that changed in the Keychain, needs only another `envctl migrate`. For a line your startup files use themselves,
move that use below the loading line, or change the line by hand.

**`~/.zshrc can stop at line ...`** or **`does not end cleanly`**: envctl can't tell that a loading line at the end would
run. A line such as `exec tmux`, or `return` behind a condition, can end the file early. Add `eval "$(envctl export)"`
above that line yourself, then run `envctl migrate` again.

**A key you know is there is not listed:** it may be in a file loaded in a way envctl does not follow, such as a path built
from another variable. Save it with `envctl set NAME`, then delete the line yourself.

**`Another line may set or unset it`**: your files name this key in another place, and envctl can't tell which value wins.
Decide which one you want, remove the rest by hand, then run `envctl migrate` again.

**`Your startup files changed after this terminal opened`**: this terminal still has the keys your files used to set, so it
shows nothing about the files as they are now. Open a new terminal window and run `envctl migrate` there.

**`This terminal has a different value for it`** or **`doesn't have it`**: a file envctl can't follow sets or removes the key,
such as one loaded in a loop, or that file changed after the terminal opened. Try a new terminal window first. If it says
the same, find the file, keep the line you want, and remove the other by hand.

**`Only a login terminal reads this file`**: `~/.zprofile` and `~/.zlogin` load only in a login shell. Start one with
`zsh -l`, and run `envctl migrate` in it.

**`NAME holds its value too in this terminal`**: another variable is built from the key, in a place envctl can't see. If the
line moved, that variable could lose the key. Leave it, or set that variable in `~/.zshrc` below the loading line.

**`NAME was moved, but this terminal doesn't have it`** or **`has a different value`**: something in your startup files ends
early or sets the key again. Put the line back with `envctl migrate --undo`, or find that place and change it. If you have
just saved a new value with `envctl set`, only a new terminal has it.

**`may have been passed on by the program this shell runs in`**: tmux, an editor or another shell can hand over keys it had
before the move, so this terminal can't show that they load. Open a new window in your terminal app.

**A program that runs while your terminal starts** may use a key without naming it in your files. envctl can't see that,
before the move or after it. If something your terminal does at the start stops working, put the line back with
`envctl migrate --undo`.

**`ZDOTDIR`**: your zsh files are in another folder, which `migrate` does not support. Move the keys by hand.

**A program stopped finding its key after the move:** open a new terminal first. If it runs from a script or an editor, it
may not read `~/.zshrc`. Start it with `envctl run --only NAME -- COMMAND`, or put the line back with
`envctl migrate --undo`.

## Scan problems

`envctl scan` changes none of your files, so you can stop it and run it again at any time.

**A key you know is there is not listed:** press A, because a key that only one project uses starts hidden. If it is still missing, its file may have another
name, such as `prod.env`, or its value may be [one that envctl leaves out](usage.md#keys-in-a-projects-env-file). Save it with `envctl set NAME`.

**`Some programs read this value differently from others`**: the value has a character such as `$`, `\` or `;` that some programs take literally and others do not. Look at the
line yourself, and save the key with `envctl set NAME`. If envctl already has a key with that name, `set` replaces it, so choose another name.

**`It is not clear where the value on this line ends`**: a quote or bracket may be open, and some programs then take the lines after it for part of the same value. If one is open, close the quote, or put quotes
round a value that has one in it, and run `envctl scan` again.

**`2 different values have this name`**: your projects use one name for different keys. envctl can save one under that name. Save the other under a name of its own
with `envctl set`, and give it to its program with [`run --only API_KEY=SHOP_API_KEY`](usage.md#give-a-key-to-one-program).

**`NAME was not saved. Your files no longer hold that value.`**: the files changed while the list stood there. Run `envctl scan` again.

**`It is too long for your Keychain.`**: macOS's Keychain tool takes about 4,000 characters. Keep a longer secret in a file.

**A folder cannot be read:** macOS may be asking whether your terminal may open it, as for Documents or Downloads. Allow it, or scan a folder inside it.

## Doctor findings

| What doctor says | What it means | What to do |
|---|---|---|
| `NAME is in envctl's list, but not in your Keychain.` (`indexed but missing from Keychain`) | The name is in envctl's list, but its value is gone. | Run `envctl set NAME` to enter it again, or restore it from a backup you have reviewed. Removing the name does not recover the value. |
| `NAME is in your Keychain, but not in envctl's list.` (`Keychain items not in the index`) | A value is in the Keychain, but envctl's list lacks its name. | Run `envctl set NAME` to replace the value and list it. If you mean to delete it, run `envctl remove NAME`. |
| `The file with envctl's list is damaged.` (`names index is malformed`) | envctl's list of names cannot be read. | Restore or rebuild it by hand. Until then, doctor cannot work out missing names or scopes, or check backup coverage. |
| `Your Keychain could not be opened.` (`Keychain is inaccessible`) | The login Keychain (macOS's encrypted password store) is locked or refused access. | Unlock it and check access. `ENVCTL_SERVICE` selects which Keychain entries envctl uses; do not point experiments at real keys. |
| `Your shell cannot find envctl.` or `The envctl your shell finds did not say it is version …` (`on PATH is missing`, `does not match this binary`) | Your shell finds no envctl, or a different version. | Check `command -v envctl`, `envctl --version` and your `PATH`, then see [installation](install.md). |
| `New terminals do not load your Shell keys.` (`shell export hook is missing`) | The automatic loading line is not in `~/.zshrc`. | Optional. See [My program can't find the key](#my-program-cant-find-the-key). You can leave it out if you use `envctl run --only`. With no Shell keys, no line is needed. |
| `No backup is recorded for your keys.` or `The record of your last backup could not be read.` (`no backup stamp`, `backup stamp is unreadable or malformed`) | envctl has no usable record of a backup. | Run `envctl backup`, which also writes a damaged record anew. |
| `Your last backup no longer matches your keys.` (`backup does not cover the current name-and-policy set`) | Key names or scopes changed since the recorded backup. | Run `envctl backup`. |
| `Your last backup has an older value for NAME.` (`backup holds an older value for NAME`) | envctl saved another value for that key after the backup. | Run `envctl backup`. |

The same backup warning can follow a change you make. In plain output it is a `note:` line. Coverage compares names
and scopes, and knows which values envctl has replaced since. The **values are not checked** against the backup itself, so a
change made outside envctl does not show.

**`The file that guards envctl's list is busy or cannot be opened.`** (`index lock unavailable`): another envctl command is changing the list, or a restore is waiting
for your confirmation. Let it finish or cancel it, then retry. The lock holds no key value.

**`NAME could not be saved.`** (`read-back failed`, `read-back mismatch` or `index update failed`): read the
rest of the message. It says whether your Keychain is as it was. If it says your Keychain and envctl's list
may differ, run `envctl doctor`.

## Backup, restore and load problems

A backup is one encrypted `.age` file. envctl's help and plain output call it an "archive", and a key a "credential". The steps are
in [back up and move your keys](recovery.md).

**`There are no keys to back up.`** (`cannot back up an empty names index`): save a key first.

**A passphrase prompt fails** (cancelled, mismatched, empty or timed out): no backup is made or
replaced, and nothing changes. Never put a passphrase in a command argument, chat or log.
**`You type the passphrase in a terminal window, and this is not one.`** (`requires a real terminal for
passphrase entry`): run the command in your own terminal.

**`The backup did not open.`** (`cannot decrypt archive`): check the passphrase or identity file, and whether the file is
damaged.

**`Say which to keep for these`** (`unresolved restore conflicts`): nothing was restored. Review the whole plan from `envctl restore ARCHIVE --dry-run`, then choose
`--overwrite` or `--keep` for the names listed. Restore never deletes keys that are absent from the
backup.

**A restore reports failed items:** it did not fully succeed, and a key marked as failed may
already have changed. The result names each one. Fix the cause and run a new dry run before you
retry.

**`could not note what it covers`** or **`could not note that this backup matches them`** (`coverage
stamp could not be written`) after a backup or restore: the backup was saved, or the keys were restored, but doctor will not count this run.

**`envctl load` prints nothing:** a damaged file, wrong passphrase or identity, or invalid record
produces empty output. A warning that a name is skipped means it is missing from the backup or has
**Command** scope; Command keys are never printed.

Loading on Linux only reads the backup. It changes nothing on your Mac.

## Installation and skill problems

**`The skill would replace what is already at ...`** (`skill installation would replace ...`): a file at that path differs from the bundled skill. Run
`envctl skill --dry-run` and review it. Use `--force` only if you want it replaced.

**`skill target changed since the installation plan`**: something changed after the preview. Run
`envctl skill --dry-run` again. Content that envctl did not write needs `--force` after you review
it; approval of an earlier preview does not cover replacing it.

**`skill installation requires --yes with --no-interaction`**: add `--yes` once you have reviewed
the preview.

**`cannot install skill target`**, **`rollback failed`** or **`cleanup failed`**: read the paths in
the message. After a failed rollback, your previous copy is kept in a private temporary folder
that the message names. A cleanup failure does not count as a successful installation.

To reinstall or check the program itself, see [installation](install.md).

## Exit codes

| Code | Meaning |
|---|---|
| 0 | Success, including a completed dry run or a doctor run with no failures (warnings allowed). |
| 1 | Usage or validation error, cancellation, timeout, refused replacement, unresolved restore conflict or a failed doctor check. |
| 2 | System, Keychain, installation or unexpected file failure. |
| 3 | Reserved for "human action required". No command returns it. |
| 130 | You cancelled `set` in your own terminal, or pressed Ctrl-C while envctl or your program ran. |

Once `envctl run` has started your program, you get the program's own exit status instead; a
program ended by a signal returns 128 plus the signal number. Never treat a non-zero status as a
successful change or installation.

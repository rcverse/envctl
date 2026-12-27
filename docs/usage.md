# Everyday use

| I want to | Go to |
|---|---|
| See what to do next | [Start with envctl on its own](#start-with-envctl-on-its-own) |
| Save a key | [Add a key](#add-a-key) |
| Decide who gets it | [Choose Shell or Command](#choose-shell-or-command) |
| Run a program with a key | [Give a key to one program](#give-a-key-to-one-program) |
| Have keys ready in each terminal | [Load Shell keys in every new terminal](#load-shell-keys-in-every-new-terminal) |
| Find a key's name and scope, or check health | [See what is saved](#see-what-is-saved) |
| Check which value is saved | [Check which key you saved](#check-which-key-you-saved) |
| Change a saved key | [Replace a key](#replace-a-key) or [change its scope](#change-a-keys-scope) |
| Delete a key | [Remove a key](#remove-a-key) |
| Move keys out of files | [Move a key out of .env or ~/.zshrc](#move-a-key-out-of-env-or-zshrc) |
| Find the keys I pasted into projects | [Keys in your projects' .env files](#keys-in-a-projects-env-file) |
| Practise safely | [Try it with a made-up key](#try-it-with-a-made-up-key) |
| Know what fits | [What you can store](#what-you-can-store) |
| Script envctl or change its setup | [Scripts and special setups](#use-envctl-in-scripts-and-special-setups) |

A program that asks for `API_TOKEN` expects an environment variable (a named value the program
receives when it starts) with that name. Save the value once in your login Keychain, macOS's own
encrypted password store, then decide which programs receive it. In the commands below, replace
`API_TOKEN` with the name your program expects and `./my-command` with a program you trust.

To have a coding agent do this with you, see [agent setup](agent-setup.md). `envctl skill --print`
shows the skill (instructions an agent can load) built into your copy of envctl.

## Start with envctl on its own

```sh
envctl
```

In your own terminal this shows how many keys you have, what needs your attention and what to do next. It
finds what [`envctl doctor`](#see-what-is-saved) finds, such as a backup that is out of date, and puts the repair first.
Choose a step with ↑↓ and press Enter, or press Q to leave. The command stands beside each step, so you can type
it yourself next time. Nothing changes until you choose a step, and each step asks what its command always asks.

In a pipe or a script, `envctl` prints the first help page. `envctl --help` shows it anywhere, `envctl help set` explains
one command, and `envctl help all` lists every option, setting and exit code.

## Add a key

In your own terminal, run:

```sh
envctl set API_TOKEN
```

envctl asks for the key right there:

1. Under **Who gets it**, **Command** starts selected. Press ↑ to move the `>` to
   **Shell** if you want that, then press Enter. If you paste the key here by mistake, envctl drops
   it and asks you to choose first.
2. Paste or type the key at **Value** and press Enter. You see one dot per character. Backspace
   erases. A line break at the end of a paste does no harm.
3. envctl says how many characters it has, so you can tell whether a paste was cut short. Press
   Enter to save, or R to start again. `Saved API_TOKEN.` means that the key is in your Keychain.

![Command starts selected. Pressing Enter moves on to the key, shown as dots. envctl says it has 23 characters, and Enter saves it.](images/entry.gif)

Wait for the questions before you paste the key. What reaches the terminal before envctl has started counts as your next command, so it shows and runs
afterwards. That is right for commands you pasted together with this one: they run after the key is saved, unless you cancel. On a slow connection a
command can arrive after the questions have begun, and shows as dots. If envctl counts characters that you did not enter, press Ctrl-C. Ctrl-Z does nothing
while envctl asks. After `Saved API_TOKEN.`, wait for your prompt before you type: until then envctl still drops what arrives, in case it is the end of a paste.

You have five minutes for the whole entry. Ctrl-C cancels. If you cancel or run out of time, nothing is saved.
To check which key you saved, use [`envctl peek`](#check-which-key-you-saved).

To skip the scope menu for a new key, pass the scope:

```sh
envctl set API_TOKEN --scope command
envctl set API_TOKEN --scope shell
```

A coding agent runs `envctl ask API_TOKEN`, which asks the same questions in a separate terminal window, the entry window, and waits. It uses Ghostty
if available and otherwise Terminal.app. The agent never sees that window. Run `ask` yourself if you want the window. While it is open, the terminal
you started from hides and drops what you type or paste there, and says so once. Ctrl-C there stops envctl.

`set` opens that window too when it cannot ask in place: with `--no-tui`, in a pipe, as a background job, or with more than about 1,000 characters of
commands pasted behind it.

The agent can recommend a scope for the task. In plain output, `API_TOKEN set` (or `API_TOKEN rotated` for an
existing key) with exit status 0 confirms that envctl checked the saved value.

## Choose Shell or Command

A key's scope decides which programs get it.

| | **Shell** | **Command** |
|---|---|---|
| Choose it when | Several tools need the key and you want to start them as usual. | One particular program needs the key, even if you run it every day. |
| New terminals | With [automatic loading](#load-shell-keys-in-every-new-terminal) set up, the key loads in every new terminal. Programs and agents you start there can read it. | The key stays out. |
| `envctl run -- COMMAND` | Includes it. | Leaves it out. |
| `envctl run --only API_TOKEN -- COMMAND` | Includes it. | Includes it. |

For example, pick Shell for an `OPENAI_API_KEY` that three of your terminal tools use, and Command
for a `STRIPE_API_KEY` that only one test needs. If you run unrestricted agents in your terminal,
prefer Command.

## Give a key to one program

Name the key with `--only`. This works straight away for either scope.

```sh
envctl run --only API_TOKEN -- ./my-command
envctl run --only API_TOKEN,DATABASE_URL -- ./my-command --verbose
```

Everything after `--` is your usual command. Run it the same way next time; you do not enter the
key again. Plain `envctl run -- ./my-command`, without `--only`, adds all Shell keys. A Command key
is added only when `--only` has its exact name.

The program inherits your terminal's existing environment plus the selected keys. envctl does not
remove inherited values or sandbox the program. The program can read its environment, so it can
print or send your keys. Run only commands you trust. Command scope asks for the name each time,
but does not ask your permission again.

If a variable with that name is already set, the program gets the value envctl saved.

A name that is unknown or missing from the Keychain gives a warning and is skipped. A system error
while reading stops envctl before the program starts (exit status 2; a usage error gives 1). Once
the program has started, `run` returns its exit status, or 128 plus the signal number if a signal
ended it.

### When the program wants another name

Two projects may both expect `API_KEY` and need different keys. Save each under its own name, and give
the program the one it needs under the name it expects:

```sh
envctl run --only API_KEY=SHOP_API_KEY -- ./my-command
```

The program finds the saved key `SHOP_API_KEY` in `API_KEY`. Nothing that is saved changes. You can mix this
with plain names: `--only API_KEY=SHOP_API_KEY,DATABASE_URL`.

### When a program prints a key

In your own terminal you see exactly what the program prints. When the output goes anywhere else, such as to
your agent, a pipe or a file, envctl shows the key's name in place of its value and says so at the end:

```text
Connecting with [SHOP_API_KEY masked]
envctl: note: masked SHOP_API_KEY in the program's output
```

This covers the keys envctl gave the program, and saved keys it got from your terminal. A program you leave running stays
masked after `envctl run` returns. An agent that runs its commands in a terminal of its own gets the output unmasked, as you do.
A key is not masked if it has fewer than 8 characters, or if the program changed it
before printing it, for example to base64. A program can also send a key somewhere without printing it.

While envctl waits to see whether some text is the start of a key, the last few characters of an unfinished line can arrive late.

Some commands write a key into a file on purpose. Pass their output on as it is with `--raw-output`:

```sh
envctl run --only API_TOKEN --raw-output -- ./write-settings > settings.json
```

Use it too when a script reads a key from the program's output, and for a program that must move back and forth in the file
it writes, such as `ffmpeg` making an MP4. If envctl cannot write some of the output, for example because the disk is full, it says so,
and exits with 2 if the program itself reported no failure.

<a id="export-in-your-own-shell"></a>

## Load Shell keys in every new terminal

For zsh, add this line to your own `~/.zshrc`, the file zsh reads when an interactive shell starts.
Put it after any line that adds envctl to your `PATH` (the folders your shell searches for
programs). Then open a new terminal; terminals already open keep their existing environment.

```sh
eval "$(envctl export)"
```

Apps you open from the Dock or Finder do not read `~/.zshrc`, so they do not get Shell keys this way.

Every interactive shell that runs this line loads all Shell keys. Every program and coding agent
you start there can read them. Add it only if you accept that. If you run unrestricted agents
there, leave the line out and use `run --only`. Leaving it out also gives each program the
fewest keys. See [the security guide](security.md).

To load one Shell key in the current session only, run this yourself:

```sh
eval "$(envctl export --only API_TOKEN)"
```

It leaves other variables in the session alone. Command keys, unknown names and names missing from
the Keychain are skipped with a warning.

**Never run `envctl export` where an agent or a transcript can see the output.** On its own it
prints your key values. Never ask an agent to run it.

## Move a key out of .env or ~/.zshrc

Saving a key in envctl leaves every other copy where it was. While a key is still written in a `.env` file or
an `export` line in `~/.zshrc`, any program or agent that can read the file can read the key.

### Keys in your zsh startup files

Open a new terminal and run:

```sh
envctl migrate
```

It looks in `~/.zshenv`, `~/.zprofile`, `~/.zshrc` and `~/.zlogin`, and in personal files those load, such as
`~/.secrets`. It shows names, files and line numbers, and never a value. It does not run your files, open a `.env` or
`.envrc` file, or search your projects. [`envctl scan`](#keys-in-a-projects-env-file) does that.

1. **Choose.** Press Space to tick or untick a key, and S to switch it between [Shell and Command](#choose-shell-or-command).
   Keys start on Shell, so they keep loading in every new terminal, where an agent can read them. Switch a key to
   Command if only one program needs it. Press Enter when you are ready.
2. **Copy.** Answer `y` and envctl saves each key and checks the saved copy. Your files stay as they are.
3. **Remove.** Answer `y` again and envctl removes the old lines, each only if your Keychain holds that exact value. A
   note with the key's name takes its place. If a Shell key needs it, envctl also adds the
   [loading line](#load-shell-keys-in-every-new-terminal) to the end of `~/.zshrc`. That line loads all your Shell keys.
4. **Check.** Open a new terminal window and run `envctl migrate` again. It says whether the Shell keys you moved load
   there. Then try your programs.

You can stop at any step and run it again later. If envctl already holds a different value for a name, it keeps its own
unless you press U.

Some keys start unticked because they are in a file that scripts or editors read without reading `~/.zshrc`. Those
programs would lose the key. Tick one only if you know what uses it.

envctl leaves a key where it is when it can't move it safely, and says why. That covers a value worked out by a
command, a line inside an `if`, a name set to two different values, and a key your startup files use themselves. It
also covers a file that chezmoi manages: remove the line from chezmoi's own copy yourself.

envctl can't follow every file yours load, such as a folder loaded in a loop. Your terminal has already loaded them all, so
envctl compares each key with it. If the terminal has a different value, or another variable holds the key too, the line
stays and envctl says why.

To put lines back, run `envctl migrate --undo`. It writes the keys as plain text again and keeps envctl's copy.

<a id="keys-in-a-projects-env-file"></a>
### Keys in your projects' .env files

A `.env` file is the normal home of a project's own keys, and they can stay there. A key that is yours, and that you pasted into project after project,
belongs in envctl. To find those, name the folder with your projects:

```sh
envctl scan ~/Dev
```

It reads the files named `.env` or `.env.something` there. It shows names, projects, files and line numbers, never a value, and it changes no file.

1. **Choose.** A key with the same value in two or more projects is probably your own, so it is ticked. Look at which projects those are. Press A to see the
   keys that only one project uses. New keys start on [Command](#choose-shell-or-command); press S to change that.
2. **Save.** Press Enter, check which projects each key comes from, and answer `y`. envctl reads the files once more and saves each key once and checks the saved copy. Then it lists every file and line that still has it.
3. **Test.** Start your program with `envctl run --only NAME -- COMMAND`. Put a `#` in front of the old line and start it again. If it works, the program uses
   the saved key. If not, take the `#` away. The program may read only its `.env` file, or expect another name: look for a setting that makes it read environment
   variables.
4. **Delete the old line** yourself, in your own editor. Do not ask an agent to do it, because it would read the key.

Run `envctl scan` again at any time: it lists the copies that are left of every key envctl holds. A key of fewer than 8 characters is left out, because it
would turn up in lines that have nothing to do with it.

Some lines and files are left alone:

- Samples such as `.env.example`, links, hidden folders, folders such as `node_modules`, `~/Library` and other disks, unless you name one of them.
- Placeholders, references to another variable or a vault, public settings such as `NEXT_PUBLIC_` names, passwords for a database on your Mac or in a
  container, names that decide what a program loads, such as `BASH_ENV`, and values under 8 characters.
- A line that programs read in different ways, such as one with a `$` in its value. envctl names it, and you can save that key with `envctl set NAME`.
- A name under which envctl already holds another value. envctl keeps its own.

It does not look in code, `.envrc`, other settings files or Git history.

### Afterwards

If the key was ever committed to Git, pasted into a chat or shared, replace it at the service that issued it.
Removing the line does not remove it from those places, or from backups of the file.

## See what is saved

```sh
envctl list
envctl list --json
```

Neither shows values or parts of values. In a terminal, `list` groups names under `◆ Shell` and
`◇ Command`; plain output sorts all names together. With `--json`, `names` holds every name and
`hidden` holds the Command ones.

To check that envctl is healthy, run:

```sh
envctl doctor
```

It checks that the Keychain agrees with envctl's list of names, which `envctl`
your `PATH` finds and its version, the automatic-loading line, and which names and scopes your
backup covers. A missing loading line is healthy if you have no Shell keys. Doctor never repairs
anything. Its backup check knows which values envctl has replaced since your last backup, but not a change made
outside envctl. See [troubleshooting](troubleshooting.md) for its findings.

To get a list of names to keep or share with a tool, run:

```sh
envctl manifest
envctl manifest --output "$HOME/.config/envctl/manifest"
```

It prints one sorted `NAME=<configured>` line per key, including Command keys. `--output` writes
those lines to the file you choose, replacing it in one step. Names alone can reveal what you use,
so treat these files as private.

## Check which key you saved

Run this in your own terminal:

```sh
envctl peek API_TOKEN
```

A new window shows the first four and last four characters, with a fixed ellipsis between them.
This works for values of at least 12 characters; for shorter ones, no part is shown. envctl has no
way to display a full value. Press Enter to finish or Ctrl-C to cancel, within five minutes. The
terminal you ran it from never shows them. In plain output it prints only `API_TOKEN peeked`, after you press Enter.

Never paste the fragment into chat or a terminal an agent can see. envctl clears the window, but it
cannot erase terminal logs, screen captures or accessibility recordings.

## Replace a key

Run `set` again, without a scope:

```sh
envctl set API_TOKEN
```

envctl says that it replaces the saved value, and keeps the key's scope. Passing `--scope`
or `--hide` for a saved key is an error. A cancelled or failed entry leaves the old value in place.
`API_TOKEN rotated` with exit status 0 confirms the replacement (agents get it from
`envctl ask API_TOKEN`); seeing the name in `list` cannot. Programs already running and terminals
already open may still have the old value, and so does your last backup. envctl tells you to
[make a new one](recovery.md).

## Change a key's scope

You do not need to type the key again.

| Goal | Command | Plain output |
|---|---|---|
| Keep the key out of new terminals | `envctl scope API_TOKEN command` | `API_TOKEN command` |
| Load it in new terminals, with automatic loading set up | `envctl scope API_TOKEN shell` | `API_TOKEN shell` |

The change applies from now on. Programs already running keep their copy of the value, and so may
terminals already open. Command keys are still included in encrypted backups, but `envctl load`
(which reads keys from a backup) leaves them out.

## Remove a key

```sh
envctl remove API_TOKEN
```

envctl asks you to confirm, and waits up to five minutes. Removal deletes the key from the Keychain
and from envctl's list. In plain output, success prints `API_TOKEN removed`.

`envctl remove API_TOKEN --yes` skips the question. Use it only after you have approved deleting
that name. With `--no-interaction`, `--yes` is required.

## Try it with a made-up key

You can practise Command scope without a real key. First run `envctl list`. If `ENVCTL_DEMO` is
already listed, use another unused name throughout.

```sh
envctl set ENVCTL_DEMO
```

**Command** is already selected, so press Enter. Type a made-up word at **Value** and
press Enter, then press Enter once more to save it. Then run:

```sh
envctl list
envctl run --only ENVCTL_DEMO -- sh -c 'test -n "$ENVCTL_DEMO" && echo "Key available"'
```

You should see `ENVCTL_DEMO` under **Command** and the message `Key available`. The word itself is
not displayed. Then remove the demo and confirm:

```sh
envctl remove ENVCTL_DEMO
```

## What you can store

Single-line API keys, tokens and passwords made of printable ASCII characters (ordinary English
letters, digits, punctuation and spaces), up to about 4,000 characters. A value cannot be empty. Keep SSH keys in your SSH agent
and multi-line certificates in files. envctl does not back up on its own: you decide when to
[back up and restore your keys](recovery.md).

## Use envctl in scripts and special setups

| Option | Effect |
|---|---|
| `--no-interaction` | Refuses prompts. `envctl` on its own shows its page without the menu. `set`, `ask`, `peek`, `migrate` and `scan` cannot run with it. Commands with an approval flag, such as `remove --yes`, still need that flag. |
| `--no-tui` | Plain output. |
| `--tui` | Structured output, as shown to a person at a terminal. |

| Environment variable | Effect |
|---|---|
| `NO_COLOR` | Removes colour only. Otherwise envctl uses darker colours when your terminal says that its background is light. |
| `ENVCTL_TUI=auto\|always\|never` | Sets the output style. The default is `auto`. |
| `ENVCTL_DIR` | Uses another folder for envctl's state (default `~/.config/envctl`). |
| `ENVCTL_SERVICE` | Uses another Keychain service, the label envctl files keys under (default `envctl`). |
| `ENVCTL_TERMINAL=auto\|ghostty\|terminal` | Chooses the window for entry and `peek`. |

Do not point experiments with `ENVCTL_DIR` or `ENVCTL_SERVICE` at your real keys.

Older scripts can keep using these:

| Command | Same scope as | Plain output |
|---|---|---|
| `envctl hide API_TOKEN` | Command | `API_TOKEN hidden` |
| `envctl unhide API_TOKEN` | Shell | `API_TOKEN unhidden` |

When creating a key, `envctl set API_TOKEN --hide` and `envctl ask API_TOKEN --hide` choose
Command.

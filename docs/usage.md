# Everyday use

This page is for someone who has envctl and at least one key to save. If you are new, start with
[your first key](first-key.md).

| I want to | Go to |
|---|---|
| See what to do next | [Start with envctl on its own](#start-with-envctl-on-its-own) |
| Save a key | [Add a key](#add-a-key) |
| Decide who gets it | [Choose Shell or Command](#choose-shell-or-command) |
| Start a program with a key | [Give a key to one program](#give-a-key-to-one-program) |
| Have keys ready in each terminal | [Load Shell keys in every new terminal](#load-shell-keys-in-every-new-terminal) |
| See my keys, or check that all is in order | [See what is saved](#see-what-is-saved) |
| Know which value a key has | [Check which key you saved](#check-which-key-you-saved) |
| Change a key | [Replace a key](#replace-a-key) or [change who gets it](#change-who-gets-a-key) |
| Delete a key | [Remove a key](#remove-a-key) |
| Practise without a real key | [Try it with a made-up key](#try-it-with-a-made-up-key) |
| Know what fits | [What you can save](#what-you-can-save) |

Keys in `~/.zshrc` or in `.env` files have [a page of their own](move-keys.md), and so do [scripts and settings](scripts.md).

In the commands, `NAME` stands for your key's name, and `COMMAND` for the command that you usually start the program with. The
name is the environment variable that your program looks for, such as `OPENAI_API_KEY`.
Where a command takes several keys, `OTHER_NAME` stands for the second one.

## Start with envctl on its own

```sh
envctl
```

In your own terminal this shows how many keys you have, what needs your attention and what to do next. It finds what
[`envctl doctor`](#see-what-is-saved) finds, such as a backup that is out of date, and puts the repair first. Choose a step with ↑↓
and press Enter, or press Q to leave. The command stands beside each step, so you can type it yourself next time. Nothing changes
until you choose a step, and each step asks what its command always asks.

`envctl --help` lists the commands, `envctl help set` explains one of them, and `envctl help all` has every command and setting.

## Add a key

In your own terminal, run:

```sh
envctl set NAME
```

envctl asks for the key right there:

1. **Who gets it.** Command is chosen at first. Press Enter to keep it, or ↑ and then Enter for
   [Shell](#choose-shell-or-command). If you paste the key here by mistake, envctl drops it and asks you to choose first.
2. **Paste or type it.** Do that at **Value** and press Enter. You see one dot for each character. Backspace erases. A line break at the
   end of a paste does no harm.
3. **Save this key?** envctl says how many characters it has, so that you can see whether a paste was cut short. Press Enter to save,
   or R to start again. `Saved`, with the key's name, means that the key is in your Keychain, the encrypted store that macOS has for passwords.

![Command is chosen at first. Enter goes on to the key, which shows as dots. envctl says how many characters it has, and Enter saves it.](images/entry.gif)

You have five minutes. Ctrl-C cancels. If you cancel or time runs out, nothing is saved.

To choose who gets a new key without the question, add the choice to the command:

```sh
envctl set NAME --scope command
envctl set NAME --scope shell
```

### When your agent asks for a key

Your agent runs `envctl ask NAME`. That asks the same questions in a new window, in Terminal, or in Ghostty if you have it, and the agent
waits. The agent never sees what you type there. While the window is open, envctl drops what you type in the terminal where `ask` was
started, and says so once. Ctrl-C there stops envctl. You can run `ask` yourself if you prefer the window.

The agent gets one short line. `NAME set`, or `NAME rotated` for a value that you replaced, with exit code 0 means that
envctl saved the key and checked it.

### If you paste early, or paste several commands

- **Wait for the questions before you paste the key.** What reaches the terminal before envctl has started counts as your next command, so it
  shows and runs afterwards. That is right for commands that you pasted together with this one: they run after the key is saved, unless you cancel.
- **On a slow connection,** a command can arrive after the questions have begun, and shows as dots. If envctl counts characters that you did not
  enter, press Ctrl-C.
- **After envctl says `Saved`,** wait for your prompt before you type. Until then envctl still drops what arrives, in case it is the end of a paste.
- **Ctrl-Z does nothing** while envctl asks.

`set` opens the window too when it cannot ask in your terminal: with `--no-tui`, in a pipe, as a background job, or with more than about 1,000
characters of commands pasted behind it.

## Choose Shell or Command

You choose who gets each key:

| | **Command** | **Shell** |
|---|---|---|
| Who envctl gives it to | Only a program started with the key's name: `envctl run --only NAME -- COMMAND` | Every program and agent in a new terminal, once `~/.zshrc` has [envctl's loading line](#load-shell-keys-in-every-new-terminal). Also every program started with `envctl run` and no `--only` |
| Choose it when | One script, test or project needs the key, even every day, or you are not sure | Several of your tools need the key, and you want to start them as usual |
| For example | `ELEVENLABS_API_KEY`, for the one script that makes audio | `GITHUB_TOKEN`, which many tools look for |

If you let agents run any command in your terminal, choose Command and leave the loading line out. Command does not stop such an agent: it can name
the key itself, and envctl does not ask you. [The security guide](security.md) says what does and does not protect a key.

## Give a key to one program

Put the key's name after `--only`, and your usual command after the two dashes. This works at once, for Shell and for Command.

```sh
envctl run --only NAME -- COMMAND
envctl run --only NAME,OTHER_NAME -- COMMAND
```

For a script that transcribes voice memos with OpenAI, the line could be
`envctl run --only OPENAI_API_KEY -- python transcribe.py ~/Memos`.

`COMMAND` has to be a program, with its options. envctl cannot start an alias or a function of your shell.

Run it the same way next time. You do not type the key again. Without `--only`, `envctl run` gives the program all your Shell keys, and no
Command key.

The program also gets everything that your terminal has in its environment. If a variable there has the key's name, the program gets the value
that envctl saved. A program can read its keys, print them and send them anywhere, so start only programs you trust.

If envctl does not know a name, or the key is missing from your Keychain, envctl says so and starts the program without it. If envctl cannot read
your Keychain, it does not start the program, and the exit code is 2. A mistake in the `envctl` part gives 1, and a program that envctl cannot find or start gives 2. Once the program has started, you get the
program's own exit code, or 128 plus the signal's number if a signal ended it.

### When the program wants another name

Two projects may both look for `API_KEY` and need different keys. Save each key under a name of its own, and give the program the right one in the
variable it looks for:

```sh
envctl run --only API_KEY=SHOP_API_KEY -- ./my-command
```

The program finds the saved key `SHOP_API_KEY` in `API_KEY`. Nothing that is saved changes. You can add plain names:
`--only API_KEY=SHOP_API_KEY,DATABASE_URL`.

### When a program prints a key

In your own terminal you see exactly what the program prints. When the output goes anywhere else, such as to your agent, a pipe or a file, envctl
puts the key's name in place of its value, and says so at the end:

```text
Connecting with [OPENAI_API_KEY masked]
envctl: note: masked OPENAI_API_KEY in the program's output
```

This covers the keys that envctl gave the program, and saved keys that it got from your terminal under the same name. A program that you leave running stays masked after
`envctl run` returns. Some keys still get through:

- An agent that runs its commands in a terminal of its own gets the output as it is, as you do.
- envctl does not mask a key with fewer than 8 characters, or one that the program changed before it printed it, for example to base64.
- A program can send a key somewhere without printing it.

While envctl waits to see whether some text is the start of a key, the last few characters of an unfinished line can arrive late.

Some commands write a key into a file on purpose. Add `--raw-output`, and envctl passes on what they print as it is:

```sh
envctl run --only NAME --raw-output -- ./write-settings > settings.json
```

Use it too when a script reads a key from the program's output, and for a program that must move back and forth in the file it writes, such as
`ffmpeg` when it makes an MP4. If envctl cannot write some of the output, for example because the disk is full, it says so, and the exit code is 2 if the
program itself reported no failure.

<a id="export-in-your-own-shell"></a>

## Load Shell keys in every new terminal

To have your Shell keys ready in every new terminal, add envctl's loading line to the end of `~/.zshrc`. Every new terminal reads that file, and
the line has to stand below any line that adds envctl to your `PATH`.

```sh
eval "$(envctl export)"
```

Then open a new terminal. A terminal that is already open keeps what it has. Most apps that you open from the Dock or
Finder do not read `~/.zshrc`, so they do not get Shell keys this way. Some editors do read it, such as VS Code: they, and the agents in them, then have your Shell keys too.

**Every program and agent that you start in such a terminal can read all your Shell keys.** Add the line only if you accept that. If you let agents
run any command there, leave it out and use `envctl run --only`. Each program then gets only the keys it needs.

To load one Shell key in the terminal you are in, and nowhere else, run this yourself:

```sh
eval "$(envctl export --only NAME)"
```

Your other variables stay as they are. envctl leaves out a Command key, a name it does not know, or a key that is missing from your Keychain, and says so.

**Never run `envctl export` where an agent or a recording can see the output,** and never ask an agent to run it. On its own it prints your keys.

<a id="keys-in-your-zsh-startup-files"></a>
<a id="keys-in-a-projects-env-file"></a>
<a id="afterwards"></a>

## Move a key out of .env or ~/.zshrc

These steps are in [Move keys out of your files](move-keys.md): `envctl migrate` for [your zsh startup files](move-keys.md#keys-in-your-zsh-startup-files),
and `envctl scan ~/Projects` for [the `.env` files of your projects](move-keys.md#keys-in-your-projects-env-files).

## See what is saved

```sh
envctl list
```

envctl shows the names of your keys, under `◆ Shell` and `◇ Command`, and never a value or a part of one.

To check that all is in order, run:

```sh
envctl doctor
```

Doctor checks that your Keychain has a key for each name in envctl's list, that your shell finds this version of envctl, that `~/.zshrc` has the
loading line, and that your last backup has the keys you have now. Without Shell keys, you do not need the line. Doctor only looks, and never
repairs anything. It knows which values envctl has replaced since your last backup. It does not see a change made outside envctl.
[Doctor findings](troubleshooting.md#doctor-findings) says what to do about each thing it finds.

## Check which key you saved

Run this in your own terminal:

```sh
envctl peek NAME
```

A new window shows the first four and the last four characters. Compare them with the key at the service that issued it. If the key has fewer than
12 characters, envctl shows none of it. `peek` never shows a whole key. Press Enter to finish or Ctrl-C to cancel, within five minutes.

The terminal where you ran it never shows the characters. Do not paste them into a chat, or into a terminal that an agent can see. envctl clears the
window, but it cannot erase terminal logs, screen recordings or what accessibility software recorded.

## Replace a key

Get a new key from the service that issued the old one, and run `set` again:

```sh
envctl set NAME
```

envctl says that it replaces the saved value. Who gets the key stays the same, so it does not ask, and `--scope` or `--hide` is an error here. If you cancel,
the old value stays. If something fails, envctl puts the old value back, and tells you if it could not.

A program that is running, a terminal that is open and your last backup still have the old value. envctl reminds you to
[make a new backup](recovery.md). When your programs work with the new key, switch the old one off at the service.

<a id="change-a-keys-scope"></a>

## Change who gets a key

You do not need to type the key again.

```sh
envctl scope NAME command
envctl scope NAME shell
```

With the first, new terminals do not load the key. With the second, they do, once `~/.zshrc` has
[the loading line](#load-shell-keys-in-every-new-terminal). A program that is already running, or a terminal that is open, keeps the copy it has. Your
backups include Command keys, but [`envctl load`](recovery.md#load-keys-on-linux) on Linux leaves them out.

## Remove a key

```sh
envctl remove NAME
```

envctl asks first, and waits up to five minutes. After your yes, it deletes the key from your Keychain and the name from its list. Without a backup,
envctl cannot bring the key back.

`envctl remove NAME --yes` does not ask. Let an agent run that only after you have said yes to that name.

## Try it with a made-up key

First run `envctl list`. If `ENVCTL_DEMO` is there already, use another name each time.

```sh
envctl set ENVCTL_DEMO
```

Press Enter to keep Command. Type a made-up word at **Value** and press Enter, and then press Enter once more to save it. Then run:

```sh
envctl list
envctl run --only ENVCTL_DEMO -- sh -c 'test -n "$ENVCTL_DEMO" && echo "The key is here."'
```

You see `ENVCTL_DEMO` under Command, and `The key is here.` The word itself does not show. Then remove it:

```sh
envctl remove ENVCTL_DEMO
```

<a id="what-you-can-store"></a>

## What you can save

An API key, a token, a password or a connection string that fits on one line, up to about 4,000 characters. It can have ordinary English letters, digits, signs and
spaces, and it cannot be empty. Keep SSH keys in your SSH agent, and certificates of several lines in files.

envctl makes no backup by itself. You decide when to [make one](recovery.md).

## Use envctl in scripts and special setups

The options, the settings and what envctl prints for a script are in [Scripts and settings](scripts.md).

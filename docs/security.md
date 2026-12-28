# What envctl protects, and what it doesn't

envctl is first of all one place for your own keys. It also helps to prevent accidents: a key in a chat, in a plain file, on a command line, or in the output that your agent
reads. It is **not a sandbox**, and it is not a lock.

**An agent that may run any command on your Mac can get any saved key.** It can do that through envctl, with
`envctl run`, or without envctl, through `security`, the tool that macOS has for reading your Keychain. Nothing asks you
first. This is so for Shell and for Command keys. If an agent must not have your keys, limit what it may run.

The [skill](agent-setup.md) tells your agent to work with your keys by name and to leave the rest to you. An agent that
follows it does its work without your keys, unless a program lets one slip through. envctl does not stop an agent that ignores it.

**On this page:** [Who can read a key](#who-can-read-a-key-and-when) · [Common misunderstandings](#five-common-misunderstandings) ·
[What you protect yourself](#what-you-need-to-protect-yourself) · [Where your keys are](#where-values-are-stored) ·
[How a typed key travels](#how-a-typed-key-travels) · [How output is masked](#how-a-programs-output-is-masked) ·
[When a whole key leaves envctl](#the-five-ways-a-full-value-leaves-envctl) · [Release files](#release-files)

## Who can read a key, and when

| Who | What they can read | When |
| --- | --- | --- |
| An agent that follows the skill | Key names. envctl gives it no values | |
| An agent or a program that may run any command as you | Every saved key, through envctl or `security`, and every file you can read. This is unrestricted local execution, and no choice in envctl limits it | Whenever it runs |
| Programs and agents in a terminal that loaded your Shell keys with `eval "$(envctl export)"` | All your Shell keys | From when they start there |
| A program started with `envctl run` | The keys you name after `--only`, or else all your Shell keys. It also gets what your terminal already has | While it runs. It can print the keys or send them anywhere |
| Other software that runs as you, crash reports and debugging tools | Perhaps the process environment of a program, where its keys are | While the program has the key |
| Terminal logging, and screen or accessibility recording | Whatever the terminal shows, and the characters that `peek` shows | When it is shown |
| Anyone with a backup file, and its passphrase or identity file | The keys in that backup | At any later time |

What envctl does about each danger:

| Danger | Does envctl stop it? | Why, and what you can do |
| --- | --- | --- |
| envctl itself puts a key on a command line, in a log or in JSON | **Yes** | envctl's output has names only, apart from `export` and `load`, which are there to print keys. No option takes a key. A program that has the key can still do all three |
| A Command key that `export` or `load` prints | **Yes** | Those two leave Command keys out. Only `envctl run --only NAME` gives one to a program |
| A program that prints a key to your agent, a pipe or a file | **Partly** | You see `[NAME masked]` in place of a whole key of 8 characters or more. A key that the program changed first, for example to base64, gets through. So does everything with `--raw-output` |
| An agent that may run any command, or that runs in a terminal with your Shell keys | **No** | Limit what the agent may run, and leave the loading line out |
| A program that sends a key somewhere, or writes it to a file itself | **No** | A program can read its own environment. Give keys only to programs you trust |
| Software that records your terminal or your screen | **No** | envctl can clear its window, and not what other software recorded |
| Somebody who gets into your Mac account or your Keychain, guesses a weak passphrase or steals an identity file | **No** | Protect your account, your passphrases and your identity files |
| Sharing with a team, sync between Macs, older values of a key, automatic backups | **Not offered** | envctl is for one person on one Mac. You make the backups |

## Five common misunderstandings

1. **"With envctl, my coding agent can't read my keys."**
   It can, if it may run any command, or if you start it in a terminal that ran `eval "$(envctl export)"`. Command keys stay out of
   such a terminal, and `envctl run --only` gives a program only the keys you name. What the agent may run is a separate limit, and you set it.
2. **"`envctl run --only` locks the program in."**
   It chooses which of your saved keys the program gets, and nothing more. The program still gets everything your terminal has in its
   environment, can read every key it gets, and can send it anywhere. envctl hides a key in the program's output only where the program prints it as it is.
3. **"When `envctl doctor` is happy, my backup holds exactly what my Keychain holds."**
   Not quite. envctl notes when it saves another value, and then says that your backup is out of date. The **values are not checked**
   against the backup, so a change made outside envctl, or by a version before 0.8.0, does not show.
4. **"When I close the `peek` window, nothing is left."**
   envctl clears the window and what you can scroll back to, after Enter, Ctrl-C or the time limit. It cannot erase what terminal logging, a screen recording
   or accessibility software kept. Treat such a recording as if it holds the key.
5. **"`--recipient` and `--identity` ask nothing, so they are for agents."**
   They are for backups that you run on a schedule, and for `load` on a Linux computer without a screen. Never let an agent run `backup`,
   `restore` or `load`, or read, copy or send a backup or an identity file.

## What you need to protect yourself

- **Backups.** Only your account can read or write the file (mode 0600). Who can open it depends on how strong its passphrase is, or on which recipients you chose. envctl cannot
  recover a passphrase you forgot, or replace an identity file you lost.
- **Passphrases.** envctl asks for them in the terminal you run it from and hides what you type: twice for `backup`, once for `restore` and `load`. It encrypts by itself, with
  `filippo.io/age`, so your passphrase never stands on a command line and no other program gets it.
- **Identity files.** An identity file is the private key that opens a backup made with `--recipient`. Let only your account read it, keep it apart from the backups, and keep it away from agents.
- **Terminal logs.** If a terminal showed a key while something recorded it, that recording holds the key.
- **Names.** The names of your keys can tell others what you use. Treat envctl's list of names, and what `manifest` and `doctor` print, as private.

[Back up and move your keys](recovery.md) has the steps.

## Where values are stored

- **Your keys are in the macOS Keychain.** That is the encrypted store that your Mac has for passwords. envctl uses your login keychain, which opens when you log in. Each key stands there under its
  name and the service `envctl`, or the service in `ENVCTL_SERVICE`. After it saves a key, envctl reads it back to check it, and then adds the name to its list.
- **envctl's own files hold no keys.** The folder `~/.config/envctl`, or the one in `ENVCTL_DIR`, has the list of names. It holds only **names and delivery policies**: `export` for Shell, `hidden` for
  Command. Beside it are a record of your last backup, with its time and a fingerprint of those names and policies, and `value-changes`, with the time when envctl last saved a different value for each name.
- **`migrate` reads keys from your own files,** when you run it. It reads your zsh startup files and does not run them. It saves the keys you tick, compares them with what your terminal has, and shows
  only names. Where a line was, it leaves a note with the key's name. It keeps no copy of the old file. It cannot reach copies in Git history, in backups or in your shell's history, so replace a key that stood in plain text.
- **`scan` reads keys from your projects,** when you run it on a folder. It opens the files named `.env` or `.env.something` there, and reads your saved keys to compare. It shows names, files and line numbers, saves
  the keys you tick, and changes nothing in the folder. It keeps no list of what it found, runs nothing from a project, and follows no link except the folder you name. If envctl's own folder is in the one you name, a save
  still writes there. The files may be somebody else's, so look at which projects a key is in before you save it. Each copy stays readable until you delete it, and `scan` does not look in code, in other files or in Git history.
  It skips hidden folders, folders of dependencies such as `node_modules`, and samples such as `.env.example`, so a copy there does not show.
- **Keep experiments apart.** For a test, set `ENVCTL_DIR` and `ENVCTL_SERVICE` to something other than what your real keys use.
- **What envctl can save.** One line of ordinary English letters, digits, signs and spaces (printable ASCII), up to about 4,000 characters, and not empty. It takes no longer text, no other characters and no files. It has
  no screen that shows a whole key: `peek` shows eight characters. `export` and `load` do print whole keys, for a shell to load. envctl takes no key from an option, an environment variable or standard input.

## How a typed key travels

`envctl set` asks in the terminal you run it in. `envctl ask` opens a new window, in Terminal, or in Ghostty if you have it. In both you paste or type the key, see one dot for each character, and see how many there are before you save. The key goes to
envctl over a private, **memory-only** connection, a Unix socket, and never through a file.

**Run `set` only in a terminal that is yours.** envctl cannot tell your terminal from one that an agent controls. If an agent starts `set` in its own terminal and you type the key there, the key passes through the
agent's hands. The skill tells agents to use `ask`, whose window is always yours. If an agent shows you the questions of `set`, press Ctrl-C and ask it to run `ask`.

**Wait for the questions before you paste.** A key that reaches the terminal before envctl has started shows there, and your shell takes it for a command. Replace such a key. While `set` asks, your typing is
hidden, and envctl drops the rest of a paste, however the command ends. There are two exceptions: a paste that stops for more than two seconds in its middle, and one that goes on for long after something has stopped envctl.

**While the window of `ask` or `peek` is open,** the terminal you started it from hides and drops what you type there. So a key that you paste into the wrong window reaches neither the screen nor your shell. That holds
for your own terminal only. When an agent runs `ask` and you paste the key into the agent's chat, the agent has it, and envctl cannot stop that. Replace such a key. When more than about 1,000 characters of commands
wait behind `set`, envctl leaves them alone and opens the window, and then your terminal hides nothing.

`peek` shows the first four and the last four characters, in a new window, and only for a key of at least 12 characters. For a shorter one it shows nothing. The characters travel over the same kind of memory-only
connection, and whoever ran `peek` gets no characters: only a message that you looked, or why you did not, such as a key that is too short.

This is what happens when an agent asks for a key and then transcribes voice memos with it:

```mermaid
sequenceDiagram
    participant A as Coding agent
    participant E as envctl
    participant W as Your window
    participant K as Your login Keychain
    participant T as transcribe.py
    A->>E: envctl --no-tui ask OPENAI_API_KEY
    E->>W: Open a new window
    Note over W: You keep Command, paste the key and save
    W->>E: Send it over a private local connection
    E->>K: Save the key and check it
    E-->>A: OPENAI_API_KEY set
    A->>E: envctl run --only OPENAI_API_KEY -- python transcribe.py ~/Memos
    E->>K: Read OPENAI_API_KEY
    K-->>E: Return the key
    E->>T: Start with the key in its environment
    T-->>A: Output and exit status, with the key masked
```

## How a program's output is masked

When a program's output goes anywhere but a terminal, a second envctl process stands between the program and whoever reads it. It puts `[NAME masked]` in place of each whole key: the keys that envctl gave the program, and
saved keys that the program got from your terminal under the same name. This second process gets the keys through a private pipe, never in its arguments, its environment or a file. It holds them in memory for as long as anything can
still write to that output, even if the program itself has dropped them. So a program that you leave running stays masked. In a list of processes it is `envctl __mask`.

Masking catches accidents. A program that means to give a key away can encode it, split it or send it. Keys of fewer than 8 characters are not masked, because they would match ordinary text. **In a terminal nothing is
masked.** An agent that reads your terminal's screen, or runs its commands in a terminal of its own, sees what you would see. The skill tells agents to run `envctl run` without one.

A sandbox round your agent, such as Claude Code's, does not hide saved keys either. If a command in it may run `envctl run`, that command gets the key it names.

**Run programs you trust.** The window of `ask` keeps the key out of your agent's chat. The program gets the key, and can send it anywhere. A Command key needs its name each time, and envctl does not ask you
again when an agent gives that name.

## The five ways a full value leaves envctl

1. `export` prints your Shell keys, for your own shell to load. It leaves Command keys out.
2. `load` prints the Shell keys from a backup. It leaves Command keys out.
3. `run` puts keys in the process environment of the program you start. It passes a printed key on when the output is a terminal, or when you add `--raw-output`.
4. `backup` writes your keys into an encrypted file, Shell and Command, or only those you name after `--only`.
5. `migrate --undo` writes a key you moved back into your startup file as plain text, after you agree.

Plain output calls Command keys **hidden**. Hidden credentials never come out of `export`, `load` or a plain `envctl run`. They are in every full backup, and `run --only` gives them to a program when you name them. `run` adds keys. It takes
nothing away from what the program gets from your terminal, and does not limit the program. So name as few keys as the program needs, and choose Command when a key should not reach every program in a new terminal.
A change from Shell to Command cannot take a key back from a program that is already running.

## Restoring from a backup

`restore` and `load` check the whole file before they save or print anything. `restore` never deletes a key, or a name in envctl's list, that is not in the file, and says what happened to each key. A backup keeps who gets each
key. The one exception is a file from the old zsh envctl, `envctl-backup v1`: its keys all start as Shell. Look through their names, and switch those that fewer programs should get to Command.

## macOS and Linux

- **On macOS** you manage keys: save, check, change, back up and restore them.
- **On Linux** envctl can only `load` a backup. It uses no Keychain there, and changes neither the backup nor anything on your Mac.
- **Is Linux tested?** Before each release, the `linux_amd64` and `linux_arm64` files load a made-up backup on real Linux computers, and the release notes list the checksums of the files that passed. A Linux file that you build yourself has not
  had that test. [The Linux rehearsal](maintainers/linux-rehearsal.md) describes it.

## Release files

envctl is not notarised by Apple, and no signature says who made its files. The file for Macs with Apple silicon carries the automatic one that Go adds. The others carry none. What you can rely on is GitHub's HTTPS download, the `SHA256SUMS` file of the release, and a rebuild from
the release's tag that gives the same bytes, as [the release runbook](maintainers/release.md#reproduce-a-release) describes. The checksums show that your file is the published one, not who built it.

## Report a problem

If envctl fails to protect something that this page says it protects, tell us privately, as [the security policy](../SECURITY.md) describes. Never include a real key, a private name, an identity file or details of a private computer.

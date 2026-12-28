# What envctl protects, and what it doesn't

envctl is **not a sandbox**. When your coding agent cooperates, it manages keys by name, envctl does
not return their values to it, and you type and identify secrets in your own terminal. That keeps
values out of chat, plain files and command lines. It does not stop software already running as you.

The bundled skill (instructions your agent loads) is part of that trust. An agent that ignores the
skill, or has unrestricted local execution, can reach things envctl does not control.

## Five common misunderstandings

Check these before you rely on envctl in daily work.

1. **"Using envctl stops my coding agent from reading my secrets."**
   False if the agent runs inside a shell where you ran `eval "$(envctl export)"`, or has unrestricted local execution on your Mac (where tools running as you can query Keychain or read files on disk). Choose Command scope and use `run --only` to limit which keys envctl adds. Restrict what the agent can run separately.
2. **"`envctl run --only` isolates the program it starts."**
   False. `run --only` controls only which envctl keys are added to that program's process environment (the variables it receives). The program still inherits your existing shell environment, can read any value it receives, and can send it anywhere. envctl masks a key it prints, but only when the key is printed as it is. Process environments may also be visible to other processes running as you, crash reports and debugging tools.
3. **"A green `envctl doctor` check means my backup holds exactly what my Keychain holds."**
   Not quite. envctl notes when it saves another value, and then says that your backup is out of date. The **values are not checked** against the backup, so a change made outside envctl, or before envctl 0.8.0, does not show.
4. **"Closing the `peek` window erases every trace."**
   False. envctl clears the new terminal's display and scrollback on Enter, Ctrl-C or timeout, but cannot erase terminal logging, screen capture or accessibility recording outside envctl's control. Treat any terminal capture as holding the value.
5. **"The `--recipient` and `--identity` flags, which need no prompt, are for agents."**
   False. They serve backups you run without sitting at the keyboard and headless Linux `load`. Never have an agent run `backup`, `restore` or `load`, or read, copy or send backup files or identity files.

## Who can read a key, and when

| Who | What they can read | When |
| --- | --- | --- |
| A cooperating agent using envctl | Key names. envctl returns no values to it | |
| Programs and agents in a shell that ran `eval "$(envctl export)"` | All Shell keys | From when they start there |
| A program started with `envctl run` | The keys envctl adds (those named in `--only`, otherwise all Shell keys), plus what it inherits from your shell | While it runs. It can print or send them |
| An agent or tool with unrestricted local execution as you | Can query Keychain or read files on disk | Whenever it runs, whatever the scope |
| Same-user inspection, crash reports, debugging tools | Process environments may be visible | While a program holds the key |
| Terminal logging, screen or accessibility recording | Whatever the terminal shows, including `peek` fragments | When it is shown |
| Anyone with a backup file and its passphrase or identity file | The keys in that backup | At any later time |

| Threat or capability | Protected by envctl? | Why, and what you control |
| --- | --- | --- |
| Secret values in CLI arguments, flags, logs or JSON | **Yes** | Apart from `export` and `load`, which exist to print values, envctl's output shows names only; typed keys and `peek` fragments travel over a memory-only connection. The process that masks a program's output receives the keys through a private pipe |
| Command keys leaking into shell `export` or `load` | **Yes** | They never enter `export` or `load`; only an explicit `run --only NAME` adds them |
| Agent running in a shell with exported keys, or with local execution | **No** | envctl is no sandbox; avoid `export` or restrict the agent's shell |
| A program printing a key to your agent, a pipe or a file | **Partly** | `run` puts `[NAME masked]` in place of a whole value of 8 characters or more. A changed value, such as base64, and anything you run with `--raw-output` pass as they are |
| A program sending a key somewhere, or writing it to a file itself | **No** | A program can read its own process environment |
| Terminal logging, screen recording or accessibility capture | **No** | Clearing scrollback cannot erase what other software recorded |
| Compromised Keychain, weak passphrase or stolen identity file | **No** | Protect your Mac account, passphrases and identity files |
| Team access control, cloud sync, value history, automatic backup | **No** | envctl is a local tool for one person, not a team vault |

## What you need to protect yourself

- **Backups.** `backup` writes each file in one step with mode 0600 (only your account can read or write it). The passphrase's strength and your choice of recipients decide who can decrypt it. envctl cannot recover a forgotten passphrase or replace a lost identity file.
- **Passphrases.** envctl asks for them, hidden, in the real terminal you run it from: twice for `backup`, once for `restore` and `load`. Encryption is built in (`filippo.io/age`), so no passphrase is passed to another program on a command line and no `age` program is run.
- **Identity files** (the private keys that open recipient backups). Keep them private with restricted permissions, separate from backups, and out of any agent's reach.
- **Terminal logs.** Treat any capture of a terminal that showed a value as holding that value.
- **Names.** Names alone can reveal your infrastructure. Treat the names index, `manifest` output and `doctor` output as private.

See [backing up and moving your keys](recovery.md) for the steps.

## Where values are stored

- **macOS Keychain holds the values.** They sit in your login Keychain (macOS's encrypted password store) under the service `envctl`, or the one set in `ENVCTL_SERVICE`, and the key name. envctl reads each write back to verify it before it updates its list of names.
- **`migrate` reads values from your own files.** When you run it, it reads your zsh startup files without running them, and saves the keys you tick. It also compares those keys with the variables your terminal has, and shows only names. It puts a note with the key's name where each line was. It keeps no copy of the old file. It cannot reach copies in Git history, backups or shell history, so replace a key that was in plain text.
- **`scan` reads values from your projects.** When you run it on a folder, it opens the files named `.env` or `.env.something` there, and it reads your saved keys to compare. It shows names, files and line numbers, saves the keys you tick, and changes nothing in the folder. It keeps no list of what it found. It runs nothing from a project, and follows no link except the folder you name. If envctl's own folder lies in the one you name, a save still writes there. The files may be somebody else's, so look at which projects a key is in before you save it. Every copy stays readable until you delete it, and `scan` does not look in code, other files or Git history.
- **Local files hold no values.** The folder `~/.config/envctl` (or `ENVCTL_DIR`) has envctl's list of names (the names index), which stores only **names and delivery policies** (`export` for Shell, `hidden` for Command), never values or partial values. The backup record holds the backup time and a fingerprint of those names and policies, and `value-changes` holds when envctl last saved a different value for each name.
- **Keep tests apart.** Use separate `ENVCTL_DIR` and `ENVCTL_SERVICE` values for testing, away from your real ones.
- **What a value can be.** A non-empty, single line of printable ASCII, up to about 4,000 characters. envctl does not accept multiline, non-ASCII, binary or file-shaped secrets, has no full-value display, and accepts no secret through a command flag, environment variable or standard input.

## How a typed key travels

`set` asks in the terminal you run it in, and `ask` opens a new Ghostty or Terminal.app window. In both you paste or type the value, shown as
bullets, and see its length before you save it. It returns to envctl over a private, **memory-only** connection (a Unix socket), never a
regular file.

**Run `set` in a terminal that is yours.** envctl cannot tell your terminal from one that an agent controls. If an agent starts `set` in a terminal of
its own and you type the key there, the key passes through the agent's hands. The envctl skill tells agents to use `ask`, whose window is always
yours. If an agent shows you the questions of `set`, press Ctrl-C and ask it to run `ask`.

While `set` asks, typing is hidden, and the rest of a paste is dropped however the command ends. The exception is a paste that stops for more than two
seconds in its middle, or that goes on for long after something has stopped envctl. **Wait for the questions before you paste.** A key
that reaches the terminal before envctl has started shows there, and your shell gets it as a command. Replace such a key.

While the window of `ask` or `peek` is open, the terminal where you ran it hides and drops what is typed there, so a
key pasted into the wrong window reaches neither the screen nor your shell. That covers your own terminal only. When an
agent runs `ask`, a key pasted into the agent's chat goes to the agent, and envctl cannot stop it. Replace such a key.
When more than about 1,000 characters of commands wait behind `set`, envctl leaves them alone and opens the window, and then your terminal hides nothing.

`peek` shows only the first four and last four characters, in a new terminal window, and only for
values at least 12 characters long. Shorter values are refused without showing any part. The
fragment uses the same memory-only connection, and the command that called `peek` receives only a
names-only confirmation.

For example, an agent saving a Stripe test key and running a test with it:

```mermaid
sequenceDiagram
    participant A as Coding agent
    participant E as envctl
    participant W as Your terminal window
    participant K as macOS login Keychain
    participant T as Checkout test
    A->>E: envctl --no-tui ask STRIPE_API_KEY
    E->>W: Open a separate window
    Note over W: Keep Command, paste the key and save
    W->>E: Send it over a private local socket
    E->>K: Store and verify the key
    E-->>A: STRIPE_API_KEY set
    A->>E: envctl run --only STRIPE_API_KEY -- npm run test:checkout
    E->>K: Read STRIPE_API_KEY
    K-->>E: Return the value
    E->>T: Start with the key in its environment
    T-->>A: Test output and exit status
```

## How a program's output is masked

When `envctl run` sends output anywhere but a terminal, a second envctl process stands between the program and the reader. It
replaces each whole key with `[NAME masked]`: the keys envctl gave the program, and saved keys the program inherited. It
receives the keys through a private pipe, never in its arguments, environment or a file, and stays for as long as
something can still write to that output, so a program you leave running stays masked. Until then it holds those keys in memory, even if
the program itself has dropped them. A process list shows it as `envctl __mask`.

Masking catches accidents. It does not stop a program that means to give a key away: one that encodes, splits or
sends it gets past. Keys under 8 characters are left alone, because they would match ordinary text. In a terminal nothing is
masked. An agent that reads your terminal's screen, or that runs its commands in a terminal of its own, sees
what you would see. The envctl skill tells agents to run `envctl run` without one.

A sandbox round your agent, such as Claude Code’s, does not hide saved keys either: a command in it that may run `envctl run` gets the key it names.

**Run programs you trust.** The window of `ask` keeps the value out of the agent’s confirmation message.
The program gets the value and can transmit it. Command scope requires a name
each time, without prompting you for permission again. An unrestricted agent can run other
commands on your Mac. envctl provides no sandbox.

## The five ways a full value leaves envctl

1. `export` prints it, normally for your own shell to evaluate (Command keys excluded).
2. `load` prints it from a backup file (Command keys excluded).
3. `run` puts it in the process environment of the program you selected, and passes a printed key on when the output is a terminal or you add `--raw-output`.
4. `backup` writes it into an `age`-encrypted file.
5. `migrate --undo` writes it back into your startup file as plain text, for a key you moved, after you agree.

**Hidden credentials** (Command scope) never enter `export`, a default `run`, or `load` output. They
are still included by `backup`, and by `run --only` when you name them. `run` adds keys without
removing variables the program inherits and without restricting the program, so choose the smallest
`--only` set, and choose Command when loading at shell startup would reach too many programs.
Changing a key's scope cannot take back values that running programs already hold.

## Restoring from a backup

`restore` and `load` check the whole file before writing anything to Keychain or printing anything.
`restore` never deletes Keychain items or names index entries that are absent from the file, and
reports the outcome of each write. Current `envctl-backup v2` files keep each key's
scope. Keys imported from a zsh `envctl-backup v1` file start as Shell, so review their names and
switch any that need narrower access to Command.

## macOS and Linux

- **macOS** is where you manage keys: Keychain storage, typed entry and `peek`, scope changes, `backup` and `restore`.
- **Linux** can only read a backup, through `load`. It uses no Keychain, manages nothing and writes nothing back to names, scopes or backup records.
- **Linux testing.** Building a Linux binary does not prove it runs. Each release's `linux_amd64` and `linux_arm64` binaries pass a real Linux headless-load test with made-up data before publication, and the release notes list the checksums tested. See [the Linux rehearsal guide](linux-rehearsal.md).

## Release files

Release binaries carry Go's ad-hoc signature and are not notarised by Apple. Their authenticity
rests on GitHub's HTTPS download, the release's `SHA256SUMS` and a byte-for-byte rebuild from the
release tag, which [the release runbook](release.md#reproduce-a-release) describes. The checksums
show that your file matches the published one, not who built it.

## Report a problem

If you suspect envctl has failed to protect something this page says it protects, report it
privately using [the security policy](../SECURITY.md). Never include real keys, private names,
identity files or their contents, or details of a private machine in a report.

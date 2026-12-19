# Everyday use

An app that asks for `API_TOKEN` expects an environment variable with that name. Save the
value once in your Mac’s login Keychain, then decide which programs should receive it.
Replace `API_TOKEN` with the name your app expects and `./my-command` with a program you trust.

## Enter or rotate a credential

```sh
envctl set API_TOKEN
```

A separate terminal opens. For a new key, use ↑ or ↓ to choose its **scope**, press Enter,
then enter the key twice. Bullets mask what you type. You have five minutes for the whole
interaction. Ctrl-C cancels it.

| Choose | When it fits | How a program gets the key |
|---|---|---|
| **Shell** | Several tools need the key and you want to start them normally. | Shell startup can load it automatically. Plain `envctl run` also supplies it. |
| **Command** | A particular program needs the key, even if you run it every day. | Name it in `envctl run --only API_TOKEN -- ./my-command`. It stays out of shell export. |

Shell starts selected. To skip the menu for a new key, use `envctl set API_TOKEN --scope command`
or `envctl set API_TOKEN --scope shell`. To replace a value, run `envctl set API_TOKEN` again
without a scope. The window shows the existing scope and keeps it.

A coding agent runs `envctl ask API_TOKEN` and waits while you use the same window. It can
recommend a scope based on the task. In plain output, `API_TOKEN set` or `API_TOKEN rotated`
with exit zero confirms that envctl verified the write. Seeing the name in a list cannot
confirm a rotation.

## Identify a credential

Run this command in your own terminal:

```sh
envctl peek API_TOKEN
```

For values at least 12 characters long, the fresh terminal shows the first and last four characters
with a fixed ellipsis. Shorter values are refused without showing a fragment. Enter finishes;
Ctrl-C cancels; a five-minute limit applies. The caller receives only `API_TOKEN peeked` after
successful acknowledgement. Never paste the fragment into chat or an agent-visible terminal.

## List names and delivery policy

```sh
envctl list
envctl list --json
```

In a terminal, `list` groups names under Shell and Command. Plain output sorts all names
together. JSON lists all names in `names` and the Command subset in `hidden`. Neither
contains values or fragments.

To change how a saved key is delivered without entering it again, choose one of these commands.

| Goal | Command | Plain receipt |
|---|---|---|
| Keep the key out of future shell exports | `envctl scope API_TOKEN command` | `API_TOKEN command` |
| Include it in future shell exports | `envctl scope API_TOKEN shell` | `API_TOKEN shell` |

Changes affect future delivery. Programs already running may still have the old value.
Command keys remain in encrypted backups but stay out of archive `load` output.

Older scripts can use `envctl hide API_TOKEN` for Command and `envctl unhide API_TOKEN` for
Shell. Their plain receipts are `API_TOKEN hidden` and `API_TOKEN unhidden`. At creation,
`envctl set API_TOKEN --hide` and `envctl ask API_TOKEN --hide` select Command.

## Export in your own shell

For zsh, put this line in your own `~/.zshrc` after envctl is on your `PATH` if every program
and agent you start there may inherit your Shell keys. Open a fresh terminal to use it.

```sh
eval "$(envctl export)"
```

To load one Shell key in the current session, run `eval "$(envctl export --only API_TOKEN)"`
yourself. This leaves other variables already present in the session alone. Running
`envctl export` by itself prints assignments containing values. Keep it out of transcripts
and never ask an agent to run it. Command keys, unknown names and missing Keychain items
are skipped with a warning when explicitly requested.

## Run a command with selected credentials

```sh
envctl run --only API_TOKEN -- ./my-command
envctl run --only API_TOKEN,DATABASE_URL -- ./my-command --verbose
```

The child inherits the existing environment plus the selected values. Without `--only`, envctl adds
all Shell keys. A Command key is added only when its exact name appears in
`--only`. Unknown and Keychain-missing names warn and are skipped; a system read failure stops
before launch.

The child can read its own environment. Choose only a trusted command, never one intended to print
or transmit credentials. Envctl does not scrub inherited values or sandbox the child. After launch,
`run` returns the child's exit status.

## Remove a credential

```sh
envctl remove API_TOKEN
envctl remove API_TOKEN --yes
```

Removal deletes the name from both the Keychain and index. The attended form asks for confirmation.
Use `--yes` only after explicitly approving deletion of that name; `--no-interaction` requires it.
Success prints `API_TOKEN removed`.

## Health and names-only inventory

```sh
envctl doctor
envctl manifest
envctl manifest --output "$HOME/.config/envctl/manifest"
```

Doctor checks Keychain/index consistency, the on-PATH binary and version, the shell export hook and
which names and scopes your backup covers. If there are no Shell keys, a missing hook is healthy. It never repairs state. Backup coverage does not compare values.

Manifest prints sorted `NAME=<configured>` lines, including Command keys. `--output` atomically
writes that names-only inventory to the chosen path.

## Operator skill and agent boundaries

```sh
envctl skill --print
envctl skill --dry-run
envctl skill --yes
```

The embedded skill matches the binary version. It allows names-only inspection, health, inventory,
policy changes, approved removal and carefully selected child execution. It requires direct receipts
and explicit removal approval.

Entry, identification, export and archive operations remain in your terminal. Agents never execute
`backup`, `restore` or `load`, read archive or identity files, or use recipient/identity modes as an
exception. See [the security guide](security.md) and [recovery guide](recovery.md).

## Non-interactive operation and rendering

`--no-interaction` refuses prompts; commands with prior-approval flags still require those flags.
`--no-tui` keeps plain operational output, while `--tui` requests the attended structure. `NO_COLOR`
removes colour only. `ENVCTL_TUI=auto|always|never` and `ENVCTL_DIR` provide environment overrides;
`ENVCTL_SERVICE` selects a Keychain service and `ENVCTL_TERMINAL=auto|ghostty|terminal` selects the
fresh-terminal launcher.

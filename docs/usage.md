# Everyday use

Envctl separates names-only management from the few boundaries that deliver a value. The examples
use synthetic names and a synthetic `./my-command`; substitute your own names and trusted program.

## Enter or rotate a credential

```sh
envctl set API_TOKEN
envctl set API_TOKEN --hide
```

A fresh terminal asks for masked, matching double entry. The value never appears in caller output.
Use `--hide` when creating a credential to keep it out of export and default `run` delivery.
Rotation preserves the existing delivery policy.

An agent can request the same human entry with blocking `ask`:

```sh
envctl ask API_TOKEN
envctl ask API_TOKEN --hide
```

Wait for the direct receipt: `API_TOKEN set` for a new credential or `API_TOKEN rotated` for an
existing one. A missing name in a later list is not proof of rotation, and cancellation is not
success. There is no separate polling workflow.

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

Plain output contains one sorted name per line. JSON contains sorted `names` and `hidden` arrays;
neither form contains values or fragments.

Change policy without reading the value:

```sh
envctl hide API_TOKEN
envctl unhide API_TOKEN
```

Expect `API_TOKEN hidden` or `API_TOKEN unhidden`. Hidden credentials remain available for backup
and explicitly selected `run` delivery, but never enter export, archive `load` output or default
`run` delivery.

## Export in your own shell

```sh
eval "$(envctl export)"
eval "$(envctl export --only API_TOKEN)"
```

Export prints sorted, eval-safe assignments for export-visible credentials. `--only` selects a
comma-separated subset. Hidden, unknown and Keychain-missing selections produce names-only warnings
and are skipped. Exported values are visible to programs and agents running in that shell, so an
agent with unrestricted local execution is outside the names-only isolation claim.

An agent must hand this operation to you, not execute it or ask you to paste the assignments.

## Run a command with selected credentials

```sh
envctl run --only API_TOKEN -- ./my-command
envctl run --only API_TOKEN,DATABASE_URL -- ./my-command --verbose
```

The child inherits the existing environment plus the selected values. Without `--only`, envctl adds
all export-visible credentials. A hidden credential is added only when its exact name appears in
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
backup-name-and-policy coverage. It never repairs state. Backup coverage does not compare values.

Manifest prints sorted `NAME=<configured>` lines, including hidden names. `--output` atomically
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

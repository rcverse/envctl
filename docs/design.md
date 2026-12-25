# envctl — design

Humans judge three surfaces: attended-terminal flows, the freshly spawned terminal used for secret
entry and identification, and the plain printed output consumed by agents and pipes.

## The two output surfaces

- **Plain machine surface:** the byte-stable contract for piped output, explicit opt-outs and agent
  invocation. It provides names-only output, `--json` on names-only commands and stable exit codes,
  including a reserved human-action-required signal. Changes require a matching acceptance-contract
  update.
- **Rendered attended surface:** auto mode requires stdin and stdout to be terminals, with
  `TERM=dumb` and `CI` suppressing structure. `ENVCTL_TUI=auto|always|never` and `--tui`/`--no-tui`
  override detection; `NO_COLOR` suppresses only colour. Forced structure never invents an interactive
  input terminal. This surface may evolve; its shared grammar matters more than a rendering library.

## Design grammar

- The header leads with a small ✦ and bold light-ember `ENVCTL`; muted `/ COMMAND` metadata follows.
  A bold, uncoloured task title sits below, then a blank rule.
- Lead with the outcome. Group related names or paths under a heading, omit empty groups and put
  suggested commands on separate lines so they can be copied.
- Small content emblems mark body sections without implying numbered procedures: ◇ for credentials,
  ✎ for value entry, ↻ for confirmation, ▤ for plans and reference, ⇩ for installation targets and
  ◈ for permitted fragments. A ✧ section marks a distinct result.
- Message kinds are ok, warn, fail and info: ✓, ⚠, ✗ and • respectively, one line each, with words
  and icons carrying the meaning without colour.
- The light, low-saturation Japanese-inspired palette uses light ember for the primary heading, pale
  wasurenagusa blue for emblems and input accents, pale matcha for success, pale kinako for warnings,
  soft coral for failures and warm sumi for metadata. Basic-colour and no-colour forms retain the
  same hierarchy.
- Wizard-shaped flows validate, plan, confirm, apply and summarise, with idempotent re-runs. `set`
  double-prompts and distinguishes storing a credential from rotating one. `restore` shows the full
  plan before conflict choices and the resolved plan before applying. It names stored-value
  differences and delivery settings where they matter, counts additions apart from updates, and
  reports credential-list updates separately from changes to stored values. Fault wording such as
  "Keychain value missing" is kept for faults; a key new to the Mac reads "not on this Mac". `backup` reports the archive path, source service and
  whether it covered the full list or a selection. `skill` shows each destination and its action,
  and reports earlier successes if another destination fails.

`migrate` is the one choosing screen in the caller's own terminal: a list with ↑↓ to go, Space to tick, S for
scope and Enter for the next step. What envctl leaves alone is listed above it, each with its place and the
reason. Two yes-or-no questions follow, one for the copy and one for the removal, where anything but `y`
means no. A name appears only where it cannot be part of a value; otherwise the line number stands alone.
The result says which keys moved, which stayed and where, and gives the way back. A suggested command ends
its line, because the renderer colours to the end of it.

A small standard-library line renderer composes caller output. The fresh-terminal scripts use the
same grammar and palette, and always render structure because they are themselves human terminals.

The attended list leads with the count and groups names under Shell and Command, omitting empty
groups. Doctor separates scope counts from startup-hook detection and groups findings by Keychain
and credential list, installation and shell setup, and backup coverage. Delivery warnings give the name and reason on stderr so shell assignments and
child output retain their own streams. Removal names the credential and both stores in the caller's
confirmation prompt. Success gets a separate receipt after reconciliation. `--no-interaction`
suppresses prompts, and supported operations can proceed with explicit `--yes`.

## The user's own terminal

The freshly spawned terminal window is the trust signal. It is visibly the user's own terminal,
frontmost and running only the entry or identification prompt. Entry is masked, and the prompt names
its subject. First entry begins at a vertical Delivery scope menu with Shell selected. The
`>` marker and highlight move together across the selected row, and command examples use an
accent colour. An explicit scope or rotation goes directly to the value prompt with the scope
displayed. The entry window resolves independently after five minutes and rejects unsupported
input without echoing it. `set`, `ask` and `peek` prefer Ghostty and fall back to Terminal.app;
`ENVCTL_TERMINAL=ghostty` or `terminal` selects either explicitly without storing a preference. Entry
values and identification fragments travel through a private, memory-only Unix socket, never a
regular file. The attended receipt says whether envctl stored or rotated the credential. On the
plain surface, `set` and first-time `ask` print `NAME set`, and an `ask` rotation prints
`NAME rotated`. Envctl owns masked age passphrase entry in the calling real terminal: backup
confirms it twice, restore and load ask once, and each has a five-minute limit. Passphrases go
directly to in-process age; cancellation, mismatch and timeout produce operation-specific receipts
without creating an archive, changing state or loading values.

`peek NAME` displays exactly the first and last four characters of values at least 12 characters
long, separated by a fixed ellipsis. Shorter values show only a plain refusal. Enter finishes,
Ctrl-C cancels, and a five-minute limit applies; each resolution clears the display and scrollback.
Successful acknowledgement gives the caller a receipt (`NAME peeked` on the plain surface). The
generated script and status files contain only names and outcomes; the fragment arrives through the
private socket and is never embedded in them. Clearing removes the fragment from the terminal
display and scrollback, but cannot erase captures made by terminal logging or other software outside
envctl's control. The full value
and redacted fragment stay within the human terminal boundary, and `peek` has no full-value mode.

## The agent experience

`ask` blocks while the user types in their own terminal, then returns a names-only completion. The
user receives a clear receipt of what changed. The agent relies on the direct `NAME set` or
`NAME rotated` result rather than watching the names index or polling a separate workflow.

The bundled operator skill is version-matched to the CLI. It teaches names-only management and
human-entry requests. Before opening the entry window, the agent recommends a scope from the
user’s task, explains what the labels mean and says what to press. It leaves the choice to the user
and resumes only after verified storage. If a program prints a key, the agent stops, names the key
without its value, suggests replacing it, and keeps that program from running with a key until it
stops printing one. It reminds the user about an old copy they mentioned and leaves the clean-up to
them. Agents may run `doctor` and
`manifest`; archive creation, restoration and loading remain human-operated, including recipient and
identity modes.

## Value boundaries

Full values are never logged or committed. They cross the output boundary only through
`export`-into-eval, explicit archive `load` stdout, the selected `run` child environment and
age-encrypted backup archives, and through `migrate --undo`, which writes a moved key back into the
user's startup file after they agree. `peek` displays only a short prefix and suffix in the user's own
terminal. Every other surface is names-only.

The documentation plainly states what envctl does not protect: an agent with local execution in an
exported shell can read exported values.

## Public documentation

Every page has one reader and answers one question. A page opens with what that reader came to do or
decide, and background follows. A new page is added when a reader’s need has no home.

| Page | Reader | Question |
|---|---|---|
| [Website](../site/index.html) | Someone who has just heard of envctl | What is it, and would it help me? |
| [README](../README.md) | Someone deciding on GitHub | What does it do, how do I start, and where does it stop? |
| [Install](install.md) | Someone installing another way, updating or removing | How do I get envctl onto, up to date on, or off this machine? |
| [Agent setup](agent-setup.md) | Someone who works with a coding agent | How do I get my agent to use envctl, and what will it do? |
| [For agents](for-agents.md) | The coding agent | How do I set envctl up for this person without touching a value? |
| [Everyday use](usage.md) | Someone with envctl installed | How do I add, use, check, change or remove a key? |
| [Back up and move](recovery.md) | Someone protecting or moving their keys | How do I back up, restore on another Mac, or load keys on Linux? |
| [Troubleshooting](troubleshooting.md) | Someone stuck | What does this message mean, and what do I do? |
| [Security](security.md) | Someone deciding how far to trust it | What can still read my keys, and what must I protect myself? |

The website and the README share one headline, one description, one install command and one agent
message. The guides repeat the ones they need, and tests compare every copy. User pages say *key*; *credential* appears where envctl
prints it. The [website design](website-design.md) covers the look they share. Release and cutover runbooks
separate evidence gates, ordered human steps, rollback and owner decisions so preparation never reads as
permission to publish or replace the installed product.

The public documentation presents the clean working repository as the sole source for continuing
development. Its manifest and provenance checks are maintainer evidence, not publication permission.
The earlier repository's archived deltas, review records and private history audit remain in the
private archive and are not linked as public product documentation.

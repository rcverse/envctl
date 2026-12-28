# envctl — product

## Problem and users

Some keys belong to a person and not to a project: the ones that their own scripts, command-line tools and coding agent
use. Those have no natural home, so they end up in `~/.zshrc`, a note or an old chat, and a new Mac means collecting them all
again. envctl is **one place for the keys that are yours, across your scripts, tools and Macs**. A project's own keys can stay
in its `.env` file, which is their normal place.

One place is not one key for everything. Separate keys show what each project spends, and one can be cancelled without breaking
the others. `scan` helps someone who has pasted one key into several projects, and it is not the reason to use envctl.

Coding agents run much of this work, so they manage keys by name, and envctl's own workflow does not show them values. That
prevents accidental copies. It does not control who uses a key, and it is not the main reason to use envctl.

The primary user is an individual who works with coding agents daily. Because the agent runs most
commands, envctl is for ordinary users as well as terminal experts, so its screens explain themselves in
everyday words. The product is public and built for individual use. The agent workflow handles credential names. Headless
Linux machines, VMs and containers are read-only consumers.

**Manage keys with your agent by name.** Human secret entry in
the user's own terminal is a first-class primitive. The product differentiates through its complete
entry, management, delivery and recovery workflow with clear defaults; it does not claim that this
feature combination is unique.

The riskiest assumption is that enough people have keys of their own, spread over scripts, tools and notes, to want
one place for them. The next is that they will type a key themselves instead of handing it to a vault or an agent.
Neither has been tested with people outside the project.

## Current implementation

The Go binary provides credential entry, identification, policy changes, removal and selective delivery on macOS.
`set NAME` collects masked entry in the terminal the user runs it in, and `ask NAME` in a fresh Ghostty window, with Terminal.app as fallback. Both ask the
same questions. For a first entry, the user chooses Shell or Command, where Command is selected: a key reaches only the programs
the user names it for unless they choose otherwise. An explicit `--scope` chooses the setting before entry. Rotation
preserves it. The user pastes or types the value once, sees how many characters arrived, and saves with Enter or
starts again. Text pasted before the scope is chosen is dropped, and the page says what to do first. `ask` blocks
until verified storage, then prints `NAME set` or `NAME rotated` in plain mode. `peek NAME` shows only the first and
last four characters of values at least 12 characters long and clears the window on acknowledgement, cancellation or
timeout. Successful acknowledgement prints `NAME peeked` to the caller in plain mode.

`set` hides typing before its first question and gives the terminal back at every end. Commands that were pasted together with it then run, unless the user cancels: a
cancel ends `set` as Ctrl-C ends any command, with exit code 130. On the
plain surface, without a terminal of its own, as a background job or in front of a very long list of commands, it opens the window.

While a window is open, the terminal where the user started `ask` or `peek` hides and drops what is typed there, and says so
once. A key pasted into the wrong window is neither shown nor passed to the shell. Ctrl-C and Ctrl-Z work there as usual, and the
terminal's settings come back at every end except a forced kill. When an agent started the command, that terminal is the agent's, and envctl leaves it alone.

`envctl` alone, in the user's own terminal, shows how many keys are in the Keychain, what needs attention and what to do next. The
findings are doctor's, so the two never disagree, and each stands with its repair first in a menu that starts the ordinary command.
What cannot work yet is not offered. With no keys it offers the four ways to begin. It claims about the last backup only what the
record holds, because envctl cannot see whether the file is still there. Anywhere else, `envctl` prints the first help page: every
command once, in everyday words, with the full reference in `envctl help all`. A mistyped command is answered with
the nearest one, which is never run.

Attended `list` groups names by scope. Plain `list` prints sorted names, and the sorted
`hidden` array in `list --json` identifies Command keys. `scope NAME shell|command` changes
the setting without reading the value. The `hide` and `unhide` commands remain available. `remove NAME` reconciles the
Keychain and index after confirmation or explicit `--yes`. `skill` prints, previews or installs
the bundled operator skill. Installation requires confirmation or `--yes` when there are changes,
and replacing a differing copy also requires `--force`. `--version` reports the binary's version,
which matches the skill metadata. `--no-interaction` refuses commands that would prompt.

`export` prints sorted, eval-safe assignments for Shell keys. `--only` restricts the selection. Plain `run` delivers
Shell keys to a child command. `run --only` selects keys of either scope by name, and `--only API_KEY=SHOP_API_KEY`
supplies a saved key under the name a program expects. The child inherits its environment with selected values
added. Missing selections are skipped with names-only warnings, and a system read failure interrupts delivery before
export output or child launch.

When a program started with `run` prints a key and the output is not a terminal, the reader sees `[NAME masked]`
and a final note names the key. This covers the keys `run` supplied and saved keys the program inherited, and it goes on
for a program left running after `run` returns. Output to a terminal is untouched, so an agent that runs envctl in a
terminal of its own sees what a person would. `--raw-output` passes everything on for one command.
Masking catches accidents: it leaves values under 8 characters and changed forms such as base64, and it cannot stop a
program from sending a key elsewhere.

`backup` encrypts a consistent full or selected snapshot with in-process age, using either a masked,
double-confirmed passphrase or age recipients, classic or post-quantum but one kind per archive. The
masked prompt edits with the terminal's own keys exactly as `age`'s prompt does, so a passphrase made
at one opens at the other. It atomically writes a mode-0600 archive and stamps
its exact name-and-policy coverage. `restore` accepts Go v2 and zsh v1 archives, validates the whole
archive before writes, prints a names-only plan and resolves value or policy conflicts through
explicit selections or a keep-first attended menu. Per-item verified writes, never-delete behaviour
and truthful partial-failure reports make retries safe. These archive commands are human-operated.

`migrate` moves keys out of the user's zsh startup files, in their own terminal. It reads those files and
the personal files they load by name, without running them. The user ticks keys and chooses scopes on
one screen, then agrees separately to the copy and to the removal of the old lines. A line goes only when
the Keychain holds that exact value, and a names-only note takes its place, so `--undo` can put it back
as plain text. envctl adds its loading line to `~/.zshrc` when a moved Shell key needs it. A key stays
where it is, with the reason, when a line is not plain, when another line may change it, or when the
running terminal shows that the files do more with it than envctl can read. The next run, in a new
terminal, says whether the moved keys load there.

`scan [FOLDER]` finds the user's own keys in their projects, in their own terminal. It reads the files named `.env` or
`.env.something` under a folder the user names, and groups the keys by exact value. A key whose value stands in two or more
projects is probably the user's own, so it is ticked; the keys of one project wait behind a key press. All worktrees of a
repository count as one project. After one yes, envctl saves each chosen key once, on Command unless the user changes it, and
checks the saved copy. For every key it holds, it lists each file and line that still has the value. It changes nothing in the
projects, and shows how to test a program without the old line before the user deletes it. A line that programs read in
different ways is named and never used. A name that envctl holds with another value keeps envctl's own.

`doctor` checks Keychain/index consistency, installation, shell-hook configuration and backup coverage without
repairing state. Reads work where envctl's folder cannot be written, as in Claude Code's sandbox. `manifest` prints
or atomically writes a sorted names-only inventory. `load` reads an archive on macOS or Linux without Keychain or
write-back and emits only export-visible records. After a successful change, envctl warns when the last backup no
longer covers the current names and scopes, or holds an older value for a key that envctl has replaced since.

The first public release, v0.5.0, is published at [rcverse/envctl](https://github.com/rcverse/envctl).
Mac users install it with `brew install rcverse/tap/envctl` or build from source. The owner’s
daily installation uses Homebrew. `envctl skill` supplies the copy bundled with the binary,
and `npx skills` follows the published repository. The source starts at `main.go`, with product
logic organised by responsibility under `internal/`.

The public pages are a one-page website in `site/`, served at
`https://rcverse.github.io/envctl/`, the README, and one guide for each reader’s question. The README is complete
for a reader who never opens the website: it opens on installing, then shows envctl with an agent and in a terminal.
The website tells one story, from a first key that an agent asks for to a new Mac, and leaves the detail to the guides.
`docs/README.md` lists the guides in the order a new user needs them, and the
[page map](design.md#public-documentation) gives each page’s reader. All of them, the screens, help and the words the skill gives
an agent follow [one rule for words](design.md#words-for-the-reader): each sentence says who does what, for someone who has never set up a
secrets manager. The website plays one conversation with an agent
beside what happens on the user’s Mac, and tests hold envctl’s output, commands and flags on it to the real ones. A GitHub
workflow checks and publishes it from `main`.

The public repository has an independent Git root. The private development archive is kept
separately. The release workflow checks and reproduces candidates, then stages a draft for
the owner’s approval. Native Linux rehearsals exercise the verified bytes on amd64 and arm64.
The private acceptance scan checks known identifiers alongside the public generic scans.
See the [release runbook](maintainers/release.md) for the gates, and the [cutover runbook](maintainers/cutover.md) for
replacing an old zsh `envctl`.

On a terminal, one run is one page with one title, whatever happens after it. Lists are columns, and a plan
says in words what will happen to each thing. A blank line always means that a new section starts. Restore shows how the backup compares with this Mac, asks about
each key that differs, then shows what will happen to every key before the final question. After a yes, a
screen adds only what is new and names what failed. The caller's terminal says when a window has opened.
[Design](design.md#design-grammar) holds the page's rules, and a test holds every command's screens to them. Rendering auto-detects real input and output
terminals. `ENVCTL_TUI` and `--tui`/`--no-tui` override it, while `NO_COLOR` removes colour without
removing structure. Fresh entry and peek windows always render their structure. Plain, JSON,
export and agent output remains byte-stable.

Credentials use non-empty, single-line printable ASCII values of up to about 4,000 characters and shell-style names. The Keychain tool
runs the rest of a longer command as another one, so envctl refuses such a value before the tool starts. Keychain writes
are read-back verified before the index updates. A failed comparison, read-back or index write
triggers rollback and a names-only failure. The index stores names and delivery flags at mode 0600.
Reads accept legacy state, and the first successful credential or policy write migrates every
legacy name as export-visible. Entry values and `peek` fragments cross the terminal boundary
through memory-only IPC. The public CLI has no secret-bearing flag, environment variable or stdin
mode.

The wider workflow below is product direction; features not named as current remain forthcoming.

## What it is

- A macOS personal secrets CLI. The login Keychain stores API keys, access tokens, passwords and
  connection strings.
- Human-only secret entry in a freshly spawned user terminal through `ask`.
- Agent-operable, names-only management, with blocking `ask` and a bundled, version-matched operator
  skill. The CLI can print the skill, preview installation, install it to an agent's skill home and
  replace a differing copy only on explicit force.
- Shell scope for startup export when configured, Command scope for delivery by name, and
  explicit selection through `run --only`.
- Human-only `peek NAME`: a short prefix and suffix in a freshly spawned user terminal, so the user
  can identify a credential. The caller receives only completion or cancellation. Redacted fragments
  stay out of caller output, JSON, logs and the operator skill. There is no full-value `peek` mode.
- Human-only `migrate` for keys already written in zsh startup files, with `--undo`.
- Human-only `scan` for the user's own keys in the `.env` files of a folder they name. It reads and never writes.
- Age-encrypted backup and restore, with whole-archive validation before writes and conflict stops.
- One binary for macOS management and headless Linux consumption of recipient-encrypted archives.
  The Mac remains the source of truth; consumers never write back.

## What it is not

- Not a team or cloud vault, and no sync automation.
- No `get`, `reveal` or full-value display. No values or redacted fragments in JSON. No flag or
  environment variable accepts a secret value. No value-brokering MCP server.
- Not a signed macOS app, now or later. A Touch ID lock that macOS itself enforces needs an app-like bundle, and envctl is
  a command-line tool. Signing the binary for downloads is a separate matter, in the [deferrals](deferrals.md).
- Not a guard that asks before a key is used, with Touch ID or without. `security` would still give the key out, people learn to
  approve such questions without reading them, and the question would look like a lock.
- Not a sandbox. An agent launched from an exported shell inherits exported values; `run --only`
  selects which saved keys to add, and Command keys stay out of startup export.
- Not a manager of project environments. envctl holds the user's personal keys, and a project's `.env` file belongs to the
  project. envctl reads a project's `.env` only when the user asks it to, to find their own keys. It never changes the file, and
  never runs a project from it. It does not load keys when a folder is entered.
- Not for SSH keys or file-shaped secrets. `ssh-agent` owns SSH keys.
- No namespaces or groups.
- Not a Linux or Windows management tool; Linux only consumes archives.
- No zsh envctl development. The zsh product is retired: its repository is archived as `envctl-zsh`,
  and its tool and checkout stay on disk only as a way back.

## Stack

- Go, built as one binary and developed in small end-to-end slices.
- `/usr/bin/security` behind a narrow internal Keychain interface. This avoids the code-signing and
  access-control upgrade prompts associated with direct Security-framework calls while leaving a
  later native implementation possible.
- In-process age encryption through `filippo.io/age`, so passphrases do not cross a process boundary.
- macOS for management; the same binary consumes archives on Linux.
- Reproduce and enhance the zsh product's workflow from Go's perspective rather than copying its
  architecture.

## Architecture

- **CLI binary:** the single product artifact and only writer. It embeds the operator skill.
- **macOS login Keychain:** the store of record, using service `envctl` and the credential name as
  account, reached only through the security-subprocess interface.
- **Local state directory:** the names-and-policy index, the backup stamp and the value changes. It contains
  names, flags and times, never values.
- **Output reader:** a second envctl process that `run` starts when output has to be masked. It takes the values
  through a private pipe and stays while anything can still write to that output.
- **Age-encrypted archives:** the portability channel for recovery and read-only headless consumers.
- **Terminal launcher:** owns secret entry and `peek`, with a detection chain and Terminal.app as the
  floor. It spawns a fresh, frontmost user terminal on macOS.
- **Output surfaces:** a byte-stable machine surface for pipes and agents, and a rendered attended
  surface in which one page per run owns the title, spacing, columns and wrapping. The two surfaces share
  command logic without sharing presentation bytes or, for errors, words.

The agent surface is names-only apart from blocking human-action requests. Secret entry, `peek` and
passphrases happen only in the user's real terminal. Archives are validated whole before any write.

## Core entities

- **Credential:** a named secret whose value lives only in the Keychain. Its delivery scope controls
  shell export and default command delivery. Either scope supports explicit selection through
  `run --only NAME`.
- **Names/policy index:** names and delivery flags, never values; it provides the enumeration that
  `security` cannot provide.
- **Backup archive:** one age-encrypted file covering a full or selected name set.
- **Backup stamp:** the archive time and a fingerprint of covered names and delivery policies, so
  name or policy drift reads as staleness.
- **Value changes:** when envctl last saved a different value for each name, so a backup made before then reads
  as stale. A value changed outside envctl is not seen.
- **Operator skill:** a version-matched artifact bundled with the CLI.
- **Manifest:** a committed, names-only inventory; user state, not product state.

The index references Keychain items by name and holds their delivery flags. An archive covers a name
set, and the stamp fingerprints that name-and-policy set. The skill matches the CLI version that ships it.

## Success and limits

Release readiness requires synthetic conformance evidence against the zsh acceptance contract, a
clean working repository and artifacts with no private development history, verified private-history
disposition, reproducible candidates and real Linux runtime evidence. Product-level success is the
owner choosing envctl over the zsh tool. Public adoption targets do not guide the initial direction.

Honest-limits documentation is part of the public product. Names-only management and separate human
entry do not isolate secrets from an agent with unrestricted local execution in an exported shell.

# envctl — product

## Problem and users

Personal secrets leak into plaintext dotfiles, command lines and process listings. Coding agents
increasingly operate in the credential loop, so envctl gives them a management workflow without
giving them secret values.

The primary user is an individual developer who works with coding agents daily. The product is
public, but single-user rather than a team vault. Agents are operators, never readers. Headless
Linux machines, VMs and containers are read-only consumers.

The core bet is: **the secrets CLI your agent can operate but never read**. Human secret entry in
the user's own terminal is a first-class primitive. The product differentiates through its complete
entry, management, delivery and recovery workflow with clear defaults; it does not claim that this
feature combination is unique.

The riskiest assumption is that developers will adopt human-in-the-loop entry instead of handing
values directly to a vault or agent.

## Current implementation

The Go binary provides credential entry, identification, policy changes, removal and selective
delivery on macOS. `set NAME` and `ask NAME` collect masked, matching entry in a fresh Ghostty
window, with Terminal.app as fallback. Either command can create a hidden credential with
`--hide`. Rotation preserves its delivery policy. `ask` blocks until verified storage, then
prints `NAME set` or `NAME rotated` in plain mode. `peek NAME` shows only the first and last four
characters of values at least 12 characters long and clears the window on acknowledgement,
cancellation or timeout. Successful acknowledgement prints `NAME peeked` to the caller in plain mode.

`list` prints sorted names, and `list --json` includes a sorted `hidden` array. `hide NAME` and
`unhide NAME` change delivery policy without reading the value. `remove NAME` reconciles the
Keychain and index after confirmation or explicit `--yes`. `skill` prints, previews or installs
the bundled operator skill. Installation requires confirmation or `--yes` when there are changes,
and replacing a differing copy also requires `--force`. `--version` reports the binary's version,
which matches the skill metadata. `--no-interaction` refuses commands that would prompt.

`export` prints sorted, eval-safe assignments for export-visible credentials. `--only` restricts
the selection. `run` delivers export-visible credentials to a child command by default and can
deliver hidden credentials through explicit `--only` selection. The child inherits its environment
with selected values added. Missing selections are skipped with names-only warnings, and a system
read failure interrupts delivery before export output or child launch.

`backup` encrypts a consistent full or selected snapshot with in-process age, using either a masked,
double-confirmed passphrase or age recipients, classic or post-quantum but one kind per archive. The
masked prompt edits with the terminal's own keys exactly as `age`'s prompt does, so a passphrase made
at one opens at the other. It atomically writes a mode-0600 archive and stamps
its exact name-and-policy coverage. `restore` accepts Go v2 and zsh v1 archives, validates the whole
archive before writes, prints a names-only plan and resolves value or policy conflicts through
explicit selections or a keep-first attended menu. Per-item verified writes, never-delete behaviour
and truthful partial-failure reports make retries safe. These archive commands are human-operated.

`doctor` checks Keychain/index consistency, installation, shell-hook configuration and backup
coverage without repairing state. `manifest` prints or atomically writes a sorted names-only
inventory. `load` reads an archive on macOS or Linux without Keychain or write-back and emits only
export-visible records. Successful credential or policy mutations warn when an existing backup no
longer covers the current name-and-policy set.

Development version 0.4.1 carries a version-matched operator skill and public source-installation,
lifecycle, recovery and security guides. Installation rechecks every skill target before replacement,
stages replacements privately and preserves prior targets through failed replacement or rollback.
Reproducible macOS/Linux candidates cover amd64 and arm64 with SHA-256 manifests. A real Linux arm64
headless-load rehearsal passed with synthetic fixtures on the 0.4.0 candidate. Since the 2026-12-14
cutover the owner's daily envctl is the Go version, upgraded the same day to this 0.4.1 build;
release acceptance and publication remain separate owner decisions.

Development uses a clean working repository formed from an explicit approved file set under one
initial root commit. The earlier repository remains intact as a private archive, with no continuing
synchronisation. The public repository carries generic private-path, key and token scans; the private
migration and acceptance checks additionally cover known personal and historical identifiers without
shipping their literal or encoded forms. No remote, push or publication has occurred.

Attended output leads with the outcome and groups names, paths and next steps. Restore presents
the full plan before asking about conflicts and separates credential-list updates from changes to
stored values. Doctor groups findings by what it checked. Backup and skill receipts distinguish
completed work from coverage or installation failures. The ENVCTL-led hierarchy uses light
Japanese-inspired colours and content emblems. Rendering auto-detects real input and output
terminals. `ENVCTL_TUI` and `--tui`/`--no-tui` override it, while `NO_COLOR` removes colour without
removing structure. Fresh entry and peek windows always render their structure. Plain, JSON,
export and agent output remains byte-stable.

Credentials use non-empty, single-line printable ASCII values and shell-style names. Keychain writes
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
- Shell startup export by default, a per-key hide-from-export flag and least-exposure injection
  through `run --only`.
- Human-only `peek NAME`: a short prefix and suffix in a freshly spawned user terminal, so the user
  can identify a credential. The caller receives only completion or cancellation. Redacted fragments
  stay out of caller output, JSON, logs and the operator skill. There is no full-value `peek` mode.
- Age-encrypted backup and restore, with whole-archive validation before writes and conflict stops.
- One binary for macOS management and headless Linux consumption of recipient-encrypted archives.
  The Mac remains the source of truth; consumers never write back.

## What it is not

- Not a team or cloud vault, and no sync automation.
- No `get`, `reveal` or full-value display. No values or redacted fragments in JSON. No flag or
  environment variable accepts a secret value. No value-brokering MCP server.
- Not a sandbox. An agent launched from an exported shell inherits exported values; `run --only`
  reduces exposure at use time, and hidden names never enter startup export.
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
- **Local state directory:** the names-and-policy index and backup stamp. It contains names and
  flags, never values.
- **Age-encrypted archives:** the portability channel for recovery and read-only headless consumers.
- **Terminal launcher:** owns secret entry and `peek`, with a detection chain and Terminal.app as the
  floor. It spawns a fresh, frontmost user terminal on macOS.
- **Output surfaces:** a byte-stable machine surface for pipes and agents, and a rendered attended
  surface composed by a small standard-library line renderer. The two surfaces share command logic
  without sharing presentation bytes.

The agent surface is names-only apart from blocking human-action requests. Secret entry, `peek` and
passphrases happen only in the user's real terminal. Archives are validated whole before any write.

## Core entities

- **Credential:** a named secret whose value lives only in the Keychain. Its delivery flag controls
  startup export and can change at any time. A hidden credential remains available to explicit
  `run --only NAME` injection.
- **Names/policy index:** names and delivery flags, never values; it provides the enumeration that
  `security` cannot provide.
- **Backup archive:** one age-encrypted file covering a full or selected name set.
- **Backup stamp:** the archive time and a fingerprint of covered names and delivery policies, so
  name or policy drift reads as staleness. Value rotation does not change this fingerprint.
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

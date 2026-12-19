# Security and threat model

envctl is **not a sandbox**. Its purpose is narrower: a cooperating coding agent can manage credentials by name without envctl returning their values, while secret entry and identification stay in your own terminal. The bundled operator skill is part of that trust contract; an agent that ignores the skill or runs with unrestricted local execution can reach boundaries envctl does not control.

## Dangerous misunderstandings

Before relying on envctl in daily work, check these five common traps:

1. **"Using envctl stops my coding agent from reading my secrets."**
   False if the agent runs inside a shell where you ran `eval "$(envctl export)"`, or has unrestricted local execution on your Mac (where same-user tools can query Keychain or read files on disk). Choose Command scope and use `run --only` to limit which keys envctl adds. Restrict the agent’s execution separately.
2. **"`envctl run --only` isolates the child command."**
   False. `run --only` controls only which envctl credentials are added to the child's process environment. The child still inherits your existing shell environment, can read any value it receives, and can print or transmit it. Process environments may also be visible to same-user inspection, crash reports, and debugging tools.
3. **"A green `envctl doctor` check means my rotated secrets are backed up."**
   False. The backup stamp records archive time and a fingerprint of names and delivery policies—**values are not checked**. Rotating a secret without changing its name or policy leaves the stamp clean.
4. **"Closing the `peek` window erases every trace."**
   False. envctl clears the fresh terminal display and scrollback on Enter, Ctrl-C, or timeout, but cannot erase terminal logging, screen capture, or accessibility recording outside envctl's control. Treat any terminal capture as value-bearing.
5. **"Non-interactive `--recipient` and `--identity` flags are for agents."**
   False. Recipient and identity modes serve unattended human backups and headless Linux `load` workflows. Agents never execute `backup`, `restore`, or `load`, and never read, copy, or transmit archive or identity files.

## Where secrets live and how they move

### Stored state and names-only metadata

- **macOS Keychain (values):** Credential values are stored in the login Keychain under the selected service (`ENVCTL_SERVICE`, defaulting to `envctl`) and credential name. Keychain writes are read-back verified before the index changes.
- **Local state (`~/.config/envctl` or `ENVCTL_DIR`):** The index stores only **names and delivery policies** (`export` for Shell or `hidden` for Command), never values or redacted fragments. The backup stamp holds the archive timestamp and a fingerprint of that name-and-policy set. Keep test `ENVCTL_DIR` and `ENVCTL_SERVICE` values separate from live state, and treat names-only files (`index`, `manifest`, `doctor` output) as private because names alone can reveal infrastructure.
- **Value constraints:** Values must be non-empty, single-line printable ASCII. envctl does not accept multiline, non-ASCII, binary, or file-shaped secrets, has no full-value display, and accepts no secret-bearing CLI flag, environment variable, or stdin mode.

### Fresh-terminal entry and `peek`

`set` and `ask` collect masked, matching double entry in a freshly spawned Ghostty or Terminal.app window. The entered value travels back to envctl over a private, **memory-only** Unix socket—never a regular file.

`peek` displays only the first four and last four characters of values at least 12 characters long in a fresh terminal; shorter values are refused without showing any fragment. The fragment uses the same **memory-only** socket, while caller output receives only a names-only completion receipt.

### The four value exit boundaries

Full secret values leave envctl only through these four doors:

1. `export` stdout, normally evaluated by your own shell (excludes hidden credentials).
2. `load` stdout from an encrypted archive (excludes hidden credentials).
3. The selected `run` child process environment.
4. Age-encrypted `backup` archives.

**Hidden credentials** (Command scope) never enter `export`, default `run` delivery, or archive `load` output. They remain available to `backup` and to `run --only` when you explicitly name them. Because `run` adds credentials without scrubbing inherited variables or restricting the child, choose the smallest `--only` set and choose Command when shell startup would reach too many programs. Switching scope cannot revoke values already inherited by running processes.

## Archive, passphrase, and identity custody

- **In-process encryption:** `backup`, `restore`, and `load` use in-process `filippo.io/age`. No passphrase or external `age` binary crosses a process-command boundary. Passphrases are entered masked in the real calling terminal (twice for `backup`, once for `restore` and `load`).
- **Archive custody:** `backup` writes archives atomically with `mode 0600`. `restore` and `load` validate the whole archive before any Keychain write or stdout output. Passphrase strength and recipient selection determine who can decrypt an archive; envctl cannot recover a forgotten passphrase or replace a lost recipient identity.
- **Identity files:** Keep age identity files private with restricted permissions, separate from encrypted archives, and out of agent reach.
- **Restore semantics:** `restore` never deletes Keychain or index entries absent from the archive and reports per-item write outcomes truthfully. Go `envctl-backup v2` archives preserve delivery policy; imported zsh `envctl-backup v1` records start with Shell scope. Review their names and switch any that need narrower access to Command.

## Platform boundary: macOS vs Linux

- **macOS** is the management platform: Keychain storage, fresh-terminal entry and `peek`, policy changes, `backup`, and `restore`.
- **Linux** is a read-only archive consumer through `load`: no Keychain dependency, no management backend, and no write-back to names, delivery policies, or backup stamps.
- **Linux runtime evidence:** Cross-compiling a Linux binary is not runtime proof. Each release's `linux_amd64` and `linux_arm64` binaries pass the real Linux headless-load rehearsal with synthetic fixtures before publication, and the release notes list the checksums rehearsed. See [the Linux rehearsal guide](linux-rehearsal.md).
- **Release binaries:** Release binaries carry Go's ad-hoc signature and are not Apple-notarised. Their authenticity rests on GitHub's HTTPS download, the release's `SHA256SUMS` and a byte-for-byte rebuild from the release tag, which [the release runbook](release.md#reproduce-a-release) describes. The checksums prove identity with the published files, not who built them.

## Boundary summary

| Threat or capability | Protected by envctl? | Why / owner control |
| --- | --- | --- |
| Secret values in CLI args, flags, logs, or JSON | **Yes** | Names-only CLI output; memory-only socket for entry and `peek` |
| Hidden keys leaking into shell `export` or `load` | **Yes** | Never enter `export` or `load`; only explicit `run --only NAME` injects them |
| Agent running in an exported shell or with local execution | **No** | Outside the sandbox boundary; avoid `export` or restrict the agent shell |
| Malicious child command printing or exfiltrating `run` env | **No** | Child commands can read their own process environment |
| Terminal logging, screen recording, or accessibility capture | **No** | Clearing scrollback cannot erase software outside envctl |
| Compromised Keychain, weak passphrase, or stolen identity | **No** | Protect your Mac account, passphrases, and identity files |
| Team access control, cloud sync, value history, auto-backup | **No** | Single-user local tool; not a team vault |

Report suspected boundary failures privately using [the security policy](../SECURITY.md). Never include real credentials, private names, identity material, or private-machine details in a report.

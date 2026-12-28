# Deferrals

Each decision is parked deliberately and has a due moment.

- **Terminal auto-detection and stored preference** — detection beyond Ghostty and Terminal.app and
  a persistent launcher preference. Due: the first delta that broadens terminal support.
- **cgo native Keychain access** — direct Security-framework calls. Due: if prompting or performance
  demands it, or store-native enumeration becomes worth the signing and access-control complexity.
- **Arbitrary secret-value formats** — multiline, non-ASCII or binary values. Version 1 keeps the
  printable-ASCII, single-line rule, so `peek` measures its character boundary in bytes; out-of-band
  non-ASCII Keychain writes are outside that contract. Due: when a real credential violates that rule.
- **Rotation of historical exposures** — the clean-repository migration neither inspects nor rotates
  real credentials and does not establish that any historical exposure is inactive. Due: before
  anyone treats a historical exposure as remediated.
- **MCP URL elicitation** — whether envctl should expose this sensitive-interaction flow. Due: when
  MCP client support is common. A value-brokering MCP server remains excluded.
- **Linux management backend** — management remains macOS-only; Linux consumes archives. Due: if
  managing secrets from Linux becomes a real need.
- **Windows** — a third platform and launcher backend. Due: after Linux consumption proves itself,
  or on real demand.
- **`wait` as a separate command** — superseded by blocking `ask`. Due: only if a polling pattern
  reappears where `ask` does not cover it.
- **`envctl init` onboarding** — proposed but not approved. Due: when external users encounter setup
  friction.
- **Key history** — no value history. Due: if rotation forensics become a need.
- **Scheduled auto-backup** — no automation touches export or backup. Due: if stale-backup reminders
  prove insufficient.
- **Standing TUI browser (`envctl tui`)** — a persistent management view. Due: if the home page
  leaves the owner wanting one.
- **Palette and theme configurability** — Due: when someone can read neither the colours for a dark
  background nor those for a light one.

## Your keys in one place

- **Removing the old line from a `.env` file** — `scan` lists the lines and leaves them. Due: when a user asks for it after a scan.
- **`.envrc` files, and files such as `prod.env`** — `scan` does not read them. Due: when a user reports a key that was missed there.
- **A download that counts as several projects** — without Git, each folder that holds a `.env` file is a project, so somebody else's key in three folders of one
  download is recommended and ticked. The list names the folders. Asking for two projects with a `.git` is the repair to consider. Due: when a user reports it.
- **`envctl run --only NAME -- cd shop && npm start`** — the shell gives envctl only `cd shop`, so `npm` starts without the key and nothing says so. Due: the next
  change to what `run` says.
- **A list of leftover copies for scripts and agents** — `scan` is a screen only, because the list is a map of readable keys. Due: when a user asks.

## Masking a program's output

- **An agent in a terminal of its own** — `run` masks nothing in a terminal, because it cannot tell an agent there from a
  person. An option that masks in a terminal too, which the operator skill would always use, is the repair to consider.
  Due: the next change to masking, or when an agent is found to run its commands that way.
- **Changed forms of a key** — base64 and other encodings pass unmasked. Due: when a real leak shows one.

## Security

- **Shell keys in an agent's terminal** — a command that lists the environment there shows every Shell key whole, because masking covers only `envctl run`.
  Claude Code sets `CLAUDECODE` in the terminals it starts, so the loading line could leave the keys out there. The agent's tools would then need them by name, and
  an agent started from a terminal that has the keys already keeps them. Due: the next change to `export` or the loading line, or when a user reports a key shown this way.

## Moving keys from startup files

- **bash and other shells** — `migrate` and automatic loading support zsh. Due: when a user asks, with a
  loading guide for that shell.
- **zsh files in another folder** — `migrate` stops when `ZDOTDIR` points elsewhere, and doctor reads only
  `~/.zshrc`. Due: when a user reports the stop, for both together.
- **Doctor's loading-line check** — it accepts lines that `migrate` rejects, such as one behind an unrelated
  condition. Due: the next change to doctor's shell checks.
- **`exit` and `return` as plain words** — a line such as `trap ':' exit` counts as a place where the file may
  stop, so later keys stay where they are. Due: when a user reports a key refused for it.
- **Editors that pass keys on** — `migrate` knows tmux, screen, VS Code and its relatives, Zed and JetBrains by
  name. Another program could hand old keys to its terminal, and the check after a move would call them loaded.
  Due: when a user reports it, or an editor gains wide use.

## Screens

- **"Credential" and "archive" in the messages that scripts read** — people see "key" and "backup" on every screen and help page. The plain messages keep the
  older words, because they are a contract. Due: when that plain text next changes for another reason.
- **A translation** — screens, help and guides are in English. Due: when a user asks.
- **`remove` and a name that was never saved** — it is reported as removed, as its help says. Due: the next change to
  what `remove` does.
- **Early keys in the entry window** — a key typed in the first few milliseconds, before the window turns echo off, can
  show on it. Due: the next change to how the window is launched.
- **Ctrl-C right after `ask` or `peek` starts** — a window that opens after envctl has ended finds no script to run. It can save nothing, but
  what it shows has not been seen on a real desktop. Due: the next change to how the window is launched.
- **Typing just before and after the first window hides it** — a key pasted there shows for about 0.03 seconds before the hiding starts and 0.1
  seconds while the key is saved. Hiding it then too would hold back a request to stop while the Keychain waits to be unlocked. Due: the next
  change to when the first window is held.
- **A long list of commands behind `ask` or `peek`** — when more than about 1,000 characters of commands wait behind them, the shell gets only the first
  part back: a test with 60 lines lost lines 24 to 60. `set` leaves such a list untouched. Due: the next change to how the window is launched or the first
  window is held.
- **Ctrl-Z after a forced kill in zsh** — `kill -9` during `set`, `ask` or `peek` leaves Ctrl-Z off in that terminal, and
  [troubleshooting](troubleshooting.md) gives the repair. Due: when a user reports it.

## Review follow-ups

- **Third terminal-flow duplication** — `Peek` and `Prompt`, including their palette setup, test
  launchers and transcript readers, remain separate at two occurrences. Extract the shared scaffold
  when a third comparable flow earns it. Due: the third fresh-terminal flow or transcript reader.
- **Scrollback support beyond current terminals** — verify `ESC[3J` behaviour on additional terminal
  emulators; Ghostty and Terminal.app are owner-approved. Due: the first terminal-support expansion.
- **Automatic drift repair** — `doctor` diagnoses interrupted Keychain/index transactions and gives
  manual entry, removal and restore remedies without writing state. Due: if those remedies prove
  insufficient.
- **Agent-executed archive commands** — backup, restore and load remain human-operated in every
  encryption mode. Due: only if a concrete need earns a separately approved trust boundary.
- **Same-second default archive replacement** — two successful default-named backups started within
  one second target the same path, so the later archive replaces the earlier one. Due: the first
  change to backup filename selection or write behaviour.
- **Attended restore holds the store lock** — other envctl commands can fail with `index lock
  unavailable` while a restore menu or confirmation remains open. Mutations fail before writing.
  Due: if concurrent attended use becomes a real need; bounded re-planning at apply is the alternative.
- **Backup stamp lock ordering** — backup writes its coverage stamp after releasing the index lock,
  so it can replace a restore's newer stamp. Coverage consumers recompute against live state, making
  the worst result a spurious warning. Due: before any consumer trusts the stamp without recomputing.
- **Restore selection** — overwriting every conflict except a chosen set requires naming each
  conflict to overwrite. Due: the next change to restore selection rules.

### Cutover follow-ups

- **Rollback after Go changes** — a return to the zsh tool restores the pre-switch names file, so
  credentials added since come back unlisted, hidden ones become exported again, removed ones warn in
  every new shell, and Go (v2) archives cannot be read by the zsh `restore`; D-007's S2 review reply (tag `archive/D-007`)
  gives the remedies in its noted findings. The rehearsed rollback helper lives only in the gitignored
  `.harness/staging/D-007/` of the working checkout, and it trusts the inherited `HOME` and rehearsal
  flag; give it a durable home and a minimal starting environment before relying on it. Due: before
  any return to the zsh tool.

### Installation safety

- **Residual installer recheck/rename race** — a target can change between its fingerprint recheck and
  rename-away, inside a microsecond window available to a same-user racing process. Re-fingerprint the
  moved prior target and roll back on mismatch if this window needs closing. Due: the next
  change to installer writes or write safety.
- **Foreign skill-file read bound** — target inspection reads the whole foreign `SKILL.md` and follows a
  symlinked file for comparison. Cap or stream the comparison to bound memory and remove the equality
  oracle. Due: the next skill-installation hardening change.
- **Installer test seams** — recheck, rename and removal hooks are production package variables assigned
  only by acceptance builds. Reassess their placement if installer internals or test seams are
  refactored. Due: the next installer test-structure change.
- **Installer inspection diagnostics** — inspection and fingerprint failures collapse to a generic target
  error, preserving safe refusal but hiding the underlying I/O cause. Preserve useful error context
  without printing target contents. Due: the next installer diagnostics refinement.

### Conformance and release

- **Version-row conformance disposition** — the zsh `--version` row is marked as a direct port although
  development version 0.4.0 replaces the zsh 1.1.0 pin under M3 Decision 1. Mark it adapted with that
  precise difference. Due: the next conformance-matrix correction.
- **Conflict-exit conformance note** — the piped dry-run conflict row names rendering and stdin
  differences but omits the approved Go exit 1 versus zsh exit 3 difference. Cite the M2 exit-code
  decision in that row. Due: the next conformance-matrix correction.
- **Migration Git diagnostics** — the private migration tool suppresses underlying Git stderr because
  it can contain private source paths, leaving only the failing subcommand in refusal messages. Due:
  if the migration tooling is reused and needs richer diagnostics.
- **Migration manifest ordering** — destination file verification compares manifest order with Git's
  sorted file list, so an unsorted valid manifest fails after destination commit. Validate order
  before creation or compare sets instead. Due: if the migration tooling is reused.
- **Public/private path-classification duplication** — the public manifest test and private migration
  tool hold matching lists of private-only paths because the public repository cannot import the
  private scanner. Keep them in step when classifications change. Due: the next public-file
  classification change or migration-tool reuse.
- **Public scan unknown-name blind spot** — the public scan covers three generic classes and the
  private acceptance scan covers five including known identifiers, with synthetic canaries and an
  owner file-list/diff review. An arbitrary personal credential name can still pass both scans.
  Strengthen detection only if the publication threat model needs more than this explicit limit. Due:
  the first publication-security review that requires broader detection.


### After v0.5.0

- **Desktop recording** — capture the entry window opening on a real desktop with synthetic input.
  The README and the website show drawn pictures of it. Due: when a reader needs to see a real desktop.
- **Per-binary build attestations** — due when a supply-chain review or users request them.
- **Apple Developer ID signing and notarisation** — due when a direct-download or cask route needs
  Gatekeeper approval, or users report being blocked.
- **GitHub's Intel Macs** — the release workflow starts the Intel file on `macos-15-intel`, which GitHub plans to
  stop supporting in autumn 2027. Move to its successor, or decide whether to keep an Intel file. Due: the first
  release after mid-2027, or when that job stops starting.
- **Homebrew core submission** — due once envctl meets the notability rules and users request it.
- **Homebrew on Linux** — due if Linux archive consumers request that install route.
- **cc-watch tap migration** — move to the shared tap with migration for existing installs before
  archiving the old tap. Due: the next cc-watch release that adopts the shared tap.

### Public pages

- **GitHub social preview** — upload `site/social.png` in the repository settings, which has no API. Due:
  the next time the repository is shared.
- **Custom domain** — due when the owner wants one.

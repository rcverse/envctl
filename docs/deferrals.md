# Deferrals

Each decision is parked deliberately and has a due moment.

- **Terminal auto-detection and stored preference** — detection beyond Ghostty and Terminal.app and
  a persistent launcher preference. Due: the first delta that broadens terminal support.
- **cgo native Keychain access** — direct Security-framework calls. Due: if prompting or performance
  demands it, or store-native enumeration becomes worth the signing and access-control complexity.
- **Arbitrary secret-value formats** — multiline, non-ASCII or binary values. Version 1 keeps the
  printable-ASCII, single-line rule, so `peek` measures its character boundary in bytes; out-of-band
  non-ASCII Keychain writes are outside that contract. Due: when a real credential violates that rule.
- **Release versioning and distribution route** — final release number, distribution channel,
  signing, publication and private-advisory enablement; the repository host (GitHub) and the name
  `envctl`, free there since the zsh repository became `envctl-zsh`, are settled. The operator skill's binary-version
  metadata and source-based installation are settled. The README offers `npx skills add` from the
  public repository beside `envctl skill`, saying that `envctl skill` installs the copy matching the
  installed binary and `npx skills` the repository's current one; the owner's skill, installed from
  the local checkout, is then added again from GitHub so `npx skills update` tracks it. Due: the first
  public release.
- **Rotation of historical exposures** — the clean-repository migration neither inspects nor rotates
  real credentials and does not establish that any historical exposure is inactive. Due: before
  anyone treats a historical exposure as remediated.
- **MCP URL elicitation** — whether envctl should expose this sensitive-interaction flow. Due: when
  MCP client support is common. A value-brokering MCP server remains excluded.
- **Linux management backend** — management remains macOS-only; Linux consumes archives. Due: if
  managing secrets from Linux becomes a real need.
- **Windows** — a third platform and launcher backend. Due: after Linux consumption proves itself,
  or on real demand.
- **Project contexts and `.env` adoption** — project-local secrets remain project-local. Due: when
  per-project friction is felt.
- **`wait` as a separate command** — superseded by blocking `ask`. Due: only if a polling pattern
  reappears where `ask` does not cover it.
- **`envctl init` onboarding** — proposed but not approved. Due: when external users encounter setup
  friction.
- **Key history** — no value history. Due: if rotation forensics become a need.
- **Scheduled auto-backup** — no automation touches export or backup. Due: if stale-backup reminders
  prove insufficient.
- **Standing TUI browser (`envctl tui`)** — a persistent management view. Due: if the polished flows
  leave the owner wanting one.
- **Palette and theme configurability** — Due: if the default palette reads poorly.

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
- **Terminal restoration on unhandled signals** — ordinary returns, cancellation and timeouts restore
  the passphrase terminal, but SIGTERM or SIGHUP can leave it raw. Due: the next passphrase-terminal
  repair.
- **Same-second default archive replacement** — two successful default-named backups started within
  one second target the same path, so the later archive replaces the earlier one. Due: the first
  backup usability refinement.
- **Attended restore holds the store lock** — other envctl commands can fail with `index lock
  unavailable` while a restore menu or confirmation remains open. Mutations fail before writing.
  Due: if concurrent attended use becomes a real need; bounded re-planning at apply is the alternative.
- **Backup stamp lock ordering** — backup writes its coverage stamp after releasing the index lock,
  so it can replace a restore's newer stamp. Coverage consumers recompute against live state, making
  the worst result a spurious warning. Due: before any consumer trusts the stamp without recomputing.
- **Orphan-add policy visibility** — restoring an indexed-but-absent credential applies the archived
  delivery policy without showing the previous indexed policy in the add plan. Due: the next
  restore-plan presentation refinement.
- **Conflict-menu policy and cancellation wording** — the menu names the archived policy but not the
  current policy, and its working `q` cancellation key is not shown. Due: the next restore-menu
  refinement.
- **Restore selection and attended-plan expressiveness** — overwrite-all-except requires naming every
  other conflict, and the attended conflict menu does not print the full plan first. Due: the next
  restore selection or attended-plan refinement.

### Cutover follow-ups

- **Passphrase line editing** — the Go passphrase prompt reads keys raw, so Ctrl-U and Ctrl-W add
  invisible bytes instead of erasing as at `age`'s own prompt; Delete and Ctrl-H work. Due: the next
  passphrase-terminal repair, together with the signal restoration above.
- **Post-quantum age recipients** — `backup --recipient` parses only X25519 recipients, while `age`
  1.4's `age-keygen` makes post-quantum hybrid keys by default, so a fresh key is refused as invalid.
  Due: before the first public release.
- **Guarded shell hook in `doctor`** — the hook check matches only the bare `eval "$(envctl export)"`
  line and warns on the guarded `command -v envctl … && eval …` form that works. Due: before the
  first public release.
- **Dry-run restore without interaction** — `restore --dry-run --no-interaction` demands `--yes`
  although a dry run writes nothing. Due: the next restore usability refinement.
- **Relative skill links** — `envctl skill --dry-run` reports a relative symlink to the same target,
  as `npx skills` makes, as `would_replace`. Treat a link resolving to the target as current. Due: the
  first public release, with the `npx skills` route.
- **Rollback after Go changes** — a return to the zsh tool restores the pre-switch names file, so
  credentials added since come back unlisted, hidden ones become exported again, removed ones warn in
  every new shell, and Go (v2) archives cannot be read by the zsh `restore`; D-007's S2 review reply's
  noted findings give the remedies. The rehearsed rollback helper lives only in the gitignored
  `.harness/staging/D-007/` of the working checkout, and it trusts the inherited `HOME` and rehearsal
  flag; give it a durable home and a minimal starting environment before relying on it. Due: before
  any return to the zsh tool.

### Installation safety

- **Residual installer recheck/rename race** — a target can change between its fingerprint recheck and
  rename-away, inside a microsecond window available to a same-user racing process. Re-fingerprint the
  moved prior target and roll back on mismatch if this window needs closing. Due: the next
  skill-installation or write-safety delta.
- **Partial multi-target install reporting** — when one target succeeds and a later target fails, the
  error names only the failed target; a fresh dry run shows the resulting state. Name earlier successes
  on the failure path. Due: the next skill-installation presentation refinement.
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
- **Mixed-plan skill receipt count** — the attended summary counts targets already current as installed;
  the per-target plain lines are truthful. Count only targets changed by the run. Due: the next
  installer receipt refinement.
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
- **Linux fixture preparation** — the release guide states the Go prerequisite; add the generator
  command `go run ./internal/rehearsal -output FIXTURE_DIR` beside the prepared-fixture route so a
  Go-less Linux machine needs no script-source inspection. Due: the next Linux rehearsal documentation
  refinement.
- **Private acceptance scan home** — the five-class tree and artifact scans that know the owner's
  identifiers ran from the private archive's tests and cannot live in this repository. Keep them as a
  private script outside both repositories that takes a source directory and a release directory, and
  let it check encoded and split forms of each identifier beyond the exact hex encoding. Due: before
  the first public release.
- **Linux rehearsal host wording** — the rehearsal guide asks for a real Linux machine; the accepted
  rehearsal ran in a local Linux virtual machine. State plainly whether a virtual machine qualifies.
  Due: the next Linux rehearsal documentation refinement.
- **Public scan unknown-name blind spot** — the public scan covers three generic classes and the
  private acceptance scan covers five including known identifiers, with synthetic canaries and an
  owner file-list/diff review. An arbitrary personal credential name can still pass both scans.
  Strengthen detection only if the publication threat model needs more than this explicit limit. Due:
  the first publication-security review that requires broader detection.

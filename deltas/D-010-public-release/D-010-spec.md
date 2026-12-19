# D-010 — spec
D-010-public-release · governed by: D-010-intent.md · depth: normal · 2026-12-14

## Delivers
envctl's first public release: the repository `github.com/rcverse/envctl`, release v0.5.0 with
reproducible macOS and Linux binaries and their checksums, and a Homebrew tap through which a Mac user
installs it with `brew install rcverse/tap/envctl`. Releases run through a hand-started GitHub
workflow and the owner's local release skill, v0.5.0 first. Before anything turns public, the source
is reorganised into packages by product part with behaviour unchanged, and the README is rewritten
for a reader who has never heard of envctl. A Mac user can install it directly or ask a coding
agent to guide installation. People choose Shell or Command scope in the entry window and
see those settings in the attended list and health check. The owner's own installation moves to that tap.

## Depth
normal — one outcome reached through a fixed sequence of private preparation and gated publication
steps; no stage has its own product-visible acceptance apart from the release as a whole.
Owner's confirm: confirmed 2026-12-14.

## Acceptance
1. **Version.** `envctl --version` prints `envctl 0.5.0`, and the bundled operator skill's metadata
   says `envctl-version: 0.5.0`.
2. **Checks before publication.** In the release workflow, on the release commit: both trusted Go
   suites, the public documentation, security, conformance, manifest and tree scans, the twin-build
   comparison and the package smoke pass. On this Mac, before the owner approves: the private
   five-class acceptance scan passes on the release commit's tree and the draft's files, and a
   local rebuild reproduces the draft's files byte for byte.
3. **Linux rehearsal on the shipped bytes.** The headless-load rehearsal passes on the exact
   `linux_amd64` and `linux_arm64` files the draft carries, run by the release workflow on GitHub's
   hosted Linux machines of each architecture with synthetic fixtures; the release notes name the
   checksums rehearsed.
4. **Repository.** `github.com/rcverse/envctl` is public and its `main` holds exactly the release
   commit's tracked tree and history, with tag `v0.5.0` on the release commit. Every commit carries
   the GitHub noreply identity. The CI checks pass on it.
5. **Release page.** Release v0.5.0 carries the four binaries (`darwin` and `linux`, `amd64` and
   `arm64`) and `SHA256SUMS`, byte-identical to the files checked in 2 and 3. Its notes state the
   platforms, that Linux is read-only, that the binaries are not Apple-notarised, how to verify the
   checksums, and the Go toolchain version that reproduces them. GitHub marks it immutable.
6. **Reproducible from the public tag.** A fresh clone of the public tag, built with the named Go
   version, reproduces `SHA256SUMS` byte for byte.
7. **Homebrew.** `brew install rcverse/tap/envctl` on this Mac installs 0.5.0, and `brew test`
   and `brew audit` pass on the formula. The formula's Intel URL and checksum match the published
   `darwin_amd64` file, which prints its version under Rosetta. `brew uninstall` removes the binary
   and leaves `~/.config/envctl` and the Keychain untouched.
8. **Other public routes.** `go install github.com/rcverse/envctl@v0.5.0` builds a binary that
   prints `envctl 0.5.0`. `npx skills add rcverse/envctl` finds the envctl operator skill.
9. **Private security reports.** Private vulnerability reporting is on for the public repository,
   and `SECURITY.md` points to it without the "if not enabled" fallback.
10. **Documentation.** The README's install section leads with the Homebrew command, keeps the source
    build, gives Linux users the release download with checksum verification, and offers both skill
    routes: `envctl skill` installs the copy matching the installed binary, `npx skills` the
    repository's current one. No public document says the release number, host or channel is
    undecided. `docs/release.md` describes the release procedure as it was run.
11. **The owner's installation.** The owner's daily envctl is the Homebrew one: a fresh login shell
    exports the same names as before the switch, `envctl doctor` passes, the earlier versioned link
    no longer shadows it, and the owner's operator skill is added from GitHub so `npx skills update`
    tracks it.
12. **Release workflow.** A hand-started GitHub workflow takes a version. It refuses a version that
    differs from the tree's or is already tagged, and refuses to start when the `release`
    environment does not require the owner's approval. A dry run runs every gate, builds the files
    twice and compares them, runs both Linux rehearsals, and publishes nothing. A real run stages the
    draft release; the release is published, and its tag created, only after the owner approves in
    GitHub. The workflow never pushes to `main`.
13. **Release skill.** The owner's `/release` command in Claude Code carries a release from proposal
    to public checks: it proposes the version and notes for the owner's approval, runs the dry run
    and then the real run, runs the private scan and the local rebuild on the draft's files before
    the owner approves publication, pushes the tap with the owner's login, and runs the checks in
    6–8. v0.5.0 is released through it.

14. **Source layout.** The repository's top level holds `main.go` and the project's documents, with
    no other Go file; the logic lives in `internal/` packages, one per product part. Both trusted
    suites pass. Before changing behaviour, compiled-binary comparisons across the move match
    stdout, stderr and exit status exactly for every command the comparison set covers. `go install
    github.com/rcverse/envctl@v0.5.0` still installs a binary named `envctl`.
15. **README for a newcomer.** Lead with managing environment variables on macOS. The headline
    and takeaways distinguish login Keychain storage, shell startup export, delivery to a single
    command and agent operation by name. Cover encrypted backup and restore across Macs. Show
    two realistic tasks before installation. In the first, the user asks to add an OpenAI key
    for a meeting summariser. Explain the default Ghostty launch and built-in Terminal fallback.
    Show Shell and masked double entry in VHS. In the second, synchronised VHS panels show the
    agent waiting while the user selects Command for a Stripe test key, then resuming with
    `run --only` after successful entry without another message. Explain why the key stays
    out of shell export. Put the GitHub-rendered sequence diagram after installation. Keep
    Linux download and checksum instructions under secondary options for read-only archive use.
16. **Agent instruction snippet.** The README offers a short snippet for a user's global agent
    instructions telling agents to use envctl for secrets. The operator skill teaches the agent to
    offer that snippet when it sees secrets handled outside envctl, and to add it to an instruction
    file only after the user agrees, showing exactly what it adds.
17. **Agent-led installation.** Alongside the Homebrew command, a copyable README prompt links
    to `docs/for-agents.md`. The guide directs agents to read the operator skill before installing,
    check macOS, an existing installation and Homebrew, explain the proposed changes and wait
    for consent. Preserve existing installations and offer alternatives if Homebrew is absent.
    Check the version, help and diagnostics, and follow the bundled skill for the installed
    version. Offer the optional skill separately, preview its targets and require consent to
    install it and separate consent to replace differing content. Report results without asking
    for a credential. Explain the missing-hook warning and leave shell changes to the user.
18. **Delivery guidance.** Show both terminal and agent use. Explain the two delivery choices,
    optional startup hook, existing and future shells, `--scope`, `envctl scope`, plain `run` and
    `run --only`. Explain that children inherit their parent’s environment, a program can expose
    its keys, and an agent launched from an exported shell can inherit values. The operator skill
    tells users they choose in the window. Agents specify scope only on explicit request and
    follow the existing explicit-name rule for Command scope. Help and examples agree.
19. **Entry.** For a new name, both `set` and `ask` show Shell initially selected
    in the separate window. Up and Down switch choices. Enter confirms before masked double
    entry. Explain that Shell includes the key in export and plain `run`, and
    automatic loading requires shell setup. Command excludes the key from export, plain
    `run` and archive `load`. Explicit `run --only NAME` can supply it. Both choices use Keychain
    and encrypted backup preserves the setting. Neither choice modifies the calling shell.
    An explicit scope skips the selector and displays the chosen scope. Rotation shows and preserves the
    existing setting without a selector. The five-minute limit covers choice and entry together.
    Cancellation, timeout, mismatch or invalid input leaves the key and policy unchanged.
    Entry, verification and failure recovery retain the existing value protections. The agent
    waits for verified storage. Plain receipts remain `NAME set` and, for an ask rotation,
    `NAME rotated`. The agent receives no value or fragment.
20. **List.** Attended `list` shows the total and sorted names grouped under Shell
    and Command. Omit empty groups and retain the empty-list hint. Plain and JSON output
    retain their exact formats, global sort order and existing meaning of `hidden`.
21. **Doctor.** Attended `doctor` counts the two saved settings separately from detecting the
    zsh startup hook. With a readable list and no shell keys (including an empty list), an
    absent hook is healthy. With shell keys and no detected hook, warn and explain optional
    setup. A detected hook is reported without claiming the current shell contains values.
    An unreadable list remains a failure with no inferred counts or clean bill of health.
    Keep installation, consistency and backup findings independent. Doctor never repairs state.
    The sole plain diagnostic change is the missing-hook line for a readable list with zero
    shell keys: `ok: no shell keys, no startup hook needed`. Preserve exit codes and every
    other existing machine-facing result outside the agreed help and scope guidance. Check
    both colour and uncoloured attended views.
22. **Scope commands.** Both `envctl set NAME` and `envctl ask NAME` accept an optional
    `--scope shell` or `--scope command` for creation. Reject invalid, repeated or conflicting
    options before opening a window. For an existing name, reject explicit scope at entry
    and direct the caller to `envctl scope NAME shell` or `envctl scope NAME command`.
    This command changes the setting of a listed name without reading or changing its value.
    Reject unknown names without writing. Plain success prints `NAME shell` or `NAME command`.
    Keep `--hide`, `hide` and `unhide` working with their existing results for the installed
    operator skill. Keep the index, backup format and JSON `hidden` field unchanged.

## Non-goals
- Submission to Homebrew's main catalogue (homebrew-core).
- Apple Developer ID signing or notarisation.
- Per-binary build attestations beyond the release attestation GitHub generates; tap updates from
  GitHub Actions.
- A Homebrew formula for Linux; packages for any other manager; Windows.
- CLI changes outside the release version, module path, scope commands, entry, list, doctor and related help.
- Automatic shell configuration, migration of stored keys or settings, per-use approval prompts,
  a third delivery policy or a change to the initial Shell selection.
- A desktop recording showing the agent’s terminal and the entry window opening together.
- Publishing or un-archiving `envctl-zsh`; rotating or assessing historical credential exposures.

## Touched seams
- Source layout: every Go source and test file, `conformance/source-inventory.tsv` where it names
  files, and `AGENTS.md`'s commands where paths appear.
- Entry and delivery settings, attended list and doctor, the specified plain doctor finding,
  CLI help, tests, conformance expectations and usage, security and troubleshooting guidance.
- The README, both animations, `docs/for-agents.md`, the operator skill’s instruction guidance,
  the installation link in `docs/recovery.md`, and documentation checks and public file lists
  covering these materials.
- Release tooling: the candidate builder, the version constant and skill metadata, the Go module
  path, and the tests that pin them; the release workflow, a version-setting script and the release
  skill.
- Public documents: `README.md`, `SECURITY.md`, `docs/release.md`, `docs/linux-rehearsal.md`,
  `docs/cutover.md` where it describes the owner's installation.
- Truth files: `docs/product.md`, `docs/design.md`, `docs/deferrals.md`, `docs/decisions/`.
- Outside this repository: the GitHub repository `rcverse/envctl` and its release, the tap
  repository `rcverse/homebrew-tap`, the private acceptance scan's directory, the repository's `release`
  environment and release settings, and the owner's installed envctl and operator skill.

## Decisions
1. **Release number v0.5.0** — the published binary differs from the owner's 0.4.1 build, so it needs
   its own number; a minor step marks the first public release, and staying below 1.0 keeps the CLI
   and agent contract open to change on first public feedback. *Owner's choice, 2026-12-14.*
2. **A shared tap installing prebuilt binaries** — repository `rcverse/homebrew-tap`, the one tap for
   all the owner's command-line tools, whose `envctl` formula downloads the release's `darwin_arm64`
   or `darwin_amd64` file by URL and SHA-256 and installs it as `envctl`. Users get the exact bytes
   that were scanned, rehearsed and checksummed, in seconds and without Go. A separate tap repository
   named `homebrew-tap` is the community's common shape and Homebrew's own guide's example; it keeps
   the one-command install that a formula inside the project's repository loses. *Owner's choice,
   2026-12-14.*
3. **GitHub builds the release; this Mac confirms it** — the release workflow builds the files twice
   on GitHub's macOS machine with an exact, pinned Go version and stages them as the draft, raw
   binaries plus `SHA256SUMS`. Before the owner approves, the release skill rebuilds them on this
   Mac and requires byte-identical results. The draft's files are the ones published, so the bytes
   checked are the bytes shipped, confirmed by two machines.
4. **No Apple signing** — binaries carry only Go's automatic ad-hoc signature. Homebrew formula
   installs are not quarantined, so Gatekeeper does not block them (the owner's cc-watch install
   shows this). Trust rests on GitHub's HTTPS, the checksums and the reproducible rebuild, and the
   release notes say so.
5. **The formula is macOS-only** — Linux is a read-only consumer, served by the release download.
6. **Go module path `github.com/rcverse/envctl`** — Go users expect `go install` to work from a
   public Go repository, and the change is mechanical before the first tag exists.
7. **Nothing turns public until the owner has looked** — the repository is created private and
   pushed, and CI runs. The owner sees the repository page and the full list of public files, then
   gives the go-ahead to make it public and turn on private reporting. The release runs only after
   that, because GitHub's approval gate needs a public repository on a free plan. Every repository
   creation, push, visibility change, release run and tap push waits for the owner's go-ahead at
   that moment, with its consequences stated; one go-ahead may cover several steps named together.
8. **Releases are immutable, and failures are fixed forward** — the repository turns on GitHub's
   immutable releases, so a published release's tag and files cannot change, and GitHub attaches a
   release attestation. Published files may already be cached elsewhere, so a defect becomes v0.5.1
   rather than a withdrawn or replaced v0.5.0.
9. **The private acceptance scan lives outside both repositories** — in a private local directory
   with no git remote, ported from the private archive's tests. It takes a source directory and a
   release directory and checks the owner's identifiers in exact, encoded and split forms. Its path
   is recorded only in private notes, never in the public repository.
10. **The Linux rehearsal runs on GitHub's hosted Linux machines** — native `amd64` and `arm64`
    machines are real Linux, so every release rehearses both architectures without emulation. A
    local Linux virtual machine still qualifies for a rehearsal run by hand, as it did for the 0.4.0
    acceptance; the rehearsal guide says so.
11. **Private vulnerability reporting** — GitHub's private reporting is the one security channel.
12. **The workflow releases what is on `main` and never writes to it** — the version is set beforehand
    by an ordinary reviewed commit, through one script that writes it everywhere it appears; the
    workflow takes the version as input and checks it against the tree. Nothing a bot writes lands
    on `main`, and only publication creates the tag.
13. **Publication waits for the owner in GitHub** — the publishing job runs in a `release`
    environment with the owner as required reviewer. The workflow refuses to start if that rule is
    missing, because GitHub creates a missing environment with no protection.
14. **The tap is pushed from the owner's Mac** — after publication the release skill writes the
    formula from the published checksums, shows the change and pushes with the owner's existing
    GitHub login. No stored key can write the tap, whose formula runs as code on every user's Mac;
    a workflow's own token cannot write another repository, so automating the push would need one.
    *Owner's choice, 2026-12-14.*
15. **The release skill lives in the repository and only the owner starts it** — a project skill, like the
    owner's other release skills, never invoked on the model's own initiative. It finds the private scan
    through a setting outside the repository, so the public skill names no private path.

16. **Packages by product part, `main.go` at the top** — `internal/` packages for the Keychain store
    and names index, archives, fresh-window entry and peek, attended rendering, the skill installer,
    `doctor` and the command wiring; the exact cut is the plan's. Keeping `main.go` at the top keeps
    the `go install` path; `internal/` keeps every package unimportable from outside, so the layout
    stays free to change. Behaviour is proven unchanged by comparison with the pre-reorganisation
    build, as D-009 did.
17. **Lead with environment variables on macOS** — the Keychain stores the value. Users decide
    how it reaches their programs. Agent entry by name helps users avoid copying values into
    chats, commands and project files. A names-only receipt does not isolate an unrestricted
    agent from inherited variables or a program’s output.
18. **The agent offers the instruction snippet; it does not edit instruction files on its own** —
    global agent instructions are the user's files, and editing them unasked is the overreach
    envctl exists to prevent.
19. **Show the task before explaining the mechanism** — the owner reviews the full README preview
    before approval. The examples show what the user types and when the agent continues. VHS
    captures the actual entry program with synthetic input, isolated state and a throwaway Keychain
    service for the first example. The second pairs the entry prompt with an illustrative agent
    session and test result, labelled as such.
20. **Two routes to one installation** — Homebrew leads. The agent guide gets users to the
    version-matched operator skill, which governs everyday use. Installing the CLI, saving a
    skill, editing global instructions and enabling shell export are separate choices.
21. **Explain delivery before recommending a setup** — shell startup suits tools that expect
    environment variables automatically. Selective delivery suits narrower access. A diagnostic
    warning about a missing hook is information for the user, never permission to enable it.
22. **The person entering the key decides** — show the choice once for a new key in either
    workflow. Shell retains the familiar default. Rotation preserves intent and
    an explicit scope lets users skip the selector.
23. **Two names for two existing settings** — Shell maps to export-visible and
    Command to hidden. Group names for people, preserve the machine interface and
    stored formats. Command scope means explicit selection, with no extra authorisation per use.
24. **Health follows the saved settings** — a Mac with no shell keys needs no export hook.
    Report that consistently to humans and agents. Keep the layout comparison separate from
    these intentional product changes so that it can detect accidental differences.
25. **Use scope consistently** — one option at creation and one command afterwards use the
    same two words as the entry window. Existing callers can upgrade the binary and skill
    separately.

## Deferrals
- **Desktop recording** — show the agent’s terminal and the separate window opening on the owner’s
  screen with synthetic input and a throwaway Keychain service. Due after v0.5.0 as a README change.
- **Per-binary build attestations** — if users or a supply-chain review ask for more than the release
  attestation.
- **Apple Developer ID signing and notarisation** — if a direct-download or cask route needs
  Gatekeeper approval, or users report being blocked.
- **homebrew-core submission** — when envctl meets its notability rules and users ask for it.
- **Homebrew on Linux** — if Linux consumers ask to install through Homebrew.
- **cc-watch into the shared tap** — move its formula from `rcverse/homebrew-cc-watch` into
  `rcverse/homebrew-tap`, with a tap migration so existing installs follow, then archive the old tap.
  Decide then whether both tools' tap updates stay on the owner's Mac or move to a stored key in
  GitHub. Due: once `rcverse/homebrew-tap` is public; work in the cc-watch project, outside this
  repository.
Ledger: settled — release versioning and distribution route (number, channel, signing, publication,
private advisories, `npx skills` route, Linux rehearsal on the published candidate), private
acceptance scan home, Linux rehearsal host wording, Linux fixture preparation · postponed — public
scan unknown-name blind spot (this release relies on the owner's file-list review, as at migration),
version-row and conflict-exit conformance notes (no conformance-matrix change here) · none other due.

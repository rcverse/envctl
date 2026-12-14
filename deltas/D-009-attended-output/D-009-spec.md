# D-009 — spec
D-009-attended-output · governed by: D-009-intent.md · depth: normal · 2026-12-14

## Delivers
When a person uses envctl in an attended terminal, plans say what will happen, receipts say what
happened, and warnings say what needs attention. This applies across the CLI wherever the command
inventory finds machine-shaped or misleading presentation. The plain machine contract remains
byte-stable.

## Depth
Normal, confirmed by the owner on 2026-12-14. The commands share one presentation contract and
can be accepted together.

## Acceptance
1. **Restore plan and choices.** A dry run says that no credentials changed, including when it
   stops on a conflict. A plan shows the destination Keychain service and groups every name under
   what will happen to it: add, already matches, overwrite, keep, or needs a decision. It omits empty
   groups. An all-matching plan says so at the top. Where restore will add or correct an index
   entry, it distinguishes that work from changing a stored value. Where a delivery setting will
   change, the plan shows the current and archived settings, including an indexed name whose
   Keychain value is missing. A missing index entry is described as such. The full plan appears
   before attended conflict choices. The menu shows the relevant settings and the existing keep,
   overwrite and cancel keys, makes the keep default clear, and shows the resolved plan before
   applying it. A conflict dry run or other unresolved stop shows the full readable plan and how to
   resolve it.
2. **Restore result.** The result reports each outcome by name, using the same vocabulary as the
   plan. If an item fails, it distinguishes completed items from failed ones and makes clear that a
   failed item may already have changed. It distinguishes a fully successful run from one whose
   credential work succeeded but whose backup coverage could not be recorded.
3. **Doctor.** The attended report groups checks by Keychain and credential list, installation and
   shell setup, and backup coverage. Healthy, warning and failed findings remain distinct without
   colour. Names and suggested commands are easy to scan, including the different remedies for a
   missing Keychain item and an unlisted one. Backup wording distinguishes name and delivery-setting
   coverage from checking saved values.
4. **List and backup.** The attended list leads with the count, keeps credential names sorted and
   retains `(hidden)`, with a short explanation of what hidden means for shell exports when needed.
   The empty list gives a useful next step. The backup receipt gives the archive path, credential
   count, whether this was a full backup or a selection, and the source service. If the archive is
   saved but coverage could not be recorded, the outcome makes both facts clear and gives the path.
5. **Skill.** Dry-run and install plans give the bundled version, each destination and its action in
   everyday language. A link shows where it points. A differing install makes the `--force`
   requirement clear. Dry runs say that they made no changes. The result distinguishes targets changed
   in this run from those already current, counts each accurately and, if a later target fails,
   identifies any earlier successes alongside the failure and its recovery details.
6. **Other attended results.** A manifest written with `--output` gets a human receipt with count
   and path. Backup freshness warnings explain what changed in coverage and give the backup command.
   Delivery warnings for `export`, `run` and `load` say which credential was skipped and why. The
   shared error view keeps suggested commands on their own lines. Attended help describes the
   attended result where the two presentations differ. Accepted non-JSON `list` help requests use
   the attended help layout, including the route with additional arguments. Caller receipts say
   what happened in everyday words, including the difference between storing and rotating a
   credential and the shell-export effect of `hide` and `unhide`. The fresh entry window uses its
   result layout if it cannot return the entry.
7. **Compatibility and protection.** The command inventory covers every command, root output,
   help, shared warnings and errors, and the fresh-terminal flows. When envctl selects plain output,
   stdout, stderr and exit codes match 0.4.1 for the same inputs and state. This includes pipes,
   `--no-tui`, `ENVCTL_TUI=never` and agent use. JSON invocations keep their existing stdout and
   stderr bytes in each mode. Explicit payloads (shell assignments, manifest contents, `skill
   --print`, version and child process output) keep their bytes and streams even in an attended
   terminal. Render selection, colour controls, confirmation rules, command effects and secret
   boundaries retain their existing behaviour. The attended views work with colour disabled, and
   checks use synthetic credentials and isolated state.

## Non-goals
- Changes to flags, exit codes, selection rules, command effects, prompts' behaviour, credential
  handling, archive or index formats, terminal detection or the visual identity.
- Changes to the owner's installed binary or skill, version metadata, release or distribution.

## Touched seams
- Rendered caller output, including help, shared errors, receipts, and delivery and backup-coverage
  warnings. Fresh entry failure presentation.
- Restore plan, conflict choices and result, backup receipt, doctor findings, list, manifest write
  receipt and skill installation presentation.
- Truth files at close: `docs/design.md`, `docs/product.md` and `docs/deferrals.md`.

## Decisions
1. **Lead with the outcome.** Use the approved outcome-first layout (preview Option A). Give the
   reader the main fact first, then the names, paths or next action under clear headings. Keep
   related credential names together and omit empty groups. Keep technical terms where they identify
   something the user acts on, such as Keychain, `--force` or a command the user can copy.
2. **The attended surface describes real effects.** Distinguish planned actions from completed work,
   credential changes from changes to the credential list, and complete success from partial
   success. Use the same delivery-setting terms in list, policy receipts and restore.
3. **Keep the existing output boundary.** Existing controls select the surface, and explicit
   artefacts retain their current byte formats. The work changes envctl's attended presentation.

## Deferrals
- Restore selection shorthand, including overwrite-all-except, waits for a change to selection rules.
- Read-only locking waits for a change to how the store is read. Backup filename collisions wait for a
  change to backup filenames or write behaviour. These are behaviours outside the output changes.
- Installer race, read bounds and internal diagnostics wait for installer write-safety, hardening or
  diagnostic work. This delta concerns what the result says about the targets it reached.

Ledger: settled in scope — orphan-add policy visibility, conflict-menu policy and cancellation
wording, full plan before attended conflict choices, partial multi-target install reporting and the
mixed-plan skill receipt count. Postponed — restore selection shorthand, read-only lock path for
reads, same-second default archive replacement, installer recheck/rename race, foreign skill-file
read bound and installer inspection diagnostics. No other item due.

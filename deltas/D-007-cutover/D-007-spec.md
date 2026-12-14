# D-007 — spec
D-007-cutover · governed by: D-007-intent.md · depth: normal · 2026-12-13

## Delivers
The owner's shells and agents use the accepted Go envctl binary against the credentials they already
hold, with every value proven identical before the switch and a rehearsed one-step way back. After
a planned run of everyday use, a live rollback drill and the owner's acceptance, the zsh repository is renamed
`envctl-zsh` and archived, leaving the name `envctl` free for the Go version.

## Depth
Proposed: normal — one goal with three ordered stages (prove, switch, retire) that share one
rollback design; no stage needs its own contract. Owner confirmed normal, 2026-12-13.

## Acceptance
1. **Accepted candidate.** Before any live change, the owner accepts a version 0.4.0 candidate: two
   builds from the committed tree match byte for byte, every mechanical release gate passes, and the
   Linux load evidence matches that candidate's checksum or is re-run on it.
2. **Recovery point.** Before the switch, the owner has made an encrypted backup of every live
   credential with the zsh tool, and a names-only Go dry run of that archive lists exactly the names
   in the live index. Copies of the live names and backup-state files are kept beside it.
3. **Value parity.** Before the switch, a check the owner runs prints, for every live name, only the
   name and `same` or `different` for the value the Go version delivers against the value the zsh
   tool delivers. Every name reads `same`; the check never prints a value.
4. **Rehearsed rollback.** On synthetic state, the sequence switch → Go write → rollback ends with
   the zsh tool listing and exporting every name again. The same rollback is ready for live state as
   one owner-run step.
5. **Switch.** `envctl` on the owner's PATH is the accepted Go binary. A new shell exports the same
   names as before the switch; `envctl list` shows every live name; `envctl doctor` reports no
   Keychain/index drift; one owner-chosen `envctl run --only NAME -- COMMAND` succeeds.
6. **Coverage after switch.** The owner makes a Go backup, and `envctl doctor` reports it covers the
   current names and policies.
7. **Agent surface.** The version-matched operator skill is installed to the agent skill homes after
   a dry run the owner has seen, and a search of the owner's shell and agent configuration shows no
   remaining direct call to the zsh tool's path.
8. **Everyday-use run, rollback drill and acceptance.** On the live installation, a planned run
   exercises everyday use with synthetic names only: add, rotate, hide, show again and remove a
   credential; deliver it with `run --only` and with `run`; back it up and dry-run its restore. After
   each step a new shell, `envctl list` and `envctl doctor` show the expected result. A live rollback
   then gives a new shell every pre-switch name from the zsh tool, and the switch forward gives them
   back from the Go version. The run is reversible and leaves nothing behind: no synthetic name in the
   Keychain or the index, the state and recovery files as they were before the run, and every file
   it created moved to the Trash. The owner then accepts the live installation.
9. **Retirement.** After that acceptance, the zsh GitHub repository is renamed `envctl-zsh` and
   archived, the local zsh checkout's remote follows the rename, and no repository named `envctl`
   remains on the owner's GitHub account. The zsh checkout, binary and archives stay on disk.
10. **Records.** The product docs and runbooks describe the Go version as the owner's tool and the
    cutover as done, with the installed binary's checksum and the outcome. No record in this
    repository names a real credential or an absolute home path.

## Non-goals
- Creating the Go version's GitHub repository, any push, CI, release number change, distribution
  channel, signing or publication — the going-public delta.
- Copying or re-entering real values: the Go version adopts the live store in place.
- Rotating credentials or judging historical exposures.
- Changing the Keychain service name or the state directory.
- Deleting the zsh checkout, its binary, old state copies or recovery archives.
- Moving headless consumers off zsh-era archives or loaders.
- New product features.

## Touched seams
- The owner's installation: the `envctl` command on PATH, the agent skill homes, the shell start-up
  line (read; changed only if the Go output needs it, through chezmoi).
- Live store: the login Keychain service `envctl` and the state directory — read before the switch,
  written by the Go version after it.
- The zsh GitHub repository and the local zsh checkout's remote.
- Truth files: `docs/cutover.md`, `docs/product.md`, `docs/deferrals.md`, `docs/release.md` (the
  cutover preconditions), `public-files.txt` (this delta's records).

## Decisions
1. **Adopt in place.** The Go version uses the same Keychain entries and names file the zsh tool
   uses, so no value is copied. The zsh backup is the safety net, not the migration route. This
   replaces the runbook's archive-import route for this machine.
2. **No Go writes to live state before the switch.** The Go version's first write converts the names
   file to its versioned format, after which the zsh tool's `export` exports nothing (observed on
   synthetic state). Until the switch, the Go version only reads live state, and only with the
   owner's go-ahead.
3. **Rollback.** Point `envctl` back at the zsh binary and restore the saved names file. Credentials
   added through the Go version stay in the Keychain; the rollback names any that the restored file
   no longer lists. After the switch, the zsh tool is not used to write.
4. **Versioned install.** The accepted binary is copied to a versioned location outside both
   repositories, and the PATH entry links to it, so a rebuild never changes the daily tool and
   switching either way is one link.
5. **Shell line kept.** `eval "$(envctl export)"` works for both versions, so the shell start-up file
   stays as it is unless the switch check shows otherwise.
6. **Preconditions re-cut.** Host and names are settled now: GitHub, `envctl` for the Go version,
   `envctl-zsh` for the zsh version. The release number and distribution channel move to the
   going-public delta; cutover runs the 0.4.0 candidate, and the public release is later an ordinary
   upgrade.
7. **Retirement order.** Rename and archive only after the everyday-use run, the rollback drill and
   the owner's acceptance; rename first, then archive, both with `gh`; then point the zsh checkout's remote at the
   new name, so no later push from it can reach a future `envctl` repository.
8. **Hands on real credentials.** Every step that reads or writes real credentials is the owner's
   hands or runs on their explicit go-ahead; values never reach the agent's output, and records
   carry counts and outcomes, never real names.
9. **Public records.** This delta's records are tracked public files: each is listed in the public
   file manifest and uses home-relative paths.
10. **A planned run, not a waiting period.** The owner cannot promise regular use over a fixed
    period, so a run of everyday use on the live installation, with synthetic names, and one real
    rollback and switch forward stand in for daily use. The zsh tool, its checkout and the recovery
    archives stay on disk after acceptance, so a later return stays possible.

## Deferrals
- **Going public** (release number, distribution channel, the Go repository on GitHub, CI, signing,
  private advisories, the private scan home) — the next delta, after acceptance 8.
- **Headless consumers of zsh-era archives** — the Go `load` reads them; moving any consumer is due
  when a headless machine next loads an archive.
Ledger: settled — Migration and replacement of the zsh product; Public brand and final name (name
and host). Postponed — Release versioning and distribution route (going public); Rotation of
historical exposures (unchanged moment). None other due.

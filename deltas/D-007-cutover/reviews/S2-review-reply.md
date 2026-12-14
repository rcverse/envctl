# D-007 S2 — operations review reply (fresh Opus helper, read-only)

Pins checked with `shasum -a 256`. All four files hold the pinned bytes: `cutover` 251549d2…, `rehearse`
d4ea6b8c…, `evidence/rehearsal-5.log` bddef91f… and `shell-names` 85f6c235…. Records were read as of
014dde3. Every `cutover:N` below points into the pinned bytes.

## Answer

**Yes, for new shells. At any point in the seven days, `cutover rollback` gives every new shell each pre-switch name that still has a Keychain item, with its current value. Shells and agent sessions that are already open keep the environment they started with, so they need a restart.**
**The weak point is around the step, not inside it. The only written rollback that a stressed owner or a fresh agent is likely to find (`docs/cutover.md`) relinks by hand, and after the first Go write that leaves every new shell with no exports. What Go changed during the week (added, removed and hidden names) comes back with no remedy, and it is outside every backup the zsh tool can read.**

## Findings

### must-fix 1 — the owner has no rollback card to follow alone, and the repo's rollback page would leave every new shell empty

Where: `deltas/D-007-cutover/D-007-plan.md:32-34` (the whole runbook is one clause in a carry-forward line);
`docs/cutover.md:42-48`; `cutover:150-194`; `restore.go:205`.

The runbook as written says: stop Go processes, run `cutover rollback`, then run it again. It is missing:

- the helper's path;
- how to find out what a refused pid is;
- what to do with each line that rollback prints;
- how to check the result;
- what must not be done afterwards.

Everything else the owner might reach for points the other way. The repo's own page, `docs/cutover.md`, says under "Rollback": "Restore the previous `PATH` entry and shell hook" (line 45). That page is titled "Zsh cutover runbook". My inference, not observed: an owner under stress, or a fresh agent asked to "roll envctl back", will find that page first.

Failure scenario: on day 3 the owner has made one Go `hide` or `ask`, so the index starts with
`envctl-index v1`. Something goes wrong. Someone follows `docs/cutover.md` and points `~/.local/bin/envctl`
back at the zsh tool by hand. From then on, every new shell runs the zsh `export` over a Go-format index. It
warns `ignoring invalid index line` for each line and exports nothing; `rehearsal-5.log:92-95` shows exactly
this state. The state can be repaired: `cutover rollback` then takes its Go branch. But that only works if
the person knows the helper exists.

The opposite mistake leads to the same state. After a correct rollback, running the versioned Go binary
directly for anything that writes puts the index back in the Go format, under a link that now points at the
zsh tool (`restore.go:205`, `store.go:187-209`). An example is `restore` of the Go archive from T7, which is
the only kind of archive that holds the week's changes (see noted 4).

Proposed fix:

1. Write one owner card, kept private because it names paths. For example, put it at `~/.local/share/envctl/ROLLBACK.md`, beside the snapshot folder and the copied helper (see noted 5), and add a pointer to it in the status file. The card should contain:
   1. Finish or close any envctl entry window, and stop any `envctl run` wrapper. If rollback names a pid, `ps -o pid=,command= -p PID` shows what it is.
   2. Run `~/Dev/envctl-go/.harness/staging/D-007/cutover rollback` (or the copied helper). Expect `rolled back: … -> ~/Dev/envctl/envctl`.
   3. Run it again. Expect `the index is already readable by the zsh tool; left as it is`.
   4. Open a new terminal and check the names: run `envctl list`, or the `shell-names` probe for a names-only set/unset view. Then restart the terminals and agent sessions that were open before; they keep their old environment.
   5. Act on each report line, as noted 1 and noted 3 describe.
   6. Make a zsh backup (`envctl backup`) once step 5 is done.
   7. Never relink `~/.local/bin/envctl` by hand, and never run `~/.local/share/envctl/bin/envctl-0.4.0` for anything that writes. If that cannot be avoided, run `cutover rollback` again afterwards.
2. Add one generic sentence to the "Rollback" section of the public `docs/cutover.md`, with no paths and no names: "Once the Go version has written the names index, pointing `PATH` back at the zsh tool is not enough: the zsh tool cannot read that index and exports nothing. Restore the pre-switch names file in the same step."

### noted 1 — rollback names the week's changes but gives no way back, and each change leaves a visible fault

Where: `cutover:175-177`; zsh tool `~/Dev/envctl/envctl:428`, `452`, `478-479`, `564`; `store.go:307-331`.

- **A name added through Go** (`set` or `ask` of a new name). After rollback:
  - new shells do not export it;
  - an agent's `envctl run --only NAME -- …` warns `--only names not in index (skipped)` and runs the child without it (`envctl:452`);
  - zsh `doctor` reports an orphan and exits 1 (`envctl:479`);
  - zsh `backup` reads only indexed names (`envctl:564`), so the credential is in no archive the zsh tool can read.

  The owner is likely to add credentials during the week, so this is the most likely case.
- **A name removed through Go.** Go `remove` deletes the Keychain item (`store.go:318`). After rollback, every new shell prints `warn: NAME in index but unreadable from Keychain (skipped)` to stderr (`envctl:428`), so each new terminal shows that credential's name. zsh `doctor` also fails (`envctl:478`). Exports of the other names are unaffected, because the zsh `export` skips the missing name and exits 0.

Proposed fix, cheapest first:

1. Make each report line carry its remedy.
   - Line 176: `… — to export it again: print -r -- NAME >> ~/.config/envctl/names`. The zsh tool sorts and deduplicates on read (`envctl:64`), so the value does not need to be typed again.
   - Line 177: `… — to clear it: envctl remove NAME --yes`. That command runs the zsh tool, where a missing Keychain item counts as success (`envctl:59-62`).
2. A decision for the owner, because it changes Decision 3's wording: restore the snapshot plus the names Go added with the `export` policy. The snapshot stays the base, which still protects against a Go fault that dropped names, and the additions keep working.

### noted 2 — the hidden-names warning also lists names that will not come back

Where: `cutover:173`, `cutover:178`.

`hidden` holds every hidden name in the Go index, including a name that was added through Go with `--hide` and so is not in the snapshot. That name is printed twice, with opposite meanings: `kept in Keychain but not listed after rollback: NAME` and `WARNING: hidden in Go, exported again into every new shell by the zsh tool: NAME`. Under stress, the owner cannot tell which line is true. I reproduced this on synthetic arrays (see "What I ran").

Proposed fix: after line 174, set `hidden=(${hidden:*snapnames})`, so the warning lists only names that the restored index exports. In the rehearsal, add a new name with `--hide` the same way SYNTH_NEW is added.

### noted 3 — after rollback, names the owner hid go into every new shell and agent, and the skill still says they never do

Where: `cutover:178`; `operator-skill/SKILL.md:68`, `90`; zsh tool `envctl:165-175`, `434-459`.

Hiding a name is the owner's protective choice. The zsh tool has no hidden policy, so after rollback each
hidden name that is in the snapshot goes into every new shell, and from there into every agent session
started from one. zsh `run` without `--only` also hands it to the child. Meanwhile the installed 0.4.0 skill
still tells agents "Hidden credentials never enter export" (`SKILL.md:90`), and that `run` without `--only`
gives the child "every export-visible credential" (`SKILL.md:68`). Under the zsh tool, both statements are
false.

The rollback prints a warning, but there is no remedy short of `remove`, which deletes the Keychain item.

Decision for the owner:

- (a) Accept the current behaviour, with the warning.
- (b) Leave hidden names out of the restored index. They stay in the Keychain, and zsh `doctor` then reports them as orphans. **I recommend (b)**, because it keeps the protective choice the owner already made. It does change Decision 3's "restore the saved names file".

### noted 4 — after rollback, the newest backups are ones the zsh tool cannot read

Where: `archive.go:107` (Go writes `envctl-backup v2`); zsh tool `envctl:673` (it accepts only v1);
`restore.go:205`.

T7's Go backup is v2, and so is every later Go backup. After rollback, zsh `restore` refuses them with `not an envctl-backup v1 archive`. The newest archive the zsh tool can read is the pre-switch one (UTC stamp 20261214-013825), and it holds none of the week's additions or rotations.

To restore a v2 archive, the owner needs the Go binary, and its `restore` writes the Go index under the zsh link. That is the failure described in must-fix 1.

Proposed fix, in the card:

- After rollback, put the added names back in the index (noted 1) and make a zsh backup straight away.
- If a v2 archive ever has to be restored after rollback, run the Go binary's `restore`, then run `cutover rollback` again. It will restore the snapshot and name what the archive added.

### noted 5 — the rollback helper lives only in a gitignored work folder, and save's advice can lose the snapshot

Where: `.gitignore:1` (`.harness/`); `cutover:93`, `cutover:94-97`.

The snapshot is outside the repository. The helper that uses it is only in `.harness/staging/D-007/`, which is untracked and ignored, and no record says where else a copy lives. Any of these during the week would remove the one step and leave only a hand-made rollback:

- a `git clean -fdx`;
- a fresh clone;
- a tidy-up of the staging folder.

Separately, while the index is still in the zsh format (today), `cutover save` stops with `a snapshot already exists …; move it aside to take a new one` (line 93). After the switch, following that advice moves the recovery point away. `save` then refuses at line 97, because the link now resolves to the Go binary, and `rollback` stops with `no snapshot`. Moving the folder back repairs this, but only if someone knows to do it.

Proposed fix:

- Copy the helper at its pinned sha beside the snapshot, for example to `~/.local/share/envctl/cutover`, and name that copy in the card.
- In `save`, run the link checks (lines 94-97) before the snapshot check (line 93), or reword line 93 as "do not move it after the switch".

### noted 6 — the 0.4.0 skill stays installed after rollback

Where: `operator-skill/SKILL.md:38`, `45`, `77-78`, `83`; zsh tool `envctl:1098-1104`, `1123-1125`;
`docs/cutover.md:46`; `D-007-status.md:27`.

Under the zsh tool, these all fail without writing anything:

- `ask`, `hide`, `unhide` and `skill` fail at the dispatcher as `unknown command`;
- `list --json` gets a usage error;
- `set NAME --hide` fails on an unknown flag.

`--no-interaction remove NAME --yes` does work through the zsh tool. Once rolled back, that is an ordinary zsh write and does not breach Decision 3. But it changes the index, so a later forward switch needs a fresh `save`.

`docs/cutover.md:46` says to restore the previous operator-skill targets. There were none: the status file records both targets as `create` before the install (line 27).

Proposed fix: one card line saying to remove the envctl skill with `npx skills` after rollback, and to reinstall it only with a forward switch.

### noted 7 — the guard against Go commands still running watches only the 0.4.0 file

Where: `cutover:20`, `cutover:29`, `cutover:158`, `cutover:191`.

Suppose a fixed Go build is installed and linked during the week, for example for the doctor hook-match
quirk. `go_pids` would not see that build's processes, so the protection against a late writer would lapse
without any message.

Proposed fix: also run `lsof` on the link's current target whenever that target is not the zsh tool. Or add a card line: "no other Go build until the seven days end, unless the helper is updated".

### noted 8 — the rehearsal used a stand-in for a Go removal

Where: `rehearse:102-103`; `rehearsal-5.log:126`, `131`.

SYNTH_D was "removed in Go" by deleting its index line only. Its Keychain item stayed, so after rollback the log shows SYNTH_D listed and exported again (log lines 126 and 131). A real Go `remove` deletes the item (`store.go:318`), so live state would show the per-shell warning from noted 1 instead.

The SYNTH_NEW stand-in is fair. It was added with `security add-generic-password`, and Go stores items through the same `security` tool (`store.go:53-55`).

Proposed fix: in the rehearsal, run `$R/bin/envctl --no-interaction remove SYNTH_D --yes`, and record the zsh `export` warning as the expected result.

## Checked and found sound

- **Values rotated through Go come back.** Go writes with the same `security -i` stream, `add-generic-password -a NAME -s SERVICE -w VALUE -U` (`store.go:53-55`), as the zsh `kc_set` (`envctl:48-50`). It reads with the same `find-generic-password -a -s -w` (`store.go:74`; `envctl:46`). The same `security` binary creates every item, so the zsh tool reads Go-written items, and a value rotated in the week is what new shells get after rollback.
- **Files left behind do not trip the zsh tool.**
  - The zsh tool reads only `names` and `backup-state` in the state folder (`envctl:13-14`), and it locks with a `.lock` directory (`envctl:75`).
  - It never looks at `.index-lock`, `backup-stamp`, Go's `names.tmp.*` or the helper's `names.cutover.*`.
  - Go never writes `backup-state`; it writes only `backup-stamp` (`backup.go:200`, `restore.go:390`).
  - The kept Go index is stored in the recovery folder, not the state folder (`cutover:179`).
- **Only these Go commands write the index.** The `writeIndex` callers are `set`/`ask` (`store.go:284`), `hide`/`unhide` (`store.go:304`), `remove` (`store.go:327`) and `restore` (`restore.go:205`). `backup`, `doctor`, `list`, `export` and `run` read under a shared lock. So "the first Go write" is exactly one of those four commands.
- **Every point of the week has a working branch.**
  - Today, with the index in the zsh format and identical to the snapshot, rollback only swaps the link (`cutover:185`, `188-193`).
  - With a Go-format index, it copies the Go index away and restores the snapshot (`cutover:171-183`).
  - With no index, it restores the snapshot (`cutover:168-170`).
  - A Go index with no hidden names does not trip `err_return` at line 178. I ran a synthetic replica, and line 190 uses the same `A && B` form and was reached in `rehearsal-5.log:119`.
- **The order is safe.** Rollback restores the index before it swaps the link. Go reads the zsh format (`store.go:147-170`), so a failure between the two steps leaves a working Go installation.
- **Go commands still running are seen.**
  - `envctl run` waits for its child (`delivery.go:140-146`), so a wrapper keeps the Go binary open and rollback refuses (`cutover:158-159`). This was rehearsed (`rehearsal-5.log:110-113`).
  - After rollback, zsh `run` uses `exec` (`envctl:459`) and leaves no wrapper.
  - The helper's `fcntl` lock and Go's `flock` block each other (`rehearsal-5.log:96-101`).
- **Open shells follow the swapped link.** zsh hashes the PATH entry, which is the link, not its target. I observed this on a synthetic link that was swapped while a shell was running. Open shells' next `envctl` call therefore goes to the zsh tool. Their environment does not change: rollback cannot reach it, and it does not try to.
- **The zsh `export` never breaks start-up.** It exits 0, sends warnings to stderr only, and skips an unreadable name without dropping the others (`envctl:424-431`). The `~/.zshrc` line is the same for both tools (Decision 5).
- **Nothing outside the helper can move the link or the snapshot.**
  - `chezmoi source-path` reports `~/.local/bin/envctl` and `~/.local/share/envctl` as not managed.
  - The chezmoi source has no `exact_` directory and no `.local` entry; its only envctl line is the `~/.zshrc` hook.
  - No Go source refers to `.local`.
- **No configuration bypasses the link.**
  - Counts of the Go binary's absolute path (`.local/share/envctl/bin`, `envctl-0.4.0`) are 0 in `~/.zshrc`, `~/.zshenv`, `~/.zprofile`, `~/.claude.json`, `~/.claude/settings.json`, `~/.claude/settings.local.json` and `~/.codex/config.toml`.
  - A recursive filename search of `~/.config`, `~/.agents`, `~/.codex` and `~/.claude` (without transcripts and caches) found no file.
  - None of those configuration files wraps a long-running process in `envctl run`, so stopping wrappers before rollback should rarely be needed.
- **Decision 3 holds during the week.** Nothing calls the zsh tool's path (T9). The skill calls `envctl` through PATH, so it reaches the Go binary until a rollback.

## Counts

must-fix: 1 · noted: 8

## What I ran and what I only read

Ran:

- `shasum -a 256` on the four pinned files.
- `ls -l` on `~/.local/bin/envctl` and `~/.claude/skills/envctl`.
- `chezmoi source-path` on `~/.local/bin/envctl` and `~/.local/share/envctl` (both not managed).
- A filename search of the chezmoi source for `exact_` directories and for `envctl`.
- Line counts, and filename-only searches, in the shell and agent configuration files named above, for the Go binary's absolute path and for `envctl run`. No file content was printed. The `envctl run` search also matched Codex session transcripts and `~/.codex/.codex-global-state.json` (with its `.bak`). I did not open them.
- Two zsh snippets on made-up strings, in a fresh `$TMPDIR` folder that is now in the bin:
  - a replica of `cutover:172-178` with synthetic names, which showed the double listing in noted 2 and no early return when no names are hidden;
  - a running shell with a synthetic tool on PATH whose link was swapped, which showed that the shell follows the new target.

Did not run:

- `cutover`, `rehearse` or `shell-names`, whether directly or by sourcing them;
- any `envctl` binary or the zsh tool;
- `security`.

Did not read anything under `~/.config/envctl`, `~/.local/share/envctl/cutover-recovery` or `~/Documents`, or `evidence/S2-names-*`.

Read only:

- `cutover`, `rehearse`, `shell-names` and `rehearsal-5.log`, all in full;
- `D-007-plan.md` and `D-007-status.md`, in full;
- `walkthrough-S1.md`, the earlier Opus S1 reply, and `docs/cutover.md`;
- `store.go`, `commands.go`, `delivery.go` and `operator-skill/SKILL.md`, in full;
- parts of `doctor.go`, `backup.go`, `restore.go`, `archive.go`, `launch.go` and `skill.go`;
- the archive decision record;
- from `~/Dev/envctl/envctl`: the helpers through `selected_names`, and `cmd_set`, `cmd_remove`, `cmd_export`, `cmd_run`, `cmd_doctor`, `cmd_backup`, the `restore` header check and the dispatcher.

# D-007 S1 — security audit reply (third reviewer: fresh Opus helper, read-only)

Reviewed: `.harness/staging/D-007/cutover`, sha256 `52eaa944f71708cac8558efa388b7a61452bf5d49df32bc7dbfa41b419b2c78d`.
`shasum -a 256` shows these exact bytes, and all `cutover:N` references point into them. The rehearsal
script (`a966104273b5…`) and `evidence/rehearsal-3.log` (`1c6471e282b8…`) also match their pins.

## Answer

**No step of the helper lets a secret value reach the terminal, disk, logs, a process listing or the agent.** Values travel from each tool's stdout into the helper's own memory and come out only as a name with `same` or `different`. `save` and `parity` change nothing except the names-only snapshot folder.
**One gap remains in the way back, and it belongs to a later slice:** `rollback` can print `rolled back` while a Go command that was already running writes the Go-format index back after rollback exits. The zsh tool then exports nothing until rollback is run again. Fix this before rollback is used on live state; it does not block the stage 2 `save` and `parity`.

## Findings

### must-fix 1 — rollback's lock does not hold back Go commands that are already in flight
`cutover:140`, `cutover:166-169`; `store.go:221-232`; `commands.go:174-178`; `launch.go:24`.

The exclusive lock at 140 blocks Go readers and writers only while the helper is running. I confirmed that the lock works in both directions on this host (details under "What I ran"). The lock is released when the process exits, after the link swap. Two kinds of Go command can still write after that:

- **A writer queued behind the lock.** `lockIndex` polls without blocking for up to 5 s (`store.go:221-232`). A `hide`, `remove` or `set` that starts while rollback holds the lock gets the lock as soon as rollback exits. It reads the restored zsh-format index (Go accepts that format) and writes it back with the `envctl-index v1` header (`store.go:194`, `205`).
- **A `set` or `ask` with its entry window still open.** These commands ask for the value first and take the lock only afterwards (`commands.go:174-178`), and the entry window can stay open for up to 5 minutes (`launch.go:24`). In this product an agent can start such an entry, so the gap can last minutes, not seconds.

Either way, rollback has already printed `rolled back` (169), but the index is in the Go format again. Every new shell's `eval "$(envctl export)"` then exports nothing, which is the trap shown in `rehearsal-3.log:81-83`. No value is lost, and running rollback again repairs it (148 detects the Go format, restores the snapshot and reports the late name as kept). The cost is a false success line and shells without credentials until someone notices. I reproduced the queued-writer case with stand-ins: a `zsystem flock` holder for rollback and a 5-second non-blocking `flock` poller for Go. The poller got the lock as the holder exited, and the file ended with the Go header.

This is the remaining part of Kimi's must-fix 5 (the "reverse interleaving") and Sonnet's N8. The triage records both as fixed.

Proposed fix, smallest first:
1. After the swap at 166, keep holding the lock for 6 s (longer than Go's 5 s wait), then re-run the check at 168 before printing success. This closes the queued-writer case.
2. Before taking the lock at 140, refuse while any process is running the Go binary, so an open entry window blocks rollback. The process match must be rehearsed with a process started through the PATH link, because the visible process name may be the link's or the binary's.
3. In the rollback runbook: close any open envctl entry windows and agent sessions first. Afterwards, run `cutover rollback` a second time; it must print `the index is already readable by the zsh tool; left as it is`. Then open a fresh shell and compare the exported names.

### noted 1 — the helper reads its configuration from an environment that holds every credential
`cutover:13-18`, and the messages and arguments that use those variables: 56, 75, 82, 94, 126, 128, 132.

The owner's shell exports every credential, and the helper inherits that environment (as the header says at line 6). `: ${VAR:=default}` keeps any inherited value. Suppose a credential were named `ENVCTL_DIR`, `ENVCTL_SERVICE`, `ZSH_ENVCTL`, `GO_ENVCTL`, `ENVCTL_LINK` or `CUTOVER_RECOVERY`. Its value would become a path that the helper prints, for example `no index at <value>/names` (75) or `saved: … in <value>` (94). For `ZSH_ENVCTL` or `GO_ENVCTL` the value would also land in `env`'s argv at line 56, where `ps` can see it. The same would happen for credentials named `HOME` or `PATH`. Such names are very unlikely, but this is the one path I found from a value to the terminal or to argv. I did not check the live names, because the rules forbid it.

Fix: before stage 2, the owner runs one names-only count:
`envctl list | grep -c -x -E 'ENVCTL_DIR|ENVCTL_SERVICE|ZSH_ENVCTL|GO_ENVCTL|ENVCTL_LINK|CUTOVER_RECOVERY|HOME|PATH|LC_ALL'` → expect `0`.
If the helper is revised for later slices, rename its own override variables to a prefix that no credential would use.

### noted 2 — temporary files are left behind on failure, and the link targets are checked late or loosely
`cutover:128-129`, `cutover:145-146`, `cutover:158-160`, `cutover:167`.

- If `switch` or `rollback` fails after `ln -sfn`, `envctl.cutover-<pid>` stays in `~/.local/bin`, a directory on PATH. The cases are 129, 146, or any error-return between 145 and 166.
- If rollback fails between 158 and 160, `names.cutover.XXXXXX` stays in the state folder.
- `-x` is also true for a directory (126, 129, 146).
- Rollback checks that the restored link reaches the zsh tool only after the swap (167), not before it.

Nothing is destroyed in any of these cases. Fix:
- Add an EXIT trap that removes the helper's own temporary link and index copy.
- At 129 and 146, test `-f`, and at 146 also `$tmp -ef $ZSH_ENVCTL`, so that a wrong target changes nothing.

### noted 3 — rollback's report misses removals, and a missing index is not restored
`cutover:148-164`.

The report names credentials Go added (152-153). It does not name snapshot names that Go removed (`${snapnames:|cur}`). Those names come back into the zsh index with no Keychain item behind them. The zsh tool then warns `… in index but unreadable from Keychain (skipped)` at every shell start (`~/Dev/envctl/envctl:428`).

Separately, if the live index is missing, 148 takes the "already readable" branch, so the snapshot is not restored and the zsh tool exports nothing.

Fix:
- Print `listed again after rollback but removed in Go: NAME` for that set.
- Treat a missing index like a Go-format one: `[[ ! -e $names ]] || is_go_index $names`.

### noted 4 — two rehearsal steps prove less than the log suggests
`rehearse:98-100`, `rehearse:93-95`; `rehearsal-3.log:84-94`.

- The "stale temp link" step plants `envctl.cutover-new`, a name the final helper never uses: it uses `.cutover-$$` (127, 144). So `rehearsal-3.log:89-94` says nothing about leftover temporary links.
- The lock step covers only one direction: a `flock` holder blocking rollback. I tested the other direction (a rollback-style holder blocking Go-style `flock`, which is blocked) and the late-writer case in must-fix 1.
- Nothing rehearses `switch` refusing a link that changed since save (122-123).

Fix: replace the temporary-link step with one that fails after `ln` and checks for cleanup (noted 2). Once must-fix 1 is fixed, add a late-writer step.

### noted 5 — the stage-1 walkthrough checks the backup against itself, not against the live index
`.harness/staging/D-007/walkthrough-S1.md:8-12`; `~/Dev/envctl/envctl:573`, `620-622`.

The zsh backup skips unreadable names with only a warning (573). Step 3 compares the dry-run count with step 2's count. Both counts could therefore fall short of the live index, which breaks the recovery-point contract ("lists exactly the names in the live index").

In a terminal, the zsh backup also prints its rendered form, `backup complete — K of N names · service envctl` (620-622), not the plain `backup: … (N names …)` line the walkthrough shows.

Fix: ask the owner to report that `K of N` line and expect K = N. The agent then checks that four counts agree: the backup's N, the dry run's `skip=` count, `saved: N names` and `parity: N indexed names`.

## Earlier must-fix findings against the final bytes

| Finding | Closed? | Where | New problem introduced? |
|---|---|---|---|
| Sonnet M1: parity passes on nothing and skips unread names | Closed | 98-100 (index-driven, refuses an empty index), 105, 109 (`missing-from-both`); log 20-34 | None |
| Sonnet M2: empty link target, non-symlink replaced | Closed | 79-82 (symlink, checked `readlink`, non-empty, `-ef` zsh tool); 85 before 92 (`names` written last); 122 | None |
| Sonnet M3: stale snapshot accepted and restored | Closed | 124-125 (`cmp` at switch); 148, 162-163 (restore only over a Go-format index) | Missing-index case (noted 3) |
| Sonnet M4: half-failed rollback loses its report | Closed | 153-154 (report before any change); 144-146 (link prepared first, `ln -sfn`, `-x`); 155 (`mktemp`) | Temporary link left on failure (noted 2) |
| Kimi 1: `eval` of export output | Closed | 53-71 (strict parser, no execution, refusals name a line number only); log 43-46 | None; see "checked and found sound" |
| Kimi 2: values in a child's environment | Closed | 56: values only flow out of the tool's stdout; no child is started while holding values | Config-name residue (noted 1) |
| Kimi 3: parity incomplete, `PWD` subtraction | Closed | Index-driven verdicts, no subtraction; `PWD` in log 2, 13 | None |
| Kimi 4: unusable rollback target recorded | Closed | Same as Sonnet M2 | None |
| Kimi 5: rollback not synchronised with Go writers | **Partly** | 139-141 hold Go's lock for the whole critical section | Writers already in flight still land after exit (must-fix 1) |
| Kimi 6: repeated rollback overwrites the Go copy | Closed | 155 (`mktemp`), copy only in the Go branch; log 106-112 | None |

Of the earlier noted items: xtrace is off (8). Keys are validated before printing (43, 64). The folder mode is enforced and copies are compared (84, 88, 91). `GO_ENVCTL` must be absolute (126). `LC_ALL=C` is set (10). Kimi 7 is mostly closed (noted 2).

## Checked and found sound

- **No value in argv or a child's environment.** The only children started during `parity` are `env -i … "$bin" export` (56), and its argv holds paths and the service name. Each tool's `security` call carries only names in argv (`~/Dev/envctl/envctl` `kc_get`; `store.go:74`). No value is in any child's environment.
- **The parser is non-executing and exact.** I tested a replica of 61-69, using the zsh tool's exact quoting (`envctl:425-426`), on made-up values: `a'b`, `''`, `'`, `x'\'`, `\'\`, `'\''`, `a=b c`, `` $(id)`id` ``, the empty value, and `it''s '''q'''`. All decode exactly. Malformed lines are refused with a line number only.
  - An empty name (`export =x`) aborts through `no_unset` (`valid_name: 1: parameter not set`, exit 1). That is still safe and prints no value.
  - Go uses the same encoding (`entry.go:146-148`, `delivery.go:115`). Equal decoded values therefore mean byte-identical export lines, so `same` holds whatever options the owner's shell has.
- **Values with odd bytes cannot break the parser into a leak.** Both tools accept only single-line printable ASCII (`validate.go:25-35`; `envctl` `check_value`). From memory and not observed, because the rules forbid running `security`: `security -w` prints any other stored value as one line of hex, identically for both tools. If a raw multi-line value ever appeared, the parser would stop at its first line with a line number only.
- **No value in a message.** `die` messages carry labels, paths and line numbers (20, 38, 43, 57, 61, 64, 66, 68). `cmp -s` is silent. No message from `cp`, `mv`, `ln`, `mktemp` or `head` can contain a value, because none of them touches one.
- **xtrace cannot expose a value.** It is turned off at line 8, before any value exists, and `zsh -f` reads no rc files.
- **No temporary file holds a value.** Every file the helper writes holds only names or a path.
- **The lock works in both directions.** zsh's `zsystem flock` uses `fcntl` locks and Go uses `flock(2)`. On this host each blocks the other, both exclusive and shared (observed).
- **No path destroys the only copy of an index or snapshot.**
  - `save` refuses to replace `names` (78) and writes it last (92).
  - `rollback` copies the Go index to a unique file and compares it before replacing anything (155-157). It copies the snapshot rather than moving it (159). Both renames happen within one directory, so each is atomic.
- **A failure partway through leaves a state that a rerun handles.**
  - `save` writes `names` last.
  - `rollback` restores the index before the link; Go reads a zsh-format index, so a failure in between still works (`store.go:137-172`).
- **The stage-1 Go dry run writes nothing except the accepted empty `.index-lock` (and `chmod 700` of the state folder).** It returns before any apply (`restore.go:371-374`), reports conflicts as names only (367-369), and decrypts in memory. Go never touches `backup-state`.
- **The live PATH link fits `save`'s guards.** `ls -l ~/.local/bin/envctl` shows an absolute symlink to `~/Dev/envctl/envctl`, so 79-82 will pass.

## What I ran and what I only read

Ran:
- `shasum -a 256` on the three pinned files.
- `ls -l ~/.local/bin/envctl`.
- `ls -ld ~/.local/share/envctl`. It does not exist yet, so nothing under it was read.
- `/bin/zsh --version` (5.9).
- `man zshmodules`, which confirms that `zsystem flock` uses `fcntl`.
- In a fresh `$TMPDIR` folder, now in the bin: a `zsystem flock` against Perl `flock` interop test in both directions; a replica of the parser lines on made-up strings; and the late-writer stand-in described in must-fix 1.

Did not run: `cutover` or `rehearse` (not even by sourcing them), `security`, either envctl binary, or anything under `~/.config/envctl`, `~/.local/share/envctl` or `~/Documents`.

Read only:
- `cutover` and `rehearse` (both in full), `rehearsal-3.log`, `walkthrough-S1.md`.
- Both earlier review replies, `D-007-status.md`, and parts of `D-007-plan.md`.
- From `~/Dev/envctl/envctl`: the helpers, `read_index`, `lock_index`, `cmd_export`, `cmd_backup`, `tui_on` and `backup_report_render`.
- `store.go`, `delivery.go`, `entry.go`, `restore.go`, `validate.go`, `config.go`, and parts of `archive.go`, `passphrase.go`, `commands.go` and `launch.go`.

## Counts

Must-fix: 1 (blocks the rollback slice, not stage 2's `save` and `parity`). Noted: 5.

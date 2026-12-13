# D-007 S1 — security audit reply

Reviewer role: security auditor, slice S1 (prove and prepare). Reviewed `.harness/staging/D-007/cutover`
(line numbers below are that file's), read against the zsh tool (`~/Dev/envctl/envctl`: `cmd_export`,
`kc_get`, `read_index`, `lock_index`), the Go sources (`delivery.go`, `store.go`, `doctor.go`), the
D-007 spec and plan, the two rehearsal logs, and `quality-baseline.md`.

What I ran: a handful of isolated zsh snippets on synthetic strings in a temporary folder (since
trashed) to confirm behaviours my findings rest on. I did not run `cutover`, touch the Keychain, read
a value, or change anything except this file.

## Answer

**No path in the three scripts' code lets a secret value reach the terminal, disk, logs, `ps` argv or the
agent.** Values travel only as bytes through pipes: tool stdout → shell variable → decoder stdin →
decoder environment → `env -0` stdout → shell variable. The only print sites (60–65) emit a map key
plus a fixed word. `save` and `rollback` never touch a value. No heredoc, here-string or temp file
carries a value, and every child's argv holds only names, paths and the service name.

Two residues, both small: values sit in the *environment* of the short-lived decoder shell (N1), and
`zsh -x` would trace them (N2). Neither is reachable by the normal run.

**The larger risk is not leakage but a false `all same`.** The parity check can pass on nothing (M1), and
the way back can be missing or stale in three ways (M2, M3, M4). Those are the findings to fix before
the owner runs this on real secrets.

Output carries real credential names by design. That is fine in the owner's terminal. If the owner pastes
it to the agent, names (not values) reach it, and Decision 8 keeps names out of records: record counts only.

## Must-fix (4)

### M1. `parity` can pass on nothing, and ignores names neither tool delivers
`cutover:58-65`, `27-31`.
`all` is built only from names that were delivered. Two consequences:
- If both tools deliver nothing — wrong `ENVCTL_DIR`, locked or denied Keychain, `security` missing (the
  zsh tool's `export` deliberately exits 0 "to never break shell startup"), a decoder parse failure on
  both sides — then `all` is empty, `bad` stays 0 and the script prints `parity: 0 names, all same` and
  exits 0. I reproduced that exact logic on synthetic input: `copy ok, 0 keys`, `parity: 0 names, all
  same`, `exit=0`.
- A name in the index that neither tool can read is never in `all`, so it is never printed and the
  count is one short. Acceptance 3 says "for every live name".

Because stderr is discarded (27, 29, 30), the owner gets no hint either way.

Fix: take the name set from the index as well, and refuse an empty comparison.
```zsh
local -a idx; idx=(${(f)"$(index_names $ENVCTL_DIR/names)"})
all=(${(ou)idx} ${(ou)${(k)z}} ${(ou)${(k)g}}); all=(${(ou)all})
(( ${#all} )) || die "nothing to compare; check ENVCTL_DIR and Keychain access"
```
In the loop, add a `missing-from-both` verdict (neither map has the name) that sets `bad=1`. Print
`parity: N names (index M)`. Optionally print each tool's exit status in the two `die` lines (a number,
never stderr).

### M2. `save` can record an empty link target; `switch` then replaces a non-symlink; rollback refuses
`cutover:47`, `70`, `73`, `81`.
`print -r -- "$(readlink -- $ENVCTL_LINK)" > …` swallows `readlink`'s failure: it sits inside a command
argument, so `err_return` never sees it. If `ENVCTL_LINK` is not a symlink, `save` returns 0 and writes a
one-byte `previous-link`. I reproduced this: `save step returned 0`, `-f previous-link` true, 1 byte, and
rollback's line-81 test would `die`.
- `switch` gates only on `-f` (70), so it proceeds; `mv -f` (73) replaces whatever is at the link path. If
  that was a regular file or wrapper, it is the only copy of the old entry point, destroyed.
- Rollback then dies at 81 before restoring anything: no way back through the script.
- The folder now holds `names`, so `save` refuses to run again (43) and the owner must clear it by hand.

Today's live link is a symlink to the zsh checkout (observed with `ls -l`), so this does not trigger on
the real machine as it stands. The failure mode is the severe one, and the guard costs four lines.

Fix:
- In `save`: `[[ -L $ENVCTL_LINK ]] || die`; `prev=$(readlink -- $ENVCTL_LINK) || die`; `[[ -n $prev ]] ||
  die`; `[[ -x $ENVCTL_LINK ]] || die "link does not resolve"`.
- Write `previous-link` first and `names` (the "snapshot exists" sentinel) last, so a half-finished
  `save` can be re-run.
- In `switch`: re-check `[[ -L $ENVCTL_LINK ]]`, that `previous-link` is non-empty, and that
  `readlink $ENVCTL_LINK` equals it.

### M3. `switch` accepts a stale snapshot, and rollback would restore it
`cutover:43`, `70`, `78`, `85-89`.
The only link between the snapshot and the live index is that the file exists. Scenario: `save`, then
the owner adds or removes a credential with the zsh tool, or does a first cutover, rolls back, and
retries days later (`save` refuses to replace the snapshot, so the old one stays). `switch` goes ahead;
Go writes; `rollback` restores the older index. The newer names are gone from the zsh tool's `list` and
`export`. The report labels them "kept in Keychain but not listed after rollback", as if Go had added
them. Values are safe in the Keychain, but getting them listed again means retyping or restoring an
archive. The same happens if the owner runs `rollback` before ever switching: the live zsh index is
overwritten by the snapshot.

Fix:
- `switch`: `cmp -s $CUTOVER_RECOVERY/names $ENVCTL_DIR/names || die "the index changed since save; run save again after clearing the old snapshot"`.
- `rollback`: restore the index only when the live one is Go-format (`is_go_index $names`). A zsh-format
  index is already readable by the zsh tool; overwriting it can only lose names. Still repoint the link.

### M4. A rollback that fails halfway loses its report, and the hidden-name warning with it
`cutover:83-84`, `88-94`, `90`.
The index is restored at 89 and the link swapped at 90-91, but the `added`/`hidden` lists print only at
92-94. If `ln -s` fails — I reproduced `ln: …cutover-new: File exists`, exit 1, with a leftover temp
link from any earlier interrupted run — the index is already back in zsh format and the link still
points at Go. A second `rollback` run recomputes both lists from the restored index, finds them empty,
and says `rolled back`. The owner then never learns which credentials Go had hidden. The zsh tool now
exports those again into every shell, the agent's included. `names.go-<ts>` still holds the evidence,
but nothing tells the owner to look.

The order index-then-link is the right one (a failure leaves Go reading a zsh-format index, which it
accepts, `store.go:137-172`; the reverse leaves the zsh tool facing a Go-format index and exporting
nothing). Keep it.

Fix:
- Print the `added` and `hidden` lines before mutating anything, and make the hidden-name line prominent,
  since it widens exposure.
- Use `ln -sfn` for the temp link (it is this script's own name; forcing is safe).
- Check the temp link resolves (`[[ -x $tmp ]]`) before `mv`.
- Give the `names.go-…` copy a unique suffix (add `$$`; a same-second second run would overwrite the only
  Go-format copy).
- Apply the same `ln -sfn` and resolve check in `switch` (72-73).

## Noted (10)

**N1. Header comment overstates containment.** `cutover:3-4` says values stay "inside this process and
its pipes". They also sit in the environment of the decoder `/bin/zsh` and `env` for the length of the
call (29-30). I tested `ps eww` on a resident synthetic `/bin/zsh` child: it did not show the
environment on this host. I did not test other same-user readers. The exposure is far smaller than the
owner's shells, which hold every value permanently. Fix: say so in the comment. No code change.

**N2. xtrace is not switched off.** `cutover:5-6`. I confirmed `emulate -L zsh` leaves `xtrace` on
(`zsh -fx -c 'emulate -L zsh; …'` printed `on`). `zsh -x cutover parity` would trace the expanded
comparison at 62 to stderr, values included. Only a deliberate `-x` triggers it. Fix: `unsetopt xtrace verbose`
after `emulate`.

**N3. Base-environment subtraction hides name collisions.** `cutover:29-35`. The base set is
`PATH HOME LOGNAME SHLVL PWD OLDPWD _` (observed). A credential with one of those names is dropped from
both sides and never reported, so parity says nothing about it. It is unlikely and silent. Fix: skip a base
name only when it is not in the index, or print `unchecked` for any index name that collides.

**N4. The decoder trusts the whole export output, and print sites trust the keys.** `cutover:30`, `60-65`.
Today both tools print only `export NAME='…'` on stdout (warnings go to stderr: zsh `cmd_export` uses
`warn … >&2`; Go `writeDeliveryWarnings`). A parse error anywhere aborts the whole `eval`, so that side
reads as empty: it fails safe, except with M1. If a tool ever printed extra executable text on stdout, the
decoded "keys" could contain it, and 60-63 would print them. Fix, as defence in depth: before printing,
require `[[ $n =~ '^[A-Za-z_][A-Za-z0-9_]*$' ]]`; otherwise print `?` and set `bad=1`.

**N5. `save` does not enforce the folder mode or verify its copy.** `cutover:44-48`. `mkdir -p -m 700`
sets the mode only on a newly created leaf, and `~/.local/share/envctl` does not exist yet (observed), so
it is created with the default mode. Files are `chmod 600` at 48 and hold names only, so no value is at
stake. Fix: `chmod 700 $CUTOVER_RECOVERY` after `mkdir`, and `cmp -s` each copy against its source.

**N6. Go reads write `.index-lock` and chmod the state directory.** `store.go:176-184`, `213-218`.
`deliveryValues` takes a shared lock, which creates `.index-lock` and runs `ensureDir` (`MkdirAll` and
`chmod 0700`). Decision 2 says "only reads". The rehearsal already saw the empty file, and index bytes
stay unchanged. The zsh tool uses a `.lock` directory, and Go's `doctor` copes with the file
(`doctor.go:33-37`), so it is harmless. Record it as an accepted side effect in the delta status so S2's
"unchanged" check does not trip on it.

**N7. `switch` and `rollback` do not check the new link resolves.** `cutover:72-73`, `90-91`. A relative
`GO_ENVCTL` makes a dangling link (`-x` at 71 is tested from the current directory). A dangling `envctl`
on PATH makes shell start-up export nothing. Fix: require `GO_ENVCTL` to start with `/`, and test
`[[ -x $tmp ]]` before `mv` (see M4).

**N8. Rollback takes no lock.** `cutover:88-91`. A Go `add` or `hide` in flight can rename a Go-format
index over the restored one after the link moves back, recreating the trap. Go locks `.index-lock` with
`flock` (`store.go:217-223`), so `zsystem flock` from `zsh/system` would cooperate. At minimum, document
"no envctl command running elsewhere" in the runbook.

**N9. Locale is not pinned.** `cutover:18`, `83`. `sort -u` and `comm` run under the owner's locale. The
zsh tool forces `LC_ALL=C` (`envctl:9`). I did not demonstrate a mismatch. Fix: `LC_ALL=C` on both.

**N10. Evidence gap.** `evidence/rehearsal-1.log:33-34` shows `sed: --: No such file or directory`, from an
earlier draft of `index_names`. `rehearsal-2.log` re-ran only `rollback`. No logged run of the final
`save`, `parity` or `switch` post-dates the last edit (script and both logs share a 15:18 timestamp). I did
not rerun anything. Before the owner's live run, do one synthetic pass on the final bytes that includes
the failing cases above: empty service or wrong `ENVCTL_DIR`, a non-symlink link, a stale snapshot, a
stale temp link, and a collision name.

## Checked and found sound

- Argv: children get names, paths, service and `HOME` only (27, 29-30). Both tools' `security` calls put
  only names in argv (`envctl:kc_get`; `store.go:get`).
- Decoder stderr: `2>/dev/null` binds to the last stage (`env`), whose stderr the child shell inherits.
  The left side is the `print` builtin, so there is no other stderr source.
- Outer shell: values are only assigned, or compared in `[[ "$z[$n]" == "$g[$n]" ]]` with a quoted
  right-hand side, so the comparison is literal, not a pattern. A missing key under `no_unset` reports the
  key only (`a[missing]: parameter not set`, observed).
- No value touches disk: no heredoc, here-string or temp file. The one process substitution (83) carries
  names. `$(<file)` reads only `previous-link`.
- Rollback never destroys the only index. The live file is copied to `names.go-<ts>` before it is
  replaced (85-87), `err_return` aborts if that copy fails, and the snapshot is copied, not moved. Mode
  stays 0600 through `cp -p`. Caveat: the one-second suffix (M4).
- `mv -f` of a same-directory temp link is an atomic rename. The `[[ … ]] && …` lines do not trip
  `err_return`.

## Count

Must-fix: 4. Noted: 10.

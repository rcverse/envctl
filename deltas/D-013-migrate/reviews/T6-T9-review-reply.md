# carbon's reply, 2026-12-25, on commit 2f67b62

Verbatim, except that paths on this Mac are written relative to the repository.

**Verdict:** Neither check shows a value or partial value, but the two checks can let a stale key overwrite a newer unseen one, silently strip a moved key out of a derived variable while reporting that moved keys load, falsely approve pre-move environments (`TZ` paths, `tmux` at `SHLVL=1`, pre-move editor apps), and block valid keys on unquoted `bye`/`logout`/`exit` arguments or in non-login shells.

---

## Findings

### Critical

#### 1. `Disagrees` waives derived-variable checks whenever `SetAt` sees any mention of the other variable in a read file
- **Where:** [internal/startup/scan.go:601-609](../../../internal/startup/scan.go#L601-L609), [internal/startup/edit.go:169-171](../../../internal/startup/edit.go#L169-L171), [internal/startup/parse.go:167-182](../../../internal/startup/parse.go#L167-L182)
- **What triggers it:** Another exported variable in the terminal (e.g. `AUTH="Bearer ..."`) contains `key.Value` (8+ characters), and either:
  1. any read startup file mentions `AUTH` without a `$` prefix — including `unset AUTH`, `export AUTH=""`, `typeset -x AUTH`, `[[ -v AUTH ]]`, or `AUTH` inside a quoted string (`echo "AUTH"`, `alias x='AUTH'`) — while an unseen file (such as one loaded in a loop or `if` block) sets `export AUTH="Bearer $BUILT_KEY"`; or
  2. a read startup file sets `export AUTH="$(auth-helper)"`, where `auth-helper` reads `$BUILT_KEY` from the environment without naming `BUILT_KEY` on that line.
- **Evidence:** `Disagrees` skips `whyBuilt(name)` whenever `_, seen := s.SetAt(name)` is true, assuming `// usedTooEarly judges the lines envctl can read.` `SetAt` delegates to `uses`, which scans `text` (quotes unmasked) and returns `mayChange = true` on any non-read mention of `name` — conservative for `--undo`, unsafe when negated (`!seen`). Meanwhile `usedTooEarly` checks only lines that explicitly spell `key.Name`.
  Proven in a scratch copy against real `zsh -lic` and the throwaway Keychain:
  - With `unset AUTH`, `export BUILT_KEY=synthetic-built`, and a `~/parts/*.zsh` loop setting `export AUTH="Bearer $BUILT_KEY"`, `envctl migrate` offered `BUILT_KEY` (ticked), removed its line, and appended `eval "$(envctl export)"` *below* the loop. A new login terminal then got `AUTH="Bearer "` (key lost from `AUTH`), and running `envctl migrate` in that new terminal printed `✓ 1 moved key loads in this terminal.`
  - With `export BUILT_KEY=synthetic-built` and `export AUTH="$(auth-helper)"` in `~/.zshrc` alone (no unseen files), `migrate` likewise moved `BUILT_KEY`, emptied `AUTH` to `"Bearer "`, and reported `✓ 1 moved key loads in this terminal.`
- **Smallest repair:** Only exempt `name` in `Disagrees` when `name` is another `s.Keys` entry whose literal `Value` already contains `key.Value` (e.g. `export SAME=synthetic-one`), or when every read line touching `name` is a plain assignment that explicitly reads `key.Name` (which `usedTooEarly` actually inspects) and cannot be overridden later.

#### 2. `move` assumes `envctl` loaded `saved` and every `store.Export` index entry even when no hook ran or the saved value differs
- **Where:** [internal/cli/migrate.go:166-174](../../../internal/cli/migrate.go#L166-L174), [internal/startup/scan.go:592-605](../../../internal/startup/scan.go#L592-L605)
- **What triggers it:**
  1. A derived variable `AUTH` happens to exist in `envctl`'s index as `store.Export` (holding an unrelated value or missing from Keychain), while an unseen startup file sets `export AUTH="Bearer $BUILT_KEY"`.
  2. `ONE_KEY` is already saved in `envctl` as `synthetic-newer` (`store.Export`), `~/.zshrc` has **no** loading line (`s.hook == 0`) or has its loading line *above* `export ONE_KEY=synthetic-older`, and a later unseen file (`~/parts/a.zsh`) sets `export ONE_KEY=synthetic-newer`. The user presses `U` ("use this file's value").
- **Evidence:** `move` defines `loads := func(name string) bool { return index[name] == store.Export }` without fetching Keychain values for non-scanned index names or checking whether `~/.zshrc` has a working loading line after the line in question:
  - In `scan.go:602`, `loads("AUTH")` returns `true` solely from `index["AUTH"] == store.Export`, even when `here["AUTH"]` does not match `envctl`'s saved value for `AUTH` and `s.hook == 0`. Proven in scratch acceptance run: with `AUTH="unrelated-saved"` in `envctl` and `export AUTH="Bearer $BUILT_KEY"` in `parts/a.zsh`, moving `BUILT_KEY` to Command scope succeeded with exit 0 and left `AUTH="Bearer "` in new terminals.
  - In `scan.go:595`, `value == saved` waives `whyOtherValue` even when `s.hook == 0` (so `envctl` never loaded `saved`; `parts/a.zsh` did). Proven in scratch acceptance run: `migrate` offered `~/.zshrc`'s stale `synthetic-older` instead of refusing it; pressing `U` overwrote Keychain's `synthetic-newer` with `synthetic-older`, removed the line, and appended `eval "$(envctl export)"` *below* `parts/a.zsh`, causing every new terminal to get `ONE_KEY=synthetic-older` while the second `envctl migrate` run printed `✓ 1 moved key loads in this terminal.`
- **Smallest repair:** Only pass non-empty `saved` when `~/.zshrc` already has a working loading line (`s.hook > 0`) that runs after `key`'s places (and not before `~/.zlogin` if `key` is in `~/.zlogin`); only let `loads(name)` exempt `name` when `s.hook > 0` and `here[name]` equals `envctl`'s saved value for `name`.

#### 3. `move` trusts `os.Environ()` without checking `ChangedSince(opened)` or nested shells, letting an older terminal permanently install a stale key
- **Where:** [internal/cli/migrate.go:171-177](../../../internal/cli/migrate.go#L171-L177), [internal/cli/migrate.go:237-241](../../../internal/cli/migrate.go#L237-L241)
- **What triggers it:** In an already-open terminal (loaded when `~/.zshrc` had `export ONE_KEY=synthetic-older`), the user edits `~/.zshrc` — for instance adding a loop or multi-line `if` block that sources `export ONE_KEY=synthetic-newer` — and runs `envctl migrate` before opening a new terminal.
- **Evidence:** Acceptance 18 and [internal/startup/scan.go:584](../../../internal/startup/scan.go#L584) assume *"the terminal envctl runs in ... has already run the startup files"*. `checkMoved` verifies `!m.scan.ChangedSince(opened)`, whereas `move` does not check `terminalOpened()` / `ChangedSince(opened)` (or `SHLVL > 1`) before calling `Disagrees`.
  Proven in scratch acceptance run: inside an open terminal where `.zshrc` was appended with a `~/parts/*.zsh` loop setting `ONE_KEY=synthetic-newer`, `envctl migrate` saw the pre-edit environment (`ONE_KEY=synthetic-older`), matched `.zshrc`'s stale line, copied `synthetic-older` to Keychain, deleted the line, and appended `eval "$(envctl export)"` *below* the loop. Every new terminal from then on had `parts/a.zsh` clobbered by `synthetic-older`, and `envctl migrate` in a new terminal reported `✓ 1 moved key loads in this terminal.`
- **Smallest repair:** Query microsecond session start time (see Finding 4) and refuse to offer keys (or require a fresh top-level terminal) when `!known || m.scan.ChangedSince(opened)` before `Disagrees` runs.

---

### High

#### 4. `terminalOpened` diverges between setuid `/bin/ps` and Go's `time.Local` on path-valued `TZ` (and is ambiguous across DST fall-back)
- **Where:** [internal/cli/migrate.go:277-293](../../../internal/cli/migrate.go#L277-L293)
- **What triggers it:** `TZ` in the shell environment is set to a zoneinfo path (e.g. `export TZ=:/usr/share/zoneinfo/UTC` or `TZ=:/usr/share/zoneinfo/America/Los_Angeles`, a classic Unix dotfile idiom) on a Mac whose `/etc/localtime` has a greater UTC offset, or a terminal opens during the autumn DST fall-back hour (`time.ANSIC` carries no numeric offset).
- **Evidence:** On macOS `/bin/ps` is setuid root (`-rwsr-xr-x`). Under `issetugid()`, macOS `libc` ignores path-valued `TZ` and prints `lstart=` in `/etc/localtime`, whereas Go's `time.Local` in non-setuid `envctl` honours `TZ`.
  Proven by running on this host (`+0800`): with `TZ=:/usr/share/zoneinfo/UTC`, `terminalOpened()` returned a timestamp **8 hours in the future**; with `TZ=:/usr/share/zoneinfo/Pacific/Honolulu`, `.zshrc` modified 30 minutes *after* the terminal opened, and **no loading line in `.zshrc`**, `checkMoved` bypassed `ChangedSince(opened)` and printed `✓ 1 moved key loads in this terminal.`
- **Smallest repair:** On darwin, read `unix.SysctlKinfoProc("kern.proc.pid", leader)` (`Proc.P_starttime`, epoch seconds + microseconds — no subprocess, no timezone parsing, and no 1-second truncation); if keeping `/bin/ps`, force `cmd.Env = []string{"LC_ALL=C", "TZ=UTC"}` and parse in `time.UTC`.

#### 5. `checkMoved` relies solely on `SHLVL > 1`, giving false positives in `tmux` at `SHLVL=1` and in built-in terminals of apps running before the move
- **Where:** [internal/cli/migrate.go:263-267](../../../internal/cli/migrate.go#L263-L267)
- **What triggers it:**
  1. `tmux` was started directly as a terminal emulator's configured command (e.g. Ghostty/Alacritty/iTerm2 launching `tmux` without an outer shell) or via `launchd`, before the move; or
  2. an editor/IDE that resolves and caches the user's login-shell environment at app startup and strips `SHLVL` (such as VS Code / Cursor `shellEnv.ts`) was already running before the move, and the user opens a new integrated terminal tab afterwards.
- **Evidence:** Line 263 assumes: `// zsh counts the shells above it. The first one in a window has nobody to inherit a key from.` In fact, the first shell in a PTY (`SHLVL=1`, fresh `unix.Getsid(0)`) inherits the full environment of its parent daemon/app (`tmux` server or IDE `ptyHost`).
  - **Proven by running (`tmux`):** Started an isolated `tmux` server holding `ONE_KEY=synthetic-one` with no outer `SHLVL`, deleted the loading line from `.zshrc` (so fresh login shells outside `tmux` got `ONE_KEY=""`), opened a new `tmux` window after `.zshrc` aged, and ran `envctl migrate` inside the real `tmux` pane. `SHLVL` was `1`, `$TMUX` was set, and `envctl migrate` printed `✓ 1 moved key loads in this terminal.` despite broken loading (violating Acceptance 19).
  - **Judgement (pre-move editor apps):** Not run against a live VS Code binary; established from `migrate.go:264` and `278` — because `unix.Getsid(0)` is the new tab's PTY leader rather than the parent IDE/ptyHost process, any parent app that cached pre-move variables and unset `SHLVL` satisfies `!ChangedSince(opened)` and `SHLVL == 1`.
- **Smallest repair:** Treat `os.Getenv("TMUX") != ""` (and `STY != ""`) the same as `SHLVL > 1`, and check whether any non-`launchd` ancestor process that caches shell environments (or `$TMUX` server PID / `$VSCODE_PID` / `ppid` when `$TERM_PROGRAM` is an editor) started before the startup files last changed.

---

### Medium

#### 6. `leaves` and `leavesAll` treat unquoted `bye`, `logout`, `exit`, and `return` arguments (and subshells) as exiting the shell
- **Where:** [internal/startup/parse.go:26-27](../../../internal/startup/parse.go#L26-L27), [internal/startup/scan.go:499-520](../../../internal/startup/scan.go#L499-L520)
- **What triggers it:** Any top-level line before a key or the end of `~/.zshrc` passes `bye`, `logout`, `exit`, or `return` as an unquoted argument to a command (e.g. `echo bye`, `unalias logout 2>/dev/null`, `disable bye`, `trap ':' exit`) or runs `(cd ~/dir || exit)` in a subshell `(...)`.
- **Evidence:** Because `[ \t]` sits inside the single-character prefix class `(?:^|[;&|({ \t])`, any space before an argument matches. T6 added the English words `logout` and `bye` to both regexes, widening false stops.
  Proven in scratch run: each of `echo bye`, `unalias logout 2>/dev/null || true`, `trap ':' exit`, and `(cd "$HOME" || exit)` on line 1 of `.zshrc` caused `export ONE_KEY=synthetic-one` on line 2 to be refused with `whyStopped` (`"The file can stop before this line, so envctl can't tell when it applies."`) and blocked `PlanRemoval` from adding the loading line.
- **Smallest repair:** Require command position before the keyword: `(?:^|[;&|({)]|\b(?:then|else|do|builtin))[ \t]*(?:(?:return|exit|logout|bye)(?:[ \t;)}]|$)|` + `execCommand` + `)` (verified in scratch copy: passes all 150 seeds in `go test -count=1 ./internal/startup` and fixes `echo bye`, `unalias logout`, and `trap ':' exit`; subshells `( ... )` need balanced-paren awareness in `firstStop` if addressed).

#### 7. Non-login shells stop valid `~/.zprofile` and `~/.zlogin` keys with `whyAbsent`, and `troubleshooting.md` misdiagnoses why
- **Where:** [internal/startup/scan.go:576,583-594](../../../internal/startup/scan.go#L576), [docs/troubleshooting.md:97-99](../../../docs/troubleshooting.md#L97-L99)
- **What triggers it:** Running `envctl migrate` in a non-login interactive zsh (`/bin/zsh -i`, as in editor terminals or terminal emulators not configured for login shells, or `ssh -t host zsh`) — or from `bash`/`fish` — when keys live in `~/.zprofile` or `~/.zlogin`.
- **Evidence:** `Scan` always reads `~/.zprofile` and `~/.zlogin`, while a non-login zsh reads only `~/.zshenv` and `~/.zshrc`.
  Proven in scratch acceptance run with `/bin/zsh -ic 'envctl migrate'` and `export PROFILE_KEY=synthetic-profile` in `~/.zprofile`: `migrate` refused the key with `This terminal doesn't have it. Open a new terminal and run envctl migrate there.` Opening another non-login terminal repeats the same refusal, and `docs/troubleshooting.md:97-99` tells the user that *"a file envctl can't follow sets or removes the key, such as one loaded in a loop"*, omitting login vs non-login shells.
- **Smallest repair:** Mention login shells (`~/.zprofile` and `~/.zlogin` load only in a login zsh) in `whyAbsent` (when `key` comes solely from `.zprofile`/`.zlogin`) and in `docs/troubleshooting.md:97-99`.

#### 8. Tests for `terminalOpened` stay green when `unix.Getsid(0)` is broken to query `envctl`'s own PID
- **Where:** [internal/cli/migrate_test.go:690-700](../../../internal/cli/migrate_test.go#L690-L700), [internal/cli/migrate_acceptance_test.go:212-215](../../../internal/cli/migrate_acceptance_test.go#L212-L215)
- **What triggers it:** Regressing `terminalOpened()` from `unix.Getsid(0)` (the terminal session leader) to `unix.Getpid()` (`envctl` itself).
- **Evidence:**
  1. `TestMigrateChecksMovedKeys` simulates `"an old terminal"` by setting `.zshrc`'s mtime to `time.Now().Add(+time.Hour)` (one hour in the future), so even `time.Now()` looks older than `.zshrc`. (Note also line 692 is named `"an old one, missing"` while passing `ONE_KEY=synthetic-new`, which differs rather than being missing.)
  2. `TestAcceptanceMigrateBelievesTerminals` runs `f.terminal("envctl migrate; envctl migrate")` with no delay; both processes run in ~100ms within the same clock second, and `/bin/ps -o lstart=` truncates `envctl`'s own start time down to the second below `.zshrc`'s sub-second `ModTime`.
  Proven in scratch copy: replacing `unix.Getsid(0)` with `unix.Getpid(), error(nil)` in `migrate.go:278` passed both `go test -count=1 -run Migrate ./internal/cli` and `go test -tags=acceptance -count=1 -run AcceptanceMigrate ./internal/cli`.
- **Smallest repair:** In `TestAcceptanceMigrateBelievesTerminals`, run `envctl migrate; sleep 1.1; envctl migrate` inside the same `f.terminal(...)` so the second `envctl` process starts in a strictly newer clock second than `.zshrc`'s `ModTime` while the session leader remains older.

---

### Low

#### 9. `checkMoved` silently skips moved Shell keys whose Keychain entry is missing
- **Where:** [internal/cli/migrate.go:228-231](../../../internal/cli/migrate.go#L228-L231)
- **What triggers it:** A key has a `# envctl moved NAME...` note and `index[NAME] == store.Export`, but its Keychain entry is missing (`!held`), alongside at least one intact moved Shell key.
- **Evidence:** `checkMoved` requires `_, held := values[note.Name]; held && index[note.Name] == store.Export`. Proven in scratch acceptance run: after deleting `LOST_KEY` from the throwaway Keychain while keeping `GOOD_KEY`, a new terminal failed to load `LOST_KEY`, yet `checkMoved` printed `✓ 1 moved key loads in this terminal.` with no warning under `Keys you moved`.
- **Smallest repair:** Collect moved names by `index[note.Name] == store.Export` (listed as Shell), and if `!held`, warn under `Keys you moved` (pointing to `envctl doctor`) instead of counting only remaining keys as loaded.

#### 10. The recommended post-move check run opens an empty `Choose what to move` menu and exits 1 whenever non-key exports exist
- **Where:** [internal/cli/migrate.go:203-224,522-524](../../../internal/cli/migrate.go#L203-L224), [docs/usage.md:154-155](../../../docs/usage.md#L154-L155), [internal/cli/help.go:218-221](../../../internal/cli/help.go#L218-L221)
- **What triggers it:** Following Step 4 (`Open a new terminal window and run envctl migrate again`) when any non-key export such as `export EDITOR=vim` remains in startup files (`len(rows) == 0 && len(others) > 0`).
- **Evidence:** Proven in scratch acceptance run: after moving all likely keys while `export EDITOR=vim` remained in `.zshrc`, running `envctl migrate` printed `No keys to move in your zsh startup files.` and `✓ 1 moved key loads in this terminal.`, then entered raw mode on an empty `◇ Choose what to move` picker (`Press A to show 1 variable that is probably not a key.`), where pressing `Enter` or `q` printed `Nothing was copied and no file was changed.` and exited with status `1`.
- **Smallest repair:** When `len(rows) == 0`, either return `nil` after printing a one-line hint about the `others` count (or add a flag/key) rather than trapping a verification run in an empty picker that exits `1`.

#### 11. `ChangedSince` does not `Lstat` symlinked startup file paths
- **Where:** [internal/startup/scan.go:614-619](../../../internal/startup/scan.go#L614-L619)
- **What triggers it:** `~/.zshrc` is a symlink (`f.named != f.Path`) repointed after the terminal opened (`ln -sfn ~/dotfiles/older-zshrc ~/.zshrc`) to a target file whose `ModTime` predates `opened`.
- **Evidence:** Judgement from code inspection — `ChangedSince` checks only `os.Stat(f.Path)` (the resolved target), unlike `unchanged` in [internal/startup/edit.go:268](../../../internal/startup/edit.go#L268) which tracks `f.named`. `os.Stat` reads the target's older mtime, missing the symlink's own newer `Lstat` mtime.
- **Smallest repair:** Also check `f.named != f.Path` via `os.Lstat(f.named)` and return `true` if `err != nil || !linkInfo.ModTime().Before(then)`.

#### 12. `newMigrateHome`'s test wrapper resets `HOME` without embedding `ENVCTL_TEST_DOCTOR_HOME`
- **Where:** [internal/cli/migrate_acceptance_test.go:41](../../../internal/cli/migrate_acceptance_test.go#L41)
- **What triggers it:** Any acceptance test invoking `f.bin + "/envctl"` (`migrate` or `doctor`) in a clean environment (such as `f.zsh` or a spawned multiplexer) that omits `f.env`.
- **Evidence:** Observed while writing scratch reproductions: `wrapper` sets `HOME='%s'` (the real host `HOME`, for login Keychain lookup) without setting `ENVCTL_TEST_DOCTOR_HOME='%s'`, causing `migrateHome` to fall back to the host user's real `~/.z*` files if `f.env` is absent.
- **Smallest repair:** Include `ENVCTL_TEST_DOCTOR_HOME='%s'` (`home`) inside `wrapper` on line 41.

---

## What Was Checked and Found Sound

- **No value or partial-value leak across `Disagrees`, `checkMoved`, picker, or guides:** `whyAbsent` and `whyOtherValue` are static strings; `whyBuilt(name)` prints only the variable identifier before `=` when `len(key.Value) >= 8` (never on `=`-less environment entries); `Disagrees` runs only on `m.scan.Keys` already validated by `movable` and `zsh -fns` `standsAlone`, so `key.Name` cannot come from inside a multiline secret; `checkMoved` prints only `note.Name` (validated against `namePattern`) and counts. All leak scans across screen transcripts and `.envctl-*` temp paths passed.
- **Slow-terminal redraw fix (`readMenu`, [internal/cli/migrate_picker.go:58-76](../../../internal/cli/migrate_picker.go#L58-L76)):** Removing `unix.SetNonblock(fd, true)` on `stdin` stops `O_NONBLOCK` from leaking onto the shared TTY open file description backing `stdout`. `unix.Select` handles `EINTR` (e.g. `SIGWINCH`) and timeouts cleanly, and `fd` is `os.Stdin` (`0 < FD_SETSIZE`). Reverting `migrate_picker.go` to `f312331` in the scratch copy caused `TestMigrateScreenOnASlowTerminal` to fail reliably (`97 drawings for 150 presses; drawing 54 has 5 of 12 rows`).
- **`logout` and `bye` in `leavesAll` / `leaves`:** Both exit a login shell even from a sourced file, so counting them in `leavesAll` (including inside functions called at startup) as well as `leaves` is sound, and `TestLogoutAndByeLeaveTheShell` fails if either keyword is removed.
- **Same-second boundary when `TZ` is unset:** Because `ChangedSince` uses `!info.ModTime().Before(then)` (`>=`), `/bin/ps`'s truncation of `opened` down to the whole second fails closed (treating a sub-second edit after terminal launch as changed, never as older than the terminal).
- **Guide wording parity (`docs/security.md`, `docs/usage.md`, `docs/troubleshooting.md`, `internal/cli/help.go`):** Every quoted diagnostic in `docs/troubleshooting.md` matches the exact wording emitted by `scan.go` and `migrate.go`, and `PublicDocumentation` / `Operator` tests pass.

---

## What Could Not Be Verified

- **Live GUI editor and `sshd` sessions:** Could not spawn live VS Code / Cursor / Zed GUI apps or an incoming macOS `sshd` login session inside this headless review run; the pre-move IDE environment-caching path in Finding 5 and `sshd` session-leader ownership (where `sshd` forks the user child that calls `setsid()` and `exec`s `-zsh` at `SHLVL=1`) are reported from code and process-model analysis rather than live execution.
- **Untracked / post-commit artifacts outside `git diff f312331..2f67b62 -- internal docs`:** T8 in `D-013-plan.md` mentions `.harness/staging/D-013/walk.txt`, which is gitignored and outside the requested commit range, so it was not inspected.

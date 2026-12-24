# carbon's reply, 2026-12-25, on commit 7bcbad5

Verbatim, except that paths on this Mac are written relative to the repository.

## Verdict

**Yes — `envctl migrate` in `9aa1037..7bcbad5` can leak secret values to the terminal screen, lose migrated keys (both in the Keychain on concurrent writes and at shell startup when `zsh` parses braceless functions, short loops, `.zlogin`, guarded `exec`, or `: ${ZDOTDIR:=...}`), and save stale values when a later line overrides a variable via quoted names.**

---

## Findings

### Critical (key lost, wrong, or leaked)

#### C1. Secret values containing `=` leak in plain text to terminal stdout
- **Location:** [parse.go:14](../../../internal/startup/parse.go#L14), [scan.go:409-478](../../../internal/startup/scan.go#L409-L478), [migrate.go:192-207](../../../internal/cli/migrate.go#L192-L207)
- **Quoted code:**
  ```go
  // internal/startup/parse.go:14
  anySet = regexp.MustCompile("(?:^|[\\s;&|({\"'`])(" + namePattern + `)\+?=`)

  // internal/startup/scan.go:409-412
  a, plain := movable(line)
  seen := map[string]bool{}
  for _, m := range anySet.FindAllStringSubmatchIndex(line, -1) {
      name, after := line[m[2]:m[3]], line[m[1]:]
  ```
- **Trigger:** Any startup line (active or commented out) where a secret value contains `"`, `'`, whitespace, `;`, `(`, `{`, `&`, `|`, or `` ` `` followed by `[A-Za-z_][A-Za-z0-9_]*=` — including standard base64-padded secrets (`...=` or `...==`) and multi-field secrets — whenever the captured substring matches `likelyKey(name, value)` (either because an underscore segment of the secret ends in `KEY`/`TOKEN`/`SECRET`/`PASSWORD` or equals `PAT`/`PASS`/`PWD`/etc., or because the text after `=` matches `keyPrefix` such as `eyJ` or `sk-`). Because `collect()` runs `anySet` across the entire raw line even when `movable(line)` has already succeeded, it treats the secret value itself as a refused variable name and prints it in `Left for you`.
  ```zsh
  export JWT_SIGNING_KEY="prod_signing_secret_9f8a7b6c5d=="
  export EXTRA_AUTH="header; MyUltraSecretValue99=eyJhbGciOiJIUzI1NiJ9"
  # export OLD_WEBHOOK="whsec_42_secret=="
  ```
- **Evidence (executed in scratch copy of `7bcbad5`):** Running `envctl migrate` on the three lines above prints all three secret values directly to stdout before the picker:
  ```text
  ▤  Left for you (3)
    prod_signing_secret_9f8a7b6c5d   ~/.zshrc, line 1
      The line is written in a way envctl can't safely read.
    MyUltraSecretValue99   ~/.zshrc, line 2
      The line is written in a way envctl can't safely read.
    whsec_42_secret   ~/.zshrc, line 3
      It is commented out, and still readable.
  ```
  Violates Acceptance 16 (*"No value or part of one appears in output..."*) and [security.md](../../../docs/security.md#L76-L81).
- **Smallest repair:** Do not scan inside quoted strings or comments with `anySet`. When `movable(line)` succeeds (`plain == true`), record only `a.name` without running `anySet` over the value or trailing comment. For non-plain and commented lines, strip quoted string literals and trailing `#` comments with a small quote-aware lexer before searching for assignment targets (for commented lines, strip only the leading `#` comment marker first, then lex the commented code).

---

#### C2. `complete` / `standsAlone` accepts braceless `function`, `SHORT_LOOPS`, `time`, and `coproc` headers as finished commands — migrating block-scoped keys and swallowing `eval "$(envctl export)"` so all Shell keys stop loading
- **Location:** [scan.go:349-386](../../../internal/startup/scan.go#L349-L386), [parse.go:17](../../../internal/startup/parse.go#L17)
- **Quoted code:**
  ```go
  // internal/startup/scan.go:363-369
  text := strings.Join(f.lines[:n], "\n") + "\n"
  return f.zsh.parses(text) && !f.zsh.parses(text+")\n")
  ...
  func (f *File) standsAlone(i int) bool { return f.complete(i) }
  ```
- **Trigger:** In zsh (`zsh -fns`), prefix headers whose body sits on the next line — `function foo`, `for x in a b`, `for (( i=0; i<1; i++ ))`, `while cond`, `until cond`, `repeat n`, `select x in a b`, `time`, and `coproc` — are all syntactically valid at EOF with an empty body (`parses(text) == true`) and reject an unmatched `)` (`!parses(text+")\n") == true`). Three distinct failures follow:
  1. **Swallowed loading hook (all Shell keys lost at startup):**
     ```zsh
     export SHELL_KEY=synthetic-shell
     function use_staging
       export STAGING_KEY=synthetic-staging
     ```
     `standsAlone` returns `true` for `STAGING_KEY`. `migrate` removes both `export` lines and appends `eval "$(envctl export)"` at the end of `~/.zshrc`. Because comments are ignored, `eval "$(envctl export)"` becomes the body of `use_staging` and never runs at shell startup.
  2. **False `findHook` match (all Shell keys lost at startup):**
     ```zsh
     export SHELL_KEY=synthetic-shell
     function load_keys
       eval "$(envctl export)"
     ```
     `findHook()` ([scan.go:379-386](../../../internal/startup/scan.go#L379-L386)) sees `standsAlone(2) == true`, sets `s.hook = 3`, deletes `export SHELL_KEY=...`, and does not append a top-level loading line.
  3. **Conditional/disabled keys exported globally and next startup statement corrupted:**
     ```zsh
     repeat 0
       export COND_KEY=synthetic-never
     export PATH_MARKER=ran
     ```
     `COND_KEY` is offered and ticked as Shell, and replacing line 2 with `# envctl moved ...` causes `repeat 0` to swallow `export PATH_MARKER=ran` so line 3 stops executing.
- **Evidence (executed in scratch copy):**
  - Case 1 produced a valid zsh file where sourcing `.zshrc` yielded `SHELL=<> STAGING=<>` and `whence -f use_staging` printed:
    ```zsh
    use_staging () {
    	eval "$(envctl export)"
    }
    ```
  - Case 2 deleted `export SHELL_KEY=synthetic-shell` while leaving `eval "$(envctl export)"` inside `function load_keys`.
  - Case 3 offered `COND_KEY` and left `PATH_MARKER=<>` unset on `source ~/.zshrc`.
  Violates Acceptance 4 and Acceptance 10.
- **Smallest repair:** In `parses` / `complete` ([scan.go:332-366](../../../internal/startup/scan.go#L332-L366)), require `text` to parse under **both** `/bin/zsh -fns` and `/bin/zsh -fnso NO_SHORT_LOOPS` (under `NO_SHORT_LOOPS`, braceless `function foo`, `for`, `while`, `until`, `repeat`, and `select` without a closed `do...done` / `{...}` body all exit 1 at EOF), and extend `continues` ([parse.go:17](../../../internal/startup/parse.go#L17)) to reject a preceding non-comment line ending in a bare `time` or `coproc` keyword (`(?:^|[;&|({ \t])(?:time|coproc)[ \t]*(?:#.*)?$`).

---

#### C3. `store.Replace` in Step 1 overwrites a key added or rotated concurrently after the initial scan, permanently destroying the newer Keychain value
- **Location:** [migrate.go:250-256](../../../internal/cli/migrate.go#L250-L256), [store.go:271-273](../../../internal/store/store.go#L271-L273)
- **Quoted code:**
  ```go
  // internal/cli/migrate.go:250-255
  var err error
  if row.state == migrateNew {
      _, err = m.store.SetWithPolicy(row.name, row.key.Value, row.policy)
  } else {
      _, err = m.store.Replace(row.name, row.key.Value, row.policy)
  }
  ```
- **Trigger:**
  1. `API_KEY` starts in `migrateMissing` (listed in `names`, missing from Keychain when `envctl migrate` starts — `row.ticked` defaults to `true` with no conflict prompt), **or** `migrateDiffers` where the user pressed `U` to replace an old value `v1`.
  2. Before the user presses `y` at `Copy now?` (up to 10 minutes across the two menus), the user or an agent runs `envctl set API_KEY` / `envctl ask API_KEY` / `envctl restore` in another window, storing a newly rotated value `v_fresh` in Keychain.
  3. The user presses `y` in `migrate` (and `y` at Step 2). `store.Replace` checks only `expected Policy`, not the previous Keychain value observed during `m.saved`, overwrites `v_fresh` with the stale file value, verifies the stale value in Keychain, and deletes the startup line. `v_fresh` is gone from both Keychain and disk.
- **Evidence (executed in scratch copy):** Seeded `names` with `API_KEY export` (missing in Keychain) and `.zshrc` with `export API_KEY=synthetic-stale-file`. During the `Copy now?` pause, stored `synthetic-fresh-rotated` via `store.Replace`. Pressing `y` completed with exit 0 and left Keychain holding `"synthetic-stale-file"`, destroying `"synthetic-fresh-rotated"`.
- **Smallest repair:** Record the Keychain snapshot seen by `m.saved` on each `migrateRow` (`hadSaved bool`, `savedValue string`). Under `LOCK_EX` before writing in Step 1 (either via a compare-and-swap method on `store.Store` such as `ReplaceExpected(name, value string, expected Policy, hadOld bool, oldValue string)`), verify that Keychain still holds `savedValue` (or is still `ErrNotFound` when `!hadSaved`), aborting that key's copy if it changed meanwhile.

---

#### C4. Quoted variable names (`export "NAME"=...`, `export 'NAME'=...`) and parameter default assignments (`: ${NAME:=...}`) evade `anySet`, letting `migrate` save a stale key and `--undo` create duplicate definitions
- **Location:** [parse.go:14](../../../internal/startup/parse.go#L14), [scan.go:411-446](../../../internal/startup/scan.go#L411-L446), [edit.go:140](../../../internal/startup/edit.go#L140), [edit.go:169-174](../../../internal/startup/edit.go#L169-L174)
- **Quoted code:**
  ```go
  // internal/startup/parse.go:14
  anySet = regexp.MustCompile("(?:^|[\\s;&|({\"'`])(" + namePattern + `)\+?=`)
  ```
- **Trigger:**
  1. **Saving the wrong key:** `~/.zshrc` has `eval "$(envctl export)"` on line 1, `export API_KEY=synthetic-stale` on line 2, and `export "API_KEY"=synthetic-real` (or `export 'API_KEY'=synthetic-real`) on line 3 — or `~/.zshrc` has `export API_KEY=synthetic-stale` and `~/.zlogin` has `export "API_KEY"=synthetic-real`. Because `"` / `'` sits between `API_KEY` and `=`, `anySet` misses line 3. And because line 3 (or `.zlogin`) is treated as `loaded == true` by `usedTooEarly` ([edit.go:140](../../../internal/startup/edit.go#L140)), `migrate` offers `API_KEY`, saves `synthetic-stale` into the Keychain (so `envctl run` delivers the wrong key), and deletes line 2.
  2. **Duplicate assignment on `--undo`:** After migrating `API_KEY`, the user adds `: ${API_KEY:=synthetic-new}` or `export "API_KEY"=synthetic-new`. Because `anySet` misses both `:=` and `"API_KEY"=`, `s.SetAt("API_KEY")` returns `false` and `envctl migrate --undo` writes `export API_KEY='synthetic-old'` back into the file alongside the active definition (violating Acceptance 13).
- **Evidence (executed in scratch copy):** With `.zshrc` containing `eval "$(envctl export)"`, `export API_KEY=synthetic-stale`, and `export "API_KEY"=synthetic-real`, `envctl migrate` exited 0, deleted line 2, and stored `"synthetic-stale"` in the Keychain.
- **Smallest repair:** Allow optional matching quotes/subscripts and parameter-expansion assignment operators when detecting variable writes (after stripping value literals per C1): match `(["']?)(` + `namePattern` + `)(?:["']|\[[^\]]*\])?\+?=` as well as `\$\{(` + `namePattern` + `):?=`, and detect assignment builtins (`read`, `vared`, `printf -v`, `zparseopts`).

---

#### C5. `.zlogin`, multi-sourced files, guarded `exec`/`return`/`exit`, and `: ${ZDOTDIR:=...}` cause migrated Shell keys to stop reaching shells that previously loaded them
- **Location:** [scan.go:205-207](../../../internal/startup/scan.go#L205-L207), [scan.go:260](../../../internal/startup/scan.go#L260), [scan.go:371-378](../../../internal/startup/scan.go#L371-L378), [parse.go:18](../../../internal/startup/parse.go#L18), [edit.go:140](../../../internal/startup/edit.go#L140)
- **Quoted code:**
  ```go
  // internal/startup/scan.go:205-207
  if slices.ContainsFunc(s.files, func(f *File) bool { return f.Path == real }) {
      return nil
  }

  // internal/startup/scan.go:260
  zdotdir = regexp.MustCompile(`(?:^|[\s;&|({])ZDOTDIR=`)

  // internal/startup/parse.go:18
  leaves = regexp.MustCompile(`^[ \t]*(?:return|exit|exec)(?:[ \t;]|$)`)

  // internal/startup/edit.go:140
  loaded := f.root == ".zlogin" || f.root == ".zshrc" && s.hook > 0 && position > s.hook
  ```
- **Trigger (four concrete startup paths):**
  1. **Shared file sourced by both `~/.zshrc` and `~/.zlogin`:** `roots` visits `.zshrc` before `.zlogin`. When `~/.zshrc` and `~/.zlogin` both run `source ~/.secrets`, `load()` returns early on `.zlogin`'s visit ([scan.go:205](../../../internal/startup/scan.go#L205)), leaving `~/.secrets` tagged only with `f.root == ".zshrc"` and `key.Elsewhere == false`. Keys in `~/.secrets` start **ticked with no warning** (violating Acceptance 5: *"A key found in, or loaded from, `~/.zshenv`, `~/.zprofile` or `~/.zlogin` starts unticked, with a warning..."*). After migration, non-interactive login shells (`zsh -lc ...`, which read `.zshenv`, `.zprofile`, and `.zlogin` **without** `.zshrc`) lose `DEPLOY_KEY`.
  2. **`.zlogin` consuming a key (`edit.go:140`):** `loaded` unconditionally assumes `f.root == ".zlogin"` runs after `~/.zshrc`. In `zsh -lc`, `.zlogin` runs without `.zshrc`, so removing a key used in `.zlogin` breaks `.zlogin` in non-interactive login shells.
  3. **Guarded `exec` / `return` / `exit` (`parse.go:18`):** `leaves` anchors `return|exit|exec` at the start of the line (`^[ \t]*`). A standard launcher line such as `command -v fish >/dev/null && exec fish` or `[[ -z $TMUX ]] && exec tmux` is missed by `leavesBefore`, so `migrate` deletes `export SHELL_KEY=...` above it and appends `eval "$(envctl export)"` below it, where `exec` prevents the hook from ever running.
  4. **Parameter-expansion `ZDOTDIR` (`scan.go:260`):** Standard XDG bootstrap `: ${ZDOTDIR:=$HOME/.config/zsh}` in `~/.zshenv` sets `ZDOTDIR` without exporting it to child processes (`os.Getenv("ZDOTDIR") == ""`) and uses `:=`, which `zdotdir` (`ZDOTDIR=`) misses. `migrate` does not stop (violating Acceptance 3) and writes `eval "$(envctl export)"` to `~/.zshrc`, which zsh ignores in favour of `$ZDOTDIR/.zshrc`.
- **Evidence (executed in scratch copy):**
  1. `.zshrc` + `.zlogin` both sourcing `.secrets`: `DEPLOY_KEY` appeared as `[x] DEPLOY_KEY` with no warning; after migration, `/bin/zsh -flc 'source "$HOME/.zlogin"; print -r -- "DEPLOY=<$DEPLOY_KEY>"'` printed `DEPLOY=<>`.
  2. `.zshrc` setting `LOGIN_KEY` and `.zlogin` reading `$LOGIN_KEY`: `usedTooEarly` returned `false` and removed `LOGIN_KEY` from `.zshrc`.
  3. `.zshrc` with `export SHELL_KEY=synthetic-shell` followed by `command -v sh >/dev/null && exec /bin/sh -c /usr/bin/env`: `migrate` removed line 1, appended the hook at line 3, and the `exec`'d `/bin/sh` inherited no `SHELL_KEY`.
  4. `.zshenv` with `: ${ZDOTDIR:=$HOME/.config/zsh}`: `migrate` opened the picker instead of stopping.
- **Smallest repair:**
  1. When `load()` hits an already-loaded `File`, record all roots/positions that reach it (`f.elsewhere = f.elsewhere || root != ".zshrc"`, and keep the earliest `rootLine` for `usedTooEarly`).
  2. In `usedTooEarly` ([edit.go:140](../../../internal/startup/edit.go#L140)), remove `f.root == ".zlogin" ||` so `.zlogin` uses are not assumed to have run `~/.zshrc`.
  3. Match `exec` anywhere as a command word outside comments/quotes (e.g. `(?:^|[;&|({ \t])(?:return|exit|exec)(?:[ \t;]|$)`) in `leavesBefore` when checking whether an appended hook at EOF is guaranteed to run.
  4. Broaden `zdotdir` ([scan.go:260](../../../internal/startup/scan.go#L260)) to match `\bZDOTDIR\b` assignments including `\$\{ZDOTDIR:?=` and quoted forms.

---

### High

#### H1. Concurrent scope change from `Command` to `Shell` between Step 1 and Step 2 silently appends `eval "$(envctl export)"` to `~/.zshrc` without showing or confirming it
- **Location:** [migrate.go:273-295](../../../internal/cli/migrate.go#L273-L295), [migrate.go:340-355](../../../internal/cli/migrate.go#L340-L355)
- **Quoted code:**
  ```go
  // internal/cli/migrate.go:286-289 (shown before confirm)
  if changes[0].AddHook {
      m.r.Message(render.Info, "Add to the end of "+changes[0].File.Shown+": "+startup.Hook, "")
      m.r.Line("    Every new terminal then loads all the Shell keys you have saved.")
  }
  ...
  // internal/cli/migrate.go:351-355 (inside remove, after confirm)
  row.policy = policy
  verified = append(verified, row)
  }
  changes, kept, err := m.scan.PlanRemoval(moves(verified), envctlOnPath())
  ```
- **Trigger:** `~/.zshrc` has no `eval "$(envctl export)"` line. The user selects **Command** scope (`s`) for `CMD_KEY` and confirms Step 1. Because `CMD_KEY` is Command-scoped, `changes[0].AddHook` is `false`, so Step 2 asks `"Remove these lines? [y/N]"` without ever displaying `"Add to the end of ~/.zshrc: eval \"$(envctl export)\""`. Before the user presses `y`, another command (`envctl scope CMD_KEY shell` or `envctl unhide CMD_KEY`) changes `CMD_KEY` to Shell. `m.remove` overwrites `row.policy = policy`, re-plans removal, sets `AddHook = true`, and writes `eval "$(envctl export)"` into `~/.zshrc` — exposing every pre-existing Shell key in envctl to every new terminal without the user having seen or approved adding the hook (contrary to Ruling 4: *"shown first and covered by the second yes... It also loads every other Shell key you have saved"*).
- **Evidence (executed in scratch copy):** Confirmed in `TestRepro5`: screen contained no `"Add to the end of ~/.zshrc"` notice, yet after concurrent `SetPolicy("CMD_KEY", store.Export)` and pressing `y`, `.zshrc` had `eval "$(envctl export)"` appended.
- **Smallest repair:** Remember `plannedAddHook := changes[0].AddHook` before `m.confirm("Remove these lines? [y/N] ")`. In `m.remove`, if `policy != row.policy` (or if the re-planned `changes[0].AddHook && !plannedAddHook`), refuse removal for that key with a clear message (`"Its scope changed while envctl was running."`) rather than silently adding an unconfirmed hook.

---

#### H2. `TestApplyKeepsLinksModeAndAttributes` passes even when `replaceFile` wipes out all extended attributes and ACLs
- **Location:** [attributes_darwin_test.go:19-26](../../../internal/startup/attributes_darwin_test.go#L19-L26), [startup_test.go:398-407](../../../internal/startup/startup_test.go#L398-L407)
- **Quoted code:**
  ```go
  // internal/startup/attributes_darwin_test.go:19-26
  if !strings.Contains(list(), "com.example.note") {
      for _, args := range [][]string{{"/usr/bin/xattr", "-w", "com.example.note", "kept", path}, {"/bin/chmod", "+a", "everyone allow read", path}} {
          if out, err := exec.Command(args[0], args[1:]...).CombinedOutput(); err != nil {
              t.Fatalf("%s: %v %s", args[0], err, out)
          }
      }
  }
  return list()
  ```
- **Trigger:** `TestApplyKeepsLinksModeAndAttributes` sets `attributes = func() string { return macAttributes(t, target) }`, records `before := attributes()`, runs `apply(t, changes)`, and checks `attributes() != before`. If `replaceFile` completely drops all xattrs and ACLs, the second `attributes()` call sees `!strings.Contains(list(), "com.example.note") == true`, **re-attaches the xattr and ACL to `target`**, and returns a string identical to `before`.
- **Evidence (executed in scratch copy):** Replaced `exec.Command("/bin/cp", "-p", f.Path, working)` in `replaceFile` with `os.WriteFile(working, nil, info.Mode().Perm())` (stripping all xattrs and ACLs) and ran `go test -v -count=1 -run TestApplyKeepsLinksModeAndAttributes ./internal/startup`: **`PASS` (0.06s)**.
- **Smallest repair:** Split setup (`setMacAttributes(t, target)`) from inspection (`readMacAttributes(t, target)`), so reading attributes after `apply` never mutates `target`.

---

### Medium

#### M1. `--undo` skips re-reading the names index under `LOCK_EX` and double-counts multi-file notes
- **Location:** [migrate.go:511-546](../../../internal/cli/migrate.go#L511-L546)
- **Quoted code:**
  ```go
  // internal/cli/migrate.go:511-524
  lock, err := m.store.LockIndex(syscall.LOCK_EX)
  ...
  for _, row := range chosen {
      value, err := m.store.GetLocked(row.name)
      if err != nil { ... continue }
      restores = append(restores, startup.Restore{Note: *row.note, Value: value})
  }
  ```
- **Trigger:**
  1. Between `m.saved` (before the `--undo` picker) and confirming `Write these keys back? [y/N]`, if a key disappears from the `names` index while remaining orphaned in Keychain, `undo()` never calls `ReadIndex()` under `LOCK_EX` and writes the unindexed value as plain text into the startup file (contrary to Acceptance 6 and 13). Likewise, if `envctl scope NAME shell` ran meanwhile, `row.policy` remains `store.Hidden` and `undo()` omits the Acceptance 13 warning that envctl's copy still wins.
  2. If a key removed from two files (Acceptance 7, e.g. `.zshenv` and `.zshrc`) has both notes ticked in `--undo`, `back = append(back, c.Names...)` ([migrate.go:535](../../../internal/cli/migrate.go#L535)) appends the name once per file, printing `2 keys put back: MY_KEY, MY_KEY.` and printing the `envctl scope MY_KEY command` block twice ([migrate.go:541-546](../../../internal/cli/migrate.go#L541-L546)).
- **Evidence (executed in scratch copy):** Confirmed in `TestRepro5`: removing `ORPHAN_KEY` from `names` before pressing `y` still wrote `export ORPHAN_KEY='synthetic-orphan'` into `.zshrc`. Duplicate `back` entries confirmed by code inspection of [migrate.go:535-546](../../../internal/cli/migrate.go#L535-L546) (judgement on the duplicate text formatting).
- **Smallest repair:** Under `LOCK_EX` in `undo()`, call `index, err := m.store.ReadIndex()`, verify `policy, listed := index[row.name]` (`if !listed`, skip with `"envctl no longer holds this key."`), update `row.policy = policy`, and deduplicate `back` before rendering the summary and scope hints.

---

#### M2. `cmdMigrate` lacks a macOS guard; on Linux it opens startup files and creates `~/.config/envctl/.index-lock`
- **Location:** [migrate.go:75-97](../../../internal/cli/migrate.go#L75-L97), [run.go:32-40](../../../internal/cli/run.go#L32-L40)
- **Quoted code:**
  ```go
  // internal/cli/migrate.go:80-89
  if noInteraction || !state.enabled || os.Getenv("TERM") == "dumb" || !terminalFile(os.Stdin) || !terminalWriter(stdout) {
      return exit.New(exitUsage, "migrate is a screen for you to use in your own terminal\n  Open one and run: envctl migrate")
  }
  ...
  scan, err := startup.Read(startup.Options{Home: home, ZDotDir: os.Getenv("ZDOTDIR"), Managed: migrateManaged})
  ```
- **Trigger:** Running the shipped `linux_amd64` / `linux_arm64` binary in an interactive Linux terminal where `/bin/zsh` is installed. `cmdMigrate` has no `runtime.GOOS != "darwin"` check, so it reads and parses `~/.zshenv`, `~/.zprofile`, `~/.zshrc`, `~/.zlogin`, then calls `m.saved` -> `LockIndex` (creating `~/.config/envctl/.index-lock` on disk), and either exits 0 (`No keys to move`) if no keys were found or exits 2 (`cannot read ... from the Keychain`) if keys were found.
- **Evidence:** Cross-compiled `GOOS=linux go vet ./...` and `GOOS=linux go test -c ./internal/cli ./internal/startup` (both succeed because `terminal_linux.go` supplies raw-terminal support); traced `Run` -> `cmdMigrate` -> `startup.Read` -> `m.saved` (judgement for runtime behaviour on a Linux kernel, as we are on macOS). Violates Acceptance 1 (*"exits 1 before opening any startup file. It is for macOS."*) and [security.md](../../../docs/security.md#L123-L125) (*"Linux can only read a backup, through `load`... writes nothing back"*).
- **Smallest repair:** At the top of `cmdMigrate` (before `startup.Read`), check `if runtime.GOOS != "darwin"` and return `exit.New(exitUsage, "migrate is only available on macOS")`.

---

#### M3. `holdSignals` has zero effective test coverage, and `TestReadFollowsPersonalFilesOnly` masks missing block-load warnings
- **Location:** [migrate_acceptance_test.go:170-187](../../../internal/cli/migrate_acceptance_test.go#L170-L187), [migrate.go:550-568](../../../internal/cli/migrate.go#L550-L568), [startup_test.go:61-71](../../../internal/startup/startup_test.go#L61-L71), [startup_test.go:218-220](../../../internal/startup/startup_test.go#L218-L220)
- **Quoted code:**
  ```go
  // internal/cli/migrate_acceptance_test.go:176-177
  driveMenu(t, cmd, menuStep{wait: "Enter Next", input: "\r"}, menuStep{wait: "Copy now?", input: "y"},
      menuStep{wait: "Remove these lines?", before: func() { cmd.Process.Kill() }})

  // internal/startup/startup_test.go:61-69
  for _, l := range s.Left {
      name := l.Name
      if name == "" {
          name = l.Place.File.Shown
      }
      out[name] = l.Reason
  }
  ```
- **Trigger:**
  1. `TestAcceptanceMigrateClosedWindow` kills `/usr/bin/script` while `envctl migrate` is idle at `"Remove these lines?"` (after Step 1 has finished and before Step 2 has begun), and `TestMigrateStopsWithoutLoss` sends byte `\x03` in raw terminal mode (handled by `readMenu`, never generating `SIGINT`). Nothing in the test suite sends `SIGINT`, `SIGTERM`, or `SIGHUP` while `holdSignals` is guarding Step 1, Step 2, or `--undo`.
  2. In `TestReadFollowsPersonalFilesOnly`, `reasons(s)` keys all unnamed `Left` entries by `l.Place.File.Shown` (`"~/.zshrc"`), so line 4 (`[ -f ~/.other ] && source ~/.mismatch`) and line 6 (`if true; then source ~/.inblock; fi`) overwrite the same `"~/.zshrc"` key, and line 218 asserts only `strings.Contains(why["~/.zshrc"], "inside a longer command or block")` without naming either `~/.inblock` or `~/.mismatch`.
- **Evidence (executed in scratch copy):**
  1. Replaced `holdSignals()` in `migrate.go` with a complete no-op (`return &heldSignals{signals: make(chan os.Signal, 1)}` without `signal.Notify`): **both `go test -count=1 -run Migrate ./internal/cli` and `go test -tags=acceptance -count=1 -run AcceptanceMigrate ./internal/cli` passed (`ok`)**.
  2. Mutated `scan.go:253` so files loaded inside `if` blocks (`!at.standsAlone(i)`) are never added to `s.Left`: **`TestReadFollowsPersonalFilesOnly` still passed (`PASS`)**.
- **Smallest repair:**
  1. Add a unit test that injects `SIGINT`/`SIGHUP` during a slow `security` or `beforeSwap` hook across multi-key copy and multi-file apply, asserting that the in-flight key/file finishes cleanly, remaining keys/files stop, and exit code 2 is returned.
  2. Key `reasons(s)` by `l.Place.String()` when `l.Name == ""` (or inspect `s.Left` directly) and assert both `"~/.mismatch"` at `~/.zshrc, line 4` and `"~/.inblock"` at `~/.zshrc, line 6`.

---

### Low

#### L1. CRLF (`\r\n`) notes without a trailing comment are invisible to `envctl migrate --undo`
- **Location:** [scan.go:315-325](../../../internal/startup/scan.go#L315-L325), [parse.go:22](../../../internal/startup/parse.go#L22)
- **Quoted code:**
  ```go
  // internal/startup/scan.go:318
  text, terminated := strings.CutSuffix(line, "\n")
  // internal/startup/parse.go:22
  noteLine = regexp.MustCompile(`^([ \t]*)# envctl moved (` + namePattern + `) to your Keychain\. To undo: envctl migrate --undo(?:  (#.*))?$`)
  ```
- **Trigger:** If a startup file has CRLF (`\r\n`) line endings — either when `export KEY="val" # comment\r\n` was migrated (which `movable` accepts because `\r` sits inside the `# comment`) or because an editor/Git converted the file after migration — any `# envctl moved NAME ... --undo\r\n` line without a trailing comment ends in `\r`, fails `noteLine`, and cannot be restored by `envctl migrate --undo`.
- **Evidence (executed in scratch copy):** Confirmed in `TestRepro6`: `.zshrc` containing `# envctl moved ONE_KEY to your Keychain. To undo: envctl migrate --undo\r\n` caused `envctl migrate --undo` to report `0 keys can go back`.
- **Smallest repair:** Track `"\r\n"` vs `"\n"` in `File.setData` (`ends[i]`), stripping `\r` from `f.lines[i]` while preserving the original line terminator in `f.ends[i]`.

---

#### L2. `literal` accepts touching double-quoted and mixed-quoted strings, contradicting Acceptance 4
- **Location:** [parse.go:37-87](../../../internal/startup/parse.go#L37-L87), [parse_test.go:18](../../../internal/startup/parse_test.go#L18)
- **Quoted code:**
  ```go
  // internal/startup/parse.go:46-55
  case c == '\'':
      end := strings.IndexByte(raw[i+1:], '\'')
      if afterSingle || end < 0 {
          return "", "", false
      }
  ```
- **Trigger:** Acceptance 4 states *"Two quoted strings that touch are refused"*, whereas `literal` tracks only `afterSingle` and resets it when entering `case c == '"'`, accepting `"a""b"`, `"a"'b'`, and `'a'"b"` (explicitly asserted in `parse_test.go:18` via ``a"b"'c'``). Unlike `'a''b'` under `RC_QUOTES`, zsh evaluates `"a""b"`, `"a"'b'`, and `'a'"b'` identically across options, so this does not save a wrong value — it is a spec/code divergence only.
- **Evidence:** Inspected [parse.go:46-74](../../../internal/startup/parse.go#L46-L74) and ran `TestLiteralDecodesOrRefuses` / `TestLiteralAgreesWithZsh`.
- **Smallest repair:** Either track `afterQuote` across both `'` and `"` in `literal` to match Acceptance 4 literally, or narrow Acceptance 4 to *"Two single-quoted strings that touch are refused"*.

---

## What Was Checked and Found Sound

- **Literal decoding agreement with zsh across options (`parse.go:37-96`, `parse_test.go:31-73`):** Tested 4,000 random combinations against `/bin/zsh -fs` across `rc_quotes`, `extended_glob`, `glob_subst`, `glob_assign`, `magic_equal_subst`, `ksh_arrays`, `sh_word_split`, `brace_ccl`, `csh_junkie_quotes`, `emulate sh`, and `emulate ksh`, and additionally verified `\"` / `\\$X` / `\!` handling in interactive `/bin/zsh -i` startup sourcing. Every accepted `literal` decodes identically to zsh.
- **No execution of startup files (`scan.go:332-345`):** `/bin/zsh` is invoked solely as `/bin/zsh -fns` with `PATH=/usr/bin:/bin`, receiving startup text via `Stdin` pipe (never `argv` or temp files) with `Stdout`/`Stderr` attached to `/dev/null` (so zsh syntax errors quoting offending lines never leak values), and non-1 exit statuses (timeout, signal, missing binary) poison `parser.err` and halt planning and file writes.
- **Project-file exclusion (`scan.go:177-201`, `startup_test.go:180-220`):** `.env`, `.env.*`, and `.envrc` basenames are checked before `EvalSymlinks` and again on the resolved target before `os.ReadFile`, and `migrate` accepts no file-path flags or arguments.
- **Keychain transport and pre-removal verification (`store.go:49-89, 278-323`, `migrate.go:332-397`):** Secret values travel to `/usr/bin/security -i` over `Stdin` (never `argv`), every write performs mandatory byte-for-byte read-back with rollback on failure, and `m.remove` re-acquires `LOCK_EX` and re-compares `GetLocked(name) == row.key.Value` and `index[name]` before planning or applying file edits.
- **Atomic file replacement, symlink target preservation, and temp cleanup (`edit.go:225-288`, `migrate_acceptance_test.go:189-231`):** Working copies sit in a `0700` sibling directory created by `os.MkdirTemp`, preserve permissions/xattrs/ACLs via `/bin/cp -p`, check `unchanged(f)` (both `resolved(f.named) == f.Path` and byte equality) immediately before `os.Rename`, sync the parent directory, clear immutable flags/ACLs in `discard` on failure, and survive full-disk (`ENOSPC`) writes without corrupting the target file or leaving `.envctl-*` folders behind.
- **Read-only, multi-hard-link, foreign-UID, and `chezmoi` guards (`scan.go:135-158, 302-313`, `migrate.go:28-42`):** Files with `Uid != os.Getuid()`, `Nlink > 1`, missing owner write bit, or managed/indeterminate `chezmoi source-path` responses (including errors and timeouts) are marked `ReadOnly`, never rewritten, and block Shell-key removal across all files when `~/.zshrc` lacks a hook and cannot be updated.
- **Non-interactive / agent refusal and terminal restoration (`migrate.go:75-83`, `migrate_picker.go:35-49, 246-250`):** Non-TTY stdin/stdout, `TERM=dumb`, `CI` (via `resolveRender`), `--no-tui`, and `--no-interaction` all exit 1 before `startup.Read` runs. `readMenu` restores raw terminal mode and non-blocking flags via `defer`, flushes type-ahead before prompts, and truncates runes in `fit()` before wrapping ANSI styles so escape sequences are never split.
- **Undo quoting (`edit.go:154-176`, `entry/scripts.go:10-12`):** Single-quote escaping (`'` -> `'\''`) safely round-trips all printable ASCII values (`0x20`–`0x7E`, validated by `store.ValidateValue`) without command or parameter expansion.

---

## What Could Not Be Verified

- **Linux kernel execution of `envctl migrate` (M2):** Cross-compilation (`GOOS=linux go vet ./...` and `GOOS=linux go test -c ./internal/cli ./internal/startup`) was executed on macOS; runtime behaviour on Linux when `/bin/zsh` is present was established by code trace (**judgement**).
- **Two-hop symlink chains passing through an intermediate `.env` symlink** (e.g. `~/link -> ~/app/.env -> ~/app/config/vars`): `filepath.EvalSymlinks` resolves the chain in one step, so `projectFile` inspects only the initial link name and final target, not intermediate symlink basenames (**judgement**; low practical likelihood).
- **Documentation, README, website, and operator-skill changes (Acceptance 18, T5):** Out of scope for `git diff 9aa1037..7bcbad5 -- internal`, which covers T1–T4 only.

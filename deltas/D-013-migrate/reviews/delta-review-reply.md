# neon's closing reply, 2026-12-25, on commit 6c61f38

Verbatim, except that paths on this Mac are written relative to the repository.

# Part 1, the contract

## Answers to the five contract questions

1. **Does the product do everything the working contract promises, and nothing it does not?**
   Almost, with two contract breaches found in Part 2:
   - **Acceptance 10** (*"guarded at most by a check that envctl exists, and not after a point where the file or the shell may stop"*): `hookLine` accepts a loading line gated behind unrelated `&&` conditions (for example `[[ -n $FLAG ]] && command -v envctl >/dev/null && eval "$(envctl export)"`), and `shellStops()` misses `exec`/`exit` inside an anonymous function `() { ... }`, `exec` with a leading redirection (`exec 2>/dev/null ...`), and `exec`/`exit` in a file sourced by both `~/.zprofile`/`~/.zshenv` and `~/.zshrc`. Each lets `migrate` remove a Shell key's line when a new terminal will not reach the loading line (see Part 2 findings 1–4).
   - **Acceptance 4 & 16** (*"A name is shown only where it cannot be part of a value"*; *"No value or part of one appears in output"*): `leaveLine` runs per-line without checking whether the line sits inside a multi-line quoted string or here-document, so an uppercase `WORD_KEY=...` line inside a multi-line value is printed to stdout as a refused variable name (see Part 2 finding 5).
   - Everything else in Acceptances 1–19 matches the implementation, and no out-of-scope behaviour (no `.env` opening, no file-path argument, no execution of startup files, no plain-text backup) was added.

2. **Does the working contract deliver every line of the brief, and does each `settled` line leave the brief true?**
   Yes, with one pending close item: the brief states *"The product record says plainly that envctl does not manage project environments. This replaces the parked idea of adopting `.env` files."* That text is in [docs/usage.md](../../../docs/usage.md#L169), while [docs/product.md](../../../docs/product.md), [docs/design.md](../../../docs/design.md), and [docs/deferrals.md](../../../docs/deferrals.md) (which still lists *"Project contexts and `.env` adoption"* as parked) are untouched in `9aa1037..6c61f38`. [D-013-spec.md](../../../deltas/D-013-migrate/D-013-spec.md#L144) explicitly schedules those three files and the decision record for close, so this is expected before close rather than a broken promise — it simply must happen before merge.
   Every `settled` line in [D-013-status.md](../../../deltas/D-013-migrate/D-013-status.md#L12-L28) narrows behaviour safely without contradicting any line of the brief.

3. **Do the demonstrations show what they say?**
   `TestAcceptanceMigrate*` in [migrate_acceptance_test.go](../../../internal/cli/migrate_acceptance_test.go) does. The captured walk in [walk.txt](../../../.harness/staging/D-013/walk.txt) has two defects caused by [walk.py](../../../.harness/staging/D-013/walk.py) (see Findings 1.1 and 1.2 below).

4. **Would the owner be surprised by anything here that neither the brief nor a `settled` line tells them?**
   Two small items worth flagging (both `noted`):
   - `deltas/D-013-migrate/` (including review requests and replies) was added to [public-files.txt](../../../public-files.txt#L13-L19). Previously only `docs/archive/` records appeared in `public-files.txt`, whereas [docs/design.md](../../../docs/design.md#L128-L131) notes that review records from earlier work are not linked as public documentation. Confirm before close whether `deltas/D-013-migrate/reviews/` is meant to ship in the public manifest or be archived/removed at close.
   - A startup file that merely mentions `ZDOTDIR` as a bare word in a string (for example `echo "ZDOTDIR is unset"`) causes `envctl migrate` to abort as if the file sets `ZDOTDIR` (see Part 2 finding 6).

5. **Do the guides, the skill, the README, the website line and `envctl migrate --help` match what the command does?**
   Yes, across [help.go](../../../internal/cli/help.go#L220-L258), [README.md](../../../README.md#L65), [site/index.html](../../../site/index.html#L268), [operator-skill/SKILL.md](../../../operator-skill/SKILL.md#L103-L108), [docs/usage.md](../../../docs/usage.md#L129-L185), [docs/troubleshooting.md](../../../docs/troubleshooting.md#L75-L106), [docs/security.md](../../../docs/security.md#L60), [docs/agent-setup.md](../../../docs/agent-setup.md#L82), [docs/for-agents.md](../../../docs/for-agents.md#L70-L71), and [docs/install.md](../../../docs/install.md#L185-L186). One minor omission in [docs/usage.md](../../../docs/usage.md#L313) is noted below.

---

## Contract findings

### 1.1. Captured walk tests `run --only` with a Shell key instead of the Command key (`noted`)
- **Location:** [.harness/staging/D-013/walk.py:30](../../../.harness/staging/D-013/walk.py#L30), [.harness/staging/D-013/walk.txt:110-121](../../../.harness/staging/D-013/walk.txt#L110-L121)
- **Trigger:** In `walk.py`, `D+D+'s\r'` switches row 3 (`GITHUB_TOKEN`) to Command scope while leaving `STRIPE_API_KEY` as Shell. The next step then runs `envctl run --only STRIPE_API_KEY` instead of `GITHUB_TOKEN`.
- **Evidence:** In [walk.txt:110-120](../../../.harness/staging/D-013/walk.txt#L110-L120), `STRIPE_API_KEY` is already 23 chars in the terminal (`OPENAI 23 chars, GITHUB 0 chars, STRIPE 23 chars`) and listed under `Shell`, while `GITHUB_TOKEN` is under `Command`. Printing `run --only gives STRIPE 23 chars` only reads the value already inherited from the shell and does not demonstrate `run --only` delivering a Command key.
- **Smallest repair:** Change `STRIPE_API_KEY` to `GITHUB_TOKEN` in `walk.py:30` and regenerate `walk.txt`.

### 1.2. Captured walk reports `[exit 0]` when an agent tries `envctl migrate` (`noted`)
- **Location:** [.harness/staging/D-013/walk.py:31](../../../.harness/staging/D-013/walk.py#L31), [.harness/staging/D-013/walk.txt:123-128](../../../.harness/staging/D-013/walk.txt#L123-L128)
- **Trigger:** `walk.py:31` runs `envctl migrate </dev/null 2>&1 | cat`, so zsh returns `cat`'s exit status (`0`) rather than `envctl migrate`'s (`1`).
- **Evidence:** [walk.txt:123-128](../../../.harness/staging/D-013/walk.txt#L123-L128) prints the refusal message followed by `[exit 0]`, contradicting Acceptance 1 (*"exits 1"*).
- **Smallest repair:** Run `envctl migrate </dev/null` (without `| cat`, or with `set -o pipefail`) in `walk.py:31` so the walk shows `[exit 1]`.

### 1.3. `docs/usage.md` `--no-interaction` table omits `migrate` (`noted`, judgement)
- **Location:** [docs/usage.md:313](../../../docs/usage.md#L313)
- **Trigger:** Reading the global options table in `docs/usage.md`: *"Refuses prompts. `set`, `ask` and `peek` cannot run with it."*
- **Evidence:** `migrate` also refuses `--no-interaction` ([migrate.go:87](../../../internal/cli/migrate.go#L87)), as documented in `migrate --help` and `docs/troubleshooting.md`.
- **Smallest repair:** Update the sentence to *"`set`, `ask`, `peek` and `migrate` cannot run with it."*

### 1.4. `public-files.txt` lists `deltas/D-013-migrate/reviews/` (`noted`, judgement)
- **Location:** [public-files.txt:13-19](../../../public-files.txt#L13-L19)
- **Trigger:** Preparing the close/merge of D-013.
- **Evidence:** `public-files.txt` adds the working `deltas/D-013-migrate/` folder including review requests and replies, whereas prior deltas appear only as closed archive summaries under `docs/archive/`.
- **Smallest repair:** At close, confirm whether `deltas/D-013-migrate/` moves to `docs/archive/` and update `public-files.txt` accordingly.

## What was checked and found sound (Part 1)
- All four `TestAcceptanceMigrate*` tests in [migrate_acceptance_test.go](../../../internal/cli/migrate_acceptance_test.go) ran and passed against a throwaway Keychain service (`go test -tags=acceptance -count=1 -run AcceptanceMigrate ./internal/cli`), proving round-trip migration, Shell vs Command delivery in a real `/bin/zsh -lic`, leak scanning, closed-window recovery, full-disk (`HFS+` 2 MB image) safety, and `.zshenv` unticked-by-default behaviour.
- `scripts/check-site` passed (35/35 checks across all 6 viewports), `go test -count=1 ./internal/cli -run 'TestPublicDocumentation|TestOperator'` passed, and `go vet ./...` exited 0.
- Every error message quoted in [docs/troubleshooting.md](../../../docs/troubleshooting.md#L75-L106) matches the actual strings emitted by [migrate.go](../../../internal/cli/migrate.go) and [edit.go](../../../internal/startup/edit.go).
- The operator skill preserves every existing ban on opening secret files and explicitly forbids running `envctl migrate`.

## What could not be verified (Part 1)
- Close-time truth updates ([docs/product.md](../../../docs/product.md), [docs/design.md](../../../docs/design.md), [docs/deferrals.md](../../../docs/deferrals.md), and the startup-file decision record) are scheduled for close and are not in `9aa1037..6c61f38`.
- Interactive desktop rendering of the picker in Ghostty/Terminal.app (only PTY-driven tests and `walk.txt` were inspected).

---

# Part 2, the critic

## Audit of carbon's repairs (`T4-review-reply.md` and commit `6c61f38`)

- **Holds:** C2 (braceless `function` / `SHORT_LOOPS` via `openLine` + `do :\ndone\n`; `time` and `coproc` were also checked in `/bin/zsh` and end at the newline), C3 (`store.ReplaceSeen` under `LOCK_EX`), C4 (`uses` treating any non-read mention as a potential change), H1 (scope-change check in `remove`), H2 (split `setMacAttributes` / `macAttributes`), M1 (`ReadIndex` under `LOCK_EX` and deduplicated `back` / scope hints in `undo`), M2 (`migrateSupported = runtime.GOOS == "darwin"` before `startup.Read`), M3 (`TestMigrateStopSignals` and `Place.String()` keying in `reasons`), L1 (`\r?$` in `noteLine`), L2 (spec narrowed to touching single-quoted strings).
- **Partially holds:**
  - **C1** holds for single-line quoted strings, `==`, and trailing comments, but still leaks from multi-line strings and here-documents (Finding 2.5).
  - **C5** holds for `.zlogin`, shared-file `elsewhere` propagation, `: ${ZDOTDIR:=...}`, and simple guarded `exec`/`return`, but leaves three `shellStops` gaps where `exec`/`exit` still cuts off an appended loading line (Findings 2.2, 2.3, 2.4).

---

## Critic findings

### 2.1. `hookLine` accepts a loading line gated by unrelated `&&` conditions, losing Shell keys in new terminals (`must-fix`)
- **Location:** [internal/startup/parse.go:27](../../../internal/startup/parse.go#L27), [internal/startup/scan.go:426-431](../../../internal/startup/scan.go#L426-L431)
- **Trigger:** `~/.zshrc` has a conditional loading line such as:
  ```zsh
  export SHELL_KEY=synthetic-shell
  [[ -n $NEVER_SET ]] && command -v envctl >/dev/null && eval "$(envctl export)"
  ```
  Because `[^#'";|]*` in `hookLine` matches `&`, `[`, `]`, `$`, and spaces, any chain of `&&` conditions before `envctl` is treated as *"guarded at most by a check that envctl exists"*.
- **Evidence (executed in scratch copy of `6c61f38`):** `TestReviewReproHookWithExtraCondition` returned `hook=2 changes=1 addHook=false kept=0`, deleted `export SHELL_KEY=synthetic-shell`, added no top-level hook, and a fresh `/bin/zsh -lic` saw `SHELL_KEY=<>`.
- **Smallest repair:** Exclude `&` from the guard character class in `hookLine` — change `[^#'";|]*\benvctl\b[^#'";|]*&&` to `[^#'";|&]*\benvctl\b[^#'";|&]*&&` — and require the guard to start with a recognised existence check (`command -v`, `whence`, `type`, `hash`, `which`, or `[[`/`[` `-x`).

### 2.2. `inFunction` treats zsh anonymous functions `() { ... }` as deferred functions, ignoring immediate `exec`/`exit` (`must-fix`)
- **Location:** [internal/startup/parse.go:23](../../../internal/startup/parse.go#L23), [internal/startup/scan.go:399-415](../../../internal/startup/scan.go#L399-L415)
- **Trigger:** `~/.zshrc` uses a zsh anonymous function (a common scoping idiom) that may `exec` or `exit` at startup:
  ```zsh
  export SHELL_KEY=synthetic-shell
  () {
    exec /usr/bin/env
  }
  ```
  In `function`, `[^\s=;&|()]*` allows zero characters, so `() {` matches as a named function. `inFunction` returns `true`, `firstStop` skips the `exec`, and `migrate` deletes `export SHELL_KEY=...` and appends `eval "$(envctl export)"` below the anonymous function where it never runs.
- **Evidence (executed in scratch copy of `6c61f38`):** `TestReviewRepro3AnonymousFunctionExec` reported `keys=1 shellStops=7 changes=1 addHook=true kept=0 | before="SHELL_KEY=synthetic-shell" after="<missing>"`.
- **Smallest repair:** Change `[^\s=;&|()]*` in `function` ([parse.go:23](../../../internal/startup/parse.go#L23)) to `[^\s=;&|()]+` so an anonymous `() { ... }` is never treated as a deferred function (for `return` inside `() { ... }`, `return` only exits the anonymous function, whereas `exit`/`exec` ends the shell; treating anonymous functions as non-deferred is safe and conservative).

### 2.3. `leaves` and `leavesAll` miss `exec` when a redirection precedes the command (`must-fix`)
- **Location:** [internal/startup/parse.go:21-22](../../../internal/startup/parse.go#L21-L22)
- **Trigger:** `~/.zshrc` runs `exec` with a redirection before the command name, such as `exec 2>/dev/null tmux` or `exec >/dev/null fish`. Because the regex `exec[ \t]+[^0-9{<>& \t]\S*` rejects any token starting with a digit or `<`/`>` immediately after `exec`, it mistakes the whole line for a redirection-only `exec` (like `exec 3>&1`) and ignores the command that follows.
- **Evidence (executed in scratch copy of `6c61f38`):** With `.zshrc` containing `export SHELL_KEY=synthetic-shell` and `exec 2>/dev/null /usr/bin/env`, `TestReviewRepro3ExecWithRedirection` reported `keys=1 shellStops=5 changes=1 addHook=true kept=0 | before="SHELL_KEY=synthetic-shell" after="<missing>"`.
- **Smallest repair:** Skip zero or more redirection tokens after `exec` before checking for a command word (for example `exec(?:[ \t]+(?:[0-9]*[<>][^\s;)}]*|[<>]&[0-9-]+))*[ \t]+[^0-9{<>& \t;)}]\S*`).

### 2.4. `shellStops` misses `exit`/`exec` in a file sourced by both `~/.zprofile`/`~/.zshenv` and `~/.zshrc` (`must-fix`)
- **Location:** [internal/startup/scan.go:417-425](../../../internal/startup/scan.go#L417-L425)
- **Trigger:** Both `~/.zprofile` (or `~/.zshenv`) and `~/.zshrc` source `~/.shared`, and `~/.shared` contains a conditional `exec` or `exit` that triggers when sourced from `~/.zshrc` (for example `[[ -o interactive ]] && ... && exec tmux`). Because `roots` visits `.zprofile` before `.zshrc`, `~/.shared` keeps `f.root == ".zprofile"`, and `reachedAgain` does not record that `.zshrc` also loads it. `shellStops()` only inspects files with `f.root == ".zshrc"`, so it misses the `exec` and appends the loading line after `source ~/.shared`.
- **Evidence (executed in scratch copy of `6c61f38`):** `TestReviewRepro3SharedFileExec` reported `keys=1 shellStops=6 changes=1 addHook=true kept=0 | before="SHELL_KEY=synthetic-shell" after="<missing>"`.
- **Smallest repair:** Track the earliest line in `~/.zshrc` that reaches each file (for example `zshrcLine int`, updated on both first load and `reachedAgain` when `root == ".zshrc"`), and in `shellStops()` check every file with `f.zshrcLine > 0 && f.firstStop(leavesAll) < len(f.lines)` using `f.zshrcLine - 1`.

### 2.5. `leaveLine` prints uppercase `KEY=value` lines inside multi-line strings or here-documents to stdout (`must-fix`)
- **Location:** [internal/startup/scan.go:499-528](../../../internal/startup/scan.go#L499-L528)
- **Trigger:** A multi-line string or here-document in a startup file contains a line with an uppercase key-shaped token followed by a single `=`:
  ```zsh
  export MULTILINE_BLOB="line1
  SECRET_INNER_PART_KEY=eyJhbGciOiJIUzI1NiJ9
  "
  ```
  `code(line)` runs per-line without knowing that line 2 is inside an open quote from line 1, and `leaveLine` never checks `f.standsAlone(i)`. Because `constant.MatchString("SECRET_INNER_PART_KEY")` and `after[0] != '='` are both true, `leaveLine` treats part of `MULTILINE_BLOB`'s value as a variable name and prints it in `Left for you`.
- **Evidence (executed in scratch copy of `6c61f38`):** `TestReviewReproMultilineLeak` logged:
  `Left: name="SECRET_INNER_PART_KEY" place=~/.zshrc, line 2 reason="It isn't a plain export line."`
  Violates Acceptance 4 and Acceptance 16.
- **Smallest repair:** In `leaveLine` ([scan.go:500](../../../internal/startup/scan.go#L500)), pass `standsAlone := f.standsAlone(i)` (or check it before naming a variable): when `!f.standsAlone(i)`, set `inside = true` (reporting only the file and line number with `whyInside`) rather than printing any candidate name from inside an unclosed quote, here-document, or block.

### 2.6. Mentioning `ZDOTDIR` in a string literal aborts `envctl migrate` (`noted`)
- **Location:** [internal/startup/scan.go:244-246](../../../internal/startup/scan.go#L244-L246)
- **Trigger:** Any startup file contains a bare `ZDOTDIR` inside a string or echo, such as `echo "ZDOTDIR is unset"`. Because `uses(line, "ZDOTDIR")` flags every occurrence not preceded by `$`, `Read` aborts the entire migration.
- **Evidence (executed in scratch copy of `6c61f38`):** `TestReviewReproZdotdirMention` logged:
  `Read err: ~/.zshrc, line 1 sets ZDOTDIR, and migrate does not support zsh files in another folder`.
- **Smallest repair:** In `scan.go:244`, check `uses` against `bare` (with quoted strings masked) or match explicit `ZDOTDIR` assignments (`ZDOTDIR=`, `export "ZDOTDIR"=`, `${ZDOTDIR:=...}`, `read ... ZDOTDIR`, `printf -v ZDOTDIR`) so prose inside quotes does not abort `migrate`.

### 2.7. Minor inaccuracies on partial failures (`noted`, judgement)
- **Location:** [internal/cli/migrate.go:380-427](../../../internal/cli/migrate.go#L380-L427), [internal/startup/scan.go:111-120](../../../internal/startup/scan.go#L111-L120)
- **Trigger & evidence (judgement by code trace):**
  1. When a key appears in two files (e.g. `~/.zshrc` and `~/.secrets`), if the first file updates cleanly and the second fails `Apply()`, `result()` reports `NAME is still in ~/.zshrc, line 1 and ~/.secrets, line 1` even though `~/.zshrc, line 1` was already removed. No key is lost (Keychain and `~/.secrets` both hold it).
  2. At [migrate.go:425](../../../internal/cli/migrate.go#L425), `mutationFreshnessResult` checks `chosen` rather than whether any key was actually copied, so it can print a stale-backup warning even if every copy failed.
  3. At [scan.go:111-115](../../../internal/startup/scan.go#L111-L115), if `~/.zprofile` sources `~/dotfiles/zshrc` and `~/.zshrc` is a symlink to `~/dotfiles/zshrc`, `s.files` stores `Shown: "~/dotfiles/zshrc"`, so the `f.Shown == "~/.zshrc"` loop leaves `s.zshrc == nil` and refuses to remove Shell keys (safe refusal, confusing message).
- **Smallest repair:** Match `s.zshrc` by resolved `f.Path == resolved(path)` in `scan.go:111`; track whether at least one copy succeeded before calling `mutationFreshnessResult`; record which file(s) actually failed per key when formatting `stays`.

## What was checked and found sound (Part 2)
- **Test suites run and passing:** `go test -count=1 ./internal/startup`, `go test -count=1 -run Migrate ./internal/cli`, `go test -tags=acceptance -count=1 -run AcceptanceMigrate ./internal/cli`, and `go vet ./...` all passed.
- **Value parsing vs real zsh:** Confirmed `literal()` matches `/bin/zsh -lic` even on `"\!"` and `"!"` in interactive startup files, and `TestLiteralAgreesWithZsh` covers 4,000 random combinations across 7 zsh option sets.
- **Transactional safety & concurrency:** Keychain writes use `SetWithPolicy` / `ReplaceSeen` with mandatory read-back and rollback under `LOCK_EX`; pre-removal re-verifies both value and scope under `LOCK_EX`; `replaceFile` uses a `0700` sibling temp directory, `/bin/cp -p`, pre-swap byte/symlink verification, `fsync` of file and parent dir, and flag/ACL-clearing `discard` on error; `holdSignals` prevents mid-key or mid-file termination and is now covered by `TestMigrateStopSignals`.
- **Non-interactive & project-file guards:** Non-TTY, `TERM=dumb`, `--no-tui`, `--no-interaction`, non-macOS, multi-hop `.env` symlinks, read-only/foreign-UID/hard-linked files, and chezmoi-managed or indeterminate files all fail closed.
- **No repo modifications:** `git status -s` confirmed the working tree remained untouched throughout the review.

## What could not be verified (Part 2)
- Runtime behaviour of `migrateSupported = false` on an actual Linux kernel (verified by code inspection and `TestMigrateNeedsMacOS` only).
- Real macOS `chezmoi` binary behaviour against a live chezmoi-managed home directory (verified against stubbed `chezmoi` in `TestChezmoiAnswers` and code inspection of `chezmoiManages`).
- Arbitrary dynamic zsh constructs (for example `eval`, `alias export=...`, or `source "$DYNAMIC_PATH"`) — outside static-parsing scope and explicitly documented in [docs/troubleshooting.md](../../../docs/troubleshooting.md#L91-L100).

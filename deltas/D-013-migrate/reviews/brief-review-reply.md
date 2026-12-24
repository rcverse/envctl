# neon's reply, 2026-12-25

Verbatim, except that paths on this Mac are written relative to the repository.

### Findings

#### 1. Non-movable assignments and `unset` to the same name can save the wrong key and clobber runtime values
- **Contract items:** Acceptance 4, 7, 10.
- **Concrete input:**
  ```zsh
  export OPENAI_API_KEY="sk-old-1111"
  OPENAI_API_KEY="sk-new-2222"
  ```
  Or a default followed by a conditional override, command substitution, or `unset`:
  ```zsh
  export OPENAI_API_KEY="sk-default-1111"
  if [[ "$PROFILE" == "work" ]]; then
    export OPENAI_API_KEY="sk-work-2222"
  fi
  ```
  ```zsh
  export GITHUB_TOKEN="ghp_fallback_1111"
  export GITHUB_TOKEN="$(gh auth token)"
  ```
- **What goes wrong:** Acceptance 7 says "The same name set more than once moves only if every value is identical", without stating that *non-movable* assignments and `unset` count. In zsh, a bare `OPENAI_API_KEY="sk-new-2222"` updates the already-exported variable. If duplicate detection inspects only movable lines (Acceptance 4), `migrate` saves the stale `sk-old-1111` (or `sk-default-1111` / `ghp_fallback_1111`), removes the top-level line, and appends `eval "$(envctl export)"` at the **end** of `~/.zshrc` (Acceptance 10). In every new terminal, the appended loading line then runs *after* the bare reassignment, `if` block, `$(gh auth token)`, or `unset` — silently saving the wrong key and overwriting the user's actual value.
- **Evidence:**
  ```sh
  TMP=$(mktemp -d)
  cat > "$TMP/test.zsh" <<'EOF'
  export OVER="old_val"
  OVER="new_val"
  EOF
  env -i HOME="$TMP" PATH="/usr/bin:/bin" zsh -f -c 'source "$HOME/test.zsh"; env | grep ^OVER='
  # Output:
  # OVER=new_val
  ```
- **Smallest contract repair:** Amend Acceptance 7 so a name is movable only if *every* assignment to it across all scanned files — including bare `NAME=...`, `+=`, `typeset`/`declare` with other flags, conditional/function/loop assignments, and non-literal expressions — is movable with the identical value, and the name is never `unset`. Otherwise leave all its lines alone and list them with the reason.
- **Brief impact:** None; enforces "When it can't move a key safely, it says why and leaves the line alone."

---

#### 2. Atomic replacement "keeping mode, owner, links" is impossible for hard links and destructive/leaky for symlinks
- **Contract items:** Acceptance 11 (and interacts with Acceptance 14 and 16).
- **Concrete situation:** A user whose `~/.zshrc` is a symlink into a dotfiles repository (`~/.zshrc -> ~/dotfiles/zshrc`, standard with GNU Stow, dotbot, or rcm), a hard-linked file (`nlink > 1`), or a file owned by another UID.
- **What goes wrong:**
  1. **Symlinks:** Creating a temp file beside `~/.zshrc` and calling `rename(2)` replaces the symlink itself with a regular file, breaking the dotfiles setup and **leaving the plaintext keys in `~/dotfiles/zshrc`**. Conversely, silently resolving the symlink and renaming over `~/dotfiles/zshrc` mutates a file outside `$HOME` (often a Git working tree) without telling the user the real path.
  2. **Hard links:** Atomic `rename(2)` replaces the directory entry with a new inode; it cannot preserve hard links. Any other hard link continues pointing to the old inode containing the plaintext keys.
  3. **Owner:** A non-root process on macOS cannot `chown` a file to another user (`EPERM`).
- **Evidence:**
  ```sh
  TMP=$(mktemp -d)
  echo "secret" > "$TMP/real_rc"
  ln -s "$TMP/real_rc" "$TMP/sym_rc"
  ln "$TMP/real_rc" "$TMP/hard_rc"
  echo "cleaned" > "$TMP/tmp_rc" && mv "$TMP/tmp_rc" "$TMP/sym_rc"
  echo "sym_rc is symlink? $(test -L "$TMP/sym_rc" && echo yes || echo no); real_rc=$(cat "$TMP/real_rc")"
  echo "cleaned2" > "$TMP/tmp_rc2" && mv "$TMP/tmp_rc2" "$TMP/real_rc"
  echo "hard_rc still has: $(cat "$TMP/hard_rc")"
  # Output:
  # sym_rc is symlink? no; real_rc=secret
  # hard_rc still has: secret
  ```
- **Smallest contract repair:** Remove the unsatisfiable "owner, links" promise from Acceptance 11. Specifically: (a) treat hard-linked files (`nlink > 1`) and files not owned by the current UID as read-only (copy keys, report the lines for manual removal, never rewrite); (b) for symlinks, either treat them as read-only (like chezmoi files, naming the resolved target to edit) or resolve the target, show the resolved path in Step 2's confirmation, and place the `0600` temp file beside that resolved target while preserving its mode.
- **Brief impact:** None; consistent with leaving unsafe files alone and telling the user what to remove.

---

#### 3. Reusing `doctor.HasHook` risks silently breaking shells, and Acceptance 10 collides with Acceptance 14 when `~/.zshrc` is chezmoi-managed
- **Contract items:** Acceptance 10, 14; Touched seams ("Doctor: its loading-line check is reused").
- **Concrete situations:**
  1. `~/.zshrc` contains `eval "$(envctl export)"` inside an `if` block, inside a function definition (`load_keys() { ... }`), inside a heredoc (`cat <<'EOF'`), or behind a conditional guard like `[[ -n "$LOAD_KEYS" ]] && eval "$(envctl export)"`.
  2. `~/.zshrc` is managed by chezmoi (and lacks the loading line), while `~/.secrets` (unmanaged) holds Shell keys to migrate.
  3. `~/.zshrc` does not end with a trailing newline when `migrate` appends `eval "$(envctl export)"`.
- **What goes wrong:**
  1. `HasHook` in [hook.go](../../../internal/doctor/hook.go#L15-L24) is a line-by-line regex (`^(?:[^#'"]*&&\s*)?eval "\$\(envctl export\)"\s*(?:#.*)?$`) that ignores block nesting, functions, heredocs, and arbitrary `&&` conditions. For `doctor` a false positive is advisory; for `migrate` it causes Shell keys to be **deleted** without adding an active loading line, so new terminals lose those keys.
  2. Acceptance 10 requires `~/.zshrc` to have the loading line before any Shell key's line is removed, while Acceptance 14 forbids writing a chezmoi-managed `~/.zshrc`. The contract does not state that Shell key lines in *other*, unmanaged files (like `~/.secrets`) must also be kept until the user adds the loading line at the chezmoi source.
  3. Appending `eval "$(envctl export)"` without ensuring a preceding newline concatenates it onto the last line (e.g. turning it into a comment or syntax error).
- **Evidence:** Inspected [hook.go](../../../internal/doctor/hook.go#L15-L24) and verified missing-newline append:
  ```sh
  TMP=$(mktemp -d)
  printf 'export EXISTING=1 # comment' > "$TMP/no_nl.zsh"
  printf 'eval "$(envctl export)"\n' >> "$TMP/no_nl.zsh"
  cat "$TMP/no_nl.zsh"
  # Output:
  # export EXISTING=1 # commenteval "$(envctl export)"
  ```
- **Smallest contract repair:** In Acceptance 10, detect the loading line with the same structure-aware parser used for assignments (requiring a top-level, unconditional line or one guarded only by `command -v envctl`), rather than reusing `doctor.HasHook` directly; require a leading newline when appending to a file without one; and state that if `~/.zshrc` lacks the loading line and cannot be written (chezmoi-managed or read-only), Shell keys are copied to Keychain but no Shell key's line is removed from any file until the user adds the loading line.
- **Brief impact:** None; preserves "An old line is removed only if..." and the chezmoi non-modification rule.

---

#### 4. Unspecified literal grammar invites zsh-specific mis-parses (`RC_QUOTES`, `EQUALS`, tilde, `typeset` flags, continuations, heredocs) that save the wrong key and delete the right one
- **Contract items:** Acceptance 4; Decisions 4, 6.
- **Concrete inputs:**
  - `setopt RC_QUOTES` (common in Prezto/Oh My Zsh setups) with `export K='abc''def'` → zsh sets `abc'def`; default zsh sets `abcdef`.
  - Unquoted `export K==sh` (zsh `EQUALS` is on by default) → `/bin/sh`; `export K=~/secret` → `$HOME/secret`.
  - `typeset -xu K=abc` → `ABC` (uppercase transform); `typeset -rx K=abc` → read-only variable.
  - Line continuation `export K=abc\` followed by `def` → `abcdef`.
  - `export FAKE=123` inside a heredoc (`cat <<EOF`) or multi-line quote.
- **What goes wrong:** Acceptance 4 says "whose value is a literal the parser decodes exactly as zsh does" without bounding the grammar, and Decision 6 tests only against *default* zsh. A parser that accepts concatenated quotes (`'a''b'`) will match default zsh in tests, yet under `setopt RC_QUOTES` it will save `abcdef`, verify `abcdef` in Keychain, and **delete the line holding `abc'def`**, losing the real key. Similarly, a line-oriented parser truncates line continuations or corrupts heredocs, and `typeset -xu` saves the wrong case.
- **Evidence:**
  ```sh
  TMP=$(mktemp -d)
  cat > "$TMP/rcq.zsh" <<'EOF'
  setopt RC_QUOTES
  export K='abc''def'
  printf "RC_QUOTES K=%s\n" "$K"
  unsetopt RC_QUOTES
  export K2='abc''def'
  printf "NO_RC_QUOTES K2=%s\n" "$K2"
  EOF
  env -i HOME="$TMP" PATH="/usr/bin:/bin" zsh -f "$TMP/rcq.zsh"
  # Output:
  # RC_QUOTES K=abc'def
  # NO_RC_QUOTES K2=abcdef

  env -i HOME="$TMP" PATH="/usr/bin:/bin" zsh -f -c '
  export A==sh; export B=~/secret; printf "A=%s\nB=%s\n" "$A" "$B"'
  # Output:
  # A=/bin/sh
  # B=/var/folders/.../secret

  cat > "$TMP/test.zsh" <<'EOF'
  export CONT=abc\
  def
  typeset -xu UPPER=abc
  EOF
  env -i HOME="$TMP" PATH="/usr/bin:/bin" zsh -f -c 'source "$HOME/test.zsh"; env | grep -E "^(CONT|UPPER)=" | sort'
  # Output:
  # CONT=abcdef
  # UPPER=ABC
  ```
- **Smallest contract repair (also a simpler alternative):** Replace "decodes exactly as zsh does" in Acceptance 4 with a tight, unambiguous literal grammar: accept only (a) a single `'...'` with no adjacent quotes, (b) a single `"..."` containing no `$`, `` ` ``, `\`, or `!`, or (c) a single unquoted token with no leading `~` or `=` and no shell metacharacters (`\`, `$`, `` ` ``, `'`, `"`, `#`, whitespace, `;`, `&`, `|`, `<`, `>`, `(`, `)`, `{`, `}`, `*`, `?`, `[`, `]`, `^`, `!`, `:~`); allow only exact `export`, `typeset -x`, `declare -x` (or `-gx`/`-xg`) with no other flags; and require tracking heredocs, multi-line quotes, and `\` line continuations so lines inside them are refused. Everything else goes to "Left for you".
- **Brief impact:** None; makes Decision 4 ("An unusual line is refused, not interpreted") concrete and shrinks the parser.

---

#### 5. Keys in `~/.zprofile` and `~/.zlogin` start ticked with no warning, breaking non-interactive login shells and IDEs
- **Contract items:** Acceptance 5, 10.
- **Concrete situation:** A macOS developer keeps `export GITHUB_TOKEN=...` in `~/.zprofile` (alongside `brew shellenv`) so non-interactive login shells — spawned by VS Code, Cursor, JetBrains IDEs, Xcode, Raycast, or `ssh host cmd` (`zsh -lc ...`) — inherit it.
- **What goes wrong:** Acceptance 5 unticks and warns only for `~/.zshenv`. Keys in `~/.zprofile` and `~/.zlogin` start **ticked** as Shell scope, and Acceptance 10 loads Shell keys only from `~/.zshrc`. Non-interactive login shells read `~/.zprofile` and `~/.zlogin` and **never read `~/.zshrc`**, so those tools silently lose the moved keys.
- **Evidence:**
  ```sh
  TMP=$(mktemp -d)
  echo 'export FROM_ZPROFILE="val_from_zprofile"' > "$TMP/.zprofile"
  echo 'export FROM_ZSHRC="val_from_zshrc"' > "$TMP/.zshrc"
  env -i HOME="$TMP" PATH="/usr/bin:/bin" zsh -l -c 'printf "ZPROFILE=%s ZSHRC=%s\n" "$FROM_ZPROFILE" "$FROM_ZSHRC"'
  # Output:
  # ZPROFILE=val_from_zprofile ZSHRC=
  ```
- **Smallest contract repair:** In Acceptance 5, start keys found in `~/.zprofile` and `~/.zlogin` unticked with a warning (like `~/.zshenv`), noting that non-interactive login shells and IDEs read those files without reading `~/.zshrc`.
- **Brief impact:** None.

---

#### 6. `source` following in Acceptance 2 is both too narrow (misses guarded `~/.secrets`) and too wide (walks Homebrew and plugin frameworks)
- **Contract items:** Acceptance 2.
- **Concrete inputs:**
  - Too narrow: `[[ -f ~/.secrets ]] && source ~/.secrets`, `[ -r "$HOME/.secrets" ] && . "$HOME/.secrets"`, or `if [[ -f ~/.secrets ]]; then source ~/.secrets; fi`. Almost every mature `~/.zshrc` guards `~/.secrets` this way so a fresh machine does not print `no such file or directory`. "A plain `source PATH` or `. PATH`" silently misses it.
  - Too wide: `source /opt/homebrew/share/zsh-autosuggestions/zsh-autosuggestions.zsh` (a literal path) or `source ~/.oh-my-zsh/oh-my-zsh.sh` (starts with `~/`, followed "to any depth"). On Apple Silicon Macs, `/opt/homebrew` is user-owned and writable; following arbitrary literal paths and unbounded recursion scans hundreds of third-party scripts, floods "Left for you", and can offer to edit Homebrew/plugin files or a project script referenced by literal path.
- **What goes wrong:** Fails to find the user's real `~/.secrets` in common setups while over-scanning (and potentially rewriting) third-party scripts outside personal dotfiles.
- **Evidence:** Judgement from Acceptance 2 and the brief ("personal files those load, such as `~/.secrets`").
- **Smallest contract repair (also a simpler alternative):** Restrict followed `source`/`.` targets to regular files whose resolved path lies **inside `$HOME`** (never `/opt/homebrew`, `/usr/local`, `/etc`), cap recursion depth and file size, and recognise simple existence/readability guards on the same path (`[[ -f P ]] && source P`, `[ -r P ] && . P`, `if [[ -f P ]]; then source P; fi`) while reporting unfollowed conditional or dynamic `source` lines.
- **Brief impact:** None; makes the brief's "personal files those load, such as `~/.secrets`" work in practice.

---

#### 7. Existing-key scope handling and Keychain orphans conflict with "Store: used as it is"
- **Contract items:** Acceptance 6, 8; Touched seams ("Store: used as it is").
- **Concrete situations:**
  1. A key already in envctl appears in the choosing screen. Acceptance 6 says "A name already in envctl keeps its scope", which is ambiguous between *defaults to* its current scope and *cannot be changed*; the throwaway preview at [main.go](../../../.harness/staging/D-013/preview/main.go#L162-L166) lets `S` toggle scope on an existing key (`STRIPE_API_KEY`).
  2. A key exists in Keychain as an unindexed orphan (absent from `names`), and the user ticks it with Command scope. In [store.go](../../../internal/store/store.go#L274-L297), `SetWithPolicy` returns an error whenever `oldErr == nil` (line 284), `Replace` returns an error when `!indexed` (line 275), and `Set` always writes `Export` (Shell).
- **What goes wrong:** Either `migrate` silently ignores a scope toggle shown on screen, or fails unexpectedly on an orphaned Keychain item (and Acceptance 6 does not state that an already-matching key skips copying and proceeds straight to removal).
- **Evidence:** Inspected [store.go](../../../internal/store/store.go#L254-L308) and [main.go](../../../.harness/staging/D-013/preview/main.go#L162-L166).
- **Smallest contract repair:** State in Acceptance 6 that (a) an existing indexed key's scope is locked in `migrate` (shown as its current scope; changed via `envctl scope`), (b) an existing key with an identical value skips Step 1 copying and proceeds to Step 2 removal, and (c) an unindexed Keychain orphan is reported as inconsistent (`envctl doctor`) and left alone.
- **Brief impact:** None.

---

#### 8. `--undo` on a Shell key leaves the restored line silently shadowed by `eval "$(envctl export)"`
- **Contract items:** Acceptance 10, 13.
- **Concrete situation:** A user migrates `OPENAI_API_KEY` (Shell) from `~/.zshrc` line 15, runs `envctl migrate --undo` to put it back, and later edits line 15 in `~/.zshrc` to rotate the key.
- **What goes wrong:** Because Acceptance 10 places `eval "$(envctl export)"` at the **end** of `~/.zshrc` and Acceptance 13 keeps both the Keychain copy and the loading line, every new terminal evaluates the restored line 15 and then immediately overwrites `OPENAI_API_KEY` with the old Keychain value at the end of `~/.zshrc`.
- **Evidence:** Judgement from Acceptance 10 and 13.
- **Smallest contract repair:** In Acceptance 13, require the `--undo` result to warn when restored keys are in Shell scope that `eval "$(envctl export)"` at the end of `~/.zshrc` still overrides them until removed from envctl (`envctl remove NAME`).
- **Brief impact:** None.

---

#### 9. Minor spec gaps worth clarifying before coding
- **`ZDOTDIR` without `export` (Acceptance 3):** In zsh, bare `ZDOTDIR=~/.config/zsh` in `~/.zshenv` redirects startup files without `export`. Ensure Acceptance 3 matches bare `ZDOTDIR=...` as well as `export`/`typeset` forms. *(Evidence: judgement.)*
- **`--no-tui` on the one-screen picker (Acceptance 1):** The preview at [main.go](../../../.harness/staging/D-013/preview/main.go#L123-L175) redraws in place with ANSI escapes (`\x1b[%dA\x1b[J`), which also corrupts output when the key list exceeds terminal height. Clarify whether `--no-tui` falls back to a sequential line prompt (as [restore_menu.go](../../../internal/cli/restore_menu.go#L72-L112) does) rather than ANSI cursor redrawing. *(Evidence: inspected [main.go](../../../.harness/staging/D-013/preview/main.go#L123-L147) and [restore_menu.go](../../../internal/cli/restore_menu.go#L72-L112).)*

---

### Checked and found sound
- **Two-step copy-then-remove with verified read-back (Acceptance 8, 9, 15):** Verified in [store.go](../../../internal/store/store.go#L288-L304) that `Store.save` writes via `security -i`, reads back byte-for-byte with `GetLocked`, and rolls back on mismatch or index write failure; re-checking Keychain right before file removal prevents deleting a line if Keychain changed between steps.
- **Terminal gate and agent boundary (Acceptance 1, 18):** Refusing non-TTY stdin/stdout and `--no-interaction` before opening any startup file keeps agents out of the flow and aligns with `docs/security.md`.
- **`.env` / `.env.*` / `.envrc` refusal before and after symlink resolution (Acceptance 2):** Prevents accidental project-file ingestion through symlinks.
- **Names-only tombstone comments instead of a backup or state file (Decision 3, Acceptance 12, 16):** Avoids creating a second plaintext secret store and avoids drift between a state file and edited startup files.
- **Value validation alignment (Acceptance 4, 13):** `ValidateValue` in [validate.go](../../../internal/store/validate.go#L23-L35) restricts values to non-empty single-line printable ASCII (`0x20`–`0x7E`), matching `Store.GetLocked`'s single trailing-newline trim and `entry.ShellQuote` on `--undo`.
- **Backup staleness warning (Acceptance 17):** Matches existing `backupCoverageStale` behaviour in [freshness.go](../../../internal/cli/freshness.go#L17-L46).

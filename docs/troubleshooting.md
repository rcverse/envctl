# Troubleshooting

Start with names-only diagnostics:

```sh
envctl doctor
envctl list
envctl --version
```

Doctor never repairs state, adopts an orphan's value or deletes anything. Read each finding and its
manual remedy before acting. Keep output names-only when sharing a diagnostic.

## Keychain and index findings

- **Indexed but missing from Keychain:** re-enter with `envctl set API_TOKEN` to replace the value,
  or restore from a reviewed archive. Removing the index entry alone does not recover the value.
- **Keychain item missing from the index:** re-enter with `envctl set API_TOKEN` to verify and index
  it, or explicitly remove that name with `envctl remove API_TOKEN --yes` if you intend deletion.
- **Malformed names index:** restore or rebuild it manually. Doctor cannot infer missing names or
  policies, and backup coverage cannot be checked while the index is unreadable.
- **Keychain inaccessible:** unlock the login Keychain and check access to the selected service.
  `ENVCTL_SERVICE` changes that service; do not point experiments at live credentials.
- **`index lock unavailable`:** another envctl mutation or attended restore holds the lock. Let it
  finish or cancel its confirmation, then retry. No secret value is stored in the lock.

## Entry and identification problems

- **No fresh terminal opens:** check Ghostty or Terminal.app and `ENVCTL_TERMINAL=auto|ghostty|terminal`.
  The command waits for the fresh terminal; do not create a separate polling workflow.
- **Entry was cancelled, mismatched or timed out:** no verified storage receipt was produced. Run
  `envctl set API_TOKEN` or `envctl ask API_TOKEN` again only when you want another attempt.
- **`peek` refuses a short value:** values shorter than 12 characters show no fragment. Envctl has
  no full-value display mode.
- **The window closed without a caller receipt:** acknowledgement did not complete. Cancellation,
  timeout and launch failure are not successful identification.

## Export and child delivery

- **A hidden name is missing:** this is deliberate. Hidden credentials never enter export or default
  `run` delivery. Use `envctl run --only API_TOKEN -- ./my-command` only when that exact credential
  is needed; hidden names cannot be exported.
- **An unknown or Keychain-missing selection was skipped:** inspect the names-only warning with
  `envctl list` and `envctl doctor`. A system read failure stops before export output or child launch.
- **A child did not receive an inherited variable:** envctl does not scrub the parent environment;
  investigate the parent shell separately. Never print the credential-bearing environment to debug it.
- **A shell does not have export-visible values:** add `eval "$(envctl export)"` to `~/.zshrc` only
  if you accept that programs and agents in that shell can read them.

## Backup, restore and load

- **Backup warns about stale coverage:** the current names or delivery policies differ from the
  stamp. Review `envctl backup`; remember that coverage values are not checked, so rotation alone is
  not detected.
- **Restore stops at conflicts:** review the complete dry-run plan, then choose named `--overwrite`
  or `--keep` selections. Restore never deletes entries absent from the archive.
- **A restore reports failed items:** it did not fully succeed. Review the per-item report, correct
  the cause and run a fresh dry run before retrying.
- **Load rejects an archive or identity:** corrupt input, a wrong identity or invalid records produce
  empty stdout. Hidden records are never printed. Linux loading is read-only and has no write-back.
- **A passphrase prompt fails:** cancellation, mismatch, empty entry and timeout do not create or
  replace an archive and do not change state. Passphrases never belong in command arguments, chat or
  logs.

## Installation and operator skill

- **Doctor reports a missing or mismatched binary:** check `envctl --version`, your selected PATH
  directory and the source-install steps in [the README](../README.md).
- **The shell hook is missing:** add the documented export hook only if you want its value boundary.
- **Skill installation says a target changed:** run `envctl skill --dry-run` again. Foreign content
  needs explicit `--force` after review; an earlier create, current or replacement decision does not
  authorise replacement.
- **Installation or rollback fails:** read the named target and recovery paths. A failed rollback
  retains the prior target in private staging; a cleanup failure is not a successful installation.

## Exit codes

- **0:** success, or a completed dry run / healthy doctor result without failures.
- **1:** usage, validation, cancellation, timeout, replacement refusal, unresolved restore conflict
  or a doctor health failure.
- **2:** system, Keychain, installation or unexpected I/O failure.
- **3:** reserved for human action; current blocking entry does not emit it.

After `run` launches a child, its exit status replaces this table; a signal returns 128 plus the
signal number. Never treat a non-zero status as a successful mutation or installation.

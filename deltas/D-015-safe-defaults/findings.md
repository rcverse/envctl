# 0.8.0: findings before a brief is written (26 December 2026)

Proposals and test results. The owner has approved none of the scope here. No delta is open.

Direction proposed to the owner: envctl is the one place for your own keys on a Mac, which you can take to your next
Mac. 0.8.0 makes it safe to rely on; 0.9.0 adds a home screen. Project settings stay with the project.

## Proposed for 0.8.0

1. **Hide keys in `run` output that goes to an agent.** Tested in a small separate program with a made-up value.
   - Works for printed lines, output sent one character at a time, and error output; the exit code is kept.
   - Normal and error lines change order (30 of 30 runs) unless both use one pipe when they go to one place (0 of 30).
   - A program left running, such as a dev server, is the hard case. Waiting for it blocks the agent until it ends.
     Not waiting stopped it: it never finished, and its output was lost. A small helper that stays with the pipe might solve
     both; untested.
   - A one-character value turned "port 8101" into nonsense, so very short values need a minimum length.
   - base64 of the value is not caught. 60 MB of output took 1.95 s without hiding and 2.10 s with it, one run each.
2. **Start new keys on Command**, in the entry window (`internal/entry/scripts.go`, `scope=shell`) and explain the choice
   in `migrate` (`internal/cli/migrate.go`, `policy: store.Export`). A silent switch in `migrate` could stop tools working.
3. **Let people paste a key.** Any other character at the scope step ends the entry. Asking once and showing the length
   changes the double-entry promise in `docs/product.md`.
4. **Work in Claude Code's sandbox.** Tested with its sandbox component (`@anthropic-ai/sandbox-runtime` 0.0.84):
   `list` works; `run` fails with "cannot secure the state directory". It passes once the state folder may be written, so
   reads must neither change the folder's mode nor open the lock for writing. Untested: reading a real key there, and Claude
   Code itself.
5. **Know when a backup is out of date after a value is replaced.** The backup record covers names and scopes only
   (`archiveCoverageFingerprint` in `internal/cli/backup.go`), so a replaced value still looks backed up.
6. **Give a key another name for one command**, `--only API_KEY=SHOP_API_KEY`. Parked in `docs/deferrals.md` until the clash
   is felt; proposed because two projects can want one name.
7. **Guides:** use with Claude Code's credential masking; and since macOS 26.4 a copied login Keychain needs a protected
   system file as well as the password (Apple TN3137), so `envctl backup` is the way to move keys.

## Home screen mock-up

`python3 .harness/staging/home-screen/home-prototype.py`: ←→ changes the design, Tab changes the situation, Esc leaves.
Made-up keys; nothing is saved. Known fault: long lines break mid-word in a narrow window.
A lists the keys to act on; B asks what you would like to do; C prints a short page and stops.

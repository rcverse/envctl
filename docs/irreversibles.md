# Irreversibles — actions that wait for the user's go-ahead
<!-- universal defaults + this repo's own entries ·
     the installed guard is generated from this file; keep them in step ·
     PreToolUse can only allow or deny before Kimi permissions, so the guard carries only
     always-prohibited behaviour; the agent and Kimi permissions carry the ask-first rules -->

- **Deleting files** — trash over `rm`, always; bulk or recursive deletion asks first.
  *(Recoverable beats gone.)*
- **`git push`** — ask first; force-push **never** without an explicit user ask naming it.
- **Rewriting pushed history** (rebase, amend, reset on a shared branch) — **never** silently.
- **Discarding uncommitted work** (`reset --hard`, `clean -f`, checkout-over) — ask first.
- **Secrets** (`.env`, keys, credentials) — **never** commit or print; edits ask first.
- **Destructive data ops** (dropping tables, destructive migrations, touching prod data) —
  ask first.
- **Outward actions** (deploy, publish to a registry/store, sending to real users — email,
  webhook, message) — ask first. *(Published can be cached even if deleted.)*
- **Writes outside the repo boundary** — ask first, unless a brief the owner approved themselves names
  the write and how it is undone. *(The working tree is the sandbox; beyond it nothing is scoped.)*
- **Development credentials** — use synthetic credentials and isolated test state. Real Keychain
  credentials, existing envctl state and live secret configuration require explicit approval.
- **Reference repositories** — outside repositories that supplied earlier implementations or
  research remain read-only references. Their names and locations stay in the private development
  archive.
- **Publication and cutover** — public release, zsh repository rename/archive and replacement of
  the zsh product each require explicit approval.

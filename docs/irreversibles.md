# Irreversibles — actions that wait for the user's go-ahead
<!-- universal defaults + this repo's own entries -->

- **Deleting files** — what you made in this work goes to the trash without asking, folders included. Any
  other bulk or recursive deletion asks first. *(Recoverable beats gone.)*
- **`git push`** — ask first; force-push **never** without an explicit user ask naming it.
- **Rewriting pushed history** (rebase, amend, reset on a shared branch) — **never** silently.
- **Discarding uncommitted work** (`reset --hard`, `clean -f`, checkout-over) — ask first.
- **Secrets** (`.env`, keys, credentials) — **never** commit or print; edits ask first.
- **Destructive data ops** (dropping tables, destructive migrations, touching prod data) —
  ask first.
- **Outward actions** (deploy, publish to a registry/store, sending to real users — email,
  webhook, message) — ask first. *(Published can be cached even if deleted.)*
- **Spending money** (a call to a paid API, a billed service) — ask first. The default reviewer in
  `AGENTS.md` is already cleared.
- **Writes outside the repo boundary** — ask first, unless a brief the owner approved themselves names
  the write and how it is undone. *(The working tree is the sandbox; beyond it nothing is scoped.)*
- **Development credentials** — use synthetic credentials and isolated test state. Real Keychain
  credentials, existing envctl state and live secret configuration require explicit approval.
- **Reference repositories** — outside repositories that supplied earlier implementations or
  research remain read-only references. Their names and locations stay in the private development
  archive.
- **Publication** — every public release requires explicit approval.

## The guard

The guard in `.claude/settings.json` refuses a few commands outright: a forced push, deleting the GitHub
repository, opening `.env`, and this repo's own, printing the environment, because the owner's shell holds live
keys. A command belongs there only if the owner would never say yes to it in ordinary work here; when they do
want one, give them the command to run themselves. Every other entry above is kept by asking in chat.

The guard has no rule that asks, because a permission prompt holds the whole run until the owner answers it.
Each `Bash` refusal has one `*` at most: with two, Claude Code reads on into the rest of the line, and
`Bash(git push * -f*)` also refuses `git push origin main; rm -f notes.txt`. It matches the text of a command,
so another spelling can pass: the list is the rule.

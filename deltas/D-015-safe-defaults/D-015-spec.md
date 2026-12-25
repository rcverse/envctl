# D-015 — safe defaults: envctl you can rely on without knowing its limits
D-015-safe-defaults · depth: normal · 2026-12-26 · source: the owner's ask, from a review of envctl beside other tools

The owner wants envctl to be the one place for their own keys on a Mac, to use, back up and take to the next Mac. Today
its defaults give a key to more programs than most people need, an agent can see a key that a program prints, and a
backup can look current when it holds an old value. Test results are in [findings.md](findings.md). This is the work for
0.8.0.

The owner approved this brief on 2026-12-26.

## The brief

**What you will get**
- When a program started with `envctl run` prints a key, your agent sees `[OPENAI_API_KEY masked]` in its place, and one line
  that says which key was masked.
- A key you save starts on Command: only a program you name it for gets it. Shell is one arrow key away.
- You paste a key once. The window shows how many characters arrived, and you press Enter to save or start again. A paste
  that comes too early is ignored and the entry goes on.
- `envctl run` and `envctl list` work inside the sandbox that Claude Code uses.
- After you replace a key's value, envctl says that your last backup is out of date.
- Two projects can use the same variable name with different keys: `envctl run --only API_KEY=SHOP_API_KEY -- COMMAND`.
- The guides explain how to move to another Mac now that a copied Keychain no longer opens there, and how to use envctl with
  Claude Code's own credential masking.

**What it will not do**
- Change any key you have saved, its scope, or your backups. Older backups still restore.
- Change what you see when you run a program yourself in a terminal: colours, progress bars and prompts stay.
- Stop or delay a program you leave running, such as a dev server.
- Stop a program from sending a key somewhere, or mask a key that it changes first, for example to base64. Keys under 8 characters
  are not masked, because ordinary text would be damaged. The security guide says so.
- Read or import `.env` files, add the home screen, or change the first help page. Those come later.
- Publish anything. 0.8.0 is released separately, after you accept this work.

**How you will be shown that it works**
- For each promise above: the same steps with 0.7.0 and with the new version, side by side, using made-up keys.
- Every command you run in a terminal, and every message scripts read, compared with 0.7.0. Only the changes named here may
  differ.
- The new entry window, for you to try and judge.
- A second check by a security reviewer: can a key reach anywhere it could not in 0.7.0?

**Your calls**
1. May you type or paste a key once, where envctl now asks twice? I recommend yes. Pasting the same thing twice proves
   nothing, and the character count catches a cut-off paste. The cost: a typing mistake in a hand-typed password shows only
   when you use it, or with `envctl peek`.
   **Ruled:** as recommended ("approve all").
2. Should `migrate` also start each key on Command? I recommend no: keep Shell there, and say on the screen that an agent in your
   terminal can read a Shell key. Those keys load in every terminal today, and changing that silently could stop your tools.
   **Ruled:** as recommended.
3. May there be a way to turn masking off for one command, `--raw-output`? I recommend yes. Some commands write a key into a
   file on purpose, and masking would break that file. The cost: an agent could use it too, though it can already read a
   key it is allowed to use.
   **Ruled:** as recommended.
4. May the work run overnight without you, up to your acceptance? I recommend yes. It stays on its own branch on this Mac: nothing
   is merged, pushed or published. Anything that needs you waits, and the rest goes on. The second check goes to a fresh Opus
   reviewer, because Codex has reached its usage limit.
   **Ruled:** as recommended.

## The working contract

### Acceptance
1. `run` with stdout or stderr not a terminal replaces each full value it supplies, and each indexed key's value already in the
   inherited environment, with `[NAME masked]`, on that stream only. This holds for output split at any byte, and on both streams.
   A stream that is a terminal is passed through untouched.
2. After masking, one names-only stderr line says which keys were masked. With nothing masked, stdout and stderr are byte-identical
   to 0.7.0.
3. Exit codes, signals, stdin and the relative order of lines are as in 0.7.0 when both streams share one destination.
4. `run` returns when its program ends. A process that program leaves behind keeps running, and its later output still arrives,
   masked.
5. Values under 8 bytes are not masked. Where one value contains another, the longer is replaced first.
6. `--raw-output` before `--` restores 0.7.0's output handling for that command. Help, the usage guide and the security guide
   describe it; the operator skill tells agents not to add it without the user's request.
7. First entry starts on Command in the window. `--scope`, `--hide`, replacement of a saved key and every existing index entry behave
   as in 0.7.0.
8. At the scope step, unsupported keys and pasted text are discarded, a line break inside a paste chooses nothing, and the window
   says to choose first and then paste. Nothing pasted is shown.
9. The value is entered once. The window shows the character count, then Enter saves and one other key starts again. Cancel,
   time limit, empty and unsupported input keep their 0.7.0 outcomes.
10. `migrate` keeps Shell preselected and says who can read a Shell key.
11. Reads (`list`, `run`, `export`, `doctor`, `manifest`) succeed when envctl's folder is readable and not writable, and create
    nothing. `run` and `export` still close a folder that others can open, and refuse one that others can write and envctl cannot close. A read still waits for a write in progress. Writes still secure the folder's mode.
12. Replacing a value through `set`, `ask` or `restore` makes the backup out of date in `doctor` and in the warning after a change,
    until a backup covers that key. A record written by 0.7.0 is still read. The record holds names, scopes and times, and no value
    or digest of a value. A record that is wrong, because of a kill, a failure or another Mac's clock, makes a backup look older, never newer.
13. `run --only A=B` supplies saved key B as variable A, mixed freely with plain names. Two sources for one variable is a usage error
    before any Keychain read. Warnings and masks use the saved name. `export` and `backup --only` do not accept the form.
14. README, guides, website, its pictures and the operator skill match the new behaviour.

### Decisions
1. Masking is decided per stream by whether it is a terminal, because people keep a live terminal and an agent's command tool uses pipes
   unless it asks for a terminal. The skill tells agents not to ask.
2. A program left running needs a reader for its output after `run` returns. Values reach that reader only through an inherited
   pipe, never arguments, environment or disk. If no sound design is found, this is an escalation: the brief promises it.
3. The backup record notes that a named key changed since the backup, and no digest of a value: a digest would let someone test guesses.
4. Reads open an existing lock without write access and treat a missing lock as no writer. Writes keep creating it.
5. Command is the default only where a person chooses in the window. Import paths keep their recorded scopes.
6. The program writes into a socket pair with room for 8 MB, because a pipe takes 64 KB and Node drops the rest when a program calls
   `process.exit()`. Claude Code collects output in a file, where nothing was lost before.
7. In the scope menu Command stands below Shell and the arrows stop at the ends, so that directions from the 0.7.0 skill still end on Command.
8. Plain output keeps its older words ("credential", "archive"); only the lines named here are added.

### Touched seams
- `run` delivery; the entry window; the store's lock and folder checks; the backup record, `doctor` and the change warning; migrate's
  screen; help; the operator skill; README, usage, security, recovery, agent-setup and troubleshooting guides; the website and pictures.
- Truth files: `docs/product.md` (double entry, scope at first entry, `run` output, what the backup record tracks), `docs/design.md` (entry
  window), `docs/deferrals.md`, `docs/decisions/`. No other delta is active.

### Deferrals
- Home screen, first help page and "did you mean" — the next delta.
- One-time `.env` import, and a search for leftover copies — after the home screen.
- Masking encoded forms such as base64 — when a real leak shows one, or the security review asks for it.
- Asking before each use of chosen keys — when someone who uses envctl asks.
Ledger: settled — read-only lock path for reads · one saved key under another name. Postponed — "credential" and "archive" in plain
output, because only new lines are added; early keys in the entry window, unless its start changes. None other due.

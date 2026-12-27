# D-018 — calmer screens: a blank line means a new section, and `set` asks where you are
D-018-calmer-screens · depth: normal · 2026-12-27 · source: the owner's look at `migrate` while trying D-017

The owner approved this brief on 2026-12-27.

The owner's words: "blank lines shall signal section break?" and "why in cli, the entry shall be in a new window?" On `migrate`, 12 blank lines stand between and
inside its sections, so a gap says nothing. And `set`, which people type themselves, sends them to a second window, where the key can go into the wrong one.

## The brief

**What you will get**
- On every screen, a blank line means that a new section starts. A question, your answer and its result stand together. `migrate` goes from 12 blank lines to 5.
- `envctl set NAME` in your own terminal asks for the key right there, with the same steps as the window: who gets it, the key as dots, the number of
  characters, then save. The same happens when you choose that step on the home page.
- Your key never shows there, and nothing of it reaches your shell, however the command ends. Your terminal's settings come back as they were.
- Commands that you pasted together with `set` still run afterwards, unless you cancel. None of them is taken for the key, unless they arrive after `set` has
  begun to ask, as on a slow connection. Then nothing is saved until you press Enter.

**What it will not do**
- Change `ask` and `peek`. They keep the new window, because an agent may own the terminal they start in. If you want the window yourself, use `ask`.
- Change what scripts and agents read. `set` with `--no-tui`, in a pipe or without a terminal opens the window and prints what it prints today.
- Change what is saved, the five-minute limit, exit codes, or how backup passphrases are typed. One exit code differs: a cancel of `set` in your own terminal gives
  130, as Ctrl-C does for any command, so that your shell stops the rest of a pasted list.
- Import `.env` files, or publish anything.

**How you will be shown that it works**
- Every command's screen before and after, side by side, at a wide and a narrow width.
- `set` in place in a made-up terminal, for each way it can end: saved, started again, cancelled, time ran out, stopped by a signal, a long paste, and a paste at the wrong
  step. For each one: what is on the screen, what the shell gets, and the terminal's settings.
- The plain output of every command compared with the version before.
- A second check by a security reviewer: can a key typed at `set` show, stay, or reach the shell or a file?
- One try by you with made-up keys.

**Your calls**
1. May `set` take a key outside the new window? Today a key is only ever typed there. I recommend yes for `set` alone, because you started it yourself and
   the wrong window goes away. The cost: envctl cannot tell your terminal from one that an agent controls. An agent that runs `set` in such a terminal gets
   the question there, and a key you typed into it would pass through the agent's hands. The skill tells agents to use `ask`, which always opens the window.
   If you say no, only the spacing is built.
   **Ruled:** yes, for `set` alone.
2. One gap that starts no section: the one under the list in `migrate`, above the lines that explain Shell and Command. I recommend that it stays, because without it
   those lines look like more keys. If you say no, the rule has no exception.
   **Ruled:** yes, it stays.

## The working contract

### Acceptance
1. On a page, a blank line stands only above a heading, above a task that the user chose on the home page, before a program's own output, and above the
   `migrate` list's explanation (call 2). The layout checks hold every command's screens to it at 80 and 44 columns, the entry and peek windows included.
2. With structure on and both stdin and stdout terminals, `set` asks in place, from the shell and from the home page. In every other case it opens the window, and its
   plain output, JSON, exit codes and `--no-interaction` refusal are as before.
3. The steps, words, limits and refusals in place are those of the window: Command selected first, a paste at the menu dropped with the same warning, one dot for each
   character, the count, Enter or R. A given scope or a replacement goes straight to the value. One title, and one outcome line at the end.
4. Typing is hidden from before the first question until the receipt or refusal. What waited in the terminal before envctl started goes back to it in order after a save, and
   is dropped at a cancel. It is never read as the key or as an answer; what arrives after the first question is read as typed. The rest of a paste is dropped at every end.
5. The settings after `set` equal those before it on success, cancel, refusal, timeout, SIGINT, SIGTERM, SIGHUP and SIGQUIT. After a signal the caller sees that signal's
   status, and after a cancel in place that of SIGINT, so that zsh drops the lines it holds itself. Ctrl-Z pauses with the settings given back, or does nothing; it never leaves the terminal with typing hidden.
6. The value reaches no argument, environment variable, file or log, and no output.
7. `ask` and `peek` are unchanged apart from the spacing, the first window's rules included.
8. Help, guides, README, website and pictures say where `set` asks. The skill still sends agents to `ask`.

### Decisions
1. The page alone decides blank lines, and a command can ask for none inside a section, so that a new command follows the rule by using the page.
2. `set` asks in place only where the attended page is on, because the plain surface is a promise to scripts and agents.
3. No flag and no setting choose between the two places: `ask` is the window. Due again if someone needs `set` with one.
4. One source for the entry's steps and words, whichever place asks, so that the two cannot drift.

### Touched seams
- The page and its layout checks; every command's calls for a gap; the entry flow and its script; the first window's rules, shared for the time before and after; the home
  page's step; help; their tests.
- `docs/design.md` (grammar, the user's own terminal), `docs/product.md`, `docs/security.md`, usage, troubleshooting, README, website and its pictures, the skill,
  `docs/deferrals.md`. A decision entry for call 1. No other delta is active.

### Deferrals
- One-time `.env` import, and a search for leftover copies — the first delta after this one.
Ledger: postponed — early keys in the entry window, Ctrl-C right after a window is asked for, and the shared scaffold of the two window flows (the
launch does not change here) · typing just before and after the first window hides it (`ask` and `peek` keep it). None other due.

### Preview
`.harness/staging/D-018/preview/scripts/play --window`: both changes in a throwaway copy, without the handling of signals and of commands that waited.
It runs the entry window's own script in the user's terminal, with the title and the last line left to the page, which showed that one source can serve both places
(Decision 4). `git diff` there shows how. Its known gaps: the home page keeps its old blank lines, and a cancel at the value leaves one blank line before its outcome.
The owner saw the spacing of `migrate` as text and approved the brief; whether they ran the preview is not recorded.

# D-016 — home screen: envctl alone shows what needs attention and what to do next
D-016-home-screen · depth: normal · 2026-12-26 · source: the owner's ask, and two ledger items

The owner wants `envctl` alone to show what needs attention and what to do next, and the pale colours on a white background
repaired. Today `envctl` alone prints about 70 lines of help, which tells someone who rarely uses a terminal neither thing. On
white, the title, details and marks have a contrast between 1.1 and 2.7 to 1; 4.5 is the usual minimum for text.

The owner approved this brief on 2026-12-26.

## The brief

**What you will get**
- `envctl` alone shows how many keys you have, what needs your attention, and the next steps, with the most urgent first. When
  all is well, it says so and gives the date of your last backup.
- On a Mac with no keys, it says what a key is and offers three ways to start: save one, move them from `~/.zshrc`, or bring them
  from a backup.
- You choose a next step with the arrow keys and Enter, and envctl does it. The command stands beside each step, so you can also type it.
  Q gives your prompt back and leaves the page on the screen.
- A mistyped command gets a suggestion: `envctl lst` answers "Did you mean envctl list?". envctl never runs its guess.
- The first help page is about half as long, grouped by what you want to do, in everyday words. Options, settings and exit codes
  move to `envctl help all`.
- On a white background, every colour is dark enough to read: at least 4.5 to 1. This holds for the window where you type a
  key too.
- When you send only errors to a file, the file has no colour codes in it.

**What it will not do**
- Change your colours on a dark background, or in Ghostty, where envctl uses your theme's own colours.
- Change, save or remove anything by itself. Each step runs the command you know, with the same questions.
- Show any part of a key, or look for keys in your startup files or projects.
- Open a menu for a script, or for an agent whose output goes through a pipe. They get the short help page in place of the long one.
- Change what any other command does or prints, apart from the mistyped command and the colours above. The help page of each
  command keeps its older words, such as "credential".
- Add themes or colour settings, a screen that stays open, or `.env` import.
- Publish anything. The release is separate, after you accept this work.

**How you will be shown that it works**
- `envctl` alone in 0.8.0 and in the new version, side by side, for each situation: no keys, all well, an old backup, several problems,
  many keys.
- The real thing in a window with made-up keys, for you to use and judge. You try it first as someone who does not know envctl, with one
  task and no directions: make a new backup.
- Pictures of Terminal.app with a white background, before and after, with the entry window among them.
- Every other command's output compared with 0.8.0. Only the changes named here may differ.
- A second check by a security reviewer: can the new colour check show, cut or keep any part of a key you type?

**Your calls**
1. Which screen should `envctl` alone show? The preview has three: (1) a page that prints and stops, (2) the same page with a menu, (3) a
   list of your keys to act on. I recommend 2. It shows what needs attention first, and someone who does not know the commands can
   still act. The cost: it waits for a key press, so an agent that runs `envctl` in a terminal of its own waits too, until it presses Q
   or five minutes pass. 1 has no such wait, but the user must type each command. 3 is the most to build, and it puts the list before
   the problem.
   **Ruled:** 2, the page with a menu.
2. Do the darker colours look right on white? Press W in the preview to compare. I recommend them: the same colour families,
   darker. The other way is one set of colours for every background, which would lose your pale colours on dark.
   **Ruled:** the darker colours, as shown in the preview ("lgtm").
3. During the build, may I open Terminal.app and switch your Mac to Light mode for about a minute, then switch it back? I recommend yes.
   An older report says that Terminal.app gives a wrong answer about its background in just this case, and only a real try settles it.
   Without it, you would do that check yourself at acceptance.
   **Ruled:** yes.
4. Can someone who rarely uses a terminal try the preview before I build? I recommend yes, if someone is at hand: ask them to "make a new
   backup" and say nothing more. The screen is meant for them, and a change is cheapest now. If nobody is, the build goes on and they
   can try the real one at acceptance.
   **Ruled:** "i will pretend i do not know". The owner stands in for that person, on the real screen at acceptance.

## The working contract

### Acceptance
1. With stdin and stdout terminals and structure on, bare `envctl` prints one page: title, key count, attention, then Next. Exit code 0,
   problems or not. A setting that envctl cannot use, such as a wrong `ENVCTL_SERVICE`, is an error, as for every command.
2. Attention comes from doctor's own checks, one sentence each, failures before warnings: list and Keychain disagree, damaged list,
   Keychain closed, envctl on PATH missing or another version, Shell keys that no terminal loads, backup missing, out of date or unreadable. Beyond
   three, one line gives the number left and names `envctl doctor`. A check that cannot run is said to have not run, never passed.
3. With no attention, the page says so, gives the date of the last backup on record, and says that envctl cannot see whether the file is still there. With
   no keys, no backup is asked for.
4. Next lists the repair for each attention line in the same order, then the everyday steps, without repeating a command. What cannot work yet is not
   offered: a backup while a key is missing, which its line says, a missing key for a program, or saving while the list or the Keychain does not open.
5. The menu takes ↑↓, Enter, and Q, Escape or Ctrl-C to leave; it closes after five minutes. On leaving, the page stays and the terminal is as
   before, a signal included. Names and commands stand whole at every width. A step that needs a name or a file asks for it first, checks it as the
   command does, and lets the user go back. A paste at the menu chooses nothing and is dropped. What is pasted as a name shows only when it is plainly one. A file is taken as typed, then as a shell
   would read it; one that opens with an identity gets the command to copy. "Use a key" shows a finished `run` command and runs nothing.
6. A chosen step runs the existing command, with its prompts, result and exit code, on the same page.
7. No menu, and the page alone, with `--no-interaction`, or with structure forced where stdin or stdout is no terminal.
8. Without structure, bare `envctl`, `envctl help` and `envctl --help` print the first help page as plain text. `envctl help all` prints
   the rest, `envctl help COMMAND` that command's help, and another word after `help` is an unknown command. Every command is on the first page; nothing the old page said is lost.
9. An unknown command close to a real one names it, on a screen and in plain output, with exit code 1. With none close, the message is as in 0.8.0.
10. With 256 colours and a light background, every role reaches 4.5:1 on white, in pages, menus, and the entry and peek windows. On a dark
    background the bytes are as in 0.8.0. Basic colours and `NO_COLOR` are as in 0.8.0. Ghostty has
    its theme's colours because it calls itself `xterm-ghostty`; with `TERM` set to a 256-colour name it is treated as any other terminal.
11. Asking the terminal for its background happens only when a page with 256 colours is about to be drawn, never for `export` into `eval`, pipes, agents
    or a background job. The answer never shows, and does not reach the shell or a started program when it comes within a second,
    and within 0.1 seconds of the terminal's answer about its kind. What was typed ahead
    stays. What is typed during the question goes back unseen, in its order and with its arrows; more than 1,000 characters are dropped whole.
    From before the question until a passphrase prompt or the home menu, typing stays hidden. Where the
    system refuses to take keys back, as some Linux systems and sandboxes do, the terminal is not asked and gets the basic colours.
12. In the entry window the question is asked with typing hidden, before the menu and the value prompt. The value prompt takes a key that came early
    whole; the menu drops it whole and says so. A late or odd answer never becomes part of a value: it is dropped, or the entry ends with nothing saved.
13. While the page is on a terminal, an error written to a file carries no colour codes. `--tui` with both streams in files keeps its codes, as in 0.8.0.
14. Every screen passes the layout checks at 80 and 44 columns, and the menu fits a window of 24 lines.
15. README, guides, website and the operator skill match. The skill sends agents to `list` and `doctor`, not to bare `envctl`.

### Decisions
1. The page reads doctor's findings instead of having checks of its own, so the two can never disagree.
2. The background comes from the terminal's answer (OSC 11), because no setting reports it for every terminal. A terminal that does not answer
   within a second gets the basic colours, which its own theme sets.
3. The light set, on white: title 94 (5.7), emblems and choices 25 (6.5), details 241 (6.1), success 28 (4.7), warning 130 (4.7),
   failure 124 (7.4). They keep the hues of the dark set.
4. The terminal's answer is the only source. Terminal.app 489.11 answers rightly in its default profile, white in Light and dark in Dark, usually in
   under 5 ms. A report from 2021 of a wrong answer there no longer holds.
5. The page never looks into startup files for keys: that would run migrate's whole reading at each start.
6. Suggestions compare command names only and are never run, because a guess could be `remove`.

### Touched seams
- Root command and help; doctor's findings; the menu reader shared with `migrate`; the page's palette and terminal detection; the entry and
  peek window scripts; unknown-command errors; the operator skill; README, usage, troubleshooting, agent-setup and for-agents guides; the
  website where it shows help.
- Truth files: `docs/product.md` (current implementation), `docs/design.md` (colour, the home page, the menu), `docs/deferrals.md`.
  No other delta is active.

### Deferrals
- A management screen that stays open (the ledger's standing TUI browser) — if the home screen leaves the owner wanting one.
- Theme settings — when someone cannot read either colour set.
- "Credential" and "archive" in each command's help and messages — the next approved change to those texts.
- Early keys in the entry window, in the milliseconds before its script starts — the next change to how the window is launched.
- One-time `.env` import — after this delta.
Ledger: settled — home screen · pale colours on white · palette that reads poorly · colour codes in a file. Postponed — standing TUI browser ·
older words outside the first help page · early keys, because the question comes after typing is hidden. None other due.

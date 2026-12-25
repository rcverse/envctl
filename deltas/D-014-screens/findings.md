# D-014 — what every attended screen does today

Captured on 2026-12-25 from envctl 0.6.0, built with the acceptance tag and run in a real terminal emulator, 80
columns wide. Home folder, state folder and keys were made up, and a stand-in replaced the macOS `security` tool, so
nothing could reach a real Keychain. 217 captures cover each command's main path, its question, a no, a cancel, a
time-out, a partial failure and its errors, both fresh windows, help, 44-column windows, no colour, basic colour,
`TERM=dumb` and `CI`. The counts below come from the 161 captures left after setting aside the narrow and
colour variants and the pictures taken halfway through a screen. They count captures, not distinct faults.

| What was counted | Captures | Where |
|---|---|---|
| A part starts with no blank line above it | 43 | restore 17, backup 6, skill 6, remove 5, load 4, fresh windows 4, run 1 |
| More than one title in one run | 36 | restore 13, backup 7, remove 6, skill 6, load 3, run 1 |
| A question or prompt at the far left, text above it indented | 36 | restore 14, remove 7, backup 6, skill 5, load 4 |
| A long line breaks inside a word or falls back to the far left | 30 | help 7, migrate 7, restore 4, load 3, backup 2, doctor 2, set 2, others 1 each |
| A line already on the screen is printed again | 27 | restore 18, skill 5, help 4 |
| The user's own no or cancel is headed "Command failed" | 13 | restore 5, set 2, others 1 each |
| A heading with nothing under it | 3 | restore 3 |
| A title printed on the question's own line | 1 | remove, after its time limit |

## Screen by screen

| Screen | Titles, edges, spacing and headings | Repeats and wording | From step to step | Causes |
|---|---|---|---|---|
| `list` | One title, one edge, groups under Shell and Command. Empty list gives the next command. | Nothing repeated. | One step. | none |
| `doctor` | One title, outcome first, then groups. | "shell-export settings" where the rest says scope. | One step. | 2, 4 |
| `migrate` | One title. Questions line up with the text. Chooser rows start two columns further left than the entry window's menu. | Scope follows the name without a column. | Each step adds to the page. With no keys to move it still opens a chooser that has no rows. After `--undo`, "Nothing was copied" describes the other direction. `--undo` with nothing to do says "0 keys can go back". | 3 |
| `set`, `ask`, `peek` (caller) | One title, a Result heading over one line. | "Credential stored" and "Stored NAME" say the same. | Nothing at all is printed while the fresh window is open, up to five minutes. | 3 |
| Entry window | One title, one edge. A cancel, time-out or bad character after the value has no blank line above Result. | Value and Confirm sit under two headings and do not line up. | Order is right. | 2 |
| Peek window | One title. After it clears itself, only a Result heading is left. | A warning sign is used as a section emblem. | At the time limit the window can show a shell error, because the caller has removed the shared folder. | 1, 3 |
| `scope`, `hide`, `unhide` | One title, a Result heading over one line. | Two titles for one job. "Hidden from shell export" for Command. | One step. | 4 |
| `remove` | Second title after the answer. Question at the far left. | "index" in the question, "credential list" in the result. A name that was never saved is reported as removed, as its help says. | After the time limit the error's title lands on the question's line. Ctrl-C at the question ends with no message. | 1, 2, 4 |
| `skill` | Second title after the answer, or straight after the plan with `--yes`. Question at the far left. | Whole target list again after a yes. "Requires --force" when it was given. "Would" in a plan that is about to run. | A partial failure shows a result, then an error page. | 1, 2, 3, 4 |
| `backup` | With a passphrase, prompts at the far left and no blank line before Result. Any error brings a second title. | | A failed coverage record is an error page after a successful save. | 1, 2 |
| `restore` | Two titles with a passphrase, three when it then stops. Prompts and questions at the far left. No blank line above Confirmation. "Resolved plan" has nothing under it. | A key that differs is described three times, then named again in the result. "Not on this Mac" under every key in "Will add". "Current: hidden" above an identical "Archive: hidden". Coverage failure is stated twice. | The two ways to apply ask differently: one has a heading, a question mark and Enter; the other has neither heading nor blank line, takes one key and does not show it. | 1, 2, 3, 4 |
| `load` | A second title for warnings after the exports. | | The prompts used in `eval "$(envctl load …)"` are plain output and stay. | 1, 2 |
| `run`, `export` | One title over warnings. | | No blank line between a warning and the program's own output. | 2 |
| `manifest` | One title, a Result heading over one line. | | One step. | none |
| Errors | "/ ERROR", "Command failed", a Result heading and ✗: four signs for one fact. | Sentences are the plain output's, in lower case, with its words ("names index"). | An error after any other part is a new page. | 1, 4 |
| Help | A title, a heading and the text's own first line all stand above the usage. | The body is the plain text. | One step. | 1 |

## The causes

1. **Each step draws its own page.** Seventeen places in 13 files print the title, and none can tell that the run
   already has one.
2. **Nobody owns the space.** The renderer prints lines. Each command adds its own blank lines and indents, no code
   breaks long lines, and questions and prompts are raw text shared with the plain output, outside the renderer. The grammar's own grid adds to
   this: under one heading, its text starts at column 3, names at 2 and message text at 4.
3. **The grammar describes parts, not a conversation.** It says what a heading or a result looks like. It does not say
   what a later step may repeat, how a no looks, or what to show while a window is open.
4. **Attended screens borrow the plain output's words.** Plain text is a fixed contract for scripts, so its terms
   (index, hidden, would) reach people unchanged.

## What works and stays

`list`, `doctor` and `migrate`'s flow. The palette, the ✓ ⚠ ✗ • marks and the emblems over groups. Commands on their
own line, coloured to copy. The entry window's order and its masking. Colour, basic colour and no colour give the same
layout, and `CI`, `TERM=dumb` and pipes fall back to plain output.

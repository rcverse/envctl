# envctl — design

Humans judge three surfaces: attended-terminal flows, the freshly spawned terminal used for secret
entry and identification, and the plain printed output consumed by agents and pipes.

## The two output surfaces

- **Plain machine surface:** the byte-stable contract for piped output, explicit opt-outs and agent
  invocation. It provides names-only output, `--json` on names-only commands and stable exit codes,
  including a reserved human-action-required signal. Changes require a matching acceptance-contract
  update.
- **Rendered attended surface:** auto mode requires stdin and stdout to be terminals, with
  `TERM=dumb` and `CI` suppressing structure. `ENVCTL_TUI=auto|always|never` and `--tui`/`--no-tui`
  override detection; `NO_COLOR` suppresses only colour. Forced structure never invents an interactive
  input terminal. This surface may evolve; its shared grammar matters more than a rendering library.

## Design grammar

**One run is one page.** Commands hand the page parts, in the order the user reads them. The page owns the
title, the blank lines, the columns and the wrapping, so a new command follows these rules by using it.

- **Blank lines.** One stands above a heading, above a task chosen on the home page, and before a program's own output, and nowhere else. So a gap always
  means that a new section starts, and a question, its answer and its result stand together. The page sets the gaps, and a command asks for one only before
  output that is not the page's. The one exception is the gap under `migrate`'s list, above the lines that explain Shell and Command: without it they
  look like more keys. Help pages have a layout of their own.

- **Title.** A small ✦ and bold light-ember `ENVCTL`, then muted `/ COMMAND`, with the bold task title under it.
  It appears once, first. A warning, an error, a cancel or a limit after it joins the page. An error before any
  page opens gets `✦ ENVCTL / ERROR` and no task title.
- **Grid.** Emblems stand at column 0; headings' text, names and marks at column 2; the text after a mark, and
  details, at column 4. A question starts where its answer starts.
- **Lines.** An unfinished line ends before anything follows.
- **Headings** stand over a list or a menu, each with a blank line above it. A single question or outcome has none. A menu's keys go beside its
  heading, or below when they do not fit.
- **Columns.** A list with more than one fact per item is set in columns three spaces apart. A last fact that
  does not fit goes under its row at column 4.
- **Wrapping.** Words wrap at the window's width and go on under their own text. Commands, paths and names stay
  whole. An unknown width counts as 80; below 40 the terminal wraps.
- **Marks**, each beside its words: ✓ ok, ⚠ warning, ✗ failure, • information; `?` needs an answer, `✎` is a
  place to type, `→` heads next steps, `◆` is Shell and `◇` is Command. ▤, ⇩ and ◈ head plans and reference,
  installation places and the peeked characters. No meaning rests on a mark or a colour alone.
- **Words.** [Words for the reader](#words-for-the-reader) holds the rule and the list of terms. An error keeps its plain message for scripts and has its own sentence on a screen. A key's
  name is never altered.
- **A plan** gives the thing, then what will happen to it, such as "stays as it is" or "will be replaced by the
  backup's value". What differs or will change is in the warning colour.
- **After a yes** a screen adds only what is new: one outcome line with its counts, and the name of anything that
  failed. A no or a cancel says what was not done, with •, because it is no failure. A limit or a mismatch is ✗.
- **Colour.** On a dark background, light ember for the title and for commands to copy, pale wasurenagusa blue for emblems and for what
  the user chooses or types, pale matcha for success, pale kinako for warnings, soft coral for failures and warm
  sumi for metadata. On a light background each keeps its hue and is dark enough for 4.5 to 1 on white. The other forms have the same layout.
  A terminal without 256 colours, or one that does not say what its background is, gets the basic colours. With basic colours, metadata keeps the
  terminal's own text colour, because a theme can set its grey almost equal to the background.

Flows validate, plan, confirm, apply and summarise, and can be run again safely. `restore` shows the full comparison
before the choices and the settled plan before the last question; with nothing to choose, it shows the plan alone.
A listed key with no Keychain value is named as that fault, apart from a key new to this Mac.

`envctl` alone is the home page: `✦ ENVCTL` with no command, the count, what needs attention with failures first, then Next. Three
alerts at most stand there, and a line counts the rest. The menu shows each step beside its command, so that the user learns it.
A chosen step goes on under the same title and names its own task. Leaving takes the keys and the marker off and leaves the page.
Before a backup the page says what the passphrase is for. Newcomers may paste a key too soon, so a paste at the menu chooses nothing, and in the
name field it shows only when it has the form of a name. Names and commands stand whole at every width, because they are there to be copied.

`migrate` has the choosing screen for many keys at once: a list with ↑↓ to go, Space to tick, S for scope
and Enter for the next step. Its keys start on Shell, because they already load in every terminal and a silent
change could stop the user's tools; the screen says that an agent can read a Shell key there. What envctl leaves
alone is listed above it, each with its place and the reason. Two yes-or-no questions follow, one for the copy and
one for the removal, where anything but `y` means no. A name appears only where it cannot be part of a value;
otherwise the line number stands alone. The result says which keys moved, which stayed and where, and gives the way
back. A suggested command ends its line, because the renderer colours to the end of it.

`scan` uses the same list and the same keys, with one question before the save. Its keys start on Command, because they never loaded by themselves.
A recommended key is ticked, and its row says in how many projects it stands and which; the keys of one project come with A, unticked. Of several values
under one name, at most one can be ticked, and at a tie none is. Above the list stand the saved keys that files still hold, the names under which
envctl keeps its own value, and the lines it cannot use. Such a line gets `envctl set` as its next step only where the name is free, because `set` replaces a saved key. A project is named by the folder that holds the file, cut short in the list and whole
above the question. The page ends with the command that
uses the key and a test without the old line, a # in front of it, because envctl cannot show the value again to someone who deleted the line too soon.
Names of folders come from other people: control characters, spaces in a row and the look of an envctl command do not pass.

envctl asks a terminal with 256 colours for its background just before the first coloured text, and reads the answer from the same place as the user's
keys. So what the user types is part of this design: keys typed ahead stay unread, keys typed meanwhile go back unseen, in order and whole or not at all, and where a
passphrase or the home menu follows, typing is hidden from before the question until then. `internal/cli/background.go` holds the question, and the
fresh windows ask it in their own scripts, where an early key goes whole to the value prompt.

The page is `internal/render/page.go`. The fresh windows run zsh scripts with the same rules, and always render
structure because they are themselves human terminals. `internal/cli/screens_test.go` holds real screens of every
command to these rules, at 80 and 44 columns, and fails for a command that has none there.

The attended list leads with the count and groups names under Shell and Command, omitting empty groups. Doctor
separates scope counts from startup-hook detection and groups findings by Keychain and envctl's list, installation
and shell setup, and backup. Delivery warnings give the name and reason on stderr so shell assignments and child
output retain their own streams, and end with a blank line when the program's own output follows. The note that names
masked keys comes last, after the program's output. Removal names the credential and both stores in the caller's
confirmation prompt. Success gets a separate receipt after reconciliation. `--no-interaction` suppresses prompts,
and supported operations can proceed with explicit `--yes`.

## Words for the reader

The reader has several API keys, works with a coding agent every day, and has never set up a secrets manager. A professional reads the same words. This holds for screens, help pages, guides,
the README, the website, and what the skill has an agent say.

- **A sentence says who does what.** It names the actor, the thing it happens to, and what the user can do next when something is wrong. "envctl could not read `~/.zshrc`. Check that your
  account can open it" passes. "Hook unreadable" and "could not be read" do not: a short sentence that leaves out the actor or the next step is opaque. Length comes second.
- **It is true in every case that shows it.** Where envctl cannot tell two causes apart, the sentence says "may" or names both.
- **envctl's own ideas are explained where a task first depends on them:** Shell, Command, the loading line, the skill, what the Keychain does here, what a backup's passphrase is for, and
  identity files. What an API key, a terminal, an environment variable or a `.env` file is, the reader knows.
- **Shell and Command have one explanation.** Shell: every program and agent in a new terminal gets the key, once `~/.zshrc` has envctl's loading line, and so does every program started with
  `envctl run` alone, without `--only`. Command: envctl gives it only to a program started with `envctl run --only NAME`. envctl is
  the actor there, because other software on the Mac can still get the key. Someone who is not sure chooses Command.
- **One story:** an agent transcribes voice memos with `OPENAI_API_KEY`, and another script uses the same saved key later. The website shows other
  personal keys beside it. A command that explains envctl says `NAME` and `COMMAND`, so that nobody copies a key's name that is not theirs.

These terms stay off every screen and help page, apart from a command, an option or a name to type. A test reads this table.

| Avoid | Say |
|---|---|
| scope | who gets the key; Shell or Command |
| credential | key |
| archive | backup |
| index | envctl's list of names |
| policy, policies | who gets the key |
| stamp, fingerprint | envctl's record of the last backup |
| hook | envctl's loading line |
| export-visible, delivery | which programs get the key |
| rotate, rotation | replace |
| stored | saved |
| receipt | say what happened |
| orphan, drift | say which of the two lacks the key |
| snapshot | as they are at one moment |
| fragment | the first and last four characters |
| fresh | new |
| frontmost, attended | in front; in your own terminal |
| operator | the skill |
| headless, headlessly | without a person at the screen |
| eval-safe | safe for your shell to run |
| invalid, malformed | say what is wrong with it |
| atomically | in one step |
| remedy, remedies | what to do |

Messages that scripts read keep "credential" and "archive", because they are a contract.

## The user's own terminal

A key is typed in one of two places. `set` asks in the terminal that the user runs it in, because they started it themselves and a second window only
gives the key a wrong place to go. `ask` and `peek` open a new window, because the terminal they start in can belong to an agent. The freshly spawned
window is the trust signal there: visibly the user's own terminal, frontmost and running only the entry or identification prompt. One script asks in
both places, so their steps, words, limits and refusals are the same. In place, envctl's page gives the title and the one line that ends it. Entry is
masked, and the prompt names its subject. First entry begins at a vertical menu, Who gets it, with Command selected below Shell. The `>` marker and
highlight move together across the selected row, and the arrows stop at the ends, so "down, then Enter" always means Command. Whatever is typed or
pasted there is dropped, and the page says to choose first. The value is entered once. The page then gives its number of characters and asks before it
saves: Enter saves and R starts again. An explicit scope or rotation goes directly to the value prompt with the scope displayed. The entry window
resolves independently after five minutes and rejects unsupported input without echoing it. Both windows start without the user's `~/.zshenv`, so
nothing in it can stop them or trace what is typed, and a value wider than the window goes on under its own first dot. `ask`, `peek` and a plain `set`
prefer Ghostty and fall back to Terminal.app; `ENVCTL_TERMINAL=ghostty` or `terminal` selects either explicitly without storing a preference. Entry
values and identification fragments travel through a private, memory-only Unix socket, never a regular file. The attended receipt says whether envctl
stored or rotated the credential. On the plain surface, `set` and first-time `ask` print `NAME set`, and an `ask` rotation prints `NAME rotated`.
Envctl owns masked age passphrase entry in the calling real terminal: backup confirms it twice, restore and load ask once, and each has a five-minute
limit. Passphrases go directly to in-process age; cancellation, mismatch and timeout produce operation-specific receipts without creating an archive,
changing state or loading values.

While `set` asks in place, envctl alone sets the terminal: typing is hidden before the first question and until the outcome stands there, whatever
ends the command. The script says in its status file when a paste is still open, and envctl drops it to its closing mark, or to a pause of 2 seconds, because a terminal may never send that mark. After a signal, envctl goes on dropping for up to
10 seconds, or 2 where the terminal marks no pastes. Commands that waited before
envctl started go back in order after a save or a refusal, and a cancel drops them. A cancel also ends envctl as Ctrl-C ends a
command, because zsh holds the later lines of a pasted list itself and drops them only then. envctl waits for a pasted list to be whole before it asks. A
command that comes later still cannot be told from a key, so it is read as typed, and nothing is saved before Enter.
A terminal takes back about 1,000 characters, so a longer list stays untouched and a window asks. Ctrl-Z does nothing, because the shell would show what is typed. `internal/cli/own_terminal.go` holds these rules.

The terminal where `ask` or `peek` was started stays quiet while the window is open. Typing there is hidden and dropped, and the first key or
paste adds one line, once: "⚠ What you type here goes nowhere. Use the new window." An answer that the terminal itself sends adds none.
Commands that were already waiting there run afterwards, unless the user presses Ctrl-C, Ctrl-\ or Ctrl-Z, which drop them as a terminal
does. envctl takes only its own stdin for this, because another terminal could belong to the program that runs it. `internal/cli/first_window.go`
holds the rules.

`peek NAME` displays exactly the first and last four characters of values at least 12 characters
long, separated by a fixed ellipsis. Shorter values show only a plain refusal. Enter finishes,
Ctrl-C cancels, and a five-minute limit applies; each resolution clears the display and scrollback.
Successful acknowledgement gives the caller a receipt (`NAME peeked` on the plain surface). The
generated script and status files contain only names and outcomes; the fragment arrives through the
private socket and is never embedded in them. Clearing removes the fragment from the terminal
display and scrollback, but cannot erase captures made by terminal logging or other software outside
envctl's control. The full value
and redacted fragment stay within the human terminal boundary, and `peek` has no full-value mode.

## The agent experience

`ask` blocks while the user types in their own terminal, then returns a names-only completion. The
user receives a clear receipt of what changed. The agent relies on the direct `NAME set` or
`NAME rotated` result rather than watching the names index or polling a separate workflow.

The bundled operator skill is version-matched to the CLI. It teaches names-only management and human-entry requests.
Before opening the entry window, the agent recommends a scope from the user’s task, explains what the labels mean
and says what to press. It runs `envctl run` without a terminal of its own, so that printed keys are masked, and
adds `--raw-output` only when the user asks or a command writes a key into a file they named. It leaves the choice
to the user and resumes only after verified storage. If a program prints a key, the agent stops, names the key
without its value, suggests replacing it, and keeps that program from running with a key until it stops printing
one. It reminds the user about an old copy they mentioned and leaves the clean-up to them. Agents may run `doctor`
and `manifest`; archive creation, restoration and loading remain human-operated, including recipient and identity
modes.

## Value boundaries

Full values are never logged or committed. They cross the output boundary only through `export`-into-eval, explicit
archive `load` stdout, the selected `run` child environment and age-encrypted backup archives, and through `migrate
--undo`, which writes a moved key back into the user's startup file after they agree. A key that the selected
program prints is passed on whole only to a terminal, or with `--raw-output`. `peek` displays only a short prefix
and suffix in the user's own terminal. Every other surface is names-only.

The documentation plainly states what envctl does not protect: an agent with local execution in an
exported shell can read exported values.

## Public documentation

Every page has one reader and answers one question. A page opens with what that reader came to do or
decide, and background follows. A new page is added when a reader’s need has no home.

| Page | Reader | Question |
|---|---|---|
| [Website](../site/index.html) | Someone who has just heard of envctl | What is it, and would it help me? |
| [README](../README.md) | Someone on GitHub, who may never open the website | What is it for, how do I start, and where does it stop? |
| [Guides](README.md) | Someone who wants to read on | Which page do I need now? |
| [Your first key](first-key.md) | Someone with nothing installed | How do I get to one program that runs with a saved key? |
| [Agent setup](agent-setup.md) | Someone who works with a coding agent | How do I get my agent to use envctl, and what will it do? |
| [For agents](for-agents.md) | The coding agent | How do I set envctl up for this person without touching a value? |
| [Everyday use](usage.md) | Someone with envctl installed | How do I add, use, check, change or remove a key? |
| [Move keys out of your files](move-keys.md) | Someone with keys in `~/.zshrc` or `.env` files | How do I get them out, and what stays behind? |
| [Back up and move](recovery.md) | Someone protecting or moving their keys | How do I back up, restore on another Mac, or load keys on Linux? |
| [Troubleshooting](troubleshooting.md) | Someone stuck | What does this message mean, and what do I do? |
| [Scripts and settings](scripts.md) | Someone who calls envctl from a script | What does it print, and what can I set? |
| [Install](install.md) | Someone installing another way, updating or removing | How do I get envctl onto, up to date on, or off this machine? |
| [Security](security.md) | Someone deciding how far to trust it | What can still read my keys, and what must I protect myself? |

The website and the README have different jobs. The README is complete for a reader who sees nothing else, and the website makes a visitor understand
envctl and want it. They share the headline, the example, the facts and the limits, and their sections and words differ. Tests compare the headline, the install command and the message to an agent. Tests also hold the guides to the table of terms, each message that troubleshooting quotes to the source, and every heading of the last release to a place that
still exists. A section that moves to another page leaves its heading and a link. The [website design](maintainers/website-design.md) covers the look they share. Release and cutover runbooks
separate evidence gates, ordered human steps, rollback and owner decisions so preparation never reads as
permission to publish or replace the installed product.

The public documentation presents the clean working repository as the sole source for continuing
development. Its manifest and provenance checks are maintainer evidence, not publication permission.
The earlier repository's archived deltas, review records and private history audit remain in the
private archive and are not linked as public product documentation.

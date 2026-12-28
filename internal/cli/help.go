package cli

import (
	"io"
	"strings"

	"github.com/rcverse/envctl/internal/render"
)

// rootHelp is the first page: every command once, by what the user wants to do.
const rootHelp = `envctl — keep your API keys in your Mac's Keychain and use them by name.

Usage:
  envctl                   See what needs your attention and what to do next.
  envctl COMMAND [flags]

Your keys:
  set NAME       Save a key or replace its value.
  list           Show the names of your keys.
  peek NAME      Show the first and last four characters, in a new window.
  scope NAME     Change who gets a key: shell or command.
  hide, unhide   Older names for changing who gets a key.
  remove NAME    Remove a key.
  migrate        Move keys out of your zsh startup files.
  scan FOLDER    Find your own keys in your projects' .env files.

Use them:
  run            Start a program with your keys.
  export         Print your Shell keys for a terminal to load.
  ask NAME       For agents: ask the user to save a key.

Keep them safe:
  backup         Make an encrypted backup.
  restore FILE   Bring keys back from a backup.
  load FILE      Read a backup without a Keychain, as on Linux.
  doctor         Check that everything works.
  manifest       Print the names, to keep with a project.

Work with an agent:
  skill          Give your agent the instructions for envctl.

More:
  envctl COMMAND --help    One command, with examples.
  envctl help all          Every option, setting and exit code.
`

// fullHelp is the reference behind the first page.
const fullHelp = `envctl — a macOS personal secrets CLI for developers who work with coding agents.

Usage:
  envctl [--tui|--no-tui] [--no-interaction] <command> [flags]
  envctl
  envctl --help
  envctl help <command>
  envctl help all
  envctl --version

Commands:
  set NAME [--scope shell|command | --hide]
                 Enter and store one credential's value, in your own terminal
                 or else in a fresh terminal window; the value is never printed.
  ask NAME [--scope shell|command | --hide]
                 Request new entry or rotation in a fresh terminal window;
                 print only NAME set or NAME rotated after verified storage.
  peek NAME      Identify in a fresh terminal: show the first four and
                 last four characters; shorter values are too short to peek safely.
                 Print only NAME peeked after successful acknowledgement.
  list [--json]  Print credential names, one per line (never values).
  scope NAME shell|command
                 Change delivery without replacing the value.
  hide NAME      Keep a credential out of export and default run delivery.
  unhide NAME    Restore export and default run delivery for a credential.
  remove NAME [--yes]
                 Remove a credential from the Keychain and index.
  migrate [--undo]
                 Move keys from your zsh startup files into envctl, in your own
                 terminal; you choose the keys and their scopes.
  scan [FOLDER]  Find your own keys in the .env files of your projects and save
                 the ones you choose, in your own terminal; it changes no file.
  skill          Print, preview or install the bundled operator skill.
  export         Print eval-safe shell exports for export-visible credentials.
  run            Run a command with selected credentials in its environment.
  backup         Create an encrypted archive of all or selected credentials.
  load           Print exports from an archive without Keychain or write-back.
  restore        Preview and apply an encrypted archive without deleting state.
  doctor         Check Keychain, installation, shell hook and backup health.
  manifest       Print or write a sorted names-only credential inventory.

Global options:
  -h, --help        Show the first help page, or a command's own.
  --version         Print the envctl version.
  --no-interaction  Refuse prompts. Use --yes where a command accepts prior approval.
  --tui             Render attended output with structure and colour.
  --no-tui          Keep plain operational output.

Environment:
  ENVCTL_TUI       Rendering mode: auto, always or never (default auto).
  ENVCTL_DIR       State directory override (default ~/.config/envctl).
  ENVCTL_SERVICE   Keychain service override (default envctl).
  ENVCTL_TERMINAL  Entry and peek terminal selection: auto, ghostty or
                   terminal (default auto: Ghostty, falling back to Terminal.app).

Exit codes:
  0   success
  1   usage, validation, cancellation, timeout or user-action failure
  2   system or Keychain failure
  3   reserved: human action required

Examples:
  envctl --help
  envctl --version
  envctl set --help
  envctl ask --help
  envctl peek --help
  envctl skill --help
  envctl skill --print
  envctl list
  envctl list --json
  envctl hide --help
  envctl unhide --help
  envctl remove --help
  envctl migrate --help
  envctl scan --help
  envctl run --help
  envctl backup --help
  envctl load --help
  envctl restore --help
  envctl doctor --help
  envctl manifest --help
`

const listHelp = `envctl list — print credential names, one per line.

Usage:
  envctl list [--json]

Options:
  --json   Print one JSON object with sorted names and hidden names.
           For example: {"names":["NAME_A","NAME_B"],"hidden":["NAME_B"]}

Attended output groups names by Shell and Command. JSON hidden names have Command scope.
Values never appear in list output.

Examples:
  envctl list
  envctl list --json
`

const exportHelp = `envctl export — print eval-safe shell exports for visible credentials.

Usage:
  envctl export [--only NAME,NAME]

Prints one sorted line per selected export-visible credential:
  export NAME='value'

Export includes all export-visible names unless --only selects a subset.
Selected hidden, unknown and Keychain-missing names are skipped with a
names-only warning. A system read failure exits 2 with empty stdout.

Examples:
  envctl export
  envctl export --only API_TOKEN,DATABASE_URL
  eval "$(envctl export)"
`

const runHelp = `envctl run — add credentials to a child command's environment.

Usage:
  envctl run [--only NAME,NAME] [--raw-output] -- COMMAND [ARGS...]

By default the child receives all export-visible credentials. Use --only
to select names explicitly, including hidden names. Unknown and
Keychain-missing names warn and are skipped. System read failures halt
before launch.

VARIABLE=NAME gives the child the credential NAME in another variable, for
a program that expects its own name. It changes nothing that is saved.

Output that does not go to a terminal, such as an agent's, shows
[NAME masked] where the child printed a credential, and a note on stderr
names it. A value under 8 characters, or one the child changed first, for
example to base64, is not masked. --raw-output passes everything on as it
is, for a command that writes a credential on purpose. A terminal always
gets the output as it is, an agent's own terminal included.

The child inherits the existing environment plus the selected credentials.
Its arguments and the parent environment stay unchanged.

Exit codes:
  After launch, returns the child exit status or 128 plus its signal.
  1   usage failure before launch
  2   system or Keychain failure before launch

Examples:
  envctl run -- ./my-command
  envctl run --only API_TOKEN -- ./my-command --verbose
  envctl run --only API_KEY=SHOP_API_KEY -- ./my-command
`

const peekHelp = `envctl peek — identify a stored credential in a fresh terminal.

Usage:
  envctl peek NAME

Opens a fresh, frontmost terminal window (Ghostty when available,
otherwise Terminal.app) and names the credential. For a value of 12
characters or more, the window shows its first four characters, a fixed
ellipsis and its last four characters. A shorter value is too short to
peek safely, so no part of it is shown.

Press Enter to finish; Ctrl-C cancels. A five-minute limit applies. The
window clears the display on acknowledgement, cancellation or timeout.
Only a successful acknowledgement prints exactly NAME peeked to the
caller. A short value, cancellation, timeout or launch failure exits 1
with a names-only error and no stdout. The full value and redacted fragment
never appear in caller output.

Exit codes:
  0   successful identification
  1   usage, validation, short value, cancellation or timeout
  2   system or Keychain failure

Examples:
  envctl peek API_TOKEN
  envctl peek --help
`

const setHelp = `envctl set — enter and store one credential's value.

Usage:
  envctl set NAME [--scope shell|command | --hide]

Asks for one masked entry, typed or pasted, in the terminal you run it in.
With --no-tui, in a pipe, without a terminal or as a background job, it opens
a fresh terminal window instead (Ghostty when available, otherwise
Terminal.app). It names the credential and says whether it is new or an
overwrite. It shows how many characters it has, and Enter saves them. A
five-minute limit applies; Ctrl-C cancels. A cancel in your own terminal
exits 130, and your shell drops the commands you pasted after this one.
Agents use envctl ask, which always opens the window.

The value is never printed: this command reports only the credential's
name. Re-setting a name replaces its value without duplicating the
Keychain item or the index entry.
Choose Shell or Command for a new key, or pass --scope.
Command starts selected.
Shell includes the key in export and default run. Automatic loading
requires the shell hook. Command requires explicit run --only selection.
--hide selects Command. Rotation preserves scope. To change it, use
envctl scope NAME shell or envctl scope NAME command.

Examples:
  envctl set API_TOKEN
  envctl set DATABASE_URL
  envctl set API_TOKEN --hide
`

const migrateHelp = `envctl migrate — move keys out of your zsh startup files.

Usage:
  envctl migrate
  envctl migrate --undo

Finds keys in ~/.zshenv, ~/.zprofile, ~/.zshrc and ~/.zlogin, and in personal
files those load, such as ~/.secrets. It reads the files without running them
and shows names, files and line numbers, never a value. It does not open .env or
.envrc files or search your projects.

You tick the keys and choose Shell or Command for each. Two steps follow, each
with its own yes:
  1. Copy the keys to your Keychain and check each copy.
  2. Remove the old lines. Each is removed only if your Keychain holds that
     exact value. A note with the key's name takes its place.
Step 2 also adds eval "$(envctl export)" to the end of ~/.zshrc when a Shell key
needs it and it is missing. Every new terminal then loads all your Shell keys.

Run it in a terminal you have just opened. That terminal has loaded your startup
files, so envctl compares each key with it before it offers the key. After a
move, open another terminal and run migrate again: it says whether the moved
Shell keys load there.

A key envctl can't move safely stays where it is, with the reason. You can stop
at any point and run migrate again.

--undo puts lines you choose back as plain text, with the value envctl holds.

It runs only in your own terminal. Agents, pipes, --no-interaction and --no-tui
are refused.

Exit codes:
  0   finished, including when you kept the old lines
  1   usage, cancellation or timeout before anything changed
  2   a key could not be copied or a file could not be changed; the result says
      where each key is

Examples:
  envctl migrate
  envctl migrate --undo
`

const scanHelp = `envctl scan — find your own keys in your projects and save each one once.

Usage:
  envctl scan [FOLDER]

Looks through the .env files under FOLDER, or under the folder you are in. It
shows names, projects, files and line numbers, never a value.

A key with the same value in two or more projects is probably your own, so it is
listed first and ticked. Press A to see the keys that only one project uses.
Choose Shell or Command for each; Command is selected. After one yes, envctl
saves each key to your Keychain once and checks the saved copy.

For every key envctl holds, it lists each file and line that still has a copy.
It never changes, moves or deletes anything in your projects, so the copies stay
readable until you delete those lines yourself. A program that reads only its
.env file needs its line.

It reads regular files named .env or .env.something, up to 1 MiB. It leaves out
samples such as .env.example, links, hidden folders, dependency folders such as
node_modules, ~/Library and other disks, unless FOLDER is one of them. It does
not look in code, .envrc, other settings files or Git history.

It never offers placeholders, references to another variable or a vault, public
settings such as NEXT_PUBLIC_ names, passwords for a database on your Mac, or
values under 8 characters. If envctl can't be sure what a line's value is, it
does not use it, and shows you the line if it looks like a key. If it can't tell
where a value ends, it offers no keys from the rest of that file either. If
envctl already holds another value under a name, it keeps its own and says so.

It is a screen for you, so leave it out of what an agent runs. Pipes,
--no-interaction and --no-tui are refused before any file is opened.

Exit codes:
  0   finished, including when there was nothing to save, or no key was ticked
      for you and you left
  1   usage, cancellation or timeout; nothing was saved
  2   a key could not be saved; the result names it

Examples:
  envctl scan ~/Dev
  envctl scan
`

const skillHelp = `envctl skill — print, preview or install the bundled operator skill.

Usage:
  envctl skill --print
  envctl skill --dry-run [--agent agents|claude]
  envctl skill [--agent agents|claude] [--yes] [--force]

The bundled SKILL.md matches this binary's version. It teaches names-only
inspection, blocking human entry, delivery policy and approved removal.

--print writes only SKILL.md and takes no installation options. --dry-run
prints the source version, every target path and kind, and each target's
state: create, current or would_replace. Neither operation writes anything.

By default, installation creates a copy at ~/.agents/skills/envctl and a
symlink at ~/.claude/skills/envctl. --agent agents selects only the shared
copy; --agent claude selects only a real copy at the Claude path.

A new or differing installation requires interactive confirmation or --yes.
Identical targets report current without prompting or rewriting. If any
target differs and --force is absent, installation refuses before any write
and names every differing target. --force permits replacement but does not
replace the separate installation confirmation. Successful installation
reports each target as installed or current.

Exit codes:
  0   success
  1   usage, validation, declined confirmation or replacement refused
  2   system or installation failure
  3   reserved: human action required (skill does not emit it)

Examples:
  envctl skill --print
  envctl skill --dry-run
  envctl skill --agent agents --yes
  envctl skill --agent claude --force --yes
`

const askHelp = `envctl ask — request new entry or rotation of one credential's value.

Usage:
  envctl ask NAME [--scope shell|command | --hide]

Opens a fresh, frontmost terminal window (Ghostty when available, otherwise
Terminal.app) and waits for one masked entry, typed or pasted. The window
shows how many characters it has, and Enter saves them. A five-minute
limit applies; Ctrl-C or end-of-input cancels.
Choose Shell or Command in the window for a new key, or pass --scope.
Command starts selected.
Shell includes the key in export and default run. Automatic loading
requires the shell hook. Command requires explicit run --only selection.
--hide selects Command. Rotation preserves scope. To change it, use
envctl scope NAME shell or envctl scope NAME command.

After the verified Keychain write and index update, a new credential prints
exactly NAME set; an existing credential prints exactly NAME rotated. No
value is printed. Cancellation, timeout or launcher failure prints
no stdout, exits 1 and leaves the previous credential and index unchanged.

Exit codes:
  0   verified storage completed
  1   usage, validation, cancellation, timeout or user-action failure
  2   system or Keychain failure
  3   reserved: human action required (blocking ask does not emit it)

Examples:
  envctl ask API_TOKEN
  envctl ask DATABASE_URL
  envctl ask API_TOKEN --hide
`

const scopeHelp = `envctl scope — change delivery without reading the stored value.

Usage:
  envctl scope NAME shell|command

Shell includes a key in export and default run. Command keeps it out of
both and permits explicit run --only selection. Existing processes keep
their environments. A program can expose its keys to its caller.

Examples:
  envctl scope API_TOKEN command
  envctl scope API_TOKEN shell
`

const hideHelp = `envctl hide — keep a credential out of default delivery.

Usage:
  envctl hide NAME

A hidden credential is omitted from export and default run. It is
available through explicit run --only selection. Hide updates policy
without reading the credential value. Success prints NAME hidden.

Examples:
  envctl hide API_TOKEN
  envctl list --json
`

const unhideHelp = `envctl unhide — make a credential export-visible.

Usage:
  envctl unhide NAME

An export-visible credential is eligible for export and default run.
Unhide updates policy without reading the credential value.
Success prints NAME unhidden.

Examples:
  envctl unhide API_TOKEN
  envctl list --json
`

const removeHelp = `envctl remove — remove one credential from the Keychain and index.

Usage:
  envctl remove NAME [--yes]

Confirm within five minutes. Use --yes to approve removal without a prompt.
With --no-interaction, --yes is required. A credential already absent from
both stores counts as removed. Success prints NAME removed.

Examples:
  envctl remove API_TOKEN
  envctl remove API_TOKEN --yes
`

const backupHelp = `envctl backup — create an encrypted credential archive.

Usage:
  envctl backup [--output PATH] [--only NAME,NAME] [--recipient age1...]

By default, backup reads every indexed credential, including hidden credentials,
from one consistent snapshot. It asks for a masked, matching passphrase twice in
a real terminal, with a five-minute limit. Use a strong generated passphrase
from a password manager. Cancellation, mismatch, empty entry and timeout exit 1
without creating or replacing an archive or changing the backup stamp.

--recipient selects recipient-only encryption and may be repeated, with classic
(age1...) or post-quantum (age1pq1...) recipients, one kind per archive. It does
not ask for a passphrase and works with --no-interaction. --only selects a subset.
--output chooses the archive path; the default is
  ~/Documents/envctl-backup-YYYYMMDD-HHMMSS.age

The archive is encrypted in process and atomically written with mode 0600.
Unknown selections, malformed recipients and an empty index exit 1. Any read,
encryption or output failure leaves the previous output and stamp unchanged.
A successful backup stamps only its archive time and name-and-policy coverage.

Examples:
  envctl backup
  envctl backup --only API_TOKEN,DATABASE_URL
  envctl backup --output ~/Documents/api.age --recipient age1example
`

const loadHelp = `envctl load — print eval-safe exports from an encrypted archive.

Usage:
  envctl load [--identity PATH] [--only NAME,NAME] ARCHIVE

Load validates the whole archive before printing sorted export lines. It runs
without Keychain, configuration state or write-back on macOS and Linux. Only
export-visible records are printed; hidden records never enter this boundary.
Unknown or hidden explicit selections produce names-only warnings on stderr.

--identity reads an age identity file and works headlessly, including with
--no-interaction. Without it, load asks for a masked passphrase once in a real
terminal with a five-minute limit. Cancellation, timeout, wrong passphrases or
identities, corrupt archives and invalid records exit 1 with empty stdout.

Examples:
  envctl load --identity ~/.config/envctl/recovery.txt ~/Documents/api.age
  envctl load --only API_TOKEN ~/Documents/api.age
  eval "$(envctl load --identity recovery.txt archive.age)"
`

const restorePlanHelp = `Restore validates the whole archive and prints a sorted names-only plan. A
missing credential is an add; identical value and policy is a skip; a differing
value or policy is a conflict. Restore never deletes credentials or index
entries absent from the archive.`

const restoreResultHelp = `finish with an added/skipped/overwritten/kept/failed report.`

const restoreHelp = `envctl restore — preview and apply an encrypted credential archive.

Usage:
  envctl restore FILE [--dry-run] [--overwrite [NAME,NAME]] [--keep NAME,NAME]
                     [--yes] [--identity PATH]

` + restorePlanHelp + `

Resolve conflicts with bare --overwrite for every conflict, named --overwrite
for selected names, --keep for names to retain, or the attended keep-first menu.
Contradictory or archive-absent selections exit 1 before writes. Unresolved
conflicts print the full plan and exit 1, including with --dry-run.

Application requires confirmation or --yes. --no-interaction requires --identity,
and --yes unless --dry-run. Identity decryption works headlessly; otherwise a real terminal asks
for a masked passphrase once with a five-minute limit. Per-item verified writes
` + restoreResultHelp + ` Dry runs, conflict
stops and partial failures leave the backup stamp unchanged.

Examples:
  envctl restore ~/Documents/api.age --dry-run
  envctl restore ~/Documents/api.age --overwrite API_TOKEN --keep DATABASE_URL
  envctl --no-interaction restore archive.age --identity recovery.txt --yes
`

const doctorHelp = `envctl doctor — check credential and installation health without repairs.

Usage:
  envctl doctor

Doctor compares the index and exact-service Keychain contents in both directions
from one snapshot. It never repairs, writes or adopts an orphan's existing value.
Missing index items and orphan Keychain items include manual re-entry or removal
remedies and their effects. Drift, an inaccessible Keychain, a malformed index,
and missing or mismatched installation are health failures with exit 1.

Doctor also checks the on-PATH binary version and the shell export hook. A
missing hook is healthy when the readable list has no Shell keys. Otherwise it is a warning. Backup coverage compares the stamp's name-and-policy
fingerprint with the complete current index; a subset, added or removed name,
or changed policy is stale, and so is a value that envctl has replaced since.
Matching coverage values are not checked. Missing,
stale, subset, malformed or unreadable backup coverage is a warning with exit 0.
Empty state with no backup is healthy. Unexpected failures exit 2.

Examples:
  envctl doctor
  envctl doctor --help
`

const manifestWriteHelp = `--output atomically replaces PATH with the same bytes and prints
  manifest: N names -> PATH`

const manifestHelp = `envctl manifest — print or write a names-only credential inventory.

Usage:
  envctl manifest [--output PATH]

Prints sorted NAME=<configured> lines for every indexed credential, including
hidden names. Values and redacted fragments never appear. Without --output,
stdout contains only these inventory lines in plain and rendered modes.

` + manifestWriteHelp + `

Examples:
  envctl manifest
  envctl manifest --output ~/.config/envctl/manifest
`

func commandHelp(command string) (string, bool) {
	switch command {
	case "set":
		return setHelp, true
	case "ask":
		return askHelp, true
	case "peek":
		return peekHelp, true
	case "list":
		return listHelp, true
	case "scope":
		return scopeHelp, true
	case "hide":
		return hideHelp, true
	case "unhide":
		return unhideHelp, true
	case "remove":
		return removeHelp, true
	case "export":
		return exportHelp, true
	case "run":
		return runHelp, true
	case "backup":
		return backupHelp, true
	case "load":
		return loadHelp, true
	case "restore":
		return restoreHelp, true
	case "doctor":
		return doctorHelp, true
	case "manifest":
		return manifestHelp, true
	case "skill":
		return skillHelp, true
	case "migrate":
		return migrateHelp, true
	case "scan":
		return scanHelp, true
	default:
		return "", false
	}
}

func writeHelp(w io.Writer, state renderState, command, text string) {
	if !state.enabled {
		io.WriteString(w, text)
		return
	}
	switch command {
	case "restore":
		text = strings.Replace(text, restorePlanHelp, `Restore checks the whole archive and shows what will happen to each credential.
An existing credential needs a choice if its stored value or shell-export
setting differs from the archive. Credentials outside the archive stay in place.`, 1)
		text = strings.Replace(text, restoreResultHelp, "finish with a result that counts what happened.", 1)
	case "manifest":
		text = strings.Replace(text, manifestWriteHelp, `--output atomically replaces PATH with the inventory. The receipt shows where the file was saved and how many credentials it lists.`, 1)
	}
	page := state.page.On(w)
	page.Help(text)
	page.Gap() // help has a layout of its own, and this line is no part of it
	page.Message(render.Info, "Need plain output? Add --no-tui.")
}

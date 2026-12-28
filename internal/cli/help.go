package cli

import (
	"io"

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
  peek NAME      Show a key's first and last four characters, in a new window.
  scope NAME     Choose who gets a key: shell or command.
  hide, unhide   Older names for choosing who gets a key.
  remove NAME    Remove a key.
  migrate        Move keys out of your zsh startup files.
  scan FOLDER    Find your own keys in your projects' .env files.

Use them:
  run            Start a program with your keys.
  export         Print your Shell keys, for a terminal to load.
  ask NAME       For agents: open a window where the user types a key.

Keep them safe:
  backup         Make an encrypted backup.
  restore FILE   Bring keys back from a backup.
  load FILE      Use the Shell keys in a backup on a Linux computer.
  doctor         Check that everything works.
  manifest       Print the names of all your keys, for a tool to read.

Work with an agent:
  skill          Give your agent the instructions for envctl.

More:
  envctl COMMAND --help    One command, with examples.
  envctl help all          Every command and setting, and the exit codes.
`

// whoGetsIt is the one explanation of Shell and Command, for every help page that needs it.
const whoGetsIt = `  Shell     Every program and agent in a new terminal gets the key, once
            ~/.zshrc has envctl's loading line: eval "$(envctl export)"
            So does every program started with envctl run alone.
  Command   envctl gives the key only to a program started with
            envctl run --only NAME. If you are not sure, choose this.
`

// fullHelp is the reference behind the first page.
const fullHelp = `envctl — keep your API keys in your Mac's Keychain and use them by name.

Usage:
  envctl [--tui|--no-tui] [--no-interaction] <command> [flags]
  envctl
  envctl --help
  envctl help <command>
  envctl help all
  envctl --version

Commands:
  set NAME [--scope shell|command | --hide]
                 Save one key, or replace its value. You type it in your own
                 terminal, or else in a new window. set never prints it.
  ask NAME [--scope shell|command | --hide]
                 For agents: open a new window where the user types a key. When
                 the key is saved, print only NAME set or NAME rotated.
  peek NAME      Show the first four and last four characters of a key, in a new
                 window. A value under 12 characters is too short to show.
                 Print only NAME peeked, after the user has looked.
  list [--json]  Print the names of your keys, one per line, never a value.
  scope NAME shell|command
                 Choose who gets a key. Its value stays as it is.
  hide NAME      The same as scope NAME command.
  unhide NAME    The same as scope NAME shell.
  remove NAME [--yes]
                 Remove a key from your Keychain and from envctl's list.
  migrate [--undo]
                 Move keys from your zsh startup files into envctl, in your own
                 terminal. You choose the keys, and who gets each one.
  scan [FOLDER]  Find your own keys in the .env files of your projects and save
                 the ones you choose, in your own terminal. It changes no file.
  skill          Print, preview or install the instructions for your agent.
  export         Print your Shell keys as lines that a shell can load.
  run            Start a program with the keys you choose.
  backup         Make an encrypted backup of all your keys, or of some.
  load           Print the Shell keys in a backup, for a shell to load. It needs
                 no Keychain, so it works on Linux, and it changes nothing.
  restore        Show what a backup would change here, then bring its keys back.
                 It never deletes a key.
  doctor         Check your keys, your installation and your backup.
  manifest       Print your keys' names, sorted, or write them to a file.

Who gets a key:
` + whoGetsIt + `
Options for every command:
  -h, --help        Show the first help page, or a command's own.
  --version         Print envctl's version.
  --no-interaction  Never ask a question. Where a command needs a yes, add
                    --yes.
  --tui             Print pages with structure and colour, as in a terminal.
  --no-tui          Print plain text, as for a script.

Settings, as environment variables:
  ENVCTL_TUI       When to print pages: auto, always or never (default auto).
  ENVCTL_DIR       The folder for envctl's own files (default ~/.config/envctl).
  ENVCTL_SERVICE   The name that envctl's keys have in your Keychain, where it
                   is called the service (default envctl).
  ENVCTL_TERMINAL  Where ask and peek open their window: auto, ghostty or
                   terminal (default auto: Ghostty, or else Terminal.app).

Exit codes:
  0   it worked
  1   something in the command was wrong, or you said no, cancelled or ran out
      of time
  2   your Mac, your Keychain or a file did not do what envctl asked
  3   reserved, for when a person has to do something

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

const listHelp = `envctl list — show the names of your keys.

Usage:
  envctl list [--json]

Options:
  --json   Print one JSON object. "names" has every name, and "hidden" has the
           names of the Command keys, both sorted.
           For example: {"names":["NAME_A","NAME_B"],"hidden":["NAME_B"]}

In a terminal, the names stand under Shell and Command. In a script, they come
sorted, one per line. envctl list never shows a value.

Who gets a key:
` + whoGetsIt + `
Examples:
  envctl list
  envctl list --json
`

const exportHelp = `envctl export — print your Shell keys as lines that a shell can load.

Usage:
  envctl export [--only NAME,NAME]

It prints one line for each Shell key, sorted by name:
  export NAME='value'

This shows your keys, so do not run it on its own. As the loading line in
~/.zshrc, it gives your Shell keys to every new terminal, and to every program
and agent you start there:
  eval "$(envctl export)"

Options:
  --only NAME,NAME   Print only these Shell keys.

If you name a Command key, a name that envctl does not know, or a key that is
missing from your Keychain, envctl leaves it out and says so. If envctl cannot
read your Keychain, it prints no key and exits with 2.

Examples:
  eval "$(envctl export)"
  eval "$(envctl export --only API_TOKEN,DATABASE_URL)"
`

const runHelp = `envctl run — start a program with your keys.

Usage:
  envctl run [--only NAME,NAME] [--raw-output] -- COMMAND [ARGS...]

The program finds each key in an environment variable with the key's name.

Options:
  --only NAME,NAME       Give the program these keys, Shell or Command. Without
                         --only, it gets all your Shell keys.
  --only VARIABLE=NAME   Give the program the key NAME in another variable, for
                         a program that looks for its own name. Nothing that is
                         saved changes.
  --raw-output           Pass on everything the program prints as it is, for a
                         command that writes a key on purpose.

If envctl does not know a name, or its key is missing from your Keychain, envctl
says so and starts the program without it. If envctl cannot read your Keychain,
it does not start the program.

The program also gets everything your terminal has in its environment. envctl
does not change your terminal or the program's arguments. The program can read
its keys and send them anywhere, so run only programs you trust.

When a program prints a key, and its output does not go to a terminal, envctl
puts [NAME masked] in the key's place, and a note at the end names the key. This
guards against accidents. envctl does not mask a value under 8 characters, or
one that the program changed first, for example to base64. A terminal always
gets the output as it is, an agent's own terminal included.

Exit codes:
  Once the program has started, you get its own exit code, or 128 plus the
  signal's number if a signal ended it.
  1   something in the command was wrong, and the program did not start
  2   envctl could not find or start the program, your Mac or your Keychain did
      not do what envctl asked, or envctl could not write some of the output

Examples:
  envctl run -- ./my-command
  envctl run --only API_TOKEN -- ./my-command --verbose
  envctl run --only API_KEY=SHOP_API_KEY -- ./my-command
`

const peekHelp = `envctl peek — see which value a saved key has, without showing all of it.

Usage:
  envctl peek NAME

envctl opens a new window in front of the others, in Ghostty if you have it and
else in Terminal.app. The window shows the key's name, its first four characters
and its last four. A value under 12 characters is too short for that, so envctl
shows none of it. peek cannot show a whole value.

Press Enter to finish. Ctrl-C cancels. After five minutes, envctl ends it for
you. Each time, the window stops showing the characters.

The terminal or the agent that ran this never gets the characters. It gets only
NAME peeked, after you press Enter. If the value is too short, or you cancel, or
time runs out, or no window opens, it gets an error with the name, and exit
code 1.

Exit codes:
  0   you looked at the key and pressed Enter
  1   something in the command was wrong, the value was too short, you cancelled
      or time ran out
  2   your Mac or your Keychain did not do what envctl asked

Examples:
  envctl peek API_TOKEN
  envctl peek --help
`

const setHelp = `envctl set — save one key. You type it, and set never prints it.

Usage:
  envctl set NAME [--scope shell|command | --hide]

envctl asks right in the terminal you run it in. It says whether the name is new
or already has a key. You paste or type the key once and see one dot for each
character. Then envctl says how many characters it has, and Enter saves them.
Ctrl-C cancels. You have five minutes.

For a new key, you choose who gets it. Command is chosen at first.
` + whoGetsIt + `
Options:
  --scope shell|command   Choose who gets a new key here, and skip the question.
  --hide                  The same as --scope command.

If the name already has a key, envctl replaces its value, and who gets it stays
the same. To change that, use envctl scope NAME shell or envctl scope NAME
command.

With --no-tui, in a pipe, without a terminal or as a background job, envctl
opens a new window for the key instead, in Ghostty if you have it and else in
Terminal.app. Agents use envctl ask, which always opens the window.

If you cancel in your own terminal, the exit code is 130, and your shell drops
the commands that you pasted after this one.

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
Step 2 also adds envctl's loading line to the end of ~/.zshrc, when a Shell key
needs it and it is missing: eval "$(envctl export)"
Every new terminal then loads all your Shell keys.

Who gets a key:
` + whoGetsIt + `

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
  1   something in the command was wrong, or you cancelled or ran out of time
      before anything changed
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
Choose Shell or Command for each. Command is chosen at first. After one yes,
envctl saves each key to your Keychain once and checks the saved copy.

Who gets a key:
` + whoGetsIt + `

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
  1   something in the command was wrong, or you cancelled or ran out of time;
      nothing was saved
  2   a key could not be saved; the result names it

Examples:
  envctl scan ~/Projects
  envctl scan
`

const skillHelp = `envctl skill — give your agent the instructions for envctl.

Usage:
  envctl skill --print
  envctl skill --dry-run [--agent agents|claude]
  envctl skill [--agent agents|claude] [--yes] [--force]

The skill is a page of instructions, the file SKILL.md. It teaches a coding
agent to work with your keys by name: to ask you for a key in a window, to
start programs with it, and to leave the rest to you. This copy is for the
version of envctl that you have.

Without options, envctl puts a copy at ~/.agents/skills/envctl and a link to it
at ~/.claude/skills/envctl. It shows you the places and asks first. If the same
skill is there already, it says so and changes nothing.

Options:
  --print           Print the skill and do nothing else.
  --dry-run         Show the skill's version, each place and what would happen
                    there, and change nothing. In a script, the words are
                    create, current and would_replace.
  --agent agents    Install only the copy at ~/.agents/skills/envctl.
  --agent claude    Install only a copy, and no link, at
                    ~/.claude/skills/envctl.
  --yes             Install without the question.
  --force           Let envctl replace something else that is there. It still
                    asks before it installs, unless you add --yes.

If something else is in one of the places and you did not add --force, envctl
installs nothing and names each such place. After it installs the skill in a
script, envctl prints installed or current for each place.

Exit codes:
  0   it worked
  1   something in the command was wrong, you said no, or something else was
      there
  2   your Mac did not let envctl install it
  3   reserved, for when a person has to do something (skill does not use it)

Examples:
  envctl skill --print
  envctl skill --dry-run
  envctl skill --agent agents --yes
  envctl skill --agent claude --force --yes
`

const askHelp = `envctl ask — for agents: open a window where the user types a key.

Usage:
  envctl ask NAME [--scope shell|command | --hide]

envctl opens a new window in front of the others, in Ghostty if the Mac has it
and else in Terminal.app, and waits. The user pastes or types the key once and
sees one dot for each character. Then the window says how many characters it
has, and Enter saves them. Ctrl-C cancels, and so does the end of the input.
The user has five minutes.

For a new key, the user chooses in the window who gets it. Command is chosen at
first.
` + whoGetsIt + `
Options:
  --scope shell|command   Choose who gets a new key here, and skip the question.
  --hide                  The same as --scope command.

If the name already has a key, envctl replaces its value, and who gets it stays
the same. To change that, use envctl scope NAME shell or envctl scope NAME
command.

envctl saves the key in the Keychain, reads it back to check it, and adds the
name to its list. Then it prints exactly NAME set for a new key, or exactly
NAME rotated for a replaced one. It never prints the value. If the user cancels,
or time runs out, or no window opens, it prints nothing to stdout, exits with 1
and leaves the old key as it was.

Exit codes:
  0   the key is saved and checked
  1   something in the command was wrong, or the user cancelled, ran out of time
      or typed something that cannot be a key
  2   the Mac or the Keychain did not do what envctl asked
  3   reserved, for when a person has to do something (ask does not use it)

Examples:
  envctl ask API_TOKEN
  envctl ask DATABASE_URL
  envctl ask API_TOKEN --hide
`

const scopeHelp = `envctl scope — choose who gets a key. Its value stays as it is.

Usage:
  envctl scope NAME shell|command

` + whoGetsIt + `
A program that is already running keeps the keys it has. A program can also give
its keys to whatever started it.

Examples:
  envctl scope API_TOKEN command
  envctl scope API_TOKEN shell
`

const hideHelp = `envctl hide — give a key only to programs you name it for.

Usage:
  envctl hide NAME

This is an older name for envctl scope NAME command. The key becomes a Command
key: envctl export and envctl run alone leave it out, and envctl run --only NAME
gives it to a program. envctl does not read the value for this. In a script, it
prints NAME hidden.

Examples:
  envctl hide API_TOKEN
  envctl list --json
`

const unhideHelp = `envctl unhide — give a key to every program in a new terminal.

Usage:
  envctl unhide NAME

This is an older name for envctl scope NAME shell. The key becomes a Shell key:
envctl export and envctl run alone include it. envctl does not read the value
for this. In a script, it prints NAME unhidden.

Examples:
  envctl unhide API_TOKEN
  envctl list --json
`

const removeHelp = `envctl remove — remove one key from your Keychain and from envctl's list.

Usage:
  envctl remove NAME [--yes]

envctl asks you first, and waits up to five minutes for the answer. It cannot
bring the key back, unless you have a backup.

Options:
  --yes   Remove the key without the question. With --no-interaction, you need
          this.

If the key is already gone from both places, that counts as removed. In a
script, envctl prints NAME removed.

Examples:
  envctl remove API_TOKEN
  envctl remove API_TOKEN --yes
`

const backupHelp = `envctl backup — make an encrypted backup of your keys.

Usage:
  envctl backup [--output PATH] [--only NAME,NAME] [--recipient age1...]

The backup is one file with every key, Shell and Command, as they are at one
moment. envctl asks you to choose a passphrase, and to type it again, in your
own terminal. You do not see what you type, and you have five minutes. The
passphrase locks the backup. Nobody can open the backup without it, and envctl
cannot recover it, so use a strong one from a password manager.

Options:
  --output PATH        Save the backup here. Without it, envctl uses
                         ~/Documents/envctl-backup-YYYYMMDD-HHMMSS.age
  --only NAME,NAME     Back up only these keys.
  --recipient age1...  Lock the backup with a public key and not a passphrase.
                       Whoever has the matching identity file, the private key,
                       can open it. You can repeat this option. The keys are
                       classic (age1...) or post-quantum (age1pq1...), one kind
                       for one backup. It asks nothing, so it works with
                       --no-interaction.

envctl encrypts the backup itself and writes the file in one step. Only your
account can read it (mode 0600). If you cancel, type nothing, type two
different passphrases or run out of time, envctl makes no backup and exits with
1. It does the same for a name it does not know, a recipient it cannot use, or
when you have no keys. If envctl cannot read a key, encrypt or write, a file
that was there before stays as it is. So does envctl's record of your last
backup, each time.

After a backup, envctl notes its time, the names in it and who gets each key. So
envctl doctor can tell you when the backup is out of date.

Examples:
  envctl backup
  envctl backup --only API_TOKEN,DATABASE_URL
  envctl backup --output ~/Documents/api.age --recipient age1example
`

const loadHelp = `envctl load — use the Shell keys in a backup on a Linux computer.

Usage:
  envctl load [--identity PATH] [--only NAME,NAME] FILE

envctl prints the Shell keys in the backup as lines that a shell can load,
sorted by name. It checks the whole backup first. It needs no Keychain and no
settings, and changes nothing, on a Mac and on Linux. It never prints a Command
key.

This shows your keys, so do not run it on its own. Let your shell load them:
  eval "$(envctl load --identity recovery.txt keys.age)"

Options:
  --identity PATH    Open the backup with an identity file, the private key for
                     a backup made with --recipient. It asks nothing, so it
                     works with --no-interaction and where nobody sits at the
                     screen.
                     Without it, envctl asks for the passphrase once, in a real
                     terminal. You do not see what you type, and you have five
                     minutes.
  --only NAME,NAME   Print only these keys. envctl leaves out a Command key or a
                     name that is not in the backup, and says so on stderr.

If you cancel or run out of time, or the passphrase or the identity file is
wrong, or the file is damaged, envctl prints no key and exits with 1.

Examples:
  eval "$(envctl load ~/Documents/api.age)"
  eval "$(envctl load --only API_TOKEN ~/Documents/api.age)"
  eval "$(envctl load --identity recovery.txt keys.age)"
`

const restoreHelp = `envctl restore — bring keys back from a backup.

Usage:
  envctl restore FILE [--dry-run] [--overwrite [NAME,NAME]] [--keep NAME,NAME]
                     [--yes] [--identity PATH]

envctl checks the whole backup, then shows what will happen to each key. It
shows names, never a value.
  A key that is not on this Mac is added.
  A key that is the same here and in the backup stays as it is.
  For a key that is different, you choose this Mac's or the backup's. That is so
  when its value is different, or who gets it.
envctl never deletes a key, and leaves keys that are not in the backup alone.

Options:
  --dry-run              Show what would happen, and change nothing.
  --overwrite            For every key that is different, take the backup's.
  --overwrite NAME,NAME  For these keys, take the backup's.
  --keep NAME,NAME       Keep these keys as they are on this Mac.
  --yes                  Restore without the last question.
  --identity PATH        Open the backup with an identity file, the private key
                         for a backup made with --recipient. Without it, envctl
                         asks for the passphrase once, in a real terminal. You
                         do not see what you type, and you have five minutes.

If keys are different and you did not say which to take, envctl asks you for
each one in your terminal, and Enter keeps this Mac's. With --dry-run, or where
it cannot ask, it shows the whole plan, restores nothing and exits with 1. It
does the same if you name a key after both options, or one that is not in the
backup.

With --no-interaction, you need --identity, and also --yes unless you use
--dry-run.

envctl checks each key after it writes it, and at the end says how many it
added, replaced, left and could not restore. A preview, a stop or a key that it
could not restore leaves envctl's record of your last backup as it was.

Examples:
  envctl restore ~/Documents/api.age --dry-run
  envctl restore ~/Documents/api.age --overwrite API_TOKEN --keep DATABASE_URL
  envctl --no-interaction restore keys.age --identity recovery.txt --yes
`

const doctorHelp = `envctl doctor — check that your keys, envctl and your backup are in order.

Usage:
  envctl doctor

Doctor only looks. It never repairs, writes or deletes anything, and never shows
a value. Beside each thing it finds, it says what you can do and what that does.

It checks:
  Your keys        Your Keychain has a key for each name in envctl's list, and
                   the list has a name for each of envctl's keys there.
  envctl           Your shell finds envctl, in this version.
  The loading line ~/.zshrc has the line that loads your Shell keys. Without
                   Shell keys, you do not need it.
  Your backup      The last backup has the names you have now, with the same
                   choice of Shell or Command, and envctl has replaced no value
                   since. envctl does not open the backup, so its values are not
                   checked, and a change made outside envctl does not show.

Exit codes:
  0   all is in order, or there are only warnings: about the loading line, or
      about a backup that is missing, out of date, not complete or has a damaged
      record
  1   something needs repair: a key or a name is missing, the list is damaged,
      your Keychain does not open, or your shell finds no envctl or another
      version
  2   envctl could not finish the check

With no keys and no backup, all is in order.

Examples:
  envctl doctor
  envctl doctor --help
`

const manifestHelp = `envctl manifest — print the names of all your keys, for a tool to read.

Usage:
  envctl manifest [--output PATH]

envctl prints one line for each key, Shell and Command, sorted by name:
  NAME=<configured>
It never prints a value or a part of one, and nothing else goes to stdout.

Options:
  --output PATH   Write the lines to this file in one step, in place of what was
                  there. In a script, envctl then prints
                    manifest: N names -> PATH

Names alone can tell others what you use, so treat the file as private.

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

func writeHelp(w io.Writer, state renderState, text string) {
	if !state.enabled {
		io.WriteString(w, text)
		return
	}
	page := state.page.On(w)
	page.Help(text)
	page.Gap() // help has a layout of its own, and this line is no part of it
	page.Message(render.Info, "Need plain output? Add --no-tui.")
}

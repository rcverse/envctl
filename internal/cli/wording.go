package cli

import (
	"errors"
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/rcverse/envctl/internal/exit"
	"github.com/rcverse/envctl/internal/render"
)

// said holds the sentences that attended screens use for a plain message's format. A line after the
// first is a detail. A message without an entry follows the rules in reword.
var said = map[string]string{
	// Commands and options
	"unknown command %q\n  envctl --help":                                                            "%q is not an envctl command.\n  To see every command: envctl --help",
	"unknown command %q\n  Did you mean envctl %s?\n  envctl --help":                                 "%q is not an envctl command.\n  Did you mean envctl %s?\n  To see every command: envctl --help",
	"unknown option %q\n  envctl list\n  envctl list --help":                                         noOption + "envctl list --help",
	"unknown option %q\n  envctl %s API_TOKEN":                                                       noOption + "envctl %s --help",
	"unknown option %q\n  envctl peek API_TOKEN":                                                     noOption + "envctl peek --help",
	"unknown option %q\n  envctl skill --help":                                                       noOption + "envctl skill --help",
	"unknown option %q\n  envctl scan --help":                                                        noOption + "envctl scan --help",
	"unknown backup argument %q\n  envctl backup --help":                                             noOption + "envctl backup --help",
	"doctor takes no arguments\n  envctl doctor":                                                     "Run doctor on its own, with nothing after it.\n  envctl doctor",
	"%s expects exactly one credential name\n  envctl %s API_TOKEN":                                  "This command needs the name of one key.\n  For example: envctl %[2]s OPENAI_API_KEY",
	"peek expects exactly one credential name\n  envctl peek API_TOKEN":                              "This command needs the name of one key.\n  For example: envctl peek OPENAI_API_KEY",
	"%v\n  envctl %s API_TOKEN":                                                                      badName + "\n  For example: envctl %[2]s OPENAI_API_KEY",
	"%v\n  envctl peek API_TOKEN":                                                                    badName + "\n  For example: envctl peek OPENAI_API_KEY",
	entryUsage:                                                                                       "This command needs the name of one key. After it, you can add --scope shell or --scope command.\n  For example: envctl %[2]s OPENAI_API_KEY",
	"unknown option: " + entryUsage:                                                                  "Put the key's name first, then any options.\n  For example: envctl %[2]s OPENAI_API_KEY",
	"scope expects exactly one credential name and shell or command\n  envctl scope API_TOKEN shell": "Name one key, then say who gets it: shell or command.\n  For example: envctl scope OPENAI_API_KEY shell",
	"use --only with a comma-separated list of credential names\n  envctl %s --help":                 "After --only, put " + keyNames + "envctl %s --help",
	"--only requires valid credential names separated by commas\n  envctl %s --help":                 "After --only, put " + keyNames + "envctl %s --help",
	"%s requires valid credential names separated by commas\n  envctl restore --help":                "After %s, put " + keyNames + "envctl restore --help",
	"--only names two keys for one variable, %s\n  envctl run --help":                                "You named two keys for the variable %s, and a program can get only one of them.\n  To see examples: envctl run --help",
	"run requires a command after --\n  envctl run -- ./my-command":                                  "Say which program to start, after two dashes.\n  For example: envctl run --only OPENAI_API_KEY -- python transcribe.py",
	"backup --output requires one path\n  envctl backup --help":                                      "After --output, put one path for the backup file.\n  To see examples: envctl backup --help",
	"backup accepts --only once\n  envctl backup --help":                                             "Use --only once, and put the names of your keys after it.\n  To see examples: envctl backup --help",
	"backup --recipient requires an age recipient\n  envctl backup --help":                           "After --recipient, put an age recipient. It is a public key that starts with age1.\n  To see examples: envctl backup --help",
	"load --identity requires one path\n  envctl load --help":                                        "After --identity, put the path of one identity file, the key file that opens the backup.\n  To see examples: envctl load --help",
	"load accepts --only once\n  envctl load --help":                                                 "Use --only once, and put the names of your keys after it.\n  To see examples: envctl load --help",
	"load expects one archive path\n  envctl load --help":                                            "Name one backup file.\n  To see examples: envctl load --help",
	"restore accepts --overwrite once\n  envctl restore --help":                                      "Use --overwrite only once.\n  To see examples: envctl restore --help",
	"restore --keep requires credential names\n  envctl restore --help":                              "Use --keep once, and put the names of your keys after it.\n  To see examples: envctl restore --help",
	"restore --identity requires one path\n  envctl restore --help":                                  "After --identity, put the path of one identity file, the key file that opens the backup.\n  To see examples: envctl restore --help",
	"restore expects one archive path\n  envctl restore --help":                                      "Name one backup file.\n  To see examples: envctl restore --help",
	"bare --overwrite cannot be combined with --keep":                                                "Without names, --overwrite takes the backup's copy of every key that is different. To use --keep too, put names after --overwrite.",
	"--keep selection %s is not in the archive":                                                      "You named %s after --keep, but this backup has no key with that name.",
	"--overwrite selection %s is not in the archive":                                                 "You named %s after --overwrite, but this backup has no key with that name.",
	"%s is selected by both --overwrite and --keep":                                                  "You named %s after both --overwrite and --keep. Choose one of them.",
	"manifest accepts only --output PATH\n  envctl manifest --help":                                  "The only option here is --output, with a path after it.\n  To see examples: envctl manifest --help",
	"migrate accepts only --undo\n  envctl migrate --help":                                           "The only option here is --undo.\n  To see what it does: envctl migrate --help",
	"--agent needs agents or claude" + skillUsage:                                                    "After --agent, put agents or claude.\n  To see what each one does: envctl skill --help",
	"unknown agent %q" + skillUsage:                                                                  "After --agent, put agents or claude. envctl does not know %q.\n  To see what each one does: envctl skill --help",
	"skill --print takes no installation options\n  envctl skill --print":                            "Use --print on its own.\n  envctl skill --print",
	"invalid skill dry-run options\n  envctl skill --dry-run [--agent agents|claude]":                "With --dry-run, the only other option is --agent.\n  To see examples: envctl skill --help",
	"invalid ENVCTL_SERVICE: must match [A-Za-z0-9_-]+":                                              "The setting ENVCTL_SERVICE can have only letters, digits, _ and -.",
	"ENVCTL_TERMINAL must be auto, ghostty or terminal, got %q":                                      "The setting ENVCTL_TERMINAL can be auto, ghostty or terminal, and %q is none of these.",
	"ENVCTL_TUI must be auto, always or never":                                                       "The setting ENVCTL_TUI can be auto, always or never.",
	"cannot resolve home directory; set ENVCTL_DIR":                                                  noHome,
	"cannot resolve home directory":                                                                  noHome,
	"cannot resolve the home folder":                                                                 noHome,
	"cannot resolve home for the shell-hook check":                                                   noHome,
	"cannot locate the login Keychain":                                                               noHome,

	// Questions that nobody can answer
	"%s requires interaction in a fresh terminal window":                                             "This command opens a window for you, so it cannot run with --no-interaction.",
	"removing %s requires --yes with --no-interaction\n  envctl remove %s --yes":                     "With --no-interaction envctl asks nothing. If you want to remove the key, add --yes.\n  envctl remove %[2]s --yes",
	"skill installation requires --yes with --no-interaction\n  envctl skill --no-interaction --yes": "With --no-interaction envctl asks nothing. If you want to install the skill, add --yes.\n  envctl skill --no-interaction --yes",
	"restore requires --yes with --no-interaction":                                                   "With --no-interaction envctl asks nothing. If you want to restore the keys, add --yes.",
	"restore requires --identity with --no-interaction":                                              noPassphrase + "Use --identity, with the path of the identity file that opens this backup.",
	"load requires --identity with --no-interaction":                                                 noPassphrase + "Use --identity, with the path of the identity file that opens this backup.",
	"passphrase backup requires interaction; use --recipient with --no-interaction":                  noPassphrase + "Use --recipient, which locks the backup with a public key instead.",
	"%s requires a real terminal for passphrase entry":                                               "envctl cannot ask for the passphrase here. Run this command in your own terminal window.",
	"restore conflicts require a real terminal or explicit --overwrite/--keep":                       "Nothing was restored. This Mac and the backup differ, and envctl cannot ask you about it here. Run this in your own terminal window, or name the keys after --overwrite and --keep.",
	"scan expects at most one folder\n  envctl scan FOLDER":                                          "Name one folder. If its name has spaces, put quotes round it.\n  For example: envctl scan ~/Projects",
	"there is no folder at %s\n  envctl scan FOLDER":                                                 "There is no folder at %s.\n  For example: envctl scan ~/Projects",
	"cannot read the folder %s":                                                                      "envctl could not read the folder %s. Your Mac may not let your terminal open it: look in System Settings, under Privacy & Security.",
	"cannot resolve the current folder":                                                              "envctl could not find the folder you are in. Name a folder.\n  For example: envctl scan ~/Projects",
	"scan works on macOS only":                                                                       "This command works only on a Mac.",
	"scan is a screen for you to use in your own terminal\n  Open one and run: envctl scan FOLDER":   ownScreen + "envctl scan FOLDER",
	"the value for %s is too long to store: the limit is about 4000 characters":                      "The value for %s is too long. Your Mac's Keychain takes about 4,000 characters. Keep a longer secret in a file.",
	"cannot list the Keychain\n  envctl doctor":                                                      "envctl could not open your Keychain.\n  To find out why: envctl doctor",
	"the value for %s has more than one line and cannot be stored":                                   "The value for %s has more than one line, and envctl can save only one line.",
	"migrate works on macOS only":                                                                    "This command works only on a Mac.",
	"migrate is a screen for you to use in your own terminal\n  Open one and run: envctl migrate":    ownScreen + "envctl migrate",

	// A no, a cancel, a limit
	"removal cancelled for %s; nothing was removed":                                           "Cancelled. Nothing was removed.",
	"removal timed out for %s; nothing was removed":                                           "Time ran out. Nothing was removed.",
	"cannot display removal confirmation for %s":                                              "envctl could not show its question, so it removed nothing.",
	"skill installation cancelled":                                                            "Cancelled. Nothing was installed.",
	"restore cancelled; nothing was restored":                                                 "Cancelled. Nothing was restored.",
	"restore confirmation timed out; nothing was restored":                                    "Time ran out. Nothing was restored.",
	"restore conflict menu timed out; nothing was restored":                                   "Time ran out. Nothing was restored.",
	"cannot display restore confirmation":                                                     "envctl could not show its question, so it restored nothing.",
	"cannot display the restore conflict menu":                                                "envctl could not show its question, so it restored nothing.",
	"cannot prepare the restore conflict menu":                                                "envctl could not ask its question in this terminal, so it restored nothing. Try a new terminal window.",
	"entry cancelled for %s; nothing was stored":                                              "Cancelled. Nothing was saved.",
	"timed out waiting for entry of %s; nothing was stored":                                   "Time ran out. Nothing was saved.",
	"invalid value for %s: use printable ASCII; nothing was stored":                           "The key has a character that envctl cannot save, such as a tab or an accented letter. Nothing was saved. Copy only the key, then try again.",
	"entry for %s did not complete":                                                           "The window for %s did not finish, so nothing was saved. Try again.",
	"cannot prepare entry for %s":                                                             "envctl could not get a window ready for %s, so nothing was saved. Try again.",
	"cannot open a terminal window to enter %s: %v":                                           "envctl could not open a window for %s. %v\n  To type the key in your own terminal instead: envctl set %[1]s",
	"cannot read the entry result":                                                            "envctl could not read the window's answer, so nothing was saved. Try again.",
	"%s: %v":                                                                                  "The value for %[1]s is not one that envctl can save, so nothing was saved.",
	"peek cancelled for %s":                                                                   "Cancelled. Nothing was changed.",
	"timed out waiting for peek of %s":                                                        "Time ran out before you finished with %s.",
	"%s is too short to peek safely":                                                          "%s has fewer than 12 characters, so envctl shows none of it.",
	"peek for %s did not complete":                                                            "The window for %s did not finish. Try again.",
	"cannot prepare peek for %s":                                                              "envctl could not get a window ready for %s. Try again.",
	"cannot open a terminal window to peek %s: %v":                                            "envctl could not open a window for %s. %v",
	"cannot prepare terminal passphrase entry":                                                "envctl could not ask for the passphrase in this terminal. Try a new terminal window.",
	"cannot display the passphrase prompt":                                                    "envctl could not ask for the passphrase in this terminal. Try a new terminal window.",
	"cannot restore the terminal after passphrase entry":                                      "envctl could not put this terminal back as it was. Open a new one.",
	"passphrase must not be empty":                                                            "You typed no passphrase, and a backup needs one.",
	"cannot use the supplied passphrase":                                                      "envctl cannot use that passphrase.",
	"%v; nothing was copied and no file was changed":                                          "%v Nothing was copied and no file was changed.",
	"%s; no line was removed\n  Your keys are still in your files. Run again: envctl migrate": "%s No line was removed.\n  Your keys are still in your files. To try again: envctl migrate",

	// envctl's list and the Keychain
	"%s is not in the names index":                                                              "envctl has no key named %s.\n  To see the names: envctl list",
	"%s already exists; use envctl scope %s %s":                                                 "%s is already saved, so envctl changed nothing.\n  To change who gets it: envctl scope %s %s\n  To replace its value: envctl set %[1]s",
	"%s changed in the Keychain while envctl was running":                                       "Something changed %s in your Keychain while envctl was running, so envctl left it alone. Try again.",
	"index lock unavailable":                                                                    busyList,
	"cannot read %s: index lock unavailable":                                                    "envctl did not read %s. " + busyList,
	"cannot store %s: %v":                                                                       "envctl did not save %s. %v",
	"cannot store %s: security -i exited %d":                                                    "macOS could not save %s in your Keychain (code %d).",
	"cannot store %s: security -i failed":                                                       "macOS could not save %s in your Keychain.",
	"cannot read %s from the Keychain":                                                          "envctl could not read %s from your Keychain.\n  To find out why: envctl doctor",
	"cannot confirm removal of %s from the Keychain":                                            "envctl could not check that %s is gone from your Keychain.\n  To check your keys: envctl doctor",
	"cannot delete %s from the Keychain":                                                        "envctl could not remove %s from your Keychain.\n  To find out why: envctl doctor",
	"invalid names index record on line %d":                                                     "Line %d of envctl's list of names is damaged, so envctl cannot use the list." + theList + " Correct that line, and do not delete it.\n  The first line has to be envctl-index v1. Each other line has a key's name, a space, and then export for Shell or hidden for Command." + thenDoctor,
	"duplicate name in the names index on line %d":                                              "Line %d of envctl's list of names repeats a name, so envctl cannot use the list." + theList + " Delete that line." + thenDoctor,
	"cannot read the names index":                                                               "envctl could not read its list of names. " + ownFolder,
	"cannot write the names index":                                                              "envctl could not write its list of names. " + ownFolder,
	"cannot create the state directory":                                                         "envctl could not make its own folder. " + ownFolder,
	"cannot secure the state directory":                                                         "envctl could not make its own folder private. " + ownFolder,
	"%s was removed or its scope changed during entry; try again":                               "Another command removed %s, or changed who gets it, while you typed. Nothing was saved. Try again.",
	"%s remains indexed; could not confirm Keychain removal":                                    "envctl could not check that %s is gone from your Keychain, so the name stays in its list.\n  To check your keys: envctl doctor",
	"%s has no index entry; could not confirm Keychain removal":                                 "envctl does not list %s, and could not check that it is gone from your Keychain.\n  To check your keys: envctl doctor",
	"%s is absent from the Keychain; could not update the names index":                          "%s is gone from your Keychain, but envctl could not take the name off its list.\n  To check your keys: envctl doctor",
	"%s for %s; the new Keychain item was removed":                                              "envctl could not save %[2]s. Your Keychain is as it was before.",
	"%s for %s; the previous Keychain value was restored":                                       "envctl could not save %[2]s. Your Keychain has its old value again.",
	"%s for %s and the Keychain restore also failed; the Keychain and the index might disagree": "envctl could not save %[2]s, and could not undo its change to your Keychain.\n  To type the key again: envctl set %[2]s\n  To check your keys: envctl doctor",
	"cannot execute the Keychain inventory":                                                     "envctl could not start /usr/bin/security, the program on your Mac that reads your Keychain.",
	"Keychain inventory returned an invalid account name":                                       "Your Keychain has an envctl item with a name that envctl cannot use.\n  To look at it, open Keychain Access and search for envctl.",
	"Keychain inventory returned a duplicate account name":                                      "Your Keychain has two envctl items with the same name.\n  Open Keychain Access, search for envctl and delete the one you do not need.",
	"cannot obtain a consistent doctor snapshot":                                                "Your keys changed while envctl checked them. Try again.",
	"cannot execute envctl on PATH":                                                             "envctl could not start the envctl that your shell finds. Run command -v envctl to see where that one is.",
	"cannot read the shell export hook":                                                         "envctl could not read ~/.zshrc. Check that your account can open it.",
	"cannot mask the program's output; it was not started":                                      "envctl could not get ready to hide your keys in the program's output, so it did not start the program. Try again.",
	"cannot start the child command; check the executable path":                                 "envctl could not start the program. Check its name and its path.",
	"cannot write manifest; the previous output was left unchanged":                             "envctl could not write the file there. " + samePlace,

	// Backups
	"cannot back up an empty names index":                                                  "You have no keys to back up.\n  To save one: envctl set NAME",
	"cannot resolve the default backup directory":                                          "envctl could not find your home folder, because HOME is not set. Choose a place for the backup with --output.",
	"cannot create the default backup directory; no archive or stamp was written":          "envctl could not make your Documents folder, so it saved no backup. Choose another place with --output.",
	"cannot write backup archive; the previous output and stamp were left unchanged":       "envctl could not save the backup there. " + samePlace,
	"backup archive completed at %s but its coverage stamp could not be written":           "The backup is saved at %s, but envctl could not make a note of it. So envctl may still tell you to make one.",
	"restore finished with %d failed items; the backup stamp was not written":              "A key that was not restored may still have changed. Restore the backup again to put that right.",
	"restored items were verified but the backup coverage stamp could not be written":      "Your keys are restored, but envctl could not make a note of it. So envctl may still tell you to make a backup.",
	"unresolved restore conflicts: %s":                                                     "Nothing was restored, because this Mac and the backup differ on these keys: %s. Choose for each one.\n  --keep NAME keeps the key on this Mac.\n  --overwrite NAME takes the key from the backup.",
	"cannot read archive":                                                                  "envctl could not read the backup file. Check its path, and that your account can open it.",
	"cannot read the archive modification time":                                            "envctl could not read the date of the backup file.",
	"cannot decrypt archive; check the passphrase or identity and archive integrity":       "The backup did not open. The passphrase or the identity file may be the wrong one, or the backup file is damaged.",
	"cannot decrypt archive; the ciphertext is damaged":                                    "The backup did not open, because the file is damaged. " + otherCopy,
	"cannot initialise archive encryption":                                                 "envctl could not encrypt the backup, so it saved none.",
	"cannot encrypt archive":                                                               "envctl could not encrypt the backup, so it saved none.",
	"cannot finish archive encryption":                                                     "envctl could not encrypt the backup, so it saved none.",
	"cannot read the identity file":                                                        "envctl could not read the identity file. Check its path, and that your account can open it.",
	"invalid age recipient":                                                                "That is not an age recipient. One is a public key that starts with age1.",
	"invalid identity file":                                                                "That file has no age identity in it. Use the key file that was made together with the recipient.",
	"post-quantum and classic age recipients cannot be mixed in one archive; use one kind": "One backup can use classic recipients (age1) or post-quantum ones (age1pq1), but not both.",
	"archive contains no credentials":                                                      "This backup has no keys in it.",
	"archive is empty or lacks its final newline":                                          "This backup is empty or cut short. " + otherCopy,
	"unsupported archive format":                                                           "This file is not a backup that envctl can read.",
	"invalid archive creation timestamp":                                                   "This backup is damaged. Its date is wrong. " + otherCopy,
	"archive creation timestamp is required":                                               "envctl has no date to put in the backup.",
	"invalid archive record on line %d":                                                    "This backup is damaged on line %d. " + otherCopy,
	"invalid archive value encoding on line %d":                                            "This backup is damaged on line %d. " + otherCopy,
	"invalid archive name at record %d":                                                    "This backup is damaged. Name %d in it is not a key's name. " + otherCopy,
	"invalid archive policy for %s":                                                        "This backup is damaged. It does not say who gets %s. " + otherCopy,
	"invalid archive value for %s":                                                         "This backup is damaged. Its value for %s is not a key. " + otherCopy,
	"duplicate archive name %s":                                                            "This backup is damaged. It has %s twice. " + otherCopy,

	// The skill
	"cannot recheck skill target %s":                                                                          "envctl could not look at %s. Check that your account can open it.",
	"cannot inspect skill target %s":                                                                          "envctl could not look at %s. Check that your account can open it.",
	"cannot install skill target %s":                                                                          "envctl could not install the skill at %s. Check that your account can write there.",
	"cannot install skill target %s; prior target restored at %s":                                             "envctl could not install the skill at %[1]s, and put back what was there before.",
	"cannot install skill target %s; rollback failed; prior target preserved at %s":                           "envctl could not install the skill at %s, and could not put back what was there before. That is safe at %s.",
	"skill target changed since the installation plan: %s\n  create a fresh plan with envctl skill --dry-run": changedPlace,
	"skill target changed since the installation plan: %s\n  create a fresh plan with envctl skill --dry-run\n  foreign content requires explicit --force after review": changedPlace + "\n  Look at what is there before you use --force.",
}

const (
	noOption     = "This command has no option %q.\n  To see its options: "
	keyNames     = "the names of your keys with commas between them, such as OPENAI_API_KEY,GITHUB_TOKEN.\n  To see examples: "
	badName      = "A key's name can have letters, digits and _, and cannot start with a digit."
	noHome       = "envctl could not find your home folder, because HOME is not set. Set it, then try again."
	noPassphrase = "With --no-interaction envctl cannot ask for a passphrase. "
	ownScreen    = "You choose the keys yourself here, so this command runs only in your own terminal window.\n  Open one and run: "
	busyList     = "Another envctl command may still be running, so this one stopped. Wait a moment, then try again."
	theList      = "\n  The list is the file called names in envctl's folder, ~/.config/envctl unless you chose another."
	thenDoctor   = "\n  Then check your keys: envctl doctor"
	ownFolder    = "Check that your account can use that folder, ~/.config/envctl unless you chose another."
	samePlace    = "If a file was there before, it is unchanged. Choose another place with --output."
	otherCopy    = "Use another copy of it."
	changedPlace = "Something changed at %s after envctl showed its plan, so envctl left it alone.\n  To see a new plan: envctl skill --dry-run"
)

// attended turns an error into what a screen says: a sentence and its details. Saying no is not a
// failure, so a cancel gets the plain mark.
func attended(err error) (render.MessageKind, string, []string) {
	kind, text := render.Fail, sentence(err)
	if strings.HasPrefix(text, "Cancelled.") {
		kind = render.Info
	}
	lines := strings.Split(text, "\n")
	for i := range lines {
		lines[i] = strings.TrimSpace(lines[i])
	}
	return kind, lines[0], lines[1:]
}

func sentence(err error) string {
	var known *exit.Error
	if !errors.As(err, &known) {
		return finish(tilde(err.Error()))
	}
	words, own := said[known.Format]
	switch {
	case known.Said:
		words = known.Format
	case !own:
		words = reword(known.Format)
	}
	if !strings.Contains(words, "%") {
		return words
	}
	args := make([]any, len(known.Args))
	for i, arg := range known.Args {
		switch arg := arg.(type) {
		case string:
			args[i] = verbatim(tilde(arg))
		case exit.List:
			items := make([]string, len(arg))
			for j, item := range arg {
				items[j] = render.Whole(tilde(item))
			}
			args[i] = strings.Join(items, ", ")
		case exit.Inner:
			args[i] = firstLine(sentence(arg.Err))
		case error:
			args[i] = firstLine(sentence(arg))
		default:
			args[i] = arg
		}
	}
	return fmt.Sprintf(words, args...)
}

func firstLine(text string) string { return strings.SplitN(text, "\n", 2)[0] }

// verbatim is a name or a path, which a line never breaks and envctl never alters.
type verbatim string

func (v verbatim) Format(f fmt.State, verb rune) {
	text := string(v)
	if verb == 'q' {
		text = strconv.Quote(text)
	}
	fmt.Fprint(f, render.Whole(text))
}

var plainWords = []struct {
	pattern *regexp.Regexp
	word    string
}{
	{regexp.MustCompile(`\bcredential`), "key"},
	{regexp.MustCompile(`\barchive`), "backup"},
	{regexp.MustCompile(`\bthe names index\b|\bnames index\b|\bthe index\b`), "envctl's list"},
}

// reword gives a message without an entry its everyday words, a capital and a full stop. It sees the
// format alone, so a key called my_archive keeps its name.
func reword(format string) string {
	for _, swap := range plainWords {
		format = swap.pattern.ReplaceAllString(format, swap.word)
	}
	lines := strings.Split(format, "\n")
	for i, line := range lines {
		line = strings.TrimSpace(line)
		if i > 0 && strings.HasPrefix(line, "envctl ") {
			continue // a command to copy
		}
		parts := strings.Split(line, "; ")
		for j := range parts {
			parts[j] = finish(parts[j])
		}
		lines[i] = strings.Join(parts, " ")
	}
	return strings.Join(lines, "\n")
}

func finish(text string) string {
	first, size := utf8.DecodeRuneInString(text)
	if size > 0 && !strings.HasPrefix(text, "envctl ") {
		text = string(unicode.ToUpper(first)) + text[size:]
	}
	if text != "" && !strings.HasSuffix(text, "%v") && !strings.ContainsAny(text[len(text)-1:], ".?!") { // a quoted error ends itself
		text += "."
	}
	return text
}

// tilde shows paths in the home folder as ~.
func tilde(text string) string {
	home, err := os.UserHomeDir()
	if err != nil || home == "" || home == "/" {
		return text
	}
	return regexp.MustCompile(`(^|[\s"'])`+regexp.QuoteMeta(home)+`(/|$)`).ReplaceAllString(text, "${1}~${2}")
}

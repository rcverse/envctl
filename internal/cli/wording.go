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
	"unknown command %q\n  envctl --help":                                                            "%q is not an envctl command.\n  envctl --help",
	"unknown command %q\n  Did you mean envctl %s?\n  envctl --help":                                 "%q is not an envctl command.\n  Did you mean envctl %s?\n  envctl --help",
	"unknown option %q\n  envctl list\n  envctl list --help":                                         "%q is not an option here.\n  envctl list --help",
	"unknown option %q\n  envctl %s API_TOKEN":                                                       "%q is not an option here.\n  envctl %s --help",
	"unknown option %q\n  envctl peek API_TOKEN":                                                     "%q is not an option here.\n  envctl peek --help",
	"unknown option %q\n  envctl skill --help":                                                       "%q is not an option here.\n  envctl skill --help",
	"unknown backup argument %q\n  envctl backup --help":                                             "%q is not an option here.\n  envctl backup --help",
	"doctor takes no arguments\n  envctl doctor":                                                     "Use doctor on its own.\n  envctl doctor",
	"%s expects exactly one credential name\n  envctl %s API_TOKEN":                                  "Name one key.\n  envctl %[2]s API_TOKEN",
	"peek expects exactly one credential name\n  envctl peek API_TOKEN":                              "Name one key.\n  envctl peek API_TOKEN",
	"%v\n  envctl %s API_TOKEN":                                                                      badName + "\n  envctl %[2]s API_TOKEN",
	"%v\n  envctl peek API_TOKEN":                                                                    badName + "\n  envctl peek API_TOKEN",
	entryUsage:                                                                                       "Name one key. Its scope can follow: --scope shell or --scope command.\n  envctl %[2]s API_TOKEN",
	"unknown option: " + entryUsage:                                                                  "Put the key's name first, then its options.\n  envctl %[2]s API_TOKEN",
	"scope expects exactly one credential name and shell or command\n  envctl scope API_TOKEN shell": "Name one key, then shell or command.\n  envctl scope API_TOKEN shell",
	"use --only with a comma-separated list of credential names\n  envctl %s --help":                 "Give --only the keys' names, with commas between them.\n  envctl %s --help",
	"--only requires valid credential names separated by commas\n  envctl %s --help":                 "Give --only the keys' names, with commas between them.\n  envctl %s --help",
	"--only names two keys for one variable, %s\n  envctl run --help":                                "Two keys were named for %s, and a program can have one.\n  envctl run --help",
	"run requires a command after --\n  envctl run -- ./my-command":                                  "Say which program to run, after two dashes.\n  envctl run -- ./my-command",
	"backup --output requires one path\n  envctl backup --help":                                      "Give --output one path.\n  envctl backup --help",
	"backup accepts --only once\n  envctl backup --help":                                             "Give --only once.\n  envctl backup --help",
	"backup --recipient requires an age recipient\n  envctl backup --help":                           "Give --recipient an age recipient.\n  envctl backup --help",
	"load --identity requires one path\n  envctl load --help":                                        "Give --identity one path.\n  envctl load --help",
	"load accepts --only once\n  envctl load --help":                                                 "Give --only once.\n  envctl load --help",
	"load expects one archive path\n  envctl load --help":                                            "Name one backup file.\n  envctl load --help",
	"%s requires valid credential names separated by commas\n  envctl restore --help":                "Give %s the keys' names, with commas between them.\n  envctl restore --help",
	"restore accepts --overwrite once\n  envctl restore --help":                                      "Give --overwrite once.\n  envctl restore --help",
	"restore --keep requires credential names\n  envctl restore --help":                              "Give --keep once, with the keys' names.\n  envctl restore --help",
	"restore --identity requires one path\n  envctl restore --help":                                  "Give --identity one path.\n  envctl restore --help",
	"restore expects one archive path\n  envctl restore --help":                                      "Name one backup file.\n  envctl restore --help",
	"bare --overwrite cannot be combined with --keep":                                                "With --keep, name the keys for --overwrite too.",
	"--keep selection %s is not in the archive":                                                      "%s, which you named with --keep, is not in this backup.",
	"--overwrite selection %s is not in the archive":                                                 "%s, which you named with --overwrite, is not in this backup.",
	"%s is selected by both --overwrite and --keep":                                                  "%s is named with both --overwrite and --keep. Choose one.",
	"manifest accepts only --output PATH\n  envctl manifest --help":                                  "The only option here is --output PATH.\n  envctl manifest --help",
	"migrate accepts only --undo\n  envctl migrate --help":                                           "The only option here is --undo.\n  envctl migrate --help",
	"--agent needs agents or claude" + skillUsage:                                                    "Give --agent one of two names: agents or claude.\n  envctl skill --help",
	"unknown agent %q" + skillUsage:                                                                  "%q is not an agent envctl knows. Use agents or claude.\n  envctl skill --help",
	"skill --print takes no installation options\n  envctl skill --print":                            "Use --print on its own.\n  envctl skill --print",
	"invalid skill dry-run options\n  envctl skill --dry-run [--agent agents|claude]":                "With --dry-run, the only other option is --agent.\n  envctl skill --help",
	"invalid ENVCTL_SERVICE: must match [A-Za-z0-9_-]+":                                              "ENVCTL_SERVICE can hold only letters, digits, _ and -.",
	"cannot resolve home directory; set ENVCTL_DIR":                                                  "Your home folder could not be found. Set ENVCTL_DIR.",
	"cannot resolve home directory":                                                                  noHome,
	"cannot resolve the home folder":                                                                 noHome,
	"cannot resolve home for the shell-hook check":                                                   noHome,

	// Questions that nobody can answer
	"%s requires interaction in a fresh terminal window":                                             "This opens a window for you, so it cannot run with --no-interaction.",
	"removing %s requires --yes with --no-interaction\n  envctl remove %s --yes":                     "With --no-interaction, say yes in the command.\n  envctl remove %[2]s --yes",
	"skill installation requires --yes with --no-interaction\n  envctl skill --no-interaction --yes": "With --no-interaction, say yes in the command.\n  envctl skill --no-interaction --yes",
	"restore requires --yes with --no-interaction":                                                   "With --no-interaction, restore needs --yes.",
	"restore requires --identity with --no-interaction":                                              "With --no-interaction, restore needs --identity.",
	"load requires --identity with --no-interaction":                                                 "With --no-interaction, load needs --identity.",
	"passphrase backup requires interaction; use --recipient with --no-interaction":                  "With --no-interaction, backup needs --recipient. You type a passphrase yourself.",
	"%s requires a real terminal for passphrase entry":                                               "You type the passphrase in a terminal window, and this is not one.",
	"restore conflicts require a real terminal or explicit --overwrite/--keep":                       "Some keys differ, and you choose between them in a terminal window. Or name them with --overwrite and --keep.",
	"scan expects at most one folder\n  envctl scan FOLDER":                                          "Name one folder.\n  envctl scan FOLDER",
	"unknown option %q\n  envctl scan --help":                                                        "%q is not an option here.\n  envctl scan --help",
	"scan works on macOS only":                                                                       "This command works only on macOS.",
	"scan is a screen for you to use in your own terminal\n  Open one and run: envctl scan FOLDER":   "This is a screen for you to use in your own terminal.\n  Open one and run: envctl scan FOLDER",
	"the value for %s is too long to store: the limit is about 4000 characters":                      "The value for %s is too long. Your Keychain takes about 4,000 characters.",
	"cannot list the Keychain\n  envctl doctor":                                                      "Your Keychain could not be opened.\n  envctl doctor",
	"the value for %s has more than one line and cannot be stored":                                   "The value for %s has more than one line. A key is a single line.",
	"migrate works on macOS only":                                                                    "This command works only on macOS.",
	"migrate is a screen for you to use in your own terminal\n  Open one and run: envctl migrate":    "This is a screen for you to use in your own terminal.\n  Open one and run: envctl migrate",

	// A no, a cancel, a limit
	"removal cancelled for %s; nothing was removed":                                           "Cancelled. Nothing was removed.",
	"removal timed out for %s; nothing was removed":                                           "Time ran out. Nothing was removed.",
	"cannot display removal confirmation for %s":                                              "The question could not be shown. Nothing was removed.",
	"skill installation cancelled":                                                            "Cancelled. Nothing was installed.",
	"restore cancelled; nothing was restored":                                                 "Cancelled. Nothing was restored.",
	"restore confirmation timed out; nothing was restored":                                    "Time ran out. Nothing was restored.",
	"restore conflict menu timed out; nothing was restored":                                   "Time ran out. Nothing was restored.",
	"cannot display restore confirmation":                                                     "The question could not be shown. Nothing was restored.",
	"cannot display the restore conflict menu":                                                "The question could not be shown. Nothing was restored.",
	"cannot prepare the restore conflict menu":                                                "This terminal could not be prepared for a question. Nothing was restored.",
	"entry cancelled for %s; nothing was stored":                                              "Cancelled. Nothing was saved.",
	"timed out waiting for entry of %s; nothing was stored":                                   "Time ran out. Nothing was saved.",
	"invalid value for %s: use printable ASCII; nothing was stored":                           "The value had a character envctl does not take, such as a tab or an accent. Nothing was saved.",
	"entry for %s did not complete":                                                           "The window for %s did not finish. Nothing was saved.",
	"cannot prepare entry for %s":                                                             "The window for %s could not be prepared. Nothing was saved.",
	"cannot open a terminal window to enter %s: %v":                                           "No window opened for %s. %v",
	"cannot read the entry result":                                                            "The window's answer could not be read. Nothing was saved.",
	"%s: %v":                                                                                  "The value for %[1]s is not one envctl can keep. Nothing was saved.",
	"peek cancelled for %s":                                                                   "Cancelled. Nothing was changed.",
	"timed out waiting for peek of %s":                                                        "Time ran out before you finished with %s.",
	"%s is too short to peek safely":                                                          "%s is too short to show any of it safely.",
	"peek for %s did not complete":                                                            "The window for %s did not finish.",
	"cannot prepare peek for %s":                                                              "The window for %s could not be prepared.",
	"cannot open a terminal window to peek %s: %v":                                            "No window opened for %s. %v",
	"cannot prepare terminal passphrase entry":                                                "This terminal could not be prepared for a passphrase.",
	"cannot restore the terminal after passphrase entry":                                      "The terminal could not be put back as it was. Open a new window.",
	"passphrase must not be empty":                                                            "The passphrase cannot be empty.",
	"cannot use the supplied passphrase":                                                      "That passphrase cannot be used.",
	"%v; nothing was copied and no file was changed":                                          "%v Nothing was copied and no file was changed.",
	"%s; no line was removed\n  Your keys are still in your files. Run again: envctl migrate": "%s No line was removed.\n  Your keys are still in your files. Run again: envctl migrate",

	// envctl's list and the Keychain
	"%s is not in the names index":                                                              "%s is not in envctl's list.\n  To see the names: envctl list",
	"%s already exists; use envctl scope %s %s":                                                 "%s is already saved.\n  To change its scope: envctl scope %s %s",
	"index lock unavailable":                                                                    busyList,
	"cannot read %s: index lock unavailable":                                                    "%s could not be read. " + busyList,
	"cannot store %s: %v":                                                                       "%s could not be saved. %v",
	"cannot store %s: security -i exited %d":                                                    "Your Keychain did not take %s (code %d).",
	"cannot store %s: security -i failed":                                                       "Your Keychain did not take %s.",
	"cannot read %s from the Keychain":                                                          "%s could not be read from your Keychain.",
	"cannot confirm removal of %s from the Keychain":                                            "The removal of %s from your Keychain could not be confirmed.",
	"cannot delete %s from the Keychain":                                                        "%s could not be removed from your Keychain.",
	"invalid names index record on line %d":                                                     "Line %d of envctl's list is not valid.\n  To check your keys: envctl doctor",
	"duplicate name in the names index on line %d":                                              "Line %d of envctl's list repeats a name.\n  To check your keys: envctl doctor",
	"cannot create the state directory":                                                         "The folder for envctl's list could not be made.",
	"cannot secure the state directory":                                                         "The folder for envctl's list could not be made private.",
	"%s was removed or its scope changed during entry; try again":                               "%s was removed or changed scope while you typed. Nothing was saved. Try again.",
	"%s remains indexed; could not confirm Keychain removal":                                    "%s is still in envctl's list, because its removal from your Keychain could not be confirmed.",
	"%s has no index entry; could not confirm Keychain removal":                                 "%s is not in envctl's list, and its removal from your Keychain could not be confirmed.",
	"%s is absent from the Keychain; could not update the names index":                          "%s is not in your Keychain, but envctl's list could not be updated.\n  To check your keys: envctl doctor",
	"%s for %s; the new Keychain item was removed":                                              "%[2]s could not be saved. Your Keychain is as it was.",
	"%s for %s; the previous Keychain value was restored":                                       "%[2]s could not be saved. Your Keychain has its old value again.",
	"%s for %s and the Keychain restore also failed; the Keychain and the index might disagree": "%[2]s could not be saved, and your Keychain could not be put back as it was. It and envctl's list may differ.\n  To check your keys: envctl doctor",
	"cannot locate the login Keychain":                                                          "Your login Keychain could not be found.",
	"cannot execute the Keychain inventory":                                                     "The names in your Keychain could not be listed.",
	"Keychain inventory returned an invalid account name":                                       "Your Keychain holds an envctl item whose name is not valid.",
	"Keychain inventory returned a duplicate account name":                                      "Your Keychain holds two envctl items with the same name.",
	"cannot obtain a consistent doctor snapshot":                                                "Your keys changed during the check. Try again.",
	"cannot execute envctl on PATH":                                                             "The envctl that your shell finds could not be started.",
	"cannot read the shell export hook":                                                         "Your ~/.zshrc could not be read.",
	"cannot mask the program's output; it was not started":                                      "The program was not started, because envctl could not get ready to mask its output.",
	"cannot start the child command; check the executable path":                                 "The program could not be started. Check its path.",
	"cannot write manifest; the previous output was left unchanged":                             "The list could not be written. A file that was there before is unchanged.",

	// Backups
	"cannot back up an empty names index":                                                  "There are no keys to back up.\n  To save one: envctl set NAME",
	"cannot resolve the default backup directory":                                          "Your home folder could not be found. Choose a place with --output.",
	"cannot create the default backup directory; no archive or stamp was written":          "Your Documents folder could not be made. No backup was saved.",
	"cannot write backup archive; the previous output and stamp were left unchanged":       "The backup could not be saved there. A file that was there before is unchanged.",
	"backup archive completed at %s but its coverage stamp could not be written":           "The backup is saved at %s, but envctl could not note what it covers.",
	"restore finished with %d failed items; the backup stamp was not written":              "A key that failed may already have changed. envctl did not note this backup as a match for your keys.",
	"restored items were verified but the backup coverage stamp could not be written":      "Your keys are restored, but envctl could not note that this backup matches them.",
	"unresolved restore conflicts: %s":                                                     "Say which to keep for these: %s.\n  --keep NAME keeps this Mac's.\n  --overwrite NAME uses the backup's.",
	"cannot read archive":                                                                  "The backup file could not be read.",
	"cannot read the archive modification time":                                            "The backup file's date could not be read.",
	"cannot decrypt archive; check the passphrase or identity and archive integrity":       "The backup did not open. Check the passphrase or identity, and that the file is complete.",
	"cannot decrypt archive; the ciphertext is damaged":                                    "The backup did not open, because the file is damaged.",
	"cannot initialise archive encryption":                                                 "The backup could not be encrypted.",
	"cannot encrypt archive":                                                               "The backup could not be encrypted.",
	"cannot finish archive encryption":                                                     "The backup could not be encrypted.",
	"invalid age recipient":                                                                "That is not an age recipient. One starts with age1.",
	"invalid identity file":                                                                "That file does not hold an age identity.",
	"post-quantum and classic age recipients cannot be mixed in one archive; use one kind": "One backup takes one kind of recipient, classic or post-quantum.",
	"archive contains no credentials":                                                      "This backup holds no keys.",
	"archive is empty or lacks its final newline":                                          "This backup is empty or cut short.",
	"unsupported archive format":                                                           "This is not a backup that envctl can read.",
	"invalid archive creation timestamp":                                                   "This backup is damaged. Its date is not valid.",
	"archive creation timestamp is required":                                               "The backup has no date.",
	"invalid archive record on line %d":                                                    "This backup is damaged. Line %d is not valid.",
	"invalid archive value encoding on line %d":                                            "This backup is damaged. The value on line %d is not valid.",
	"invalid archive name at record %d":                                                    "This backup is damaged. Name %d in it is not valid.",
	"invalid archive policy for %s":                                                        "This backup is damaged. The scope of %s is not valid.",
	"invalid archive value for %s":                                                         "This backup is damaged. The value of %s is not valid.",
	"duplicate archive name %s":                                                            "This backup is damaged. It holds %s twice.",

	// The skill
	"cannot recheck skill target %s":                                                                          "Cannot check %s.",
	"cannot inspect skill target %s":                                                                          "Cannot check %s.",
	"cannot install skill target %s":                                                                          "The skill could not be installed at %s.",
	"cannot install skill target %s; prior target restored at %s":                                             "The skill could not be installed at %[1]s. What was there before is back.",
	"cannot install skill target %s; rollback failed; prior target preserved at %s":                           "The skill could not be installed at %s, and what was there could not be put back. It is kept at %s.",
	"skill target changed since the installation plan: %s\n  create a fresh plan with envctl skill --dry-run": "Something changed at %s after the plan was shown, so envctl left it alone.\n  To see a new plan: envctl skill --dry-run",
	"skill target changed since the installation plan: %s\n  create a fresh plan with envctl skill --dry-run\n  foreign content requires explicit --force after review": "Something changed at %s after the plan was shown, so envctl left it alone.\n  To see a new plan: envctl skill --dry-run\n  Look at what is there before you use --force.",
}

const (
	badName  = "A key's name holds letters, digits and _, and does not start with a digit."
	noHome   = "Your home folder could not be found."
	busyList = "The file that guards envctl's list is busy or cannot be opened. Try again in a moment."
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

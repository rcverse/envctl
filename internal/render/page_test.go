package render

import (
	"bytes"
	"fmt"
	"regexp"
	"strings"
	"testing"
)

var colourCodes = regexp.MustCompile("\x1b\\[[0-9;]*m")

func wide(columns int) func() int { return func() int { return columns } }

func pageAt(columns int) (*bytes.Buffer, Page) {
	var out bytes.Buffer
	return &out, NewPage(&out, always(None), wide(columns))
}

func wantPage(t *testing.T, out *bytes.Buffer, want string) {
	t.Helper()
	if got := out.String(); got != want {
		t.Errorf("page =\n%s\nwant\n%s", got, want)
	}
}

// pressEnter does what the terminal does when the user presses Enter.
func pressEnter(p Page) {
	fmt.Fprintln(p.w)
	p.Ended()
}

// madeUpRun draws a restore, told by several callers that each believe they come first.
func madeUpRun(p Page) {
	p.Title("restore", "Restore a backup")
	p.Field("Passphrase")
	pressEnter(p)
	p.Title("restore", "Restore a backup")
	p.Message(Info, "4 keys in this backup. 1 is new here, 1 is the same, 2 are different.", "Keychain service: envctl")
	p.Heading("▤", "In the backup", "")
	p.Rows(
		Row{Cells: []string{"OPENAI_API_KEY", "◆ Shell", "new on this Mac"}, Tone: OK},
		Row{Cells: []string{"DEPLOY_TOKEN", "◇ Command", "a different value from the one here"}, Tone: Warn},
	)
	p.Heading("?", "Which do you want?", "Enter/k This Mac's (default)   o The backup's   q Cancel")
	p.Choice("DEPLOY_TOKEN", 12)
	p.Answer("the backup's")
	p.Question("Restore these keys?")
	p.Answer("y")
	p.Title("error", "")
	p.Message(OK, "Restored. 1 key added, 1 replaced.")
	p.Message(Warn, "Your last backup no longer matches your keys.", "To make a new one: envctl backup")
}

func TestPageKeepsOneTitleOneGridAndSingleBlankLines(t *testing.T) {
	out, p := pageAt(80)
	madeUpRun(p)
	wantPage(t, out, `✦ ENVCTL / RESTORE
  Restore a backup
  ✎ Passphrase: 
  • 4 keys in this backup. 1 is new here, 1 is the same, 2 are different.
    Keychain service: envctl

▤ In the backup
  OPENAI_API_KEY   ◆ Shell     new on this Mac
  DEPLOY_TOKEN     ◇ Command   a different value from the one here

? Which do you want?   Enter/k This Mac's (default)   o The backup's   q Cancel
  DEPLOY_TOKEN   the backup's
  ? Restore these keys? [y/N] y
  ✓ Restored. 1 key added, 1 replaced.
  ⚠ Your last backup no longer matches your keys.
    To make a new one: envctl backup
`)
}

func TestPageInANarrowWindow(t *testing.T) {
	out, p := pageAt(44)
	madeUpRun(p)
	wantPage(t, out, `✦ ENVCTL / RESTORE
  Restore a backup
  ✎ Passphrase: 
  • 4 keys in this backup. 1 is new here, 1
    is the same, 2 are different.
    Keychain service: envctl

▤ In the backup
  OPENAI_API_KEY   ◆ Shell
    new on this Mac
  DEPLOY_TOKEN     ◇ Command
    a different value from the one here

? Which do you want?
  Enter/k This Mac's (default)
  o The backup's   q Cancel
  DEPLOY_TOKEN   the backup's
  ? Restore these keys? [y/N] y
  ✓ Restored. 1 key added, 1 replaced.
  ⚠ Your last backup no longer matches your
    keys.
    To make a new one: envctl backup
`)
}

func TestPageEndsAnUnfinishedLineFirst(t *testing.T) {
	out, p := pageAt(80)
	p.Title("remove", "Remove a key")
	p.Question("Remove API_TOKEN?")
	p.Title("error", "")
	p.Message(Fail, "Time ran out. Nothing was removed.")
	wantPage(t, out, `✦ ENVCTL / REMOVE
  Remove a key
  ? Remove API_TOKEN? [y/N] 
  ✗ Time ran out. Nothing was removed.
`)
}

func TestPageKeepsPromptsTogether(t *testing.T) {
	out, p := pageAt(80)
	p.Title("backup", "Make an encrypted backup")
	p.Field("Passphrase")
	pressEnter(p)
	p.Field("Type it again")
	p.Message(Fail, "The two did not match.")
	wantPage(t, out, `✦ ENVCTL / BACKUP
  Make an encrypted backup
  ✎ Passphrase: 
  ✎ Type it again: 
  ✗ The two did not match.
`)
}

func TestPageOpensWithAnError(t *testing.T) {
	out, p := pageAt(80)
	p.Title("error", "")
	p.Message(Fail, `"lsit" is not an envctl command.`, "envctl --help")
	wantPage(t, out, `✦ ENVCTL / ERROR
  ✗ "lsit" is not an envctl command.
    envctl --help
`)
}

func TestPageIsSharedByBothStreams(t *testing.T) {
	var stdout, stderr bytes.Buffer
	p := NewPage(&stdout, always(None), wide(80))
	p.Title("set", "Save a key")
	e := p.On(&stderr)
	e.Title("error", "")
	e.Message(Fail, "Nothing was saved.")
	wantPage(t, &stdout, "✦ ENVCTL / SET\n  Save a key\n")
	wantPage(t, &stderr, "  ✗ Nothing was saved.\n")
}

func TestPageGivesOnlyASectionAGap(t *testing.T) {
	out, p := pageAt(80)
	p.Gap()
	p.Title("", "3 keys saved on this Mac")
	p.Message(Warn, "One.")
	p.Heading("→", "Next", "")
	p.Text("Save a key")
	p.Onward()
	p.Text("Give the key a name.")
	p.Field("Name")
	pressEnter(p)
	p.Title("set", "Save a key")
	p.Message(OK, "Saved A.")
	p.Title("set", "Save a key")
	p.Gap()
	p.Gap()
	p.Message(Info, "After a program's own output.")
	wantPage(t, out, `✦ ENVCTL
  3 keys saved on this Mac
  ⚠ One.

→ Next
  Save a key

  Give the key a name.
  ✎ Name: 

  Save a key
  ✓ Saved A.

  • After a program's own output.
`)
}

func TestPageNeverBreaksACommandOrAWholeText(t *testing.T) {
	out, p := pageAt(40)
	p.Message(Info, "Name it when you need it: envctl run --only OPENAI_API_KEY -- COMMAND")
	p.Message(OK, "Saved it to "+Whole("~/My own folder/of backups/keys.age")+" for you.")
	p.Detail(`eval "$(envctl export)"`)
	wantPage(t, out, `  • Name it when you need it:
    envctl run --only OPENAI_API_KEY -- COMMAND
  ✓ Saved it to
    ~/My own folder/of backups/keys.age
    for you.
    eval "$(envctl export)"
`)
}

func TestPageWidth(t *testing.T) {
	long := strings.Repeat("word ", 30) + "end"
	for _, tc := range []struct{ columns, longest int }{{80, 80}, {0, 80}, {-1, 80}, {40, 40}, {39, 0}} {
		out, p := pageAt(tc.columns)
		p.Message(Info, long)
		lines := strings.Split(strings.TrimSuffix(out.String(), "\n"), "\n")
		if tc.longest == 0 {
			if len(lines) != 1 {
				t.Errorf("%d columns: wrapped into %d lines, want the terminal to wrap", tc.columns, len(lines))
			}
			continue
		}
		for i, line := range lines {
			if Width(line) > tc.longest || i > 0 && !strings.HasPrefix(line, "    word") && line != "    end" {
				t.Errorf("%d columns: line %d is %q", tc.columns, i, line)
			}
		}
		if len(lines) < 2 {
			t.Errorf("%d columns: did not wrap", tc.columns)
		}
	}
}

func TestWidthCountsWhatTheTerminalShows(t *testing.T) {
	for text, want := range map[string]int{"": 0, "~/a": 3, "◆ Shell": 7, "备份": 4, "e\u0301t": 2, "🚀🔑⚡✅☰": 10, "✓⚠✗•◇→": 6, Whole("a b"): 3} {
		if got := Width(text); got != want {
			t.Errorf("Width(%q) = %d, want %d", text, got, want)
		}
	}
}

func TestPageColumns(t *testing.T) {
	out, p := pageAt(60)
	p.Rows(
		Row{Cells: []string{"A", "◆ Shell", "short"}},
		Row{Kind: Fail, Cells: []string{"A_MUCH_LONGER_NAME", "◇ Command", "a text that is far too long to stand on the same line"}, More: []string{"A detail under it."}},
		Row{Cells: []string{"B", "◆ Shell"}},
	)
	wantPage(t, out, `  A                    ◆ Shell     short
  ✗ A_MUCH_LONGER_NAME   ◇ Command
    a text that is far too long to stand on the same line
    A detail under it.
  B                    ◆ Shell
`)
}

func TestPageColumnsWithANameThatFillsTheWindow(t *testing.T) {
	out, p := pageAt(40)
	p.Rows(Row{Cells: []string{"A_NAME_THAT_LEAVES_NO_ROOM_AFTER_IT", "◆ Shell", "short"}})
	wantPage(t, out, `  A_NAME_THAT_LEAVES_NO_ROOM_AFTER_IT
    ◆ Shell   short
`)
}

func TestPageListWithANameWiderThanTheWindow(t *testing.T) {
	out, p := pageAt(40)
	name := strings.Repeat("LONG_NAME_", 5)
	p.Heading("◆", "Shell", "")
	p.Rows(Row{Cells: []string{"A"}}, Row{Cells: []string{name}}, Row{Cells: []string{"Z"}})
	wantPage(t, out, "◆ Shell\n  A\n  "+name+"\n  Z\n")
}

func TestPageHelpBreaksAParagraphAsOne(t *testing.T) {
	out, p := pageAt(40)
	p.Help("title\n\nThe first line of a paragraph is far too long.\nThe second one is short.\n\nShort lines.\nKeep their ends.\n\nCodes:\n  0   fine\n")
	wantPage(t, out, `✦ ENVCTL / HELP
  title

The first line of a paragraph is far too
long. The second one is short.

Short lines.
Keep their ends.

Codes:
  0   fine
`)
}

func TestPageFacts(t *testing.T) {
	out, p := pageAt(50)
	p.Message(OK, "Saved.")
	p.Facts("File", "~/Documents/keys.age", "Keychain service", "envctl")
	p.Facts("File", "~/Documents/envctl-backup-20261225-103000.age", "Keychain service", "envctl")
	wantPage(t, out, `  ✓ Saved.
    File:               ~/Documents/keys.age
    Keychain service:   envctl
    File:
    ~/Documents/envctl-backup-20261225-103000.age
    Keychain service:   envctl
`)
}

func TestPageHelpKeepsItsLayout(t *testing.T) {
	out, p := pageAt(44)
	p.Help("envctl list — print names, one to a line, for you.\n\nUsage:\n  envctl list [--json]\n\n  --json   Print one JSON object with every name in it.\n  A paragraph that is longer than the window it is in.\nProse can name envctl list and go on after it.\n")
	wantPage(t, out, `✦ ENVCTL / HELP
  envctl list — print names, one to a line,
  for you.

Usage:
  envctl list [--json]

  --json   Print one JSON object with every
           name in it.
  A paragraph that is longer than the window
  it is in.
Prose can name envctl list and go on after
it.
`)
	coloured := NewPage(&bytes.Buffer{}, always(Colour256), wide(80))
	var text bytes.Buffer
	coloured.On(&text).Help("title\n\n  envctl list\nProse can name envctl list and go on.\n")
	if got := text.String(); !strings.Contains(got, "mProse") && !strings.Contains(got, "\nProse can name envctl list and go on.\n") || strings.Contains(got, "\n  envctl list\n") {
		t.Errorf("help colours a command in prose, or none to copy:\n%q", got)
	}
}

func TestPageColourFormsKeepTheLayout(t *testing.T) {
	plain, p := pageAt(44)
	madeUpRun(p)
	for name, mode := range map[string]ColourMode{"basic": Basic, "256": Colour256} {
		var out bytes.Buffer
		madeUpRun(NewPage(&out, always(mode), wide(44)))
		if got := colourCodes.ReplaceAllString(out.String(), ""); got != plain.String() {
			t.Errorf("%s colour changes the layout:\n%s", name, got)
		}
		for _, line := range strings.Split(out.String(), "\n") {
			if strings.Count(line, "\x1b[")%2 != 0 {
				t.Errorf("%s colour runs over a line's end: %q", name, line)
			}
		}
	}
}

func TestPageColours(t *testing.T) {
	var out bytes.Buffer
	p := NewPage(&out, always(Colour256), wide(80))
	p.Title("remove", "Remove a key")
	p.Question("Remove it?")
	p.Answer("y")
	p.Rows(Row{Cells: []string{"A", "will be replaced"}, Tone: Warn})
	p.Message(Info, "Run: envctl backup")
	want := "\x1b[1;38;5;223m✦ ENVCTL\x1b[0m \x1b[38;5;250m/ REMOVE\x1b[0m\n" +
		"  \x1b[1mRemove a key\x1b[0m\n" +
		"  \x1b[38;5;153m?\x1b[0m \x1b[1mRemove it? [y/N]\x1b[0m y\n" +
		"  A   \x1b[38;5;179mwill be replaced\x1b[0m\n" +
		"  \x1b[38;5;250m•\x1b[0m Run: \x1b[1;38;5;223menvctl backup\x1b[0m\n"
	if out.String() != want {
		t.Errorf("colours =\n%q\nwant\n%q", out.String(), want)
	}
}

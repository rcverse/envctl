package cli

import (
	"cmp"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"time"

	"github.com/rcverse/envctl/internal/render"
	"github.com/rcverse/envctl/internal/store"
)

// Keys are managed on a Mac, so other systems keep the help page.
var homeSupported = runtime.GOOS == "darwin"

var homeTimeout = 5 * time.Minute

// homeStep is one thing to do next, and the command that does it.
type homeStep struct {
	text, command string
	args          []string // nil when the user has to add something first
	add           func(h homePage) []string
}

func commandStep(text string, args ...string) homeStep {
	return homeStep{text: text, command: "envctl " + strings.Join(args, " "), args: args}
}

var (
	setStep     = homeStep{text: "Save or replace a key", command: "envctl set NAME", add: homePage.nameToSet}
	useStep     = homeStep{text: "Use a key in a program", command: "envctl run --only NAME -- COMMAND", add: homePage.showUse}
	restoreStep = homeStep{text: "Bring keys from a backup", command: "envctl restore FILE", add: homePage.fileToRestore}
)

type homePage struct {
	stdout io.Writer
	state  renderState
	names  []string
}

// home shows what needs attention and what to do next. It returns the command that the user chose, or nil.
func home(s *store.Store, stdout io.Writer, state renderState, noInteraction bool) []string {
	report := homeReport(s)
	h := homePage{stdout: stdout, state: state, names: slices.Sorted(maps.Keys(report.index))}
	alerts := attention(report)
	page := state.page
	switch {
	case report.index == nil:
		page.Title("", "Your keys on this Mac")
	case len(h.names) == 0:
		page.Title("", "No keys saved yet")
		page.Part()
		page.Text("A key is a password that one program uses to talk to another. envctl keeps yours in your Mac's Keychain.")
	default:
		page.Title("", render.Counted(len(h.names), "key", "keys")+" saved on this Mac")
	}
	page.Part()
	for i, alert := range alerts {
		if i == shownAlerts {
			page.Message(render.Info, render.Counted(len(alerts)-i, "more thing needs", "more things need")+" attention. To see everything: envctl doctor")
			break
		}
		kind := render.Warn
		if alert.kind == "FAIL" {
			kind = render.Fail
		}
		page.Message(kind, alert.summary)
	}
	if len(alerts) == 0 && len(h.names) > 0 {
		page.Message(render.OK, "Nothing needs your attention. Your last backup is from "+day(report.backedUp, time.Now())+" and covers every key.")
	}
	steps := nextSteps(alerts, len(h.names) > 0)
	if noInteraction || !terminalFile(os.Stdin) || !terminalWriter(stdout) || os.Getenv("TERM") == "dumb" {
		page.Heading("→", "Next", "")
		var rows []render.Row
		for _, step := range steps {
			rows = append(rows, render.Row{Cells: []string{step.text, step.command}, Tone: render.Example})
		}
		page.Rows(rows...)
		return nil
	}
	rows := make([]menuRow, len(steps))
	for i, step := range steps {
		rows[i] = menuRow{step.text, step.command}
	}
	for at := 0; ; {
		var chosen bool
		if at, chosen = h.menu("→", "Next", "Leave", rows, at); !chosen {
			return nil
		}
		step := steps[at]
		page.Part()
		if step.add == nil {
			if step.command == "envctl backup" {
				page.Text("Choose a passphrase for the backup, and keep it somewhere safe. Nobody can open the backup without it.")
			}
			page.Onward()
			return step.args
		}
		if args := step.add(h); args != nil {
			if len(args) == 0 {
				return nil
			}
			page.Onward()
			return args
		}
	}
}

const shownAlerts = 3

// homeReport is what doctor finds. A check that could not run is something to look at too.
func homeReport(s *store.Store) doctorReport {
	report, err := doctorStorage(s)
	if err == nil {
		var whole doctorReport
		if whole, err = doctorEnvironment(s, report); err == nil {
			return whole
		}
	} else {
		report.index, _ = s.ReadIndex()
	}
	report.record(doctorSetup, "warn", "", "Some checks could not run, so there may be more.")
	return report
}

// attention is every finding that is not in order: failures first, then the backup, then the rest.
func attention(report doctorReport) []doctorFinding {
	var found []doctorFinding
	for _, finding := range report.findings {
		noKeys := report.index != nil && len(report.index) == 0
		if finding.kind != "ok" && !(finding.section == doctorBackup && (noKeys || report.index == nil)) {
			found = append(found, finding)
		}
	}
	rank := func(f doctorFinding) int {
		switch {
		case f.kind == "FAIL":
			return 0
		case f.section == doctorBackup:
			return 1
		}
		return 2
	}
	slices.SortStableFunc(found, func(a, b doctorFinding) int { return cmp.Compare(rank(a), rank(b)) })
	return found
}

// nextSteps puts the repair of each alert first. No command stands there twice.
func nextSteps(alerts []doctorFinding, keys bool) []homeStep {
	var steps []homeStep
	add := func(step homeStep) {
		at := slices.IndexFunc(steps, func(s homeStep) bool { return s.command == step.command })
		if at < 0 {
			steps = append(steps, step)
		} else if step.command == "envctl doctor" {
			steps[at].text = "See how to repair these"
		}
	}
	for i, alert := range alerts {
		step := alert.next
		if step.command == "" || i >= shownAlerts {
			step = commandStep("See how to repair this", "doctor")
		}
		add(step)
	}
	if keys {
		add(setStep)
		add(useStep)
		add(commandStep("See your keys", "list"))
		add(commandStep("Back up your keys", "backup"))
	} else {
		first := setStep
		first.text = "Save your first key"
		add(first)
		add(commandStep("Move keys from ~/.zshrc", "migrate"))
		add(restoreStep)
	}
	add(commandStep("See every command", "--help"))
	return steps
}

func day(date, now time.Time) string {
	date, now = date.Local(), now.Local()
	if date.Year() == now.Year() {
		return date.Format("2 January")
	}
	return date.Format("2 January 2006")
}

type menuRow struct{ text, command string }

// menu lets the user choose a row, with the arrow keys and Enter. It leaves the rows on the page, and the chosen
// one marked.
func (h homePage) menu(emblem, title, leave string, rows []menuRow, at int) (int, bool) {
	height := 0
	draw := func(stdout io.Writer, keys string, marked bool) {
		width, tall := windowSize(h.stdout)
		wide, command := 0, 0
		for _, row := range rows {
			wide, command = max(wide, render.Width(row.text)), max(command, render.Width(row.command))
		}
		page := h.state.page
		blocks := make([][]string, len(rows))
		for i, row := range rows {
			lead, paint := "    ", func(text string) string { return text }
			if marked && i == at {
				lead, paint = "  > ", page.Current
			}
			text := lead + row.text
			switch {
			case row.command == "":
				blocks[i] = []string{paint(fit(text, width-1))}
			case len("    ")+wide+len("   ")+command < width:
				blocks[i] = []string{paint(lead+fmt.Sprintf("%-*s", wide, row.text)+"   ") + page.Example(row.command)}
			default:
				blocks[i] = []string{paint(fit(text, width-1)), "      " + page.Example(fit(row.command, width-7))}
			}
		}
		lines := page.HeadingLines(emblem, title, keys, width-1)
		first, last := around(blocks, at, max(1, tall-len(lines)-2))
		if last-first+1 < len(blocks) {
			lines = page.HeadingLines(emblem, fmt.Sprintf("%s (%d to %d of %d)", title, first+1, last+1, len(blocks)), keys, width-1)
		}
		for _, block := range blocks[first : last+1] {
			lines = append(lines, block...)
		}
		out := ""
		if height > 0 {
			out = fmt.Sprintf("\r\x1b[%dA\x1b[J", height)
		}
		height = len(lines)
		io.WriteString(stdout, out+strings.Join(lines, "\n")+"\n")
	}
	raw := rawLines{h.stdout}
	keys := "↑↓ Choose   Enter Go   Q " + leave
	err := readMenu(os.Stdin, homeTimeout, func() { h.state.page.On(raw).Menu(); draw(raw, keys, true) }, func(key menuKey, _ byte) bool {
		switch key {
		case keyEnter:
			return true
		case keyUp:
			at = (at + len(rows) - 1) % len(rows)
		case keyDown:
			at = (at + 1) % len(rows)
		default:
			return false
		}
		draw(raw, keys, true)
		return false
	})
	if height > 0 {
		draw(h.stdout, "", err == nil)
	}
	return at, err == nil
}

// nameToSet asks for the name of the key to save. The key itself is typed in its own window.
func (h homePage) nameToSet() []string {
	page := h.state.page
	page.Text("Give the key a name, such as OPENAI_API_KEY. The key itself goes into a window that opens next. Enter alone goes back.")
	for {
		name, ok := h.ask("Name")
		if !ok {
			return nil
		}
		if store.ValidateName(name) == nil {
			return []string{"set", name}
		}
		// What was typed is not repeated: it may be the key.
		page.Part()
		page.Message(render.Warn, badName)
	}
}

// fileToRestore asks for a backup file. A file dragged into a terminal arrives as a quoted path.
func (h homePage) fileToRestore() []string {
	page := h.state.page
	page.Text("Drag the backup file from Finder into this window, or type its path. Enter alone goes back.")
	for {
		typed, ok := h.ask("Backup file")
		if !ok {
			return nil
		}
		path := typedPath(typed)
		if info, err := os.Stat(path); err == nil && !info.IsDir() {
			return []string{"restore", path}
		}
		page.Part()
		page.Message(render.Warn, "There is no file at that path.")
	}
}

// showUse shows the command that starts a program with one key. It runs nothing.
func (h homePage) showUse() []string {
	rows := make([]menuRow, len(h.names))
	for i, name := range h.names {
		rows[i].text = name
	}
	at, chosen := h.menu("▤", "Which key", "Back", rows, 0)
	if !chosen {
		return nil
	}
	page := h.state.page
	page.Part()
	page.Message(render.Info, "This starts a program with "+h.names[at]+". Put the program's own command in place of COMMAND.",
		"envctl run --only "+h.names[at]+" -- COMMAND")
	return []string{}
}

// ask reads one line. Enter alone, or no answer in time, goes back.
func (h homePage) ask(label string) (string, bool) {
	page := h.state.page
	if page.Field(label) != nil {
		return "", false
	}
	line, inTime := readAnswer(os.Stdin, h.state, homeTimeout)
	line = strings.TrimSpace(line)
	return line, inTime && line != ""
}

// typedPath reads a path as a shell would read one word: quotes, backslashes and ~.
func typedPath(typed string) string {
	var path strings.Builder
	quote, escaped := rune(0), false
	for i, char := range typed {
		switch {
		case escaped:
			path.WriteRune(char)
			escaped = false
		case char == '\\' && quote != '\'':
			escaped = true
		case quote == 0 && (char == '\'' || char == '"'):
			quote = char
		case char == quote && quote != 0:
			quote = 0
		case i == 0 && char == '~' && (typed == "~" || strings.HasPrefix(typed, "~/")):
			home, _ := os.UserHomeDir()
			path.WriteString(home)
		default:
			path.WriteRune(char)
		}
	}
	return filepath.Clean(path.String())
}

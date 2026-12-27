package cli

import (
	"cmp"
	"context"
	"fmt"
	"io"
	"maps"
	"os"
	"os/signal"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"syscall"
	"time"

	"github.com/rcverse/envctl/internal/entry"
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
	add           func(h *homePage) []string
}

func commandStep(text string, args ...string) homeStep {
	return homeStep{text: text, command: "envctl " + strings.Join(args, " "), args: args}
}

var (
	setStep     = homeStep{text: "Save or replace a key", command: "envctl set NAME", add: (*homePage).nameToSet}
	useStep     = homeStep{text: "Use a key in a program", command: "envctl run --only NAME -- COMMAND", add: (*homePage).showUse}
	scanStep    = homeStep{text: "Find your keys in your projects", command: "envctl scan FOLDER", add: (*homePage).folderToScan}
	restoreStep = homeStep{text: "Bring keys from a backup", command: "envctl restore FILE", add: (*homePage).fileToRestore}
)

type homePage struct {
	stdout io.Writer
	state  renderState
	names  []string          // the keys that a program can get
	first  func(render.Page) // what the first menu draws above itself
	ended  context.Context   // done when a signal asks envctl to end
}

// home shows what needs attention and what to do next. It returns the command that the user chose, or nil.
func home(s *store.Store, stdout io.Writer, state renderState, noInteraction bool) []string {
	report := homeReport(s)
	h := &homePage{stdout: stdout, state: state, names: slices.DeleteFunc(slices.Sorted(maps.Keys(report.index)), func(name string) bool {
		return slices.Contains(report.missing, name)
	})}
	alerts := attention(report)
	steps := nextSteps(report, alerts)
	if noInteraction || !terminalFile(os.Stdin) || !terminalWriter(stdout) || os.Getenv("TERM") == "dumb" {
		h.summary(state.page, report, alerts)
		state.page.Heading("→", "Next", "")
		var rows []render.Row
		for _, step := range steps {
			rows = append(rows, render.Row{Cells: []string{step.text, step.command}, Tone: render.Example})
		}
		state.page.Rows(rows...)
		return nil
	}
	var done func()
	h.ended, done = signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGHUP, syscall.SIGQUIT)
	defer done()
	page := state.page
	// The title asks the terminal for its background. The menu has hidden typing by then, so a key that is pasted
	// early never shows.
	h.first = func(page render.Page) { h.summary(page, report, alerts) }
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
		page.Onward()
		if step.add == nil {
			if step.command == "envctl backup" {
				page.Text("Choose a passphrase for the backup, and keep it somewhere safe. Nobody can open the backup without it.")
			}
			return step.args
		}
		args := step.add(h)
		if h.ended.Err() != nil {
			return nil
		}
		if args != nil {
			if len(args) == 0 {
				return nil
			}
			return args
		}
	}
}

// summary is the page above its next steps.
func (h *homePage) summary(page render.Page, report doctorReport, alerts []doctorFinding) {
	switch {
	case report.index == nil:
		page.Title("", "Your keys on this Mac")
	case len(report.index) == 0:
		page.Title("", "No keys saved yet")
		page.Text("A key is a password that one program uses to talk to another. envctl keeps yours in your Mac's Keychain.")
	default:
		page.Title("", render.Counted(len(report.index), "key", "keys")+" saved on this Mac")
	}
	for i, alert := range alerts {
		if i == shownAlerts {
			page.Message(render.Info, render.Counted(len(alerts)-i, "more thing needs", "more things need")+" attention. To see everything: envctl doctor")
			break
		}
		kind := render.Warn
		if alert.kind == "FAIL" {
			kind = render.Fail
		}
		var details []string
		if alert.section == doctorBackup && len(report.missing) > 0 {
			details = []string{"This has to wait until " + strings.Join(report.missing, ", ") + " is in your Keychain again."}
		}
		page.Message(kind, alert.summary, details...)
	}
	if len(alerts) == 0 && len(report.index) > 0 {
		page.Message(render.OK, "Nothing needs your attention.",
			"The last backup on record is from "+day(report.backedUp, time.Now())+", with every key in it. envctl cannot see whether you still have the file.")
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
		if finding.kind != "ok" && !(finding.section == doctorBackup && noKeys) {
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

// nextSteps puts the repair of each alert first. No command stands there twice, and none that cannot work yet: a
// backup needs every key, and nothing can be saved while envctl's list or the Keychain cannot be opened.
func nextSteps(report doctorReport, alerts []doctorFinding) []homeStep {
	var steps []homeStep
	add := func(step homeStep) {
		if step.command == "envctl backup" && len(report.missing) > 0 {
			return
		}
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
	switch {
	case report.index == nil:
	case report.closed:
		add(commandStep("See your keys", "list"))
	case len(report.index) > 0:
		add(setStep)
		if len(report.missing) < len(report.index) {
			add(useStep)
		}
		add(commandStep("See your keys", "list"))
		add(commandStep("Back up your keys", "backup"))
	default:
		first := setStep
		first.text = "Save your first key"
		add(first)
		add(commandStep("Move keys from ~/.zshrc", "migrate"))
		add(scanStep)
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

const brokenRow = "\x00" // a row that the terminal makes by breaking the line before it

// menu lets the user choose a row, with the arrow keys and Enter. It leaves the rows on the page, and the chosen
// one marked.
func (h *homePage) menu(emblem, title, leave string, rows []menuRow, at int) (int, bool) {
	height := 0
	// whole gives a line that no window cuts short. The terminal breaks one that is too wide, and the rows it takes
	// more are counted.
	whole := func(width int, lead, text string, paint func(string) string) []string {
		return append([]string{lead + paint(text)}, slices.Repeat([]string{brokenRow}, (render.Width(lead+text)-1)/width)...)
	}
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
			switch {
			case row.command == "":
				blocks[i] = whole(width, "", lead+row.text, paint)
			case len("    ")+wide+len("   ")+command < width:
				blocks[i] = []string{paint(lead+fmt.Sprintf("%-*s", wide, row.text)+"   ") + page.Example(row.command)}
			default:
				blocks[i] = append(whole(width, "", lead+row.text, paint), whole(width, "      ", row.command, page.Example)...)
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
		lines = slices.DeleteFunc(lines, func(line string) bool { return line == brokenRow })
		io.WriteString(stdout, out+strings.Join(lines, "\n")+"\n")
	}
	raw := rawLines{h.stdout}
	keys := "↑↓ Choose   Enter Go   Q " + leave
	err := readMenu(os.Stdin, homeTimeout, func() {
		page := h.state.page.On(raw)
		if h.first != nil {
			h.first(page)
			h.first = nil
		}
		page.Menu()
		draw(raw, keys, true)
	}, func(key menuKey, _ byte) bool {
		if (key == keyEnter || key == keyOther) && lineWaiting(int(os.Stdin.Fd())) {
			dropPaste(int(os.Stdin.Fd()), 50*time.Millisecond) // a pasted key chooses nothing
			return false
		}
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

// nameToSet asks for the name of the key to save. The key itself is typed after it, where set asks for it.
func (h *homePage) nameToSet() []string {
	page := h.state.page
	page.Text("Give the key a name, such as OPENAI_API_KEY. You type the key itself next. Enter alone goes back.")
	for {
		name, refused := h.typeName()
		if refused == "" && name == "" {
			return nil
		}
		if refused == "" {
			return []string{"set", name}
		}
		page.Message(render.Warn, refused)
	}
}

// Pasted text shows only if it has the form that names have and keys do not.
var pastedName = regexp.MustCompile(`^[A-Z_][A-Z0-9_]*$`)

// typeName reads a name and shows it as it is typed. Someone who pastes the key here by mistake must not find it on
// the screen, so what arrives all at once is shown only when it is plainly a name.
func (h *homePage) typeName() (name, refused string) {
	fd := int(os.Stdin.Fd())
	raw := rawLines{h.stdout}
	var burst []byte
	err := readKeys(os.Stdin, homeTimeout, "", func() { h.state.page.On(raw).Field("Name") }, func(key menuKey, char byte) bool {
		if key == keyUp || key == keyDown {
			return false
		}
		if burst = append(burst, char); lineWaiting(fd) {
			return false
		}
		typed := string(burst)
		burst = nil
		text := strings.TrimRight(typed, "\r\n")
		switch {
		case text == "":
			return true
		case text == "\x7f" || text == "\b":
			if name != "" {
				name = name[:len(name)-1]
				io.WriteString(h.stdout, "\b \b")
			}
			return false
		case len(text) > 1 && !pastedName.MatchString(name+text):
			refused = "That looked like a key, so envctl did not show it. Type the key's name here, such as OPENAI_API_KEY."
		case store.ValidateName(name+text) != nil:
			refused = badName
		default:
			name += text
			io.WriteString(h.stdout, text)
			return typed != text
		}
		// The rest of a paste must not show either, once the terminal is as it was.
		dropPaste(fd, 300*time.Millisecond)
		return true
	})
	if err != nil {
		return "", ""
	}
	return name, refused
}

// fileToRestore asks for a backup file.
func (h *homePage) fileToRestore() []string {
	h.state.page.Text("Drag the backup file from Finder into this window, or type its path. Enter alone goes back.")
	path := h.askPath("Backup file", "There is no file at that path.", isFile)
	switch {
	case path == "":
		return nil
	case needsIdentity(path):
		h.state.page.Message(render.Info, "This backup opens with an age identity file and not with a passphrase. Put that file's path in place of IDENTITY.",
			"envctl restore "+entry.ShellQuote(path)+" --identity IDENTITY")
		return []string{}
	}
	return []string{"restore", path}
}

func (h *homePage) folderToScan() []string {
	h.state.page.Text("Drag the folder with your projects from Finder into this window, or type its path, such as ~/Dev. Enter alone goes back.")
	if path := h.askPath("Folder", "There is no folder at that path.", isFolder); path != "" {
		return []string{"scan", path}
	}
	return nil
}

// askPath asks until the path fits, or gives nothing when the user goes back. What is dragged into a terminal arrives as
// a quoted path.
func (h *homePage) askPath(label, refusal string, fits func(path string) bool) string {
	for {
		typed, ok := h.ask(label)
		if !ok {
			return ""
		}
		path := typed
		if !fits(path) {
			path = typedPath(typed)
		}
		if fits(path) {
			if !filepath.IsAbs(path) {
				path = "." + string(filepath.Separator) + path // a name such as --help is a path here
			}
			return path
		}
		h.state.page.Message(render.Warn, refusal)
	}
}

func isFolder(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

func isFile(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

// needsIdentity reports whether an age file was made for recipients. Its first lines say how it opens.
func needsIdentity(path string) bool {
	file, err := os.Open(path)
	if err != nil {
		return false
	}
	defer file.Close()
	head := make([]byte, 256)
	n, _ := io.ReadFull(file, head)
	version, stanza, _ := strings.Cut(string(head[:n]), "\n")
	return version == "age-encryption.org/v1" && !strings.HasPrefix(stanza, "-> scrypt ")
}

// showUse shows the command that starts a program with one key. It runs nothing.
func (h *homePage) showUse() []string {
	rows := make([]menuRow, len(h.names))
	for i, name := range h.names {
		rows[i].text = name
	}
	at, chosen := h.menu("▤", "Which key", "Back", rows, 0)
	if !chosen {
		return nil
	}
	page := h.state.page
	page.Message(render.Info, "This starts a program with "+h.names[at]+". Put the program's own command in place of COMMAND.",
		"envctl run --only "+h.names[at]+" -- COMMAND")
	return []string{}
}

// ask reads one line. Enter alone, or no answer in time, goes back.
func (h *homePage) ask(label string) (string, bool) {
	page, fd := h.state.page, int(os.Stdin.Fd())
	early := lineWaiting(fd) // its Enter showed before the question did
	if page.Field(label) != nil {
		return "", false
	}
	// Nothing reads until a line is there, so that nothing goes on reading after the time is up.
	for deadline := time.Now().Add(homeTimeout); !waits(fd, 100*time.Millisecond); {
		if h.ended.Err() != nil || time.Now().After(deadline) {
			return "", false
		}
	}
	typed := make([]byte, 4096)
	n, err := os.Stdin.Read(typed)
	if err == nil && !early {
		page.Ended()
	}
	line := strings.TrimSpace(string(typed[:max(0, n)]))
	return line, line != ""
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

package render

import (
	"io"
	"math"
	"regexp"
	"strings"
	"sync"
	"unicode"
)

// Page is one run of envctl on the user's terminal. Commands hand it parts in the order the user reads
// them; the page alone owns the title, the blank lines, the columns and the wrapping. Emblems stand at column
// 0, names and marks at column 2, and the text after a mark and its details at column 4.
//
// The pages that On returns share one state, because stdout and stderr reach the same terminal.
type Page struct {
	w io.Writer
	*sheet
}

type sheet struct {
	ink
	width  func() int
	titled bool
	onward bool  // a command chosen on this page may still name its task
	chosen bool  // the next line begins that task
	open   bool  // the last line has no end yet, such as a question that waits for its answer
	below  bool  // something other than a blank line stands above
	err    error // the first write that failed
}

// Err reports whether the user can have seen the page so far.
func (p Page) Err() error { return p.err }

func (p Page) write(text string) {
	if _, err := io.WriteString(p.w, strings.ReplaceAll(text, held, " ")); err != nil && p.err == nil {
		p.err = err
	}
}

// NewPage starts a page. mode is asked once, before the first text that can have a colour. width reports the
// terminal's columns, or 0 when nobody knows.
func NewPage(w io.Writer, mode func() ColourMode, width func() int) Page {
	palette := sync.OnceValue(func() palette { return emberPalette(mode()) })
	return Page{w: w, sheet: &sheet{ink: ink{palette}, width: width}}
}

// On is the same page, written to another stream of the same terminal.
func (p Page) On(w io.Writer) Page { return Page{w: w, sheet: p.sheet} }

// columns is the width to wrap at. Below 40 the terminal wraps better than envctl can.
func (p Page) columns() int {
	switch width := p.width(); {
	case width <= 0:
		return 80
	case width < 40:
		return math.MaxInt32
	default:
		return width
	}
}

func (p Page) line(text string) { p.write(text + "\n") }

// start ends an unfinished line. A line that opens a section gets a blank line above it, and no other line does, so
// that a blank line always means a new section.
func (p Page) start(section bool) {
	if p.open {
		p.open = false
		p.write("\n")
	}
	if (section || p.chosen) && p.below {
		p.write("\n")
	}
	p.chosen, p.below = false, true
}

// Title opens the page. Later titles in the same run add nothing. An error page has no task to name.
func (p Page) Title(command, task string) {
	if p.titled {
		if p.onward && task != "" {
			p.start(true)
			p.task(task)
		}
		p.onward = false
		return
	}
	p.titled = true
	p.start(true)
	name := p.bold(p.p().heading, "✦ ENVCTL")
	if command != "" {
		name += " " + p.meta("/ "+strings.ToUpper(command))
	}
	p.line(name)
	p.task(task)
}

func (p Page) task(task string) {
	for _, line := range Wrap(task, p.columns()-2) {
		if task != "" {
			p.line("  " + p.strong(line)) // a help title names its command, which is no command to copy
		}
	}
}

// Onward begins the task that the user chose on this page. The command that does it may still name it.
func (p Page) Onward() { p.chosen, p.onward = true, true }

// Gap puts the blank line down at once, before output that is not the page's.
func (p Page) Gap() {
	if p.open {
		p.open = false
		p.write("\n")
	}
	if p.below {
		p.write("\n")
	}
	p.chosen, p.below = false, false
}

// Heading stands over a list or a menu. Its keys go beside it, or below it when they do not fit.
func (p Page) Heading(emblem, text, keys string) {
	p.start(true)
	for _, line := range p.HeadingLines(emblem, text, keys, p.columns()) {
		p.line(line)
	}
}

// HeadingLines are a heading's lines, for a menu that its caller redraws.
func (p Page) HeadingLines(emblem, text, keys string, width int) []string {
	head := p.accent(emblem) + " " + p.strong(text)
	if keys == "" {
		return []string{head}
	}
	if 2+Width(text)+3+Width(keys) <= width {
		return []string{head + "   " + p.meta(keys)}
	}
	lines := []string{head}
	for _, row := range gather(width-2, strings.Split(keys, "   ")) {
		lines = append(lines, "  "+p.meta(row))
	}
	return lines
}

// Menu starts a menu that its caller draws and redraws, line by line, with these colours.
func (p Page) Menu() {
	p.start(true)
}

func (p Page) Current(text string) string { return p.bold(p.p().accent, text) }

// Example is a command to copy, in a menu.
func (p Page) Example(text string) string { return p.bold(p.p().heading, text) }

func (p Page) Toned(tone MessageKind, text string) string {
	_, role := p.mark(tone)
	return p.paint(role, text)
}

// Message is one marked sentence. Each detail goes on a line of its own under it.
func (p Page) Message(kind MessageKind, text string, details ...string) {
	p.start(false)
	icon, role := p.mark(kind)
	p.flow("  "+p.paint(role, icon)+" ", 4, text, p.plain)
	for _, detail := range details {
		p.Detail(detail)
	}
}

// Detail is a line under the text it belongs to, and Text is a line at the names' column.
func (p Page) Detail(text string) { p.body(4, text) }
func (p Page) Text(text string)   { p.body(2, text) }

func (p Page) body(at int, text string) {
	p.start(false)
	p.flow(strings.Repeat(" ", at), at, text, p.plain)
}

// Row is one line of a list. Tone colours its last cell, and More goes under it.
type Row struct {
	Kind  MessageKind
	Cells []string
	Tone  MessageKind
	More  []string
}

// Columns holds the widths that keep a list's rows lined up.
type Columns struct {
	page   Page
	widths []int
}

// Columns measures rows that will be printed one at a time.
func (p Page) Columns(rows ...Row) Columns {
	c := Columns{page: p}
	for _, row := range rows {
		for i, cell := range row.Cells[:len(row.Cells)-1] { // nothing stands after the last
			if i == len(c.widths) {
				c.widths = append(c.widths, 0)
			}
			c.widths[i] = max(c.widths[i], Width(cell))
		}
	}
	return c
}

// Rows prints a whole list in columns.
func (p Page) Rows(rows ...Row) {
	c := p.Columns(rows...)
	for _, row := range rows {
		c.Row(row)
	}
}

// Row prints one row. What does not fit beside the name goes under it.
func (c Columns) Row(row Row) {
	p := c.page
	p.start(false)
	lead, at := "  ", 2
	if row.Kind != Bare {
		icon, role := p.mark(row.Kind)
		lead, at = "  "+p.paint(role, icon)+" ", 4
	}
	last := len(row.Cells) - 1
	_, tone := p.mark(row.Tone)
	var before string // every cell but the last, in columns
	for i, cell := range row.Cells[:last] {
		before += pad(cell, c.widths[i]) + "   "
	}
	end := func(text string) string { return p.paint(tone, text) }
	if row.Tone == Example {
		end = p.Example
	}
	switch {
	case last == 0 || at+Width(before)+Width(row.Cells[last]) <= p.columns():
		p.line(lead + before + end(row.Cells[last]))
	case at+Width(strings.TrimRight(before, " ")) <= p.columns():
		p.line(lead + strings.TrimRight(before, " "))
		p.flow("    ", 4, row.Cells[last], end)
	default:
		p.line(lead + row.Cells[0])
		rest := gather(p.columns()-4, row.Cells[1:])
		for _, text := range rest[:len(rest)-1] {
			p.line("    " + text)
		}
		p.flow("    ", 4, rest[len(rest)-1], p.plain)
	}
	for _, more := range row.More {
		p.Detail(more)
	}
}

// Facts are label and value pairs under a result, with the values lined up.
func (p Page) Facts(pairs ...string) {
	longest := 0
	for i := 0; i < len(pairs); i += 2 {
		longest = max(longest, Width(pairs[i])+1)
	}
	for i := 0; i < len(pairs); i += 2 {
		p.start(false)
		label, value := pairs[i]+":", pairs[i+1]
		if 4+longest+3+Width(value) <= p.columns() {
			p.line("    " + p.meta(pad(label, longest)) + "   " + value)
		} else {
			p.line("    " + p.meta(label))
			p.line("    " + value)
		}
	}
}

// Question leaves its line open for a yes or a no.
func (p Page) Question(text string) error {
	p.start(false)
	lines := p.wrap(4, text+held+"[y/N]"+strings.Repeat(held, 4)) // room for the answer
	lines[len(lines)-1] = strings.TrimRight(lines[len(lines)-1], held)
	return p.prompt("  "+p.accent("?")+" ", lines, p.strong)
}

// Field leaves its line open for something the user types.
func (p Page) Field(label string) error {
	p.start(false)
	return p.prompt("  "+p.accent("✎")+" ", []string{label + ":"}, p.plain)
}

// Choice leaves its line open, in the names' column, for the answer to a menu's question.
func (p Page) Choice(name string, width int) error {
	p.start(false)
	return p.prompt("  ", []string{pad(name, width) + "  "}, p.plain)
}

func (p Page) prompt(lead string, lines []string, style func(string) string) error {
	for i, text := range lines[:len(lines)-1] {
		if i > 0 {
			lead = "    "
		}
		p.line(lead + style(text))
	}
	if len(lines) > 1 {
		lead = "    "
	}
	p.open = true
	p.write(lead + style(lines[len(lines)-1]) + " ")
	return p.err
}

// Ended says that the open line got its end, because Enter was pressed and shown.
func (p Page) Ended() { p.open = false }

// Answer shows what a single key chose, and ends the open line.
func (p Page) Answer(text string) {
	p.write(text + "\n")
	p.open = false
}

// Help prints help text. Its first line is the page's title and the rest keeps its own layout.
func (p Page) Help(text string) {
	title, body, _ := strings.Cut(strings.TrimSuffix(text, "\n"), "\n")
	p.Title("help", title)
	for _, line := range p.paragraphs(strings.Split(body, "\n")) {
		if line == "" {
			p.line("")
			continue
		}
		before := description.FindString(line)
		if before == "" || Width(before) > p.columns()/2 {
			before = line[:len(line)-len(strings.TrimLeft(line, " "))]
		}
		text, at := line[len(before):], Width(before)
		if strings.HasPrefix(line, "  envctl ") || strings.Contains(line, `eval "$(`) {
			p.flow(before, at, text, p.plain)
			continue
		}
		// A command that prose names in passing is none to copy, so it keeps the prose's colour.
		for i, part := range Wrap(text, p.columns()-at) {
			if i > 0 {
				before = strings.Repeat(" ", at)
			}
			p.line(before + part)
		}
	}
}

// paragraphs joins the lines of a paragraph that has one too wide for the window, so that it breaks as
// a whole and leaves no short line in its middle. Indented lines are lists and commands, and stay.
func (p Page) paragraphs(lines []string) []string {
	var out []string
	for i := 0; i < len(lines); {
		end, wide := i, false
		for end < len(lines) && lines[end] != "" && lines[end][0] != ' ' {
			wide = wide || Width(lines[end]) > p.columns()
			end++
		}
		if wide {
			out = append(out, strings.Join(lines[i:end], " "))
		} else {
			end = max(end, i+1)
			out = append(out, lines[i:end]...)
		}
		i = end
	}
	return out
}

// description finds where the second column of a help line starts.
var description = regexp.MustCompile(`^ *\S.*?\S {2,}`)

func (p Page) strong(text string) string { return p.bold("", text) }
func (p Page) plain(text string) string  { return text }

// flow prints text after lead and goes on at column at. Commands in it keep their own colour.
func (p Page) flow(lead string, at int, text string, style func(string) string) {
	for i, line := range p.wrap(at, text) {
		if i > 0 {
			lead = strings.Repeat(" ", at)
		}
		p.line(lead + p.styled(line, style))
	}
}

func (p Page) styled(text string, style func(string) string) string {
	text = strings.ReplaceAll(text, held, " ")
	var out strings.Builder
	end := 0
	for _, at := range commandExample.FindAllStringIndex(text, -1) {
		if at[0] > end {
			out.WriteString(style(text[end:at[0]]))
		}
		out.WriteString(p.bold(p.p().heading, text[at[0]:at[1]]))
		end = at[1]
	}
	if end < len(text) || end == 0 {
		out.WriteString(style(text[end:]))
	}
	return out.String()
}

// held stands for a space at which a line must not break.
const held = "\x00"

// Whole keeps text such as a path in one piece.
func Whole(text string) string { return strings.ReplaceAll(text, " ", held) }

// wrap breaks text between words. A command, or a Whole text, that is wider than the window is left to
// the terminal.
func (p Page) wrap(at int, text string) []string {
	return Wrap(commandExample.ReplaceAllStringFunc(text, Whole), p.columns()-at)
}

// Wrap breaks text between words, for lines of the given width.
func Wrap(text string, width int) []string {
	words := strings.Split(text, " ")
	var lines []string
	line := words[0]
	for _, word := range words[1:] {
		if Width(line)+1+Width(word) > width {
			lines = append(lines, line)
			line = word
		} else {
			line += " " + word
		}
	}
	return append(lines, line)
}

// Lines is Wrap for text that a caller prints itself, with its Whole parts back as they were.
func Lines(text string, width int) []string {
	lines := Wrap(text, width)
	for i, line := range lines {
		lines[i] = strings.ReplaceAll(line, held, " ")
	}
	return lines
}

// gather puts pieces that must stay whole on as few lines as hold them.
func gather(width int, pieces []string) []string {
	var lines []string
	for i, piece := range pieces {
		if i > 0 && Width(lines[len(lines)-1])+3+Width(piece) <= width {
			lines[len(lines)-1] += "   " + piece
		} else {
			lines = append(lines, piece)
		}
	}
	return lines
}

func pad(text string, width int) string {
	return text + strings.Repeat(" ", max(0, width-Width(text)))
}

// doubled are the characters a terminal draws two columns wide: East Asian Wide and Fullwidth in Unicode, and what lies
// between them where nothing narrow does.
var doubled = &unicode.RangeTable{
	R16: []unicode.Range16{{0x1100, 0x115f, 1}, {0x231a, 0x231b, 1}, {0x2329, 0x232a, 1}, {0x23e9, 0x23ec, 1}, {0x23f0, 0x23f0, 1}, {0x23f3, 0x23f3, 1}, {0x25fd, 0x25fe, 1}, {0x2614, 0x2615, 1}, {0x2630, 0x2637, 1}, {0x2648, 0x2653, 1}, {0x267f, 0x267f, 1}, {0x268a, 0x268f, 1}, {0x2693, 0x2693, 1}, {0x26a1, 0x26a1, 1}, {0x26aa, 0x26ab, 1}, {0x26bd, 0x26be, 1}, {0x26c4, 0x26c5, 1}, {0x26ce, 0x26ce, 1}, {0x26d4, 0x26d4, 1}, {0x26ea, 0x26ea, 1}, {0x26f2, 0x26f3, 1}, {0x26f5, 0x26f5, 1}, {0x26fa, 0x26fa, 1}, {0x26fd, 0x26fd, 1}, {0x2705, 0x2705, 1}, {0x270a, 0x270b, 1}, {0x2728, 0x2728, 1}, {0x274c, 0x274c, 1}, {0x274e, 0x274e, 1}, {0x2753, 0x2755, 1}, {0x2757, 0x2757, 1}, {0x2795, 0x2797, 1}, {0x27b0, 0x27b0, 1}, {0x27bf, 0x27bf, 1}, {0x2b1b, 0x2b1c, 1}, {0x2b50, 0x2b50, 1}, {0x2b55, 0x2b55, 1}, {0x2e80, 0x303e, 1}, {0x3041, 0xa4cf, 1}, {0xa960, 0xa97c, 1}, {0xac00, 0xd7a3, 1}, {0xf900, 0xfaff, 1}, {0xfe10, 0xfe19, 1}, {0xfe30, 0xfe6f, 1}, {0xff00, 0xff60, 1}, {0xffe0, 0xffe6, 1}},
	R32: []unicode.Range32{{0x16fe0, 0x18d08, 1}, {0x1aff0, 0x1b2fb, 1}, {0x1d300, 0x1d376, 1}, {0x1f004, 0x1f004, 1}, {0x1f0cf, 0x1f0cf, 1}, {0x1f18e, 0x1f18e, 1}, {0x1f191, 0x1f19a, 1}, {0x1f200, 0x1f265, 1}, {0x1f300, 0x1f64f, 1}, {0x1f680, 0x1f6ff, 1}, {0x1f7e0, 0x1f7f0, 1}, {0x1f900, 0x1faff, 1}, {0x20000, 0x3fffd, 1}},
}

// Width is the number of terminal columns text takes.
func Width(text string) int {
	columns := 0
	for _, r := range text {
		switch {
		case unicode.In(r, unicode.Mn, unicode.Me):
		case unicode.Is(doubled, r):
			columns += 2
		default:
			columns++
		}
	}
	return columns
}

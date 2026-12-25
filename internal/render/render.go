package render

import (
	"fmt"
	"io"
	"regexp"
	"strings"
)

type ColourMode int

const (
	None ColourMode = iota
	Basic
	Colour256
)

type palette struct {
	heading string
	accent  string
	meta    string
	ok      string
	warn    string
	fail    string
	enabled bool
}

func emberPalette(mode ColourMode) palette {
	switch mode {
	case Basic:
		return palette{
			heading: "33",
			accent:  "34",
			meta:    "90",
			ok:      "32",
			warn:    "33",
			fail:    "31",
			enabled: true,
		}
	case Colour256:
		return palette{
			heading: "38;5;223",
			accent:  "38;5;153",
			meta:    "38;5;250",
			ok:      "38;5;193",
			warn:    "38;5;179",
			fail:    "38;5;174",
			enabled: true,
		}
	default:
		return palette{}
	}
}

type Renderer struct {
	w io.Writer
	p palette
}

func New(w io.Writer, mode ColourMode) Renderer {
	return Renderer{w: w, p: emberPalette(mode)}
}

func (r Renderer) paint(role, text string) string {
	if !r.p.enabled || role == "" {
		return text
	}
	return "\x1b[" + role + "m" + text + "\x1b[0m"
}

func (r Renderer) bold(role, text string) string {
	if !r.p.enabled {
		return text
	}
	if role == "" {
		return "\x1b[1m" + text + "\x1b[0m"
	}
	return "\x1b[1;" + role + "m" + text + "\x1b[0m"
}

func (r Renderer) accent(text string) string { return r.paint(r.p.accent, text) }
func (r Renderer) meta(text string) string   { return r.paint(r.p.meta, text) }

func (r Renderer) Header(command, title string) {
	fmt.Fprintln(r.w, r.bold(r.p.heading, "✦ ENVCTL")+" "+r.meta("/ "+strings.ToUpper(command)))
	fmt.Fprintln(r.w, r.bold("", title))
	r.Rule()
}

func (r Renderer) Rule() { fmt.Fprintln(r.w) }

func (r Renderer) Section(emblem, title string) { fmt.Fprintln(r.w, r.Title(emblem, title)) }

// Title, Row, Hint and Faint style one line of a menu that its caller redraws in place.
func (r Renderer) Title(emblem, title string) string {
	return r.accent(emblem) + "  " + r.bold("", title)
}

func (r Renderer) Row(text string, current bool) string {
	if current {
		return r.bold(r.p.accent, text)
	}
	return text
}

func (r Renderer) Hint(text string) string  { return r.paint(r.p.warn, text) }
func (r Renderer) Faint(text string) string { return r.meta(text) }

// Style executable examples and remedies, leaving prose and version reports alone.
var commandExample = regexp.MustCompile(
	`eval "\$\(envctl [^\n]*\)"` +
		`|envctl scope [A-Za-z_][A-Za-z_0-9]* (?:shell|command)\b` +
		`|envctl (?:(?:set|ask|peek|list|scope|hide|unhide|remove|skill|migrate|export|run|backup|load|restore|doctor|manifest)\b|--|\[--)[^\n]*`)

func (r Renderer) commands(text string) string {
	if !r.p.enabled || !strings.Contains(text, "envctl ") {
		return text
	}
	return commandExample.ReplaceAllStringFunc(text, func(command string) string {
		return r.bold(r.p.heading, command)
	})
}

func (r Renderer) Line(text string) { fmt.Fprintln(r.w, r.commands(text)) }

func Counted(n int, singular, plural string) string {
	if n == 1 {
		return "1 " + singular
	}
	return fmt.Sprintf("%d %s", n, plural)
}

type MessageKind int

const (
	Bare MessageKind = iota // no mark, no colour
	OK
	Warn
	Fail
	Info
	Typing // a place to type
)

func (r Renderer) messageStyle(kind MessageKind) (string, string) {
	switch kind {
	case OK:
		return "✓", r.p.ok
	case Warn:
		return "⚠", r.p.warn
	case Fail:
		return "✗", r.p.fail
	case Info:
		return "•", r.p.meta
	case Typing:
		return "✎", r.p.accent
	default:
		return "", ""
	}
}

func (r Renderer) Message(kind MessageKind, text, detail string) {
	icon, role := r.messageStyle(kind)
	fmt.Fprintf(r.w, "  %s %s", r.paint(role, icon), r.commands(text))
	if detail != "" {
		fmt.Fprint(r.w, " "+r.meta(detail))
	}
	fmt.Fprintln(r.w)
}

func (r Renderer) Target(kind MessageKind, action, destination, link string, replacement bool) error {
	icon, role := r.messageStyle(kind)
	if _, err := fmt.Fprintf(r.w, "  %s %s\n    Destination: %s\n", r.paint(role, icon), action, destination); err != nil {
		return err
	}
	if link != "" {
		if _, err := fmt.Fprintln(r.w, "    Link to: "+link); err != nil {
			return err
		}
	}
	if replacement {
		if _, err := fmt.Fprintln(r.w, "    Replacement requires --force."); err != nil {
			return err
		}
	}
	return nil
}

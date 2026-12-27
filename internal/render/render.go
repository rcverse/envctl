package render

import (
	"fmt"
	"math"
	"regexp"
)

type ColourMode int

const (
	None ColourMode = iota
	Basic
	Colour256
	Colour256OnLight // for a light background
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
		// Details take the terminal's own text colour: themes set the basic grey close to the background.
		return palette{
			heading: "33",
			accent:  "34",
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
	case Colour256OnLight:
		// Each keeps the hue it has on a dark background, and has a contrast of at least 4.5 to 1 on white.
		return palette{
			heading: "38;5;94",
			accent:  "38;5;25",
			meta:    "38;5;241",
			ok:      "38;5;28",
			warn:    "38;5;130",
			fail:    "38;5;124",
			enabled: true,
		}
	default:
		return palette{}
	}
}

// Linear is how much light a part of a colour gives, both from 0 to 1.
func Linear(part float64) float64 {
	if part <= 0.04045 {
		return part / 12.92
	}
	return math.Pow((part+0.055)/1.055, 2.4)
}

// ink colours text for one terminal. The palette is settled when the first text needs it.
type ink struct{ p func() palette }

func (r ink) paint(role, text string) string {
	if !r.p().enabled || role == "" {
		return text
	}
	return "\x1b[" + role + "m" + text + "\x1b[0m"
}

func (r ink) bold(role, text string) string {
	if !r.p().enabled {
		return text
	}
	if role == "" {
		return "\x1b[1m" + text + "\x1b[0m"
	}
	return "\x1b[1;" + role + "m" + text + "\x1b[0m"
}

func (r ink) accent(text string) string { return r.paint(r.p().accent, text) }
func (r ink) meta(text string) string   { return r.paint(r.p().meta, text) }

// commandExample finds commands to copy. They keep their own colour and never break across lines.
var commandExample = regexp.MustCompile(
	`eval "\$\(envctl [^\n]*\)"` +
		`|envctl scope [A-Za-z_][A-Za-z_0-9]* (?:shell|command)\b` +
		`|envctl (?:(?:set|ask|peek|list|scope|hide|unhide|remove|skill|migrate|scan|export|run|backup|load|restore|doctor|manifest|help)\b|--|\[--)[^\n?]*`)

func Counted(n int, singular, plural string) string {
	if n == 1 {
		return "1 " + singular
	}
	return fmt.Sprintf("%d %s", n, plural)
}

// MessageKind is a mark and its colour.
type MessageKind int

const (
	Bare MessageKind = iota // no mark, no colour
	OK
	Warn
	Fail
	Info
	Typing  // a place to type
	Example // a command to copy, as the last cell of a row
)

func (r ink) mark(kind MessageKind) (string, string) {
	switch kind {
	case OK:
		return "✓", r.p().ok
	case Warn:
		return "⚠", r.p().warn
	case Fail:
		return "✗", r.p().fail
	case Info:
		return "•", r.p().meta
	case Typing:
		return "✎", r.p().accent
	default:
		return "", ""
	}
}

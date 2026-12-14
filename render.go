package main

import (
	"fmt"
	"io"
	"strings"
)

type colourMode int

const (
	colourNone colourMode = iota
	colourBasic
	colour256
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

func emberPalette(mode colourMode) palette {
	switch mode {
	case colourBasic:
		return palette{
			heading: "33",
			accent:  "34",
			meta:    "90",
			ok:      "32",
			warn:    "33",
			fail:    "31",
			enabled: true,
		}
	case colour256:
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

type lineRenderer struct {
	w io.Writer
	p palette
}

func newLineRenderer(w io.Writer, mode colourMode) lineRenderer {
	return lineRenderer{w: w, p: emberPalette(mode)}
}

func (r lineRenderer) paint(role, text string) string {
	if !r.p.enabled || role == "" {
		return text
	}
	return "\x1b[" + role + "m" + text + "\x1b[0m"
}

func (r lineRenderer) bold(role, text string) string {
	if !r.p.enabled {
		return text
	}
	if role == "" {
		return "\x1b[1m" + text + "\x1b[0m"
	}
	return "\x1b[1;" + role + "m" + text + "\x1b[0m"
}

func (r lineRenderer) accent(text string) string { return r.paint(r.p.accent, text) }
func (r lineRenderer) meta(text string) string   { return r.paint(r.p.meta, text) }

func (r lineRenderer) header(command, title string) {
	fmt.Fprintln(r.w, r.bold(r.p.heading, "✦ ENVCTL")+" "+r.meta("/ "+strings.ToUpper(command)))
	fmt.Fprintln(r.w, r.bold("", title))
	r.rule()
}

func (r lineRenderer) rule() { fmt.Fprintln(r.w) }

func (r lineRenderer) section(emblem, title string) {
	fmt.Fprintf(r.w, "%s  %s\n", r.accent(emblem), r.bold("", title))
}

func (r lineRenderer) line(text string) { fmt.Fprintln(r.w, text) }

func counted(n int, singular, plural string) string {
	if n == 1 {
		return "1 " + singular
	}
	return fmt.Sprintf("%d %s", n, plural)
}

func deliverySetting(policy deliveryPolicy) string {
	if policy == policyHidden {
		return "hidden from shell export"
	}
	return "included in shell export"
}

type messageKind int

const (
	messageOK messageKind = iota
	messageWarn
	messageFail
	messageInfo
)

func (r lineRenderer) message(kind messageKind, text, detail string) {
	var icon, role string
	switch kind {
	case messageOK:
		icon, role = "✓", r.p.ok
	case messageWarn:
		icon, role = "⚠", r.p.warn
	case messageFail:
		icon, role = "✗", r.p.fail
	default:
		icon, role = "•", r.p.meta
	}
	fmt.Fprintf(r.w, "  %s %s", r.paint(role, icon), text)
	if detail != "" {
		fmt.Fprint(r.w, " "+r.meta(detail))
	}
	fmt.Fprintln(r.w)
}

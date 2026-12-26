package render

import (
	"bytes"
	"testing"
)

func TestPaletteEmber256Roles(t *testing.T) {
	p := emberPalette(Colour256)
	want := palette{
		heading: "38;5;223",
		accent:  "38;5;153",
		meta:    "38;5;250",
		ok:      "38;5;193",
		warn:    "38;5;179",
		fail:    "38;5;174",
		enabled: true,
	}
	if p != want {
		t.Errorf("Ember 256-colour palette = %#v, want %#v", p, want)
	}
}

func TestPaletteBasicAndNoColour(t *testing.T) {
	basic := emberPalette(Basic)
	wantBasic := palette{
		heading: "33",
		accent:  "34",
		meta:    "", // the terminal's own text colour, which every theme keeps readable
		ok:      "32",
		warn:    "33",
		fail:    "31",
		enabled: true,
	}
	if basic != wantBasic {
		t.Errorf("Ember basic palette = %#v, want %#v", basic, wantBasic)
	}
	if plain := emberPalette(None); plain != (palette{}) {
		t.Errorf("no-colour palette = %#v, want no styling", plain)
	}
}

func TestCommandEmphasis(t *testing.T) {
	const example = "envctl run --only API_TOKEN -- ./my-command"
	const hook = "eval \"$(envctl export)\""
	for _, tc := range []struct {
		mode       ColourMode
		start, end string
	}{
		{None, "", ""}, {Basic, "\x1b[1;33m", "\x1b[0m"}, {Colour256, "\x1b[1;38;5;223m", "\x1b[0m"},
	} {
		var out bytes.Buffer
		p := NewPage(&out, tc.mode, wide(80))
		p.Text(example)
		p.Detail(hook)
		p.Detail("Create a backup with: envctl backup")
		p.Text("Your shell finds envctl 0.5.0.")
		want := "  " + tc.start + example + tc.end + "\n    " + tc.start + hook + tc.end + "\n    Create a backup with: " + tc.start + "envctl backup" + tc.end + "\n  Your shell finds envctl 0.5.0.\n"
		if out.String() != want {
			t.Errorf("mode %d: got %q, want %q", tc.mode, out.String(), want)
		}
	}
}

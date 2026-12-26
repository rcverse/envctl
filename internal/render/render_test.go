package render

import (
	"bytes"
	"fmt"
	"testing"
)

func always(mode ColourMode) func() ColourMode { return func() ColourMode { return mode } }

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
		p := NewPage(&out, always(tc.mode), wide(80))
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

// The figures are the colour table of xterm: 6 steps for each part from 16 on, and 24 greys from 232 on.
func TestColoursOnLightCanBeRead(t *testing.T) {
	p := emberPalette(Colour256OnLight)
	for role, code := range map[string]string{"heading": p.heading, "accent": p.accent, "meta": p.meta, "ok": p.ok, "warn": p.warn, "fail": p.fail} {
		var n int
		if _, err := fmt.Sscanf(code, "38;5;%d", &n); err != nil {
			t.Fatalf("%s: %v", role, err)
		}
		steps := []float64{0, 95, 135, 175, 215, 255}
		parts := []float64{float64(8 + 10*(n-232)), float64(8 + 10*(n-232)), float64(8 + 10*(n-232))}
		if n < 232 {
			parts = []float64{steps[(n-16)/36], steps[(n-16)/6%6], steps[(n-16)%6]}
		}
		light := 0.2126*Linear(parts[0]/255) + 0.7152*Linear(parts[1]/255) + 0.0722*Linear(parts[2]/255)
		if contrast := 1.05 / (light + 0.05); contrast < 4.5 {
			t.Errorf("%s has a contrast of %.2f to 1 on white, want at least 4.5", role, contrast)
		}
	}
}

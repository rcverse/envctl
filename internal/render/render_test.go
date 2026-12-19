package render

import (
	"bytes"
	"strings"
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
		meta:    "90",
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

func TestRenderColourFormsPreserveLayout(t *testing.T) {
	for _, tt := range []struct {
		name string
		mode ColourMode
		want string
	}{
		{
			name: "256 colour",
			mode: Colour256,
			want: "\x1b[1;38;5;223m✦ ENVCTL\x1b[0m \x1b[38;5;250m/ SET\x1b[0m\n" +
				"\x1b[1mStore a credential\x1b[0m\n\n" +
				"\x1b[38;5;153m◇\x1b[0m  \x1b[1mCredential\x1b[0m\n" +
				"  \x1b[38;5;193m✓\x1b[0m Saved \x1b[38;5;250m· verified\x1b[0m\n" +
				"  \x1b[38;5;179m⚠\x1b[0m Missing\n" +
				"  \x1b[38;5;174m✗\x1b[0m Failed\n" +
				"  \x1b[38;5;250m•\x1b[0m Finish\n",
		},
		{
			name: "basic colour",
			mode: Basic,
			want: "\x1b[1;33m✦ ENVCTL\x1b[0m \x1b[90m/ SET\x1b[0m\n" +
				"\x1b[1mStore a credential\x1b[0m\n\n" +
				"\x1b[34m◇\x1b[0m  \x1b[1mCredential\x1b[0m\n" +
				"  \x1b[32m✓\x1b[0m Saved \x1b[90m· verified\x1b[0m\n" +
				"  \x1b[33m⚠\x1b[0m Missing\n" +
				"  \x1b[31m✗\x1b[0m Failed\n" +
				"  \x1b[90m•\x1b[0m Finish\n",
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var out bytes.Buffer
			r := New(&out, tt.mode)
			r.Header("set", "Store a credential")
			r.Section("◇", "Credential")
			r.Message(OK, "Saved", "· verified")
			r.Message(Warn, "Missing", "")
			r.Message(Fail, "Failed", "")
			r.Message(Info, "Finish", "")
			if out.String() != tt.want {
				t.Errorf("rendered grammar = %q, want %q", out.String(), tt.want)
			}
		})
	}
}

func TestRenderTaskLedFlowWithoutColour(t *testing.T) {
	var out bytes.Buffer
	r := New(&out, None)
	r.Header("set", "Store a credential")
	r.Section("◇", "Credential")
	r.Line("    OPENAI_API_KEY " + r.meta("· new"))
	r.Rule()
	r.Section("✎", "Secret")
	r.Line("    Value    " + r.accent(strings.Repeat("•", 12)) + " " + r.meta("12 chars"))
	r.Line("    Confirm  " + r.accent(strings.Repeat("•", 12)) + " " + r.meta("12 chars"))
	r.Rule()
	r.Section("✧", "Result")
	r.Message(OK, "OPENAI_API_KEY set", "· read-back verified")
	r.Message(Warn, "DATABASE_URL is missing from the Keychain; skipping", "")
	r.Message(Fail, "The two entries did not match; nothing was stored", "")
	r.Message(Info, "Press Enter to finish; Ctrl-C cancels", "")

	want := "✦ ENVCTL / SET\n" +
		"Store a credential\n" +
		"\n" +
		"◇  Credential\n" +
		"    OPENAI_API_KEY · new\n" +
		"\n" +
		"✎  Secret\n" +
		"    Value    " + strings.Repeat("•", 12) + " 12 chars\n" +
		"    Confirm  " + strings.Repeat("•", 12) + " 12 chars\n" +
		"\n" +
		"✧  Result\n" +
		"  ✓ OPENAI_API_KEY set · read-back verified\n" +
		"  ⚠ DATABASE_URL is missing from the Keychain; skipping\n" +
		"  ✗ The two entries did not match; nothing was stored\n" +
		"  • Press Enter to finish; Ctrl-C cancels\n"
	if out.String() != want {
		t.Errorf("rendered flow =\n%q\nwant\n%q", out.String(), want)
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
		r := New(&out, tc.mode)
		r.Line("  " + example + "\n    " + hook)
		r.Line("    Create a backup with: envctl backup")
		r.Line("Your shell finds envctl 0.5.0.")
		want := "  " + tc.start + example + tc.end + "\n    " + tc.start + hook + tc.end + "\n    Create a backup with: " + tc.start + "envctl backup" + tc.end + "\nYour shell finds envctl 0.5.0.\n"
		if out.String() != want {
			t.Errorf("mode %d: got %q, want %q", tc.mode, out.String(), want)
		}
	}
}

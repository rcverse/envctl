package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestPaletteEmber256Roles(t *testing.T) {
	p := emberPalette(colour256)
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
	basic := emberPalette(colourBasic)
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
	if plain := emberPalette(colourNone); plain != (palette{}) {
		t.Errorf("no-colour palette = %#v, want no styling", plain)
	}
}

func TestRenderColourFormsPreserveLayout(t *testing.T) {
	for _, tt := range []struct {
		name string
		mode colourMode
		want string
	}{
		{
			name: "256 colour",
			mode: colour256,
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
			mode: colourBasic,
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
			r := newLineRenderer(&out, tt.mode)
			r.header("set", "Store a credential")
			r.section("◇", "Credential")
			r.message(messageOK, "Saved", "· verified")
			r.message(messageWarn, "Missing", "")
			r.message(messageFail, "Failed", "")
			r.message(messageInfo, "Finish", "")
			if out.String() != tt.want {
				t.Errorf("rendered grammar = %q, want %q", out.String(), tt.want)
			}
		})
	}
}

func TestRenderTaskLedFlowWithoutColour(t *testing.T) {
	var out bytes.Buffer
	r := newLineRenderer(&out, colourNone)
	r.header("set", "Store a credential")
	r.section("◇", "Credential")
	r.line("    OPENAI_API_KEY " + r.meta("· new"))
	r.rule()
	r.section("✎", "Secret")
	r.line("    Value    " + r.accent(strings.Repeat("•", 12)) + " " + r.meta("12 chars"))
	r.line("    Confirm  " + r.accent(strings.Repeat("•", 12)) + " " + r.meta("12 chars"))
	r.rule()
	r.section("✧", "Result")
	r.message(messageOK, "OPENAI_API_KEY set", "· read-back verified")
	r.message(messageWarn, "DATABASE_URL is missing from the Keychain; skipping", "")
	r.message(messageFail, "The two entries did not match; nothing was stored", "")
	r.message(messageInfo, "Press Enter to finish; Ctrl-C cancels", "")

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

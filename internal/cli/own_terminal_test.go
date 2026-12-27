package cli

import (
	"strings"
	"testing"
	"time"

	"github.com/rcverse/envctl/internal/store"
)

const (
	atMenu, atValue, atKeep = "with envctl run --only.", "\n  Value     ", "Ctrl-C cancels."
	marksOn, marksOff       = "\x1b[?2004h", "\x1b[?2004l" // round a paste
)

func plainMarks(screen string) string {
	return strings.NewReplacer(marksOn, "", marksOff, "").Replace(screen)
}

// One source holds the steps and the words, so whatever a person does, the terminal that set was started in shows what
// the window shows, between one title and one outcome.
func TestSetAsksHereAsTheWindowDoes(t *testing.T) {
	const key = "ky-Rr-synthetic-pasted-0123456789"
	chosen := menuStep{wait: atMenu, input: "\r"}
	typed := func(input string) menuStep { return menuStep{wait: atValue, input: input} }
	kept := menuStep{wait: atKeep, input: "\r"}
	for label, tc := range map[string]struct {
		steps []menuStep
		scope store.Policy // empty when nothing is saved
	}{
		"saved":                     {[]menuStep{chosen, typed(key + "\r"), kept}, store.Hidden},
		"for Shell":                 {[]menuStep{{wait: atMenu, input: arrowUp}, {wait: "> ◆ Shell", input: "\r"}, typed(key + "\r"), kept}, store.Export},
		"a marked paste":            {[]menuStep{chosen, typed("\x1b[200~" + key + "\n\x1b[201~"), {wait: "•", input: "\r"}, kept}, store.Hidden},
		"pasted at the menu":        {[]menuStep{{wait: atMenu, input: key + "\r"}, {wait: "First choose with", input: "\r"}, typed(key + "\r"), kept}, store.Hidden},
		"started again":             {[]menuStep{chosen, typed("another\r"), {wait: atKeep, input: "r"}, typed(key + "\r"), kept}, store.Hidden},
		"pasted at the question":    {[]menuStep{chosen, typed(key + "\r"), {wait: atKeep, input: "ky-again\n"}, after(300*time.Millisecond, "\r")}, store.Hidden},
		"nothing typed":             {[]menuStep{chosen, typed("\r")}, ""},
		"Ctrl-C at the menu":        {[]menuStep{{wait: atMenu, input: "\x03"}}, ""},
		"Escape at the menu":        {[]menuStep{{wait: atMenu, input: "\x1b"}}, ""},
		"Ctrl-C at the value":       {[]menuStep{chosen, typed("ky-\x03")}, ""},
		"Ctrl-C at the question":    {[]menuStep{chosen, typed(key + "\r"), {wait: atKeep, input: "\x03"}}, ""},
		"two lines":                 {[]menuStep{chosen, typed("\x1b[200~ky-one\nky-two\x1b[201~")}, ""},
		"a character it cannot use": {[]menuStep{chosen, typed("ky-\t")}, ""},
	} {
		t.Run(label, func(t *testing.T) {
			t.Parallel()
			_, window := promptOnATerminal(t, "", []string{"NO_COLOR=1"}, tc.steps...)
			f := newScreenFixture(t, false)
			here, code := f.run("set MY_TOKEN", []string{"ENVCTL_TERMINAL=none", "ENVCTL_TEST_MIGRATE_COLUMNS=100"}, tc.steps...)
			window, here = plainMarks(window), plainMarks(here)

			window, closed := strings.CutSuffix(window, "\n    You can close this window.\n")
			at := strings.LastIndex(window, "\n") + 1
			window, words := window[:at], window[at:]
			if tc.scope != "" {
				words = "  ✓ Saved MY_TOKEN."
			}
			want := strings.Replace(window, "/ ENTRY", "/ SET", 1) + words + "\n"
			// The backup in this made-up home does not have the new key, which is said after every change.
			here, _, _ = strings.Cut(here, "  ⚠ Your last backup")
			if !closed || here != want {
				t.Errorf("here\n%s\nwant\n%s", here, want)
			}
			if (code == exitOK) != (tc.scope != "") || strings.Contains(here, "ky-") {
				t.Errorf("exit %d, screen\n%s", code, here)
			}
			value := ""
			if tc.scope != "" {
				value = key
			}
			f.wantSaved("MY_TOKEN", value, tc.scope)
		})
	}
}

func TestSetHereGoesToTheValueWhenTheScopeIsKnown(t *testing.T) {
	for args, want := range map[string]struct {
		title, saved string
		scope        store.Policy
	}{
		"NEW_KEY --scope shell": {"Save a key", "Saved NEW_KEY.", store.Export},
		"NEW_KEY --hide":        {"Save a key", "Saved NEW_KEY.", store.Hidden},
		"TWO_KEY":               {"Replace a key's value", "Saved the new value of TWO_KEY.", store.Hidden},
	} {
		t.Run(args, func(t *testing.T) {
			t.Parallel()
			f := newScreenFixture(t, false)
			screen, code := f.run("set "+args, []string{"ENVCTL_TERMINAL=none"}, menuStep{wait: atValue, input: "ky-synthetic\r"}, menuStep{wait: atKeep, input: "\r"})
			if code != exitOK || !strings.HasPrefix(screen, "✦ ENVCTL / SET\n  "+want.title+"\n\n◇ Key\n") || !strings.Contains(screen, "\n"+marksOff+"  ✓ "+want.saved+"\n") || strings.Contains(screen, "Choose") {
				t.Errorf("exit %d, screen\n%q", code, screen)
			}
			f.wantSaved(strings.Fields(args)[0], "ky-synthetic", want.scope)
		})
	}
}

func TestSetHereRunsOutOfTime(t *testing.T) {
	r := newFirstWindow(t, "set NEW_KEY", aroundWindow, "ENVCTL_TEST_WINDOW_LIMIT=700ms")
	screen, _ := driveMenu(t, r.cmd, menuStep{wait: atMenu, input: "\r"}, menuStep{wait: atValue, input: "ky-"})
	if !strings.Contains(plainMarks(screen), "•••\n  ✗ Time ran out. Nothing was saved.\nexit 1\n") {
		t.Errorf("screen\n%q", screen)
	}
	r.clean(screen)
}

func TestTheHomePageAsksForTheKeyHere(t *testing.T) {
	r := newFirstWindow(t, "", aroundWindow, "ENVCTL_TEST_MIGRATE_COLUMNS=80")
	r.save("LOST_KEY")
	screen, _ := driveMenu(t, r.cmd, press(strings.Repeat(arrowDown, 2)+"\r"), menuStep{wait: "Name: ", input: "NEW_KEY\r"},
		menuStep{wait: atMenu, input: "\r"}, menuStep{wait: atValue, input: pastedKey + "\r"}, menuStep{wait: atKeep, input: "\r"})
	r.clean(screen)
	if !strings.Contains(screen, "✎ Name: NEW_KEY\n\n  Save a key\n\n◇ Key\n  NEW_KEY   new\n") || strings.Count(screen, "✦") != 1 {
		t.Errorf("screen\n%s", screen)
	}
	r.wantSaved("NEW_KEY", pastedKey, store.Hidden)
}

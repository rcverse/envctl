package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/rcverse/envctl/internal/entry"
	"github.com/rcverse/envctl/internal/store"
)

// The entry window asks for the background too, and what the terminal answers never meets a key.
func TestEntryWindowFollowsTheBackground(t *testing.T) {
	if _, set := os.LookupEnv("NO_COLOR"); set {
		t.Skip("NO_COLOR is set")
	}
	const key = "ky-Rr-synthetic-pasted-0123456789"
	const value, keep, menu, early = "  Value     ", "Ctrl-C cancels.", "choose this.", "First choose with the arrow keys"
	white := saysWhite + saysKind
	ask := func(input string) menuStep { return menuStep{wait: backgroundQuestion, input: input} }
	save := []menuStep{{wait: value, input: key + "\r"}, {wait: keep, input: "\r"}}
	with := func(steps ...menuStep) []menuStep { return steps }
	later := func(input string) menuStep { return after(300*time.Millisecond, input) }
	saved := []menuStep{later("\r"), {wait: keep, input: "\r"}}
	var byHand []menuStep
	for i, char := range key {
		if i == 3 {
			byHand = append(byHand, menuStep{input: white})
		}
		byHand = append(byHand, after(70*time.Millisecond, string(char)))
	}
	for _, tc := range []struct {
		label string
		scope store.Policy
		steps []menuStep
		title string
	}{
		{"white", store.Export, append(with(ask(white)), save...), darkTitle},
		{"dark", store.Export, append(with(ask(saysDark+saysKind)), save...), paleTitle},
		{"cream, in two digits", store.Export, append(with(ask("\x1b]11;rgb:fd/f6/e3\x1b\\"+saysKind)), save...), darkTitle},
		{"only its kind", store.Export, append(with(ask(saysKind)), save...), basicTitle},
		{"no answer", store.Export, append(with(ask("")), save...), basicTitle},
		{"no colour in it", store.Export, append(with(ask("\x1b]11;no colour\x07"+saysKind)), save...), basicTitle},
		{"a paste before the answer", store.Export, append(with(ask(key+white)), saved...), darkTitle},
		{"a paste round the answer", store.Export, with(ask(key[:9]+saysWhite+key[9:20]+saysKind+key[20:]+"\n"), menuStep{wait: keep, input: "\r"}), darkTitle},
		{"a paste in two parts", store.Export, append(with(ask(key[:9]+white), after(80*time.Millisecond, key[9:])), saved...), darkTitle},
		{"typed by hand", store.Export, append(append(with(ask("")), byHand...), saved...), darkTitle},
		{"a paste in two parts, at the menu", "", append(with(ask(key[:9]+white), after(80*time.Millisecond, key[9:]), later("\r")), save...), darkTitle},
		{"a paste after the answer", store.Export, with(ask(white+key+"\n"), menuStep{wait: keep, input: "\r"}), darkTitle},
		{"a paste round the answer, at the menu", "", append(with(ask(key[:9]+white+key[9:]+"\n"), menuStep{wait: early, input: "\r"}), save...), darkTitle},
		{"a late answer inside a key", store.Export, with(ask(""), menuStep{wait: value, input: key[:9] + white + key[9:]}, later("\r"), menuStep{wait: keep, input: "\r"}), basicTitle},
		{"a late answer with the other ending", store.Export, with(ask(""), menuStep{wait: value, input: key[:9] + saysDark + saysKind + key[9:]}, later("\r"), menuStep{wait: keep, input: "\r"}), basicTitle},
		{"a late answer at the menu", "", append(with(ask(""), menuStep{wait: menu, input: white}, later("\r")), save...), basicTitle},
		{"a late answer at the last question", store.Export, with(ask(""), menuStep{wait: value, input: key + "\r"}, menuStep{wait: keep, input: white}, later("\r")), basicTitle},
	} {
		t.Run(tc.label, func(t *testing.T) {
			t.Parallel()
			got, screen := promptOnATerminal(t, tc.scope, nil, tc.steps...)
			if got.err != nil || got.value != key {
				t.Errorf("saved %d of %d characters, error %v; screen\n%q", len(got.value), len(key), got.err, screen)
			}
			if !strings.Contains(screen, tc.title) {
				t.Errorf("the page has no %q:\n%q", tc.title, screen)
			}
			for _, part := range []string{"synthetic", "ky-", "rgb:", "?1;2"} {
				if strings.Contains(screen, part) {
					t.Errorf("the window shows %q:\n%q", part, screen)
				}
			}
		})
	}
	t.Run("a late answer in two parts", func(t *testing.T) {
		for _, late := range []string{saysDark, saysWhite} {
			got, screen := promptOnATerminal(t, store.Export, nil, ask(""), menuStep{wait: value, input: key + late[:len(late)-1]},
				// The window has read the key once its last dot stands there. A slow machine is long over 0.2 seconds late.
				menuStep{wait: strings.Repeat("\x1b[34m•\x1b[0m", len(key)), before: func() { time.Sleep(time.Second) }, input: late[len(late)-1:]})
			if got.err == nil || got.value != "" || !strings.Contains(screen, "a character that envctl cannot save") {
				t.Errorf("saved %d characters, error %v, screen %q", len(got.value), got.err, screen)
			}
		}
	})
	t.Run("Ctrl-C at the question", func(t *testing.T) {
		for _, scope := range []store.Policy{store.Export, ""} {
			got, screen := promptOnATerminal(t, scope, nil, ask("\x03"+white))
			if got.err == nil || !strings.Contains(screen, "Cancelled. Nothing was saved.") {
				t.Errorf("error %v, screen %q", got.err, screen)
			}
		}
	})
}

func TestPeekWindowFollowsTheBackground(t *testing.T) {
	if _, set := os.LookupEnv("NO_COLOR"); set {
		t.Skip("NO_COLOR is set")
	}
	for _, tc := range []struct{ label, answer, title string }{
		{"white", saysWhite + saysKind, darkTitle},
		{"dark", saysDark + saysKind, paleTitle},
		{"no answer", "", basicTitle},
		{"late", "late", basicTitle},
		{"Enter typed with the answer", "\n" + saysWhite + "\n" + saysKind, darkTitle},
	} {
		t.Run(tc.label, func(t *testing.T) {
			t.Parallel()
			launcher := make(scriptLauncher, 1)
			done := make(chan error, 1)
			go func() {
				done <- (&Entry{launcher: launcher, timeout: 8 * time.Second, poll: 5 * time.Millisecond}).Peek("MY_TOKEN", "abcdefghijkl")
			}()
			cmd := ptyCommand(limited(t), "/bin/zsh", "-fc", "/bin/stty cols 100 rows 40; /bin/zsh "+<-launcher+`; stty -a | grep -oE -- "-?(icanon|echo) " | sort -u | tr -d "\n"; print "[end]"`)
			cmd.Env = append(os.Environ(), "TERM=xterm-256color")
			answer, late := tc.answer, ""
			if answer == "late" {
				answer, late = "", saysWhite+saysKind
			}
			screen, _ := driveMenu(t, cmd, menuStep{wait: backgroundQuestion, input: answer},
				menuStep{wait: "abcd…ijkl", input: late}, menuStep{before: func() {
					select {
					case <-done:
						t.Error("the window closed before anyone could read it")
						done <- nil
					case <-time.After(300 * time.Millisecond):
					}
				}, input: "\n"})
			if err := <-done; err != nil || !strings.Contains(screen, tc.title) || strings.Contains(screen, "rgb:") || strings.Contains(screen, "?1;2") {
				t.Errorf("error %v, want %q in\n%q", err, tc.title, screen)
			}
			if !strings.Contains(screen, "echo icanon [end]") {
				t.Errorf("the terminal is not as it was: %q", screen)
			}
		})
	}
}

// With no terminal to ask, and with other kinds of terminal, the scripts never ask.
func TestWindowsAskOnlyATerminalWith256Colours(t *testing.T) {
	path := filepath.Join(t.TempDir(), "window.command")
	script := entry.Script(filepath.Join(t.TempDir(), "gone"), "MY_TOKEN", false, time.Minute, "shell")
	if err := os.WriteFile(path, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	for _, env := range []string{"TERM=xterm-ghostty", "TERM=xterm", "TERM=dumb", "NO_COLOR=1"} {
		cmd := ptyCommand(limited(t), "/bin/zsh", path)
		cmd.Env = append(os.Environ(), "TERM=xterm-256color", env)
		if screen, _ := driveMenu(t, cmd, menuStep{wait: "  Value     ", input: "\x03"}); strings.Contains(screen, "]11;?") {
			t.Errorf("%s: the window asked for the background", env)
		}
	}
}

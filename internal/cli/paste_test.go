package cli

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/rcverse/envctl/internal/store"
)

// scriptLauncher hands the window's script to the test, which runs it on a real terminal.
type scriptLauncher chan string

func (l scriptLauncher) Launch(script string) error {
	l <- script
	return nil
}

type prompted struct {
	value string
	scope store.Policy
	err   error
}

// promptOnATerminal runs the real entry window on a pseudo-terminal, with an empty scope when the window asks
// for it.
func promptOnATerminal(t *testing.T, scope store.Policy, env []string, steps ...menuStep) (prompted, string) {
	t.Helper()
	launcher := make(scriptLauncher, 1)
	done := make(chan prompted, 1)
	go func() {
		e := &Entry{launcher: launcher, timeout: 8 * time.Second, poll: 5 * time.Millisecond}
		value, scope, err := e.Prompt("MY_TOKEN", false, scope)
		done <- prompted{value, scope, err}
	}()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	cmd := ptyCommand(ctx, "/bin/zsh", "-fc", "/bin/stty cols 100 rows 40; exec /bin/zsh "+<-launcher)
	cmd.Env = append(append(os.Environ(), "TERM=xterm-256color"), env...)
	screen, _ := driveMenu(t, cmd, steps...)
	return <-done, screen
}

// People copy a key from a web page, often with a line break, and paste it when the window opens.
func TestPastingAKey(t *testing.T) {
	const key, other = "ky-Rr-synthetic-pasted-0123456789", "ky-synthetic-second-9876543210"
	marked := func(text string) string { return "\x1b[200~" + text + "\x1b[201~" }
	menu, early := "with envctl run --only.", "First choose with the arrow keys and Enter. Then paste your key."
	const value, keep = "\n  Value     ", "Ctrl-C cancels."
	// later is typed by a person, well after the paste before it.
	later := func(input string) menuStep {
		return menuStep{before: func() { time.Sleep(300 * time.Millisecond) }, input: input}
	}
	for _, tc := range []struct {
		label string
		steps []menuStep
		value string
		scope store.Policy
	}{
		{"marked", []menuStep{{wait: menu, input: "\r"}, {wait: value, input: marked(key)}, {wait: "•", input: "\r"}, {wait: keep, input: "\r"}}, key, store.Hidden},
		{"marked, with a line break", []menuStep{{wait: menu, input: "\r"}, {wait: value, input: marked(key + "\n")}, {wait: "•", input: "\r"}, {wait: keep, input: "\r"}}, key, store.Hidden},
		{"marked, breaks at both ends", []menuStep{{wait: menu, input: "\r"}, {wait: value, input: marked("\r\n" + key + "\r\n")}, {wait: "•", input: "\r"}, {wait: keep, input: "\r"}}, key, store.Hidden},
		{"unmarked, with a line break", []menuStep{{wait: menu, input: "\r"}, {wait: value, input: key + "\n"}, {wait: keep, input: "\r"}}, key, store.Hidden},
		{"too early, marked", []menuStep{{wait: menu, input: marked(key + "\n")}, {wait: early, input: "\r"}, {wait: value, input: marked(key)}, {wait: "•", input: "\r"}, {wait: keep, input: "\r"}}, key, store.Hidden},
		{"too early, unmarked", []menuStep{{wait: menu, input: key + "\n"}, {wait: early, input: arrowUp}, {wait: "> ◆ Shell", input: "\r"}, {wait: value, input: key + "\r"}, {wait: keep, input: "\r"}}, key, store.Export},
		{"too early, unmarked, a line break first", []menuStep{{wait: menu, input: "\r" + key + "\r"}, {wait: early, input: "\r"}, {wait: value, input: key + "\r"}, {wait: keep, input: "\r"}}, key, store.Hidden},
		{"other arrows", []menuStep{{wait: menu, input: "\x1b[C\x1b[D\x1b[5~"}, later(arrowUp), {wait: "> ◆ Shell", input: "\r"}, {wait: value, input: key + "\r"}, {wait: keep, input: "\r"}}, key, store.Export},
		{"down, as the 0.7.0 skill says for Command", []menuStep{{wait: menu, input: arrowDown}, later("\r"), {wait: value, input: key + "\r"}, {wait: keep, input: "\r"}}, key, store.Hidden},
		{"up twice, then down", []menuStep{{wait: menu, input: arrowUp}, {wait: "> ◆ Shell", input: arrowUp}, later(arrowDown), {wait: "> ◇ Command", input: "\r"}, {wait: value, input: key + "\r"}, {wait: keep, input: "\r"}}, key, store.Hidden},
		{"start again", []menuStep{{wait: menu, input: "\r"}, {wait: value, input: other + "\r"}, {wait: keep, input: "r"}, {wait: value, input: marked(key)}, {wait: "•", input: "\r"}, {wait: keep, input: "\r"}}, key, store.Hidden},
		{"pasted again at the question, marked", []menuStep{{wait: menu, input: "\r"}, {wait: value, input: marked(key)}, {wait: "•", input: "\r"}, {wait: keep, input: marked(other + "\n")}, later("\r")}, key, store.Hidden},
		{"pasted again at the question, unmarked", []menuStep{{wait: menu, input: "\r"}, {wait: value, input: marked(key)}, {wait: "•", input: "\r"}, {wait: keep, input: "Rr" + other + "\n"}, later("\r")}, key, store.Hidden},
	} {
		t.Run(tc.label, func(t *testing.T) {
			t.Parallel()
			got, screen := promptOnATerminal(t, "", []string{"NO_COLOR=1"}, tc.steps...)
			if got.err != nil || got.value != tc.value || got.scope != tc.scope {
				t.Errorf("saved %d characters as %q, error %v; screen\n%s", len(got.value), got.scope, got.err, screen)
			}
			if strings.Contains(screen, "synthetic") || strings.Contains(screen, "ky-") {
				t.Errorf("the window shows part of a paste:\n%s", screen)
			}
			if !strings.HasSuffix(screen, "\x1b[?2004l") && !strings.Contains(screen, "\x1b[?2004l") {
				t.Error("the window leaves the terminal marking pastes")
			}
		})
	}
}

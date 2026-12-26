package cli

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/rcverse/envctl/internal/render"
)

const (
	saysWhite = "\x1b]11;rgb:ffff/ffff/ffff\x07"
	saysDark  = "\x1b]11;rgb:1e1e/1e1e/1e1e\x1b\\"
	saysKind  = "\x1b[?1;2c"

	paleTitle  = "\x1b[1;38;5;223m✦ ENVCTL"
	darkTitle  = "\x1b[1;38;5;94m✦ ENVCTL"
	basicTitle = "\x1b[1;33m✦ ENVCTL"
)

func TestColoursForAnAnswer(t *testing.T) {
	for _, tc := range []struct {
		label, heard string
		want         render.ColourMode
	}{
		{"white", saysWhite + saysKind, render.Colour256OnLight},
		{"white, two digits", "\x1b]11;rgb:ff/ff/ff\x07", render.Colour256OnLight},
		{"cream", "\x1b]11;rgb:fdfd/f6f6/e3e3\x07", render.Colour256OnLight},
		{"with an opacity", "\x1b]11;rgba:ffff/ffff/ffff/ffff\x07", render.Basic},
		{"dark", saysDark + saysKind, render.Colour256},
		{"black", "\x1b]11;rgb:0/0/0\x07", render.Colour256},
		{"dark blue", "\x1b]11;rgb:213d/2743/33e7\x07" + saysKind, render.Colour256},
		{"only its kind", saysKind, render.Basic},
		{"nothing", "", render.Basic},
		{"cut off", "\x1b]11;rgb:ffff/ff", render.Basic},
		{"no colour", "\x1b]11;rgb:white\x07", render.Basic},
	} {
		if got := coloursFor([]byte(tc.heard)); got != tc.want {
			t.Errorf("%s: got %d, want %d", tc.label, got, tc.want)
		}
	}
}

// inColour is a fixture whose terminal has 256 colours.
func inColour(t *testing.T) *migrateFixture {
	f := newScreenFixture(t, false).migrateFixture
	f.env = slices.DeleteFunc(f.env, func(set string) bool { return set == "NO_COLOR=1" || set == "TERM=xterm" })
	f.env = append(f.env, "TERM=xterm-256color")
	return f
}

func TestPagesFollowTheBackground(t *testing.T) {
	for _, tc := range []struct{ label, answer, want string }{
		{"white", saysWhite + saysKind, darkTitle},
		{"dark", saysDark + saysKind, paleTitle},
		{"only its kind", saysKind, basicTitle},
		{"nothing", "", basicTitle},
	} {
		t.Run(tc.label, func(t *testing.T) {
			t.Parallel()
			f := inColour(t)
			began := time.Now()
			screen, code := f.run("list", nil, menuStep{wait: backgroundQuestion, input: tc.answer})
			if code != exitOK || !strings.Contains(screen, tc.want) {
				t.Errorf("exit %d, the page has no %q:\n%q", code, tc.want, screen)
			}
			if strings.Contains(screen, "rgb:") || strings.Contains(screen, "?1;2") {
				t.Errorf("the answer shows on the screen: %q", screen)
			}
			if tc.answer != "" && time.Since(began) > 900*time.Millisecond+backgroundLimit/2 {
				t.Errorf("an answered question took %v", time.Since(began))
			}
		})
	}
}

// afterwards runs envctl list in a shell on one terminal, then shows what that terminal still holds for the
// shell.
func afterwards(t *testing.T, list string, steps ...menuStep) string {
	t.Helper()
	f := inColour(t)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	script := list + `; print -r -- "exit $?"; stty -a | grep -oE -- "-?(icanon|echo) " | sort -u | tr -d "\n"; print "[ready]"; IFS= read -r -t 5 line; print -r -- "next line: ${(q)line}"`
	cmd := ptyCommand(ctx, "/bin/zsh", "-fc", script)
	cmd.Env = append(f.env, "ENVCTL="+os.Args[0], "ENVCTL_TEST_MIGRATE_ARGS=list")
	screen, _ := driveMenu(t, cmd, steps...)
	if !strings.Contains(screen, "\necho icanon [ready]") {
		t.Errorf("the terminal is not as it was: %q", screen)
	}
	return screen
}

func TestKeysTypedAroundTheQuestionReachTheShell(t *testing.T) {
	for _, tc := range []struct {
		label, list string
		steps       []menuStep
	}{
		{"before it", "sleep 0.4; $ENVCTL", []menuStep{{input: "gits"}, {wait: "[ready]", input: "tatus\n"}}},
		{"a whole line before it", "sleep 0.4; $ENVCTL", []menuStep{{input: "gitstatus\n"}, {wait: "[ready]"}}},
		{"with the answer", "$ENVCTL", []menuStep{{wait: backgroundQuestion, input: "git" + saysWhite + "s\x1b[A" + saysKind}, {wait: "[ready]", input: "tatus\n"}}},
		{"after it", "$ENVCTL", []menuStep{{wait: backgroundQuestion, input: saysWhite + saysKind}, {wait: "[ready]", input: "gitstatus\n"}}},
	} {
		t.Run(tc.label, func(t *testing.T) {
			t.Parallel()
			if screen := afterwards(t, tc.list, tc.steps...); !strings.Contains(screen, "next line: gitstatus\n") {
				t.Errorf("the shell did not get what was typed: %q", screen)
			}
		})
	}
}

// Only plain keys can be put back, so others typed before the question must never be read.
func TestAnArrowTypedBeforeTheQuestionStays(t *testing.T) {
	screen := afterwards(t, "sleep 0.4; $ENVCTL", menuStep{input: "gits\x1b[D"}, menuStep{wait: "[ready]", input: "tatus\n"})
	if _, line, _ := strings.Cut(screen, "next line: "); !strings.Contains(line, "[Dtatus") {
		t.Errorf("the shell did not get the arrow: %q", screen)
	}
}

func TestAnOddAnswerStaysOutOfTheShell(t *testing.T) {
	for _, odd := range []string{"\x1b]11;no colour\x07", "\x1bPodd\x1b\\", "\x1b]11;rgb:ffff"} {
		screen := afterwards(t, "$ENVCTL", menuStep{wait: backgroundQuestion, input: odd + saysKind}, menuStep{wait: "[ready]", input: "x\n"})
		if !strings.Contains(screen, "next line: x\n") {
			t.Errorf("after %q the shell got more than was typed: %q", odd, screen)
		}
	}
}

// Without the check, the system stops a background job that touches the terminal, and wait never ends.
func TestABackgroundJobIsNotStopped(t *testing.T) {
	screen := afterwards(t, `setopt monitor; $ENVCTL & wait $!`, menuStep{wait: "[ready]", input: "x\n"})
	if !strings.Contains(screen, "ONE_KEY") || !strings.Contains(screen, "exit 0") || strings.Contains(screen, backgroundQuestion) {
		t.Errorf("envctl list & printed %q", screen)
	}
}

func TestAnInterruptDuringTheQuestionEndsEnvctl(t *testing.T) {
	screen := afterwards(t, `trap : INT; $ENVCTL`, menuStep{wait: backgroundQuestion, input: "\x03"}, menuStep{wait: "[ready]", input: "x\n"})
	if strings.Contains(screen, "ONE_KEY") || !strings.Contains(screen, "exit 130") {
		t.Errorf("Ctrl-C during the question gave %q", screen)
	}
}

func TestNoQuestionWithoutColourOrTerminal(t *testing.T) {
	f := inColour(t)
	for label, run := range map[string]func() string{
		"NO_COLOR":     func() string { screen, _ := f.run("list", []string{"NO_COLOR=1"}); return screen },
		"basic":        func() string { screen, _ := f.run("list", []string{"TERM=xterm"}); return screen },
		"plain":        func() string { screen, _ := f.run("--no-tui list", nil); return screen },
		"run, a child": func() string { screen, _ := f.run("run --only ONE_KEY -- /bin/echo hello", nil); return screen },
		"into a file": func() string {
			out := filepath.Join(f.home, "out")
			cmd := ptyCommand(context.Background(), "/bin/zsh", "-fc", "$ENVCTL > "+out)
			cmd.Env = append(f.env, "ENVCTL="+os.Args[0], "ENVCTL_TEST_MIGRATE_ARGS=--tui list")
			screen, _ := driveMenu(t, cmd)
			written, _ := os.ReadFile(out)
			if !strings.Contains(string(written), paleTitle) {
				t.Errorf("a forced page in a file is not as before: %q", written)
			}
			return screen + string(written)
		},
	} {
		if got := run(); strings.Contains(got, "]11;?") {
			t.Errorf("%s: envctl asked for the background: %q", label, got)
		}
	}
}

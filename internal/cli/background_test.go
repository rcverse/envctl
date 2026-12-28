package cli

import (
	"context"
	"fmt"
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
	onAMac(t)
	for _, tc := range []struct{ label, answer, want string }{
		{"white", saysWhite + saysKind, darkTitle},
		{"dark", saysDark + saysKind, paleTitle},
		{"only its kind", saysKind, basicTitle},
		{"nothing", "", basicTitle},
		{"its kind first", "swapped", darkTitle},
	} {
		t.Run(tc.label, func(t *testing.T) {
			t.Parallel()
			f := inColour(t)
			began := time.Now()
			steps := []menuStep{{wait: backgroundQuestion, input: tc.answer}}
			if tc.answer == "swapped" {
				steps = []menuStep{{wait: backgroundQuestion, input: saysKind}, after(40*time.Millisecond, saysWhite)}
			}
			screen, code := f.run("list", nil, steps...)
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

// after is typed by a person, or sent by a slow terminal, well after what came before it.
func after(wait time.Duration, input string) menuStep {
	return menuStep{before: func() { time.Sleep(wait) }, input: input}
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
	onAMac(t)
	for _, tc := range []struct {
		label, list string
		steps       []menuStep
	}{
		{"before it", "sleep 0.4; $ENVCTL", []menuStep{{input: "gits"}, {wait: "[ready]", input: "tatus\n"}}},
		{"a whole line before it", "sleep 0.4; $ENVCTL", []menuStep{{input: "gitstatus\n"}, {wait: "[ready]"}}},
		{"with the answer", "$ENVCTL", []menuStep{{wait: backgroundQuestion, input: "git" + saysWhite + "s" + saysKind}, {wait: "[ready]", input: "tatus\n"}}},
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

// A command without the arrows that were typed in it is another command.
func TestArrowsReachTheShell(t *testing.T) {
	onAMac(t)
	for label, steps := range map[string][]menuStep{
		"before the question": {after(200*time.Millisecond, "rm ab\x1b[D\x7f")},
		"with the answer":     {{wait: backgroundQuestion, input: "rm ab\x1b[D" + saysWhite + "\x7f" + saysKind}},
		"another kind":        {{wait: backgroundQuestion, input: "rm ab\x1bOD\x7f" + saysWhite + saysKind}},
	} {
		list := "$ENVCTL"
		if steps[0].wait == "" {
			list = "sleep 0.5; $ENVCTL"
		}
		screen := afterwards(t, "stty erase undef; "+list, append(steps, menuStep{wait: "[ready]", input: "\n"})...)
		if _, line, _ := strings.Cut(screen, "next line: "); !strings.Contains(line, "D$'\\C-?'") && !strings.Contains(line, "D$'\\177'") {
			t.Errorf("%s: the shell did not get the arrow and the erase: %q", label, line)
		}
	}
}

// Lines in another order, or a part of them, are other commands.
func TestAPasteReachesTheShellWholeOrNotAtAll(t *testing.T) {
	onAMac(t)
	for _, tc := range []struct {
		label         string
		lines, before int
		whole         bool
	}{{"after the answer", 8, 0, true}, {"round it", 8, 4, true}, {"before it", 8, 8, true}, {"long, before it", 40, 40, false}, {"long, round it", 40, 10, false}, {"long, before the question", 40, -1, true}} {
		t.Run(tc.label, func(t *testing.T) {
			t.Parallel()
			f := inColour(t)
			var paste string
			for n := range tc.lines {
				paste += fmt.Sprintf("echo line-%02d %s\n", n+1, strings.Repeat("x", 40))
			}
			out, cut := filepath.Join(f.home, "got"), tc.before*len(paste)/tc.lines
			cmd := ptyCommand(limited(t), "/bin/zsh", "-fc", `$ENVCTL; sleep 0.3; while IFS= read -r -t 0.5 line; do print -r -- "$line"; done > `+out)
			cmd.Env = append(f.env, "ENVCTL="+os.Args[0], "ENVCTL_TEST_MIGRATE_ARGS=list")
			steps := []menuStep{{wait: backgroundQuestion, input: paste[:max(0, cut)] + saysWhite + saysKind + paste[max(0, cut):]}}
			if cut < 0 { // 0.8.0 left it alone, however long it was
				cmd.Env = append(cmd.Env, "ENVCTL_TEST_MIGRATE_DELAY=300ms")
				steps = []menuStep{{input: paste}}
			}
			driveMenu(t, cmd, steps...)
			got, err := os.ReadFile(out)
			if err != nil || string(got) != paste && (tc.whole || len(got) > 0) {
				t.Errorf("error %v, the shell read %d of %d characters:\n%s", err, len(got), len(paste), got)
			}
		})
	}
}

// backup asks for its passphrase just after the title.
func TestAPassphraseTypedDuringTheQuestionStaysHidden(t *testing.T) {
	onAMac(t)
	for label, steps := range map[string][]menuStep{
		"a slow answer": {{wait: backgroundQuestion, input: "correct-horse\r"}, after(150*time.Millisecond, saysWhite+saysKind)},
		"no answer":     {{wait: backgroundQuestion, input: "correct-horse\r"}},
	} {
		f := inColour(t)
		made := filepath.Join(f.home, "out.age")
		screen, code := f.run("backup --only ONE_KEY --output "+made, nil, append(steps, menuStep{wait: "again: ", input: "correct-horse\r"})...)
		if _, err := os.Stat(made); err != nil || code != exitOK || strings.Contains(screen, "correct") {
			t.Errorf("%s: exit %d, %v, screen\n%s", label, code, err, screen)
		}
	}
}

func TestAnOddAnswerStaysOutOfTheShell(t *testing.T) {
	onAMac(t)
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
	onAMac(t)
	for _, tc := range []struct{ label, key, exit string }{{"Ctrl-C", "\x03", "exit 130\n"}, {"Ctrl-backslash", "\x1c", "exit 2\n"}} {
		screen := afterwards(t, "trap : INT; $ENVCTL 2>/dev/null", menuStep{wait: backgroundQuestion, input: tc.key}, after(30*time.Millisecond, saysWhite+saysKind), menuStep{wait: "[ready]", input: "x\n"})
		if strings.Contains(screen, "ONE_KEY") || !strings.Contains(screen, tc.exit) || !strings.Contains(screen, "next line: x\n") {
			t.Errorf("%s during the question gave %q", tc.label, screen)
		}
	}
}

func TestNoQuestionWithoutColourOrTerminal(t *testing.T) {
	f := inColour(t)
	for label, run := range map[string]func() string{
		"NO_COLOR":                  func() string { screen, _ := f.run("list", []string{"NO_COLOR=1"}); return screen },
		"basic":                     func() string { screen, _ := f.run("list", []string{"TERM=xterm"}); return screen },
		"plain":                     func() string { screen, _ := f.run("--no-tui list", nil); return screen },
		"run, a child":              func() string { screen, _ := f.run("run --only ONE_KEY -- /bin/echo hello", nil); return screen },
		"a terminal it cannot read": func() string { return afterwards(t, "$ENVCTL > /dev/tty", menuStep{wait: "[ready]", input: "x\n"}) },
		"into a file": func() string {
			out := filepath.Join(f.home, "out")
			cmd := ptyCommand(limited(t), "/bin/zsh", "-fc", "$ENVCTL > "+out)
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

func TestErrorsAloneInAFileHaveNoColour(t *testing.T) {
	f := inColour(t)
	kept := filepath.Join(f.home, "errors")
	for _, args := range []string{"lst", "run --only LOST_KEY,ONE_KEY -- /bin/echo hello", "scope ONE_KEY command"} {
		cmd := ptyCommand(limited(t), "/bin/zsh", "-fc", "$ENVCTL 2> "+kept)
		cmd.Env = append(f.env, "TERM=xterm", "ENVCTL="+os.Args[0], "ENVCTL_TEST_MIGRATE_ARGS="+args)
		screen, _ := driveMenu(t, cmd)
		written, err := os.ReadFile(kept)
		if err != nil || len(written) == 0 || strings.Contains(string(written), "\x1b") {
			t.Errorf("%s: error %v, the file holds %q", args, err, written)
		}
		if args != "scope ONE_KEY command" {
			continue
		}
		if !strings.Contains(screen, basicTitle) {
			t.Errorf("the page on the terminal lost its colours: %q", screen)
		}
	}
}

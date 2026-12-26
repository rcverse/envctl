package cli

import (
	"cmp"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/rcverse/envctl/internal/store"
)

// answeredWindow stands in for the new window. It says where its script is, and runs the script with the
// answer that a test leaves in the same folder.
type answeredWindow struct{ folder string }

func (w answeredWindow) Launch(script string) error {
	if _, err := os.Stat(filepath.Join(w.folder, "refuse")); err == nil {
		return os.ErrPermission
	}
	go func() {
		for {
			if answer, err := os.Open(filepath.Join(w.folder, "answer")); err == nil {
				cmd := exec.Command("/bin/zsh", script)
				cmd.Stdin, cmd.SysProcAttr = answer, &syscall.SysProcAttr{Setsid: true}
				cmd.Run()
				return
			}
			time.Sleep(5 * time.Millisecond)
		}
	}()
	os.WriteFile(filepath.Join(w.folder, "pid"), []byte(strconv.Itoa(os.Getpid())), 0o600)
	os.Rename(filepath.Join(w.folder, "pid"), filepath.Join(w.folder, "open"))
	slow, _ := time.ParseDuration(os.Getenv("ENVCTL_TEST_WINDOW_OPENS_IN"))
	time.Sleep(slow)
	return nil
}

// This comes before the init in migrate_test.go, which runs envctl.
func init() {
	if folder := os.Getenv("ENVCTL_TEST_WINDOW"); folder != "" {
		newEntryLauncher = func() Launcher { return answeredWindow{folder} }
		entryTimeout, _ = time.ParseDuration(cmp.Or(os.Getenv("ENVCTL_TEST_WINDOW_LIMIT"), "10s"))
	}
}

const (
	windowOpen = "A new window is open."
	nowhere    = "⚠ What you type here goes nowhere. Use the new window."
	saveAnswer = "synthetic-new-value\n\n"
	// aroundWindow runs envctl in a shell and compares the terminal before and after. The shell then reads what is left.
	aroundWindow = `trap : INT QUIT; now() { stty -a | sed "1d; s/-*pendin//"; }; was=$(now); eval $ENVCTL_RUN; print "exit $?"; [[ $(now) == $was ]] && print "settings kept"; print "[ready]"
while IFS= read -r -t 0.4 line; do print -r -- "next line: ${(q)line}"; done; print "[end]"`
)

type firstWindowRun struct {
	screenFixture
	folder string
	cmd    *exec.Cmd
}

func newFirstWindow(t *testing.T, args, script string, env ...string) firstWindowRun {
	t.Helper()
	f := newScreenFixture(t, false)
	folder, err := os.MkdirTemp("/tmp", "envctl-first-") // short, because a socket's path has a limit
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(folder) })
	if err := os.Mkdir(filepath.Join(folder, "tmp"), 0o700); err != nil {
		t.Fatal(err)
	}
	cmd := ptyCommand(limited(t), "/bin/zsh", "-fc", script)
	cmd.Env = append(append(f.env, "ENVCTL="+os.Args[0], "ENVCTL_RUN=$ENVCTL", "ENVCTL_TEST_MIGRATE_ARGS="+args, "ENVCTL_TEST_WINDOW="+folder, "TMPDIR="+filepath.Join(folder, "tmp")), env...)
	return firstWindowRun{f, folder, cmd}
}

// opened types once envctl has asked for the window.
func (r firstWindowRun) opened(input string) menuStep {
	return menuStep{input: input, before: func() { r.pid() }}
}

func (r firstWindowRun) pid() int {
	for range 1000 {
		if raw, err := os.ReadFile(filepath.Join(r.folder, "open")); err == nil {
			pid, _ := strconv.Atoi(string(raw))
			time.Sleep(60 * time.Millisecond)
			return pid
		}
		time.Sleep(5 * time.Millisecond)
	}
	r.t.Error("no window was asked for")
	return 0
}

// answer is what the user types in the new window.
func (r firstWindowRun) answer(text string) menuStep {
	return menuStep{before: func() {
		time.Sleep(150 * time.Millisecond)
		os.WriteFile(filepath.Join(r.folder, "typed"), []byte(text), 0o600)
		os.Rename(filepath.Join(r.folder, "typed"), filepath.Join(r.folder, "answer"))
	}}
}

func (r firstWindowRun) signal(sent syscall.Signal) menuStep {
	return menuStep{before: func() { syscall.Kill(r.pid(), sent) }}
}

// clean fails when the key shows, a shell got any of it, the settings changed or a folder stayed.
func (r firstWindowRun) clean(screen string) {
	r.t.Helper()
	if strings.Contains(screen, "synthetic") || strings.Contains(screen, "ky-") || strings.Contains(screen, "next line:") || strings.Contains(screen, "^[") || strings.Contains(screen, "^D") {
		r.t.Errorf("what was typed shows or goes on:\n%s", screen)
	}
	r.restored(screen)
}

func (r firstWindowRun) restored(screen string) {
	r.t.Helper()
	if !strings.Contains(screen, "settings kept") {
		r.t.Errorf("the terminal's settings changed:\n%s", screen)
	}
	if left, _ := os.ReadDir(filepath.Join(r.folder, "tmp")); len(left) > 0 {
		r.t.Errorf("%s stays behind", left[0].Name())
	}
}

func TestTheFirstWindowHidesAndDropsWhatIsTyped(t *testing.T) {
	long := strings.Repeat(pastedKey+"\r", 60)
	for label, tc := range map[string]struct{ args, answer, typed, says string }{
		"set":            {"set NEW_KEY", saveAnswer, pastedKey + "\r", "Saved"},
		"ask":            {"ask NEW_KEY", saveAnswer, pastedKey, "Saved"},
		"peek":           {"peek ONE_KEY", "\n", pastedKey + "\r", "You looked at ONE_KEY"},
		"set, plain":     {"--no-tui set NEW_KEY", saveAnswer, pastedKey + "\r", "NEW_KEY set"},
		"ask, plain":     {"--no-tui ask NEW_KEY", saveAnswer, pastedKey + "\r", "NEW_KEY set"},
		"peek, plain":    {"--no-tui peek ONE_KEY", "\n", pastedKey + "\r", "ONE_KEY peeked"},
		"a long paste":   {"set NEW_KEY", saveAnswer, long, "Saved"},
		"arrows, Ctrl-D": {"set NEW_KEY", saveAnswer, arrowDown + "\x04" + arrowDown + "\x1b", "Saved"},
	} {
		t.Run(label, func(t *testing.T) {
			t.Parallel()
			r := newFirstWindow(t, tc.args, aroundWindow)
			screen, _ := driveMenu(t, r.cmd, r.opened(tc.typed), r.answer(tc.answer))
			r.clean(screen)
			if plain := strings.Contains(tc.args, "--no-tui"); plain && strings.Contains(screen, "nowhere") || !plain && strings.Count(screen, nowhere) != 1 {
				t.Errorf("the first window says the wrong thing:\n%s", screen)
			}
			if !strings.Contains(screen, tc.says) || !strings.Contains(screen, "exit 0") {
				t.Errorf("the command did not finish:\n%s", screen)
			}
			if tc.answer == saveAnswer {
				r.wantSaved("NEW_KEY", "synthetic-new-value", store.Hidden)
			}
		})
	}
}

// A slow paste can go on while the command ends.
func TestTheEndOfAPasteDoesNotReachTheShell(t *testing.T) {
	for label, tc := range map[string]struct {
		pause  time.Duration
		pieces int
	}{"steady": {10 * time.Millisecond, 80}, "with pauses": {120 * time.Millisecond, 9}} {
		t.Run(label, func(t *testing.T) {
			t.Parallel()
			r := newFirstWindow(t, "set NEW_KEY", aroundWindow)
			steps := []menuStep{r.opened("ky-"), r.answer(saveAnswer)}
			for range tc.pieces {
				steps = append(steps, after(tc.pause, "ky-"))
			}
			screen, _ := driveMenu(t, r.cmd, steps...)
			r.clean(screen)
		})
	}
}

func TestTheFirstWindowComesBackHoweverTheCommandEnds(t *testing.T) {
	for label, tc := range map[string]struct {
		steps func(firstWindowRun) []menuStep
		exit  string
		env   string
	}{
		"cancelled": {func(r firstWindowRun) []menuStep { return []menuStep{r.opened(pastedKey), r.answer("\x03")} }, "exit 1", ""},
		"time":      {func(r firstWindowRun) []menuStep { return []menuStep{r.opened(pastedKey)} }, "exit 1", "ENVCTL_TEST_WINDOW_LIMIT=500ms"},
		"Ctrl-C": {func(r firstWindowRun) []menuStep {
			return []menuStep{r.opened(pastedKey), after(100*time.Millisecond, "\x03")}
		}, "exit 130", ""},
		"Ctrl-C after a long paste": {func(r firstWindowRun) []menuStep {
			return []menuStep{r.opened(strings.Repeat(pastedKey+"\r", 60)), after(100*time.Millisecond, "\x03")}
		}, "exit 130", ""},
		`Ctrl-\`: {func(r firstWindowRun) []menuStep {
			return []menuStep{r.opened(pastedKey), after(100*time.Millisecond, "\x1c")}
		}, "exit 2", ""},
		"stopped":          {func(r firstWindowRun) []menuStep { return []menuStep{r.opened(pastedKey), r.signal(syscall.SIGTERM)} }, "exit 143", ""},
		"the window shuts": {func(r firstWindowRun) []menuStep { return []menuStep{r.opened(pastedKey), r.signal(syscall.SIGHUP)} }, "exit 129", ""},
	} {
		t.Run(label, func(t *testing.T) {
			t.Parallel()
			r := newFirstWindow(t, "set NEW_KEY", aroundWindow, tc.env)
			screen, _ := driveMenu(t, r.cmd, tc.steps(r)...)
			r.clean(screen)
			if !strings.Contains(screen, tc.exit+"\n") {
				t.Errorf("want %s:\n%s", tc.exit, screen)
			}
			r.wantSaved("NEW_KEY", "", "")
		})
	}
	t.Run("typed twice, in a narrow window", func(t *testing.T) {
		t.Parallel()
		r := newFirstWindow(t, "peek ONE_KEY", aroundWindow, "ENVCTL_TEST_MIGRATE_COLUMNS=44")
		screen, _ := driveMenu(t, r.cmd, r.opened(pastedKey), after(200*time.Millisecond, pastedKey), r.answer("\n"))
		r.clean(screen)
		if strings.Count(screen, "\n  • A new window is open. Look at the key\n    there.\n  ⚠ What you type here goes nowhere. Use the\n    new window.\n\n  ✓") != 1 {
			t.Errorf("the page is wrong:\n%s", screen)
		}
	})
	t.Run("no window", func(t *testing.T) {
		t.Parallel()
		r := newFirstWindow(t, "set NEW_KEY", aroundWindow)
		os.WriteFile(filepath.Join(r.folder, "refuse"), nil, 0o600)
		screen, _ := driveMenu(t, r.cmd)
		r.clean(screen)
		if !strings.Contains(screen, "exit 1\n") {
			t.Errorf("the refusal is lost:\n%s", screen)
		}
	})
}

// Lines pasted together reach the terminal before the first of them runs.
func TestCommandsThatWaitedStayForTheShell(t *testing.T) {
	r := newFirstWindow(t, "set NEW_KEY", "print '[go]'; sleep 0.3; "+aroundWindow)
	screen, _ := driveMenu(t, r.cmd, menuStep{wait: "[go]", input: "envctl set B\nenvctl set C\npart"}, r.opened(pastedKey+"\r"), r.answer(saveAnswer), menuStep{wait: "[ready]", input: "\n"})
	// The terminal itself may show them again between the lines that the shell prints.
	if !regexp.MustCompile(`(?s)next line: envctl\\ set\\ B\n.*next line: envctl\\ set\\ C\n.*next line: part\n`).MatchString(screen) || strings.Contains(screen, "synthetic") {
		t.Errorf("the commands that waited are lost or changed:\n%s", screen)
	}
	r.restored(screen)
}

func TestTheHomePageHoldsTheFirstWindowToo(t *testing.T) {
	r := newFirstWindow(t, "", aroundWindow, "ENVCTL_TEST_MIGRATE_COLUMNS=80")
	r.save("LOST_KEY")
	screen, _ := driveMenu(t, r.cmd, press(strings.Repeat(arrowDown, 2)+"\r"), menuStep{wait: "Name: ", input: "NEW_KEY\r"}, r.opened(pastedKey+"\r"), r.answer(saveAnswer))
	r.clean(screen)
	r.wantSaved("NEW_KEY", "synthetic-new-value", store.Hidden)
}

const interactive = "unset EDITOR; PS1='%% ' exec /bin/zsh -fi"

func TestPausingGivesTheFirstWindowBack(t *testing.T) {
	typed := func(input string) menuStep { return after(300*time.Millisecond, input) }
	t.Run("fg", func(t *testing.T) {
		t.Parallel()
		r := newFirstWindow(t, "set NEW_KEY", interactive)
		screen, _ := driveMenu(t, r.cmd, typed("$ENVCTL\n"), r.opened("ky-one"), typed("\x1a"), menuStep{wait: "suspended"}, typed("stty -a | grep -oE ' -?echo '; echo hel''lo\n"), menuStep{wait: "hello"},
			typed("fg\n"), menuStep{wait: "continued"}, typed(pastedKey+"\r"), r.answer(saveAnswer), menuStep{wait: "Saved"}, typed("exit\n"))
		if strings.Contains(screen, "synthetic") || strings.Contains(screen, "ky-") || strings.Contains(screen, "not found") || !strings.Contains(screen, " echo ") {
			t.Errorf("a pause shows or passes on what was typed:\n%q", screen)
		}
		r.wantSaved("NEW_KEY", "synthetic-new-value", store.Hidden)
	})
	t.Run("a paste right after fg", func(t *testing.T) {
		t.Parallel()
		// A busy Mac can wake envctl after the paste, so one hidden paste of four is enough. A late turn of the wait hides none.
		for range 4 {
			r := newFirstWindow(t, "set NEW_KEY", interactive)
			screen, _ := driveMenu(t, r.cmd, typed("$ENVCTL\n"), r.opened(""), typed("\x1a"), menuStep{wait: "suspended"}, typed("fg\n"), menuStep{wait: "continued"}, after(8*time.Millisecond, pastedKey), typed("\x03"), typed("exit\n"))
			if !strings.Contains(screen, "synthetic") {
				return
			}
		}
		t.Error("a paste right after fg shows")
	})
	for label, start := range map[string][]menuStep{
		"bg":                        {typed("$ENVCTL\n"), typed("\x1a"), {wait: "suspended"}, typed("bg\n")},
		"started in the background": {typed("$ENVCTL &\n")},
	} {
		t.Run(label, func(t *testing.T) {
			t.Parallel()
			r := newFirstWindow(t, "--no-tui set NEW_KEY", interactive)
			screen, _ := driveMenu(t, r.cmd, append(start, typed("echo hel''lo; stty -a | grep -oE ' -?echo '\n"), menuStep{wait: "hello"}, menuStep{wait: " echo "}, r.answer(saveAnswer), menuStep{wait: "NEW_KEY set"}, typed("exit\n"))...)
			r.wantSaved("NEW_KEY", "synthetic-new-value", store.Hidden)
			if strings.Contains(screen, "tty output") {
				t.Errorf("the shell stopped envctl:\n%s", screen)
			}
		})
	}
}

// An agent that runs envctl with other input may be reading the terminal itself.
func TestWithoutATerminalOnStdinNoTerminalIsTouched(t *testing.T) {
	r := newFirstWindow(t, "--no-tui ask NEW_KEY", aroundWindow, "ENVCTL_RUN=$ENVCTL </dev/null")
	screen, _ := driveMenu(t, r.cmd, r.opened("mine\n"), r.answer(saveAnswer))
	if !strings.Contains(screen, "NEW_KEY set") || !strings.Contains(screen, "next line: mine\n") {
		t.Errorf("the terminal was taken:\n%s", screen)
	}
	r.restored(screen)
}

func TestAStoppedCommandLeavesNoFolder(t *testing.T) {
	for _, args := range []string{"--no-tui ask NEW_KEY", "--no-tui peek ONE_KEY"} {
		r := newFirstWindow(t, args, "")
		cmd := exec.CommandContext(limited(t), os.Args[0])
		cmd.Env = r.cmd.Env
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		syscall.Kill(r.pid(), syscall.SIGTERM)
		cmd.Wait()
		if status := cmd.ProcessState.Sys().(syscall.WaitStatus); status.Signal() != syscall.SIGTERM {
			t.Errorf("%s: ended with %v", args, cmd.ProcessState)
		}
		if left, _ := os.ReadDir(filepath.Join(r.folder, "tmp")); len(left) > 0 {
			t.Errorf("%s: %s stays behind", args, left[0].Name())
		}
	}
}

// The terminal's answer about its background can come late, and it is nothing that a person typed.
func TestTheColourQuestionAndTheFirstWindow(t *testing.T) {
	for label, tc := range map[string]struct {
		answer, late, title string
	}{
		"white":                 {saysWhite + saysKind, "", darkTitle},
		"typed with the answer": {pastedKey + saysWhite + saysKind + "\r", "", darkTitle},
		"late":                  {"", saysWhite + saysKind, basicTitle},
		"late, its kind alone":  {saysWhite, saysKind, darkTitle},
		"late, in pieces":       {"", saysWhite[:1] + "|" + saysWhite[1:12] + "|" + saysWhite[12:] + saysKind[:3] + "|" + saysKind[3:], basicTitle},
	} {
		t.Run(label, func(t *testing.T) {
			t.Parallel()
			r := newFirstWindow(t, "set NEW_KEY", "unset NO_COLOR; TERM=xterm-256color; "+aroundWindow)
			late := []menuStep{{wait: backgroundQuestion, input: tc.answer}, {wait: windowOpen}}
			for _, piece := range strings.Split(tc.late, "|") {
				late = append(late, after(100*time.Millisecond, piece))
			}
			screen, _ := driveMenu(t, r.cmd, append(late, r.answer(saveAnswer))...)
			r.clean(screen)
			if typed := strings.Contains(tc.answer, pastedKey); strings.Contains(screen, "goes nowhere") != typed {
				t.Errorf("typed %v, but the page says otherwise:\n%q", typed, screen)
			}
			if !strings.Contains(screen, tc.title) || strings.Contains(screen, "rgb:") || strings.Contains(screen, "?1;2") {
				t.Errorf("the colours or the answer are wrong:\n%q", screen)
			}
		})
	}
}

// The terminal itself forgets what waits at these keys, so a pasted list of commands stops there.
func TestStoppingForgetsWhatWaited(t *testing.T) {
	for label, tc := range map[string]struct{ key, script, says string }{
		"Ctrl-C": {"\x03", aroundWindow, "exit 130"}, `Ctrl-\`: {"\x1c", aroundWindow, "exit 2"},
		"Ctrl-Z": {"\x1a", interactive, "suspended"},
	} {
		t.Run(label, func(t *testing.T) {
			t.Parallel()
			r := newFirstWindow(t, "set NEW_KEY", "print '[go]'; sleep 0.3; "+tc.script)
			steps := []menuStep{{wait: "[go]", input: "echo second\n"}, r.opened(""), after(100*time.Millisecond, tc.key)}
			if tc.script == interactive {
				steps = []menuStep{after(400*time.Millisecond, "sleep 0.3; $ENVCTL\n"), after(100*time.Millisecond, "echo second\n"), r.opened(""), after(100*time.Millisecond, tc.key), {wait: tc.says}, after(300*time.Millisecond, "exit\nexit\n")}
			}
			screen, _ := driveMenu(t, r.cmd, steps...)
			if strings.Contains(screen, "next line:") || strings.Contains(screen, "\nsecond\n") || !strings.Contains(screen, tc.says) {
				t.Errorf("what waited runs after %s:\n%s", label, screen)
			}
		})
	}
}

func TestKeysWorkWhileTheWindowOpens(t *testing.T) {
	t.Run("Ctrl-Z", func(t *testing.T) {
		t.Parallel()
		r := newFirstWindow(t, "set NEW_KEY", interactive, "ENVCTL_TEST_WINDOW_OPENS_IN=2s", "ENVCTL_TEST_WINDOW_LIMIT=4s")
		began := time.Now()
		driveMenu(t, r.cmd, after(300*time.Millisecond, "$ENVCTL\n"), r.opened("\x1a"), menuStep{wait: "suspended", before: func() {
			if took := time.Since(began); took > 1800*time.Millisecond {
				t.Errorf("Ctrl-Z waited for the window: %v", took)
			}
		}}, after(100*time.Millisecond, "exit\nexit\n"))
	})
	t.Run("Ctrl-C after a long paste", func(t *testing.T) {
		t.Parallel()
		r := newFirstWindow(t, "set NEW_KEY", aroundWindow, "ENVCTL_TEST_WINDOW_OPENS_IN=6s")
		began := time.Now()
		screen, _ := driveMenu(t, r.cmd, r.opened(strings.Repeat(pastedKey+"\r", 60)), after(100*time.Millisecond, "\x03"))
		r.clean(screen)
		if took := time.Since(began); took > 5*time.Second || !strings.Contains(screen, "exit 130") {
			t.Errorf("Ctrl-C waited for the window: %v\n%s", took, screen)
		}
	})
}

func TestASignalEndsTheWaitWhateverElseGoesOn(t *testing.T) {
	t.Run("a key repeats", func(t *testing.T) {
		t.Parallel()
		r := newFirstWindow(t, "set NEW_KEY", aroundWindow, "ENVCTL_TEST_WINDOW_LIMIT=30s")
		steps := []menuStep{r.opened("k"), r.signal(syscall.SIGTERM)}
		for range 100 {
			steps = append(steps, after(35*time.Millisecond, "k"))
		}
		began := time.Now()
		var ended time.Duration
		steps[len(steps)-1].before = func() {
			if syscall.Kill(r.pid(), 0) == nil {
				ended = time.Since(began)
			}
		}
		if screen, _ := driveMenu(t, r.cmd, steps...); ended > 0 || !strings.Contains(screen, "exit 143") {
			t.Errorf("envctl still runs after %v:\n%s", ended, screen)
		}
	})
	t.Run("the value never comes", func(t *testing.T) {
		t.Parallel()
		r := newFirstWindow(t, "set NEW_KEY", aroundWindow, "ENVCTL_TEST_WINDOW_LIMIT=9s")
		began := time.Now()
		screen, _ := driveMenu(t, r.cmd, r.opened(""), menuStep{before: func() {
			folder, _ := filepath.Glob(filepath.Join(r.folder, "tmp", "envctl-entry-*"))
			os.WriteFile(filepath.Join(folder[0], "status"), []byte("command\n"), 0o600)
		}}, after(300*time.Millisecond, "\x03"))
		r.clean(screen)
		if took := time.Since(began); took > 6*time.Second || !strings.Contains(screen, "exit 130") {
			t.Errorf("Ctrl-C waited %v:\n%s", took, screen)
		}
	})
	t.Run("ignored from the start", func(t *testing.T) {
		t.Parallel()
		r := newFirstWindow(t, "set NEW_KEY", strings.Replace(aroundWindow, "trap : INT QUIT", "trap '' INT", 1))
		screen, _ := driveMenu(t, r.cmd, r.opened(""), after(100*time.Millisecond, "\x03"), r.answer(saveAnswer))
		if !strings.Contains(screen, "exit 0") {
			t.Errorf("Ctrl-C ended a command that ignores it:\n%s", screen)
		}
	})
	t.Run("a closed pipe", func(t *testing.T) {
		t.Parallel()
		r := newFirstWindow(t, "--tui set NEW_KEY", aroundWindow, "ENVCTL_RUN=$ENVCTL | head -1")
		screen, _ := driveMenu(t, r.cmd, r.opened(""), after(200*time.Millisecond, pastedKey), r.answer(saveAnswer))
		r.clean(screen)
		r.wantSaved("NEW_KEY", "synthetic-new-value", store.Hidden)
	})
}

// Another program can stop envctl without a key. The shell then shows typing again, and fg must hide it.
func TestAStopFromOutsideAndFg(t *testing.T) {
	r := newFirstWindow(t, "set NEW_KEY", interactive)
	screen, _ := driveMenu(t, r.cmd, after(300*time.Millisecond, "$ENVCTL\n"), r.opened(""), r.signal(syscall.SIGSTOP), menuStep{wait: "suspended"}, after(300*time.Millisecond, "fg\n"), menuStep{wait: "continued"},
		after(300*time.Millisecond, pastedKey+"\r"), r.answer(saveAnswer), menuStep{wait: "Saved"}, after(300*time.Millisecond, "exit\n"))
	if strings.Contains(screen, "synthetic") {
		t.Errorf("what is typed after fg shows:\n%q", screen)
	}
}

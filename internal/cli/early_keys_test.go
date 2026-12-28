package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/rcverse/envctl/internal/render"
	"github.com/rcverse/envctl/internal/store"
	"golang.org/x/sys/unix"
)

// What a person types or pastes too early, at the home page or while envctl asks the terminal for its background.
const (
	answered  = saysWhite + saysKind
	pastedKey = "ky-Rq7-synthetic-Zz0123456789"
)

// homeInAShell runs the home page in a shell on one terminal, then reads what the terminal still holds.
func homeInAShell(t *testing.T, f screenFixture, env []string, steps ...menuStep) string {
	t.Helper()
	cmd := ptyCommand(limited(t), "/bin/zsh", "-fc", `$ENVCTL; print "[ready]"; IFS= read -r -t 1 line; print -r -- "next line: ${(q)line}"`)
	cmd.Env = append(append(f.env, "ENVCTL="+os.Args[0], "ENVCTL_TEST_MIGRATE_ARGS=", "ENVCTL_TERMINAL=none", "ENVCTL_TEST_MIGRATE_COLUMNS=80"), env...)
	screen, _ := driveMenu(t, cmd, steps...)
	return screen
}

func TestAKeyPastedAtTheHomeMenuGoesNowhere(t *testing.T) {
	for label, paste := range map[string]string{
		"a q in it": pastedKey, "with a line break": pastedKey + "\r", "no q": strings.ReplaceAll(pastedKey, "q", "k") + "\r", "a line break first": "\r" + pastedKey, "a q first": "q" + pastedKey,
	} {
		t.Run(label, func(t *testing.T) {
			t.Parallel()
			screen := homeInAShell(t, healthy(t), nil, press(paste), after(400*time.Millisecond, "q"), menuStep{wait: "[ready]", input: "\n"})
			if strings.Contains(screen, "synthetic") || !strings.Contains(screen, "next line: ''\n") || strings.Contains(screen, "Name:") {
				t.Errorf("a key pasted at the menu went on:\n%s", screen)
			}
		})
	}
}

// The test binary shows a hidden prompt's page when a test starts it this way. The page says whether the terminal
// shows what is typed at the moment it asks for colours.
func init() {
	kind := os.Getenv("ENVCTL_TEST_HIDDEN")
	if kind == "" {
		return
	}
	state := renderState{enabled: true}
	state.page = render.NewPage(os.Stdout, func() render.ColourMode {
		if settings, err := unix.IoctlGetTermios(0, ioctlGetTermios); err != nil || settings.Lflag&unix.ECHO != 0 {
			fmt.Print("[typing shows]")
		} else {
			fmt.Print("[typing is hidden]")
		}
		return render.None
	}, func() int { return 80 })
	if kind == "home" {
		s := store.New(store.Config{Dir: os.Getenv("ENVCTL_DIR"), Service: "envctl-test"})
		s.SecurityBin = os.Getenv("ENVCTL_TEST_MIGRATE_SECURITY")
		home(s, os.Stdout, state, false)
	} else if kind == "named" { // the home page has read the name NEW_KEY, and more waits already
		s := store.New(store.Config{Dir: os.Getenv("ENVCTL_DIR"), Service: "envctl-test"})
		s.SecurityBin = os.Getenv("ENVCTL_TEST_MIGRATE_SECURITY")
		state = resolveCallerRender(renderAlways, os.Stdout, os.Stderr)
		state.atHome = true
		fmt.Print("[named]")
		time.Sleep(500 * time.Millisecond)
		os.Exit(exitErrRender(runErr(s, NewEntry(), []string{"set", "NEW_KEY"}, os.Stdout, os.Stderr, state, false), os.Stderr, state))
	} else {
		promptArchivePassphrase(kind, "A title", false, os.Stdin, os.Stdout, state, 10*time.Second)
	}
	os.Exit(0)
}

// A terminal shows everything that waits when one more key arrives while echo is on. So echo is off before the question
// about the background, and stays off until the prompt.
func TestTypingIsHiddenBeforeTheQuestion(t *testing.T) {
	for kind, step := range map[string]menuStep{"home": press("q"), "backup": {wait: "Passphrase: ", input: "\x03"}, "restore": {wait: "Passphrase: ", input: "\x03"}, "load": {wait: "Passphrase: ", input: "\x03"}} {
		t.Run(kind, func(t *testing.T) {
			t.Parallel()
			cmd := ptyCommand(limited(t), os.Args[0])
			cmd.Env = append(inColour(t).env, "ENVCTL_TEST_MIGRATE_HELPER=", "ENVCTL_TEST_HIDDEN="+kind)
			if screen, _ := driveMenu(t, cmd, step); !strings.Contains(screen, "[typing is hidden]") || strings.Contains(screen, "[typing shows]") {
				t.Errorf("typing is not hidden when envctl asks:\n%s", screen)
			}
		})
	}
}

func TestAPasteThatPausesStaysTogether(t *testing.T) {
	onAMac(t)
	for _, tc := range []struct {
		label       string
		first, rest int
		steps       func(first, rest string) []menuStep
		whole       bool
	}{
		{"short", 14, 4, func(first, rest string) []menuStep {
			return []menuStep{{wait: backgroundQuestion, input: answered + first}, after(20*time.Millisecond, rest)}
		}, true},
		{"long", 24, 4, func(first, rest string) []menuStep {
			return []menuStep{{wait: backgroundQuestion, input: answered + first}, after(20*time.Millisecond, rest)}
		}, false},
		{"long, past the limit", 24, 4, func(first, rest string) []menuStep {
			return []menuStep{{wait: backgroundQuestion}, after(backgroundLimit-60*time.Millisecond, first), after(85*time.Millisecond, rest)}
		}, false},
	} {
		t.Run(tc.label, func(t *testing.T) {
			t.Parallel()
			var paste []string
			for n := range tc.first + tc.rest {
				paste = append(paste, fmt.Sprintf("echo line-%02d %s\n", n+1, strings.Repeat("x", 40)))
			}
			f := inColour(t)
			out := filepath.Join(f.home, "got")
			cmd := ptyCommand(limited(t), "/bin/zsh", "-fc", `$ENVCTL; sleep 0.3; while IFS= read -r -t 0.5 line; do print -r -- "$line"; done > `+out)
			cmd.Env = append(f.env, "ENVCTL="+os.Args[0], "ENVCTL_TEST_MIGRATE_ARGS=list")
			driveMenu(t, cmd, tc.steps(strings.Join(paste[:tc.first], ""), strings.Join(paste[tc.first:], ""))...)
			want := ""
			if tc.whole {
				want = strings.Join(paste, "")
			}
			if got, err := os.ReadFile(out); err != nil || string(got) != want {
				t.Errorf("error %v, the shell read %d of %d characters:\n%s", err, len(got), len(strings.Join(paste, "")), got)
			}
		})
	}
}

func TestAKeyInPiecesStaysHiddenInTheNameField(t *testing.T) {
	f := healthy(t)
	screen := homeInAShell(t, f, nil, press("\r"), menuStep{wait: "Name: ", input: "ky-synthetic-012"}, after(125*time.Millisecond, "ABCDEFGHJKLMNOPQ"), after(125*time.Millisecond, "R7\r"),
		after(600*time.Millisecond, "\r"), press("q"), menuStep{wait: "[ready]", input: "\n"})
	if strings.Contains(screen, "synthetic") || strings.Contains(screen, "ABCDEF") || strings.Contains(screen, "R7") || !strings.Contains(screen, "next line: ''\n") {
		t.Errorf("a part of the key shows:\n%s", screen)
	}
}

func TestSuspendingDuringTheQuestion(t *testing.T) {
	onAMac(t)
	f := inColour(t)
	cmd := ptyCommand(limited(t), "/bin/zsh", "-fc", "unset EDITOR; PS1='%% ' exec /bin/zsh -fi")
	cmd.Env = append(f.env, "ENVCTL="+os.Args[0], "ENVCTL_TEST_MIGRATE_ARGS=list")
	screen, _ := driveMenu(t, cmd, after(300*time.Millisecond, "$ENVCTL\n"), menuStep{wait: backgroundQuestion, input: "\x1a"}, after(60*time.Millisecond, answered),
		menuStep{wait: "suspended"}, after(200*time.Millisecond, "echo hel''lo\n"), menuStep{wait: "hello", input: "fg\n"}, menuStep{wait: "ONE_KEY"}, after(200*time.Millisecond, "exit\n"))
	if strings.Contains(screen, "command not found") || strings.Contains(screen, "rgb:") {
		t.Errorf("the answer reached the shell:\n%q", screen)
	}
}

func TestHomeFieldsEnd(t *testing.T) {
	emptied := func(t *testing.T) screenFixture {
		f := healthy(t)
		os.WriteFile(f.store.NamesPath(), []byte("envctl-index v1\n"), 0o600)
		os.RemoveAll(f.keychain)
		return f
	}
	fields := map[string][]menuStep{
		"file": {press(strings.Repeat(arrowDown, 3) + "\r"), {wait: "Backup file: "}},
		"name": {press("\r"), {wait: "Name: "}},
	}
	for field, steps := range fields {
		t.Run(field+", time", func(t *testing.T) {
			t.Parallel()
			began := time.Now()
			screen := homeInAShell(t, emptied(t), []string{"ENVCTL_TEST_MIGRATE_TIMEOUT=1s"}, append(steps, press(""), after(200*time.Millisecond, "q"), menuStep{wait: "[ready]", input: "mine\n"})...)
			if took := time.Since(began); took > 5*time.Second || !strings.Contains(screen, "next line: mine\n") {
				t.Errorf("after %v:\n%s", took, screen)
			}
		})
		t.Run(field+", a signal", func(t *testing.T) {
			t.Parallel()
			f := emptied(t)
			pid := filepath.Join(f.home, "pid")
			stop := menuStep{before: func() {
				raw, _ := os.ReadFile(pid)
				if n, err := strconv.Atoi(string(raw)); err != nil || syscall.Kill(n, syscall.SIGTERM) != nil {
					t.Error("no signal sent")
				}
			}}
			screen := homeInAShell(t, f, []string{"ENVCTL_TEST_MIGRATE_PID=" + pid, "ENVCTL_TEST_MIGRATE_TIMEOUT=20s"}, append(steps, stop, menuStep{wait: "[ready]", input: "\n"})...)
			if menus := len(regexp.MustCompile(`→ Next   `).FindAllString(screen, -1)); menus > 1+strings.Count(steps[0].input, arrowDown) {
				t.Errorf("the menu came back %d times after the signal:\n%s", menus, screen)
			}
		})
	}
}

package cli

import (
	"errors"
	"fmt"
	"github.com/rcverse/envctl/internal/entry"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestPeekFragmentRedactionBoundary(t *testing.T) {
	for _, tc := range []struct {
		label string
		value string
		want  string
		ok    bool
	}{
		{label: "eleven characters", value: "abcdefghijk", ok: false},
		{label: "twelve characters", value: "abcdefghijkl", want: "abcd…ijkl", ok: true},
		{label: "longer value", value: "0123456789abcdefghij", want: "0123…ghij", ok: true},
	} {
		t.Run(tc.label, func(t *testing.T) {
			got, ok := peekFragment(tc.value)
			if ok != tc.ok {
				t.Fatalf("peekFragment safety = %v, want %v", ok, tc.ok)
			}
			if got != tc.want {
				t.Errorf("peekFragment result = %q, want the contracted redaction outcome", got)
			}
		})
	}
}

func TestPeekShortValueRefusesWithoutShowingAnyPart(t *testing.T) {
	log := filepath.Join(t.TempDir(), "window.log")
	l := &syntheticLauncher{stdin: "\n", outLog: log}
	err := testEntry(l).Peek("MY_TOKEN", "abcdefghijk")
	if err == nil || err.Error() != "envctl: MY_TOKEN is too short to peek safely" {
		t.Fatalf("Peek error = %v, want the names-only short-value refusal", err)
	}
	transcript := readEntryTranscript(t, log)
	if strings.Contains(transcript, "✓") {
		t.Error("short-value refusal closes with a success message")
	}
	for _, want := range []string{"\n  ✗ MY_TOKEN has fewer than 12 characters, so envctl shows none of it.\n", "\n  ✗ MY_TOKEN has fewer than 12 characters, so envctl showed none of it.\n"} {
		if !strings.Contains(transcript, want) {
			t.Errorf("short-value window missing %q", want)
		}
	}
	for _, part := range []string{"abcdefghijk", "abcd", "hijk"} {
		if strings.Contains(transcript, part) {
			t.Error("window shows part of a value that is too short to peek safely")
		}
	}
	if !strings.Contains(transcript, "\x1b[2J\x1b[3J\x1b[H") {
		t.Error("window did not clear display and scrollback after the short-value acknowledgement")
	}
}

type blockingPeekLauncher struct {
	outLog string
	stdin  *io.PipeWriter
	done   chan struct{}
	script string
	ready  chan struct{}
}

func (l *blockingPeekLauncher) Launch(script string) error {
	l.script = script
	pr, pw := io.Pipe()
	l.stdin = pw
	l.done = make(chan struct{})
	f, err := os.Create(l.outLog)
	if err != nil {
		return err
	}
	cmd := exec.Command("/bin/zsh", script)
	cmd.Stdin = pr
	cmd.Stdout = f
	cmd.Stderr = f
	go func() {
		cmd.Run()
		pr.Close()
		f.Close()
		close(l.done)
	}()
	if l.ready != nil {
		close(l.ready)
	}
	return nil
}

func TestPeekLaunchFailureIsNamesOnly(t *testing.T) {
	l := &syntheticLauncher{fail: errors.New("synthetic launch failure")}
	err := testEntry(l).Peek("MY_TOKEN", "abcdefghijkl")
	if err == nil || !strings.Contains(err.Error(), "MY_TOKEN") || !strings.Contains(err.Error(), "terminal window") {
		t.Fatalf("Peek error = %v, want a names-only launch failure", err)
	}
	for _, marker := range []string{"abcdefghijkl", "abcd…ijkl"} {
		if strings.Contains(err.Error(), marker) {
			t.Error("launch failure contains a value or redacted fragment")
		}
	}
}

func TestPeekScriptAndWorkspaceContainNoValueOrFragment(t *testing.T) {
	log := filepath.Join(t.TempDir(), "window.log")
	l := &blockingPeekLauncher{outLog: log, ready: make(chan struct{})}
	done := make(chan error, 1)
	go func() {
		done <- testEntry(l).Peek("MY_TOKEN", "abcdefghijkl")
	}()
	<-l.ready
	script, err := os.ReadFile(l.script)
	if err != nil {
		t.Fatalf("read generated peek script: %v", err)
	}
	for _, marker := range []string{"abcdefghijkl", "abcd…ijkl"} {
		if strings.Contains(string(script), marker) || strings.Contains(l.script, marker) {
			t.Error("generated script or its path contains a value or redacted fragment")
		}
	}
	l.stdin.Close()
	if err := <-done; err == nil {
		t.Error("Peek succeeded after end-of-input, want cancellation")
	}
	<-l.done
	if _, err := os.Stat(filepath.Dir(l.script)); !errors.Is(err, os.ErrNotExist) {
		t.Error("peek workspace survived completion")
	}
}

func TestPeekTimeoutClearsWindow(t *testing.T) {
	log := filepath.Join(t.TempDir(), "window.log")
	l := &blockingPeekLauncher{outLog: log}
	t.Cleanup(func() {
		l.stdin.Close()
		<-l.done
	})
	e := &Entry{launcher: l, timeout: 100 * time.Millisecond, poll: 5 * time.Millisecond}
	err := e.Peek("MY_TOKEN", "abcdefghijkl")
	if err == nil || !strings.Contains(err.Error(), "timed out waiting for peek of MY_TOKEN") {
		t.Fatalf("Peek error = %v, want a names-only timeout", err)
	}
	transcript := readPeekTranscript(t, log)
	if strings.Contains(transcript, "abcdefghijkl") {
		t.Error("window transcript contains the full synthetic value")
	}
	closing := readEntryFailureTranscript(t, log, "Time ran out")
	for _, want := range []string{"\x1b[H✦ ENVCTL / PEEK\n", "  ✗ Time ran out. The key is no longer shown.\n"} {
		if !strings.Contains(closing, want) {
			t.Errorf("timeout window missing %q", want)
		}
	}
}

func readPeekTranscript(t *testing.T, path string) string {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for {
		data, err := os.ReadFile(path)
		if err == nil && strings.Contains(string(data), "\x1b[2J\x1b[3J\x1b[H") {
			return string(data)
		}
		if time.Now().After(deadline) {
			t.Fatal("window transcript never cleared the peek display")
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func TestPeekEndOfInputCancelsAndClears(t *testing.T) {
	log := filepath.Join(t.TempDir(), "window.log")
	l := &syntheticLauncher{outLog: log}
	err := testEntry(l).Peek("MY_TOKEN", "abcdefghijkl")
	if err == nil || !strings.Contains(err.Error(), "peek cancelled for MY_TOKEN") {
		t.Fatalf("Peek error = %v, want a names-only cancellation", err)
	}
	transcript := readPeekTranscript(t, log)
	if !strings.Contains(transcript, "\x1b[2J\x1b[3J\x1b[H") {
		t.Error("window did not clear display and scrollback after end-of-input")
	}
	if strings.Contains(transcript, "abcdefghijkl") {
		t.Error("window transcript contains the full synthetic value")
	}
	closing := readEntryFailureTranscript(t, log, "Cancelled.")
	for _, want := range []string{"Cancelled. The key is no longer shown."} {
		if !strings.Contains(closing, want) {
			t.Errorf("cancellation window missing %q", want)
		}
	}
}

func TestPeekRenderedColour(t *testing.T) {
	t.Setenv("NO_COLOR", "")
	for _, tc := range []struct {
		term string
		want string
	}{
		{term: "xterm-256color", want: "\x1b[1;38;5;223m✦ ENVCTL\x1b[0m \x1b[38;5;250m/ PEEK\x1b[0m\n  \x1b[1mCheck a saved key\x1b[0m"},
		{term: "xterm", want: "\x1b[1;33m✦ ENVCTL\x1b[0m / PEEK\x1b[0m\n  \x1b[1mCheck a saved key\x1b[0m"},
	} {
		t.Run(tc.term, func(t *testing.T) {
			t.Setenv("TERM", tc.term)
			log := filepath.Join(t.TempDir(), "window.log")
			l := &syntheticLauncher{stdin: "\n", outLog: log}
			if err := testEntry(l).Peek("MY_TOKEN", "abcdefghijkl"); err != nil {
				t.Fatalf("Peek: %v", err)
			}
			if transcript := readEntryTranscript(t, log); !strings.Contains(transcript, tc.want) {
				t.Errorf("window transcript missing Ember heading %q", tc.want)
			}
		})
	}
}

func TestPeekDisplaysFragmentAndClearsOnAcknowledgement(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	log := filepath.Join(t.TempDir(), "window.log")
	l := &syntheticLauncher{stdin: "\n", outLog: log}
	if err := testEntry(l).Peek("MY_TOKEN", "abcdefghijkl"); err != nil {
		t.Fatalf("Peek: %v", err)
	}
	transcript := readEntryTranscript(t, log)
	want := "✦ ENVCTL / PEEK\n  Check a saved key\n\n◇ Key\n  MY_TOKEN\n\n◈ Its first and last four characters\n  abcd…ijkl\n" +
		"  • Press Enter to finish. Ctrl-C cancels.\n" + "\x1b[2J\x1b[3J\x1b[H" +
		"✦ ENVCTL / PEEK\n  Check a saved key\n  ✓ Done. The key is no longer shown.\n    You can close this window.\n"
	if transcript != want {
		t.Errorf("window =\n%s\nwant\n%s", transcript, want)
	}
	if strings.Contains(transcript, "abcdefghijkl") {
		t.Error("window transcript contains the full synthetic value")
	}
	fragmentAt := strings.Index(transcript, "abcd…ijkl")
	clearAt := strings.Index(transcript, "\x1b[2J\x1b[3J\x1b[H")
	if fragmentAt < 0 || clearAt <= fragmentAt {
		t.Error("window must show the fragment before clearing display and scrollback")
	}
}

// Whatever ends a peek, the cleared window holds one short page of envctl's own lines. At the time limit
// the caller has gone and taken the shared folder with it.
func TestPeekWindowEndings(t *testing.T) {
	open := menuStep{wait: "Ctrl-C cancels."}
	typed := func(keys string) menuStep { return menuStep{wait: open.wait, input: keys} }
	for _, ending := range []struct {
		label, want string
		safe        bool
		limit       time.Duration
		step        menuStep
	}{
		{"seen", "  ✓ Done. The key is no longer shown.\n", true, time.Minute, typed("\r")},
		{"too short", "  ✗ MY_TOKEN has fewer than 12 characters, so envctl showed none of it.\n", false, time.Minute, typed("\r")},
		{"cancelled", "  • Cancelled. The key is no longer shown.\n", true, time.Minute, typed("\x03")},
		{"time limit", "  ✗ Time ran out. The key is no longer shown.\n", true, 700 * time.Millisecond, typed("x")},
	} {
		for _, width := range []int{80, 44} {
			t.Run(fmt.Sprintf("%s at %d", ending.label, width), func(t *testing.T) {
				t.Parallel()
				dir, err := os.MkdirTemp("", "envctl-peek-test-") // a socket's path must be short
				if err != nil {
					t.Fatal(err)
				}
				defer os.RemoveAll(dir)
				listener, err := net.Listen("unix", filepath.Join(dir, "peek.sock"))
				if err != nil {
					t.Fatal(err)
				}
				defer listener.Close()
				go func() {
					if conn, err := listener.Accept(); err == nil {
						io.WriteString(conn, "abcd…ijkl\n")
						conn.Close()
					}
				}()
				step := ending.step // each width has its own folder to lose
				step.before = func() { os.RemoveAll(dir) }
				pages := windowScreens(t, width, entry.PeekScript(dir, "MY_TOKEN", ending.safe, ending.limit), step)
				if len(pages) != 2 {
					t.Fatalf("%d pages, want one before the window clears and one after: %q", len(pages), pages)
				}
				wantLayout(t, ending.label+", before", pages[0], width)
				wantLayout(t, ending.label, pages[1], width)
				if want := "✦ ENVCTL / PEEK\n  Check a saved key\n" + ending.want + "    You can close this window.\n"; width == 80 && pages[1] != want {
					t.Errorf("closing page =\n%s\nwant\n%s", pages[1], want)
				}
				if strings.Contains(pages[1], "abcd") || strings.Contains(pages[0], "abcd…ijkl") != ending.safe {
					t.Errorf("the fragment is in the wrong place: %q", pages)
				}
			})
		}
	}
}

// A signal between Enter and the clearing must not leave the fragment on the screen, or the caller waiting.
func TestPeekClearsWhenASignalFollowsEnter(t *testing.T) {
	for _, signal := range []string{"TERM", "INT", "HUP", "QUIT"} {
		log := filepath.Join(t.TempDir(), "window.log")
		launcher := launcherFunc(func(script string) error {
			text, err := os.ReadFile(script)
			if err != nil {
				return err
			}
			slow := strings.Replace(string(text), "  clear_peek\n  titled=", "  kill -"+signal+" $$\n  sleep 0.1\n  clear_peek\n  titled=", 1)
			if slow == string(text) {
				t.Fatal("the script has no place to signal at")
			}
			if err := os.WriteFile(script, []byte(slow), 0o700); err != nil {
				return err
			}
			return (&syntheticLauncher{stdin: "\n", outLog: log}).Launch(script)
		})
		if err := testEntry(launcher).Peek("MY_TOKEN", "abcdefghijkl"); err != nil {
			t.Errorf("%s: the caller heard %v", signal, err)
		}
		window, _ := os.ReadFile(log)
		if _, after, cleared := strings.Cut(string(window), "\x1b[2J\x1b[3J\x1b[H"); !cleared || strings.Contains(after, "abcd") {
			t.Errorf("%s: the fragment is still on the screen: %q", signal, window)
		}
	}
}

// The user's own zsh settings cannot stop the peek window or add to what it shows.
func TestPeekWindowIgnoresTheUsersShellSettings(t *testing.T) {
	home := t.TempDir()
	if err := os.WriteFile(filepath.Join(home, ".zshenv"), []byte("alias say=true heading=true\ntypeset -r columns=9\nsetopt xtrace\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	var window []byte
	launcher := launcherFunc(func(script string) error {
		cmd := exec.Command(script) // as a terminal starts it, by its first line
		cmd.Env = append(os.Environ(), "HOME="+home, "ZDOTDIR="+home, "NO_COLOR=1")
		cmd.Stdin = strings.NewReader("\n")
		var err error
		window, err = cmd.CombinedOutput()
		return err
	})
	if err := testEntry(launcher).Peek("MY_TOKEN", "abcdefghijkl"); err != nil || strings.Count(string(window), "abcd") != 1 {
		t.Errorf("error %v, window\n%s", err, window)
	}
}

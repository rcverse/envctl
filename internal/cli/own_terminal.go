package cli

import (
	"io"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/rcverse/envctl/internal/render"
	"github.com/rcverse/envctl/internal/store"
	"golang.org/x/sys/unix"
)

// ownTerminal is the terminal that the user started set in, while envctl asks for the key there. Typing is hidden from
// before the first question until the outcome stands on the page.
type ownTerminal struct {
	*firstWindow
	stdout  io.Writer
	colours func() render.ColourMode
	over    chan struct{} // taken by the watch, which then ends
}

// asksHere reports whether set can ask in the terminal it was started in. A background job cannot, because the terminal
// belongs to the shell.
func asksHere(stdout io.Writer, state renderState) bool {
	return state.enabled && terminalFile(os.Stdin) && terminalWriter(stdout) && inForeground(int(os.Stdin.Fd()))
}

// setHere is set in the user's own terminal, from hiding what is typed to giving the terminal back.
func setHere(s *store.Store, e *Entry, args []string, stdout, stderr io.Writer, state renderState) error {
	entry := *e
	own := &ownTerminal{firstWindow: listenForStops(), stdout: stdout, colours: state.shown, over: make(chan struct{})}
	if entry.unheld = !own.hold(); entry.unheld {
		signal.Stop(own.stops)
		return mutationFreshnessResult(s, stderr, state, cmdSetRender(s, &entry, args, stdout, state))
	}
	if state.atHome {
		own.ahead = nil // the home page has read this terminal, so what waits is no command for the shell
	}
	entry.own = own
	own.watch()
	err := mutationFreshnessResult(s, stderr, state, cmdSetRender(s, &entry, args, stdout, state))
	code := exitErrRender(err, stderr, state)
	own.unwatch()
	own.end()
	return childExitCode(code)
}

// hold hides typing and takes what waits, such as the next command of several pasted together. It reports false when
// more waits than the terminal could take back. All of that stays where it is, and a new window has to ask.
func (t *ownTerminal) hold() bool {
	t.fd = int(os.Stdin.Fd())
	// The system stops this whole job when the script sets a terminal that is the shell's again. envctl has to outlast that.
	signal.Notify(t.broken, syscall.SIGPIPE, syscall.SIGTTOU)
	if !t.hide() {
		return false
	}
	waiting := func() int { n, _ := unix.IoctlGetInt(t.fd, ioctlWaiting); return n }
	for n := waiting(); n > 0; { // a paste can still be on its way, and its next line must not become the key
		time.Sleep(50 * time.Millisecond)
		if n >= putBackLimit {
			unix.IoctlSetTermios(t.fd, ioctlSetTermios, &t.before)
			t.held = false
			signal.Stop(t.broken)
			return false
		}
		more := waiting()
		if more == n {
			break
		}
		n = more
	}
	t.ahead = t.read(nil)
	return true
}

// watch ends envctl at a signal while nothing else looks for one, such as while the Keychain waits to be unlocked.
func (t *ownTerminal) watch() {
	go func() {
		select {
		case t.stop = <-t.stops:
			t.end()
		case t.over <- struct{}{}:
		}
	}()
}

func (t *ownTerminal) unwatch() { <-t.over }

// end is the first window's, apart from Ctrl-\. Go answers that signal with a long report about the program.
func (t *ownTerminal) end() {
	if t.stop == syscall.SIGQUIT && t.giveBack() {
		os.Exit(128 + int(syscall.SIGQUIT))
	}
	t.firstWindow.end()
}

// ask runs the entry window's script in this terminal. It returns the script's status and, for a refusal, its words.
func (t *ownTerminal) ask(script string, timeout, poll time.Duration) (status, words string, err error) {
	resumed := make(chan os.Signal, 1)
	signal.Notify(resumed, syscall.SIGCONT)
	defer signal.Stop(resumed)
	cmd := exec.Command("/bin/zsh", "-f", script)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, t.stdout, t.stdout
	if err := cmd.Start(); err != nil {
		return "", "", err
	}
	ended := make(chan struct{})
	go func() { cmd.Wait(); close(ended) }()
	late := time.After(timeout + 2*time.Second) // the script keeps the limit, and this is for one that cannot
	turn := time.NewTicker(poll)
	defer turn.Stop()
	for running := true; running; {
		select {
		case <-ended:
			running = false
		case t.stop = <-t.stops:
			err, running = errEntryStopped, false
		case <-late:
			err, running = errEntryTimeout, false
		case <-resumed: // the shell has turned typing on again, after a stop from outside
			t.hide()
		case <-turn.C:
			t.hide()
		}
	}
	if err != nil {
		cmd.Process.Signal(syscall.SIGTERM)
		cmd.Process.Signal(syscall.SIGCONT)
		select {
		case <-ended:
		case <-time.After(time.Second):
			cmd.Process.Kill()
			<-ended
		}
	}
	if !cmd.ProcessState.Success() {
		io.WriteString(t.stdout, "\x1b[?2004l\n") // it had no time to end its line, or to stop the marks round a paste
	}
	if inForeground(t.fd) { // the script needs Ctrl-C as a key, and what follows needs it as a signal
		unix.IoctlSetTermios(t.fd, ioctlSetTermios, &t.hidden)
	}
	t.last = time.Now() // so that the rest of a slow paste is waited for
	if err != nil {
		return "", "", err
	}
	outcome, _ := os.ReadFile(filepath.Join(filepath.Dir(script), "status")) // without one, the script did not finish
	status, words, _ = strings.Cut(strings.TrimSpace(string(outcome)), "\n")
	if status == "cancelled" {
		t.forget()
	}
	return status, words, nil
}

// background is what the script has to know about this terminal's colours.
func (t *ownTerminal) background() string {
	return map[render.ColourMode]string{render.None: "none", render.Basic: "unknown", render.Colour256: "dark", render.Colour256OnLight: "light"}[t.colours()]
}

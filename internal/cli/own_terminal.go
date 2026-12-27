package cli

import (
	"errors"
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
	left    bool          // the user has cancelled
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
	if entry.unheld = !own.hold(state.atHome); entry.unheld {
		signal.Stop(own.stops)
		return mutationFreshnessResult(s, stderr, state, cmdSetRender(s, &entry, args, stdout, state))
	}
	entry.own = own
	own.watch(false)
	err := mutationFreshnessResult(s, stderr, state, cmdSetRender(s, &entry, args, stdout, state))
	own.unwatch()
	code := exitOK
	// Ctrl-C ends the Keychain's program too, and envctl cannot tell then whether the key was saved.
	if errors.Is(err, errEntryStopped) || !own.stopped() {
		code = exitErrRender(err, stderr, state)
	}
	if own.left {
		code = 128 + int(syscall.SIGINT) // for a caller that ignores Ctrl-C, where the signal does nothing
	}
	own.end()
	return childExitCode(code)
}

// hold hides typing and takes what waits, such as the next command of several pasted together. It reports false when
// more waits than the terminal could take back. All of that stays where it is, and a new window has to ask. The home page
// has read this terminal, so what waits behind it is no command. It came too early for the first question, which says so.
func (t *ownTerminal) hold(atHome bool) bool {
	t.fd = int(os.Stdin.Fd())
	// The system stops this whole job when the script sets a terminal that is the shell's again. envctl has to outlast that.
	signal.Notify(t.broken, syscall.SIGPIPE, syscall.SIGTTOU)
	if !t.hide() {
		return false
	}
	if atHome {
		return true
	}
	for n := t.waiting(); n > 0; { // a paste can still be on its way, and its next line must not become the key
		time.Sleep(50 * time.Millisecond)
		if n >= putBackLimit {
			unix.IoctlSetTermios(t.fd, ioctlSetTermios, &t.before)
			t.held = false
			signal.Stop(t.broken)
			return false
		}
		more := t.waiting()
		if more == n {
			break
		}
		n = more
	}
	t.ahead = t.read(nil)
	return true
}

// waiting is how many characters nobody has read yet.
func (t *ownTerminal) waiting() int {
	n, _ := unix.IoctlGetInt(t.fd, ioctlWaiting)
	return n
}

// watch does what ask does for the terminal while the Keychain is asked, which can wait to be unlocked: a signal ends
// envctl, and typing stays hidden after a stop from outside. What is typed after the questions is dropped as it comes,
// and before them once it fills the terminal, which would hold Ctrl-C back.
func (t *ownTerminal) watch(asked bool) {
	go func() {
		turn := time.NewTicker(25 * time.Millisecond)
		defer turn.Stop()
		for {
			select {
			case t.stop = <-t.stops:
				t.end()
			case t.over <- struct{}{}:
				return
			case <-turn.C:
				t.hide()
				if asked = asked || t.waiting() >= putBackLimit; asked {
					t.drop()
				}
			}
		}
	}()
}

func (t *ownTerminal) unwatch() { <-t.over }

// end is the first window's, apart from Ctrl-\. Go answers that signal with a long report about the program.
func (t *ownTerminal) end() {
	if t.left {
		t.forget()
	}
	t.release() // first, because a signal can come while it drops the last of a paste, and a cancel sets that no limit
	if !t.stopped() && t.left {
		t.stop = syscall.SIGINT // a shell drops the rest of a pasted list only when a command ends as Ctrl-C ends it
	}
	if t.stop == syscall.SIGQUIT && t.giveBack() {
		os.Exit(128 + int(syscall.SIGQUIT))
	}
	t.firstWindow.end()
}

// ask runs the entry window's script in this terminal. It returns the script's status and, for a refusal, its words.
func (t *ownTerminal) ask(script string, timeout, poll time.Duration) (status, words string, err error) {
	cmd := exec.Command("/bin/zsh", "-f", script)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, t.stdout, t.stdout
	if err := cmd.Start(); err != nil {
		return "", "", err
	}
	if kind := os.Getenv("TERM"); kind != "" && kind != "dumb" {
		t.marks = t.stdout // the script begins the marks, and they stay until the last of a paste is dropped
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
		case <-turn.C: // after a stop from outside, the shell has turned typing on again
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
		io.WriteString(t.stdout, "\n") // it had no time to end its line
	}
	if inForeground(t.fd) { // the script needs Ctrl-C as a key, and what follows needs it as a signal
		unix.IoctlSetTermios(t.fd, ioctlSetTermios, &t.hidden)
	}
	t.last = time.Now()                                                      // so that the rest of a slow paste is waited for
	outcome, _ := os.ReadFile(filepath.Join(filepath.Dir(script), "status")) // without one, the script did not finish
	said := append(strings.Split(string(outcome), "\n"), "", "", "")
	status, words = said[0], said[1]
	t.paste = said[2] != "" || len(outcome) == 0 // a script that did not finish could not say
	t.tail = nil
	t.left = err == nil && status == "cancelled" // a script that envctl ends calls that a cancel too
	if err != nil {
		return "", "", err
	}
	return status, words, nil
}

// background is what the script has to know about this terminal's colours.
func (t *ownTerminal) background() string {
	return map[render.ColourMode]string{render.None: "none", render.Basic: "unknown", render.Colour256: "dark", render.Colour256OnLight: "light"}[t.colours()]
}

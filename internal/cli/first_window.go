package cli

import (
	"bytes"
	"io"
	"os"
	"os/signal"
	"regexp"
	"syscall"
	"time"

	"golang.org/x/sys/unix"
)

// firstWindow is the terminal that set, ask or peek was started in, while the user types in a new one. A key that is
// pasted here by mistake must not show, and the shell must not get it. Signals wait for the next turn of the wait,
// so that the terminal and the private folder are put right before envctl ends.
type firstWindow struct {
	fd     int          // -1 when stdin is no terminal: another one could belong to the program that runs envctl
	before unix.Termios // the settings to give back
	hidden unix.Termios // the settings that hide typing
	held   bool
	ahead  []byte // what waited before, such as the next command of several pasted together
	heard  []byte // what may still turn out to be the terminal's own answer
	last   time.Time
	paste  bool      // the terminal has said that a paste began, and not yet that it ended
	tail   []byte    // the last few characters read, because a mark can come in two parts
	marks  io.Writer // the terminal, while it marks where a paste begins and ends
	typed  bool
	stops  chan os.Signal
	broken chan os.Signal // a closed pipe must not end envctl while the terminal is held
	stop   os.Signal
}

// part of an answer about the background, which can come late and in pieces
var partOfAnswer = regexp.MustCompile(`\x1b(?:[\]PX^_]|\[?$|\[\?[0-9;]*$)`)

// what a terminal puts round a paste, after the Escape
var pasteBegins, pasteEnds = []byte("[200~"), []byte("[201~")

// such a mark, as far as it has come
var partOfMark = regexp.MustCompile(`\x1b\[(?:2|20|200)?$`)

func listenForStops() *firstWindow {
	w := &firstWindow{fd: -1, stops: make(chan os.Signal, 4), broken: make(chan os.Signal, 1)}
	for _, sent := range []os.Signal{syscall.SIGINT, syscall.SIGTERM, syscall.SIGHUP, syscall.SIGQUIT} {
		if !signal.Ignored(sent) {
			signal.Notify(w.stops, sent)
		}
	}
	return w
}

func holdFirstWindow() *firstWindow {
	w := listenForStops()
	if terminalFile(os.Stdin) {
		w.fd = int(os.Stdin.Fd())
		signal.Notify(w.broken, syscall.SIGPIPE)
		w.take()
	}
	return w
}

// take hides typing, and at first takes what waited.
func (w *firstWindow) take() {
	if first := !w.held; w.hide() && first {
		w.ahead = w.read(nil)
	}
}

// hide turns typing off, and reports whether it had to. The system stops a background job that changes the terminal, so that one waits for fg. After a
// stop that envctl did not see, the shell has turned typing on again, and hide turns it off anew.
func (w *firstWindow) hide() bool {
	if w.fd < 0 || !inForeground(w.fd) {
		return false
	}
	settings, err := unix.IoctlGetTermios(w.fd, ioctlGetTermios)
	if err != nil || w.held && settings.Lflag&unix.ECHO == 0 {
		return false
	}
	w.before = *settings
	settings.Lflag &^= unix.ICANON | unix.ECHO
	settings.Cc[unix.VMIN], settings.Cc[unix.VTIME] = 1, 0
	// Ctrl-Z comes as a key, so that the terminal is given back before anything stops. Go cannot do that from a signal.
	settings.Cc[unix.VSUSP], settings.Cc[delayedSuspend] = disabledKey, disabledKey
	if unix.IoctlSetTermios(w.fd, ioctlSetTermios, settings) != nil {
		return false
	}
	w.held, w.hidden = true, *settings
	return true
}

// read adds what has come to some, and notes whether a paste is on its way.
func (w *firstWindow) read(some []byte) []byte {
	for part := make([]byte, 256); lineWaiting(w.fd); {
		n, err := unix.Read(w.fd, part)
		if err == unix.EINTR {
			continue
		}
		if err != nil || n < 1 {
			break
		}
		some = append(some, part[:n]...)
		w.tail = append(w.tail, part[:n]...)
		clear(part[:n])
		if began, ended := bytes.LastIndex(w.tail, pasteBegins), bytes.LastIndex(w.tail, pasteEnds); began != ended {
			w.paste = began > ended
		}
		rest := copy(w.tail, w.tail[max(0, len(w.tail)-len(pasteEnds)):])
		clear(w.tail[rest:])
		w.tail = w.tail[:rest]
	}
	return some
}

// drop takes what was typed out of the terminal, where a full queue could hold later keys back. It reports a Ctrl-Z.
func (w *firstWindow) drop() (pausing bool) {
	if !w.held {
		return false
	}
	was := len(w.heard)
	if w.heard = w.read(w.heard); len(w.heard) > was {
		w.last = time.Now()
	}
	typed := typedIn(w.heard)
	if key := w.before.Cc[unix.VSUSP]; key != disabledKey && w.before.Lflag&unix.ISIG != 0 && bytes.IndexByte(typed, key) >= 0 {
		typed, pausing = bytes.ReplaceAll(typed, []byte{key}, nil), true
	}
	if part := partOfAnswer.FindIndex(typed); !pausing && !w.typed && part != nil && part[0] == 0 && time.Since(w.last) < 500*time.Millisecond {
		return false
	}
	w.typed = w.typed || len(typed) > 0
	clear(w.heard)
	w.heard = w.heard[:0]
	return pausing
}

// release drops the rest of a paste, then gives the terminal back as it was, with what waited there before.
func (w *firstWindow) release() {
	if w.marks != nil {
		defer io.WriteString(w.marks, "\x1b[?2004l")
		w.marks = nil
	}
	if !w.held {
		return
	}
	if !inForeground(w.fd) { // ended after a stop from outside: the shell has the terminal, and has put it right
		w.held, w.ahead = false, nil
		return
	}
	// A paste on a slow connection pauses, and its end must not go on alone.
	quiet, asked := 50*time.Millisecond, time.Time{} // asked is when a signal was first seen here
	if time.Since(w.last) < time.Second {
		quiet = 300 * time.Millisecond
	}
	for {
		limit, longest := quiet, 2*time.Second
		if w.paste || partOfMark.Match(w.tail) {
			limit, longest = 2*time.Second, 10*time.Second
		}
		if !waits(w.fd, limit) {
			break
		}
		came := w.read(nil)
		if len(came) == 0 {
			break // the terminal is gone
		}
		clear(came)
		quiet = 300 * time.Millisecond
		if w.stopped() && asked.IsZero() {
			asked = time.Now()
		}
		if w.stop != nil && time.Since(asked) > longest {
			break // a key that repeats must not keep envctl from ending
		}
	}
	if w.stopped() && (w.stop == syscall.SIGINT || w.stop == syscall.SIGQUIT) {
		w.forget()
	}
	discardTerminalInput(w.fd)
	for _, key := range w.ahead {
		unix.IoctlSetPointerInt(w.fd, unix.TIOCSTI, int(key))
	}
	unix.IoctlSetTermios(w.fd, ioctlSetTermios, &w.before)
	w.held, w.ahead = false, nil
}

// tend is one turn of the wait. It reports whether a signal asks envctl to end.
func (w *firstWindow) tend() (ending bool) {
	if w.stopped() {
		return true
	}
	w.take()
	if w.drop() {
		w.pause()
	}
	return w.stop != nil
}

// forget drops what waited before, as the terminal itself does at Ctrl-C, Ctrl-\ and Ctrl-Z.
func (w *firstWindow) forget() {
	if w.before.Lflag&unix.NOFLSH == 0 {
		w.ahead = nil
	}
}

// pause gives the terminal back, then stops every program of this job, as Ctrl-Z does.
func (w *firstWindow) pause() {
	w.forget()
	if w.release(); w.stop != nil {
		return
	}
	goesOn := make(chan os.Signal, 1)
	signal.Notify(goesOn, syscall.SIGCONT)
	defer signal.Stop(goesOn)
	syscall.Kill(0, syscall.SIGTSTP)
	select {
	case <-goesOn:
	case <-time.After(200 * time.Millisecond): // the system does not stop a program that no shell could start again
	}
	w.take() // at once, because the user may paste right after fg
}

// end gives the terminal back. After a signal it ends envctl the way that signal does.
func (w *firstWindow) end() {
	if w.giveBack() {
		syscall.Kill(os.Getpid(), w.stop.(syscall.Signal))
		time.Sleep(time.Second)
	}
}

// giveBack puts the terminal right, and reports whether a signal ends envctl.
func (w *firstWindow) giveBack() (ending bool) {
	w.release()
	signal.Stop(w.broken)
	signal.Stop(w.stops)
	return w.stopped()
}

// stopped reports whether a signal has asked envctl to end.
func (w *firstWindow) stopped() bool {
	if w.stop == nil {
		select {
		case w.stop = <-w.stops:
		default:
		}
	}
	return w.stop != nil
}

// inForeground reports whether this program, and not another job of the shell, has the terminal.
func inForeground(fd int) bool {
	group, err := unix.IoctlGetInt(fd, unix.TIOCGPGRP)
	return err == nil && group == unix.Getpgrp()
}

package cli

import (
	"bytes"
	"os"
	"os/signal"
	"regexp"
	"strconv"
	"syscall"
	"time"

	"github.com/rcverse/envctl/internal/render"
	"golang.org/x/sys/unix"
)

// backgroundQuestion asks a terminal for its background colour, then for what kind of terminal it is. Nearly
// every terminal answers the second, so an answer to that alone means that the first will not come.
const backgroundQuestion = "\x1b]11;?\x1b\\\x1b[c"

const backgroundLimit = time.Second

// A terminal keeps about 1,024 characters for a program that does not read them.
const putBackLimit = 1000

var (
	backgroundAnswer = regexp.MustCompile(`\x1b\]11;rgb:([0-9a-fA-F]{1,4})/([0-9a-fA-F]{1,4})/([0-9a-fA-F]{1,4})[^\x07\x1b]*(?:\x07|\x1b\\)`)
	kindAnswer       = regexp.MustCompile(`\x1b\[\?[0-9;]*c`)
	anyAnswer        = regexp.MustCompile(`\x1b[\]PX^_][^\x07\x1b]*(?:\x07|\x1b\\)|\x1b\[\?[0-9;]*c`)
	unfinishedAnswer = regexp.MustCompile(`\x1b[\]PX^_]`)
)

// terminalColours chooses the colours that can be read on this terminal's background. A terminal that does not
// say what its background is gets the basic colours, which its own theme sets.
func terminalColours(terminal *os.File) render.ColourMode {
	fd := int(terminal.Fd())
	// The system stops a background job that changes the terminal's settings.
	if group, err := unix.IoctlGetInt(fd, unix.TIOCGPGRP); err != nil || group != unix.Getpgrp() {
		return render.Basic
	}
	// Without reading, as after > /dev/tty, the answer would stay for whatever reads the terminal next.
	if flags, err := unix.FcntlInt(uintptr(fd), unix.F_GETFL, 0); err != nil || flags&unix.O_ACCMODE != unix.O_RDWR {
		return render.Basic
	}
	old, err := unix.IoctlGetTermios(fd, ioctlGetTermios)
	if err != nil {
		return render.Basic
	}
	interrupted := make(chan os.Signal, 1)
	signal.Notify(interrupted, syscall.SIGINT, syscall.SIGTERM, syscall.SIGHUP, syscall.SIGQUIT)
	defer signal.Stop(interrupted)
	quiet := *old
	quiet.Lflag &^= unix.ICANON | unix.ECHO
	quiet.Cc[unix.VMIN], quiet.Cc[unix.VTIME] = 1, 0
	// Ctrl-Z waits for the answer, which would go to the shell. It arrives as a character that no key is.
	suspend := old.Cc[unix.VSUSP]
	quiet.Cc[unix.VSUSP] = disabledKey
	suspends := old.Lflag&unix.ISIG != 0 && suspend != disabledKey
	if err := unix.IoctlSetTermios(fd, ioctlSetTermios, &quiet); err != nil {
		return render.Basic
	}
	var heard []byte
	// What was typed ahead belongs to a question or a shell that comes later, so it stays where it is. What is
	// typed from here on has to go back, and a system can refuse that: an empty character shows it first.
	if !lineWaiting(fd) && unix.IoctlSetPointerInt(fd, unix.TIOCSTI, 0) == nil {
		if _, err := terminal.WriteString(backgroundQuestion); err == nil {
			heard = hear(fd, interrupted)
		}
	}
	stop := suspends && bytes.IndexByte(typedIn(heard), suspend) >= 0
	if stop {
		heard = bytes.ReplaceAll(heard, []byte{suspend}, nil)
	}
	if len(interrupted) == 0 {
		// The terminal shows keys that go back while echo is on, and the next question may be for a passphrase.
		putBack(fd, heard)
	}
	unix.IoctlSetTermios(fd, ioctlSetTermios, old)
	select {
	case caught := <-interrupted:
		signal.Stop(interrupted)
		syscall.Kill(os.Getpid(), caught.(syscall.Signal))
		return render.Basic
	default:
	}
	if stop {
		syscall.Kill(os.Getpid(), syscall.SIGTSTP)
	}
	return coloursFor(heard)
}

// hear collects what the terminal sends until it has said what kind it is and nothing more waits, or the time
// is up. A colour can still follow the kind, so it gets a moment more. After a signal it gives the answer a moment to come, so that the shell does not get it.
func hear(fd int, interrupted chan os.Signal) []byte {
	var heard []byte
	some := make([]byte, 256)
	known, ending, extra := false, false, false
	var last time.Time
	for deadline := time.Now().Add(backgroundLimit); time.Now().Before(deadline); {
		if len(interrupted) > 0 && !ending {
			deadline, ending = time.Now().Add(100*time.Millisecond), true
		}
		var ready unix.FdSet
		ready.Set(fd)
		pause := unix.NsecToTimeval(int64(5 * time.Millisecond))
		if n, err := unix.Select(fd+1, &ready, nil, nil, &pause); n < 1 {
			// A paste can pause, and its parts belong together.
			quiet := len(typedIn(heard)) == 0 || time.Since(last) > 50*time.Millisecond
			if known && quiet && backgroundAnswer.Match(heard) || err != nil && err != unix.EINTR {
				break
			}
			continue
		}
		n, err := unix.Read(fd, some)
		if err == unix.EINTR {
			continue
		}
		if err != nil || n < 1 {
			break
		}
		heard, last = append(heard, some[:n]...), time.Now()
		known = known || kindAnswer.Match(heard)
		if known && !extra {
			extra = true
			if soon := time.Now().Add(100 * time.Millisecond); soon.Before(deadline) {
				deadline = soon
			}
		}
	}
	return heard
}

// typedIn is what a person typed among what was heard.
func typedIn(heard []byte) []byte {
	return bytes.ReplaceAll(anyAnswer.ReplaceAll(heard, nil), []byte{0}, nil)
}

// putBack gives keys typed during the question to whatever reads the terminal next, in their order. An answer
// never goes back, and neither does a part of what was typed: it could be another command.
func putBack(fd int, heard []byte) {
	typed := typedIn(heard)
	if unfinishedAnswer.Match(typed) || len(typed) > putBackLimit {
		dropPaste(fd, 50*time.Millisecond)
		return
	}
	for _, key := range typed {
		unix.IoctlSetPointerInt(fd, unix.TIOCSTI, int(key))
	}
}

// coloursFor reads the terminal's answer. The darker colours are for a background on which black text would
// stand out more than white text does.
func coloursFor(heard []byte) render.ColourMode {
	answer := backgroundAnswer.FindSubmatch(heard)
	if answer == nil {
		return render.Basic
	}
	light := 0.0
	for i, weight := range []float64{0.2126, 0.7152, 0.0722} {
		part := string(answer[i+1])
		value, _ := strconv.ParseUint(part, 16, 32)
		light += weight * render.Linear(float64(value)/float64(uint(1)<<(4*len(part))-1))
	}
	if light > 0.18 {
		return render.Colour256OnLight
	}
	return render.Colour256
}

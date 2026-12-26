package cli

import (
	"os"
	"os/signal"
	"regexp"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/rcverse/envctl/internal/render"
	"golang.org/x/sys/unix"
)

// backgroundQuestion asks a terminal for its background colour, then for what kind of terminal it is. Nearly
// every terminal answers the second, so an answer to that alone means that the first will not come.
const backgroundQuestion = "\x1b]11;?\x1b\\\x1b[c"

const backgroundLimit = time.Second

var (
	backgroundAnswer = regexp.MustCompile(`\x1b\]11;rgb:([0-9a-fA-F]{1,4})/([0-9a-fA-F]{1,4})/([0-9a-fA-F]{1,4})[^\x07\x1b]*(?:\x07|\x1b\\)`)
	kindAnswer       = regexp.MustCompile(`\x1b\[\?[0-9;]*c`)
	anyAnswer        = regexp.MustCompile(`\x1b[\]PX^_][^\x07\x1b]*(?:\x07|\x1b\\)|\x1b\[[0-?]*[ -/]*[@-~]|\x1bO.`)
)

// terminalColours chooses the colours that can be read on this terminal's background. A terminal that does not
// say what its background is gets the basic colours, which its own theme sets.
func terminalColours(terminal *os.File) render.ColourMode {
	fd := int(terminal.Fd())
	// The system stops a background job that changes the terminal's settings.
	if group, err := unix.IoctlGetInt(fd, unix.TIOCGPGRP); err != nil || group != unix.Getpgrp() {
		return render.Basic
	}
	old, err := unix.IoctlGetTermios(fd, ioctlGetTermios)
	if err != nil {
		return render.Basic
	}
	interrupted := make(chan os.Signal, 1)
	signal.Notify(interrupted, syscall.SIGINT, syscall.SIGTERM, syscall.SIGHUP)
	defer signal.Stop(interrupted)
	quiet := *old
	quiet.Lflag &^= unix.ICANON | unix.ECHO
	quiet.Cc[unix.VMIN], quiet.Cc[unix.VTIME] = 1, 0
	if err := unix.IoctlSetTermios(fd, ioctlSetTermios, &quiet); err != nil {
		return render.Basic
	}
	var heard []byte
	// What was typed ahead belongs to a question or a shell that comes later, so it stays where it is.
	if !lineWaiting(fd) {
		if _, err := terminal.WriteString(backgroundQuestion); err == nil {
			heard = hear(fd, interrupted)
		}
	}
	unix.IoctlSetTermios(fd, ioctlSetTermios, old)
	select {
	case caught := <-interrupted:
		signal.Stop(interrupted)
		syscall.Kill(os.Getpid(), caught.(syscall.Signal))
		return render.Basic
	default:
	}
	putBack(fd, heard)
	return coloursFor(heard)
}

// hear collects what the terminal sends until it has said what kind it is, or the time is up.
func hear(fd int, interrupted chan os.Signal) []byte {
	var heard []byte
	some := make([]byte, 256)
	for deadline := time.Now().Add(backgroundLimit); time.Now().Before(deadline) && len(interrupted) == 0; {
		var ready unix.FdSet
		ready.Set(fd)
		pause := unix.NsecToTimeval(int64(5 * time.Millisecond))
		if n, err := unix.Select(fd+1, &ready, nil, nil, &pause); n < 1 {
			if err != nil && err != unix.EINTR {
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
		if heard = append(heard, some[:n]...); kindAnswer.Match(heard) {
			break
		}
	}
	return heard
}

// putBack gives keys typed during the question to whatever reads the terminal next. An answer never goes back.
func putBack(fd int, heard []byte) {
	typed, _, _ := strings.Cut(string(anyAnswer.ReplaceAll(heard, nil)), "\x1b")
	for _, key := range []byte(typed) {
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

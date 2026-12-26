//go:build linux

package cli

import (
	"errors"
	"os"
	"strings"

	"golang.org/x/sys/unix"
)

// These read and change a terminal's settings on this platform. The change is immediate and keeps typed keys.
const (
	ioctlGetTermios = unix.TCGETS
	ioctlSetTermios = unix.TCSETS
)

// programPipe joins a program's output to its reader.
func programPipe() (r, w *os.File, err error) { return os.Pipe() }

// discardTerminalInput drops typed or pasted input the program has not read yet.
func discardTerminalInput(fd int) error {
	return unix.IoctlSetInt(fd, unix.TCFLSH, unix.TCIFLUSH)
}

// canPutBack says whether a program may give typed keys back to its own terminal. Linux 6.2 and later can
// refuse it.
func canPutBack() bool {
	setting, err := os.ReadFile("/proc/sys/dev/tty/legacy_tiocsti")
	return errors.Is(err, os.ErrNotExist) || err == nil && strings.TrimSpace(string(setting)) == "1"
}

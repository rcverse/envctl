//go:build linux

package cli

import (
	"os"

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

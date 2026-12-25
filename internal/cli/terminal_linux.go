//go:build linux

package cli

import (
	"os"

	"golang.org/x/sys/unix"
)

// ioctlGetTermios reads a terminal's settings on this platform.
const ioctlGetTermios = unix.TCGETS

// programPipe joins a program's output to its reader.
func programPipe() (r, w *os.File, err error) { return os.Pipe() }

// discardTerminalInput drops typed or pasted input the program has not read yet.
func discardTerminalInput(fd int) error {
	return unix.IoctlSetInt(fd, unix.TCFLSH, unix.TCIFLUSH)
}

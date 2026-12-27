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
	ioctlWaiting    = unix.TIOCINQ // how many characters wait
)

// disabledKey turns off a key of the terminal, such as the one that suspends.
const disabledKey = 0

// delayedSuspend is a second key that suspends. Linux has the one.
const delayedSuspend = unix.VSUSP

// programPipe joins a program's output to its reader.
func programPipe() (r, w *os.File, err error) { return os.Pipe() }

// discardTerminalInput drops typed or pasted input the program has not read yet.
func discardTerminalInput(fd int) error {
	return unix.IoctlSetInt(fd, unix.TCFLSH, unix.TCIFLUSH)
}

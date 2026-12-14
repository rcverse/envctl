//go:build darwin

package main

import "golang.org/x/sys/unix"

// ioctlGetTermios reads a terminal's settings on this platform.
const ioctlGetTermios = unix.TIOCGETA

// discardTerminalInput drops typed or pasted input the program has not read yet.
func discardTerminalInput(fd int) error {
	return unix.IoctlSetPointerInt(fd, unix.TIOCFLUSH, 1) // FREAD: the input queue only
}

//go:build darwin

package cli

import (
	"os"
	"syscall"

	"golang.org/x/sys/unix"
)

// These read and change a terminal's settings on this platform. The change is immediate and keeps typed keys.
const (
	ioctlGetTermios = unix.TIOCGETA
	ioctlSetTermios = unix.TIOCSETA
	ioctlWaiting    = 0x4004667f // FIONREAD, how many characters wait
)

// disabledKey turns off a key of the terminal, such as the one that suspends.
const disabledKey = 0xff

// delayedSuspend is a second key that suspends, Ctrl-Y, at the moment a program reads it.
const delayedSuspend = unix.VDSUSP

// programPipe joins a program's output to its reader. It is a socket pair, because Node drops what a pipe cannot
// take at once when a program calls process.exit(), and a pipe takes 64 KB. macOS allows a socket 8 MB.
func programPipe() (r, w *os.File, err error) {
	syscall.ForkLock.RLock()
	pair, err := unix.Socketpair(unix.AF_UNIX, unix.SOCK_STREAM, 0)
	if err == nil {
		unix.CloseOnExec(pair[0])
		unix.CloseOnExec(pair[1])
	}
	syscall.ForkLock.RUnlock()
	if err != nil {
		return nil, nil, err
	}
	// A Mac set to less takes the largest that it allows.
	for size := pipeHolds; size > 64<<10; size /= 2 {
		if unix.SetsockoptInt(pair[0], unix.SOL_SOCKET, unix.SO_RCVBUF, size) == nil &&
			unix.SetsockoptInt(pair[1], unix.SOL_SOCKET, unix.SO_SNDBUF, size) == nil {
			break
		}
	}
	unix.Shutdown(pair[0], unix.SHUT_WR) // output goes one way
	return os.NewFile(uintptr(pair[0]), "program output"), os.NewFile(uintptr(pair[1]), "program output"), nil
}

// discardTerminalInput drops typed or pasted input the program has not read yet.
func discardTerminalInput(fd int) error {
	return unix.IoctlSetPointerInt(fd, unix.TIOCFLUSH, 1) // FREAD: the input queue only
}

package cli

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/rcverse/envctl/internal/exit"
	"github.com/rcverse/envctl/internal/store"
	"golang.org/x/sys/unix"
)

func cmdRemove(s *store.Store, args []string, stdout io.Writer, state renderState, noInteraction bool, timeout time.Duration) error {
	yes := len(args) == 2 && args[1] == "--yes"
	if yes {
		args = args[:1]
	}
	name, err := commandName("remove", args)
	if err != nil {
		return err
	}
	if !yes {
		if noInteraction {
			return exit.New(exitUsage, "removing %s requires --yes with --no-interaction\n  envctl remove %s --yes", name, name)
		}
		if err := confirmRemoval(os.Stdin, stdout, state, name, timeout); err != nil {
			return err
		}
	}
	if err := s.Remove(name); err != nil {
		return err
	}
	writeReceipt(stdout, state, "remove", "Remove a key", name, "removed", "Removed "+name+".")
	return nil
}

func confirmRemoval(stdin io.Reader, stdout io.Writer, state renderState, name string, timeout time.Duration) error {
	var err error
	if state.enabled {
		state.page.Title("remove", "Remove a key")
		err = state.page.Question("Remove " + name + " from your Keychain? Without a backup, envctl cannot bring it back.")
	} else {
		_, err = fmt.Fprintf(stdout, "Remove %s from the Keychain and index? [y/N] ", name)
	}
	if err != nil {
		return exit.New(exitSystem, "cannot display removal confirmation for %s", name)
	}
	yes, inTime := readYes(stdin, state, timeout)
	if !inTime {
		return exit.New(exitUsage, "removal timed out for %s; nothing was removed", name)
	}
	if !yes {
		return exit.New(exitUsage, "removal cancelled for %s; nothing was removed", name)
	}
	return nil
}

// readYes waits for a typed answer and Enter, with no limit when timeout is 0. Only y and yes mean yes.
func readYes(stdin io.Reader, state renderState, timeout time.Duration) (yes, inTime bool) {
	type reply struct {
		line string
		err  error
	}
	// The terminal showed an Enter on the question's line only if it came after the question.
	file, typed := stdin.(*os.File)
	typed = typed && terminalFile(file) && !lineWaiting(int(file.Fd()))
	answer := make(chan reply, 1)
	go func() {
		line, err := bufio.NewReader(stdin).ReadString('\n')
		answer <- reply{line, err}
	}()
	var late <-chan time.Time
	if timeout > 0 {
		timer := time.NewTimer(timeout)
		defer timer.Stop()
		late = timer.C
	}
	select {
	case <-late:
		return false, false
	case given := <-answer:
		if state.enabled && typed && given.err == nil {
			state.page.Ended()
		}
		decision := strings.ToLower(strings.TrimSpace(given.line))
		return decision == "y" || decision == "yes", true
	}
}

// lineWaiting reports whether a whole typed line is there to read already.
func lineWaiting(fd int) bool {
	var ready unix.FdSet
	ready.Set(fd)
	n, err := unix.Select(fd+1, &ready, nil, nil, &unix.Timeval{})
	return err == nil && n > 0
}

// waits reports whether something to read comes within a time.
func waits(fd int, limit time.Duration) bool {
	for deadline := time.Now().Add(limit); ; {
		var ready unix.FdSet
		ready.Set(fd)
		pause := unix.NsecToTimeval(max(0, int64(time.Until(deadline))))
		if n, err := unix.Select(fd+1, &ready, nil, nil, &pause); err != unix.EINTR {
			return err == nil && n > 0
		}
	}
}

// dropPaste drops what comes until nothing has come for a time. A part of a paste could be a command, or a key.
func dropPaste(fd int, quiet time.Duration) {
	for rest := make([]byte, 256); waits(fd, quiet); {
		if n, err := unix.Read(fd, rest); err != unix.EINTR && (n < 1 || err != nil) {
			return
		}
	}
}

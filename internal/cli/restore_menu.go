package cli

import (
	"errors"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/rcverse/envctl/internal/exit"
	"github.com/rcverse/envctl/internal/render"
	"golang.org/x/sys/unix"
	"golang.org/x/term"
)

func readRestoreMenuKey(stdin *os.File, prompt openLine, deadline time.Time) (byte, error) {
	fd := int(stdin.Fd())
	oldState, err := term.MakeRaw(fd)
	if err != nil {
		return 0, exit.New(exitUsage, "cannot prepare the restore conflict menu")
	}
	defer term.Restore(fd, oldState)
	flags, err := unix.FcntlInt(uintptr(fd), unix.F_GETFL, 0)
	if err != nil {
		return 0, exit.New(exitUsage, "cannot prepare the restore conflict menu")
	}
	if _, err := unix.FcntlInt(uintptr(fd), unix.F_SETFL, flags|unix.O_NONBLOCK); err != nil {
		return 0, exit.New(exitUsage, "cannot prepare the restore conflict menu")
	}
	defer unix.FcntlInt(uintptr(fd), unix.F_SETFL, flags)
	if err := prompt.show(); err != nil {
		return 0, exit.New(exitSystem, "cannot display the restore conflict menu")
	}
	one := make([]byte, 1)
	for {
		n, readErr := stdin.Read(one)
		if readErr != nil && !errors.Is(readErr, unix.EAGAIN) && !errors.Is(readErr, unix.EWOULDBLOCK) {
			return 0, exit.New(exitUsage, "restore cancelled; nothing was restored")
		}
		if time.Now().After(deadline) {
			prompt.end()
			return 0, exit.New(exitUsage, "restore conflict menu timed out; nothing was restored")
		}
		if readErr != nil || n == 0 {
			time.Sleep(5 * time.Millisecond)
			continue
		}
		switch one[0] {
		case 0x03, 0x04:
			prompt.end()
			return 0, exit.New(exitUsage, "restore cancelled; nothing was restored")
		case '\r', '\n':
			prompt.end()
			return 0, nil
		default:
			prompt.end()
			return one[0], nil
		}
	}
}

// resolveRestoreMenu asks about every key that differs, then about the whole plan. It reports whether
// the user said yes.
func resolveRestoreMenu(plan *restorePlan, stdin *os.File, stdout io.Writer, state renderState, timeout time.Duration) (bool, error) {
	page := state.page
	if state.enabled {
		page.Title("restore", restoreTitle(restoreOptions{}))
		writeRestoreBackup(page, plan)
	}
	if stdin == nil || !term.IsTerminal(int(stdin.Fd())) {
		return false, exit.New(exitUsage, "restore conflicts require a real terminal or explicit --overwrite/--keep")
	}
	// On a page the line stays open until the choice stands on it, in words.
	raw := page.On(rawLines{stdout})
	waiting := openLine{show: func() error { return nil }, end: func() {}}
	width := 0
	for _, name := range restorePlanNames(plan.items, restoreConflict) {
		width = max(width, render.Width(name))
	}
	if state.enabled {
		page.Heading("?", "Which do you want?", "Enter/k This Mac's (default)   o The backup's   q Cancel")
	}
	deadline := time.Now().Add(timeout)
	for i := range plan.items {
		item := &plan.items[i]
		if item.action != restoreConflict {
			continue
		}
		line := plainLine(stdout, fmt.Sprintf("%s: archived policy %s; keep current (default) [k] / overwrite archived [o]? ", item.record.name, item.record.policy))
		if state.enabled {
			line = openLine{show: func() error { return raw.Choice(item.record.name, width) }, end: waiting.end}
		}
		for item.action == restoreConflict {
			key, err := readRestoreMenuKey(stdin, line, deadline)
			if err != nil {
				return false, err
			}
			choice := "this Mac's"
			switch key {
			case 0, 'k', 'K':
				item.action = restoreKeep
			case 'o', 'O':
				item.action, choice = restoreOverwrite, "the backup's"
			case 'q', 'Q':
				return false, exit.New(exitUsage, "restore cancelled; nothing was restored")
			default:
				if state.enabled {
					line = waiting // it is on the screen already
				}
				continue
			}
			if state.enabled {
				page.Answer(choice)
			} else {
				fmt.Fprintf(stdout, "%s: %s\n", item.record.name, item.action)
			}
		}
	}
	line := plainLine(stdout, "Apply restore plan: [y/N] ")
	if state.enabled {
		writeRestoreOutcomes(page, plan, true)
		line = openLine{show: func() error { return askRestore(raw) }, end: waiting.end}
	} else {
		writeRestorePlan(stdout, plan)
	}
	for {
		key, err := readRestoreMenuKey(stdin, line, deadline)
		if err != nil {
			return false, err
		}
		switch key {
		case 'y', 'Y':
			if state.enabled {
				page.Answer("y")
			}
			return true, nil
		case 0, 'n', 'N', 'q', 'Q':
			if state.enabled {
				page.Answer("n")
			}
			return false, nil
		}
		if state.enabled {
			line = waiting
		}
	}
}

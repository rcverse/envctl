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

func readRestoreMenuKey(stdin *os.File, stdout io.Writer, prompt string, deadline time.Time) (byte, error) {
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
	if _, err := fmt.Fprint(stdout, prompt); err != nil {
		return 0, exit.New(exitSystem, "cannot display the restore conflict menu")
	}
	one := make([]byte, 1)
	for {
		n, readErr := stdin.Read(one)
		if readErr != nil && !errors.Is(readErr, unix.EAGAIN) && !errors.Is(readErr, unix.EWOULDBLOCK) {
			return 0, exit.New(exitUsage, "restore cancelled; nothing was restored")
		}
		if time.Now().After(deadline) {
			fmt.Fprint(stdout, "\r\n")
			return 0, exit.New(exitUsage, "restore conflict menu timed out; nothing was restored")
		}
		if readErr != nil || n == 0 {
			time.Sleep(5 * time.Millisecond)
			continue
		}
		switch one[0] {
		case 0x03, 0x04:
			fmt.Fprint(stdout, "\r\n")
			return 0, exit.New(exitUsage, "restore cancelled; nothing was restored")
		case '\r', '\n':
			fmt.Fprint(stdout, "\r\n")
			return 0, nil
		default:
			fmt.Fprint(stdout, "\r\n")
			return one[0], nil
		}
	}
}

func resolveRestoreMenu(plan *restorePlan, stdin *os.File, stdout io.Writer, state renderState, timeout time.Duration) (bool, error) {
	if state.enabled {
		writeRestorePlanSurface(stdout, plan, state, false)
	}
	if stdin == nil || !term.IsTerminal(int(stdin.Fd())) {
		return false, exit.New(exitUsage, "restore conflicts require a real terminal or explicit --overwrite/--keep")
	}
	if state.enabled {
		r := render.New(stdout, state.colour)
		r.Rule()
		r.Section("↻", "Conflict choices")
	}
	deadline := time.Now().Add(timeout)
	for i := range plan.items {
		item := &plan.items[i]
		if item.action != restoreConflict {
			continue
		}
		if state.enabled {
			writeRestoreSettings(render.New(stdout, state.colour), *item)
		}
		for {
			prompt := fmt.Sprintf("%s: archived policy %s; keep current (default) [k] / overwrite archived [o]? ", item.record.name, item.record.policy)
			if state.enabled {
				prompt = fmt.Sprintf("  %s: Enter/k: keep current (default) · o: use archive · q: cancel: ", item.record.name)
			}
			key, err := readRestoreMenuKey(stdin, stdout, prompt, deadline)
			if err != nil {
				return false, err
			}
			switch key {
			case 0, 'k', 'K':
				item.action = restoreKeep
			case 'o', 'O':
				item.action = restoreOverwrite
			case 'q', 'Q':
				return false, exit.New(exitUsage, "restore cancelled; nothing was restored")
			default:
				continue
			}
			if state.enabled {
				choice := "Keep the current credential"
				if item.action == restoreOverwrite {
					choice = "Use the archived credential"
				}
				render.New(stdout, state.colour).Message(render.Info, choice+" for "+item.record.name+".", "")
			} else {
				fmt.Fprintf(stdout, "%s: %s\n", item.record.name, item.action)
			}
			break
		}
	}
	if state.enabled {
		r := render.New(stdout, state.colour)
		r.Rule()
		r.Section("▤", "Resolved plan")
		writeAttendedRestoreGroups(r, plan)
	} else {
		writeRestorePlan(stdout, plan)
	}
	for {
		key, err := readRestoreMenuKey(stdin, stdout, "Apply restore plan: [y/N] ", deadline)
		if err != nil {
			return false, err
		}
		switch key {
		case 'y', 'Y':
			return true, nil
		case 0, 'n', 'N', 'q', 'Q':
			return false, nil
		}
	}
}

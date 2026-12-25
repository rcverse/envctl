package cli

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"syscall"
	"time"
	"unicode/utf8"

	"github.com/rcverse/envctl/internal/exit"
	"github.com/rcverse/envctl/internal/render"
	"golang.org/x/sys/unix"
	"golang.org/x/term"
)

func promptArchivePassphrase(command, title string, confirm bool, stdin *os.File, stdout io.Writer, state renderState, timeout time.Duration) (string, error) {
	if stdin == nil || !term.IsTerminal(int(stdin.Fd())) {
		return "", exit.New(exitUsage, "%s requires a real terminal for passphrase entry", command)
	}
	if state.enabled {
		r := render.New(stdout, state.colour)
		r.Header(command, title)
		r.Section("✎", "Passphrase")
	}
	deadline := time.Now().Add(timeout)
	passphrase, err := readMaskedLine(command, stdin, stdout, "Passphrase: ", deadline)
	if err != nil {
		return "", err
	}
	if passphrase == "" {
		return "", archivePassphraseFailure(command, "passphrase must not be empty")
	}
	if confirm {
		confirmation, err := readMaskedLine(command, stdin, stdout, "Confirm passphrase: ", deadline)
		if err != nil {
			return "", err
		}
		if passphrase != confirmation {
			return "", archivePassphraseFailure(command, "the two passphrases did not match")
		}
	}
	return passphrase, nil
}

var passphraseReasons = map[string]string{
	"passphrase must not be empty":      "The passphrase cannot be empty.",
	"the two passphrases did not match": "The two did not match.",
	"passphrase entry cancelled":        "Cancelled.",
	"passphrase entry timed out":        "Time ran out.",
	"passphrase entry interrupted":      "Something stopped envctl.",
}

func archivePassphraseFailure(command, reason string) error {
	outcome, said := "nothing was changed", "Nothing was restored."
	switch command {
	case "backup":
		outcome, said = "no archive was created", "No backup was made."
	case "load":
		outcome, said = "nothing was loaded", "Nothing was loaded."
	}
	return exit.New(exitUsage, "%s; %s", reason, outcome).Say(passphraseReasons[reason] + " " + said)
}

func readMaskedLine(command string, stdin *os.File, stdout io.Writer, prompt string, deadline time.Time) (string, error) {
	fd := int(stdin.Fd())
	// SIGTERM and SIGHUP are caught from before the terminal leaves its normal mode until after it is
	// back, so neither can end the process with the terminal raw; one that arrives meanwhile ends
	// the entry, even when it races a completed one.
	interrupted := make(chan os.Signal, 1)
	signal.Notify(interrupted, syscall.SIGTERM, syscall.SIGHUP)
	defer signal.Stop(interrupted)
	keys := terminalEditingKeys(fd)
	oldState, err := term.MakeRaw(fd)
	if err != nil {
		return "", exit.New(exitUsage, "cannot prepare terminal passphrase entry")
	}
	flags, err := unix.FcntlInt(uintptr(fd), unix.F_GETFL, 0)
	if err != nil {
		term.Restore(fd, oldState)
		return "", exit.New(exitUsage, "cannot prepare terminal passphrase entry")
	}
	if _, err := unix.FcntlInt(uintptr(fd), unix.F_SETFL, flags|unix.O_NONBLOCK); err != nil {
		term.Restore(fd, oldState)
		return "", exit.New(exitUsage, "cannot prepare terminal passphrase entry")
	}
	entered, reason := readMaskedEntry(stdin, stdout, prompt, deadline, interrupted, keys)
	if reason == "" {
		select {
		case <-interrupted:
			reason = "passphrase entry interrupted"
		default:
		}
	}
	if reason != "" {
		// Input still queued, such as the rest of a paste, must not reach the shell after us.
		discardTerminalInput(fd)
	}
	unix.FcntlInt(uintptr(fd), unix.F_SETFL, flags)
	restoreErr := term.Restore(fd, oldState)
	passphrase := string(entered)
	clear(entered[:cap(entered)])
	switch {
	case reason == "cannot display the passphrase prompt":
		return "", exit.New(exitSystem, "cannot display the passphrase prompt")
	case reason != "":
		return "", archivePassphraseFailure(command, reason)
	case restoreErr != nil:
		return "", exit.New(exitSystem, "cannot restore the terminal after passphrase entry")
	}
	return passphrase, nil
}

// readMaskedEntry reads one masked line in raw mode. It returns the entry, or the reason the entry
// ended without one. Bytes it discards are cleared at once.
func readMaskedEntry(stdin *os.File, stdout io.Writer, prompt string, deadline time.Time, interrupted <-chan os.Signal, keys editingKeys) ([]byte, string) {
	if _, err := fmt.Fprint(stdout, prompt); err != nil {
		return nil, "cannot display the passphrase prompt"
	}
	entered := make([]byte, 0, 256) // room enough that appends rarely leave an uncleared copy behind
	one := make([]byte, 1)
	for {
		select {
		case <-interrupted:
			fmt.Fprint(stdout, "\r\n")
			return entered, "passphrase entry interrupted"
		default:
		}
		n, readErr := stdin.Read(one)
		if readErr != nil && !errors.Is(readErr, unix.EAGAIN) && !errors.Is(readErr, unix.EWOULDBLOCK) {
			return entered, "passphrase entry cancelled"
		}
		if time.Now().After(deadline) {
			fmt.Fprint(stdout, "\r\n")
			return entered, "passphrase entry timed out"
		}
		if readErr != nil || n == 0 {
			time.Sleep(5 * time.Millisecond)
			continue
		}
		// The same keystrokes give the same passphrase as at age's prompt, where the terminal's line
		// discipline applies its erase, word-erase and kill characters and age's password reader
		// (golang.org/x/term) drops one byte for a backspace that reaches it.
		switch b := one[0]; {
		case b == '\r' || b == '\n':
			fmt.Fprint(stdout, "\r\n")
			return entered, ""
		case b == 0x03 || b == 0x04:
			fmt.Fprint(stdout, "\r\n")
			return entered, "passphrase entry cancelled"
		case keys.is(b, keys.erase):
			if len(entered) > 0 {
				size := 1
				if keys.utf8 {
					_, size = utf8.DecodeLastRune(entered)
				}
				entered = truncateWiped(entered, len(entered)-size)
			}
		case keys.is(b, keys.kill):
			entered = truncateWiped(entered, 0)
		case keys.is(b, keys.wordErase): // trailing blanks, then the word before them
			keep := len(bytes.TrimRight(entered, " \t"))
			keep = bytes.LastIndexAny(entered[:keep], " \t") + 1
			entered = truncateWiped(entered, keep)
		case b == '\b':
			if len(entered) > 0 {
				entered = truncateWiped(entered, len(entered)-1)
			}
		default:
			entered = append(entered, b)
		}
		one[0] = 0
	}
}

// truncateWiped shortens b to n bytes and clears the bytes it drops.
func truncateWiped(b []byte, n int) []byte {
	clear(b[n:])
	return b[:n]
}

// editingKeys are the terminal's own line-editing characters, read before raw mode turns the
// terminal's editing off, so the prompt can apply them as the terminal would for age.
type editingKeys struct {
	erase, kill, wordErase byte
	utf8                   bool
}

// is reports whether b is the editing character key; a disabled character (0 or 0xff) matches nothing.
func (editingKeys) is(b, key byte) bool {
	return key != 0 && key != 0xff && b == key
}

func terminalEditingKeys(fd int) editingKeys {
	settings, err := unix.IoctlGetTermios(fd, ioctlGetTermios)
	if err != nil {
		return editingKeys{erase: 0x7f, kill: 0x15, wordErase: 0x17, utf8: true}
	}
	return editingKeys{
		erase:     settings.Cc[unix.VERASE],
		kill:      settings.Cc[unix.VKILL],
		wordErase: settings.Cc[unix.VWERASE],
		utf8:      settings.Iflag&unix.IUTF8 != 0,
	}
}

package main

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

	"golang.org/x/sys/unix"
	"golang.org/x/term"
)

func promptArchivePassphrase(command, title string, confirm bool, stdin *os.File, stdout io.Writer, state renderState, timeout time.Duration) (string, error) {
	if stdin == nil || !term.IsTerminal(int(stdin.Fd())) {
		return "", failf(exitUsage, "%s requires a real terminal for passphrase entry", command)
	}
	if state.enabled {
		r := newLineRenderer(stdout, state.colour)
		r.header(command, title)
		r.section("✎", "Passphrase")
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

func archivePassphraseFailure(command, reason string) error {
	outcome := "nothing was changed"
	switch command {
	case "backup":
		outcome = "no archive was created"
	case "load":
		outcome = "nothing was loaded"
	}
	return failf(exitUsage, "%s; %s", reason, outcome)
}

func readMaskedLine(command string, stdin *os.File, stdout io.Writer, prompt string, deadline time.Time) (string, error) {
	fd := int(stdin.Fd())
	// SIGTERM and SIGHUP are caught from before the terminal leaves its normal mode until after it is
	// back, so neither can end the process with the terminal raw; one that arrives meanwhile ends
	// the entry, even when it races a completed one.
	interrupted := make(chan os.Signal, 1)
	signal.Notify(interrupted, syscall.SIGTERM, syscall.SIGHUP)
	defer signal.Stop(interrupted)
	oldState, err := term.MakeRaw(fd)
	if err != nil {
		return "", failf(exitUsage, "cannot prepare terminal passphrase entry")
	}
	flags, err := unix.FcntlInt(uintptr(fd), unix.F_GETFL, 0)
	if err != nil {
		term.Restore(fd, oldState)
		return "", failf(exitUsage, "cannot prepare terminal passphrase entry")
	}
	if _, err := unix.FcntlInt(uintptr(fd), unix.F_SETFL, flags|unix.O_NONBLOCK); err != nil {
		term.Restore(fd, oldState)
		return "", failf(exitUsage, "cannot prepare terminal passphrase entry")
	}
	entered, reason := readMaskedEntry(stdin, stdout, prompt, deadline, interrupted)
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
		return "", failf(exitSystem, "%s", reason)
	case reason != "":
		return "", archivePassphraseFailure(command, reason)
	case restoreErr != nil:
		return "", failf(exitSystem, "cannot restore the terminal after passphrase entry")
	}
	return passphrase, nil
}

// readMaskedEntry reads one masked line in raw mode. It returns the entry, or the reason the entry
// ended without one. Bytes it discards are cleared at once.
func readMaskedEntry(stdin *os.File, stdout io.Writer, prompt string, deadline time.Time, interrupted <-chan os.Signal) ([]byte, string) {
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
		switch one[0] {
		case '\r', '\n':
			fmt.Fprint(stdout, "\r\n")
			return entered, ""
		case 0x03, 0x04:
			fmt.Fprint(stdout, "\r\n")
			return entered, "passphrase entry cancelled"
		case 0x7f, 0x08: // erase one character, as the terminal's line discipline does for age
			if len(entered) > 0 {
				_, size := utf8.DecodeLastRune(entered)
				entered = truncateWiped(entered, len(entered)-size)
			}
		case 0x15: // Ctrl-U: erase the line
			entered = truncateWiped(entered, 0)
		case 0x17: // Ctrl-W: erase trailing blanks, then the word before them
			keep := len(bytes.TrimRight(entered, " \t"))
			keep = bytes.LastIndexAny(entered[:keep], " \t") + 1
			entered = truncateWiped(entered, keep)
		default:
			entered = append(entered, one[0])
		}
		one[0] = 0
	}
}

// truncateWiped shortens b to n bytes and clears the bytes it drops.
func truncateWiped(b []byte, n int) []byte {
	clear(b[n:])
	return b[:n]
}

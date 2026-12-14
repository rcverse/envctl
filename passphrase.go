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
	oldState, err := term.MakeRaw(fd)
	if err != nil {
		return "", failf(exitUsage, "cannot prepare terminal passphrase entry")
	}
	defer term.Restore(fd, oldState)
	flags, err := unix.FcntlInt(uintptr(fd), unix.F_GETFL, 0)
	if err != nil {
		return "", failf(exitUsage, "cannot prepare terminal passphrase entry")
	}
	if _, err := unix.FcntlInt(uintptr(fd), unix.F_SETFL, flags|unix.O_NONBLOCK); err != nil {
		return "", failf(exitUsage, "cannot prepare terminal passphrase entry")
	}
	defer unix.FcntlInt(uintptr(fd), unix.F_SETFL, flags)
	// SIGTERM or SIGHUP ends the entry through the deferred restores above, never with the terminal raw.
	interrupted := make(chan os.Signal, 1)
	signal.Notify(interrupted, syscall.SIGTERM, syscall.SIGHUP)
	defer signal.Stop(interrupted)
	if _, err := fmt.Fprint(stdout, prompt); err != nil {
		return "", failf(exitSystem, "cannot display the passphrase prompt")
	}
	var entered []byte
	one := make([]byte, 1)
	for {
		n, readErr := stdin.Read(one)
		if readErr != nil && !errors.Is(readErr, unix.EAGAIN) && !errors.Is(readErr, unix.EWOULDBLOCK) {
			return "", archivePassphraseFailure(command, "passphrase entry cancelled")
		}
		select {
		case <-interrupted:
			fmt.Fprint(stdout, "\r\n")
			return "", archivePassphraseFailure(command, "passphrase entry interrupted")
		default:
		}
		if time.Now().After(deadline) {
			fmt.Fprint(stdout, "\r\n")
			return "", archivePassphraseFailure(command, "passphrase entry timed out")
		}
		if readErr != nil || n == 0 {
			time.Sleep(5 * time.Millisecond)
			continue
		}
		switch one[0] {
		case '\r', '\n':
			fmt.Fprint(stdout, "\r\n")
			return string(entered), nil
		case 0x03, 0x04:
			fmt.Fprint(stdout, "\r\n")
			return "", archivePassphraseFailure(command, "passphrase entry cancelled")
		case 0x7f, 0x08: // erase one character, as the terminal's line discipline does for age
			if len(entered) > 0 {
				_, size := utf8.DecodeLastRune(entered)
				entered = entered[:len(entered)-size]
			}
		case 0x15: // Ctrl-U: erase the line
			entered = entered[:0]
		case 0x17: // Ctrl-W: erase trailing blanks, then the word before them
			entered = bytes.TrimRight(entered, " \t")
			entered = entered[:bytes.LastIndexAny(entered, " \t")+1]
		default:
			entered = append(entered, one[0])
		}
	}
}

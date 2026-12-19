package main

import (
	"github.com/rcverse/envctl/internal/render"

	"bufio"
	"fmt"
	"io"
	"os"
	"strings"
	"time"
)

func cmdRemove(s *Store, args []string, stdout io.Writer, state renderState, noInteraction bool, timeout time.Duration) error {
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
			return failf(exitUsage, "removing %s requires --yes with --no-interaction\n  envctl remove %s --yes", name, name)
		}
		if err := confirmRemoval(os.Stdin, stdout, state, name, timeout); err != nil {
			return err
		}
	}
	if err := s.remove(name); err != nil {
		return err
	}
	writeReceipt(stdout, state, "remove", "Credential removed", name, "removed", "Removed "+name+" from the Keychain and credential list.")
	return nil
}

func confirmRemoval(stdin io.Reader, stdout io.Writer, state renderState, name string, timeout time.Duration) error {
	if state.enabled {
		r := render.New(stdout, state.colour)
		r.Header("remove", "Remove a credential")
		r.Section("↻", "Confirmation")
	}
	if _, err := fmt.Fprintf(stdout, "Remove %s from the Keychain and index? [y/N] ", name); err != nil {
		return failf(exitSystem, "cannot display removal confirmation for %s", name)
	}
	answer := make(chan string, 1)
	go func() {
		line, _ := bufio.NewReader(stdin).ReadString('\n')
		answer <- strings.ToLower(strings.TrimSpace(line))
	}()
	timer := time.NewTimer(timeout)
	defer timer.Stop()
	select {
	case <-timer.C:
		return failf(exitUsage, "removal timed out for %s; nothing was removed", name)
	case decision := <-answer:
		if decision == "y" || decision == "yes" {
			return nil
		}
		return failf(exitUsage, "removal cancelled for %s; nothing was removed", name)
	}
}

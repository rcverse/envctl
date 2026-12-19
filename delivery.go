package main

import (
	"github.com/rcverse/envctl/internal/render"

	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"os/exec"
	"slices"
	"strings"
	"syscall"
)

type deliveryValue struct {
	name  string
	value string
}

type deliveryWarning struct {
	name        string
	plain       string
	explanation string
}

func deliverySelection(command string, args []string) ([]string, error) {
	if len(args) == 0 {
		return nil, nil
	}
	if len(args) != 2 || args[0] != "--only" {
		return nil, failf(exitUsage, "use --only with a comma-separated list of credential names\n  envctl %s --help", command)
	}
	names := strings.Split(args[1], ",")
	for _, name := range names {
		if ValidateName(name) != nil {
			return nil, failf(exitUsage, "--only requires valid credential names separated by commas\n  envctl %s --help", command)
		}
	}
	slices.Sort(names)
	return slices.Compact(names), nil
}

func (s *Store) deliveryValues(only []string, allowHidden bool) ([]deliveryValue, []deliveryWarning, error) {
	index, err := s.readIndex()
	if err != nil {
		return nil, nil, err
	}
	// An empty snapshot needs no Keychain read. Otherwise hold the shared
	// lock across the policy lookup and every value read.
	if len(index) != 0 {
		lock, err := s.lockIndex(syscall.LOCK_SH)
		if err != nil {
			return nil, nil, err
		}
		defer lock.Close()
		index, err = s.readIndex()
		if err != nil {
			return nil, nil, err
		}
	}
	names := only
	if names == nil {
		names = slices.Sorted(maps.Keys(index))
	}
	var values []deliveryValue
	var warnings []deliveryWarning
	for _, name := range names {
		policy, found := index[name]
		if !found {
			warnings = append(warnings, deliveryWarning{name, "is not in the names index", "It is missing from the credential list."})
			continue
		}
		if policy == policyHidden && (only == nil || !allowHidden) {
			if only != nil {
				warnings = append(warnings, deliveryWarning{name, "is hidden", "It is hidden from shell export."})
			}
			continue
		}
		value, err := s.get(name)
		if errors.Is(err, errNotFound) {
			warnings = append(warnings, deliveryWarning{name, "is indexed but missing from the Keychain", "It is listed but missing from the Keychain."})
			continue
		}
		if err != nil {
			return nil, nil, err
		}
		values = append(values, deliveryValue{name, value})
	}
	return values, warnings, nil
}

func writeDeliveryWarnings(stderr io.Writer, state renderState, command, title string, warnings []deliveryWarning) {
	if len(warnings) == 0 {
		return
	}
	if state.enabled {
		r := render.New(stderr, state.colour)
		r.Header(command, title)
		for _, warning := range warnings {
			r.Message(render.Warn, "Skipped "+warning.name+". "+warning.explanation, "")
		}
		return
	}
	for _, warning := range warnings {
		fmt.Fprintf(stderr, "envctl: warning: %s %s; skipping\n", warning.name, warning.plain)
	}
}

func cmdExportRender(s *Store, args []string, stdout, stderr io.Writer, state renderState) error {
	only, err := deliverySelection("export", args)
	if err != nil {
		return err
	}
	values, warnings, err := s.deliveryValues(only, false)
	if err != nil {
		return err
	}
	writeDeliveryWarnings(stderr, state, "export", "Export warnings", warnings)
	for _, credential := range values {
		fmt.Fprintf(stdout, "export %s=%s\n", credential.name, shellQuote(credential.value))
	}
	return nil
}

type childExitCode int

func (code childExitCode) Error() string {
	return fmt.Sprintf("child exited with status %d", code)
}

func cmdRun(s *Store, args []string, stdout, stderr io.Writer, state renderState) error {
	separator := slices.Index(args, "--")
	if separator < 0 || separator+1 == len(args) || args[separator+1] == "" {
		return failf(exitUsage, "run requires a command after --\n  envctl run -- ./my-command")
	}
	only, err := deliverySelection("run", args[:separator])
	if err != nil {
		return err
	}
	values, warnings, err := s.deliveryValues(only, true)
	if err != nil {
		return err
	}
	writeDeliveryWarnings(stderr, state, "run", "Run warnings", warnings)
	command := exec.Command(args[separator+1], args[separator+2:]...)
	command.Env = os.Environ()
	for _, credential := range values {
		command.Env = append(command.Env, credential.name+"="+credential.value)
	}
	command.Stdin, command.Stdout, command.Stderr = os.Stdin, stdout, stderr
	if err := command.Run(); err != nil {
		var childErr *exec.ExitError
		if errors.As(err, &childErr) {
			if status, ok := childErr.Sys().(syscall.WaitStatus); ok && status.Signaled() {
				return childExitCode(128 + int(status.Signal()))
			}
			return childExitCode(childErr.ExitCode())
		}
		return failf(exitSystem, "cannot start the child command; check the executable path")
	}
	return nil
}

func deliverySetting(policy deliveryPolicy) string {
	if policy == policyHidden {
		return "hidden from shell export"
	}
	return "included in shell export"
}

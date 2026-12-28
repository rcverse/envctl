package cli

import (
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"os/exec"
	"slices"
	"strings"
	"syscall"

	"github.com/rcverse/envctl/internal/entry"
	"github.com/rcverse/envctl/internal/exit"
	"github.com/rcverse/envctl/internal/render"
	"github.com/rcverse/envctl/internal/store"
)

type deliveryValue struct {
	name  string
	value string
}

type deliveryWarning struct {
	name        string
	plain       string
	explanation string
	next        string // what the user can do about it
}

func deliverySelection(command string, args []string) ([]string, error) {
	if len(args) == 0 {
		return nil, nil
	}
	if len(args) != 2 || args[0] != "--only" {
		return nil, exit.New(exitUsage, "use --only with a comma-separated list of credential names\n  envctl %s --help", command)
	}
	names := strings.Split(args[1], ",")
	for _, name := range names {
		if store.ValidateName(name) != nil {
			return nil, exit.New(exitUsage, "--only requires valid credential names separated by commas\n  envctl %s --help", command)
		}
	}
	slices.Sort(names)
	return slices.Compact(names), nil
}

func deliveryValues(s *store.Store, only []string, allowHidden bool) ([]deliveryValue, []deliveryWarning, error) {
	index, err := s.ReadIndex()
	if err != nil {
		return nil, nil, err
	}
	// An empty snapshot needs no Keychain read. Otherwise hold the shared
	// lock across the policy lookup and every value read.
	if len(index) != 0 {
		lock, err := s.LockIndex(syscall.LOCK_SH)
		if err != nil {
			return nil, nil, err
		}
		defer lock.Close()
		index, err = s.ReadIndex()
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
			warnings = append(warnings, deliveryWarning{name, "is not in the names index", "envctl has no key with that name.", "To save it: envctl set " + name})
			continue
		}
		if policy == store.Hidden && (only == nil || !allowHidden) {
			if only != nil {
				warnings = append(warnings, deliveryWarning{name, "is hidden", "It is ◇ Command, and this command gives only ◆ Shell keys.", "To give it to a program: envctl run --only " + name + " -- COMMAND"})
			}
			continue
		}
		value, err := s.GetLocked(name)
		if errors.Is(err, store.ErrNotFound) {
			warnings = append(warnings, deliveryWarning{name, "is indexed but missing from the Keychain", "Its key is missing from your Keychain.", "To type the key again: envctl set " + name})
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
		page := state.errorPage(stderr)
		page.Title(command, title)
		for _, warning := range warnings {
			page.Message(render.Warn, "envctl left out "+warning.name+". "+warning.explanation, warning.next)
		}
		return
	}
	for _, warning := range warnings {
		fmt.Fprintf(stderr, "envctl: warning: %s %s; skipping\n", warning.name, warning.plain)
	}
}

func cmdExportRender(s *store.Store, args []string, stdout, stderr io.Writer, state renderState) error {
	only, err := deliverySelection("export", args)
	if err != nil {
		return err
	}
	values, warnings, err := deliveryValues(s, only, false)
	if err != nil {
		return err
	}
	writeDeliveryWarnings(stderr, state, "export", "Load your Shell keys", warnings)
	if state.enabled && len(values) > 0 {
		state.errorPage(stderr).Gap() // the lines for the shell come next
	}
	for _, credential := range values {
		fmt.Fprintf(stdout, "export %s=%s\n", credential.name, entry.ShellQuote(credential.value))
	}
	return nil
}

// writeMasked says which keys the program printed, because its output is no longer what it wrote.
func writeMasked(stderr io.Writer, state renderState, names []string) {
	if len(names) == 0 {
		return
	}
	list := strings.Join(names, ", ")
	if state.enabled {
		page := state.errorPage(stderr)
		page.Title("run", "Run a program with your keys")
		page.Message(render.Warn, "The program printed "+list+". In the output you see the name in place of the key. Other places the program writes to may have the key itself.")
		return
	}
	fmt.Fprintf(stderr, "envctl: note: masked %s in the program's output\n", list)
}

// writeLost says that output is missing. The program has gone, and may not have known.
func writeLost(stderr io.Writer, state renderState, why string) {
	if state.enabled {
		page := state.errorPage(stderr)
		page.Title("run", "Run a program with your keys")
		page.Message(render.Fail, "envctl could not write some of the program's output, so what you have is not complete.", "The reason: "+why)
		return
	}
	fmt.Fprintf(stderr, "envctl: the program's output could not be written: %s\n", why)
}

type childExitCode int

func (code childExitCode) Error() string {
	return fmt.Sprintf("child exited with status %d", code)
}

// runKey is a saved key and the variable that the program finds it in.
type runKey struct {
	variable string
	name     string
}

// runSelection reads --only NAME or VARIABLE=NAME, and the names it needs from the store. A nil list means
// every Shell key.
func runSelection(args []string) (keys []runKey, names []string, err error) {
	if len(args) != 2 || args[0] != "--only" || !strings.Contains(args[1], "=") {
		names, err = deliverySelection("run", args)
		return nil, names, err
	}
	for _, choice := range strings.Split(args[1], ",") {
		variable, name, renamed := strings.Cut(choice, "=")
		if !renamed {
			name = variable
		}
		if store.ValidateName(variable) != nil || store.ValidateName(name) != nil {
			return nil, nil, exit.New(exitUsage, "--only requires valid credential names separated by commas\n  envctl %s --help", "run")
		}
		key := runKey{variable, name}
		if slices.Contains(keys, key) {
			continue
		}
		if slices.ContainsFunc(keys, func(k runKey) bool { return k.variable == variable }) {
			return nil, nil, exit.New(exitUsage, "--only names two keys for one variable, %s\n  envctl run --help", variable)
		}
		keys, names = append(keys, key), append(names, name)
	}
	slices.Sort(names)
	return keys, slices.Compact(names), nil
}

func cmdRun(s *store.Store, args []string, stdout, stderr io.Writer, state renderState) error {
	separator := slices.Index(args, "--")
	if separator < 0 || separator+1 == len(args) || args[separator+1] == "" {
		return exit.New(exitUsage, "run requires a command after --\n  envctl run -- ./my-command")
	}
	options := slices.Clone(args[:separator])
	raw := slices.Index(options, "--raw-output")
	if raw >= 0 {
		options = slices.Delete(options, raw, raw+1)
	}
	keys, only, err := runSelection(options)
	if err != nil {
		return err
	}
	values, warnings, err := deliveryValues(s, only, true)
	if err != nil {
		return err
	}
	writeDeliveryWarnings(stderr, state, "run", "Run a program with your keys", warnings)
	if _, err := exec.LookPath(args[separator+1]); err == nil && state.enabled {
		state.errorPage(stderr).Gap() // the program's own output comes next
	}
	command := exec.Command(args[separator+1], args[separator+2:]...)
	command.Env = os.Environ()
	for _, credential := range values {
		if keys == nil {
			command.Env = append(command.Env, credential.name+"="+credential.value)
		}
		for _, key := range keys {
			if key.name == credential.name {
				command.Env = append(command.Env, key.variable+"="+credential.value)
			}
		}
	}
	var masks []maskedKey
	if raw < 0 {
		index, err := s.ReadIndex()
		if err != nil {
			return err
		}
		masks = masksFor(values, slices.Sorted(maps.Keys(index)), os.LookupEnv)
	}
	output, err := maskOutput(stdout, stderr, masks)
	if err != nil {
		return err
	}
	command.Stdin, command.Stdout, command.Stderr = os.Stdin, output.stdout, output.stderr
	err = command.Start()
	if err == nil {
		output.started()
		err = command.Wait()
	}
	said := output.finish()
	writeMasked(stderr, state, said.Masked)
	if said.Lost != "" {
		writeLost(stderr, state, said.Lost)
		if err == nil {
			return childExitCode(exitSystem)
		}
	}
	if err != nil {
		var childErr *exec.ExitError
		if errors.As(err, &childErr) {
			if status, ok := childErr.Sys().(syscall.WaitStatus); ok && status.Signaled() {
				return childExitCode(128 + int(status.Signal()))
			}
			return childExitCode(childErr.ExitCode())
		}
		return exit.New(exitSystem, "cannot start the child command; check the executable path")
	}
	return nil
}

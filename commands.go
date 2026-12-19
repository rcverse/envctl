package main

import (
	"github.com/rcverse/envctl/internal/render"

	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"slices"
	"strings"
)

// cmdList implements `envctl list [--json]`, per A5 and Decision 6: sorted
// names only, never values or fragments of them.
func cmdListRender(s *Store, args []string, stdout io.Writer, state renderState) error {
	jsonOut := false
	for _, a := range args {
		switch a {
		case "--json":
			jsonOut = true
		case "-h", "--help":
			if slices.Contains(args, "--json") {
				io.WriteString(stdout, listHelp)
			} else {
				writeHelp(stdout, state, "list", listHelp)
			}
			return nil
		default:
			return failf(exitUsage, "unknown option %q\n  envctl list\n  envctl list --help", a)
		}
	}
	index, err := s.readIndex()
	if err != nil {
		return err
	}
	names := slices.Sorted(maps.Keys(index))
	if jsonOut {
		if names == nil {
			names = []string{}
		}
		hidden := []string{}
		for _, name := range names {
			if index[name] == policyHidden {
				hidden = append(hidden, name)
			}
		}
		data, _ := json.Marshal(struct {
			Names  []string `json:"names"`
			Hidden []string `json:"hidden"`
		}{Names: names, Hidden: hidden})
		stdout.Write(append(data, '\n'))
		return nil
	}
	if state.enabled {
		r := render.New(stdout, state.colour)
		if len(names) == 0 {
			r.Header("list", "No stored credentials")
			r.Message(render.Info, "Add a credential with: envctl set NAME", "")
			return nil
		}
		r.Header("list", render.Counted(len(names), "stored credential", "stored credentials"))
		r.Section("◇", "Credential names")
		hasHidden := false
		for _, n := range names {
			if index[n] == policyHidden {
				hasHidden = true
				n += " (hidden)"
			}
			r.Line("  " + n)
		}
		if hasHidden {
			r.Rule()
			r.Message(render.Info, "Hidden credentials stay out of shell exports.", "")
		}
		return nil
	}
	for _, n := range names {
		fmt.Fprintln(stdout, n)
	}
	return nil
}

// cmdSet implements `envctl set NAME`, per A1–A4 and Decisions 1–4. It
// wires entry to storage: prompt for a validated value, then Store.Set's
// Keychain write, read-back and index update. Every message is
// names-only — the value never reaches this layer's output.
func cmdSet(s *Store, e *Entry, args []string, stdout io.Writer) error {
	return cmdSetRender(s, e, args, stdout, renderState{})
}

func cmdSetRender(s *Store, e *Entry, args []string, stdout io.Writer, state renderState) error {
	if len(args) == 1 && (args[0] == "-h" || args[0] == "--help") {
		io.WriteString(stdout, setHelp)
		return nil
	}
	name, policy, err := entryArgs("set", args)
	if err != nil {
		return err
	}
	rotated, err := enterAndStore(s, e, name, policy)
	if err != nil {
		return err
	}
	writeReceipt(stdout, state, "set", "Credential stored", name, "set", entryReceipt(name, rotated))
	return nil
}

func entryArgs(command string, args []string) (string, deliveryPolicy, error) {
	policy := policyExport
	if len(args) == 2 && args[1] == "--hide" {
		args = args[:1]
		policy = policyHidden
	}
	if len(args) != 1 {
		return "", policy, failf(exitUsage, "%s expects exactly one credential name and optional --hide\n  envctl %s API_TOKEN", command, command)
	}
	name, err := commandName(command, args)
	return name, policy, err
}

func commandName(command string, args []string) (string, error) {
	if len(args) != 1 {
		return "", failf(exitUsage, "%s expects exactly one credential name\n  envctl %s API_TOKEN", command, command)
	}
	name := args[0]
	if strings.HasPrefix(name, "-") {
		return "", failf(exitUsage, "unknown option %q\n  envctl %s API_TOKEN", name, command)
	}
	if err := ValidateName(name); err != nil {
		return "", failf(exitUsage, "%v\n  envctl %s API_TOKEN", err, command)
	}
	return name, nil
}

func cmdPolicy(s *Store, command string, args []string, stdout io.Writer, state renderState) error {
	name, err := commandName(command, args)
	if err != nil {
		return err
	}
	policy, action := policyExport, "unhidden"
	if command == "hide" {
		policy, action = policyHidden, "hidden"
	}
	if err := s.setPolicy(name, policy); err != nil {
		return err
	}
	writeReceipt(stdout, state, command, "Credential delivery setting", name, action, name+" is "+deliverySetting(policy)+".")
	return nil
}

func writeReceipt(stdout io.Writer, state renderState, command, title, name, action, summary string) {
	if !state.enabled {
		fmt.Fprintf(stdout, "%s %s\n", name, action)
		return
	}
	r := render.New(stdout, state.colour)
	r.Header(command, title)
	r.Section("✧", "Result")
	r.Message(render.OK, summary, "")
}

func entryReceipt(name string, rotated bool) string {
	if rotated {
		return "Rotated " + name + "."
	}
	return "Stored " + name + "."
}

// enterAndStore runs the one direct entry and verified storage transaction.
// The first Keychain lookup determines the prompt. The verified write
// determines whether ask reports new entry or rotation.
func enterAndStore(s *Store, e *Entry, name string, policy deliveryPolicy) (bool, error) {
	if policy == policyHidden {
		index, err := s.readIndex()
		if err != nil {
			return false, err
		}
		if _, exists := index[name]; exists {
			return false, failf(exitUsage, "%s already exists; use envctl hide %s", name, name)
		}
	}
	overwrite := false
	if _, err := s.Get(name); err == nil {
		if policy == policyHidden {
			return false, failf(exitUsage, "%s already exists; use envctl hide %s", name, name)
		}
		overwrite = true
	} else if !errors.Is(err, errNotFound) {
		return false, err
	}
	value, err := e.Prompt(name, overwrite)
	if err != nil {
		return false, err
	}
	return s.set(name, value, policy)
}

func cmdPeekRender(s *Store, e *Entry, args []string, stdout io.Writer, state renderState) error {
	if len(args) == 1 && (args[0] == "-h" || args[0] == "--help") {
		io.WriteString(stdout, peekHelp)
		return nil
	}
	if len(args) != 1 {
		return failf(exitUsage, "peek expects exactly one credential name\n  envctl peek API_TOKEN")
	}
	name := args[0]
	if len(name) > 0 && name[0] == '-' {
		return failf(exitUsage, "unknown option %q\n  envctl peek API_TOKEN", name)
	}
	if err := ValidateName(name); err != nil {
		return failf(exitUsage, "%v\n  envctl peek API_TOKEN", err)
	}
	value, err := s.Get(name)
	if errors.Is(err, errNotFound) {
		return failf(exitUsage, "%v", err)
	}
	if err != nil {
		return err
	}
	if err := e.Peek(name, value); err != nil {
		return err
	}
	writeReceipt(stdout, state, "peek", "Credential identified", name, "peeked", "Finished identifying "+name+" in your terminal.")
	return nil
}

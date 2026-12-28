package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"slices"
	"strings"

	"github.com/rcverse/envctl/internal/exit"
	"github.com/rcverse/envctl/internal/render"
	"github.com/rcverse/envctl/internal/store"
)

// cmdList implements `envctl list [--json]`, per A5 and Decision 6: sorted
// names only, never values or fragments of them.
func cmdListRender(s *store.Store, args []string, stdout io.Writer, state renderState) error {
	jsonOut := false
	for _, a := range args {
		switch a {
		case "--json":
			jsonOut = true
		case "-h", "--help":
			if slices.Contains(args, "--json") {
				io.WriteString(stdout, listHelp)
			} else {
				writeHelp(stdout, state, listHelp)
			}
			return nil
		default:
			return exit.New(exitUsage, "unknown option %q\n  envctl list\n  envctl list --help", a)
		}
	}
	index, err := s.ReadIndex()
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
			if index[name] == store.Hidden {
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
		writeKeyList(state.page, names, index)
		return nil
	}
	for _, n := range names {
		fmt.Fprintln(stdout, n)
	}
	return nil
}

func writeKeyList(page render.Page, names []string, index map[string]store.Policy) {
	if len(names) == 0 {
		page.Title("list", "No saved keys")
		page.Message(render.Info, "To save one: envctl set NAME")
		return
	}
	page.Title("list", render.Counted(len(names), "saved key", "saved keys"))
	for _, policy := range []store.Policy{store.Export, store.Hidden} {
		var rows []render.Row
		for _, name := range names {
			if index[name] == policy {
				rows = append(rows, render.Row{Cells: []string{name}})
			}
		}
		if len(rows) > 0 {
			mark, word, _ := strings.Cut(scopeName(policy), " ")
			page.Heading(mark, word, keysFor(policy))
			page.Rows(rows...)
		}
	}
}

// Who gets a key, in one explanation for every screen. The entry window has the same in its script.
const (
	shellGets   = "every program started with envctl run alone gets it, and so does every program and agent in a new terminal, once ~/.zshrc has envctl's loading line"
	commandGets = "envctl gives it only to a program started with " // and the command, in one piece
	shellFor    = "for terminals that load Shell keys"
	commandFor  = "for a program you name it for"
)

// keysFor says beside a list who its keys are for.
func keysFor(policy store.Policy) string {
	if policy == store.Hidden {
		return "for programs started with run --only NAME"
	}
	return shellFor
}

// scopeName is a scope as every screen shows it, its mark beside its word.
func scopeName(policy store.Policy) string {
	if policy == store.Hidden {
		return "◇ Command"
	}
	return "◆ Shell"
}

// cmdSet implements `envctl set NAME`, per A1–A4 and Decisions 1–4. It
// wires entry to storage: prompt for a validated value, then Store.Set's
// Keychain write, read-back and index update. Every message is
// names-only — the value never reaches this layer's output.
func cmdSet(s *store.Store, e *Entry, args []string, stdout io.Writer) error {
	return cmdSetRender(s, e, args, stdout, renderState{})
}

func cmdSetRender(s *store.Store, e *Entry, args []string, stdout io.Writer, state renderState) error {
	if len(args) == 1 && (args[0] == "-h" || args[0] == "--help") {
		io.WriteString(stdout, setHelp)
		return nil
	}
	name, policy, err := entryArgs("set", args)
	if err != nil {
		return err
	}
	rotated, err := enterAndStore(s, e, "set", name, policy, state)
	if err != nil {
		return err
	}
	writeReceipt(stdout, state, "set", saveTitle(rotated), name, "set", entryReceipt(name, rotated))
	return nil
}

func commandName(command string, args []string) (string, error) {
	if len(args) != 1 {
		return "", exit.New(exitUsage, "%s expects exactly one credential name\n  envctl %s API_TOKEN", command, command)
	}
	name := args[0]
	if strings.HasPrefix(name, "-") {
		return "", exit.New(exitUsage, "unknown option %q\n  envctl %s API_TOKEN", name, command)
	}
	if err := store.ValidateName(name); err != nil {
		return "", exit.New(exitUsage, "%v\n  envctl %s API_TOKEN", err, command)
	}
	return name, nil
}

func cmdPolicy(s *store.Store, command string, args []string, stdout io.Writer, state renderState) error {
	name, err := commandName(command, args)
	if err != nil {
		return err
	}
	policy, action := store.Export, "unhidden"
	if command == "hide" {
		policy, action = store.Hidden, "hidden"
	}
	if err := s.SetPolicy(name, policy); err != nil {
		return err
	}
	writeScope(stdout, state, command, name, action, policy)
	return nil
}

func writeScope(stdout io.Writer, state renderState, command, name, action string, policy store.Policy) {
	details := []string{"Every program and agent in a new terminal gets it, once ~/.zshrc has envctl's loading line.", "To start a program with it: envctl run --only " + name + " -- COMMAND"}
	if policy == store.Hidden {
		details[0] = "envctl gives it only to a program started with its name. A program that is already running keeps the keys it has."
	}
	writeReceipt(stdout, state, command, "Change who gets a key", name, action, name+" is "+scopeName(policy)+".", details...)
}

func writeReceipt(stdout io.Writer, state renderState, command, title, name, action, summary string, details ...string) {
	if !state.enabled {
		fmt.Fprintf(stdout, "%s %s\n", name, action)
		return
	}
	state.page.Title(command, title)
	state.page.Message(render.OK, summary, details...)
}

func entryReceipt(name string, rotated bool) string {
	if rotated {
		return "Saved the new value of " + name + "."
	}
	return "Saved " + name + "."
}

func saveTitle(overwrite bool) string {
	if overwrite {
		return "Replace a key's value"
	}
	return "Save a key"
}

// enterAndStore runs the one direct entry and verified storage transaction.
// The first Keychain lookup determines the prompt. The verified write
// determines whether ask reports new entry or rotation.
func enterAndStore(s *store.Store, e *Entry, command, name string, policy store.Policy, state renderState) (bool, error) {
	index, err := s.ReadIndex()
	if err != nil {
		return false, err
	}
	previous, listed := index[name]
	if listed && policy != "" {
		return false, exit.New(exitUsage, "%s already exists; use envctl scope %s %s", name, name, policy.Scope())
	}
	_, err = s.Get(name)
	overwrite := err == nil
	if err != nil && !errors.Is(err, store.ErrNotFound) {
		return false, err
	}
	existing := listed || overwrite
	if existing {
		if policy != "" {
			return false, exit.New(exitUsage, "%s already exists; use envctl scope %s %s", name, name, policy.Scope())
		}
		policy = previous
		if !listed {
			policy = store.Export
		}
	}
	if err := s.CheckWritable(); err != nil {
		return false, err
	}
	title := func() { state.page.Title(command, saveTitle(overwrite)) }
	if e.own != nil {
		e.opened = title
	} else if state.enabled {
		e = e.announcing(state.page, func() {
			title()
			state.page.Message(render.Typing, "envctl opened a new window. Type or paste the key there.")
		})
	}
	value, selected, err := e.Prompt(name, overwrite, policy)
	if err != nil {
		return false, err
	}
	if listed {
		return s.Replace(name, value, previous)
	}
	if existing {
		selected = ""
	} else if policy == "" {
		return s.SaveChosen(name, value, selected)
	}
	return s.SetWithPolicy(name, value, selected)
}

func cmdPeekRender(s *store.Store, e *Entry, args []string, stdout io.Writer, state renderState) error {
	if len(args) == 1 && (args[0] == "-h" || args[0] == "--help") {
		io.WriteString(stdout, peekHelp)
		return nil
	}
	if len(args) != 1 {
		return exit.New(exitUsage, "peek expects exactly one credential name\n  envctl peek API_TOKEN")
	}
	name := args[0]
	if len(name) > 0 && name[0] == '-' {
		return exit.New(exitUsage, "unknown option %q\n  envctl peek API_TOKEN", name)
	}
	if err := store.ValidateName(name); err != nil {
		return exit.New(exitUsage, "%v\n  envctl peek API_TOKEN", err)
	}
	value, err := s.Get(name)
	if errors.Is(err, store.ErrNotFound) {
		return exit.New(exitUsage, "%v", err).Say("Your Keychain has no key named %s.\n  To see the names: envctl list\n  To check your keys: envctl doctor", name)
	}
	if err != nil {
		return err
	}
	if state.enabled {
		e = e.announcing(state.page, func() {
			state.page.Title("peek", "Check a saved key")
			state.page.Message(render.Info, "envctl opened a new window. Look at the key there.")
		})
	}
	if err := e.Peek(name, value); err != nil {
		return err
	}
	writeReceipt(stdout, state, "peek", "Check a saved key", name, "peeked", "You looked at "+name+". The window no longer shows it.")
	return nil
}

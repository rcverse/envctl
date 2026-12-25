package cli

import (
	"io"
	"strings"

	"github.com/rcverse/envctl/internal/exit"
	"github.com/rcverse/envctl/internal/store"
)

func parseScope(scope string) store.Policy {
	switch scope {
	case "shell":
		return store.Export
	case "command":
		return store.Hidden
	default:
		return ""
	}
}

const entryUsage = "%s expects exactly one credential name and optional --scope shell|command or --hide\n  envctl %s API_TOKEN"

func entryArgs(command string, args []string) (string, store.Policy, error) {
	if len(args) == 0 {
		return "", "", exit.New(exitUsage, entryUsage, command, command)
	}
	if strings.HasPrefix(args[0], "-") {
		return "", "", exit.New(exitUsage, "unknown option: "+entryUsage, command, command)
	}
	name, err := commandName(command, args[:1])
	if err != nil {
		return "", "", err
	}
	switch {
	case len(args) == 1:
		return name, "", nil
	case len(args) == 2 && args[1] == "--hide":
		return name, store.Hidden, nil
	case len(args) == 3 && args[1] == "--scope":
		if policy := parseScope(args[2]); policy != "" {
			return name, policy, nil
		}
	}
	return "", "", exit.New(exitUsage, entryUsage, command, command)
}

func scopeArgs(args []string) (string, store.Policy, error) {
	if len(args) != 2 || strings.HasPrefix(args[0], "-") || parseScope(args[1]) == "" {
		return "", "", exit.New(exitUsage, "scope expects exactly one credential name and shell or command\n  envctl scope API_TOKEN shell")
	}
	name, err := commandName("scope", args[:1])
	if err != nil {
		return "", "", err
	}
	return name, parseScope(args[1]), nil
}

func cmdScope(s *store.Store, args []string, stdout io.Writer, state renderState) error {
	name, policy, err := scopeArgs(args)
	if err != nil {
		return err
	}
	index, err := s.ReadIndex()
	if err != nil {
		return err
	}
	if _, ok := index[name]; !ok {
		return exit.New(exitUsage, "%s is not in the names index", name)
	}
	if err := s.SetPolicy(name, policy); err != nil {
		return err
	}
	writeReceipt(stdout, state, "scope", "Delivery scope", name, policy.Scope(), name+" is "+deliverySetting(policy)+".")
	return nil
}

package main

import "io"

func cmdAskRender(s *Store, e *Entry, args []string, stdout io.Writer, state renderState) error {
	if len(args) == 1 && (args[0] == "-h" || args[0] == "--help") {
		io.WriteString(stdout, askHelp)
		return nil
	}
	name, policy, err := entryArgs("ask", args)
	if err != nil {
		return err
	}
	rotated, err := enterAndStore(s, e, name, policy)
	if err != nil {
		return err
	}
	action := "set"
	if rotated {
		action = "rotated"
	}
	writeReceipt(stdout, state, "ask", "Credential stored", name, action, entryReceipt(name, rotated))
	return nil
}

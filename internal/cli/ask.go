package cli

import (
	"io"

	"github.com/rcverse/envctl/internal/store"
)

func cmdAskRender(s *store.Store, e *Entry, args []string, stdout io.Writer, state renderState) error {
	if len(args) == 1 && (args[0] == "-h" || args[0] == "--help") {
		io.WriteString(stdout, askHelp)
		return nil
	}
	name, policy, err := entryArgs("ask", args)
	if err != nil {
		return err
	}
	rotated, err := enterAndStore(s, e, "ask", name, policy, state)
	if err != nil {
		return err
	}
	action := "set"
	if rotated {
		action = "rotated"
	}
	writeReceipt(stdout, state, "ask", saveTitle(rotated), name, action, entryReceipt(name, rotated))
	return nil
}

package cli

import (
	"github.com/rcverse/envctl/internal/store"
	"testing"
)

func TestScopeArgs(t *testing.T) {
	for _, tc := range []struct {
		args []string
		want store.Policy
	}{
		{nil, ""}, {[]string{"--hide"}, store.Hidden}, {[]string{"--scope", "shell"}, store.Export}, {[]string{"--scope", "command"}, store.Hidden},
	} {
		name, policy, err := entryArgs("ask", append([]string{"TOKEN"}, tc.args...))
		if err != nil || name != "TOKEN" || policy != tc.want {
			t.Errorf("entryArgs %v: %q %v", tc.args, policy, err)
		}
	}
	for _, args := range [][]string{
		{"TOKEN", "--scope"}, {"TOKEN", "--scope", "bad"}, {"TOKEN", "--hide", "--hide"},
		{"TOKEN", "--scope", "shell", "--hide"}, {"TOKEN", "--hide", "--scope", "command"},
		{"TOKEN", "--scope", "shell", "--scope", "command"},
	} {
		if _, _, err := entryArgs("set", args); err == nil {
			t.Errorf("accepted %v", args)
		}
	}
	for _, args := range [][]string{nil, {"TOKEN"}, {"TOKEN", "bad"}, {"TOKEN", "command", "shell"}, {"1BAD", "shell"}} {
		if _, _, err := scopeArgs(args); err == nil {
			t.Errorf("accepted %v", args)
		}
	}
}

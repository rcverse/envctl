package cli

import (
	"strings"
	"testing"
)

func TestRunGivesASavedKeyAnotherName(t *testing.T) {
	s, _ := newFakeStore(t)
	for name, value := range map[string]string{"SHOP_API_KEY": "synthetic-shop", "OTHER": "synthetic-other"} {
		if err := s.Set(name, value); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("SHOP_API_KEY", "")
	const script = `[ "$API_KEY" = synthetic-shop ] && [ "$OTHER" = synthetic-other ] && [ -z "$SHOP_API_KEY" ] && echo right`
	for _, only := range []string{"API_KEY=SHOP_API_KEY,OTHER", "OTHER,API_KEY=SHOP_API_KEY,API_KEY=SHOP_API_KEY"} {
		code, stdout, stderr := runStoreCapture(s, "run", "--only", only, "--", "/bin/sh", "-c", script)
		if code != exitOK || stdout != "right\n" || stderr != "" {
			t.Errorf("--only %s: exit %d, stdout %q, stderr %q", only, code, stdout, stderr)
		}
	}
	code, _, stderr := runStoreCapture(s, "run", "--only", "OTHER=SHOP_API_KEY,API_KEY=SHOP_API_KEY", "--", "/bin/sh", "-c", `[ "$OTHER$API_KEY" = synthetic-shopsynthetic-shop ]`)
	if code != exitOK || stderr != "" {
		t.Errorf("one key under two names: exit %d, stderr %q", code, stderr)
	}
	_, _, stderr = runStoreCapture(s, "run", "--only", "API_KEY=ABSENT", "--", "/usr/bin/true")
	if stderr != "envctl: warning: ABSENT is not in the names index; skipping\n" {
		t.Errorf("a missing key is named %q", stderr)
	}
}

func TestRunRefusesTwoKeysForOneName(t *testing.T) {
	s, _ := newFakeStore(t)
	if err := s.Set("ONE", "synthetic-one"); err != nil {
		t.Fatal(err)
	}
	t.Setenv("FAKE_SECURITY_EXIT_FIND", "1") // a Keychain read would end in another error
	for _, only := range []string{"API_KEY=ONE,API_KEY=TWO", "ONE,ONE=TWO"} {
		code, stdout, stderr := runStoreCapture(s, "run", "--only", only, "--", "/bin/echo", "ran")
		if code != exitUsage || stdout != "" || !strings.Contains(stderr, "two keys for one variable") {
			t.Errorf("--only %s: exit %d, stdout %q, stderr %q", only, code, stdout, stderr)
		}
	}
}

func TestAnotherNameIsForRunAlone(t *testing.T) {
	s, _ := newFakeStore(t)
	if err := s.Set("ONE", "synthetic-one"); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"export", "--only", "API_KEY=ONE"}, {"backup", "--only", "API_KEY=ONE"},
		{"run", "--only", "=ONE", "--", "true"}, {"run", "--only", "API_KEY=", "--", "true"}, {"run", "--only", "A=B=ONE", "--", "true"}, {"run", "--only", "", "--", "true"}} {
		if code, stdout, stderr := runStoreCapture(s, args...); code != exitUsage || stdout != "" || !strings.Contains(stderr, "--only") {
			t.Errorf("%v: exit %d, stdout %q, stderr %q", args, code, stdout, stderr)
		}
	}
}

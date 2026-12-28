package cli

import (
	"strings"
	"testing"
)

func TestAskHelpAndRootHelp(t *testing.T) {
	s, _ := newFakeStore(t)
	code, stdout, stderr := runStoreCapture(s, "ask", "--help")
	if code != exitOK {
		t.Fatalf("ask --help: exit %d, want %d (stderr %q)", code, exitOK, stderr)
	}
	if stderr != "" {
		t.Errorf("ask --help: unexpected stderr %q", stderr)
	}
	for _, want := range []string{
		"Usage:",
		"Examples:",
		"envctl ask API_TOKEN",
		"NAME set",
		"NAME rotated",
		"five minutes",
		"0", "1", "2", "3", "when a person has to do something",
	} {
		if !strings.Contains(stdout, want) {
			t.Errorf("ask help missing %q", want)
		}
	}

	code, stdout, stderr = runStoreCapture(s, "help", "all")
	if code != exitOK || stderr != "" {
		t.Fatalf("root help: exit %d, stderr %q", code, stderr)
	}
	for _, want := range []string{"ask NAME", "envctl ask --help", "3   reserved, for when a person has to do something"} {
		if !strings.Contains(stdout, want) {
			t.Errorf("root help missing %q", want)
		}
	}
}

func TestAskUsageFailuresOpenNoTerminal(t *testing.T) {
	cases := []struct {
		label string
		args  []string
		want  string
	}{
		{"missing name", nil, "expects exactly one"},
		{"extra argument", []string{"API_TOKEN", "extra"}, "expects exactly one"},
		{"invalid name", []string{"1BAD"}, "invalid name"},
		{"unknown option", []string{"--bogus"}, "unknown option"},
	}
	for _, tc := range cases {
		t.Run(tc.label, func(t *testing.T) {
			s, _ := newFakeStore(t)
			l := &syntheticLauncher{}
			var stdout, stderr strings.Builder
			code := runStoreEntry(s, testEntry(l), append([]string{"ask"}, tc.args...), &stdout, &stderr)
			if code != exitUsage {
				t.Errorf("exit %d, want %d", code, exitUsage)
			}
			if stdout.String() != "" {
				t.Errorf("stdout must be empty, got %q", stdout.String())
			}
			if !strings.Contains(stderr.String(), tc.want) || !strings.Contains(stderr.String(), "envctl ask API_TOKEN") {
				t.Errorf("stderr must contain %q and a correct example, got %q", tc.want, stderr.String())
			}
			if l.argv != nil {
				t.Errorf("a terminal opened for invalid arguments: %v", l.argv)
			}
		})
	}
}

func TestAskNewEntryStoresAndPrintsExactCompletion(t *testing.T) {
	s, _ := newFakeStore(t)
	marker := "synthetic-ask-new-marker"
	l := &syntheticLauncher{stdin: marker + "\n\n"}
	var stdout, stderr strings.Builder
	code := runStoreEntry(s, testEntry(l), []string{"ask", "ASK_NEW"}, &stdout, &stderr)
	if code != exitOK {
		t.Fatalf("exit %d, want %d (stderr %q)", code, exitOK, stderr.String())
	}
	if stdout.String() != "ASK_NEW set\n" {
		t.Errorf("stdout = %q, want exactly %q", stdout.String(), "ASK_NEW set\n")
	}
	if stderr.String() != "" {
		t.Errorf("expected empty stderr, got %q", stderr.String())
	}
	got, err := s.Get("ASK_NEW")
	if err != nil {
		t.Fatalf("Get ASK_NEW: %v", err)
	}
	if got != marker {
		t.Fatal("stored value did not byte-match the synthetic entry")
	}
	names, err := s.Names()
	if err != nil {
		t.Fatalf("Names: %v", err)
	}
	if len(names) != 1 || names[0] != "ASK_NEW" {
		t.Errorf("index = %v, want [ASK_NEW]", names)
	}
	if strings.Contains(stdout.String(), marker) || strings.Contains(stderr.String(), marker) {
		t.Error("caller output contains the synthetic value")
	}
	for _, arg := range l.argv {
		if strings.Contains(arg, marker) {
			t.Error("synthetic value reached launcher arguments")
		}
	}
}

func TestAskRotationReplacesAndPrintsExactCompletion(t *testing.T) {
	s, _ := newFakeStore(t)
	if err := s.Set("ASK_ROTATE", "synthetic-ask-old-value"); err != nil {
		t.Fatalf("seed ASK_ROTATE: %v", err)
	}
	marker := "synthetic-ask-rotated-marker"
	l := &syntheticLauncher{stdin: marker + "\n\n"}
	var stdout, stderr strings.Builder
	code := runStoreEntry(s, testEntry(l), []string{"ask", "ASK_ROTATE"}, &stdout, &stderr)
	if code != exitOK {
		t.Fatalf("exit %d, want %d (stderr %q)", code, exitOK, stderr.String())
	}
	if stdout.String() != "ASK_ROTATE rotated\n" {
		t.Errorf("stdout = %q, want exactly %q", stdout.String(), "ASK_ROTATE rotated\n")
	}
	if stderr.String() != "" {
		t.Errorf("expected empty stderr, got %q", stderr.String())
	}
	got, err := s.Get("ASK_ROTATE")
	if err != nil {
		t.Fatalf("Get ASK_ROTATE: %v", err)
	}
	if got != marker {
		t.Fatal("stored value did not byte-match the synthetic replacement")
	}
	names, err := s.Names()
	if err != nil {
		t.Fatalf("Names: %v", err)
	}
	if len(names) != 1 || names[0] != "ASK_ROTATE" {
		t.Errorf("index = %v, want one ASK_ROTATE entry", names)
	}
}

func TestAskFailedRotationPreservesPreviousState(t *testing.T) {
	for _, tc := range []struct {
		label   string
		stdin   string
		wantErr string
	}{
		{"cancellation", "", "cancelled"},
		{"cancellation after a value", "synthetic-first\n\x03", "cancelled"},
	} {
		t.Run(tc.label, func(t *testing.T) {
			s, _ := newFakeStore(t)
			if err := s.Set("ASK_KEEP", "synthetic-ask-previous-value"); err != nil {
				t.Fatalf("seed ASK_KEEP: %v", err)
			}
			l := &syntheticLauncher{stdin: tc.stdin}
			var stdout, stderr strings.Builder
			code := runStoreEntry(s, testEntry(l), []string{"ask", "ASK_KEEP"}, &stdout, &stderr)
			if code != exitUsage {
				t.Errorf("exit %d, want %d", code, exitUsage)
			}
			if stdout.String() != "" {
				t.Errorf("stdout must be empty on failed rotation, got %q", stdout.String())
			}
			if !strings.Contains(stderr.String(), tc.wantErr) || !strings.Contains(stderr.String(), "ASK_KEEP") {
				t.Errorf("stderr must name the credential and failure, got %q", stderr.String())
			}
			got, err := s.Get("ASK_KEEP")
			if err != nil {
				t.Fatalf("Get ASK_KEEP: %v", err)
			}
			if got != "synthetic-ask-previous-value" {
				t.Fatal("failed rotation changed the previous value")
			}
			names, err := s.Names()
			if err != nil {
				t.Fatalf("Names: %v", err)
			}
			if len(names) != 1 || names[0] != "ASK_KEEP" {
				t.Errorf("index = %v, want one ASK_KEEP entry", names)
			}
		})
	}
}

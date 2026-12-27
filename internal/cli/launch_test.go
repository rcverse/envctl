package cli

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
)

// fakeOpen stands in for /usr/bin/open. It records every invocation in
// $FAKE_OPEN_LOG, fails on demand, and otherwise runs the entry script
// (always its last argument) with no input, so the caller's wait resolves
// as a cancellation — the same way a launched window reports back.
const fakeOpen = `#!/bin/bash
set -u
printf '%s\n' "$*" >> "${FAKE_OPEN_LOG:?FAKE_OPEN_LOG not set}"
[[ -n ${FAKE_OPEN_FAIL_ALL:-} ]] && exit 1
case " $* " in
  *Ghostty.app*) [[ -n ${FAKE_OPEN_FAIL_GHOSTTY:-} ]] && exit 1 ;;
esac
exec /bin/zsh "${@: -1}" </dev/null >/dev/null 2>&1
`

// newFakeOpen installs the fake open executable and returns its path and
// the invocation log path.
func newFakeOpen(t *testing.T) (bin, log string) {
	t.Helper()
	dir := t.TempDir()
	bin = filepath.Join(dir, "open")
	log = filepath.Join(dir, "open.log")
	if err := os.WriteFile(bin, []byte(fakeOpen), 0o755); err != nil {
		t.Fatalf("install fake open: %v", err)
	}
	t.Setenv("FAKE_OPEN_LOG", log)
	return bin, log
}

// Ctrl-C in the first window goes to every program there. It must not look like a terminal that is missing.
func TestCtrlCDoesNotReachOpen(t *testing.T) {
	folder := t.TempDir()
	bin, group := filepath.Join(folder, "open"), filepath.Join(folder, "group")
	if err := os.WriteFile(bin, []byte("#!/bin/sh\nps -o pgid= -p $$ > '"+group+"'\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := (&macLauncher{openBin: bin}).Launch("script"); err != nil {
		t.Fatal(err)
	}
	raw, _ := os.ReadFile(group)
	if got, err := strconv.Atoi(strings.TrimSpace(string(raw))); err != nil || got == syscall.Getpgrp() {
		t.Errorf("open runs in envctl's own group: %q", raw)
	}
}

func openLogLines(t *testing.T, log string) []string {
	t.Helper()
	data, err := os.ReadFile(log)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		t.Fatalf("read open log: %v", err)
	}
	return strings.Split(strings.TrimRight(string(data), "\n"), "\n")
}

// promptThroughFakeOpen runs a full Prompt against the real launcher and
// the fake open, returning the error (always a cancellation, since the
// fake window gets no input) and the recorded open invocations.
func promptThroughFakeOpen(t *testing.T, l *macLauncher) (error, []string) {
	t.Helper()
	bin, log := newFakeOpen(t)
	l.openBin = bin
	_, _, err := testEntry(l).Prompt("MY_TOKEN", false, "")
	if err == nil || !strings.Contains(err.Error(), "cancelled") {
		t.Fatalf("Prompt error = %v, want the cancellation the fake window reports", err)
	}
	return err, openLogLines(t, log)
}

func TestLaunchPrefersGhostty(t *testing.T) {
	_, lines := promptThroughFakeOpen(t, &macLauncher{})
	if len(lines) != 1 {
		t.Fatalf("open invocations = %v, want exactly one (Ghostty, no fallback)", lines)
	}
	if !strings.Contains(lines[0], "-n -a Ghostty.app --args -e ") {
		t.Errorf("invocation = %q, want a fresh Ghostty window running the entry script", lines[0])
	}
}

func TestLaunchFallsBackToTerminalApp(t *testing.T) {
	t.Setenv("FAKE_OPEN_FAIL_GHOSTTY", "1")
	_, lines := promptThroughFakeOpen(t, &macLauncher{})
	if len(lines) != 2 {
		t.Fatalf("open invocations = %v, want Ghostty then Terminal.app", lines)
	}
	if !strings.Contains(lines[0], "Ghostty.app") {
		t.Errorf("first invocation = %q, want the Ghostty attempt", lines[0])
	}
	if !strings.Contains(lines[1], "-a Terminal.app ") {
		t.Errorf("second invocation = %q, want the Terminal.app fallback (Decision 2)", lines[1])
	}
}

func TestLaunchTerminalOverrideSkipsGhostty(t *testing.T) {
	// The owner's Terminal.app poke (A10): Ghostty is made unavailable to
	// launcher selection without being uninstalled.
	_, lines := promptThroughFakeOpen(t, &macLauncher{prefer: "terminal"})
	if len(lines) != 1 {
		t.Fatalf("open invocations = %v, want exactly one (Terminal.app only)", lines)
	}
	if !strings.Contains(lines[0], "-a Terminal.app ") {
		t.Errorf("invocation = %q, want Terminal.app", lines[0])
	}
}

func TestLaunchInvalidPreferenceFails(t *testing.T) {
	l := &macLauncher{prefer: "iterm"}
	_, _, err := testEntry(l).Prompt("MY_TOKEN", false, "")
	ce := entryError(t, err, "MY_TOKEN")
	if !strings.Contains(ce.Message, "ENVCTL_TERMINAL") {
		t.Errorf("error must name the offending setting, got %q", ce.Message)
	}
}

func TestLaunchTotalFailureNamesCredential(t *testing.T) {
	t.Setenv("FAKE_OPEN_FAIL_ALL", "1")
	l := &macLauncher{}
	bin, _ := newFakeOpen(t)
	l.openBin = bin
	_, _, err := testEntry(l).Prompt("MY_TOKEN", false, "")
	ce := entryError(t, err, "MY_TOKEN")
	if !strings.Contains(ce.Message, "terminal window") {
		t.Errorf("error must report that no entry terminal opened, got %q", ce.Message)
	}
}

func TestNewEntryReadsTerminalPreference(t *testing.T) {
	t.Setenv("ENVCTL_TERMINAL", "terminal")
	l, ok := NewEntry().launcher.(*macLauncher)
	if !ok {
		t.Fatalf("NewEntry launcher is %T, want *macLauncher", NewEntry().launcher)
	}
	if l.prefer != "terminal" {
		t.Errorf("prefer = %q, want terminal from ENVCTL_TERMINAL", l.prefer)
	}
}

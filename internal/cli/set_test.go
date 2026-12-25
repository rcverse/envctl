package cli

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/rcverse/envctl/internal/store"
)

// --- set (A1–A4, Decisions 1–4, 8) ---

// assertSetStoredNothing proves the failure left both stores untouched:
// no Keychain item and no index entry for name (A3).
func assertSetStoredNothing(t *testing.T, s *store.Store, name string) {
	t.Helper()
	if _, err := s.Get(name); err == nil {
		t.Errorf("%s has a Keychain item, want none (nothing was stored)", name)
	}
	names, err := s.Names()
	if err != nil {
		t.Fatalf("read index: %v", err)
	}
	for _, n := range names {
		if n == name {
			t.Errorf("index contains %s, want no entry (nothing was stored)", name)
		}
	}
}

// unusedSetEntry is a launcher that must never be invoked: argument
// validation must fail before any terminal opens.
var unusedSetEntry = testEntry(&syntheticLauncher{})

func TestSetHelpSucceedsWithCopyableExamples(t *testing.T) {
	s, _ := newFakeStore(t)
	var stdout strings.Builder
	err := cmdSet(s, unusedSetEntry, []string{"--help"}, &stdout)
	if err != nil {
		t.Fatalf("set --help: %v", err)
	}
	out := stdout.String()
	if !strings.Contains(out, "Usage:") || !strings.Contains(out, "Examples:") {
		t.Fatalf("set help missing Usage or Examples, got %q", out)
	}
	for _, example := range []string{"envctl set API_TOKEN", "envctl set DATABASE_URL"} {
		if !strings.Contains(out, example) {
			t.Errorf("set help missing example %q", example)
		}
	}
}

func TestSetMissingNameFailsWithExample(t *testing.T) {
	s, _ := newFakeStore(t)
	l := &syntheticLauncher{}
	err := cmdSet(s, testEntry(l), nil, &strings.Builder{})
	ce := entryError(t, err, "set")
	if !strings.Contains(ce.Message, "envctl set API_TOKEN") {
		t.Errorf("error missing a correct example, got %q", ce.Message)
	}
	if l.argv != nil {
		t.Errorf("no terminal may open on a usage failure, launcher argv = %v", l.argv)
	}
}

func TestSetExtraArgsFailWithExample(t *testing.T) {
	s, _ := newFakeStore(t)
	l := &syntheticLauncher{}
	err := cmdSet(s, testEntry(l), []string{"API_TOKEN", "extra"}, &strings.Builder{})
	ce := entryError(t, err, "set")
	if !strings.Contains(ce.Message, "envctl set API_TOKEN") {
		t.Errorf("error missing a correct example, got %q", ce.Message)
	}
	if l.argv != nil {
		t.Errorf("no terminal may open on a usage failure, launcher argv = %v", l.argv)
	}
}

func TestSetInvalidNameFailsImmediately(t *testing.T) {
	s, _ := newFakeStore(t)
	l := &syntheticLauncher{}
	var stdout strings.Builder
	err := cmdSet(s, testEntry(l), []string{"1BAD"}, &stdout)
	ce := entryError(t, err, "set")
	if !strings.Contains(ce.Message, "invalid name") {
		t.Errorf("error must report the invalid name, got %q", ce.Message)
	}
	if !strings.Contains(ce.Message, "envctl set API_TOKEN") {
		t.Errorf("error missing a correct example, got %q", ce.Message)
	}
	if stdout.String() != "" {
		t.Errorf("expected empty stdout on usage failure, got %q", stdout.String())
	}
	if l.argv != nil {
		t.Errorf("no terminal may open for an invalid name, launcher argv = %v", l.argv)
	}
	assertSetStoredNothing(t, s, "1BAD")
}

// runSetCapture executes `envctl set ...` against an explicit store and
// a synthetic entry, the same seams production reaches through run:
// runStore supplies store.New and NewEntry; tests supply both explicitly.
func runSetCapture(s *store.Store, e *Entry, args ...string) (code int, stdout, stderr string) {
	var outBuf, errBuf strings.Builder
	code = runStoreEntry(s, e, args, &outBuf, &errBuf)
	return code, outBuf.String(), errBuf.String()
}

func TestSetNewCompletionStoresValueAndPrintsNameOnly(t *testing.T) {
	s, _ := newFakeStore(t)
	value := "synthetic-new-value-1"
	l := &syntheticLauncher{stdin: value + "\n" + value + "\n"}
	code, stdout, stderr := runSetCapture(s, testEntry(l), "set", "MY_TOKEN")
	if code != exitOK {
		t.Fatalf("exit code = %d, want %d (stderr %q)", code, exitOK, stderr)
	}
	if want := "MY_TOKEN set\n"; stdout != want {
		t.Errorf("stdout = %q, want exactly the names-only result %q", stdout, want)
	}
	if stderr != "" {
		t.Errorf("expected empty stderr, got %q", stderr)
	}
	got, err := s.Get("MY_TOKEN")
	if err != nil {
		t.Fatalf("Get MY_TOKEN: %v", err)
	}
	if got != value {
		t.Errorf("stored value = %q, want the entered synthetic value byte-identically", got)
	}
	names, err := s.Names()
	if err != nil {
		t.Fatalf("read index: %v", err)
	}
	if len(names) != 1 || names[0] != "MY_TOKEN" {
		t.Errorf("index = %v, want [MY_TOKEN]", names)
	}
}

func TestSetOverwriteReplacesValueWithoutDuplicating(t *testing.T) {
	s, _ := newFakeStore(t)
	if err := s.Set("MY_TOKEN", "synthetic-old-value"); err != nil {
		t.Fatalf("seed MY_TOKEN: %v", err)
	}
	value := "synthetic-new-value-2"
	l := &syntheticLauncher{stdin: value + "\n" + value + "\n"}
	code, stdout, stderr := runSetCapture(s, testEntry(l), "set", "MY_TOKEN")
	if code != exitOK {
		t.Fatalf("exit code = %d, want %d (stderr %q)", code, exitOK, stderr)
	}
	if want := "MY_TOKEN set\n"; stdout != want {
		t.Errorf("stdout = %q, want exactly the names-only result %q", stdout, want)
	}
	got, err := s.Get("MY_TOKEN")
	if err != nil {
		t.Fatalf("Get MY_TOKEN: %v", err)
	}
	if got != value {
		t.Errorf("stored value = %q, want the replacement value", got)
	}
	names, err := s.Names()
	if err != nil {
		t.Fatalf("read index: %v", err)
	}
	if len(names) != 1 || names[0] != "MY_TOKEN" {
		t.Errorf("index = %v, want a single MY_TOKEN entry (A4)", names)
	}
}

func TestSetCallerOutputNeverContainsValue(t *testing.T) {
	s, _ := newFakeStore(t)
	marker := "synthetic-marker-set-4d5e6f"
	l := &syntheticLauncher{stdin: marker + "\n" + marker + "\n"}
	code, stdout, stderr := runSetCapture(s, testEntry(l), "set", "LEAK_CHECK")
	if code != exitOK {
		t.Fatalf("exit code = %d, want %d (stderr %q)", code, exitOK, stderr)
	}
	if strings.Contains(stdout, marker) || strings.Contains(stderr, marker) {
		t.Errorf("caller output contains the value (A2): stdout %q stderr %q", stdout, stderr)
	}
	for _, arg := range l.argv {
		if strings.Contains(arg, marker) {
			t.Errorf("value reached launcher arguments (Decision 3): %q", arg)
		}
	}
}

func TestSetPromptIdentifiesNewVersusOverwrite(t *testing.T) {
	s, kcDir := newFakeStore(t)
	// Seed MY_TOKEN directly in the fake Keychain so cmdSet sees an
	// existing item without touching the index.
	item := filepath.Join(kcDir, "envctl-test", "MY_TOKEN")
	if err := os.MkdirAll(filepath.Dir(item), 0o755); err != nil {
		t.Fatalf("mkdir fake keychain: %v", err)
	}
	if err := os.WriteFile(item, []byte("synthetic-old-value\n"), 0o600); err != nil {
		t.Fatalf("seed item: %v", err)
	}
	cases := map[string]struct {
		seeded bool
		want   string
	}{
		"new":       {false, "MY_TOKEN   new\n"},
		"overwrite": {true, "replaces the saved value"},
	}
	for label, tc := range cases {
		if !tc.seeded {
			os.Remove(item)
		}
		log := filepath.Join(t.TempDir(), "window.log")
		l := &syntheticLauncher{
			stdin:  "synthetic-set-value-3\nsynthetic-set-value-3\n",
			outLog: log,
		}
		if code, _, stderr := runSetCapture(s, testEntry(l), "set", "MY_TOKEN"); code != exitOK {
			t.Fatalf("%s: exit code = %d (stderr %q)", label, code, stderr)
		}
		transcript := readEntryTranscript(t, log)
		if !strings.Contains(transcript, tc.want) {
			t.Errorf("%s: prompt must identify %q (A2), transcript %q", label, tc.want, transcript)
		}
	}
}

// --- set failure modes: every entry failure exits 1 with nothing stored
// (A3); storage and index failures exit 2 naming the credential (A4,
// Decision 8) ---

// assertSetEntryFailure checks the shared shape of a set failure: the
// exit code, a names-only stderr naming the credential, empty stdout and
// untouched stores.
func assertSetEntryFailure(t *testing.T, s *store.Store, code int, stdout, stderr, name string, wantCode int) {
	t.Helper()
	if code != wantCode {
		t.Errorf("exit code = %d, want %d (stderr %q)", code, wantCode, stderr)
	}
	if stdout != "" {
		t.Errorf("expected empty stdout on failure, got %q", stdout)
	}
	if !strings.Contains(stderr, name) {
		t.Errorf("stderr must name the credential, got %q", stderr)
	}
}

func TestSetMismatchStoresNothing(t *testing.T) {
	s, _ := newFakeStore(t)
	l := &syntheticLauncher{stdin: "first-marker-value\nsecond-marker-value\n"}
	code, stdout, stderr := runSetCapture(s, testEntry(l), "set", "MY_TOKEN")
	assertSetEntryFailure(t, s, code, stdout, stderr, "MY_TOKEN", exitUsage)
	if !strings.Contains(stderr, "did not match") {
		t.Errorf("stderr must report the mismatch, got %q", stderr)
	}
	for _, marker := range []string{"first-marker-value", "second-marker-value"} {
		if strings.Contains(stderr, marker) {
			t.Errorf("stderr must never contain an entered value, got %q", stderr)
		}
	}
	assertSetStoredNothing(t, s, "MY_TOKEN")
}

func TestSetInvalidValueStoresNothing(t *testing.T) {
	s, _ := newFakeStore(t)
	// Two matching empty entries: a value must be non-empty (A3).
	l := &syntheticLauncher{stdin: "\n\n"}
	code, stdout, stderr := runSetCapture(s, testEntry(l), "set", "MY_TOKEN")
	assertSetEntryFailure(t, s, code, stdout, stderr, "MY_TOKEN", exitUsage)
	if !strings.Contains(stderr, "value") {
		t.Errorf("stderr must report the invalid value, got %q", stderr)
	}
	assertSetStoredNothing(t, s, "MY_TOKEN")
}

func TestSetCancellationStoresNothing(t *testing.T) {
	s, _ := newFakeStore(t)
	l := &syntheticLauncher{stdin: ""}
	code, stdout, stderr := runSetCapture(s, testEntry(l), "set", "MY_TOKEN")
	assertSetEntryFailure(t, s, code, stdout, stderr, "MY_TOKEN", exitUsage)
	if !strings.Contains(stderr, "cancelled") {
		t.Errorf("stderr must report the cancellation, got %q", stderr)
	}
	assertSetStoredNothing(t, s, "MY_TOKEN")
}

func TestSetTimeoutStoresNothing(t *testing.T) {
	s, _ := newFakeStore(t)
	// The window never completes; a short timeout stands in for the
	// five-minute limit (Decision 2).
	l := &syntheticLauncher{silent: true}
	e := &Entry{launcher: l, timeout: 150 * time.Millisecond, poll: 10 * time.Millisecond}
	start := time.Now()
	code, stdout, stderr := runSetCapture(s, e, "set", "MY_TOKEN")
	assertSetEntryFailure(t, s, code, stdout, stderr, "MY_TOKEN", exitUsage)
	if !strings.Contains(stderr, "timed out") {
		t.Errorf("stderr must report the timeout, got %q", stderr)
	}
	if elapsed := time.Since(start); elapsed > 5*time.Second {
		t.Errorf("set returned after %v, want shortly after the timeout", elapsed)
	}
	assertSetStoredNothing(t, s, "MY_TOKEN")
}

func TestSetLaunchFailureStoresNothing(t *testing.T) {
	s, _ := newFakeStore(t)
	l := &syntheticLauncher{fail: errors.New("synthetic launch failure")}
	code, stdout, stderr := runSetCapture(s, testEntry(l), "set", "MY_TOKEN")
	assertSetEntryFailure(t, s, code, stdout, stderr, "MY_TOKEN", exitUsage)
	if !strings.Contains(stderr, "terminal window") {
		t.Errorf("stderr must report that the entry terminal did not open, got %q", stderr)
	}
	assertSetStoredNothing(t, s, "MY_TOKEN")
}

func TestSetReadBackFailureExits2(t *testing.T) {
	s, _ := newFakeStore(t)
	// The fake security mangles every written value, so Store's mandatory
	// read-back comparison fails: the write must not be trusted (A4).
	t.Setenv("FAKE_SECURITY_MANGLE_ADD", "1")
	value := "synthetic-mangled-value"
	l := &syntheticLauncher{stdin: value + "\n" + value + "\n"}
	code, stdout, stderr := runSetCapture(s, testEntry(l), "set", "MY_TOKEN")
	assertSetEntryFailure(t, s, code, stdout, stderr, "MY_TOKEN", exitSystem)
	if !strings.Contains(stderr, "read-back") {
		t.Errorf("stderr must report the failed read-back, got %q", stderr)
	}
	if strings.Contains(stderr, value) {
		t.Errorf("stderr must never contain the value, got %q", stderr)
	}
	// The untrusted write must not reach the index.
	names, err := s.Names()
	if err != nil {
		t.Fatalf("read index: %v", err)
	}
	for _, n := range names {
		if n == "MY_TOKEN" {
			t.Error("index contains MY_TOKEN, want no entry: an unverified write is never indexed")
		}
	}
}

func TestSetIndexFailureRemovesNewKeychainItem(t *testing.T) {
	s, _ := newFakeStore(t)
	blockIndex(t, s)
	value := "synthetic-new-value-5"
	l := &syntheticLauncher{stdin: value + "\n" + value + "\n"}
	code, stdout, stderr := runSetCapture(s, testEntry(l), "set", "MY_TOKEN")
	assertSetEntryFailure(t, s, code, stdout, stderr, "MY_TOKEN", exitSystem)
	if !strings.Contains(stderr, "index update failed") {
		t.Errorf("stderr must report the index failure, got %q", stderr)
	}
	if !strings.Contains(stderr, "removed") {
		t.Errorf("stderr must report that the new Keychain item was removed, got %q", stderr)
	}
	// The index is unreadable by construction, so assert the Keychain
	// half directly: the new item must be gone.
	if _, err := s.Get("MY_TOKEN"); err == nil {
		t.Error("MY_TOKEN has a Keychain item, want none: the new item must be removed on index failure")
	}
}

func TestSetIndexFailureRestoresPreviousValue(t *testing.T) {
	s, kcDir := newFakeStore(t)
	item := filepath.Join(kcDir, "envctl-test", "MY_TOKEN")
	if err := os.MkdirAll(filepath.Dir(item), 0o755); err != nil {
		t.Fatalf("mkdir fake keychain: %v", err)
	}
	if err := os.WriteFile(item, []byte("synthetic-previous-value\n"), 0o600); err != nil {
		t.Fatalf("seed item: %v", err)
	}
	blockIndex(t, s)
	value := "synthetic-replacement-value"
	l := &syntheticLauncher{stdin: value + "\n" + value + "\n"}
	code, stdout, stderr := runSetCapture(s, testEntry(l), "set", "MY_TOKEN")
	assertSetEntryFailure(t, s, code, stdout, stderr, "MY_TOKEN", exitSystem)
	if !strings.Contains(stderr, "index update failed") || !strings.Contains(stderr, "restored") {
		t.Errorf("stderr must report the index failure and the restore, got %q", stderr)
	}
	got, err := s.Get("MY_TOKEN")
	if err != nil {
		t.Fatalf("Get MY_TOKEN: %v", err)
	}
	if got != "synthetic-previous-value" {
		t.Errorf("Keychain value = %q, want the previous value restored", got)
	}
}

func TestSetIndexFailureWithFailedRestoreReportsDisagreement(t *testing.T) {
	s, _ := newFakeStore(t)
	blockIndex(t, s)
	// The Keychain restore fails too, so the two stores might disagree;
	// envctl must still exit non-zero and never report false success (A4).
	t.Setenv("FAKE_SECURITY_EXIT_DELETE", "1")
	value := "synthetic-new-value-6"
	l := &syntheticLauncher{stdin: value + "\n" + value + "\n"}
	code, stdout, stderr := runSetCapture(s, testEntry(l), "set", "MY_TOKEN")
	assertSetEntryFailure(t, s, code, stdout, stderr, "MY_TOKEN", exitSystem)
	if !strings.Contains(stderr, "might disagree") {
		t.Errorf("stderr must report that the Keychain and the index might disagree, got %q", stderr)
	}
	if strings.Contains(stderr, value) {
		t.Errorf("stderr must never contain the value, got %q", stderr)
	}
}

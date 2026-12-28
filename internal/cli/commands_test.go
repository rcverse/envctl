package cli

import (
	"bytes"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/rcverse/envctl/internal/store"
	"github.com/rcverse/envctl/operator-skill"
)

// runStoreCapture executes envctl against an explicit store, the same seam
// production code reaches through run after store.LoadConfig/store.New.
func runStoreCapture(s *store.Store, args ...string) (code int, stdout, stderr string) {
	var outBuf, errBuf strings.Builder
	code = runStore(s, args, &outBuf, &errBuf)
	return code, outBuf.String(), errBuf.String()
}

func setForListExport(t *testing.T, s *store.Store, name, value string) {
	t.Helper()
	if err := s.Set(name, value); err != nil {
		t.Fatalf("Set %s: %v", name, err)
	}
}

func TestListHelpSucceedsWithCopyableExamples(t *testing.T) {
	s, _ := newFakeStore(t)
	code, stdout, stderr := runStoreCapture(s, "list", "--help")
	if code != exitOK {
		t.Fatalf("exit code = %d, want %d", code, exitOK)
	}
	if stderr != "" {
		t.Fatalf("expected empty stderr, got %q", stderr)
	}
	if !strings.Contains(stdout, "Usage:") || !strings.Contains(stdout, "Examples:") {
		t.Fatalf("list help missing Usage or Examples, got %q", stdout)
	}
	for _, example := range []string{"envctl list", "envctl list --json"} {
		if !strings.Contains(stdout, example) {
			t.Errorf("list help missing example %q", example)
		}
	}
}

func TestListPlainPrintsSortedNamesOnePerLine(t *testing.T) {
	s, _ := newFakeStore(t)
	setForListExport(t, s, "ZEBRA", "zebra-synthetic-value")
	setForListExport(t, s, "ALPHA", "alpha-synthetic-value")
	setForListExport(t, s, "MIKE", "mike-synthetic-value")
	code, stdout, stderr := runStoreCapture(s, "list")
	if code != exitOK {
		t.Fatalf("exit code = %d, want %d (stderr %q)", code, exitOK, stderr)
	}
	if want := "ALPHA\nMIKE\nZEBRA\n"; stdout != want {
		t.Errorf("stdout = %q, want exactly %q", stdout, want)
	}
	if stderr != "" {
		t.Errorf("expected empty stderr, got %q", stderr)
	}
}

func TestListPlainEmptyStatePrintsNothing(t *testing.T) {
	s, _ := newFakeStore(t)
	code, stdout, stderr := runStoreCapture(s, "list")
	if code != exitOK {
		t.Fatalf("exit code = %d, want %d", code, exitOK)
	}
	if stdout != "" {
		t.Errorf("empty state must print nothing, got %q", stdout)
	}
	if stderr != "" {
		t.Errorf("expected empty stderr, got %q", stderr)
	}
}

func TestRenderedList(t *testing.T) {
	t.Setenv("ENVCTL_TUI", "always")
	t.Setenv("NO_COLOR", "1")
	s, _ := newFakeStore(t)
	code, stdout, stderr := runStoreCapture(s, "list")
	if code != exitOK || stderr != "" {
		t.Fatalf("rendered empty list: exit %d, stderr %q", code, stderr)
	}
	for _, want := range []string{"✦ ENVCTL / LIST\n  No saved keys\n  • To save one: envctl set NAME\n"} {
		if !strings.Contains(stdout, want) {
			t.Errorf("rendered empty list missing %q: %q", want, stdout)
		}
	}

	setForListExport(t, s, "ZEBRA", "zebra-synthetic-value")
	setForListExport(t, s, "ALPHA", "alpha-synthetic-value")
	if err := s.SetPolicy("ZEBRA", store.Hidden); err != nil {
		t.Fatal(err)
	}
	code, stdout, stderr = runStoreCapture(s, "list")
	if code != exitOK || stderr != "" {
		t.Fatalf("rendered list: exit %d, stderr %q", code, stderr)
	}
	if stdout != "✦ ENVCTL / LIST\n  2 saved keys\n\n◆ Shell   for every program in a new terminal\n  ALPHA\n\n◇ Command   for programs started with run --only NAME\n  ZEBRA\n" {
		t.Errorf("rendered list = %q", stdout)
	}
	code, stdout, stderr = runStoreCapture(s, "list", "--json")
	if code != exitOK || stdout != "{\"names\":[\"ALPHA\",\"ZEBRA\"],\"hidden\":[\"ZEBRA\"]}\n" || stderr != "" {
		t.Errorf("forced JSON changed: exit %d, stdout %q, stderr %q", code, stdout, stderr)
	}
}

func TestListJSONExactShapeAndSorting(t *testing.T) {
	s, _ := newFakeStore(t)
	setForListExport(t, s, "ZEBRA", "zebra-synthetic-value")
	setForListExport(t, s, "ALPHA", "alpha-synthetic-value")
	code, stdout, stderr := runStoreCapture(s, "list", "--json")
	if code != exitOK {
		t.Fatalf("exit code = %d, want %d (stderr %q)", code, exitOK, stderr)
	}
	if want := "{\"names\":[\"ALPHA\",\"ZEBRA\"],\"hidden\":[]}\n"; stdout != want {
		t.Errorf("stdout = %q, want exactly %q", stdout, want)
	}
	if stderr != "" {
		t.Errorf("expected empty stderr, got %q", stderr)
	}
}

func TestListJSONEmptyState(t *testing.T) {
	s, _ := newFakeStore(t)
	code, stdout, _ := runStoreCapture(s, "list", "--json")
	if code != exitOK {
		t.Fatalf("exit code = %d, want %d", code, exitOK)
	}
	if want := "{\"names\":[],\"hidden\":[]}\n"; stdout != want {
		t.Errorf("stdout = %q, want exactly %q", stdout, want)
	}
}

func TestPolicyCommandsUseIndexOnly(t *testing.T) {
	s, _ := newFakeStore(t)
	if err := os.WriteFile(s.NamesPath(), []byte("ZEBRA\nALPHA\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("FAKE_SECURITY_EXIT_FIND", "1")
	for _, step := range []struct{ command, receipt string }{
		{"hide", "ALPHA hidden\n"}, {"hide", "ALPHA hidden\n"},
		{"unhide", "ALPHA unhidden\n"}, {"unhide", "ALPHA unhidden\n"},
	} {
		code, stdout, stderr := runStoreCapture(s, step.command, "ALPHA")
		if code != exitOK || stdout != step.receipt || stderr != "" {
			t.Errorf("%s: exit %d, stdout %q, stderr %q", step.command, code, stdout, stderr)
		}
	}
	if data, err := os.ReadFile(s.NamesPath()); err != nil || string(data) != "envctl-index v1\nALPHA export\nZEBRA export\n" {
		t.Error("policy write did not migrate legacy index losslessly")
	}
	for _, command := range []string{"hide", "unhide"} {
		if code, out, err := runStoreCapture(s, command, "ABSENT"); code != exitUsage || out != "" || !strings.Contains(err, "ABSENT") {
			t.Errorf("%s missing name: exit %d, stdout %q, stderr %q", command, code, out, err)
		}
	}
}

func TestHiddenEntryPreservesPolicyAndRejectsExisting(t *testing.T) {
	s, _ := newFakeStore(t)
	runEntry := func(command, value string, flags ...string) (int, string, *syntheticLauncher) {
		var stdout, stderr strings.Builder
		l := &syntheticLauncher{stdin: value + "\n\n"}
		args := append([]string{command, "PRIVATE_NAME"}, flags...)
		code := runStoreEntry(s, testEntry(l), args, &stdout, &stderr)
		return code, stdout.String(), l
	}
	if code, out, _ := runEntry("set", "new-synthetic-entry", "--hide"); code != exitOK || out != "PRIVATE_NAME set\n" {
		t.Errorf("hidden set: exit %d, stdout %q", code, out)
	}
	if code, out, launcher := runEntry("ask", "refused-synthetic-entry", "--hide"); code != exitUsage || out != "" || len(launcher.argv) != 0 {
		t.Error("hidden entry for an existing name did not refuse before opening a window")
	}
	if code, out, _ := runEntry("ask", "rotated-synthetic-entry"); code != exitOK || out != "PRIVATE_NAME rotated\n" {
		t.Errorf("rotation: exit %d, stdout %q", code, out)
	}
	if code, out, _ := runStoreCapture(s, "list", "--json"); code != exitOK || out != "{\"names\":[\"PRIVATE_NAME\"],\"hidden\":[\"PRIVATE_NAME\"]}\n" {
		t.Errorf("hidden list: exit %d, stdout %q", code, out)
	}
}

func TestRemoveRequiresApprovalAndReconciles(t *testing.T) {
	s, _ := newFakeStore(t)
	const name = "REMOVE_ME"
	setForListExport(t, s, name, "synthetic-removal-value")
	code, out, err := runStoreCapture(s, "remove", name, "--no-interaction")
	if code != exitUsage || out != "" || !strings.Contains(err, "requires --yes") {
		t.Errorf("unapproved remove: exit %d, stdout %q, stderr %q", code, out, err)
	}
	if _, err := s.Get(name); err != nil {
		t.Error("unapproved removal changed the credential")
	}
	for i := 0; i < 2; i++ {
		code, out, err := runStoreCapture(s, "--no-interaction", "remove", name, "--yes")
		if code != exitOK || out != name+" removed\n" || err != "" {
			t.Errorf("approved remove: exit %d, stdout %q, stderr %q", code, out, err)
		}
	}
	if _, err := s.Get(name); !errors.Is(err, store.ErrNotFound) {
		t.Error("approved removal left the Keychain item")
	}
	if names, err := s.Names(); err != nil || len(names) != 0 {
		t.Error("approved removal left an index entry")
	}
}

func TestRemoveDeleteFailurePreservesIndexAndReceipt(t *testing.T) {
	s, _ := newFakeStore(t)
	const name = "REMOVE_ME"
	setForListExport(t, s, name, "synthetic-removal-value")
	t.Setenv("FAKE_SECURITY_EXIT_DELETE", "1")
	code, out, err := runStoreCapture(s, "remove", name, "--yes")
	if code != exitSystem || out != "" || !strings.Contains(err, "remains indexed") {
		t.Errorf("failed remove: exit %d, stdout %q, stderr %q", code, out, err)
	}
	if names, err := s.Names(); err != nil || len(names) != 1 || names[0] != name {
		t.Error("a Keychain failure changed the index")
	}
}

func TestRemoveIndexFailureReportsKeychainAbsence(t *testing.T) {
	s, _ := newFakeStore(t)
	const name = "REMOVE_ME"
	setForListExport(t, s, name, "synthetic-removal-value")
	blockIndex(t, s)
	t.Setenv("FAKE_SECURITY_BLOCK_INDEX_ON", "delete-generic-password")
	code, out, err := runStoreCapture(s, "remove", name, "--yes")
	if code != exitSystem || out != "" || !strings.Contains(err, "is absent from the Keychain; could not update the names index") {
		t.Errorf("partially applied remove: exit %d, stdout %q, stderr %q", code, out, err)
	}
	if _, err := s.Get(name); !errors.Is(err, store.ErrNotFound) {
		t.Error("the failure claimed Keychain absence while the item remained")
	}
}

func TestRemoveOrphanMigratesLegacyIndex(t *testing.T) {
	s, _ := newFakeStore(t)
	setForListExport(t, s, "ORPHAN", "synthetic-orphan-value")
	if err := os.WriteFile(s.NamesPath(), []byte("LEGACY\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	code, out, err := runStoreCapture(s, "remove", "ORPHAN", "--yes")
	if code != exitOK || out != "ORPHAN removed\n" || err != "" {
		t.Fatalf("orphan removal: exit %d, stdout %q, stderr %q", code, out, err)
	}
	if data, err := os.ReadFile(s.NamesPath()); err != nil || string(data) != "envctl-index v1\nLEGACY export\n" {
		t.Error("orphan removal did not migrate the legacy index")
	}
}

func TestAskReceiptReflectsTheVerifiedWrite(t *testing.T) {
	s, _ := newFakeStore(t)
	const name = "CONCURRENT_ENTRY"
	launcher := &blockingLauncher{ready: make(chan struct{})}
	var stdout, stderr strings.Builder
	done := make(chan int, 1)
	go func() {
		done <- runStoreEntry(s, testEntry(launcher), []string{"ask", name}, &stdout, &stderr)
	}()
	select {
	case <-launcher.ready:
	case <-time.After(3 * time.Second):
		t.Fatal("ask did not reach the entry window")
	}
	defer launcher.stdin.Close()
	if _, err := s.SetWithPolicy(name, "synthetic-concurrent-value", store.Hidden); err != nil {
		t.Fatal(err)
	}
	if _, err := io.WriteString(launcher.stdin, "synthetic-rotated-value\n\n"); err != nil {
		t.Fatal(err)
	}
	launcher.stdin.Close()
	if code := <-done; code != exitOK || stdout.String() != name+" rotated\n" || stderr.Len() != 0 {
		t.Errorf("concurrent ask: exit %d, stdout %q, stderr %q", code, stdout.String(), stderr.String())
	}
}

func TestListNeverContainsValues(t *testing.T) {
	s, _ := newFakeStore(t)
	marker := "unique-list-marker-value"
	setForListExport(t, s, "LEAK_CHECK", marker)
	_, plain, _ := runStoreCapture(s, "list")
	_, jsonOut, _ := runStoreCapture(s, "list", "--json")
	for _, out := range []string{plain, jsonOut} {
		if strings.Contains(out, marker) {
			t.Errorf("list output contains a value fragment: %q", out)
		}
	}
}

func TestListRejectsUnknownFlagWithExample(t *testing.T) {
	s, _ := newFakeStore(t)
	code, stdout, stderr := runStoreCapture(s, "list", "--bogus")
	if code != exitUsage {
		t.Fatalf("exit code = %d, want %d", code, exitUsage)
	}
	if stdout != "" {
		t.Errorf("expected empty stdout on usage failure, got %q", stdout)
	}
	if !strings.Contains(stderr, "envctl list") {
		t.Errorf("stderr missing a correct example, got %q", stderr)
	}
}

func TestPeekCommandSuccessPrintsNamesOnlyResult(t *testing.T) {
	s, _ := newFakeStore(t)
	setForListExport(t, s, "MY_TOKEN", "abcdefghijkl")
	l := &syntheticLauncher{stdin: "\n"}
	var stdout, stderr strings.Builder
	code := runStoreEntry(s, testEntry(l), []string{"peek", "MY_TOKEN"}, &stdout, &stderr)
	if code != exitOK || stdout.String() != "MY_TOKEN peeked\n" || stderr.String() != "" {
		t.Errorf("peek: exit %d, stdout %q, stderr %q; want exit 0 and exactly the names-only result", code, stdout.String(), stderr.String())
	}
	if strings.Contains(stdout.String(), "abcdefghijkl") || strings.Contains(stderr.String(), "abcdefghijkl") {
		t.Error("caller output contains the synthetic value")
	}
}

func TestPeekCommandFailuresAreNamesOnly(t *testing.T) {
	t.Run("short value", func(t *testing.T) {
		s, _ := newFakeStore(t)
		setForListExport(t, s, "SHORT_TOKEN", "abcdefghijk")
		l := &syntheticLauncher{stdin: "\n"}
		var stdout, stderr strings.Builder
		code := runStoreEntry(s, testEntry(l), []string{"peek", "SHORT_TOKEN"}, &stdout, &stderr)
		if code != exitUsage || stdout.String() != "" || stderr.String() != "envctl: SHORT_TOKEN is too short to peek safely\n" {
			t.Errorf("short peek: exit %d, stdout %q, stderr %q", code, stdout.String(), stderr.String())
		}
	})
	t.Run("missing credential", func(t *testing.T) {
		s, _ := newFakeStore(t)
		l := &syntheticLauncher{stdin: "\n"}
		var stdout, stderr strings.Builder
		code := runStoreEntry(s, testEntry(l), []string{"peek", "MISSING"}, &stdout, &stderr)
		if code != exitUsage || stdout.String() != "" || !strings.Contains(stderr.String(), "MISSING") {
			t.Errorf("missing peek: exit %d, stdout %q, stderr %q", code, stdout.String(), stderr.String())
		}
		if len(l.argv) != 0 {
			t.Error("missing credential opened a terminal")
		}
	})
	t.Run("Keychain failure", func(t *testing.T) {
		s, _ := newFakeStore(t)
		setForListExport(t, s, "MY_TOKEN", "abcdefghijkl")
		t.Setenv("FAKE_SECURITY_EXIT_FIND", "1")
		l := &syntheticLauncher{stdin: "\n"}
		var stdout, stderr strings.Builder
		code := runStoreEntry(s, testEntry(l), []string{"peek", "MY_TOKEN"}, &stdout, &stderr)
		if code != exitSystem || stdout.String() != "" || !strings.Contains(stderr.String(), "MY_TOKEN") {
			t.Errorf("Keychain failure: exit %d, stdout %q, stderr %q", code, stdout.String(), stderr.String())
		}
		if strings.Contains(stderr.String(), "abcdefghijkl") || len(l.argv) != 0 {
			t.Error("Keychain failure exposed a value or opened a terminal")
		}
	})
}

func TestPeekCommandRejectsInvalidArgumentsWithoutLaunching(t *testing.T) {
	for _, args := range [][]string{{"peek"}, {"peek", "--json"}, {"peek", "--bogus"}, {"peek", "1BAD"}, {"peek", "A_NAME", "B_NAME"}} {
		s, _ := newFakeStore(t)
		l := &syntheticLauncher{stdin: "\n"}
		var stdout, stderr strings.Builder
		code := runStoreEntry(s, testEntry(l), args, &stdout, &stderr)
		if code != exitUsage || stdout.String() != "" || !strings.Contains(stderr.String(), "envctl peek API_TOKEN") {
			t.Errorf("%v: exit %d, stdout %q, stderr %q", args, code, stdout.String(), stderr.String())
		}
		if len(l.argv) != 0 {
			t.Errorf("%v opened a terminal", args)
		}
	}
}

func TestPeekHelpDescribesHumanOnlyFlow(t *testing.T) {
	s, _ := newFakeStore(t)
	code, stdout, stderr := runStoreCapture(s, "peek", "--help")
	if code != exitOK || stderr != "" {
		t.Fatalf("peek --help: exit %d, stderr %q", code, stderr)
	}
	for _, want := range []string{"Usage:", "Examples:", "new window", "first four", "last four", "too short", "NAME peeked", "envctl peek API_TOKEN"} {
		if !strings.Contains(stdout, want) {
			t.Errorf("peek help missing %q", want)
		}
	}
	for _, forbidden := range []string{"…", "--json"} {
		if strings.Contains(stdout, forbidden) {
			t.Errorf("peek help contains forbidden example or option %q", forbidden)
		}
	}
}

func TestPeekCommandOperatorSkillBoundary(t *testing.T) {
	for _, want := range []string{
		"The agent never asks for or receives an identification fragment.",
		"Hand the user the exact command",
		"envctl peek API_TOKEN",
		"do not ask what it showed",
		"Never request, capture, print, inspect, or transmit credential values or redacted fragments.",
	} {
		if !strings.Contains(operator.Text, want) {
			t.Errorf("operator skill missing the human identification boundary %q", want)
		}
	}
}

func TestRenderedReceipts(t *testing.T) {
	t.Setenv("ENVCTL_TUI", "always")
	t.Setenv("NO_COLOR", "1")
	s, _ := newFakeStore(t)
	for _, tc := range []struct {
		command string
		want    string
		value   string
	}{
		{command: "set", want: "✦ ENVCTL / SET\n  Save a key\n  ✎ envctl opened a new window. Type or paste the key there.\n  ✓ Saved RECEIPT_TOKEN.\n", value: "synthetic-receipt-set"},
		{command: "ask", want: "✦ ENVCTL / ASK\n  Replace a key's value\n  ✎ envctl opened a new window. Type or paste the key there.\n  ✓ Saved the new value of RECEIPT_TOKEN.\n", value: "synthetic-receipt-ask"},
		{command: "peek", want: "✦ ENVCTL / PEEK\n  Check a saved key\n  • envctl opened a new window. Look at the key there.\n  ✓ You looked at RECEIPT_TOKEN. The window no longer shows it.\n"},
	} {
		t.Run(tc.command, func(t *testing.T) {
			var launcher *syntheticLauncher
			if tc.command == "peek" {
				launcher = &syntheticLauncher{stdin: "\n"}
			} else {
				launcher = &syntheticLauncher{stdin: tc.value + "\n\n"}
			}
			code, stdout, stderr := runStoreEntryCapture(s, testEntry(launcher), tc.command, "RECEIPT_TOKEN")
			if code != exitOK || stderr != "" {
				t.Fatalf("%s receipt: exit %d, stderr %q", tc.command, code, stderr)
			}
			if stdout != tc.want {
				t.Errorf("rendered %s =\n%s\nwant\n%s", tc.command, stdout, tc.want)
			}
			if tc.value != "" && strings.Contains(stdout, tc.value) {
				t.Errorf("rendered %s receipt contains the synthetic value", tc.command)
			}
		})
	}
}

// A window that never opened must not be announced, and one that did must be, before the user is done.
func TestTheCallerSaysAWindowOpenedOnlyOnceItHas(t *testing.T) {
	t.Setenv("ENVCTL_TUI", "always")
	t.Setenv("NO_COLOR", "1")
	s, _ := newFakeStore(t)
	for _, tc := range []struct {
		label, want string
		launcher    Launcher
	}{
		{"launch failure", "✦ ENVCTL / ERROR\n  ✗ envctl could not open a window for A_KEY. Synthetic launch failure.\n    To type the key in your own terminal instead: envctl set A_KEY\n", failingLauncher{}},
		{"cancel", "✦ ENVCTL / SET\n  Save a key\n  ✎ envctl opened a new window. Type or paste the key there.\n  • Cancelled. Nothing was saved.\n", &syntheticLauncher{stdin: "\x03"}},
	} {
		var screen bytes.Buffer
		if code := runStoreEntry(s, testEntry(tc.launcher), []string{"set", "A_KEY"}, &screen, &screen); code != exitUsage || screen.String() != tc.want {
			t.Errorf("%s: exit %d, screen\n%s\nwant\n%s", tc.label, code, screen.String(), tc.want)
		}
	}
	var screen bytes.Buffer
	checked := launcherFunc(func(script string) error {
		if screen.Len() > 0 {
			t.Errorf("the page spoke before the window opened: %q", screen.String())
		}
		return errors.New("synthetic launch failure")
	})
	runStoreEntry(s, testEntry(checked), []string{"set", "A_KEY"}, &screen, &screen)
}

type launcherFunc func(string) error

func (launch launcherFunc) Launch(script string) error { return launch(script) }

type failingLauncher struct{}

func (failingLauncher) Launch(string) error { return errors.New("synthetic launch failure") }

// withStdin gives envctl typed text through a pipe, which shows nothing on the screen.
func withStdin(t *testing.T, text string) {
	t.Helper()
	read, write, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := write.WriteString(text); err != nil {
		t.Fatal(err)
	}
	write.Close()
	old := os.Stdin
	os.Stdin = read
	t.Cleanup(func() { os.Stdin = old; read.Close() })
}

func TestRemoveIsOnePage(t *testing.T) {
	t.Setenv("ENVCTL_TUI", "always")
	t.Setenv("NO_COLOR", "1")
	const question = "✦ ENVCTL / REMOVE\n  Remove a key\n  ? Remove A_KEY from your Keychain? Without a backup, envctl cannot bring it\n    back. [y/N] \n"
	for _, tc := range []struct {
		answer, want string
		code         int
	}{
		{"n\n", question + "  • Cancelled. Nothing was removed.\n", exitUsage},
		{"yes\n", question + "  ✓ Removed A_KEY.\n", exitOK},
		{"", question + "  • Cancelled. Nothing was removed.\n", exitUsage},
	} {
		s, _ := newFakeStore(t)
		setForListExport(t, s, "A_KEY", "synthetic-a")
		withStdin(t, tc.answer)
		var screen bytes.Buffer
		if code := runStoreEntry(s, NewEntry(), []string{"remove", "A_KEY"}, &screen, &screen); code != tc.code || screen.String() != tc.want {
			t.Errorf("answer %q: exit %d, screen\n%s\nwant\n%s", tc.answer, code, screen.String(), tc.want)
		}
	}
}

func TestPlainCallerBytes(t *testing.T) {
	t.Setenv("ENVCTL_TUI", "always")
	s, _ := newFakeStore(t)
	for _, tc := range []struct {
		command string
		name    string
		value   string
		want    string
	}{
		{command: "set", name: "PLAIN_SET", value: "synthetic-plain-set", want: "PLAIN_SET set\n"},
		{command: "ask", name: "PLAIN_ASK", value: "synthetic-plain-ask", want: "PLAIN_ASK set\n"},
		{command: "peek", name: "PLAIN_PEEK", value: "synthetic-plain-peek", want: "PLAIN_PEEK peeked\n"},
	} {
		if tc.command == "peek" {
			setForListExport(t, s, tc.name, tc.value)
		}
		stdin := "\n"
		if tc.command != "peek" {
			stdin = tc.value + "\n\n"
		}
		code, stdout, stderr := runStoreEntryCapture(s, testEntry(&syntheticLauncher{stdin: stdin}), tc.command, tc.name, "--no-tui")
		if code != exitOK || stdout != tc.want || stderr != "" {
			t.Errorf("plain %s: exit %d, stdout %q, stderr %q; want %q", tc.command, code, stdout, stderr, tc.want)
		}
	}
	code, stdout, stderr := runStoreCapture(s, "list", "--no-tui")
	if code != exitOK || stdout != "PLAIN_ASK\nPLAIN_PEEK\nPLAIN_SET\n" || stderr != "" {
		t.Errorf("plain list: exit %d, stdout %q, stderr %q", code, stdout, stderr)
	}
	code, stdout, stderr = runStoreCapture(s, "list", "--json", "--no-tui")
	if code != exitOK || stdout != "{\"names\":[\"PLAIN_ASK\",\"PLAIN_PEEK\",\"PLAIN_SET\"],\"hidden\":[\"PLAIN_ASK\",\"PLAIN_SET\"]}\n" || stderr != "" {
		t.Errorf("plain JSON: exit %d, stdout %q, stderr %q", code, stdout, stderr)
	}
	code, stdout, stderr = runStoreCapture(s, "export", "--no-tui")
	const wantExport = "export PLAIN_PEEK='synthetic-plain-peek'\n"
	if code != exitOK || stdout != wantExport || stderr != "" {
		t.Errorf("plain export: exit %d, stdout bytes %d, stderr %q", code, len(stdout), stderr)
	}
}

func runStoreEntryCapture(s *store.Store, e *Entry, args ...string) (code int, stdout, stderr string) {
	var outBuf, errBuf strings.Builder
	code = runStoreEntry(s, e, args, &outBuf, &errBuf)
	return code, outBuf.String(), errBuf.String()
}

// --- export (A6, A7, Decision 7) ---

// nastyExportValues exercises every character class A6 names: spaces,
// dollar signs, both quote characters, exclamation marks and backslashes.
var nastyExportValues = []struct {
	name  string
	value string
}{
	{"RT_SPACE", "sp ace"},
	{"RT_DOLLAR", "a$b"},
	{"RT_QUOTES", `dq"sq'sq`},
	{"RT_BANG", "ba!ng"},
	{"RT_BACKSLASH", `bs\sl`},
	{"RT_MIXED", `mi x$ed"qu'ot!es\ba` + "`ck`"},
}

func TestExportHelpSucceedsWithCopyableExamples(t *testing.T) {
	s, _ := newFakeStore(t)
	code, stdout, stderr := runStoreCapture(s, "export", "--help")
	if code != exitOK {
		t.Fatalf("exit code = %d, want %d", code, exitOK)
	}
	if stderr != "" {
		t.Fatalf("expected empty stderr, got %q", stderr)
	}
	if !strings.Contains(stdout, "Usage:") || !strings.Contains(stdout, "Examples:") {
		t.Fatalf("export help missing Usage or Examples, got %q", stdout)
	}
	for _, example := range []string{"envctl export", `eval "$(envctl export)"`} {
		if !strings.Contains(stdout, example) {
			t.Errorf("export help missing example %q", example)
		}
	}
}

func TestExportRejectsArgumentsWithExample(t *testing.T) {
	s, _ := newFakeStore(t)
	for _, args := range [][]string{{"export", "extra"}, {"export", "--bogus"}} {
		code, stdout, stderr := runStoreCapture(s, args...)
		if code != exitUsage {
			t.Errorf("%v: exit code = %d, want %d", args, code, exitUsage)
		}
		if stdout != "" {
			t.Errorf("%v: expected empty stdout on usage failure, got %q", args, stdout)
		}
		if !strings.Contains(stderr, "envctl export") {
			t.Errorf("%v: stderr missing a correct example, got %q", args, stderr)
		}
	}
}

func TestExportEmptyStatePrintsNothingAndExitsOK(t *testing.T) {
	s, _ := newFakeStore(t)
	code, stdout, stderr := runStoreCapture(s, "export")
	if code != exitOK {
		t.Fatalf("exit code = %d, want %d", code, exitOK)
	}
	if stdout != "" {
		t.Errorf("empty state must print nothing, got %q", stdout)
	}
	if stderr != "" {
		t.Errorf("expected empty stderr, got %q", stderr)
	}
}

func TestExportSortedEvalSafeExactLines(t *testing.T) {
	s, _ := newFakeStore(t)
	setForListExport(t, s, "ZEBRA", `zeb'ra"synthetic`)
	setForListExport(t, s, "ALPHA", "plain-synthetic-value")
	code, stdout, stderr := runStoreCapture(s, "export")
	if code != exitOK {
		t.Fatalf("exit code = %d, want %d (stderr %q)", code, exitOK, stderr)
	}
	want := "export ALPHA='plain-synthetic-value'\n" +
		"export ZEBRA='zeb'\\''ra\"synthetic'\n"
	if stdout != want {
		t.Errorf("stdout = %q, want exactly %q", stdout, want)
	}
	if stderr != "" {
		t.Errorf("expected empty stderr, got %q", stderr)
	}
}

func TestExportSelectionSkipsHiddenUnknownAndMissing(t *testing.T) {
	s, keychain := newFakeStore(t)
	setForListExport(t, s, "VISIBLE", "visible-synthetic-value")
	setForListExport(t, s, "EXTRA", "unselected-synthetic-value")
	setForListExport(t, s, "STALE", "stale-synthetic-value")
	if _, err := s.SetWithPolicy("HIDDEN", "hidden-synthetic-value", store.Hidden); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(keychain, s.Service, "STALE")); err != nil {
		t.Fatal(err)
	}
	code, stdout, stderr := runStoreCapture(s, "export", "--only", "STALE,HIDDEN,VISIBLE,UNKNOWN")
	wantWarnings := "envctl: warning: HIDDEN is hidden; skipping\n" +
		"envctl: warning: STALE is indexed but missing from the Keychain; skipping\n" +
		"envctl: warning: UNKNOWN is not in the names index; skipping\n"
	if code != exitOK || stdout != "export VISIBLE='visible-synthetic-value'\n" || stderr != wantWarnings {
		t.Errorf("selective export did not deliver exactly the selected visible value: exit %d, stderr %q", code, stderr)
	}
	code, stdout, stderr = runStoreCapture(s, "export")
	if code != exitOK || stdout != "export EXTRA='unselected-synthetic-value'\nexport VISIBLE='visible-synthetic-value'\n" ||
		stderr != "envctl: warning: STALE is indexed but missing from the Keychain; skipping\n" {
		t.Errorf("default export did not omit the hidden value: exit %d, stderr %q", code, stderr)
	}
}

func TestRunPreservesParentAndChildArguments(t *testing.T) {
	s, _ := newFakeStore(t)
	t.Setenv("RUN_VISIBLE", "inherited-visible")
	t.Setenv("RUN_INHERITED", "inherited-extra")
	setForListExport(t, s, "RUN_VISIBLE", "stored-visible")
	if _, err := s.SetWithPolicy("RUN_PRIVATE", "stored-hidden", store.Hidden); err != nil {
		t.Fatal(err)
	}
	const printSelected = `printf '%s\n' "$RUN_PRIVATE" "$RUN_VISIBLE" "$RUN_INHERITED" "$@"`
	code, out, err := runStoreCapture(s, "run", "--only", "RUN_PRIVATE", "--", "/bin/sh", "-c", printSelected, "child", "--tui", "--no-interaction")
	if code != exitOK || out != "stored-hidden\ninherited-visible\ninherited-extra\n--tui\n--no-interaction\n" || err != "" {
		t.Errorf("child scope or arguments changed: exit %d, stderr %q", code, err)
	}
	if os.Getenv("RUN_VISIBLE") != "inherited-visible" || os.Getenv("RUN_INHERITED") != "inherited-extra" {
		t.Error("run changed the parent environment")
	}
}

func TestRunSystemFailureNeverStartsChild(t *testing.T) {
	s, _ := newFakeStore(t)
	setForListExport(t, s, "RUN_VISIBLE", "stored-visible")
	t.Setenv("FAKE_SECURITY_EXIT_FIND", "1")
	code, out, err := runStoreCapture(s, "run", "--", "/bin/sh", "-c", "printf launched")
	if code != exitSystem || out != "" || !strings.Contains(err, "RUN_VISIBLE") {
		t.Errorf("system failure did not prevent child launch: exit %d, stdout %q, stderr %q", code, out, err)
	}
}

func TestRunReturnsChildStatusAndSignal(t *testing.T) {
	s, _ := newFakeStore(t)
	for _, tt := range []struct {
		code   int
		script string
	}{{23, "exit 23"}, {143, "kill -TERM $$"}} {
		code, stdout, stderr := runStoreCapture(s, "run", "--", "/bin/sh", "-c", tt.script)
		if code != tt.code || stdout != "" || stderr != "" {
			t.Errorf("child result: exit %d, want %d, stdout %q, stderr %q", code, tt.code, stdout, stderr)
		}
	}
}

func exportTextFor(t *testing.T, s *store.Store) string {
	t.Helper()
	code, stdout, stderr := runStoreCapture(s, "export")
	if code != exitOK {
		t.Fatalf("export exit code = %d, want %d (stderr %q)", code, exitOK, stderr)
	}
	return stdout
}

// zshRoundTrip evals export output through real zsh and compares each
// round-tripped value byte-for-byte. Values travel through stdin and are
// compared in memory only; they are never written to logs.
func zshRoundTrip(t *testing.T, interactive bool, exportText string) {
	t.Helper()
	zsh, err := exec.LookPath("zsh")
	if err != nil {
		t.Skip("zsh not installed")
	}
	var script strings.Builder
	script.WriteString(`eval "$(cat)"; printf '%s\n'`)
	for _, nv := range nastyExportValues {
		script.WriteString(" \"$" + nv.name + "\"")
	}
	args := []string{"-f"}
	if interactive {
		args = append(args, "-i")
	}
	args = append(args, "-c", script.String())
	cmd := exec.Command(zsh, args...)
	cmd.Stdin = strings.NewReader(exportText)
	var out, errOut strings.Builder
	cmd.Stdout = &out
	cmd.Stderr = &errOut
	if err := cmd.Run(); err != nil {
		t.Fatalf("zsh round-trip (interactive=%v): %v (zsh stderr %q)", interactive, err, errOut.String())
	}
	var want strings.Builder
	for _, nv := range nastyExportValues {
		want.WriteString(nv.value + "\n")
	}
	if out.String() != want.String() {
		t.Errorf("zsh round-trip (interactive=%v) = %q, want byte-identical %q", interactive, out.String(), want.String())
	}
}

func TestExportNastyValuesRoundTripZshBatch(t *testing.T) {
	s, _ := newFakeStore(t)
	for _, nv := range nastyExportValues {
		setForListExport(t, s, nv.name, nv.value)
	}
	zshRoundTrip(t, false, exportTextFor(t, s))
}

func TestExportNastyValuesRoundTripZshInteractive(t *testing.T) {
	s, _ := newFakeStore(t)
	for _, nv := range nastyExportValues {
		setForListExport(t, s, nv.name, nv.value)
	}
	zshRoundTrip(t, true, exportTextFor(t, s))
}

func TestRenderedExportWarning(t *testing.T) {
	t.Setenv("ENVCTL_TUI", "always")
	t.Setenv("NO_COLOR", "1")
	s, _ := newFakeStore(t)
	setForListExport(t, s, "PRESENT", "present-synthetic-value")
	if err := os.WriteFile(filepath.Join(s.Dir, "names"), []byte("GHOST\nPRESENT\n"), 0o600); err != nil {
		t.Fatalf("write index: %v", err)
	}
	code, stdout, stderr := runStoreCapture(s, "export")
	if code != exitOK || stdout != "export PRESENT='present-synthetic-value'\n" {
		t.Fatalf("rendered export changed operational output: exit %d, stdout %q", code, stdout)
	}
	if want := "✦ ENVCTL / EXPORT\n  Load your Shell keys\n  ⚠ envctl left out GHOST. Its key is missing from your Keychain.\n    To type the key again: envctl set GHOST\n\n"; stderr != want {
		t.Errorf("rendered export warning = %q, want %q", stderr, want)
	}
}

func TestAttendedSetReceiptDistinguishesRotation(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	s, _ := newFakeStore(t)
	for _, want := range []string{"✓ Saved ALPHA.", "✓ Saved the new value of ALPHA."} {
		launcher := &syntheticLauncher{stdin: "synthetic-input\n\n"}
		code, stdout, stderr := runSetCapture(s, testEntry(launcher), "--tui", "set", "ALPHA")
		if code != exitOK || stderr != "" || !strings.Contains(stdout, want) || strings.Contains(stdout, "synthetic-input") {
			t.Errorf("set receipt for %q: exit %d, stdout %q, stderr %q", want, code, stdout, stderr)
		}
	}
}

func TestExportMissingItemWarnsSkipsAndStillSucceeds(t *testing.T) {
	s, _ := newFakeStore(t)
	setForListExport(t, s, "PRESENT", "present-synthetic-value")
	// Index a name that has no Keychain item.
	if err := os.WriteFile(filepath.Join(s.Dir, "names"), []byte("GHOST\nPRESENT\n"), 0o600); err != nil {
		t.Fatalf("write index: %v", err)
	}
	code, stdout, stderr := runStoreCapture(s, "export")
	if code != exitOK {
		t.Fatalf("exit code = %d, want %d: a missing item must not fail export (A7)", code, exitOK)
	}
	if want := "export PRESENT='present-synthetic-value'\n"; stdout != want {
		t.Errorf("stdout = %q, want exactly %q", stdout, want)
	}
	if !strings.Contains(stderr, "GHOST") {
		t.Errorf("stderr must name the missing credential, got %q", stderr)
	}
	if strings.Contains(stderr, "present-synthetic-value") {
		t.Errorf("stderr must never contain a value, got %q", stderr)
	}
}

func TestExportSystemFailureExits2WithNoOutput(t *testing.T) {
	s, _ := newFakeStore(t)
	if err := os.WriteFile(filepath.Join(s.Dir, "names"), []byte("ONLY\n"), 0o600); err != nil {
		t.Fatalf("write index: %v", err)
	}
	t.Setenv("FAKE_SECURITY_EXIT_FIND", "1")
	code, stdout, stderr := runStoreCapture(s, "export")
	if code != exitSystem {
		t.Fatalf("exit code = %d, want %d (system failure, Decision 8)", code, exitSystem)
	}
	if stdout != "" {
		t.Errorf("stdout must be empty on system failure, got %q", stdout)
	}
	if !strings.Contains(stderr, "ONLY") {
		t.Errorf("stderr must name the credential, got %q", stderr)
	}
}

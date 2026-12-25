package cli

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/rcverse/envctl/internal/entry"
	"github.com/rcverse/envctl/internal/exit"
	"github.com/rcverse/envctl/internal/store"
)

// entryError asserts a names-only exit-1 error naming the expected credential or command.
func entryError(t *testing.T, err error, name string) *exit.Error {
	t.Helper()
	if err == nil {
		t.Fatal("Prompt succeeded, want an entry failure (A3)")
	}
	var ce *exit.Error
	if !errors.As(err, &ce) {
		t.Fatalf("error is %T, want *exit.Error", err)
	}
	if ce.Code != exitUsage {
		t.Errorf("exit code = %d, want %d (entry failure, A3 and Decision 8)", ce.Code, exitUsage)
	}
	if !strings.Contains(ce.Message, name) {
		t.Errorf("error must name the credential, got %q", ce.Message)
	}
	return ce
}

// syntheticLauncher runs the real entry script headlessly with piped
// stdin, standing in for the fresh terminal window (Decision 3). It
// records the argv it was asked to launch so tests can prove no value
// ever travels through arguments, and captures the window output to a
// log file so prompt wording and leak checks have a transcript.
type syntheticLauncher struct {
	stdin  string   // piped to the script, standing in for keystrokes
	outLog string   // file the window output is captured to, "" to discard
	argv   []string // recorded launch arguments
	fail   error    // simulate a launch that cannot start
	silent bool     // simulate a window that never completes
}

func (l *syntheticLauncher) Launch(script string) error {
	l.argv = []string{"/bin/zsh", script}
	if l.fail != nil {
		return l.fail
	}
	if l.silent {
		return nil
	}
	cmd := exec.Command("/bin/zsh", script)
	cmd.Stdin = strings.NewReader(l.stdin)
	if l.outLog == "" {
		go func() { cmd.Run() }()
		return nil
	}
	f, err := os.Create(l.outLog)
	if err != nil {
		return err
	}
	cmd.Stdout = f
	cmd.Stderr = f
	go func() {
		defer f.Close()
		cmd.Run()
	}()
	return nil
}

// testEntry wires an Entry to a synthetic launcher with fast timing.
func testEntry(l Launcher) *Entry {
	return &Entry{launcher: l, timeout: 5 * time.Second, poll: 5 * time.Millisecond}
}

// blockingLauncher runs the real entry script like syntheticLauncher, but
// its stdin is an io.Pipe the test feeds line by line, so the test can
// inspect the workspace while entry is in flight — parked at the Confirm
// read with the first value held only in the script's memory.
type blockingLauncher struct {
	stdin *io.PipeWriter
	ready chan struct{}
	argv  []string
}

func (l *blockingLauncher) Launch(script string) error {
	l.argv = []string{"/bin/zsh", script}
	pr, pw := io.Pipe()
	l.stdin = pw
	cmd := exec.Command("/bin/zsh", script)
	cmd.Stdin = pr
	cmd.Stdout = io.Discard
	cmd.Stderr = io.Discard
	go func() {
		cmd.Run()
		pr.Close()
	}()
	close(l.ready)
	return nil
}

// entryDir recovers the per-prompt directory from the recorded argv.
func entryDir(t *testing.T, l *syntheticLauncher) string {
	t.Helper()
	if len(l.argv) != 2 {
		t.Fatalf("launcher argv = %v, want [/bin/zsh <script>]", l.argv)
	}
	return filepath.Dir(l.argv[1])
}

func TestEntryMatchingEntriesReturnValue(t *testing.T) {
	l := &syntheticLauncher{stdin: "synthetic-value-one\nsynthetic-value-one\n"}
	value, _, err := testEntry(l).Prompt("MY_TOKEN", false, store.Export)
	if err != nil {
		t.Fatalf("Prompt: %v", err)
	}
	if value != "synthetic-value-one" {
		t.Errorf("value = %q, want the entered synthetic value", value)
	}
}

func TestEntryPromptNamesCredentialAndKind(t *testing.T) {
	cases := map[string]struct {
		overwrite bool
		want      string
	}{
		"new":       {false, "MY_TOKEN   new\n"},
		"overwrite": {true, "MY_TOKEN   replaces the saved value\n"},
	}
	for label, tc := range cases {
		log := filepath.Join(t.TempDir(), "window.log")
		l := &syntheticLauncher{
			stdin:  "synthetic-value-two\nsynthetic-value-two\n",
			outLog: log,
		}
		if _, _, err := testEntry(l).Prompt("MY_TOKEN", tc.overwrite, store.Export); err != nil {
			t.Fatalf("%s: Prompt: %v", label, err)
		}
		transcript := readEntryTranscript(t, log)
		if !strings.Contains(transcript, "MY_TOKEN") {
			t.Errorf("%s: prompt must name the credential (A2), transcript %q", label, transcript)
		}
		if !strings.Contains(transcript, tc.want) {
			t.Errorf("%s: prompt must identify %q (A2), transcript %q", label, tc.want, transcript)
		}
	}
}

func TestEntryRenderedPresentation(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	for _, tc := range []struct {
		label     string
		overwrite bool
		heading   string
		kind      string
	}{
		{label: "new", heading: "Save a key", kind: "new"},
		{label: "overwrite", overwrite: true, heading: "Replace a key's value", kind: "replaces the saved value"},
	} {
		t.Run(tc.label, func(t *testing.T) {
			log := filepath.Join(t.TempDir(), "window.log")
			l := &syntheticLauncher{
				stdin:  "synthetic-value-two\nsynthetic-value-two\n",
				outLog: log,
			}
			if _, _, err := testEntry(l).Prompt("MY_TOKEN", tc.overwrite, store.Export); err != nil {
				t.Fatalf("Prompt: %v", err)
			}
			transcript := readEntryTranscript(t, log)
			dots := strings.Repeat("•", 19)
			want := "✦ ENVCTL / ENTRY\n  " + tc.heading + "\n\n◇ Key\n  MY_TOKEN   " + tc.kind + "\n\n" +
				"▤ Who gets it\n  ◆ Shell   Every new terminal, and envctl run.\n            Needs envctl's loading line in ~/.zshrc.\n\n" +
				"✎ Value   One dot per character   Backspace Erase   Ctrl-C Cancel\n  Value     " + dots + "\n  Again     " + dots + "\n\n" +
				"  ✓ Got it: 19 characters.\n    You can close this window.\n"
			if transcript != want {
				t.Errorf("window =\n%s\nwant\n%s", transcript, want)
			}
			wantLayout(t, tc.label, transcript, 80)
			if strings.Contains(transcript, "\x1b[") {
				t.Error("NO_COLOR window contains ANSI colour")
			}
		})
	}
}

func TestEntryRenderedColour(t *testing.T) {
	t.Setenv("NO_COLOR", "")
	for _, tc := range []struct {
		term string
		want string
	}{
		{term: "xterm-256color", want: "\x1b[1;38;5;223m✦ ENVCTL\x1b[0m \x1b[38;5;250m/ ENTRY\x1b[0m\n  \x1b[1mSave a key\x1b[0m"},
		{term: "xterm", want: "\x1b[1;33m✦ ENVCTL\x1b[0m \x1b[90m/ ENTRY\x1b[0m\n  \x1b[1mSave a key\x1b[0m"},
	} {
		t.Run(tc.term, func(t *testing.T) {
			t.Setenv("TERM", tc.term)
			log := filepath.Join(t.TempDir(), "window.log")
			l := &syntheticLauncher{
				stdin:  "synthetic-value-two\nsynthetic-value-two\n",
				outLog: log,
			}
			if _, _, err := testEntry(l).Prompt("MY_TOKEN", false, store.Export); err != nil {
				t.Fatalf("Prompt: %v", err)
			}
			if transcript := readEntryTranscript(t, log); !strings.Contains(transcript, tc.want) {
				t.Errorf("window transcript missing Ember heading %q", tc.want)
			}
		})
	}
}

func TestEntryMaskedEditing(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	log := filepath.Join(t.TempDir(), "window.log")
	l := &syntheticLauncher{stdin: "abc\x7fdef\nabc\x7fdef\n", outLog: log}
	value, _, err := testEntry(l).Prompt("MY_TOKEN", false, store.Export)
	if err != nil {
		t.Fatalf("Prompt: %v", err)
	}
	if value != "abdef" {
		t.Errorf("value = %q, want backspace to edit the entered value", value)
	}
	transcript := readEntryTranscript(t, log)
	if got := strings.Count(transcript, "•••\b \b•••"); got != 2 {
		t.Errorf("masked editing transcript count = %d, want bullet and backspace feedback for both entries; transcript %q", got, transcript)
	}
	if strings.Contains(transcript, value) {
		t.Error("window transcript contains the edited synthetic value")
	}
}

func TestEntryReportsOnlyCharacterCount(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	log := filepath.Join(t.TempDir(), "window.log")
	marker := "synthetic-value-two"
	l := &syntheticLauncher{stdin: marker + "\n" + marker + "\n", outLog: log}
	if _, _, err := testEntry(l).Prompt("MY_TOKEN", false, store.Export); err != nil {
		t.Fatalf("Prompt: %v", err)
	}
	transcript := readEntryTranscript(t, log)
	if !strings.Contains(transcript, "✓ Got it: 19 characters.") {
		t.Errorf("window transcript missing the submitted character count: %q", transcript)
	}
	if strings.Contains(transcript, marker) {
		t.Error("window transcript contains the synthetic value")
	}
}

func TestEntryMismatchFailsNamesOnly(t *testing.T) {
	l := &syntheticLauncher{stdin: "first-marker-value\nsecond-marker-value\n"}
	_, _, err := testEntry(l).Prompt("MY_TOKEN", false, store.Export)
	ce := entryError(t, err, "MY_TOKEN")
	if !strings.Contains(ce.Message, "did not match") {
		t.Errorf("error must report the mismatch, got %q", ce.Message)
	}
	for _, marker := range []string{"first-marker-value", "second-marker-value"} {
		if strings.Contains(ce.Message, marker) {
			t.Errorf("error must never contain an entered value, got %q", ce.Message)
		}
	}
}

func TestEntryRenderedMismatch(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	log := filepath.Join(t.TempDir(), "window.log")
	l := &syntheticLauncher{stdin: "first-marker-value\nsecond-marker-value\n", outLog: log}
	if _, _, err := testEntry(l).Prompt("MY_TOKEN", false, store.Export); err == nil {
		t.Fatal("Prompt succeeded on mismatch")
	}
	transcript := readEntryFailureTranscript(t, log, "Nothing was saved")
	for _, want := range []string{"\n\n  ✗ The two did not match. Nothing was saved.\n    You can close this window.\n"} {
		if !strings.Contains(transcript, want) {
			t.Errorf("mismatch window missing %q", want)
		}
	}
	for _, marker := range []string{"first-marker-value", "second-marker-value"} {
		if strings.Contains(transcript, marker) {
			t.Error("mismatch window contains an entered synthetic value")
		}
	}
}

func TestEntryCancellationFails(t *testing.T) {
	// No keystrokes at all: the window's input went away, as Ctrl-C or a
	// closed window resolves in the real flow.
	l := &syntheticLauncher{stdin: ""}
	_, _, err := testEntry(l).Prompt("MY_TOKEN", false, store.Export)
	ce := entryError(t, err, "MY_TOKEN")
	if !strings.Contains(ce.Message, "cancelled") {
		t.Errorf("error must report the cancellation, got %q", ce.Message)
	}
}

func TestEntryRenderedCancellation(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	log := filepath.Join(t.TempDir(), "window.log")
	l := &syntheticLauncher{outLog: log}
	if _, _, err := testEntry(l).Prompt("MY_TOKEN", false, store.Export); err == nil {
		t.Fatal("Prompt succeeded on cancellation")
	}
	data, err := os.ReadFile(log)
	if err != nil {
		t.Fatalf("read cancellation transcript: %v", err)
	}
	for _, want := range []string{"\n  Value     \n\n  • Cancelled. Nothing was saved.\n    You can close this window.\n"} {
		if !strings.Contains(string(data), want) {
			t.Errorf("cancellation window missing %q: %q", want, data)
		}
	}
}

func TestEntryTimeoutFails(t *testing.T) {
	// The window never completes: the caller must not hang forever
	// (Decision 2). The Entry under test gets a short timeout standing in
	// for the five-minute limit.
	l := &syntheticLauncher{silent: true}
	e := &Entry{launcher: l, timeout: 150 * time.Millisecond, poll: 10 * time.Millisecond}
	start := time.Now()
	_, _, err := e.Prompt("MY_TOKEN", false, store.Export)
	ce := entryError(t, err, "MY_TOKEN")
	if !strings.Contains(ce.Message, "timed out") {
		t.Errorf("error must report the timeout, got %q", ce.Message)
	}
	if elapsed := time.Since(start); elapsed > 5*time.Second {
		t.Errorf("Prompt returned after %v, want shortly after the timeout", elapsed)
	}
}

func TestEntryWindowTimesOutWithoutCaller(t *testing.T) {
	dir := t.TempDir()
	script := filepath.Join(dir, "entry.command")
	if err := os.WriteFile(script, []byte(entry.Script(dir, "MY_TOKEN", false, 150*time.Millisecond, "shell")), 0o700); err != nil {
		t.Fatal(err)
	}
	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	defer writer.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "/bin/zsh", script)
	cmd.Stdin = reader
	window, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("the window did not finish without a caller: %v", err)
	}
	if !strings.Contains(string(window), "✗ Time ran out. Nothing was saved.") || !strings.Contains(string(window), "MY_TOKEN") {
		t.Error("the window did not show a names-only timeout")
	}
	if status, err := os.ReadFile(filepath.Join(dir, "status")); err != nil || string(status) != "timeout\n" {
		t.Errorf("the window did not record timeout: %v", err)
	}
}

func TestAttendedEntryWindowReturnFailure(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	dir := t.TempDir()
	script := filepath.Join(dir, "entry.command")
	if err := os.WriteFile(script, []byte(entry.Script(dir, "MY_TOKEN", false, 2*time.Second, "shell")), 0o700); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("/bin/zsh", script)
	cmd.Stdin = strings.NewReader("synthetic-input\nsynthetic-input\n")
	window, err := cmd.CombinedOutput()
	if err != nil || !bytes.Contains(window, []byte("\n\n  ✗ This window could not reach envctl. Nothing was saved.\n")) || bytes.Contains(window, []byte("synthetic-input")) {
		t.Errorf("entry return failure: %v, output %q", err, window)
	}
	if status, err := os.ReadFile(filepath.Join(dir, "status")); err != nil || string(status) != "failed\n" {
		t.Errorf("entry window did not record failure: %v", err)
	}
}

func TestEntryRejectsUnsupportedByteInCLocale(t *testing.T) {
	t.Setenv("LC_ALL", "C")
	log := filepath.Join(t.TempDir(), "window.log")
	l := &syntheticLauncher{stdin: "A\xffB\nAB\n", outLog: log}
	_, _, err := testEntry(l).Prompt("MY_TOKEN", false, store.Export)
	ce := entryError(t, err, "MY_TOKEN")
	if !strings.Contains(ce.Message, "printable ASCII") {
		t.Errorf("unsupported input must be reported: %v", err)
	}
	window := readEntryTranscript(t, log)
	if !strings.Contains(window, "a character envctl does not take") || strings.Contains(window, "\xff") {
		t.Error("the window did not reject the byte without echoing it")
	}
}

func TestEntryTTYRejectsUnsupportedByteBeforeEnter(t *testing.T) {
	for _, tc := range []struct {
		label string
		key   byte
		want  string
	}{
		{"non-ASCII", 0xff, "a character envctl does not take"},
		{"flow-control", 0x11, "a character envctl does not take"},
		{"suspend", 0x1a, "a character envctl does not take"},
		{"interrupt", 0x03, "Cancelled. Nothing was saved."},
		{"end-of-input", 0x04, "Cancelled. Nothing was saved."},
	} {
		t.Run(tc.label, func(t *testing.T) {
			checkEntryTTYByte(t, tc.key, tc.want)
		})
	}
}

func checkEntryTTYByte(t *testing.T, key byte, want string) {
	t.Helper()
	dir := t.TempDir()
	script := filepath.Join(dir, "entry.command")
	if err := os.WriteFile(script, []byte(entry.Script(dir, "MY_TOKEN", false, 500*time.Millisecond, "shell")), 0o700); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	cmd := ptyCommand(ctx, "/bin/zsh", "-c", `/bin/stty ixon; exec /bin/zsh "$1"`, "entry-pty-test", script)
	input, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	defer input.Close()
	output, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer cmd.Wait()
	reader := bufio.NewReader(output)
	for seen := ""; !strings.HasSuffix(seen, "  Value     "); {
		one, err := reader.ReadByte()
		if err != nil {
			t.Fatalf("could not read the PTY entry prompt: %v", err)
		}
		seen += string(one)
	}
	if _, err := input.Write([]byte{key}); err != nil {
		t.Fatal(err)
	}
	window, err := io.ReadAll(reader)
	if err != nil || !bytes.Contains(window, []byte(want)) || bytes.Contains(window, []byte{key}) {
		t.Errorf("the PTY should show %q before Enter and keep input masked: %v", want, err)
	}
}

func TestEntryLaunchFailureFails(t *testing.T) {
	l := &syntheticLauncher{fail: errors.New("synthetic launch failure")}
	_, _, err := testEntry(l).Prompt("MY_TOKEN", false, store.Export)
	ce := entryError(t, err, "MY_TOKEN")
	if !strings.Contains(ce.Message, "terminal window") {
		t.Errorf("error must report that the entry terminal did not open, got %q", ce.Message)
	}
	if !strings.Contains(ce.Message, "synthetic launch failure") {
		t.Errorf("error should carry the launch detail, got %q", ce.Message)
	}
}

func TestEntryInvalidValueFails(t *testing.T) {
	// Two matching empty entries: a value must be non-empty printable
	// ASCII (A3), so this is invalid input, not a successful entry.
	l := &syntheticLauncher{stdin: "\n\n"}
	_, _, err := testEntry(l).Prompt("MY_TOKEN", false, store.Export)
	ce := entryError(t, err, "MY_TOKEN")
	if !strings.Contains(ce.Message, "value") {
		t.Errorf("error must report the invalid value, got %q", ce.Message)
	}
}

func TestEntryPreservesWhitespace(t *testing.T) {
	// Spaces are printable ASCII (A3): entry must not strip them.
	want := " synthetic value with spaces "
	l := &syntheticLauncher{stdin: want + "\n" + want + "\n"}
	value, _, err := testEntry(l).Prompt("MY_TOKEN", false, store.Export)
	if err != nil {
		t.Fatalf("Prompt: %v", err)
	}
	if value != want {
		t.Errorf("value = %q, want %q byte-identically", value, want)
	}
}

func TestEntryValueNeverTouchesARegularFile(t *testing.T) {
	marker := "synthetic-in-flight-marker-1a2b3c"
	l := &blockingLauncher{ready: make(chan struct{})}
	type outcome struct {
		value string
		err   error
	}
	done := make(chan outcome, 1)
	go func() {
		v, _, err := testEntry(l).Prompt("MY_TOKEN", false, store.Export)
		done <- outcome{v, err}
	}()
	<-l.ready
	dir := filepath.Dir(l.argv[1])

	// Scan the workspace continuously while entry is in flight and until
	// Prompt returns: no regular file may contain the value at any point.
	sighting := make(chan string, 1)
	stop := make(chan struct{})
	var scanWg sync.WaitGroup
	scanWg.Add(1)
	go func() {
		defer scanWg.Done()
		for {
			select {
			case <-stop:
				return
			default:
			}
			filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
				if err != nil || !d.Type().IsRegular() {
					return nil
				}
				if data, rerr := os.ReadFile(path); rerr == nil && bytes.Contains(data, []byte(marker)) {
					select {
					case sighting <- path:
					default:
					}
				}
				return nil
			})
			time.Sleep(200 * time.Microsecond)
		}
	}()

	fmt.Fprintln(l.stdin, marker)      // blocks until the script's first read consumes it
	time.Sleep(200 * time.Millisecond) // parked at Confirm, value in flight
	fmt.Fprintln(l.stdin, marker)      // blocks until the Confirm read consumes it

	var out outcome
	select {
	case out = <-done:
	case <-time.After(10 * time.Second):
		t.Fatal("Prompt did not return")
	}
	close(stop)
	scanWg.Wait()

	select {
	case path := <-sighting:
		t.Errorf("regular file %s contained the synthetic value during entry", path)
	default:
	}
	if out.err != nil {
		t.Fatalf("Prompt: %v", out.err)
	}
	if out.value != marker {
		t.Errorf("value = %q, want the entered synthetic value", out.value)
	}
	if _, err := os.Stat(dir); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("entry workspace survived Prompt: no value may persist (Decision 3)")
	}
}

func TestEntryValueNeverLeaks(t *testing.T) {
	marker := "synthetic-marker-9f8e7d6c"
	log := filepath.Join(t.TempDir(), "window.log")
	l := &syntheticLauncher{stdin: marker + "\n" + marker + "\n", outLog: log}
	value, _, err := testEntry(l).Prompt("MY_TOKEN", false, store.Export)
	if err != nil {
		t.Fatalf("Prompt: %v", err)
	}
	if value != marker {
		t.Fatalf("value = %q, want the entered synthetic value", value)
	}
	for _, arg := range l.argv {
		if strings.Contains(arg, marker) {
			t.Errorf("value reached launcher arguments: %q", arg)
		}
	}
	transcript := readEntryTranscript(t, log)
	if strings.Contains(transcript, marker) {
		t.Errorf("value reached the window transcript: %q", transcript)
	}
	if _, err := os.Stat(entryDir(t, l)); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("entry workspace survived Prompt: no value may persist (Decision 3)")
	}
}

func TestEntryFailureRemovesWorkspace(t *testing.T) {
	l := &syntheticLauncher{stdin: "first-marker\nsecond-marker\n"}
	if _, _, err := testEntry(l).Prompt("MY_TOKEN", false, store.Export); err == nil {
		t.Fatal("Prompt succeeded on a mismatch, want an entry failure")
	}
	if _, err := os.Stat(entryDir(t, l)); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("entry workspace survived a failed Prompt: no value may persist (Decision 3)")
	}
}

func TestEntryCompletedValueWinsDeadline(t *testing.T) {
	for i := 0; i < 100; i++ {
		valueCh := make(chan valueResult, 1)
		valueCh <- valueResult{value: "synthetic-completed-at-deadline"}
		res, err := waitEntryValue(valueCh, time.Now().Add(-time.Second))
		if err != nil {
			t.Fatalf("iteration %d: completed entry lost to the deadline: %v", i, err)
		}
		if res.value != "synthetic-completed-at-deadline" {
			t.Fatal("completed entry did not return its synthetic value")
		}
	}
}

func readEntryFailureTranscript(t *testing.T, path, marker string) string {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for {
		data, err := os.ReadFile(path)
		if err == nil && strings.Contains(string(data), marker) {
			return string(data)
		}
		if time.Now().After(deadline) {
			t.Fatalf("window transcript at %s never reached %q", path, marker)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func readEntryTranscript(t *testing.T, path string) string {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for {
		data, err := os.ReadFile(path)
		if err == nil && strings.Contains(string(data), "close this window") {
			return string(data)
		}
		if time.Now().After(deadline) {
			t.Fatalf("window transcript at %s never completed", path)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

type synchronousEntryLauncher struct {
	stdin string
}

func (l *synchronousEntryLauncher) Launch(script string) error {
	cmd := exec.Command("/bin/zsh", script)
	cmd.Stdin = strings.NewReader(l.stdin)
	cmd.Stdout = io.Discard
	cmd.Stderr = io.Discard
	err := cmd.Run()
	time.Sleep(50 * time.Millisecond)
	return err
}

func TestEntryDeliveredValueSurvivesExpiredReadDeadline(t *testing.T) {
	marker := "synthetic-entry-delivered-before-observation"
	l := &synchronousEntryLauncher{stdin: marker + "\n" + marker + "\n"}
	e := &Entry{launcher: l, timeout: time.Nanosecond, poll: time.Millisecond}
	value, _, err := e.Prompt("MY_TOKEN", false, store.Export)
	if err != nil {
		t.Fatalf("completed entry failed when observed after its deadline: %v", err)
	}
	if value != marker {
		t.Fatal("completed entry did not return its synthetic value")
	}
}

func TestEntryScopeMenu(t *testing.T) {
	t.Setenv("TERM", "xterm-256color")
	for _, colour := range []bool{false, true} {
		t.Setenv("NO_COLOR", "1")
		marker := "  > ◆ Shell     Every new terminal, and envctl run.\n"
		if colour {
			t.Setenv("NO_COLOR", "")
			marker = "  \x1b[1m\x1b[38;5;153m> ◆ Shell     \x1b[0m\x1b[1m\x1b[38;5;153mEvery new terminal, and envctl run.\x1b[0m\n"
		}
		log := filepath.Join(t.TempDir(), "window.log")
		launcher := &syntheticLauncher{stdin: "synthetic\nsynthetic\n", outLog: log}
		if _, _, err := testEntry(launcher).Prompt("TEST_KEY", false, ""); err != nil {
			t.Fatal(err)
		}
		view := readEntryTranscript(t, log)
		if !strings.Contains(view, marker) || !strings.Contains(view, "    ◇ Command   Only a program you name it for, with envctl run --only.\n") {
			t.Error("the menu does not show both scopes, with the first chosen")
		}
		if !colour && strings.Contains(view, "\x1b[") {
			t.Error("colour disabled but found ANSI styling")
		}
	}
}

// windowScreens runs a window's script on a real terminal of the given width and returns each page.
// A step's keys go in once its text is on the screen.
func windowScreens(t *testing.T, width int, script string, steps ...menuStep) []string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "window.command")
	if err := os.WriteFile(path, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	cmd := ptyCommand(ctx, "/bin/zsh", "-fc", fmt.Sprintf("/bin/stty cols %d rows 40; exec /bin/zsh %s", width, entry.ShellQuote(path)))
	cmd.Env = append(os.Environ(), "TERM=xterm-256color", "NO_COLOR=1")
	screen, _ := driveMenu(t, cmd, steps...)
	return strings.Split(screen, "\x1b[2J\x1b[3J\x1b[H")
}

// Whatever ends an entry, the window stays one page: one title, the grid, and one marked closing line.
func TestEntryWindowEndings(t *testing.T) {
	const value = "synthetic-window-value"
	long := strings.Repeat("synthetic-", 10)
	valueAt, againAt := menuStep{wait: "\n  Value     "}, menuStep{wait: "\n  Again     "}
	typed := func(step menuStep, keys string) menuStep { step.input = keys; return step }
	for _, ending := range []struct {
		label, scope, want string
		limit              time.Duration
		steps              []menuStep
	}{
		{"saved", "", "  ✗ This window could not reach envctl. Nothing was saved.", time.Minute, []menuStep{{wait: "--only.", input: arrowDown}, {wait: "> ◇ Command", input: "\r"}, typed(valueAt, value+"\r"), typed(againAt, value+"\r")}},
		{"long value", "shell", "  ✗ This window could not reach envctl. Nothing was saved.", time.Minute, []menuStep{typed(valueAt, long+"\r"), typed(againAt, long+"xy\x7f\x7f\r")}},
		{"mismatch", "shell", "  ✗ The two did not match. Nothing was saved.", time.Minute, []menuStep{typed(valueAt, value+"\r"), typed(againAt, "other\r")}},
		{"cancel at the menu", "", "  • Cancelled. Nothing was saved.", time.Minute, []menuStep{{wait: "--only.", input: "\x03"}}},
		{"cancel at the value", "command", "  • Cancelled. Nothing was saved.", time.Minute, []menuStep{typed(valueAt, "synth\x03")}},
		{"a key that is no choice", "", "  ✗ First choose who gets the key,", time.Minute, []menuStep{{wait: "--only.", input: "x"}}},
		{"a tab", "shell", "  ✗ The value had a character envctl does not", time.Minute, []menuStep{typed(valueAt, "synth\t")}},
		{"time limit", "shell", "  ✗ Time ran out. Nothing was saved.", 300 * time.Millisecond, []menuStep{typed(valueAt, "synth")}},
	} {
		for _, width := range []int{80, 44} {
			t.Run(fmt.Sprintf("%s at %d", ending.label, width), func(t *testing.T) {
				t.Parallel()
				pages := windowScreens(t, width, entry.Script(filepath.Join(t.TempDir(), "gone"), "MY_TOKEN", false, ending.limit, ending.scope), ending.steps...)
				screen := pages[len(pages)-1]
				if redrawn := strings.LastIndex(screen, "\x1b[J"); redrawn >= 0 { // the menu after its last redraw
					screen = "✦ ENVCTL / ENTRY\n\n▤ Who gets it\n" + screen[redrawn+len("\x1b[J"):]
				}
				wantLayout(t, ending.label, screen, width)
				flat := strings.Join(strings.Fields(screen), " ")
				if len(pages) != 1 || !strings.Contains(flat, strings.Join(strings.Fields(ending.want), " ")) || !strings.HasSuffix(screen, "\n    You can close this window.\n") {
					t.Errorf("%s: %d pages, the last\n%s", ending.label, len(pages), screen)
				}
				if strings.Contains(screen, "synth") {
					t.Error("the window shows what was typed")
				}
			})
		}
	}
}

// The user's own zsh settings cannot stop the window or show what is typed.
func TestEntryWindowIgnoresTheUsersShellSettings(t *testing.T) {
	home := t.TempDir()
	settings := "alias say=true heading=true closing=true\ntypeset -r columns=9 window=9\nsetopt xtrace\n"
	if err := os.WriteFile(filepath.Join(home, ".zshenv"), []byte(settings), 0o600); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	script := filepath.Join(dir, "entry.command")
	if err := os.WriteFile(script, []byte(entry.Script(dir, "MY_TOKEN", false, 5*time.Second, "shell")), 0o700); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(script) // as a terminal starts it, by its first line
	cmd.Env = append(os.Environ(), "HOME="+home, "ZDOTDIR="+home, "NO_COLOR=1")
	cmd.Stdin = strings.NewReader("synthetic-one\nsynthetic-two\n")
	window, err := cmd.CombinedOutput()
	if err != nil || !strings.Contains(string(window), "The two did not match.") || strings.Contains(string(window), "synthetic") {
		t.Errorf("error %v, window\n%s", err, window)
	}
	wantLayout(t, "with the user's settings", string(window), 80)
}

// A paste that ends the entry early leaves nothing for the next program that reads the terminal.
func TestEntryWindowDropsTheRestOfAPaste(t *testing.T) {
	dir := t.TempDir()
	script := filepath.Join(dir, "entry.command")
	if err := os.WriteFile(script, []byte(entry.Script(dir, "MY_TOKEN", false, 5*time.Second, "shell")), 0o700); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	cmd := ptyCommand(ctx, "/bin/zsh", "-fc", entry.ShellQuote(script)+`; IFS= read -r -t 1 left; print -r -- "left <$left>"`)
	screen, _ := driveMenu(t, cmd, menuStep{wait: "Value     ", input: "synth\tetic-rest\n"})
	if !strings.Contains(screen, "left <>") || strings.Contains(screen, "etic-rest") {
		t.Errorf("the rest of the paste is still there:\n%s", screen)
	}
}

func TestEntryOfNothingSaysSo(t *testing.T) {
	t.Setenv("ENVCTL_TUI", "always")
	t.Setenv("NO_COLOR", "1")
	s, _ := newFakeStore(t)
	log := filepath.Join(t.TempDir(), "window.log")
	const words = "\n\n  ✗ You typed nothing, so nothing was saved.\n"
	code, stdout, stderr := runSetCapture(s, testEntry(&syntheticLauncher{stdin: "\n\n", outLog: log}), "set", "A_KEY", "--scope", "shell")
	if window := readEntryTranscript(t, log); code != exitUsage || !strings.Contains(window, words) || stderr != strings.TrimPrefix(words, "\n") {
		t.Errorf("exit %d, stdout %q, stderr %q, window\n%s", code, stdout, stderr, window)
	}
}

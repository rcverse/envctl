package main

import (
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestPeekFragmentRedactionBoundary(t *testing.T) {
	for _, tc := range []struct {
		label string
		value string
		want  string
		ok    bool
	}{
		{label: "eleven characters", value: "abcdefghijk", ok: false},
		{label: "twelve characters", value: "abcdefghijkl", want: "abcd…ijkl", ok: true},
		{label: "longer value", value: "0123456789abcdefghij", want: "0123…ghij", ok: true},
	} {
		t.Run(tc.label, func(t *testing.T) {
			got, ok := peekFragment(tc.value)
			if ok != tc.ok {
				t.Fatalf("peekFragment safety = %v, want %v", ok, tc.ok)
			}
			if got != tc.want {
				t.Errorf("peekFragment result = %q, want the contracted redaction outcome", got)
			}
		})
	}
}

func TestPeekShortValueRefusesWithoutShowingAnyPart(t *testing.T) {
	log := filepath.Join(t.TempDir(), "window.log")
	l := &syntheticLauncher{stdin: "\n", outLog: log}
	err := testEntry(l).Peek("MY_TOKEN", "abcdefghijk")
	if err == nil || err.Error() != "envctl: MY_TOKEN is too short to peek safely" {
		t.Fatalf("Peek error = %v, want the names-only short-value refusal", err)
	}
	transcript := readEntryTranscript(t, log)
	if strings.Contains(transcript, "✓ Peek complete") {
		t.Error("short-value refusal closes with a success message")
	}
	for _, want := range []string{"⚠  Safety check", "Too short to peek safely", "✧  Result"} {
		if !strings.Contains(transcript, want) {
			t.Errorf("short-value window missing %q", want)
		}
	}
	for _, part := range []string{"abcdefghijk", "abcd", "hijk"} {
		if strings.Contains(transcript, part) {
			t.Error("window shows part of a value that is too short to peek safely")
		}
	}
	if !strings.Contains(transcript, "\x1b[2J\x1b[3J\x1b[H") {
		t.Error("window did not clear display and scrollback after the short-value acknowledgement")
	}
}

type blockingPeekLauncher struct {
	outLog string
	stdin  *io.PipeWriter
	done   chan struct{}
	script string
	ready  chan struct{}
}

func (l *blockingPeekLauncher) Launch(script string) error {
	l.script = script
	pr, pw := io.Pipe()
	l.stdin = pw
	l.done = make(chan struct{})
	f, err := os.Create(l.outLog)
	if err != nil {
		return err
	}
	cmd := exec.Command("/bin/zsh", script)
	cmd.Stdin = pr
	cmd.Stdout = f
	cmd.Stderr = f
	go func() {
		cmd.Run()
		pr.Close()
		f.Close()
		close(l.done)
	}()
	if l.ready != nil {
		close(l.ready)
	}
	return nil
}

func TestPeekLaunchFailureIsNamesOnly(t *testing.T) {
	l := &syntheticLauncher{fail: errors.New("synthetic launch failure")}
	err := testEntry(l).Peek("MY_TOKEN", "abcdefghijkl")
	if err == nil || !strings.Contains(err.Error(), "MY_TOKEN") || !strings.Contains(err.Error(), "terminal window") {
		t.Fatalf("Peek error = %v, want a names-only launch failure", err)
	}
	for _, marker := range []string{"abcdefghijkl", "abcd…ijkl"} {
		if strings.Contains(err.Error(), marker) {
			t.Error("launch failure contains a value or redacted fragment")
		}
	}
}

func TestPeekScriptAndWorkspaceContainNoValueOrFragment(t *testing.T) {
	log := filepath.Join(t.TempDir(), "window.log")
	l := &blockingPeekLauncher{outLog: log, ready: make(chan struct{})}
	done := make(chan error, 1)
	go func() {
		done <- testEntry(l).Peek("MY_TOKEN", "abcdefghijkl")
	}()
	<-l.ready
	script, err := os.ReadFile(l.script)
	if err != nil {
		t.Fatalf("read generated peek script: %v", err)
	}
	for _, marker := range []string{"abcdefghijkl", "abcd…ijkl"} {
		if strings.Contains(string(script), marker) || strings.Contains(l.script, marker) {
			t.Error("generated script or its path contains a value or redacted fragment")
		}
	}
	l.stdin.Close()
	if err := <-done; err == nil {
		t.Error("Peek succeeded after end-of-input, want cancellation")
	}
	<-l.done
	if _, err := os.Stat(filepath.Dir(l.script)); !errors.Is(err, os.ErrNotExist) {
		t.Error("peek workspace survived completion")
	}
}

func TestPeekTimeoutClearsWindow(t *testing.T) {
	log := filepath.Join(t.TempDir(), "window.log")
	l := &blockingPeekLauncher{outLog: log}
	t.Cleanup(func() {
		l.stdin.Close()
		<-l.done
	})
	e := &Entry{launcher: l, timeout: 100 * time.Millisecond, poll: 5 * time.Millisecond}
	err := e.Peek("MY_TOKEN", "abcdefghijkl")
	if err == nil || !strings.Contains(err.Error(), "timed out waiting for peek of MY_TOKEN") {
		t.Fatalf("Peek error = %v, want a names-only timeout", err)
	}
	transcript := readPeekTranscript(t, log)
	if strings.Contains(transcript, "abcdefghijkl") {
		t.Error("window transcript contains the full synthetic value")
	}
	closing := readEntryFailureTranscript(t, log, "Peek timed out")
	for _, want := range []string{"✧  Result", "✗ Peek timed out"} {
		if !strings.Contains(closing, want) {
			t.Errorf("timeout window missing %q", want)
		}
	}
}

func readPeekTranscript(t *testing.T, path string) string {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for {
		data, err := os.ReadFile(path)
		if err == nil && strings.Contains(string(data), "\x1b[2J\x1b[3J\x1b[H") {
			return string(data)
		}
		if time.Now().After(deadline) {
			t.Fatal("window transcript never cleared the peek display")
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func TestPeekEndOfInputCancelsAndClears(t *testing.T) {
	log := filepath.Join(t.TempDir(), "window.log")
	l := &syntheticLauncher{outLog: log}
	err := testEntry(l).Peek("MY_TOKEN", "abcdefghijkl")
	if err == nil || !strings.Contains(err.Error(), "peek cancelled for MY_TOKEN") {
		t.Fatalf("Peek error = %v, want a names-only cancellation", err)
	}
	transcript := readPeekTranscript(t, log)
	if !strings.Contains(transcript, "\x1b[2J\x1b[3J\x1b[H") {
		t.Error("window did not clear display and scrollback after end-of-input")
	}
	if strings.Contains(transcript, "abcdefghijkl") {
		t.Error("window transcript contains the full synthetic value")
	}
	closing := readEntryFailureTranscript(t, log, "Peek cancelled")
	for _, want := range []string{"✧  Result", "✗ Peek cancelled"} {
		if !strings.Contains(closing, want) {
			t.Errorf("cancellation window missing %q", want)
		}
	}
}

func TestPeekRenderedColour(t *testing.T) {
	t.Setenv("NO_COLOR", "")
	for _, tc := range []struct {
		term string
		want string
	}{
		{term: "xterm-256color", want: "\x1b[1;38;5;223m✦ ENVCTL\x1b[0m \x1b[38;5;250m/ PEEK\x1b[0m\n\x1b[1mIdentify a credential\x1b[0m"},
		{term: "xterm", want: "\x1b[1;33m✦ ENVCTL\x1b[0m \x1b[90m/ PEEK\x1b[0m\n\x1b[1mIdentify a credential\x1b[0m"},
	} {
		t.Run(tc.term, func(t *testing.T) {
			t.Setenv("TERM", tc.term)
			log := filepath.Join(t.TempDir(), "window.log")
			l := &syntheticLauncher{stdin: "\n", outLog: log}
			if err := testEntry(l).Peek("MY_TOKEN", "abcdefghijkl"); err != nil {
				t.Fatalf("Peek: %v", err)
			}
			if transcript := readEntryTranscript(t, log); !strings.Contains(transcript, tc.want) {
				t.Errorf("window transcript missing Ember heading %q", tc.want)
			}
		})
	}
}

func TestPeekDisplaysFragmentAndClearsOnAcknowledgement(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	log := filepath.Join(t.TempDir(), "window.log")
	l := &syntheticLauncher{stdin: "\n", outLog: log}
	if err := testEntry(l).Peek("MY_TOKEN", "abcdefghijkl"); err != nil {
		t.Fatalf("Peek: %v", err)
	}
	transcript := readEntryTranscript(t, log)
	for _, want := range []string{
		"✦ ENVCTL / PEEK",
		"Identify a credential",
		"◇  Credential",
		"MY_TOKEN",
		"◈  Permitted fragment",
		"abcd…ijkl",
		"↻  Finish",
		"✧  Result",
		"✓ Peek complete",
	} {
		if !strings.Contains(transcript, want) {
			t.Errorf("window transcript missing %q", want)
		}
	}
	if strings.Contains(transcript, "abcdefghijkl") {
		t.Error("window transcript contains the full synthetic value")
	}
	fragmentAt := strings.Index(transcript, "abcd…ijkl")
	clearAt := strings.Index(transcript, "\x1b[2J\x1b[3J\x1b[H")
	if fragmentAt < 0 || clearAt <= fragmentAt {
		t.Error("window must show the fragment before clearing display and scrollback")
	}
}

package cli

import (
	"io"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/rcverse/envctl/internal/store"
)

func TestScopeEntryAndRotation(t *testing.T) {
	s, _ := newFakeStore(t)
	run := func(args ...string) (int, string, string, *syntheticLauncher) {
		l := &syntheticLauncher{stdin: "synthetic-test\nsynthetic-test\n", outLog: filepath.Join(t.TempDir(), "window")}
		var out, problem strings.Builder
		code := runStoreEntry(s, testEntry(l), args, &out, &problem)
		return code, out.String(), problem.String(), l
	}
	for _, command := range []string{"set", "ask"} {
		name := strings.ToUpper(command) + "_TEST"
		code, out, _, l := run(command, name, "--scope", "command")
		if code != 0 || out != name+" set\n" {
			t.Fatalf("%s did not accept Command scope", command)
		}
		if view := readEntryTranscript(t, l.outLog); !strings.Contains(view, "Command") || strings.Contains(view, "synthetic-test") {
			t.Fatal("incorrect explicit scope display")
		}
		code, _, _, l = run(command, name)
		if code != 0 || !strings.Contains(readEntryTranscript(t, l.outLog), "Command") {
			t.Fatal("rotation lost scope")
		}
		if idx, err := s.ReadIndex(); err != nil || idx[name] != store.Hidden {
			t.Fatal("rotation changed policy")
		}
		code, _, problem, l := run(command, name, "--scope", "shell")
		if code != 1 || l.argv != nil || !strings.Contains(problem, "envctl scope "+name+" shell") {
			t.Fatal("explicit scope must refuse rotation before prompting")
		}
		for _, scope := range []string{"shell", "command"} {
			code, out, _, l = run("scope", name, scope)
			if code != 0 || l.argv != nil || out != name+" "+scope+"\n" {
				t.Fatal("bad scope receipt")
			}
		}
	}
	if code, _, _, _ := run("scope", "NOT_LISTED", "shell"); code != 1 {
		t.Fatal("unknown name accepted")
	}
}

func TestCommandRotationCannotBecomeShellDuringEntry(t *testing.T) {
	s, _ := newFakeStore(t)
	const name = "ROTATING"
	if _, err := s.SetWithPolicy(name, "synthetic-old", store.Hidden); err != nil {
		t.Fatal(err)
	}
	launcher := &blockingLauncher{ready: make(chan struct{})}
	done := make(chan int, 1)
	go func() { done <- runStoreEntry(s, testEntry(launcher), []string{"ask", name}, io.Discard, io.Discard) }()
	select {
	case <-launcher.ready:
	case <-time.After(3 * time.Second):
		t.Fatal("rotation did not reach entry")
	}
	defer launcher.stdin.Close()
	if err := s.Remove(name); err != nil {
		t.Fatal(err)
	}
	if _, err := io.WriteString(launcher.stdin, "synthetic-new\nsynthetic-new\n"); err != nil {
		t.Fatal(err)
	}
	if code := <-done; code != exitUsage {
		t.Errorf("rotation after removal: exit %d, want refusal", code)
	}
	index, err := s.ReadIndex()
	if err != nil {
		t.Fatal(err)
	}
	if _, exists := index[name]; exists {
		t.Fatal("rotation recreated removed credential")
	}
}

func TestShellEntryRejectsConcurrentCommandCreation(t *testing.T) {
	s, _ := newFakeStore(t)
	const name = "CONCURRENT_SCOPE"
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
	if _, err := s.SetWithPolicy(name, "synthetic-command", store.Hidden); err != nil {
		t.Fatal(err)
	}
	if _, err := io.WriteString(launcher.stdin, "synthetic-shell\nsynthetic-shell\n"); err != nil {
		t.Fatal(err)
	}
	launcher.stdin.Close()
	if code := <-done; code != exitUsage || stdout.Len() != 0 || !strings.Contains(stderr.String(), "scope changed") {
		t.Fatalf("concurrent ask: exit %d, stdout %q, stderr %q", code, stdout.String(), stderr.String())
	}
	value, err := s.Get(name)
	if err != nil || value != "synthetic-command" {
		t.Fatal("concurrent entry changed the existing Command value")
	}
}

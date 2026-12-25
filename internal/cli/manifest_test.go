package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rcverse/envctl/internal/store"
)

func TestManifestStdoutSortedIncludingHidden(t *testing.T) {
	s, _ := newFakeStore(t)
	if err := s.Set("ZEBRA", "synthetic-zebra"); err != nil {
		t.Fatal(err)
	}
	if err := s.Set("ALPHA", "synthetic-alpha"); err != nil {
		t.Fatal(err)
	}
	if err := s.SetPolicy("ZEBRA", store.Hidden); err != nil {
		t.Fatal(err)
	}
	for _, mode := range []string{"never", "always"} {
		t.Setenv("ENVCTL_TUI", mode)
		code, stdout, stderr := runStoreCapture(s, "manifest")
		want := "ALPHA=<configured>\nZEBRA=<configured>\n"
		if code != exitOK || stdout != want || stderr != "" {
			t.Errorf("manifest mode %s: exit %d, stdout %q, stderr %q", mode, code, stdout, stderr)
		}
		if strings.Contains(stdout, "synthetic-zebra") || strings.Contains(stdout, "synthetic-alpha") {
			t.Error("manifest contains a value")
		}
	}
}

func TestManifestAtomicOutput(t *testing.T) {
	s, _ := newFakeStore(t)
	if err := s.Set("ALPHA", "synthetic-alpha"); err != nil {
		t.Fatal(err)
	}
	output := filepath.Join(t.TempDir(), "manifest")
	if err := os.WriteFile(output, []byte("old inventory"), 0o600); err != nil {
		t.Fatal(err)
	}
	code, stdout, stderr := runStoreCapture(s, "manifest", "--output", output)
	if code != exitOK || stdout != "manifest: 1 names -> "+output+"\n" || stderr != "" {
		t.Errorf("manifest output: exit %d, stdout %q, stderr %q", code, stdout, stderr)
	}
	data, err := os.ReadFile(output)
	if err != nil || string(data) != "ALPHA=<configured>\n" {
		t.Errorf("manifest file = %q, %v", data, err)
	}
	info, err := os.Stat(output)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Errorf("manifest mode = %04o, want 0600", info.Mode().Perm())
	}
}

func TestManifestHelpAndUsage(t *testing.T) {
	code, stdout, stderr := runStoreCapture(nil, "manifest", "--help")
	if code != exitOK || stderr != "" {
		t.Fatalf("manifest help: exit %d, stderr %q", code, stderr)
	}
	for _, want := range []string{"Usage:", "Examples:", "NAME=<configured>", "never appear"} {
		if !strings.Contains(stdout, want) {
			t.Errorf("manifest help missing %q", want)
		}
	}
	s, _ := newFakeStore(t)
	code, stdout, stderr = runStoreCapture(s, "manifest", "--bogus")
	if code != exitUsage || stdout != "" || !strings.Contains(stderr, "envctl manifest --help") {
		t.Errorf("manifest usage: exit %d, stdout %q, stderr %q", code, stdout, stderr)
	}
}

func TestAttendedManifestWriteReceipt(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	s, _ := newFakeStore(t)
	if err := s.Set("ALPHA", "synthetic-alpha"); err != nil {
		t.Fatal(err)
	}
	output := filepath.Join(t.TempDir(), "manifest")
	code, stdout, stderr := runStoreCapture(s, "--tui", "manifest", "--output", output)
	if code != exitOK || stderr != "" || !strings.Contains(stdout, "✓ Saved a list of 1 name, without any values.\n    File:") {
		t.Errorf("manifest receipt: exit %d, stdout %q, stderr %q", code, stdout, stderr)
	}
	if data, err := os.ReadFile(output); err != nil || string(data) != "ALPHA=<configured>\n" {
		t.Errorf("manifest contents changed: %q, %v", data, err)
	}
	code, stdout, stderr = runStoreCapture(s, "--tui", "manifest", "--help")
	if code != exitOK || stderr != "" || strings.Contains(stdout, "manifest: N names -> PATH") || !strings.Contains(strings.Join(strings.Fields(stdout), " "), "shows where the file was saved") {
		t.Errorf("manifest help: exit %d, stdout %q, stderr %q", code, stdout, stderr)
	}
}

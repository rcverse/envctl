package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const staleBackupNote = "note: backup does not cover the current name-and-policy set — run: envctl backup\n"

func TestBackupFreshnessNotesStaleAfterPolicyMutation(t *testing.T) {
	s, _ := newFakeStore(t)
	if err := s.Set("ALPHA", "synthetic-alpha"); err != nil {
		t.Fatal(err)
	}
	if err := s.Set("BETA", "synthetic-beta"); err != nil {
		t.Fatal(err)
	}
	stamp := "2026-12-10T14:30:00Z 635abcf1d09346e230d64d3cd05ba9817711d9fd8ce0252b6234c5fb8200823a\n"
	if err := os.WriteFile(filepath.Join(s.Dir, "backup-stamp"), []byte(stamp), 0o600); err != nil {
		t.Fatal(err)
	}
	code, stdout, stderr := runStoreCapture(s, "hide", "ALPHA")
	if code != exitOK || stdout != "ALPHA hidden\n" || stderr != staleBackupNote {
		t.Errorf("stale policy mutation: exit %d, stdout %q, stderr %q", code, stdout, stderr)
	}
}

func TestAttendedBackupFreshnessWarning(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	s, _ := newFakeStore(t)
	if err := s.Set("ALPHA", "synthetic-alpha"); err != nil {
		t.Fatal(err)
	}
	stamp := "2026-12-10T14:30:00Z 635abcf1d09346e230d64d3cd05ba9817711d9fd8ce0252b6234c5fb8200823a\n"
	if err := os.WriteFile(filepath.Join(s.Dir, "backup-stamp"), []byte(stamp), 0o600); err != nil {
		t.Fatal(err)
	}
	code, stdout, stderr := runStoreCapture(s, "--tui", "hide", "ALPHA")
	if code != exitOK || !strings.Contains(stdout, "ALPHA is hidden from shell export.") ||
		!strings.Contains(stderr, "⚠ Backup coverage differs from the current credential list or its shell-export settings.\n    Create a backup with: envctl backup\n") {
		t.Errorf("attended policy mutation: exit %d, stdout %q, stderr %q", code, stdout, stderr)
	}
}

func TestBackupFreshnessRotationUnderSamePolicyStaysQuiet(t *testing.T) {
	s, _ := newFakeStore(t)
	if err := s.Set("ALPHA", "synthetic-before"); err != nil {
		t.Fatal(err)
	}
	stamp := "2026-12-10T14:30:00Z 635abcf1d09346e230d64d3cd05ba9817711d9fd8ce0252b6234c5fb8200823a\n"
	if err := os.WriteFile(filepath.Join(s.Dir, "backup-stamp"), []byte(stamp), 0o600); err != nil {
		t.Fatal(err)
	}
	launcher := &syntheticLauncher{stdin: "synthetic-after\nsynthetic-after\n"}
	var stdout, stderr strings.Builder
	code := runStoreEntry(s, testEntry(launcher), []string{"ask", "ALPHA"}, &stdout, &stderr)
	if code != exitOK || stdout.String() != "ALPHA rotated\n" || stderr.String() != "" {
		t.Errorf("value rotation: exit %d, stdout %q, stderr %q", code, stdout.String(), stderr.String())
	}
}

func TestBackupFreshnessNewNameNotesStale(t *testing.T) {
	s, _ := newFakeStore(t)
	if err := s.Set("ALPHA", "synthetic-alpha"); err != nil {
		t.Fatal(err)
	}
	stamp := "2026-12-10T14:30:00Z 635abcf1d09346e230d64d3cd05ba9817711d9fd8ce0252b6234c5fb8200823a\n"
	if err := os.WriteFile(filepath.Join(s.Dir, "backup-stamp"), []byte(stamp), 0o600); err != nil {
		t.Fatal(err)
	}
	launcher := &syntheticLauncher{stdin: "synthetic-beta\nsynthetic-beta\n"}
	var stdout, stderr strings.Builder
	code := runStoreEntry(s, testEntry(launcher), []string{"set", "BETA"}, &stdout, &stderr)
	if code != exitOK || stdout.String() != "BETA set\n" || stderr.String() != staleBackupNote {
		t.Errorf("new name: exit %d, stdout %q, stderr %q", code, stdout.String(), stderr.String())
	}
}

func TestBackupFreshnessRemovalNotesStale(t *testing.T) {
	s, _ := newFakeStore(t)
	for _, name := range []string{"ALPHA", "BETA"} {
		if err := s.Set(name, "synthetic-"+name); err != nil {
			t.Fatal(err)
		}
	}
	stamp := "2026-12-10T14:30:00Z 1cf28136d7f76eca7f4989ee02983f3bdb01d01c01bb4a5a5545226bb61f1d6e\n"
	if err := os.WriteFile(filepath.Join(s.Dir, "backup-stamp"), []byte(stamp), 0o600); err != nil {
		t.Fatal(err)
	}
	code, stdout, stderr := runStoreCapture(s, "--no-interaction", "remove", "BETA", "--yes")
	if code != exitOK || stdout != "BETA removed\n" || stderr != staleBackupNote {
		t.Errorf("removal: exit %d, stdout %q, stderr %q", code, stdout, stderr)
	}
}

func TestBackupFreshnessMalformedStampAndFailureStayQuiet(t *testing.T) {
	s, _ := newFakeStore(t)
	if err := s.Set("ALPHA", "synthetic-alpha"); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(s.Dir, "backup-stamp"), []byte("malformed stamp"), 0o600); err != nil {
		t.Fatal(err)
	}
	code, _, stderr := runStoreCapture(s, "hide", "ALPHA")
	if code != exitOK || stderr != "" {
		t.Errorf("malformed stamp mutation: exit %d, stderr %q", code, stderr)
	}
	code, _, stderr = runStoreCapture(s, "hide", "MISSING")
	if code != exitUsage || strings.Contains(stderr, staleBackupNote) {
		t.Errorf("failed mutation: exit %d, stderr %q", code, stderr)
	}
}

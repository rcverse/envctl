package cli

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"filippo.io/age"
	"github.com/rcverse/envctl/internal/archive"
	"github.com/rcverse/envctl/internal/store"
)

func TestBackupRecipientCommand(t *testing.T) {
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
	identity, err := age.GenerateX25519Identity()
	if err != nil {
		t.Fatal(err)
	}
	output := filepath.Join(t.TempDir(), "archive.age")
	code, stdout, stderr := runStoreCapture(s, "--no-interaction", "backup", "--output", output, "--recipient", identity.Recipient().String())
	wantReceipt := "backup: " + output + " (2 names, service: envctl-test)\n"
	if code != exitOK || stdout != wantReceipt || stderr != "" {
		t.Fatalf("backup: exit %d, stdout %q, stderr %q", code, stdout, stderr)
	}
	info, err := os.Stat(output)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Errorf("archive mode = %04o, want 0600", info.Mode().Perm())
	}
	ciphertext, err := os.ReadFile(output)
	if err != nil {
		t.Fatal(err)
	}
	plaintext, err := archive.Decrypt(ciphertext, identity)
	if err != nil {
		t.Fatal(err)
	}
	archive, err := decodeArchive(plaintext)
	if err != nil {
		t.Fatal(err)
	}
	if archive.created.IsZero() || len(archive.records) != 2 {
		t.Fatalf("archive metadata: created %v, %d records", archive.created, len(archive.records))
	}
	if archive.records[0].name != "ALPHA" || archive.records[0].policy != store.Export || archive.records[0].value != "synthetic-alpha" ||
		archive.records[1].name != "ZEBRA" || archive.records[1].policy != store.Hidden || archive.records[1].value != "synthetic-zebra" {
		t.Error("backup did not preserve sorted names, policies and values")
	}
	stampInfo, err := os.Stat(filepath.Join(s.Dir, "backup-stamp"))
	if err != nil {
		t.Fatal(err)
	}
	if stampInfo.Mode().Perm() != 0o600 {
		t.Errorf("stamp mode = %04o, want 0600", stampInfo.Mode().Perm())
	}
	stamp, err := os.ReadFile(filepath.Join(s.Dir, "backup-stamp"))
	if err != nil {
		t.Fatal(err)
	}
	fields := strings.Fields(string(stamp))
	if len(fields) != 2 || fields[1] != "030db601d23940c9cf583c5095c23ea3390f3d255fb35d34c6b35fc31743a915" {
		t.Errorf("stamp fields = %v", fields)
	}
	if _, err := time.Parse(time.RFC3339, fields[0]); err != nil {
		t.Errorf("stamp timestamp: %v", err)
	}
}

func TestBackupSubsetAndDefaultOutput(t *testing.T) {
	s, _ := newFakeStore(t)
	if err := s.Set("ALPHA", "synthetic-alpha"); err != nil {
		t.Fatal(err)
	}
	if err := s.Set("ZEBRA", "synthetic-zebra"); err != nil {
		t.Fatal(err)
	}
	identity, err := age.GenerateX25519Identity()
	if err != nil {
		t.Fatal(err)
	}
	created := time.Date(2026, time.December, 10, 14, 30, 0, 0, time.UTC)
	originalNow := backupNow
	backupNow = func() time.Time { return created }
	defer func() { backupNow = originalNow }()
	home := t.TempDir()
	t.Setenv("HOME", home)
	code, stdout, stderr := runStoreCapture(s, "--no-interaction", "backup", "--only", "ALPHA", "--recipient", identity.Recipient().String())
	output := filepath.Join(home, "Documents", "envctl-backup-20261210-143000.age")
	wantReceipt := "backup: " + output + " (1 names, service: envctl-test)\n"
	if code != exitOK || stdout != wantReceipt || stderr != "" {
		t.Fatalf("subset backup: exit %d, stdout %q, stderr %q", code, stdout, stderr)
	}
	ciphertext, err := os.ReadFile(output)
	if err != nil {
		t.Fatal(err)
	}
	plaintext, err := archive.Decrypt(ciphertext, identity)
	if err != nil {
		t.Fatal(err)
	}
	archive, err := decodeArchive(plaintext)
	if err != nil {
		t.Fatal(err)
	}
	if !archive.created.Equal(created) || len(archive.records) != 1 || archive.records[0].name != "ALPHA" {
		t.Error("subset archive has the wrong timestamp or coverage")
	}
	stamp, err := os.ReadFile(filepath.Join(s.Dir, "backup-stamp"))
	if err != nil {
		t.Fatal(err)
	}
	wantStamp := "2026-12-10T14:30:00Z 635abcf1d09346e230d64d3cd05ba9817711d9fd8ce0252b6234c5fb8200823a\n"
	if string(stamp) != wantStamp {
		t.Errorf("stamp = %q, want %q", stamp, wantStamp)
	}
}

func TestBackupValidationWritesNothing(t *testing.T) {
	identity, err := age.GenerateX25519Identity()
	if err != nil {
		t.Fatal(err)
	}
	recipient := identity.Recipient().String()
	for _, tc := range []struct {
		label string
		args  func(string) []string
		empty bool
	}{
		{label: "unknown selection", args: func(out string) []string {
			return []string{"backup", "--output", out, "--only", "MISSING", "--recipient", recipient}
		}},
		{label: "malformed recipient", args: func(out string) []string { return []string{"backup", "--output", out, "--recipient", "invalid"} }},
		{label: "unknown option", args: func(out string) []string { return []string{"backup", "--output", out, "--bogus"} }},
		{label: "duplicate output", args: func(out string) []string {
			return []string{"backup", "--output", out, "--output", out, "--recipient", recipient}
		}},
		{label: "passphrase without interaction", args: func(out string) []string { return []string{"--no-interaction", "backup", "--output", out} }},
		{label: "empty index", empty: true, args: func(out string) []string {
			return []string{"--no-interaction", "backup", "--output", out, "--recipient", recipient}
		}},
	} {
		t.Run(tc.label, func(t *testing.T) {
			s, _ := newFakeStore(t)
			if !tc.empty {
				if err := s.Set("ALPHA", "synthetic-alpha"); err != nil {
					t.Fatal(err)
				}
			}
			t.Setenv("FAKE_SECURITY_EXIT_FIND", "1")
			output := filepath.Join(t.TempDir(), "archive.age")
			code, stdout, stderr := runStoreCapture(s, tc.args(output)...)
			if code != exitUsage || stdout != "" || stderr == "" {
				t.Errorf("invalid backup: exit %d, stdout %q, stderr %q", code, stdout, stderr)
			}
			if _, err := os.Stat(output); !errors.Is(err, os.ErrNotExist) {
				t.Error("invalid backup created an archive")
			}
			if _, err := os.Stat(filepath.Join(s.Dir, "backup-stamp")); !errors.Is(err, os.ErrNotExist) {
				t.Error("invalid backup created a stamp")
			}
		})
	}
}

func TestBackupReadFailurePreservesPreviousOutputAndStamp(t *testing.T) {
	s, _ := newFakeStore(t)
	if err := s.Set("ALPHA", "synthetic-alpha"); err != nil {
		t.Fatal(err)
	}
	identity, err := age.GenerateX25519Identity()
	if err != nil {
		t.Fatal(err)
	}
	output := filepath.Join(t.TempDir(), "archive.age")
	if err := os.WriteFile(output, []byte("previous archive"), 0o600); err != nil {
		t.Fatal(err)
	}
	stampPath := filepath.Join(s.Dir, "backup-stamp")
	if err := os.WriteFile(stampPath, []byte("previous stamp"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("FAKE_SECURITY_EXIT_FIND", "1")
	code, stdout, stderr := runStoreCapture(s, "--no-interaction", "backup", "--output", output, "--recipient", identity.Recipient().String())
	if code != exitSystem || stdout != "" || !strings.Contains(stderr, "ALPHA") {
		t.Errorf("read failure: exit %d, stdout %q, stderr %q", code, stdout, stderr)
	}
	if data, err := os.ReadFile(output); err != nil || string(data) != "previous archive" {
		t.Error("read failure replaced the previous archive")
	}
	if data, err := os.ReadFile(stampPath); err != nil || string(data) != "previous stamp" {
		t.Error("read failure replaced the previous stamp")
	}
}

func TestBackupOutputFailurePreservesStampAndRemovesTemporaryFiles(t *testing.T) {
	s, _ := newFakeStore(t)
	if err := s.Set("ALPHA", "synthetic-alpha"); err != nil {
		t.Fatal(err)
	}
	identity, err := age.GenerateX25519Identity()
	if err != nil {
		t.Fatal(err)
	}
	parent := t.TempDir()
	output := filepath.Join(parent, "archive.age")
	if err := os.Mkdir(output, 0o700); err != nil {
		t.Fatal(err)
	}
	stampPath := filepath.Join(s.Dir, "backup-stamp")
	if err := os.WriteFile(stampPath, []byte("previous stamp"), 0o600); err != nil {
		t.Fatal(err)
	}
	code, stdout, _ := runStoreCapture(s, "--no-interaction", "backup", "--output", output, "--recipient", identity.Recipient().String())
	if code != exitSystem || stdout != "" {
		t.Errorf("output failure: exit %d, stdout %q", code, stdout)
	}
	if data, err := os.ReadFile(stampPath); err != nil || string(data) != "previous stamp" {
		t.Error("output failure replaced the previous stamp")
	}
	entries, err := os.ReadDir(parent)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Name() != "archive.age" {
		t.Error("output failure left a temporary file")
	}
}

func TestBackupStampFailureNamesCompletedArchiveWithoutSuccess(t *testing.T) {
	s, _ := newFakeStore(t)
	if err := s.Set("ALPHA", "synthetic-alpha"); err != nil {
		t.Fatal(err)
	}
	identity, err := age.GenerateX25519Identity()
	if err != nil {
		t.Fatal(err)
	}
	output := filepath.Join(t.TempDir(), "archive.age")
	if err := os.Mkdir(filepath.Join(s.Dir, "backup-stamp"), 0o700); err != nil {
		t.Fatal(err)
	}
	code, stdout, stderr := runStoreCapture(s, "--no-interaction", "backup", "--output", output, "--recipient", identity.Recipient().String())
	if code != exitSystem || stdout != "" || !strings.Contains(stderr, output) || !strings.Contains(stderr, "stamp") {
		t.Errorf("stamp failure: exit %d, stdout %q, stderr %q", code, stdout, stderr)
	}
	ciphertext, err := os.ReadFile(output)
	if err != nil {
		t.Fatal("stamp failure did not leave the completed archive")
	}
	if bytes.Contains(ciphertext, []byte("synthetic-alpha")) {
		t.Error("completed archive contains plaintext")
	}
}

func TestAttendedBackupReceipt(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	s, _ := newFakeStore(t)
	if err := s.Set("ALPHA", "synthetic-alpha"); err != nil {
		t.Fatal(err)
	}
	identity, err := age.GenerateX25519Identity()
	if err != nil {
		t.Fatal(err)
	}
	output := filepath.Join(t.TempDir(), "archive.age")
	args := []string{"--tui", "--no-interaction", "backup", "--output", output, "--recipient", identity.Recipient().String()}
	code, stdout, stderr := runStoreCapture(s, args...)
	if code != exitOK || stderr != "" || !strings.Contains(stdout, "✓ Saved an encrypted backup of your one key.\n    File:") ||
		!strings.Contains(stdout, output+"\n    Keychain service:   envctl-test\n") {
		t.Errorf("full backup: exit %d, stdout %q, stderr %q", code, stdout, stderr)
	}
	code, stdout, stderr = runStoreCapture(s, append(args, "--only", "ALPHA")...)
	if code != exitOK || stderr != "" || !strings.Contains(stdout, "Saved an encrypted backup of the key you named.") {
		t.Errorf("selected backup: exit %d, stdout %q, stderr %q", code, stdout, stderr)
	}
	s.Dir = t.TempDir()
	if err := os.WriteFile(s.NamesPath(), []byte("envctl-index v1\nALPHA export\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(s.Dir, "backup-stamp"), 0o700); err != nil {
		t.Fatal(err)
	}
	code, _, stderr = runStoreCapture(s, args...)
	message := strings.Join(strings.Fields(stderr), " ")
	if code != exitSystem || !strings.Contains(stderr, output) ||
		!strings.Contains(message, "✗ The backup is saved at") || !strings.Contains(message, "envctl could not note what it covers.") {
		t.Errorf("coverage failure: exit %d, stderr %q", code, stderr)
	}
}

func TestStoreSnapshotWaitsForWriter(t *testing.T) {
	s, _ := newFakeStore(t)
	if err := s.Set("ALPHA", "synthetic-alpha"); err != nil {
		t.Fatal(err)
	}
	release, err := s.LockIndex(syscall.LOCK_EX)
	if err != nil {
		t.Fatal(err)
	}
	type result struct {
		records []archiveRecord
		err     error
	}
	finished := make(chan result, 1)
	go func() {
		records, err := archiveSnapshot(s, nil)
		finished <- result{records: records, err: err}
	}()
	select {
	case result := <-finished:
		t.Fatalf("snapshot completed while a writer held the lock: %v", result.err)
	case <-time.After(200 * time.Millisecond):
	}
	release.Close()
	snapshot := <-finished
	if snapshot.err != nil || len(snapshot.records) != 1 || snapshot.records[0].value != "synthetic-alpha" {
		t.Errorf("snapshot after writer: %d records, %v", len(snapshot.records), snapshot.err)
	}
}

// A post-quantum recipient from today's age-keygen backs up, and its identity file restores the
// archive; naming both kinds in one backup is refused before anything is written.
func TestBackupPostQuantumRecipient(t *testing.T) {
	s, _ := newFakeStore(t)
	if err := s.Set("ALPHA", "synthetic-alpha"); err != nil {
		t.Fatal(err)
	}
	pq, err := age.GenerateHybridIdentity()
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	output := filepath.Join(dir, "pq.age")
	code, _, stderr := runStoreCapture(s, "--no-interaction", "backup", "--output", output, "--recipient", pq.Recipient().String())
	if code != exitOK || stderr != "" {
		t.Fatalf("post-quantum backup: exit %d, stderr %q", code, stderr)
	}
	identityPath := filepath.Join(dir, "pq.key")
	if err := os.WriteFile(identityPath, []byte(pq.String()+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	code, stdout, stderr := runStoreCapture(s, "--no-interaction", "restore", output, "--dry-run", "--identity", identityPath, "--yes")
	if code != exitOK || !strings.Contains(stdout, "skip=1") {
		t.Fatalf("post-quantum restore dry run: exit %d, stdout %q, stderr %q", code, stdout, stderr)
	}
	stateDir := filepath.Join(dir, "load-state")
	t.Setenv("ENVCTL_DIR", stateDir)
	code, stdout, stderr = runCapture("--no-interaction", "load", "--identity", identityPath, output)
	if code != exitOK || stdout != "export ALPHA='synthetic-alpha'\n" || stderr != "" {
		t.Errorf("post-quantum load: exit %d, stdout bytes %d, stderr %q", code, len(stdout), stderr)
	}
	if _, err := os.Stat(stateDir); !os.IsNotExist(err) {
		t.Error("post-quantum load created envctl state")
	}

	classic, err := age.GenerateX25519Identity()
	if err != nil {
		t.Fatal(err)
	}
	// A sentinel stamp no backup would write, so any rewrite shows, even within the same second.
	stamp := filepath.Join(s.Dir, "backup-stamp")
	before := []byte("sentinel-stamp\n")
	if err := os.WriteFile(stamp, before, 0o600); err != nil {
		t.Fatal(err)
	}
	mixed := filepath.Join(dir, "mixed.age")
	code, stdout, stderr = runStoreCapture(s, "--no-interaction", "backup", "--output", mixed,
		"--recipient", pq.Recipient().String(), "--recipient", classic.Recipient().String())
	if code != exitUsage || stdout != "" || !strings.Contains(stderr, "cannot be mixed") {
		t.Errorf("mixed recipients: exit %d, stdout %q, stderr %q", code, stdout, stderr)
	}
	if _, err := os.Stat(mixed); !os.IsNotExist(err) {
		t.Error("mixed recipients wrote an archive")
	}
	after, err := os.ReadFile(stamp)
	if err != nil || !bytes.Equal(before, after) {
		t.Errorf("mixed recipients changed the backup stamp (read error %v)", err)
	}
}

package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"filippo.io/age"
	"github.com/rcverse/envctl/internal/store"
)

// backedUp saves ALPHA and BETA and backs both up to an archive that identity opens.
func backedUp(t *testing.T) (s *store.Store, archive, identity string) {
	t.Helper()
	s, _ = newFakeStore(t)
	for _, name := range []string{"ALPHA", "BETA"} {
		if err := s.Set(name, "synthetic-before-"+name); err != nil {
			t.Fatal(err)
		}
	}
	key, err := age.GenerateX25519Identity()
	if err != nil {
		t.Fatal(err)
	}
	archive, identity = filepath.Join(t.TempDir(), "keys.age"), filepath.Join(t.TempDir(), "identity")
	if err := os.WriteFile(identity, []byte(key.String()+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if code, _, stderr := runStoreCapture(s, "backup", "--recipient", key.Recipient().String(), "--output", archive); code != exitOK {
		t.Fatalf("backup: exit %d, stderr %q", code, stderr)
	}
	wantCovered(t, s, "after a backup")
	return s, archive, identity
}

func doctorBackupLine(t *testing.T, s *store.Store) string {
	t.Helper()
	_, stdout, _ := runStoreCapture(s, "doctor")
	for line := range strings.Lines(stdout) {
		if strings.Contains(line, "backup") {
			return strings.TrimSpace(line)
		}
	}
	t.Fatalf("doctor says nothing about the backup:\n%s", stdout)
	return ""
}

func wantCovered(t *testing.T, s *store.Store, when string) {
	t.Helper()
	if line := doctorBackupLine(t, s); !strings.HasPrefix(line, "ok: backup covers") {
		t.Errorf("%s: %q, want a covered backup", when, line)
	}
}

func wantOlder(t *testing.T, s *store.Store, when, names string) {
	t.Helper()
	if line, want := doctorBackupLine(t, s), "warn: backup holds an older value for "+names+" — run: envctl backup"; line != want {
		t.Errorf("%s: %q, want %q", when, line, want)
	}
}

func TestReplacedValueMakesTheBackupOutOfDate(t *testing.T) {
	s, _, _ := backedUp(t)
	launcher := &syntheticLauncher{stdin: "synthetic-after\n\n"}
	var stdout, stderr strings.Builder
	code := runStoreEntry(s, testEntry(launcher), []string{"ask", "ALPHA"}, &stdout, &stderr)
	if code != exitOK || stdout.String() != "ALPHA rotated\n" ||
		stderr.String() != "note: backup holds an older value for ALPHA — run: envctl backup\n" {
		t.Errorf("exit %d, stdout %q, stderr %q", code, stdout.String(), stderr.String())
	}
	wantOlder(t, s, "after ask", "ALPHA")
	if err := s.Set("BETA", "synthetic-after"); err != nil {
		t.Fatal(err)
	}
	wantOlder(t, s, "after a second key", "ALPHA, BETA")
	key, _ := age.GenerateX25519Identity()
	runStoreCapture(s, "backup", "--recipient", key.Recipient().String(), "--output", filepath.Join(t.TempDir(), "new.age"))
	wantCovered(t, s, "after a new backup")
}

func TestSameValueAgainKeepsTheBackup(t *testing.T) {
	s, _, _ := backedUp(t)
	if err := s.Set("ALPHA", "synthetic-before-ALPHA"); err != nil {
		t.Fatal(err)
	}
	wantCovered(t, s, "after saving the same value")
}

func TestKeyRemovedAndSavedAgainIsAChangedValue(t *testing.T) {
	s, _, _ := backedUp(t)
	if err := s.Remove("ALPHA"); err != nil {
		t.Fatal(err)
	}
	if err := s.Set("ALPHA", "synthetic-after"); err != nil {
		t.Fatal(err)
	}
	wantOlder(t, s, "after remove and set", "ALPHA")
}

// The keys are read before the passphrase is typed or the file is written, so a value can change before the
// record of the backup is.
func TestValueChangedDuringABackupIsNotCovered(t *testing.T) {
	s, _, _ := backedUp(t)
	key, err := age.GenerateX25519Identity()
	if err != nil {
		t.Fatal(err)
	}
	clock := backupNow
	t.Cleanup(func() { backupNow, backupSnapshot = clock, archiveSnapshot })
	backupSnapshot = func(s *store.Store, only []string) ([]archiveRecord, error) {
		records, err := archiveSnapshot(s, only)
		if err == nil {
			err = s.Set("ALPHA", "synthetic-after")
		}
		return records, err
	}
	output := filepath.Join(t.TempDir(), "new.age")
	if code, _, stderr := runStoreCapture(s, "backup", "--recipient", key.Recipient().String(), "--output", output); code != exitOK {
		t.Fatalf("backup: exit %d, stderr %q", code, stderr)
	}
	wantOlder(t, s, "after a change during the backup", "ALPHA")
}

// envctl can be killed at any moment. When the Keychain has another value, the change is on record.
func TestChangeIsNotedBeforeTheKeychainHasIt(t *testing.T) {
	s, _, _ := backedUp(t)
	t.Setenv("FAKE_SECURITY_PAUSE_ADD", "1")
	saved := make(chan error, 1)
	go func() { saved <- s.Set("ALPHA", "synthetic-after") }()
	keychain := os.Getenv("FAKE_SECURITY_DIR")
	for deadline := time.Now().Add(3 * time.Second); ; time.Sleep(5 * time.Millisecond) {
		if _, err := os.Stat(filepath.Join(keychain, "mutation-ready")); err == nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("the write never began")
		}
	}
	changes, err := s.ValueChanges()
	if _, noted := changes["ALPHA"]; err != nil || !noted {
		t.Errorf("while the Keychain is written, the record holds %v, %v", changes, err)
	}
	if err := os.WriteFile(filepath.Join(keychain, "mutation-release"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := <-saved; err != nil {
		t.Fatal(err)
	}
}

func TestBackupFromAClockThatWasAhead(t *testing.T) {
	s, _, identity := backedUp(t)
	clock := backupNow
	t.Cleanup(func() { backupNow = clock })
	backupNow = func() time.Time { return time.Now().Add(10 * time.Minute) }
	data, err := os.ReadFile(identity)
	if err != nil {
		t.Fatal(err)
	}
	key, err := age.ParseX25519Identity(strings.TrimSpace(string(data)))
	if err != nil {
		t.Fatal(err)
	}
	ahead := filepath.Join(t.TempDir(), "ahead.age")
	runStoreCapture(s, "backup", "--recipient", key.Recipient().String(), "--output", ahead)
	if code, _, stderr := runStoreCapture(s, "restore", ahead, "--identity", identity, "--yes"); code != exitOK {
		t.Fatalf("restore: exit %d, stderr %q", code, stderr)
	}
	if err := s.Set("ALPHA", "synthetic-after"); err != nil {
		t.Fatal(err)
	}
	wantOlder(t, s, "after restoring a backup from the future", "ALPHA")
}

func TestRestoreSettlesWhichValuesTheBackupHolds(t *testing.T) {
	s, archive, identity := backedUp(t)
	for _, name := range []string{"ALPHA", "BETA"} {
		if err := s.Set(name, "synthetic-after-"+name); err != nil {
			t.Fatal(err)
		}
	}
	code, _, stderr := runStoreCapture(s, "restore", archive, "--identity", identity, "--overwrite", "ALPHA", "--keep", "BETA", "--yes")
	if code != exitOK {
		t.Fatalf("restore: exit %d, stderr %q", code, stderr)
	}
	wantOlder(t, s, "with BETA kept", "BETA")
	if code, _, stderr = runStoreCapture(s, "restore", archive, "--identity", identity, "--overwrite", "--yes"); code != exitOK {
		t.Fatalf("restore: exit %d, stderr %q", code, stderr)
	}
	wantCovered(t, s, "with every value the backup's")
}

// The write reaches the Keychain, and reading it back to check fails: the value may be another one.
func TestFailedRestoreNotesTheValueItMayHaveChanged(t *testing.T) {
	s, archive, identity := backedUp(t)
	if err := s.Set("ALPHA", "synthetic-newer"); err != nil {
		t.Fatal(err)
	}
	key, _ := age.GenerateX25519Identity()
	runStoreCapture(s, "backup", "--recipient", key.Recipient().String(), "--output", filepath.Join(t.TempDir(), "new.age"))
	wantCovered(t, s, "after a new backup")
	t.Setenv("FAKE_SECURITY_MANGLE_ADD", "1")
	if code, _, _ := runStoreCapture(s, "restore", archive, "--identity", identity, "--overwrite", "--yes"); code != exitSystem {
		t.Fatalf("restore: exit %d, want a failure", code)
	}
	wantOlder(t, s, "after a restore that failed", "ALPHA")
}

func TestDamagedChangeRecordTrustsNoBackup(t *testing.T) {
	s, _, _ := backedUp(t)
	if err := os.WriteFile(filepath.Join(s.Dir, "value-changes"), []byte("nonsense\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if line := doctorBackupLine(t, s); line != "warn: backup stamp is unreadable or malformed; run: envctl backup" {
		t.Errorf("damaged record: %q", line)
	}
	if err := s.Set("ALPHA", "synthetic-after"); err != nil {
		t.Fatal(err)
	}
	wantOlder(t, s, "after the next save", "ALPHA, BETA")
	if err := os.WriteFile(filepath.Join(s.Dir, "value-changes"), []byte("nonsense\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	key, _ := age.GenerateX25519Identity()
	runStoreCapture(s, "backup", "--recipient", key.Recipient().String(), "--output", filepath.Join(t.TempDir(), "new.age"))
	wantCovered(t, s, "after the backup that doctor asks for")
}

// 0.7.0 wrote whole seconds and kept no record of changes.
func TestBackupRecordFrom070IsRead(t *testing.T) {
	s, _, _ := backedUp(t)
	if err := os.Remove(filepath.Join(s.Dir, "value-changes")); err != nil {
		t.Fatal(err)
	}
	stamp, err := os.ReadFile(filepath.Join(s.Dir, "backup-stamp"))
	if err != nil {
		t.Fatal(err)
	}
	old := "2026-12-10T14:30:00Z " + strings.Fields(string(stamp))[1] + "\n"
	if err := os.WriteFile(filepath.Join(s.Dir, "backup-stamp"), []byte(old), 0o600); err != nil {
		t.Fatal(err)
	}
	wantCovered(t, s, "with 0.7.0's record")
	if err := s.Set("BETA", "synthetic-after"); err != nil {
		t.Fatal(err)
	}
	wantOlder(t, s, "after a change", "BETA")
}

func TestStateFilesHoldNoValues(t *testing.T) {
	s, _, _ := backedUp(t)
	if err := s.Set("ALPHA", "synthetic-after"); err != nil {
		t.Fatal(err)
	}
	entries, err := os.ReadDir(s.Dir)
	if err != nil {
		t.Fatal(err)
	}
	seen := ""
	for _, entry := range entries {
		data, err := os.ReadFile(filepath.Join(s.Dir, entry.Name()))
		if err != nil {
			t.Fatal(err)
		}
		if info, _ := entry.Info(); info.Mode().Perm() != 0o600 {
			t.Errorf("%s has mode %v", entry.Name(), info.Mode())
		}
		if strings.Contains(string(data), "synthetic") {
			t.Errorf("%s holds a value", entry.Name())
		}
		seen += entry.Name() + " "
	}
	if seen != ".index-lock backup-stamp names value-changes " {
		t.Errorf("state files are %s", seen)
	}
}

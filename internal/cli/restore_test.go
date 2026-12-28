package cli

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"filippo.io/age"
	"github.com/rcverse/envctl/internal/archive"
	"github.com/rcverse/envctl/internal/exit"
	"github.com/rcverse/envctl/internal/render"
	"github.com/rcverse/envctl/internal/store"
)

func TestRestorePlanClassifiesCurrentState(t *testing.T) {
	s, _ := newFakeStore(t)
	for _, item := range []struct {
		name  string
		value string
	}{
		{name: "SAME", value: "synthetic-same"},
		{name: "ORPHAN_IDENTICAL", value: "synthetic-orphan"},
		{name: "VALUE", value: "synthetic-current"},
		{name: "POLICY", value: "synthetic-policy"},
		{name: "ABSENT", value: "synthetic-absent"},
	} {
		if err := s.Set(item.name, item.value); err != nil {
			t.Fatal(err)
		}
	}
	index := "envctl-index v1\n" +
		"ABSENT export\n" +
		"POLICY hidden\n" +
		"SAME export\n" +
		"VALUE export\n"
	if err := os.WriteFile(filepath.Join(s.Dir, "names"), []byte(index), 0o600); err != nil {
		t.Fatal(err)
	}
	archive := decodedArchive{records: []archiveRecord{
		{name: "VALUE", policy: store.Export, value: "synthetic-archived"},
		{name: "ADD", policy: store.Hidden, value: "synthetic-add"},
		{name: "POLICY", policy: store.Export, value: "synthetic-policy"},
		{name: "SAME", policy: store.Export, value: "synthetic-same"},
		{name: "ORPHAN_IDENTICAL", policy: store.Hidden, value: "synthetic-orphan"},
	}}
	plan, err := planRestore(s, archive.records)
	if err != nil {
		t.Fatal(err)
	}
	defer plan.lock.Close()
	if len(plan.items) != 5 {
		t.Fatalf("plan has %d items, want 5", len(plan.items))
	}
	want := map[string]restoreAction{
		"ADD":              restoreAdd,
		"SAME":             restoreSkip,
		"ORPHAN_IDENTICAL": restoreSkip,
		"VALUE":            restoreConflict,
		"POLICY":           restoreConflict,
	}
	for _, item := range plan.items {
		if item.action != want[item.record.name] {
			t.Errorf("%s action = %s, want %s", item.record.name, item.action, want[item.record.name])
		}
	}
	if plan.items[0].record.name != "ADD" || plan.items[4].record.name != "VALUE" {
		t.Error("restore plan is not sorted by name")
	}
	data, err := os.ReadFile(filepath.Join(s.Dir, "names"))
	if err != nil || string(data) != index {
		t.Error("planning changed the names index")
	}
}

func TestRestorePlanReadFailureDoesNotClaimAbsent(t *testing.T) {
	s, _ := newFakeStore(t)
	if err := s.Set("ALPHA", "synthetic-alpha"); err != nil {
		t.Fatal(err)
	}
	t.Setenv("FAKE_SECURITY_EXIT_FIND", "1")
	plan, err := planRestore(s, []archiveRecord{{name: "ALPHA", policy: store.Export, value: "synthetic-archived"}})
	if err == nil || plan != nil {
		t.Fatal("read failure produced a restore plan")
	}
	var ce *exit.Error
	if !errors.As(err, &ce) || ce.Code != exitSystem || !strings.Contains(err.Error(), "ALPHA") {
		t.Errorf("read failure = %v, want exit 2 naming ALPHA", err)
	}
}

func TestRestorePlanLocksOutMutation(t *testing.T) {
	s, _ := newFakeStore(t)
	if err := s.Set("ALPHA", "synthetic-alpha"); err != nil {
		t.Fatal(err)
	}
	plan, err := planRestore(s, []archiveRecord{{name: "ALPHA", policy: store.Export, value: "synthetic-alpha"}})
	if err != nil {
		t.Fatal(err)
	}
	finished := make(chan error, 1)
	go func() {
		finished <- s.Set("MUTATION", "synthetic-mutation")
	}()
	select {
	case err := <-finished:
		t.Fatalf("mutation completed while restore held its snapshot: %v", err)
	case <-time.After(200 * time.Millisecond):
	}
	plan.lock.Close()
	if err := <-finished; err != nil {
		t.Fatalf("mutation after restore snapshot release: %v", err)
	}
}

func TestRestorePlanCommandDryRunV1(t *testing.T) {
	s, _ := newFakeStore(t)
	identity, err := age.GenerateX25519Identity()
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	identityPath := filepath.Join(dir, "identity.txt")
	if err := os.WriteFile(identityPath, []byte(identity.String()+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	plaintext := []byte("envctl-backup v1\nALPHA c3ludGhldGljLWFscGhh\n")
	ciphertext, err := archive.Encrypt(plaintext, identity.Recipient())
	if err != nil {
		t.Fatal(err)
	}
	archivePath := filepath.Join(dir, "v1.age")
	if err := os.WriteFile(archivePath, ciphertext, 0o600); err != nil {
		t.Fatal(err)
	}
	code, stdout, stderr := runStoreCapture(s, "restore", "--identity", identityPath, "--dry-run", archivePath)
	want := "plan (service: envctl-test): add=1 skip=0 overwrite=0 keep=0 conflict=0\n  add: ALPHA\n"
	if code != exitOK || stdout != want || stderr != "" {
		t.Errorf("dry-run restore: exit %d, stdout %q, stderr %q", code, stdout, stderr)
	}
	if _, err := s.Get("ALPHA"); !errors.Is(err, store.ErrNotFound) {
		t.Error("dry-run restore wrote a credential")
	}
	if names, err := s.Names(); err != nil || len(names) != 0 {
		t.Error("dry-run restore wrote the index")
	}
}

func writeRestoreArchive(t *testing.T, records []archiveRecord) (identityPath, archivePath string) {
	t.Helper()
	identity, err := age.GenerateX25519Identity()
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	identityPath = filepath.Join(dir, "identity.txt")
	if err := os.WriteFile(identityPath, []byte(identity.String()+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	plaintext, err := encodeArchive(records, time.Date(2026, time.December, 10, 14, 30, 0, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	ciphertext, err := archive.Encrypt(plaintext, identity.Recipient())
	if err != nil {
		t.Fatal(err)
	}
	archivePath = filepath.Join(dir, "archive.age")
	if err := os.WriteFile(archivePath, ciphertext, 0o600); err != nil {
		t.Fatal(err)
	}
	return identityPath, archivePath
}

func TestRestoreResolutionNamedFlagsDryRun(t *testing.T) {
	s, _ := newFakeStore(t)
	for _, item := range []struct {
		name  string
		value string
	}{
		{name: "SKIP", value: "synthetic-skip"},
		{name: "OVER", value: "synthetic-current"},
		{name: "KEEP", value: "synthetic-keep"},
	} {
		if err := s.Set(item.name, item.value); err != nil {
			t.Fatal(err)
		}
	}
	identityPath, archivePath := writeRestoreArchive(t, []archiveRecord{
		{name: "ADD", policy: store.Hidden, value: "synthetic-add"},
		{name: "SKIP", policy: store.Export, value: "synthetic-skip"},
		{name: "OVER", policy: store.Export, value: "synthetic-archived"},
		{name: "KEEP", policy: store.Hidden, value: "synthetic-keep"},
	})
	code, stdout, stderr := runStoreCapture(s, "restore", "--identity", identityPath, "--dry-run", "--overwrite", "OVER", "--keep", "KEEP", archivePath)
	want := "plan (service: envctl-test): add=1 skip=1 overwrite=1 keep=1 conflict=0\n" +
		"  add: ADD\n" +
		"  skip (identical): SKIP\n" +
		"  overwrite: OVER\n" +
		"  keep: KEEP\n"
	if code != exitOK || stdout != want || stderr != "" {
		t.Errorf("resolved dry run: exit %d, stdout %q, stderr %q", code, stdout, stderr)
	}
	if value, err := s.Get("OVER"); err != nil || value != "synthetic-current" {
		t.Error("resolved dry run changed a conflicting value")
	}
	index, err := s.ReadIndex()
	if err != nil || index["KEEP"] != store.Export {
		t.Error("resolved dry run changed a conflicting policy")
	}
}

func TestRestoreResolutionBareOverwrite(t *testing.T) {
	s, _ := newFakeStore(t)
	if err := s.Set("FIRST", "synthetic-first-current"); err != nil {
		t.Fatal(err)
	}
	if err := s.Set("SECOND", "synthetic-second-current"); err != nil {
		t.Fatal(err)
	}
	identityPath, archivePath := writeRestoreArchive(t, []archiveRecord{
		{name: "FIRST", policy: store.Export, value: "synthetic-first-archive"},
		{name: "SECOND", policy: store.Hidden, value: "synthetic-second-archive"},
	})
	code, stdout, stderr := runStoreCapture(s, "restore", "--identity", identityPath, "--dry-run", archivePath, "--overwrite")
	want := "plan (service: envctl-test): add=0 skip=0 overwrite=2 keep=0 conflict=0\n" +
		"  overwrite: FIRST, SECOND\n"
	if code != exitOK || stdout != want || stderr != "" {
		t.Errorf("bare overwrite: exit %d, stdout %q, stderr %q", code, stdout, stderr)
	}
}

func TestRestorePlanOutputUnresolvedConflict(t *testing.T) {
	s, _ := newFakeStore(t)
	if err := s.Set("ALPHA", "synthetic-current"); err != nil {
		t.Fatal(err)
	}
	identityPath, archivePath := writeRestoreArchive(t, []archiveRecord{
		{name: "ALPHA", policy: store.Export, value: "synthetic-archive"},
		{name: "BETA", policy: store.Export, value: "synthetic-beta"},
	})
	code, stdout, stderr := runStoreCapture(s, "restore", "--identity", identityPath, "--dry-run", archivePath)
	want := "plan (service: envctl-test): add=1 skip=0 overwrite=0 keep=0 conflict=1\n" +
		"  add: BETA\n" +
		"  conflict: ALPHA\n" +
		"envctl: unresolved restore conflicts: ALPHA\n"
	if code != exitUsage || stdout != "" || stderr != want {
		t.Errorf("unresolved dry run: exit %d, stdout %q, stderr %q", code, stdout, stderr)
	}
	if value, err := s.Get("ALPHA"); err != nil || value != "synthetic-current" {
		t.Error("unresolved dry run changed current state")
	}
	if _, err := s.Get("BETA"); !errors.Is(err, store.ErrNotFound) {
		t.Error("unresolved dry run added a credential")
	}
}

func TestAttendedRestorePlan(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	s, _ := newFakeStore(t)
	for _, name := range []string{"EXISTING", "UNLISTED", "MATCH"} {
		if err := s.Set(name, "synthetic-"+name); err != nil {
			t.Fatal(err)
		}
	}
	index := "envctl-index v1\nEXISTING export\nMATCH export\nMISSING export\n"
	if err := os.WriteFile(s.NamesPath(), []byte(index), 0o600); err != nil {
		t.Fatal(err)
	}
	identity, archive := writeRestoreArchive(t, []archiveRecord{
		{name: "EXISTING", policy: store.Hidden, value: "synthetic-EXISTING"},
		{name: "UNLISTED", policy: store.Hidden, value: "synthetic-UNLISTED"},
		{name: "MATCH", policy: store.Export, value: "synthetic-MATCH"},
		{name: "MISSING", policy: store.Hidden, value: "synthetic-MISSING"},
		{name: "NEW", policy: store.Export, value: "synthetic-NEW"},
	})
	code, stdout, stderr := runStoreCapture(s, "--tui", "restore", "--dry-run", "--identity", identity, archive)
	if code != exitUsage || stdout != "" {
		t.Fatalf("conflicted dry run: exit %d, stdout %q", code, stdout)
	}
	want := `✦ ENVCTL / RESTORE
  Preview a restore
  • 5 keys in this backup. 1 is new here, 1 is the same, 1 is different, 1 is
    missing its key here, 1 is here, but not listed by envctl.
    Keychain service: envctl-test

▤ In the backup
  MISSING    ◇ Command   this Mac has the name, but its key is missing
  NEW        ◆ Shell     not on this Mac yet
  MATCH      ◆ Shell     the same on this Mac
  UNLISTED   ◇ Command
    this Mac has the same value, but envctl does not list it
  EXISTING   ◇ Command   this Mac has the same value, as ◆ Shell
  • This was only a preview. Nothing was changed.
  ✗ Nothing was restored, because this Mac and the backup differ on these keys:
    EXISTING. Choose for each one.
    --keep NAME keeps the key on this Mac.
    --overwrite NAME takes the key from the backup.
`
	if stderr != want {
		t.Errorf("conflicted dry run =\n%s\nwant\n%s", stderr, want)
	}
	code, stdout, stderr = runStoreCapture(s, "--tui", "restore", "--dry-run", "--identity", identity, "--overwrite", "EXISTING", archive)
	want = `
▤ What will happen
  MISSING    ◇ Command
    will get the key that is missing here, and change from ◆ Shell
  NEW        ◆ Shell     will be added
  EXISTING   ◇ Command   will change from ◆ Shell
  MATCH      ◆ Shell     stays as it is
  UNLISTED   ◇ Command   keeps its value, and envctl will list it
  • This was only a preview. Nothing was changed.
`
	if code != exitOK || stderr != "" || !strings.HasSuffix(stdout, want) || strings.Contains(stdout, "In the backup") {
		t.Errorf("resolved dry run: exit %d, stderr %q, stdout\n%s\nwant the end\n%s", code, stderr, stdout, want)
	}
	code, stdout, _ = runStoreCapture(s, "--tui", "restore", "--dry-run", "--identity", identity, "--keep", "EXISTING", archive)
	if code != exitOK || !strings.Contains(stdout, "  EXISTING   ◆ Shell     stays as it is; the backup has it as ◇ Command\n") {
		t.Errorf("a kept key does not show the scope it keeps: exit %d, stdout %q", code, stdout)
	}
	identity, archive = writeRestoreArchive(t, []archiveRecord{
		{name: "MATCH", policy: store.Hidden, value: "synthetic-archived"},
		{name: "UNLISTED", policy: store.Export, value: "synthetic-archived"},
	})
	for _, tc := range []struct{ flag, first, second string }{
		{"--keep", "◆ Shell   stays as it is; the backup has a different value, as ◇ Command", "◆ Shell   keeps its value, not the backup's, and envctl will list it"},
		{"--overwrite", "◇ Command\n    will be replaced by the backup's value, and change from ◆ Shell", "◆ Shell     will be replaced by the backup's value, and envctl will list it"},
	} {
		_, stdout, _ = runStoreCapture(s, "--tui", "restore", "--dry-run", "--identity", identity, tc.flag, "MATCH,UNLISTED", archive)
		if flat := strings.Join(strings.Fields(stdout), " "); !strings.Contains(flat, "MATCH "+strings.Join(strings.Fields(tc.first), " ")) || !strings.Contains(flat, "UNLISTED "+strings.Join(strings.Fields(tc.second), " ")) {
			t.Errorf("%s: stdout\n%s", tc.flag, stdout)
		}
	}
	identity, archive = writeRestoreArchive(t, []archiveRecord{{name: "MATCH", policy: store.Export, value: "synthetic-MATCH"}})
	code, stdout, stderr = runStoreCapture(s, "--tui", "restore", "--dry-run", "--identity", identity, archive)
	if code != exitOK || stderr != "" || !strings.Contains(stdout, "  • 1 key in this backup. It is the same.\n") {
		t.Errorf("matching dry run: exit %d, stdout %q, stderr %q", code, stdout, stderr)
	}
}

func TestAttendedRestorePartialAndCoverageResults(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	s, _ := newFakeStore(t)
	if err := s.Set("UNLISTED", "synthetic-unlisted"); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(s.NamesPath(), []byte("envctl-index v1\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	identity, archive := writeRestoreArchive(t, []archiveRecord{
		{name: "MISSING", policy: store.Export, value: "synthetic-missing"},
		{name: "UNLISTED", policy: store.Hidden, value: "synthetic-unlisted"},
	})
	t.Setenv("FAKE_SECURITY_EXIT_ADD", "1")
	code, stdout, stderr := runStoreCapture(s, "--tui", "restore", "--yes", "--identity", identity, archive)
	if code != exitSystem || !strings.HasSuffix(stdout, "\n  ✗ envctl could not restore every key. 1 key added to envctl's list, 1 not\n    restored.\n  ✗ MISSING   was not restored\n") ||
		!strings.Contains(stderr, "may still have changed") {
		t.Errorf("partial result: exit %d, stdout %q, stderr %q", code, stdout, stderr)
	}
	t.Setenv("FAKE_SECURITY_EXIT_ADD", "")
	if err := os.Mkdir(filepath.Join(s.Dir, "backup-stamp"), 0o700); err != nil {
		t.Fatal(err)
	}
	code, stdout, stderr = runStoreCapture(s, "--tui", "restore", "--yes", "--identity", identity, archive)
	if code != exitSystem || !strings.HasSuffix(stdout, "\n  ✓ Restored. 1 key added, 1 left as it was.\n") ||
		stderr != "  ✗ Your keys are restored, but envctl could not make a note of it. So envctl\n    may still tell you to make a backup.\n" {
		t.Errorf("coverage failure: exit %d, stdout %q, stderr %q", code, stdout, stderr)
	}
}

func TestRestoreResolutionRejectsInvalidSelections(t *testing.T) {
	for _, tc := range []struct {
		label   string
		options restoreOptions
	}{
		{label: "absent keep", options: restoreOptions{keep: []string{"MISSING"}}},
		{label: "absent overwrite", options: restoreOptions{overwriteSet: true, overwrite: []string{"MISSING"}}},
		{label: "same name both", options: restoreOptions{overwriteSet: true, overwrite: []string{"ALPHA"}, keep: []string{"ALPHA"}}},
		{label: "bare overwrite with keep", options: restoreOptions{overwriteSet: true, overwriteAll: true, keep: []string{"BETA"}}},
	} {
		t.Run(tc.label, func(t *testing.T) {
			plan := &restorePlan{items: []restoreItem{
				{record: archiveRecord{name: "ALPHA"}, action: restoreConflict},
				{record: archiveRecord{name: "BETA"}, action: restoreConflict},
			}}
			err := resolveRestorePlan(plan, tc.options)
			var ce *exit.Error
			if !errors.As(err, &ce) || ce.Code != exitUsage {
				t.Errorf("invalid selection error = %v, want exit 1", err)
			}
			for _, item := range plan.items {
				if item.action != restoreConflict {
					t.Error("invalid selection partially resolved the plan")
				}
			}
		})
	}
}

func TestRestorePlanOutputHelp(t *testing.T) {
	code, stdout, stderr := runStoreCapture(nil, "restore", "--help")
	if code != exitOK || stderr != "" {
		t.Fatalf("restore help: exit %d, stderr %q", code, stderr)
	}
	for _, want := range []string{"Usage:", "Examples:", "--overwrite [NAME,NAME]", "--keep NAME,NAME", "--dry-run", "never deletes"} {
		if !strings.Contains(stdout, want) {
			t.Errorf("restore help missing %q", want)
		}
	}
}

func TestRestoreApplyMixedOutcomesAndV2Stamp(t *testing.T) {
	s, _ := newFakeStore(t)
	for _, item := range []struct {
		name  string
		value string
	}{
		{name: "SKIP", value: "synthetic-skip"},
		{name: "OVER", value: "synthetic-current"},
		{name: "KEEP", value: "synthetic-keep"},
		{name: "ABSENT", value: "synthetic-absent"},
	} {
		if err := s.Set(item.name, item.value); err != nil {
			t.Fatal(err)
		}
	}
	identityPath, archivePath := writeRestoreArchive(t, []archiveRecord{
		{name: "ADD", policy: store.Hidden, value: "synthetic-add"},
		{name: "SKIP", policy: store.Export, value: "synthetic-skip"},
		{name: "OVER", policy: store.Export, value: "synthetic-archived"},
		{name: "KEEP", policy: store.Hidden, value: "synthetic-keep"},
	})
	code, stdout, stderr := runStoreCapture(s, "--no-interaction", "restore", "--identity", identityPath, "--yes", "--overwrite", "OVER", "--keep", "KEEP", archivePath)
	want := "plan (service: envctl-test): add=1 skip=1 overwrite=1 keep=1 conflict=0\n" +
		"  add: ADD\n" +
		"  skip (identical): SKIP\n" +
		"  overwrite: OVER\n" +
		"  keep: KEEP\n" +
		"restored into service envctl-test: added=1 skipped=1 overwritten=1 kept=1 failed=0\n" +
		"  added: ADD\n" +
		"  skipped: SKIP\n" +
		"  overwritten: OVER\n" +
		"  kept: KEEP\n"
	if code != exitOK || stdout != want || stderr != "" {
		t.Errorf("mixed restore: exit %d, stdout %q, stderr %q", code, stdout, stderr)
	}
	for name, wantValue := range map[string]string{
		"ADD": "synthetic-add", "SKIP": "synthetic-skip", "OVER": "synthetic-archived", "KEEP": "synthetic-keep", "ABSENT": "synthetic-absent",
	} {
		if value, err := s.Get(name); err != nil || value != wantValue {
			t.Errorf("%s did not retain its expected restore outcome", name)
		}
	}
	index, err := s.ReadIndex()
	if err != nil || index["ADD"] != store.Hidden || index["KEEP"] != store.Export || index["ABSENT"] != store.Export {
		t.Errorf("restored index policies = %v", index)
	}
	stamp, err := os.ReadFile(filepath.Join(s.Dir, "backup-stamp"))
	if err != nil {
		t.Fatal(err)
	}
	wantStamp := "2026-12-10T14:30:00Z 335029256e0fefecf235d85378292f7b4dab6470d0e65bfaf30985e63a194294\n"
	if string(stamp) != wantStamp {
		t.Errorf("restore stamp = %q, want %q", stamp, wantStamp)
	}
}

func TestStoreRestoreV1StampUsesModificationTime(t *testing.T) {
	s, _ := newFakeStore(t)
	identity, err := age.GenerateX25519Identity()
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	identityPath := filepath.Join(dir, "identity.txt")
	if err := os.WriteFile(identityPath, []byte(identity.String()+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	ciphertext, err := archive.Encrypt([]byte("envctl-backup v1\nALPHA c3ludGhldGljLWFscGhh\n"), identity.Recipient())
	if err != nil {
		t.Fatal(err)
	}
	archivePath := filepath.Join(dir, "v1.age")
	if err := os.WriteFile(archivePath, ciphertext, 0o600); err != nil {
		t.Fatal(err)
	}
	modified := time.Date(2025, time.January, 2, 3, 4, 5, 0, time.UTC)
	if err := os.Chtimes(archivePath, modified, modified); err != nil {
		t.Fatal(err)
	}
	code, _, stderr := runStoreCapture(s, "--no-interaction", "restore", "--identity", identityPath, "--yes", archivePath)
	if code != exitOK || stderr != "" {
		t.Fatalf("v1 restore: exit %d, stderr %q", code, stderr)
	}
	stamp, err := os.ReadFile(filepath.Join(s.Dir, "backup-stamp"))
	if err != nil {
		t.Fatal(err)
	}
	want := "2025-01-02T03:04:05Z 635abcf1d09346e230d64d3cd05ba9817711d9fd8ce0252b6234c5fb8200823a\n"
	if string(stamp) != want {
		t.Errorf("v1 stamp = %q, want %q", stamp, want)
	}
}

func TestRestoreApplyFailuresReportAndRetry(t *testing.T) {
	s, _ := newFakeStore(t)
	identityPath, archivePath := writeRestoreArchive(t, []archiveRecord{
		{name: "ADD_A", policy: store.Export, value: "synthetic-add-a"},
		{name: "ADD_B", policy: store.Hidden, value: "synthetic-add-b"},
	})
	stampPath := filepath.Join(s.Dir, "backup-stamp")
	if err := os.WriteFile(stampPath, []byte("previous stamp"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("FAKE_SECURITY_EXIT_ADD", "1")
	code, stdout, stderr := runStoreCapture(s, "--no-interaction", "restore", "--identity", identityPath, "--yes", archivePath)
	want := "plan (service: envctl-test): add=2 skip=0 overwrite=0 keep=0 conflict=0\n" +
		"  add: ADD_A, ADD_B\n" +
		"restored into service envctl-test: added=0 skipped=0 overwritten=0 kept=0 failed=2\n" +
		"  failed: ADD_A, ADD_B\n"
	if code != exitSystem || stdout != want || !strings.Contains(stderr, "failed items") {
		t.Errorf("failed restore: exit %d, stdout %q, stderr %q", code, stdout, stderr)
	}
	if stamp, err := os.ReadFile(stampPath); err != nil || string(stamp) != "previous stamp" {
		t.Error("partial failure changed the backup stamp")
	}
	for _, name := range []string{"ADD_A", "ADD_B"} {
		if _, err := s.Get(name); !errors.Is(err, store.ErrNotFound) {
			t.Errorf("failed write left %s in the Keychain", name)
		}
	}
	t.Setenv("FAKE_SECURITY_EXIT_ADD", "")
	code, _, stderr = runStoreCapture(s, "--no-interaction", "restore", "--identity", identityPath, "--yes", archivePath)
	if code != exitOK || stderr != "" {
		t.Errorf("retry: exit %d, stderr %q", code, stderr)
	}
	if value, err := s.Get("ADD_A"); err != nil || value != "synthetic-add-a" {
		t.Error("retry did not add ADD_A")
	}
	if value, err := s.Get("ADD_B"); err != nil || value != "synthetic-add-b" {
		t.Error("retry did not add ADD_B")
	}
}

func TestStoreRestoreIndexFailureRetryReconciles(t *testing.T) {
	s, _ := newFakeStore(t)
	identityPath, archivePath := writeRestoreArchive(t, []archiveRecord{{name: "ALPHA", policy: store.Export, value: "synthetic-alpha"}})
	stampPath := filepath.Join(s.Dir, "backup-stamp")
	if err := os.WriteFile(stampPath, []byte("previous stamp"), 0o600); err != nil {
		t.Fatal(err)
	}
	blockIndex(t, s)
	code, _, _ := runStoreCapture(s, "--no-interaction", "restore", "--identity", identityPath, "--yes", archivePath)
	if code != exitSystem {
		t.Fatalf("index failure restore: exit %d, want %d", code, exitSystem)
	}
	if value, err := s.Get("ALPHA"); err != nil || value != "synthetic-alpha" {
		t.Error("index failure did not preserve the verified Keychain write")
	}
	if stamp, err := os.ReadFile(stampPath); err != nil || string(stamp) != "previous stamp" {
		t.Error("index failure changed the backup stamp")
	}
	if err := os.Remove(s.NamesPath()); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(s.NamesPath() + ".before"); err == nil {
		if err := os.Rename(s.NamesPath()+".before", s.NamesPath()); err != nil {
			t.Fatal(err)
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		t.Fatal(err)
	}
	t.Setenv("FAKE_SECURITY_BLOCK_INDEX", "")
	code, stdout, stderr := runStoreCapture(s, "--no-interaction", "restore", "--identity", identityPath, "--yes", archivePath)
	want := "plan (service: envctl-test): add=0 skip=1 overwrite=0 keep=0 conflict=0\n" +
		"  skip (identical): ALPHA\n" +
		"restored into service envctl-test: added=0 skipped=1 overwritten=0 kept=0 failed=0\n" +
		"  skipped: ALPHA\n"
	if code != exitOK || stdout != want || stderr != "" {
		t.Errorf("index-failure retry: exit %d, stdout %q, stderr %q", code, stdout, stderr)
	}
	index, err := s.ReadIndex()
	if err != nil || index["ALPHA"] != store.Export {
		t.Errorf("retry did not reconcile the index: %v", index)
	}
}

func TestStoreRestoreStampFailureReportsVerifiedItems(t *testing.T) {
	s, _ := newFakeStore(t)
	identityPath, archivePath := writeRestoreArchive(t, []archiveRecord{{name: "ALPHA", policy: store.Export, value: "synthetic-alpha"}})
	if err := os.Mkdir(filepath.Join(s.Dir, "backup-stamp"), 0o700); err != nil {
		t.Fatal(err)
	}
	code, stdout, stderr := runStoreCapture(s, "--no-interaction", "restore", "--identity", identityPath, "--yes", archivePath)
	if code != exitSystem || !strings.Contains(stdout, "added=1") || !strings.Contains(stdout, "failed=0") || !strings.Contains(stderr, "stamp") {
		t.Errorf("stamp failure: exit %d, stdout %q, stderr %q", code, stdout, stderr)
	}
	if value, err := s.Get("ALPHA"); err != nil || value != "synthetic-alpha" {
		t.Error("stamp failure lost the verified restore item")
	}
}

func TestRestoreApplyConfirmationDefaultsNo(t *testing.T) {
	var stdout strings.Builder
	if err := confirmRestore(strings.NewReader("\n"), &stdout, renderState{}, time.Second); err == nil {
		t.Error("empty confirmation applied the restore")
	}
	stdout.Reset()
	if err := confirmRestore(strings.NewReader("yes\n"), &stdout, renderState{}, time.Second); err != nil {
		t.Errorf("explicit confirmation: %v", err)
	}
}

func TestRestoreApplyNoInteractionRequiresYes(t *testing.T) {
	s, _ := newFakeStore(t)
	code, stdout, stderr := runStoreCapture(s, "--no-interaction", "restore", "missing.age")
	if code != exitUsage || stdout != "" || !strings.Contains(stderr, "requires --yes") {
		t.Errorf("unapproved restore: exit %d, stdout %q, stderr %q", code, stdout, stderr)
	}
}

// A dry run writes nothing, so it needs no write confirmation; applying still does.
func TestRestoreDryRunNoInteractionWithoutYes(t *testing.T) {
	s, _ := newFakeStore(t)
	identityPath, archivePath := writeRestoreArchive(t, []archiveRecord{{name: "ALPHA", policy: store.Export, value: "synthetic-alpha"}})
	code, stdout, stderr := runStoreCapture(s, "--no-interaction", "restore", archivePath, "--dry-run", "--identity", identityPath)
	if code != exitOK || !strings.Contains(stdout, "add=1 skip=0 overwrite=0 keep=0 conflict=0") || stderr != "" {
		t.Errorf("dry run without --yes: exit %d, stdout %q, stderr %q", code, stdout, stderr)
	}
	if names, _ := s.Names(); len(names) != 0 {
		t.Errorf("dry run wrote %d names", len(names))
	}
	code, _, stderr = runStoreCapture(s, "--no-interaction", "restore", archivePath, "--identity", identityPath)
	if code != exitUsage || !strings.Contains(stderr, "requires --yes") {
		t.Errorf("apply without --yes: exit %d, stderr %q", code, stderr)
	}
}

// What differs, and what will change, is in the warning colour. What stays is quiet.
func TestRestoreColoursWhatChanges(t *testing.T) {
	here := restoreItem{record: archiveRecord{policy: store.Hidden}, exists: true, indexed: true}
	changed, replaced, both := here, here, here
	changed.valueMatches, changed.currentPolicy = true, store.Export
	replaced.currentPolicy = store.Hidden
	both.currentPolicy = store.Export
	for label, item := range map[string]restoreItem{"scope": changed, "value": replaced, "both": both} {
		if _, tone := item.comparison(); tone != render.Warn {
			t.Errorf("%s: a difference has the colour %d", label, tone)
		}
		item.action = restoreOverwrite
		if _, words, tone := item.outcome(true); tone != render.Warn {
			t.Errorf("%s: %q has the colour %d", label, words, tone)
		}
		item.action = restoreKeep
		if _, words, tone := item.outcome(true); tone != render.Info {
			t.Errorf("%s: %q has the colour %d", label, words, tone)
		}
	}
	lost := restoreItem{record: archiveRecord{policy: store.Hidden}, indexed: true, action: restoreAdd}
	if _, tone := lost.comparison(); tone != render.Warn {
		t.Errorf("a key the Keychain lost has the colour %d", tone)
	}
	if _, _, tone := lost.outcome(true); tone != render.Warn {
		t.Errorf("a key the Keychain lost has the colour %d in the plan", tone)
	}
}

package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/rcverse/envctl/internal/store"
)

func setupDoctorEnvironment(t *testing.T) {
	t.Helper()
	binDir := t.TempDir()
	binary := "#!/bin/sh\nprintf '" + fmt.Sprintf("envctl %s", envctlVersion) + "\\n'\n"
	if err := os.WriteFile(filepath.Join(binDir, "envctl"), []byte(binary), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", binDir+":/usr/bin:/bin")
	home := t.TempDir()
	if err := os.WriteFile(filepath.Join(home, ".zshrc"), []byte("eval \"$(envctl export)\"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", home)
}

func TestDoctorStorageHealthyEmptyAndPopulated(t *testing.T) {
	s, _ := newFakeStore(t)
	setupDoctorEnvironment(t)
	code, stdout, stderr := runStoreCapture(s, "doctor")
	want := "ok: Keychain and index are consistent (0 names)\n" +
		"ok: envctl " + envctlVersion + " on PATH\n" +
		"ok: shell export hook present\n" +
		"ok: empty state needs no backup\n"
	if code != exitOK || stdout != want || stderr != "" {
		t.Errorf("empty doctor: exit %d, stdout %q, stderr %q", code, stdout, stderr)
	}
	entries, err := os.ReadDir(s.Dir)
	if err != nil || len(entries) != 0 {
		t.Error("empty doctor wrote state or a lock file")
	}
	if err := s.Set("ALPHA", "synthetic-alpha"); err != nil {
		t.Fatal(err)
	}
	code, stdout, stderr = runStoreCapture(s, "doctor")
	want = "ok: Keychain and index are consistent (1 names)\n" +
		"ok: envctl " + envctlVersion + " on PATH\n" +
		"ok: shell export hook present\n" +
		"warn: no backup stamp; run: envctl backup\n"
	if code != exitOK || stdout != want || stderr != "" {
		t.Errorf("populated doctor: exit %d, stdout %q, stderr %q", code, stdout, stderr)
	}
}

func TestDoctorStorageDriftNamesManualRemedies(t *testing.T) {
	s, _ := newFakeStore(t)
	setupDoctorEnvironment(t)
	for _, name := range []string{"INDEXED", "ORPHAN"} {
		if err := s.Set(name, "synthetic-"+name); err != nil {
			t.Fatal(err)
		}
	}
	index := "envctl-index v1\nINDEXED export\nMISSING_A export\nMISSING_Z hidden\n"
	if err := os.WriteFile(s.NamesPath(), []byte(index), 0o600); err != nil {
		t.Fatal(err)
	}
	code, stdout, stderr := runStoreCapture(s, "doctor")
	want := "FAIL: indexed but missing from Keychain: MISSING_A, MISSING_Z — re-enter with envctl set NAME to replace the value\n" +
		"FAIL: Keychain items not in the index: ORPHAN — re-enter with envctl set NAME to replace the value and index it, or remove with envctl remove NAME to delete the Keychain item\n" +
		"ok: envctl " + envctlVersion + " on PATH\n" +
		"ok: shell export hook present\n" +
		"warn: no backup stamp; run: envctl backup\n"
	if code != exitUsage || stdout != want || stderr != "" {
		t.Errorf("doctor drift: exit %d, stdout %q, stderr %q", code, stdout, stderr)
	}
	if data, err := os.ReadFile(s.NamesPath()); err != nil || string(data) != index {
		t.Error("doctor changed the index")
	}
	if _, err := s.Get("ORPHAN"); err != nil {
		t.Error("doctor changed an orphan Keychain item")
	}
}

func TestDoctorStorageLooksUpAKeyTheListingSkipped(t *testing.T) {
	s, _ := newFakeStore(t)
	setupDoctorEnvironment(t)
	for _, name := range []string{"ALPHA", "SKIPPED"} {
		if err := s.Set(name, "synthetic-"+name); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("FAKE_SECURITY_UNLISTED", "SKIPPED")
	code, stdout, stderr := runStoreCapture(s, "doctor")
	if code != exitOK || !strings.Contains(stdout, "ok: Keychain and index are consistent (2 names)\n") || stderr != "" {
		t.Errorf("skipped by the listing: exit %d, stdout %q, stderr %q", code, stdout, stderr)
	}
	t.Setenv("FAKE_SECURITY_EXIT_FIND", "36")
	code, stdout, stderr = runStoreCapture(s, "doctor")
	if code != exitUsage || !strings.Contains(stdout, "FAIL: Keychain is inaccessible") || strings.Contains(stdout, "missing") || stderr != "" {
		t.Errorf("skipped and not readable: exit %d, stdout %q, stderr %q", code, stdout, stderr)
	}
}

func TestDoctorStorageStartsABrokenListingAgain(t *testing.T) {
	for broken, want := range map[string]string{
		"2": "ok: Keychain and index are consistent (1 names)\n",
		"9": "FAIL: Keychain is inaccessible; unlock it or check Keychain access\n",
	} {
		t.Run(broken+" broken", func(t *testing.T) {
			s, _ := newFakeStore(t)
			setupDoctorEnvironment(t)
			if err := s.Set("ALPHA", "synthetic-alpha"); err != nil {
				t.Fatal(err)
			}
			t.Setenv("FAKE_SECURITY_BROKEN_LISTINGS", broken)
			if _, stdout, stderr := runStoreCapture(s, "doctor"); !strings.HasPrefix(stdout, want) || stderr != "" {
				t.Errorf("stdout %q, stderr %q", stdout, stderr)
			}
		})
	}
}

func TestAttendedDoctorFindings(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	s, _ := newFakeStore(t)
	setupDoctorEnvironment(t)
	if err := s.Set("UNLISTED", "synthetic-unlisted"); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(s.NamesPath(), []byte("envctl-index v1\nMISSING export\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	code, stdout, stderr := runStoreCapture(s, "--tui", "doctor")
	if code != exitUsage || stderr != "" {
		t.Fatalf("doctor: exit %d, stderr %q", code, stderr)
	}
	for _, want := range []string{
		"2 failed checks and 1 warning.", "\n\n◇ Your saved keys\n",
		"envctl knows the name MISSING, but its key is missing from your Mac's\n    Keychain.\n    To type the key again: envctl set MISSING\n    If you no longer need it: envctl remove MISSING",
		"Your Keychain has a key named UNLISTED, but envctl does not use it, because\n    the name is missing from its list.\n    To use it, type the key again: envctl set UNLISTED\n    To remove it from your Keychain: envctl remove UNLISTED",
		"\n\n▤ Who gets them\n  ◆ Shell     1 key    for every program in a new terminal\n  ◇ Command   0 keys   for a program you name it for\n\n▤ Your installation and ~/.zshrc\n", "✓ Your shell finds envctl", "\n\n▤ Your backup\n",
		"To make one: envctl backup",
	} {
		if !strings.Contains(stdout, want) {
			t.Errorf("doctor missing %q in %q", want, stdout)
		}
	}
	if err := os.WriteFile(s.NamesPath(), []byte("envctl-index v1\nUNLISTED export\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	stamp := archiveStamp([]archiveRecord{{name: "UNLISTED", policy: store.Export}}, time.Now())
	if err := os.WriteFile(filepath.Join(s.Dir, "backup-stamp"), stamp, 0o600); err != nil {
		t.Fatal(err)
	}
	code, stdout, stderr = runStoreCapture(s, "--tui", "doctor")
	if code != exitOK || stderr != "" || !strings.Contains(stdout, "Your last backup has every key you have now") ||
		!strings.Contains(stdout, "envctl has replaced no key since then.") {
		t.Errorf("matching coverage: exit %d, stdout %q, stderr %q", code, stdout, stderr)
	}
}

func TestDoctorStorageMalformedIndexIsHealthFailure(t *testing.T) {
	for _, tc := range []struct {
		label string
		stamp string
	}{
		{label: "no stamp"},
		{label: "valid stamp", stamp: "2026-12-10T14:30:00Z 635abcf1d09346e230d64d3cd05ba9817711d9fd8ce0252b6234c5fb8200823a\n"},
	} {
		t.Run(tc.label, func(t *testing.T) {
			s, _ := newFakeStore(t)
			setupDoctorEnvironment(t)
			if err := os.WriteFile(s.NamesPath(), []byte("envctl-index v1\nBAD-NAME export\n"), 0o600); err != nil {
				t.Fatal(err)
			}
			if tc.stamp != "" {
				if err := os.WriteFile(filepath.Join(s.Dir, "backup-stamp"), []byte(tc.stamp), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			code, stdout, stderr := runStoreCapture(s, "doctor")
			want := "FAIL: names index is malformed; restore or rebuild it manually\n" +
				"ok: envctl " + envctlVersion + " on PATH\n" +
				"ok: shell export hook present\n" +
				"warn: backup coverage cannot be checked while the names index is unreadable\n"
			if code != exitUsage || stdout != want || stderr != "" {
				t.Errorf("malformed doctor: exit %d, stdout %q, stderr %q", code, stdout, stderr)
			}
		})
	}
}

func TestDoctorStorageKeychainInaccessibleIsHealthFailure(t *testing.T) {
	s, _ := newFakeStore(t)
	setupDoctorEnvironment(t)
	if err := s.Set("ALPHA", "synthetic-alpha"); err != nil {
		t.Fatal(err)
	}
	t.Setenv("FAKE_SECURITY_EXIT_ENUM", "1")
	code, stdout, stderr := runStoreCapture(s, "doctor")
	want := "FAIL: Keychain is inaccessible; unlock it or check Keychain access\n" +
		"ok: envctl " + envctlVersion + " on PATH\n" +
		"ok: shell export hook present\n" +
		"warn: no backup stamp; run: envctl backup\n"
	if code != exitUsage || stdout != want || stderr != "" {
		t.Errorf("inaccessible doctor: exit %d, stdout %q, stderr %q", code, stdout, stderr)
	}
}

func TestDoctorStorageUnexpectedIndexFailureExits2(t *testing.T) {
	s, _ := newFakeStore(t)
	if err := os.Mkdir(s.NamesPath(), 0o700); err != nil {
		t.Fatal(err)
	}
	code, stdout, stderr := runStoreCapture(s, "doctor")
	if code != exitSystem || stdout != "" || !strings.Contains(stderr, "cannot read the names index") {
		t.Errorf("unexpected index failure: exit %d, stdout %q, stderr %q", code, stdout, stderr)
	}
}

func TestDoctorStorageWaitsForMutation(t *testing.T) {
	s, _ := newFakeStore(t)
	if err := s.Set("ALPHA", "synthetic-alpha"); err != nil {
		t.Fatal(err)
	}
	release, err := s.LockIndex(syscall.LOCK_EX)
	if err != nil {
		t.Fatal(err)
	}
	type outcome struct {
		report doctorReport
		err    error
	}
	finished := make(chan outcome, 1)
	go func() {
		report, err := doctorStorage(s)
		finished <- outcome{report: report, err: err}
	}()
	select {
	case result := <-finished:
		t.Fatalf("doctor completed while a mutation held the lock: %v", result.err)
	case <-time.After(200 * time.Millisecond):
	}
	release.Close()
	result := <-finished
	if result.err != nil || result.report.healthFailed || len(result.report.index) != 1 {
		t.Errorf("doctor after mutation: %+v, %v", result.report, result.err)
	}
}

func TestDoctorEnvironmentHealthy(t *testing.T) {
	s, _ := newFakeStore(t)
	if err := s.Set("ALPHA", "synthetic-alpha"); err != nil {
		t.Fatal(err)
	}
	setupDoctorEnvironment(t)
	stamp := "2099-12-10T14:30:00Z 635abcf1d09346e230d64d3cd05ba9817711d9fd8ce0252b6234c5fb8200823a\n"
	if err := os.WriteFile(filepath.Join(s.Dir, "backup-stamp"), []byte(stamp), 0o600); err != nil {
		t.Fatal(err)
	}
	code, stdout, stderr := runStoreCapture(s, "doctor")
	want := "ok: Keychain and index are consistent (1 names)\n" +
		"ok: envctl " + envctlVersion + " on PATH\n" +
		"ok: shell export hook present\n" +
		"ok: backup covers the current name-and-policy set (values are not checked)\n"
	if code != exitOK || stdout != want || stderr != "" {
		t.Errorf("healthy doctor: exit %d, stdout %q, stderr %q", code, stdout, stderr)
	}
}

func TestDoctorEnvironmentContinuesAfterStorageFailure(t *testing.T) {
	s, _ := newFakeStore(t)
	if err := s.Set("ORPHAN", "synthetic-orphan"); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(s.NamesPath(), []byte("envctl-index v1\nMISSING export\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	setupDoctorEnvironment(t)
	code, stdout, stderr := runStoreCapture(s, "doctor")
	for _, want := range []string{
		"FAIL: indexed but missing from Keychain: MISSING",
		"FAIL: Keychain items not in the index: ORPHAN",
		"ok: envctl " + envctlVersion + " on PATH",
		"ok: shell export hook present",
		"warn: no backup stamp; run: envctl backup",
	} {
		if !strings.Contains(stdout, want) {
			t.Errorf("doctor with storage failure missing %q in %q", want, stdout)
		}
	}
	if code != exitUsage || stderr != "" {
		t.Errorf("doctor with storage failure: exit %d, stderr %q", code, stderr)
	}
}

func TestDoctorEnvironmentMissingHookWarns(t *testing.T) {
	s, _ := newFakeStore(t)
	setupDoctorEnvironment(t)
	if err := os.WriteFile(filepath.Join(os.Getenv("HOME"), ".zshrc"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"", "PRIVATE"} {
		if name != "" {
			if _, err := s.SetWithPolicy(name, "synthetic-private", store.Hidden); err != nil {
				t.Fatal(err)
			}
		}
		code, out, errs := runStoreCapture(s, "doctor")
		if code != 0 || errs != "" || !strings.Contains(out, "ok: no shell keys, no startup hook needed") {
			t.Errorf("empty or Command-only setup: %s", out)
		}
	}
	setForListExport(t, s, "SHARED", "synthetic-shared")
	t.Setenv("NO_COLOR", "1")
	_, view, _ := runStoreCapture(s, "--tui", "doctor")
	if !strings.Contains(view, "Shell     1") || !strings.Contains(view, "Command   1") {
		t.Errorf("missing delivery counts: %s", view)
	}
	code, stdout, stderr := runStoreCapture(s, "doctor")
	if code != exitOK || !strings.Contains(stdout, "warn: shell export hook is missing; add eval \"$(envctl export)\" to ~/.zshrc") || stderr != "" {
		t.Errorf("missing hook: exit %d, stdout %q, stderr %q", code, stdout, stderr)
	}
}

func TestDoctorEnvironmentBackupWarnings(t *testing.T) {
	for _, tc := range []struct {
		label string
		stamp string
		want  string
	}{
		{label: "stale coverage", stamp: "2026-12-10T14:30:00Z b9beca6b3abb992033b37500877a660420b693b85034a14e7c64760bf892b19e\n", want: "warn: backup does not cover the current name-and-policy set — run: envctl backup"},
		{label: "malformed stamp", stamp: "malformed", want: "warn: backup stamp is unreadable or malformed; run: envctl backup"},
	} {
		t.Run(tc.label, func(t *testing.T) {
			s, _ := newFakeStore(t)
			if err := s.Set("ALPHA", "synthetic-alpha"); err != nil {
				t.Fatal(err)
			}
			setupDoctorEnvironment(t)
			if err := os.WriteFile(filepath.Join(s.Dir, "backup-stamp"), []byte(tc.stamp), 0o600); err != nil {
				t.Fatal(err)
			}
			code, stdout, stderr := runStoreCapture(s, "doctor")
			if code != exitOK || !strings.Contains(stdout, tc.want) || stderr != "" {
				t.Errorf("backup warning: exit %d, stdout %q, stderr %q", code, stdout, stderr)
			}
		})
	}
}

func TestDoctorEnvironmentInstallationFailures(t *testing.T) {
	for _, tc := range []struct {
		label   string
		version string
	}{
		{label: "missing", version: ""},
		{label: "mismatched", version: "0.0.0"},
	} {
		t.Run(tc.label, func(t *testing.T) {
			s, _ := newFakeStore(t)
			setupDoctorEnvironment(t)
			if tc.version == "" {
				t.Setenv("PATH", t.TempDir())
			} else {
				binary := "#!/bin/sh\nprintf 'envctl " + tc.version + "\\n'\n"
				if err := os.WriteFile(filepath.Join(strings.Split(os.Getenv("PATH"), ":")[0], "envctl"), []byte(binary), 0o700); err != nil {
					t.Fatal(err)
				}
			}
			code, stdout, stderr := runStoreCapture(s, "doctor")
			if code != exitUsage || !strings.Contains(stdout, "FAIL: envctl on PATH") || stderr != "" {
				t.Errorf("installation failure: exit %d, stdout %q, stderr %q", code, stdout, stderr)
			}
		})
	}
}

func TestDoctorEnvironmentUnexpectedHookFailureExits2(t *testing.T) {
	s, _ := newFakeStore(t)
	setupDoctorEnvironment(t)
	path := filepath.Join(os.Getenv("HOME"), ".zshrc")
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(path, 0o700); err != nil {
		t.Fatal(err)
	}
	code, stdout, stderr := runStoreCapture(s, "doctor")
	if code != exitSystem || stdout != "" || !strings.Contains(stderr, "shell export hook") {
		t.Errorf("hook failure: exit %d, stdout %q, stderr %q", code, stdout, stderr)
	}
}

func TestDoctorEnvironmentHelp(t *testing.T) {
	code, stdout, stderr := runStoreCapture(nil, "doctor", "--help")
	if code != exitOK || stderr != "" {
		t.Fatalf("doctor help: exit %d, stderr %q", code, stderr)
	}
	for _, want := range []string{"Usage:", "Examples:", "never repairs", "choice of Shell or Command", "checked, and a change"} {
		if !strings.Contains(stdout, want) {
			t.Errorf("doctor help missing %q", want)
		}
	}
}

// doctor reads what a ~/.zshrc line runs: a guarded export call counts, a commented one does not.
func TestDoctorHookGuardedAndCommentedLines(t *testing.T) {
	for _, tc := range []struct {
		name, zshrc, want string
	}{
		{"guarded line", "command -v envctl >/dev/null 2>&1 && eval \"$(envctl export)\"\n", "ok: shell export hook present"},
		{"bare line", "  eval \"$(envctl export)\"\n", "ok: shell export hook present"},
		{"commented line", "# eval \"$(envctl export)\"\n", "warn: shell export hook is missing"},
		{"commented guarded line", "  # command -v envctl && eval \"$(envctl export)\"\n", "warn: shell export hook is missing"},
		{"trailing comment", ": # eval \"$(envctl export)\"\n", "warn: shell export hook is missing"},
		{"quoted text", "echo 'eval \"$(envctl export)\"'\n", "warn: shell export hook is missing"},
		{"guarded line with a trailing comment", "command -v envctl >/dev/null 2>&1 && eval \"$(envctl export)\"  # keys\n", "ok: shell export hook present"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, _ := newFakeStore(t)
			setupDoctorEnvironment(t)
			setForListExport(t, s, "SHARED", "synthetic-shared")
			if err := os.WriteFile(filepath.Join(os.Getenv("HOME"), ".zshrc"), []byte(tc.zshrc), 0o600); err != nil {
				t.Fatal(err)
			}
			code, stdout, stderr := runStoreCapture(s, "doctor")
			if code != exitOK || !strings.Contains(stdout, tc.want) || stderr != "" {
				t.Errorf("%s: exit %d, want %q in %q", tc.name, code, tc.want, stdout)
			}
		})
	}
}

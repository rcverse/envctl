package cli

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"filippo.io/age"
)

// A folder flagged as unchangeable stands for one that a sandbox protects, or that belongs to somebody else.
func TestReadFromAFolderEnvctlCannotSecure(t *testing.T) {
	for _, tc := range []struct {
		mode os.FileMode
		code int
		want string
	}{{0o755, exitOK, "export ALPHA='synthetic-alpha'\n"}, {0o777, exitSystem, ""}, {0o770, exitSystem, ""}} {
		s, _ := newFakeStore(t)
		if err := s.Set("ALPHA", "synthetic-alpha"); err != nil {
			t.Fatal(err)
		}
		if err := os.Chmod(s.Dir, tc.mode); err != nil {
			t.Fatal(err)
		}
		if err := exec.Command("/usr/bin/chflags", "uchg", s.Dir).Run(); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { exec.Command("/usr/bin/chflags", "nouchg", s.Dir).Run() })
		code, stdout, stderr := runStoreCapture(s, "export")
		if code != tc.code || stdout != tc.want || code != exitOK && !strings.Contains(stderr, "cannot secure the state directory") {
			t.Errorf("mode %v: exit %d, stdout %q, stderr %q", tc.mode, code, stdout, stderr)
		}
	}
}

// Nobody should type a key, or wait for a backup, that envctl then cannot keep or record.
func TestWritesRefuseAnUnwritableFolderFirst(t *testing.T) {
	s, _ := newFakeStore(t)
	if err := s.Set("ALPHA", "synthetic-alpha"); err != nil {
		t.Fatal(err)
	}
	if err := exec.Command("/usr/bin/chflags", "uchg", s.Dir).Run(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { exec.Command("/usr/bin/chflags", "nouchg", s.Dir).Run() })
	for _, name := range []string{"ALPHA", "NEW_KEY"} {
		launcher := &syntheticLauncher{stdin: "synthetic-new\n\n"}
		var stdout, stderr strings.Builder
		code := runStoreEntry(s, testEntry(launcher), []string{"ask", name}, &stdout, &stderr)
		if code != exitSystem || launcher.argv != nil || !strings.Contains(stderr.String(), "cannot secure the state directory") {
			t.Errorf("ask %s: exit %d, window opened %v, stderr %q", name, code, launcher.argv != nil, stderr.String())
		}
	}
	key, err := age.GenerateX25519Identity()
	if err != nil {
		t.Fatal(err)
	}
	output := filepath.Join(t.TempDir(), "keys.age")
	code, _, stderr := runStoreCapture(s, "backup", "--recipient", key.Recipient().String(), "--output", output)
	if _, err := os.Stat(output); code != exitSystem || !os.IsNotExist(err) || !strings.Contains(stderr, "cannot secure the state directory") {
		t.Errorf("backup: exit %d, stderr %q, file %v", code, stderr, err)
	}
}

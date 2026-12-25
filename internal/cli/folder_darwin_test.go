package cli

import (
	"os"
	"os/exec"
	"strings"
	"testing"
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

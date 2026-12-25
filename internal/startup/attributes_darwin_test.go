package startup

import (
	"os/exec"
	"strings"
	"testing"
)

func setMacAttributes(t *testing.T, path string) {
	t.Helper()
	for _, args := range [][]string{{"/usr/bin/xattr", "-w", "com.example.note", "kept", path}, {"/bin/chmod", "+a", "everyone allow read", path}} {
		if out, err := exec.Command(args[0], args[1:]...).CombinedOutput(); err != nil {
			t.Fatalf("%s: %v %s", args[0], err, out)
		}
	}
}

// macAttributes only reads, so a file that lost its attributes cannot look right.
func macAttributes(t *testing.T, path string) string {
	t.Helper()
	out, err := exec.Command("/bin/ls", "-le@", path).Output()
	if err != nil {
		t.Fatal(err)
	}
	_, details, _ := strings.Cut(string(out), "\n")
	return strings.Join(strings.Fields(details), " ")
}

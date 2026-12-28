package cli

import (
	"context"
	"os/exec"
	"runtime"
	"strings"
	"testing"
	"time"
)

// limited ends a command that a fault keeps waiting, so that its test fails and does not hang.
func limited(t *testing.T) context.Context {
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	t.Cleanup(cancel)
	return ctx
}

// onAMac leaves out a test of how a terminal is held and given back around set, ask and the pages about keys. Those manage keys, which envctl
// does only on a Mac, and recent Linux kernels let no program put typed keys back (TIOCSTI), so envctl asks a terminal nothing there.
func onAMac(t *testing.T) {
	t.Helper()
	if runtime.GOOS != "darwin" {
		t.Skip("envctl manages keys only on a Mac")
	}
}

// ptyCommand runs name with args under script(1), so the child sees a pseudo-terminal while
// the test drives it through pipes. macOS's script takes the command as trailing arguments;
// util-linux's takes it as one shell string after -c, and needs -e to return the child's status.
func ptyCommand(ctx context.Context, name string, args ...string) *exec.Cmd {
	if runtime.GOOS == "linux" {
		quoted := make([]string, 0, len(args)+1)
		for _, arg := range append([]string{name}, args...) {
			quoted = append(quoted, "'"+strings.ReplaceAll(arg, "'", `'\''`)+"'")
		}
		return exec.CommandContext(ctx, "/usr/bin/script", "-q", "-e", "-c", strings.Join(quoted, " "), "/dev/null")
	}
	return exec.CommandContext(ctx, "/usr/bin/script", append([]string{"-q", "/dev/null", name}, args...)...)
}

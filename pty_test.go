package main

import (
	"context"
	"os/exec"
	"runtime"
	"strings"
)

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

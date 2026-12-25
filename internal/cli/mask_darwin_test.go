package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Node writes what a pipe takes at once and drops the rest when a program calls process.exit(). Into a file, as
// Claude Code collects output, it would write everything, so nothing between them may be small.
func TestProgramThatWritesOnceAndLeavesLosesNothing(t *testing.T) {
	s := maskStore(t)
	const script = `use Fcntl; fcntl(STDOUT, F_SETFL, O_WRONLY | O_NONBLOCK); syswrite(STDOUT, "x" x 3000000);`
	file, err := os.Create(filepath.Join(t.TempDir(), "output"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	if code := runStore(s, []string{"run", "--only", "API_KEY", "--", "/usr/bin/perl", "-e", script}, file, file); code != exitOK {
		t.Fatalf("exit %d", code)
	}
	if info, err := file.Stat(); err != nil || info.Size() != 3000000 {
		t.Errorf("%d bytes of 3000000 came through", info.Size())
	}
}

func TestProgramCanOpenItsOutputAgain(t *testing.T) {
	s := maskStore(t)
	got := runForAgent(t, s, false, "run", "--only", "API_KEY", "--", "/bin/sh", "-c", `echo "$API_KEY" > /dev/stdout; echo two | tee /dev/stderr`)
	if got.stdout != "[API_KEY masked]\ntwo\n" || !strings.HasPrefix(got.stderr, "two\n") {
		t.Errorf("%+v", got)
	}
}

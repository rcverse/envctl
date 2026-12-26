//go:build acceptance

package cli

import (
	"context"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

// maskBinary is an environment for the compiled envctl with API_KEY saved in a stand-in Keychain.
func maskBinary(t *testing.T) []string {
	t.Helper()
	s := maskStore(t)
	return []string{"HOME=" + t.TempDir(), "PATH=/usr/bin:/bin", "ENVCTL_DIR=" + s.Dir, "ENVCTL_SERVICE=envctl-test",
		"ENVCTL_TEST_SECURITY=" + s.SecurityBin, "FAKE_SECURITY_DIR=" + os.Getenv("FAKE_SECURITY_DIR")}
}

// An interrupt reaches envctl and the program together. envctl goes at once, and the program may still have
// something to say and to put in order.
func TestAcceptanceProgramTidiesUpAfterAnInterrupt(t *testing.T) {
	done := filepath.Join(t.TempDir(), "done")
	cmd := exec.Command(acceptanceBin, "run", "--only", "API_KEY", "--", "/bin/sh", "-c",
		`trap 'sleep .3; echo "tidying $API_KEY"; echo "still here"; echo ok > `+done+`; exit 0' INT; echo ready; while :; do sleep .05; done`)
	cmd.Env = maskBinary(t)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) })
	first := make([]byte, 6)
	if _, err := io.ReadFull(stdout, first); err != nil || string(first) != "ready\n" {
		t.Fatalf("the program said %q, %v", first, err)
	}
	if err := syscall.Kill(-cmd.Process.Pid, syscall.SIGINT); err != nil {
		t.Fatal(err)
	}
	rest := make(chan string, 1)
	go func() {
		data, _ := io.ReadAll(stdout)
		rest <- string(data)
	}()
	select {
	case got := <-rest:
		if got != "tidying [API_KEY masked]\nstill here\n" {
			t.Errorf("after the interrupt the caller got %q", got)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("the output never ended")
	}
	if _, err := os.Stat(done); err != nil {
		t.Error("the program could not finish tidying up")
	}
	cmd.Wait()
}

func TestAcceptanceTerminalGetsTheProgramUntouched(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	cmd := ptyCommand(ctx, acceptanceBin, "run", "--only", "API_KEY", "--", "/bin/sh", "-c", `[ -t 1 ] && [ -t 2 ] && echo "a terminal: $API_KEY"`)
	cmd.Env = append(maskBinary(t), "TERM=xterm-256color")
	cmd.Stdin = strings.NewReader("")
	output, err := cmd.CombinedOutput()
	if err != nil || !strings.Contains(string(output), "a terminal: "+printedKey) || strings.Contains(string(output), "masked") {
		t.Errorf("%v: %q", err, output)
	}
}

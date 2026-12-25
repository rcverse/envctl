//go:build acceptance

package cli

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"filippo.io/age"
	"github.com/rcverse/envctl/internal/archive"
	"github.com/rcverse/envctl/internal/store"
	"github.com/rcverse/envctl/operator-skill"
)

// This suite drives the compiled envctl binary end to end:
// the real /usr/bin/security against a unique throwaway Keychain service,
// a temporary state directory, and the acceptance build's synthetic
// launcher (acceptance.go) instead of desktop windows. Every value is
// obviously synthetic, values are compared in memory only, and no value
// ever appears in test logs or assertion output.

// acceptanceBin is the compiled binary under test, built once with the
// acceptance tag so its synthetic test plumbing is active.
var acceptanceBin string

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "envctl-acceptance-")
	if err != nil {
		fmt.Fprintf(os.Stderr, "acceptance: cannot create temp dir: %v\n", err)
		os.Exit(1)
	}
	acceptanceBin = filepath.Join(dir, "envctl")
	build := exec.Command("go", "build", "-tags", "acceptance", "-o", acceptanceBin, ".")
	if out, err := build.CombinedOutput(); err != nil {
		fmt.Fprintf(os.Stderr, "acceptance: cannot build the binary under test: %v\n%s\n", err, out)
		os.RemoveAll(dir)
		os.Exit(1)
	}
	code := m.Run()
	os.RemoveAll(dir)
	os.Exit(code)
}

// throwawayService is a unique, obviously synthetic Keychain service for
// one acceptance test. Its cleanup deletes every item the test tracked,
// and the guard means cleanup can never touch the default envctl service
// or anything else pre-existing.
type throwawayService struct {
	name string
	mu   sync.Mutex
	keys []string
}

func newThrowawayService(t *testing.T) *throwawayService {
	t.Helper()
	ts := &throwawayService{name: fmt.Sprintf("envctl-acc-%d-%d", os.Getpid(), time.Now().UnixNano())}
	t.Cleanup(func() {
		if ts.name == store.DefaultService || !strings.HasPrefix(ts.name, "envctl-acc-") {
			t.Errorf("refusing Keychain cleanup for an unexpected service; items may remain")
			return
		}
		ts.mu.Lock()
		defer ts.mu.Unlock()
		for _, key := range ts.keys {
			cmd := exec.Command(store.SecurityPath, "delete-generic-password", "-a", key, "-s", ts.name)
			cmd.Stdout = io.Discard
			cmd.Stderr = io.Discard
			cmd.Run()
			if keychainItemExists(ts.name, key) {
				t.Errorf("cleanup: Keychain item %s under the throwaway service survived deletion", key)
			}
		}
	})
	return ts
}

// track records that the test may have written name under the service, so
// cleanup removes it.
func (ts *throwawayService) track(name string) {
	ts.mu.Lock()
	defer ts.mu.Unlock()
	ts.keys = append(ts.keys, name)
}

// acceptanceRun is one invocation of the compiled binary, captured in
// memory only: nothing is written to a log.
type acceptanceRun struct {
	code   int
	stdout string
	stderr string
}

// acceptanceEnv returns the standard isolated environment — a temporary
// state directory and the test's throwaway Keychain service — along with
// the state directory path.
func acceptanceEnv(t *testing.T, ts *throwawayService) (env []string, dir string) {
	t.Helper()
	dir = t.TempDir()
	return []string{"ENVCTL_DIR=" + dir, "ENVCTL_SERVICE=" + ts.name}, dir
}

func skillAcceptanceEnv(t *testing.T, ts *throwawayService) (env []string, home string) {
	t.Helper()
	env, _ = acceptanceEnv(t, ts)
	home = t.TempDir()
	return append(env, "HOME="+home), home
}

// runBinaryErr executes the compiled binary with the given extra
// environment and stdin, capturing output in memory only. The child gets
// HOME so /usr/bin/security can resolve the login keychain, and nothing
// else it does not need.
func runBinaryErr(env []string, stdin string, args ...string) (acceptanceRun, error) {
	cmd := exec.Command(acceptanceBin, args...)
	cmd.Env = append([]string{"HOME=" + os.Getenv("HOME")}, env...)
	if stdin != "" {
		cmd.Stdin = strings.NewReader(stdin)
	}
	var outBuf, errBuf bytes.Buffer
	cmd.Stdout = &outBuf
	cmd.Stderr = &errBuf
	err := cmd.Run()
	code := exitOK
	if err != nil {
		var ee *exec.ExitError
		if !errors.As(err, &ee) {
			return acceptanceRun{}, err
		}
		code = ee.ExitCode()
	}
	return acceptanceRun{code: code, stdout: outBuf.String(), stderr: errBuf.String()}, nil
}

func runBinary(t *testing.T, env []string, stdin string, args ...string) acceptanceRun {
	t.Helper()
	r, err := runBinaryErr(env, stdin, args...)
	if err != nil {
		t.Fatalf("cannot run envctl %v: %v", args, err)
	}
	return r
}

// syntheticEnv adds the synthetic-launcher settings to env, capturing the
// window transcript at transcriptPath when non-empty.
func syntheticEnv(env []string, transcriptPath string) []string {
	runEnv := append(append([]string{}, env...), "ENVCTL_TEST_LAUNCHER=synthetic")
	if transcriptPath != "" {
		runEnv = append(runEnv, "ENVCTL_TEST_TRANSCRIPT="+transcriptPath)
	}
	return runEnv
}

// runSetSynthetic runs `envctl set name` through the synthetic launcher
// with the given keystrokes.
func runSetSynthetic(t *testing.T, env []string, name, keystrokes, transcriptPath string) acceptanceRun {
	t.Helper()
	return runBinary(t, syntheticEnv(env, transcriptPath), keystrokes, "set", name)
}

// readTranscript returns the window transcript once the entry script has
// finished writing it: the script's last line marks completion, and zsh
// may not flush a redirected transcript before the caller's Prompt
// returns.
func readTranscript(t *testing.T, path string) string {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for {
		data, err := os.ReadFile(path)
		if err == nil && strings.Contains(string(data), "close this window") {
			return string(data)
		}
		if time.Now().After(deadline) {
			t.Fatalf("window transcript at %s never completed", path)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

var sgrSequence = regexp.MustCompile(`\x1b\[[0-9;]*m`)

func withoutColour(transcript string) string {
	return sgrSequence.ReplaceAllString(transcript, "")
}

// keychainItemExists reports whether the service holds name, by exit
// status only: no value is read.
func keychainItemExists(service, name string) bool {
	cmd := exec.Command(store.SecurityPath, "find-generic-password", "-a", name, "-s", service)
	cmd.Stdout = io.Discard
	cmd.Stderr = io.Discard
	return cmd.Run() == nil
}

// indexContent reads the names index in dir, treating a missing index as
// empty state.
func indexContent(t *testing.T, dir string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(dir, "names"))
	if errors.Is(err, fs.ErrNotExist) {
		return ""
	}
	if err != nil {
		t.Fatalf("read names index: %v", err)
	}
	return string(data)
}

// zshRoundTripSafe evals export output through real zsh, batch or
// interactive, and proves each value round-trips byte-identically. Values
// travel through stdin and are compared in memory; failure output carries
// names and byte counts only, never a value (A9).
func zshRoundTripSafe(t *testing.T, interactive bool, exportText string, want []struct{ name, value string }) {
	t.Helper()
	var script strings.Builder
	script.WriteString(`eval "$(cat)"; printf '%s\n'`)
	for _, nv := range want {
		script.WriteString(" \"$" + nv.name + "\"")
	}
	args := []string{"-f"}
	if interactive {
		args = append(args, "-i")
	}
	args = append(args, "-c", script.String())
	cmd := exec.Command("/bin/zsh", args...)
	cmd.Stdin = strings.NewReader(exportText)
	var out, errOut bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &errOut
	if err := cmd.Run(); err != nil {
		t.Fatalf("zsh round-trip (interactive=%v): %v (zsh stderr %q)", interactive, err, errOut.String())
	}
	lines := strings.Split(strings.TrimSuffix(out.String(), "\n"), "\n")
	if len(lines) != len(want) {
		t.Fatalf("zsh round-trip (interactive=%v): got %d values, want %d", interactive, len(lines), len(want))
	}
	for i, nv := range want {
		if lines[i] != nv.value {
			t.Errorf("zsh round-trip (interactive=%v): %s did not round-trip byte-identically (%d bytes, want %d)",
				interactive, nv.name, len(lines[i]), len(nv.value))
		}
	}
}

func TestAcceptanceCallerRendering(t *testing.T) {
	assertContains := func(t *testing.T, output string, wants ...string) {
		t.Helper()
		for _, want := range wants {
			if !strings.Contains(output, want) {
				t.Errorf("output missing %q: %q", want, output)
			}
		}
	}

	t.Run("help and errors", func(t *testing.T) {
		ts := newThrowawayService(t)
		env, _ := acceptanceEnv(t, ts)
		env = append(env, "ENVCTL_TUI=always", "NO_COLOR=1")

		r := runBinary(t, env, "", "--help")
		if r.code != exitOK || r.stderr != "" {
			t.Fatalf("rendered root help: exit %d, stderr %q", r.code, r.stderr)
		}
		assertContains(t, r.stdout, "✦ ENVCTL / HELP", "▤  Command reference", "envctl [--tui|--no-tui]", "--tui", "--no-tui", "envctl list")

		r = runBinary(t, env, "", "peek", "--help")
		if r.code != exitOK || r.stderr != "" {
			t.Fatalf("rendered peek help: exit %d, stderr %q", r.code, r.stderr)
		}
		assertContains(t, r.stdout, "✦ ENVCTL / HELP", "envctl peek help", "▤  Command reference", "launch failure")

		r = runBinary(t, env, "", "list", "--bogus")
		if r.code != exitUsage || r.stdout != "" {
			t.Fatalf("rendered list error: exit %d, stdout %q", r.code, r.stdout)
		}
		assertContains(t, r.stderr, "✦ ENVCTL / ERROR", "✧  Result", "✗ \"--bogus\" is not an option here.\n    envctl list --help\n")
	})

	t.Run("receipts list and export", func(t *testing.T) {
		ts := newThrowawayService(t)
		env, dir := acceptanceEnv(t, ts)
		ts.track("CALLER_CRED")
		base := syntheticEnv(env, "")
		forced := append(append([]string{}, base...), "ENVCTL_TUI=always", "NO_COLOR=1", "TERM=xterm-256color")
		first := "synthetic-acc-caller-first"
		second := "synthetic-acc-caller-second"
		third := "synthetic-acc-caller-third"

		r := runBinary(t, forced, first+"\n"+first+"\n", "set", "CALLER_CRED")
		if r.code != exitOK || r.stderr != "" {
			t.Fatalf("rendered set: exit %d, stderr %q", r.code, r.stderr)
		}
		assertContains(t, r.stdout, "✦ ENVCTL / SET", "Credential stored", "✧  Result", "✓ Stored CALLER_CRED.")
		if strings.Contains(r.stdout, first) || strings.Contains(r.stderr, first) {
			t.Error("rendered set exposed the synthetic value")
		}

		r = runBinary(t, forced, second+"\n"+second+"\n", "ask", "CALLER_CRED")
		if r.code != exitOK || r.stderr != "" {
			t.Fatalf("rendered ask: exit %d, stderr %q", r.code, r.stderr)
		}
		assertContains(t, r.stdout, "✦ ENVCTL / ASK", "✧  Result", "✓ Rotated CALLER_CRED.")
		if strings.Contains(r.stdout, second) || strings.Contains(r.stderr, second) {
			t.Error("rendered ask exposed the synthetic value")
		}

		r = runBinary(t, forced, "\n", "peek", "CALLER_CRED")
		if r.code != exitOK || r.stderr != "" {
			t.Fatalf("rendered peek: exit %d, stderr %q", r.code, r.stderr)
		}
		assertContains(t, r.stdout, "✦ ENVCTL / PEEK", "✧  Result", "✓ Finished identifying CALLER_CRED in your terminal.")
		if strings.Contains(r.stdout, second) || strings.Contains(r.stderr, second) {
			t.Error("rendered peek exposed the synthetic value")
		}

		r = runBinary(t, forced, "", "list")
		if r.code != exitOK || r.stderr != "" {
			t.Fatalf("rendered list: exit %d, stderr %q", r.code, r.stderr)
		}
		assertContains(t, r.stdout, "✦ ENVCTL / LIST", "1 stored credential", "◇  Shell", "  CALLER_CRED\n")
		if strings.Contains(r.stdout, "\x1b[") {
			t.Error("NO_COLOR rendered list contains ANSI colour")
		}

		colourEnv := append(append([]string{}, base...), "ENVCTL_TUI=always", "TERM=xterm-256color")
		r = runBinary(t, colourEnv, "", "list")
		if r.code != exitOK || !strings.Contains(r.stdout, "\x1b[") || !strings.Contains(r.stdout, "38;5;223") {
			t.Error("forced 256-colour list lacks the Ember heading colour")
		}

		r = runBinary(t, forced, "", "list", "--json")
		if r.code != exitOK || r.stdout != "{\"names\":[\"CALLER_CRED\"],\"hidden\":[]}\n" || r.stderr != "" {
			t.Errorf("forced JSON list: exit %d, stdout %q, stderr %q", r.code, r.stdout, r.stderr)
		}

		r = runBinary(t, forced, "", "export")
		wantExport := "export CALLER_CRED='" + second + "'\n"
		if r.code != exitOK || r.stdout != wantExport || r.stderr != "" {
			t.Errorf("rendered export changed operational bytes: exit %d, stdout bytes %d, want %d, stderr %q", r.code, len(r.stdout), len(wantExport), r.stderr)
		}

		if err := os.WriteFile(filepath.Join(dir, "names"), []byte("CALLER_CRED\nGHOST\n"), 0o600); err != nil {
			t.Fatalf("write export warning index: %v", err)
		}
		r = runBinary(t, forced, "", "export")
		if r.code != exitOK || r.stdout != wantExport {
			t.Errorf("rendered export warning changed operational bytes: exit %d, stdout bytes %d, want %d", r.code, len(r.stdout), len(wantExport))
		}
		assertContains(t, r.stderr, "✦ ENVCTL / EXPORT", "⚠ Skipped GHOST. It is listed but missing from the Keychain.")
		if strings.Contains(r.stderr, second) {
			t.Error("rendered export warning exposed the synthetic value")
		}

		r = runBinary(t, base, third+"\n"+third+"\n", "ask", "CALLER_CRED", "--no-tui")
		if r.code != exitOK || r.stdout != "CALLER_CRED rotated\n" || r.stderr != "" {
			t.Errorf("plain ask: exit %d, stdout %q, stderr %q", r.code, r.stdout, r.stderr)
		}
		r = runBinary(t, base, "\n", "peek", "CALLER_CRED", "--no-tui")
		if r.code != exitOK || r.stdout != "CALLER_CRED peeked\n" || r.stderr != "" {
			t.Errorf("plain peek: exit %d, stdout %q, stderr %q", r.code, r.stdout, r.stderr)
		}
		r = runBinary(t, base, "", "list", "--no-tui")
		if r.code != exitOK || r.stdout != "CALLER_CRED\nGHOST\n" || r.stderr != "" {
			t.Errorf("plain list: exit %d, stdout %q, stderr %q", r.code, r.stdout, r.stderr)
		}
		r = runBinary(t, base, "", "list")
		if r.code != exitOK || r.stdout != "CALLER_CRED\nGHOST\n" || r.stderr != "" {
			t.Errorf("auto-suppressed piped list: exit %d, stdout %q, stderr %q", r.code, r.stdout, r.stderr)
		}
		r = runBinary(t, base, "", "export", "--no-tui")
		wantExport = "export CALLER_CRED='" + third + "'\n"
		if r.code != exitOK || r.stdout != wantExport || r.stderr != "envctl: warning: GHOST is indexed but missing from the Keychain; skipping\n" {
			t.Errorf("plain export: exit %d, stdout bytes %d, want %d, stderr %q", r.code, len(r.stdout), len(wantExport), r.stderr)
		}
	})

	t.Run("skill outcomes", func(t *testing.T) {
		ts := newThrowawayService(t)
		env, home := skillAcceptanceEnv(t, ts)
		env = append(env, "ENVCTL_TUI=always", "NO_COLOR=1")
		shared := filepath.Join(home, ".agents", "skills", "envctl")
		claude := filepath.Join(home, ".claude", "skills", "envctl")

		r := runBinary(t, env, "", "skill", "--dry-run")
		if r.code != exitOK || r.stderr != "" {
			t.Fatalf("rendered skill dry run: exit %d, stderr %q", r.code, r.stderr)
		}
		assertContains(t, r.stdout, "✦ ENVCTL / SKILL", "⇩  Installation targets", "Would install a skill copy.\n    Destination: "+shared, "Would create a link to the shared skill.\n    Destination: "+claude+"\n    Link to: "+shared, "This dry run made no changes.")

		r = runBinary(t, env, "\n", "skill")
		if r.code != exitUsage {
			t.Fatalf("rendered default refusal: exit %d, want %d", r.code, exitUsage)
		}
		assertContains(t, r.stdout, "↻  Confirmation", "Install these targets? [y/N]")
		assertContains(t, r.stderr, "✦ ENVCTL / ERROR", "✧  Result", "• Cancelled. Nothing was installed.")

		r = runBinary(t, env, "yes\n", "skill")
		if r.code != exitOK || r.stderr != "" {
			t.Fatalf("rendered skill installation: exit %d, stderr %q", r.code, r.stderr)
		}
		assertContains(t, r.stdout, "⇩  Installation targets", "Installed the skill copy.\n    Destination: "+shared, "Installed the link.\n    Destination: "+claude+"\n    Link to: "+shared, "✓ Changed 2 targets.")

		r = runBinary(t, env, "", "skill")
		if r.code != exitOK || r.stderr != "" {
			t.Fatalf("rendered current skill: exit %d, stderr %q", r.code, r.stderr)
		}
		assertContains(t, r.stdout, "✦ ENVCTL / SKILL", "⇩  Installation targets", "Skill copy is already current.\n    Destination: "+shared, "Link is already current.\n    Destination: "+claude+"\n    Link to: "+shared, "✓ 2 targets were already current.")

		if err := os.WriteFile(filepath.Join(shared, "SKILL.md"), []byte("different\n"), 0o644); err != nil {
			t.Fatalf("write differing skill: %v", err)
		}
		r = runBinary(t, env, "", "skill", "--dry-run")
		if r.code != exitOK {
			t.Fatalf("rendered replacement dry run: exit %d", r.code)
		}
		assertContains(t, r.stdout, "Would replace the destination with a skill copy.\n    Destination: "+shared, "Link is already current.\n    Destination: "+claude+"\n    Link to: "+shared)

		r = runBinary(t, env, "", "skill", "--yes")
		if r.code != exitUsage || r.stdout != "" {
			t.Fatalf("rendered replacement refusal: exit %d, stdout %q", r.code, r.stdout)
		}
		assertContains(t, r.stderr, "✦ ENVCTL / ERROR", "✧  Result", "✗ The skill would replace what is already at ~/.agents/skills/envctl.", "--force")

		r = runBinary(t, env, "", "skill", "--force", "--yes")
		if r.code != exitOK || r.stderr != "" {
			t.Fatalf("rendered forced installation: exit %d, stderr %q", r.code, r.stderr)
		}
		assertContains(t, r.stdout, "Would replace the destination with a skill copy.\n    Destination: "+shared, "Replaced the destination with a skill copy.\n    Destination: "+shared, "✓ Changed 1 target. 1 was already current.")

		r = runBinary(t, env, "", "skill", "--print")
		if r.code != exitOK || r.stdout != operator.Text || r.stderr != "" {
			t.Errorf("forced skill print: exit %d, exact output %v, stderr %q", r.code, r.stdout == operator.Text, r.stderr)
		}
		r = runBinary(t, env, "", "skill", "--no-tui")
		wantCurrent := "current copy " + shared + "\n" + "current symlink " + claude + " -> " + shared + "\n"
		if r.code != exitOK || r.stdout != wantCurrent || r.stderr != "" {
			t.Errorf("plain current skill: exit %d, stdout %q, stderr %q; want %q", r.code, r.stdout, r.stderr, wantCurrent)
		}
	})
}

func TestAcceptanceFreshTerminalRendering(t *testing.T) {
	t.Run("set and ask share masked Ember entry", func(t *testing.T) {
		ts := newThrowawayService(t)
		env, dir := acceptanceEnv(t, ts)
		ts.track("FRESH_CRED")
		env = append(env, "ENVCTL_TUI=never", "TERM=xterm-256color")

		first := "synthetic-acc-fresh-entry"
		raw := first + "x\x7f"
		transcript := filepath.Join(t.TempDir(), "set.log")
		r := runBinary(t, syntheticEnv(env, transcript), raw+"\n"+raw+"\n", "set", "FRESH_CRED")
		if r.code != exitOK || r.stdout != "FRESH_CRED set\n" || r.stderr != "" {
			t.Fatalf("rendered fresh set: exit %d, stdout %q, stderr %q", r.code, r.stdout, r.stderr)
		}
		window := readTranscript(t, transcript)
		layout := withoutColour(window)
		for _, want := range []string{
			"✦ ENVCTL / ENTRY", "Store a credential", "◇  Credential", "New credential",
			"✎  Value", "↻  Confirmation", "✧  Result", "•", "\b \b", "25 characters",
		} {
			if !strings.Contains(layout, want) {
				t.Errorf("set window missing %q", want)
			}
		}
		if !strings.Contains(window, "\x1b[1;38;5;223m✦ ENVCTL") {
			t.Error("set window missing the 256-colour light-ember primary heading")
		}
		if strings.Contains(window, first) {
			t.Error("set window contains the synthetic value")
		}
		if got := acceptanceKeychainValue(t, ts.name, "FRESH_CRED"); got != first {
			t.Errorf("backspace-edited set stored %d bytes, want %d", len(got), len(first))
		}

		second := "synthetic-acc-fresh-rotation"
		transcript = filepath.Join(t.TempDir(), "ask.log")
		noColour := append(append([]string{}, env...), "NO_COLOR=1")
		r = runBinary(t, syntheticEnv(noColour, transcript), second+"\n"+second+"\n", "ask", "FRESH_CRED")
		if r.code != exitOK || r.stdout != "FRESH_CRED rotated\n" || r.stderr != "" {
			t.Fatalf("rendered fresh ask: exit %d, stdout %q, stderr %q", r.code, r.stdout, r.stderr)
		}
		window = readTranscript(t, transcript)
		for _, want := range []string{"✦ ENVCTL / ENTRY", "Replace a credential", "◇  Credential", "Overwrite", "✧  Result", "28 characters"} {
			if !strings.Contains(window, want) {
				t.Errorf("ask window missing %q", want)
			}
		}
		if strings.Contains(window, "\x1b[") || strings.Contains(window, second) {
			t.Error("NO_COLOR ask window contains ANSI colour or the synthetic value")
		}
		if got := indexContent(t, dir); got != "envctl-index v1\nFRESH_CRED export\n" {
			t.Errorf("fresh entry changed the names index to %q", got)
		}
	})

	t.Run("entry mismatch cancellation timeout and launch failure", func(t *testing.T) {
		ts := newThrowawayService(t)
		env, _ := acceptanceEnv(t, ts)
		env = append(env, "NO_COLOR=1", "TERM=xterm-256color")

		transcript := filepath.Join(t.TempDir(), "mismatch.log")
		r := runBinary(t, syntheticEnv(env, transcript), "synthetic-acc-first\nsynthetic-acc-second\n", "set", "MISMATCH")
		if r.code != exitUsage || r.stdout != "" || !strings.Contains(r.stderr, "did not match") {
			t.Fatalf("mismatch: exit %d, stdout %q, stderr %q", r.code, r.stdout, r.stderr)
		}
		window := readTranscript(t, transcript)
		if !strings.Contains(window, "✧  Result") || !strings.Contains(window, "✗ Entries did not match") || strings.Contains(window, "synthetic-acc-first") || strings.Contains(window, "synthetic-acc-second") {
			t.Error("mismatch window lacks its failure closing or exposes an entered value")
		}

		transcript = filepath.Join(t.TempDir(), "cancel.log")
		r = runBinary(t, syntheticEnv(env, transcript), "", "set", "CANCELLED")
		if r.code != exitUsage || r.stdout != "" || !strings.Contains(r.stderr, "cancelled") {
			t.Fatalf("cancellation: exit %d, stdout %q, stderr %q", r.code, r.stdout, r.stderr)
		}
		if window := readTranscript(t, transcript); !strings.Contains(window, "✧  Result") || !strings.Contains(window, "✗ Entry cancelled") {
			t.Error("cancellation window missing its failure closing")
		}

		timeoutEnv := append(syntheticEnv(env, ""), "ENVCTL_TEST_ENTRY_SILENT=1", "ENVCTL_TEST_ENTRY_TIMEOUT=50ms")
		r = runBinary(t, timeoutEnv, "", "set", "TIMED_OUT")
		if r.code != exitUsage || r.stdout != "" || !strings.Contains(r.stderr, "timed out") {
			t.Errorf("entry timeout: exit %d, stdout %q, stderr %q", r.code, r.stdout, r.stderr)
		}

		r = runBinary(t, append(append([]string{}, env...), "ENVCTL_TERMINAL=bogus"), "", "set", "NO_WINDOW")
		if r.code != exitUsage || r.stdout != "" || !strings.Contains(r.stderr, "ENVCTL_TERMINAL") {
			t.Errorf("entry launch failure: exit %d, stdout %q, stderr %q", r.code, r.stdout, r.stderr)
		}
	})

	t.Run("peek contains fragments and clears every resolution", func(t *testing.T) {
		ts := newThrowawayService(t)
		env, dir := acceptanceEnv(t, ts)
		for _, nv := range []struct{ name, value string }{
			{"PEEK_CRED", "synthetic-acc-fresh-peek"},
			{"SHORT_CRED", "abcdefghijk"},
		} {
			ts.track(nv.name)
			if r := runSetSynthetic(t, env, nv.name, nv.value+"\n"+nv.value+"\n", ""); r.code != exitOK {
				t.Fatalf("seed %s: exit %d (stderr %q)", nv.name, r.code, r.stderr)
			}
		}
		before := indexContent(t, dir)
		env = append(env, "ENVCTL_TUI=never", "TERM=xterm-256color")

		transcript := filepath.Join(t.TempDir(), "peek.log")
		r := runBinary(t, syntheticEnv(env, transcript), "\n", "peek", "PEEK_CRED")
		if r.code != exitOK || r.stdout != "PEEK_CRED peeked\n" || r.stderr != "" {
			t.Fatalf("fresh peek: exit %d, stdout %q, stderr %q", r.code, r.stdout, r.stderr)
		}
		window := readTranscript(t, transcript)
		layout := withoutColour(window)
		for _, want := range []string{
			"✦ ENVCTL / PEEK", "Identify a credential", "◇  Credential", "◈  Permitted fragment",
			"synt…peek", "↻  Finish", "✧  Result", "✓ Peek complete", "\x1b[2J\x1b[3J\x1b[H",
		} {
			if !strings.Contains(layout, want) {
				t.Errorf("peek window missing %q", want)
			}
		}
		if !strings.Contains(window, "\x1b[1;38;5;223m✦ ENVCTL") {
			t.Error("peek window missing the 256-colour light-ember primary heading")
		}
		if strings.Contains(window, "synthetic-acc-fresh-peek") {
			t.Error("peek window contains the full synthetic value")
		}
		if strings.Index(window, "synt…peek") < 0 ||
			strings.Index(window, "\x1b[2J\x1b[3J\x1b[H") <= strings.Index(window, "synt…peek") {
			t.Error("the peek fragment must precede the clear sequence")
		}
		if strings.Contains(r.stdout, "synt…peek") || strings.Contains(r.stderr, "synt…peek") {
			t.Error("peek fragment reached the caller")
		}

		transcript = filepath.Join(t.TempDir(), "peek-cancel.log")
		r = runBinary(t, syntheticEnv(env, transcript), "", "peek", "PEEK_CRED")
		if r.code != exitUsage || r.stdout != "" || !strings.Contains(r.stderr, "cancelled") {
			t.Fatalf("peek cancellation: exit %d, stdout %q, stderr %q", r.code, r.stdout, r.stderr)
		}
		window = readTranscript(t, transcript)
		if !strings.Contains(withoutColour(window), "✧  Result") || !strings.Contains(withoutColour(window), "✗ Peek cancelled") || !strings.Contains(window, "\x1b[2J\x1b[3J\x1b[H") {
			t.Error("cancelled peek did not close and clear correctly")
		}

		transcript = filepath.Join(t.TempDir(), "peek-short.log")
		noColour := append(append([]string{}, env...), "NO_COLOR=1")
		r = runBinary(t, syntheticEnv(noColour, transcript), "\n", "peek", "SHORT_CRED")
		if r.code != exitUsage || r.stdout != "" || r.stderr != "envctl: SHORT_CRED is too short to peek safely\n" {
			t.Fatalf("short peek: exit %d, stdout %q, stderr %q", r.code, r.stdout, r.stderr)
		}
		window = readTranscript(t, transcript)
		if !strings.Contains(window, "⚠  Safety check") || !strings.Contains(window, "✧  Result") || !strings.Contains(window, "✗ Too short to peek safely") || strings.Contains(window, "✓ Peek complete") ||
			!strings.Contains(window, "\x1b[2J\x1b[3J\x1b[H") || strings.Contains(window, "\x1b[1;") {
			t.Error("short peek did not preserve its no-colour refusal and clearing")
		}
		for _, part := range []string{"abcdefghijk", "abcd", "hijk"} {
			if strings.Contains(window, part) {
				t.Error("short-value window exposes part of the synthetic value")
			}
		}

		r = runBinary(t, append(append([]string{}, env...), "ENVCTL_TERMINAL=bogus"), "", "peek", "PEEK_CRED")
		if r.code != exitUsage || r.stdout != "" || strings.Contains(r.stderr, "synt…peek") {
			t.Errorf("peek launch failure: exit %d, stdout %q, fragment in stderr %v", r.code, r.stdout, strings.Contains(r.stderr, "synt…peek"))
		}
		if got := indexContent(t, dir); got != before {
			t.Error("peek changed the names index")
		}
	})
}

// TestAcceptanceHelpSurfaceAndUsageErrors covers A1 against the compiled
// binary: discoverable help with copyable examples, and immediate
// names-only failures with a correct example on missing or invalid
// arguments.
func TestAcceptanceHelpSurfaceAndUsageErrors(t *testing.T) {
	ts := newThrowawayService(t)
	env, _ := acceptanceEnv(t, ts)
	for _, args := range [][]string{{"--help"}, {"set", "--help"}, {"list", "--help"}, {"export", "--help"}} {
		r := runBinary(t, env, "", args...)
		if r.code != exitOK {
			t.Errorf("%v: exit %d, want %d (stderr %q)", args, r.code, exitOK, r.stderr)
		}
		for _, want := range []string{"Usage:", "Examples:"} {
			if !strings.Contains(r.stdout, want) {
				t.Errorf("%v: help missing %q", args, want)
			}
		}
		if r.stderr != "" {
			t.Errorf("%v: unexpected stderr %q", args, r.stderr)
		}
	}
	root := runBinary(t, env, "", "--help")
	for _, command := range []string{"set NAME", "list [--json]", "export"} {
		if !strings.Contains(root.stdout, command) {
			t.Errorf("root help does not list the delivered command %q", command)
		}
	}

	usageCases := []struct {
		args    []string
		example string
	}{
		{[]string{"set"}, "envctl set API_TOKEN"},
		{[]string{"set", "1BAD"}, "envctl set API_TOKEN"},
		{[]string{"set", "A_NAME", "B_NAME"}, "envctl set API_TOKEN"},
		{[]string{"list", "--bogus"}, "envctl list"},
		{[]string{"export", "extra"}, "envctl export"},
		{[]string{"frobnicate"}, "envctl --help"},
	}
	for _, tc := range usageCases {
		transcript := filepath.Join(t.TempDir(), "window.log")
		r := runBinary(t, syntheticEnv(env, transcript), "", tc.args...)
		if r.code != exitUsage {
			t.Errorf("%v: exit %d, want %d", tc.args, r.code, exitUsage)
		}
		if r.stdout != "" {
			t.Errorf("%v: stdout must be empty on a usage failure, got %q", tc.args, r.stdout)
		}
		if !strings.Contains(r.stderr, "envctl: ") || !strings.Contains(r.stderr, tc.example) {
			t.Errorf("%v: stderr must be a names-only error carrying example %q, got %q", tc.args, tc.example, r.stderr)
		}
		if _, err := os.Stat(transcript); !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("%v: a terminal was launched for invalid arguments", tc.args)
		}
	}
}

func TestAcceptanceGlobalControls(t *testing.T) {
	ts := newThrowawayService(t)
	env, home := skillAcceptanceEnv(t, ts)
	r := runBinary(t, env, "", "--tui", "--version")
	if r.code != exitOK || r.stdout != "envctl "+envctlVersion+"\n" || r.stderr != "" {
		t.Errorf("global version: exit %d, stdout %q, stderr %q", r.code, r.stdout, r.stderr)
	}
	for _, args := range [][]string{
		{"--no-interaction", "set", "NO_WINDOW"},
		{"ask", "NO_WINDOW", "--no-interaction"},
		{"peek", "--no-interaction", "NO_WINDOW"},
	} {
		transcript := filepath.Join(t.TempDir(), "window.log")
		r := runBinary(t, syntheticEnv(env, transcript), "", args...)
		if r.code != exitUsage || r.stdout != "" || !strings.Contains(r.stderr, "requires interaction") {
			t.Errorf("%v did not refuse interaction: exit %d, stdout %q, stderr %q", args, r.code, r.stdout, r.stderr)
		}
		if _, err := os.Stat(transcript); !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("%v launched a window", args)
		}
	}
	r = runBinary(t, env, "yes\n", "skill", "--no-interaction")
	if r.code != exitUsage || r.stdout != "" || !strings.Contains(r.stderr, "requires --yes") {
		t.Errorf("unapproved skill installation did not fail before prompting: exit %d", r.code)
	}
	if entries, err := os.ReadDir(home); err != nil || len(entries) != 0 {
		t.Fatal("an unapproved skill installation changed its home")
	}
	r = runBinary(t, env, "", "--no-interaction", "skill", "--yes")
	if r.code != exitOK || strings.Contains(r.stdout, "[y/N]") || r.stderr != "" {
		t.Errorf("explicit skill installation did not proceed without a prompt: exit %d", r.code)
	}
}

func TestAcceptanceSkillPrintHelpAndUsage(t *testing.T) {
	ts := newThrowawayService(t)
	env, home := skillAcceptanceEnv(t, ts)

	r := runBinary(t, env, "", "skill", "--print")
	if r.code != exitOK {
		t.Fatalf("skill --print: exit %d, want %d (stderr %q)", r.code, exitOK, r.stderr)
	}
	want, err := os.ReadFile(filepath.Join("operator-skill", "SKILL.md"))
	if err != nil {
		t.Fatalf("read bundled skill fixture: %v", err)
	}
	if r.stdout != string(want) {
		t.Error("skill --print must emit exactly the bundled SKILL.md")
	}
	for _, required := range []string{
		"envctl-version: 0.6.0",
		"envctl list",
		"envctl ask API_TOKEN",
		"envctl ask API_TOKEN --hide",
		"envctl --no-interaction remove API_TOKEN --yes",
		"API_TOKEN set",
		"API_TOKEN rotated",
		"envctl run --only API_TOKEN -- ./my-command",
		"envctl set API_TOKEN --hide",
		"envctl peek API_TOKEN",
		"envctl export --only API_TOKEN",
		"Never request, capture, print, inspect, or transmit credential values or redacted fragments.",
	} {
		if !strings.Contains(r.stdout, required) {
			t.Errorf("printed skill missing %q", required)
		}
	}
	for _, forbidden := range []string{"envctl wait"} {
		if strings.Contains(r.stdout, forbidden) {
			t.Errorf("printed skill advertises %q", forbidden)
		}
	}
	if r.stderr != "" {
		t.Errorf("skill --print: unexpected stderr %q", r.stderr)
	}

	for _, args := range [][]string{{"--help"}, {"skill", "--help"}} {
		r = runBinary(t, env, "", args...)
		if r.code != exitOK || !strings.Contains(r.stdout, "Examples:") {
			t.Errorf("%v: exit %d or missing examples (stderr %q)", args, r.code, r.stderr)
		}
		if args[0] == "--help" && !strings.Contains(r.stdout, "skill") {
			t.Error("root help does not list skill")
		}
	}
	for _, tc := range []struct {
		args    []string
		example string
	}{
		{[]string{"skill", "--print", "--yes"}, "envctl skill --print"},
		{[]string{"skill", "--dry-run", "--yes"}, "envctl skill --dry-run"},
		{[]string{"skill", "--agent", "bogus"}, "envctl skill [--agent agents|claude]"},
		{[]string{"skill", "--bogus"}, "envctl skill --help"},
	} {
		r = runBinary(t, env, "", tc.args...)
		if r.code != exitUsage {
			t.Errorf("%v: exit %d, want %d", tc.args, r.code, exitUsage)
		}
		if r.stdout != "" {
			t.Errorf("%v: stdout must be empty, got %q", tc.args, r.stdout)
		}
		if !strings.Contains(r.stderr, tc.example) {
			t.Errorf("%v: stderr missing example %q, got %q", tc.args, tc.example, r.stderr)
		}
	}
	entries, err := os.ReadDir(home)
	if err != nil {
		t.Fatalf("read disposable home: %v", err)
	}
	if len(entries) != 0 {
		t.Error("read-only skill commands wrote into the disposable home")
	}
}

func TestAcceptanceSkillInstallationLifecycle(t *testing.T) {
	ts := newThrowawayService(t)
	env, home := skillAcceptanceEnv(t, ts)
	shared := filepath.Join(home, ".agents", "skills", "envctl")
	claude := filepath.Join(home, ".claude", "skills", "envctl")

	r := runBinary(t, env, "", "skill", "--yes")
	if r.code != exitOK {
		t.Fatalf("skill --yes: exit %d, want %d (stderr %q)", r.code, exitOK, r.stderr)
	}
	for _, required := range []string{
		"source version: 0.6.0",
		"installed copy " + shared,
		"installed symlink " + claude + " -> " + shared,
	} {
		if !strings.Contains(r.stdout, required) {
			t.Errorf("installation output missing %q", required)
		}
	}
	content, err := os.ReadFile(filepath.Join(shared, "SKILL.md"))
	if err != nil || string(content) != operator.Text {
		t.Errorf("installed shared copy does not match the bundle (read error %v)", err)
	}
	linkTo, err := os.Readlink(claude)
	if err != nil || linkTo != shared {
		t.Errorf("installed Claude link = %q, want %q (read error %v)", linkTo, shared, err)
	}

	r = runBinary(t, env, "", "skill")
	wantCurrent := "current copy " + shared + "\n" +
		"current symlink " + claude + " -> " + shared + "\n"
	if r.code != exitOK || r.stdout != wantCurrent {
		t.Errorf("current installation: exit %d, stdout:\n%s\nwant:\n%s", r.code, r.stdout, wantCurrent)
	}

	oldShared := []byte("old shared installation\n")
	if err := os.WriteFile(filepath.Join(shared, "SKILL.md"), oldShared, 0o644); err != nil {
		t.Fatalf("write old shared skill: %v", err)
	}
	if err := os.Remove(claude); err != nil {
		t.Fatalf("remove current Claude link: %v", err)
	}
	if err := os.Symlink(filepath.Join(home, "old-claude"), claude); err != nil {
		t.Fatalf("write old Claude link: %v", err)
	}
	r = runBinary(t, env, "", "skill", "--yes")
	if r.code != exitUsage {
		t.Errorf("replacement without force: exit %d, want %d", r.code, exitUsage)
	}
	for _, required := range []string{shared, claude, "--force"} {
		if !strings.Contains(r.stderr, required) {
			t.Errorf("refusal missing %q: %q", required, r.stderr)
		}
	}
	content, _ = os.ReadFile(filepath.Join(shared, "SKILL.md"))
	linkTo, _ = os.Readlink(claude)
	if string(content) != string(oldShared) || linkTo != filepath.Join(home, "old-claude") {
		t.Error("refusal changed a differing target")
	}

	r = runBinary(t, env, "n\n", "skill", "--force")
	if r.code != exitUsage {
		t.Errorf("declined forced replacement: exit %d, want %d", r.code, exitUsage)
	}
	content, _ = os.ReadFile(filepath.Join(shared, "SKILL.md"))
	if string(content) != string(oldShared) {
		t.Error("declined forced replacement changed the shared copy")
	}

	r = runBinary(t, env, "", "skill", "--force", "--yes")
	if r.code != exitOK {
		t.Fatalf("forced replacement: exit %d, want %d (stderr %q)", r.code, exitOK, r.stderr)
	}
	content, _ = os.ReadFile(filepath.Join(shared, "SKILL.md"))
	linkTo, _ = os.Readlink(claude)
	if string(content) != operator.Text || linkTo != shared {
		t.Error("explicit force did not replace both differing targets")
	}
}

func TestAcceptanceSkillInteractiveConfirmation(t *testing.T) {
	ts := newThrowawayService(t)
	env, home := skillAcceptanceEnv(t, ts)
	r := runBinary(t, env, "yes\n", "skill")
	if r.code != exitOK {
		t.Fatalf("confirmed installation: exit %d, want %d (stderr %q)", r.code, exitOK, r.stderr)
	}
	if !strings.Contains(r.stdout, "[y/N]") {
		t.Error("interactive installation did not show its confirmation prompt")
	}
	content, err := os.ReadFile(filepath.Join(home, ".agents", "skills", "envctl", "SKILL.md"))
	if err != nil || string(content) != operator.Text {
		t.Errorf("confirmed installation did not write the bundled copy (read error %v)", err)
	}
}

func TestAcceptanceSkillAgentSelection(t *testing.T) {
	for _, agent := range []string{"agents", "claude"} {
		t.Run(agent, func(t *testing.T) {
			ts := newThrowawayService(t)
			env, home := skillAcceptanceEnv(t, ts)
			shared := filepath.Join(home, ".agents", "skills", "envctl")
			claude := filepath.Join(home, ".claude", "skills", "envctl")
			selected, other := shared, claude
			if agent == "claude" {
				selected, other = claude, shared
			}
			r := runBinary(t, env, "", "skill", "--dry-run", "--agent", agent)
			want := "source version: 0.6.0\ncreate copy " + selected + "\n"
			if r.code != exitOK || r.stdout != want {
				t.Errorf("selected dry-run: exit %d, stdout:\n%s\nwant:\n%s", r.code, r.stdout, want)
			}
			r = runBinary(t, env, "", "skill", "--agent", agent, "--yes")
			if r.code != exitOK {
				t.Fatalf("selected installation: exit %d, want %d (stderr %q)", r.code, exitOK, r.stderr)
			}
			info, err := os.Lstat(selected)
			if err != nil || !info.IsDir() {
				t.Errorf("selected target is not a real copy (stat error %v)", err)
			}
			content, err := os.ReadFile(filepath.Join(selected, "SKILL.md"))
			if err != nil || string(content) != operator.Text {
				t.Errorf("selected copy does not match the bundle (read error %v)", err)
			}
			if _, err := os.Lstat(other); !errors.Is(err, fs.ErrNotExist) {
				t.Error("selected installation wrote the unselected target")
			}
		})
	}
}

func TestAcceptanceSkillInstallationFailureExitsSystem(t *testing.T) {
	ts := newThrowawayService(t)
	env, home := skillAcceptanceEnv(t, ts)
	if err := os.WriteFile(filepath.Join(home, ".agents"), []byte("blocks installation\n"), 0o644); err != nil {
		t.Fatalf("write blocking parent: %v", err)
	}
	r := runBinary(t, env, "", "skill", "--agent", "agents", "--yes")
	if r.code != exitSystem {
		t.Errorf("installation failure: exit %d, want %d", r.code, exitSystem)
	}
}

func TestAcceptanceSkillDryRunUsesIsolatedHome(t *testing.T) {
	ts := newThrowawayService(t)
	env, home := skillAcceptanceEnv(t, ts)
	shared := filepath.Join(home, ".agents", "skills", "envctl")
	claude := filepath.Join(home, ".claude", "skills", "envctl")

	r := runBinary(t, env, "", "skill", "--dry-run")
	if r.code != exitOK {
		t.Fatalf("skill --dry-run: exit %d, want %d (stderr %q)", r.code, exitOK, r.stderr)
	}
	want := "source version: 0.6.0\n" +
		"create copy " + shared + "\n" +
		"create symlink " + claude + " -> " + shared + "\n"
	if r.stdout != want {
		t.Errorf("dry-run output:\n%s\nwant:\n%s", r.stdout, want)
	}
	if r.stderr != "" {
		t.Errorf("expected empty stderr, got %q", r.stderr)
	}
	entries, err := os.ReadDir(home)
	if err != nil {
		t.Fatalf("read disposable home: %v", err)
	}
	if len(entries) != 0 {
		t.Error("skill --dry-run wrote into the disposable home")
	}
}

func assertSkillAcceptanceContains(t *testing.T, output string, wants ...string) {
	t.Helper()
	for _, want := range wants {
		if !strings.Contains(output, want) {
			t.Errorf("output missing %q: %q", want, output)
		}
	}
}

func TestAcceptanceSkillTargetChangeRequiresFreshPlan(t *testing.T) {
	t.Run("create plan", func(t *testing.T) {
		ts := newThrowawayService(t)
		env, home := skillAcceptanceEnv(t, ts)
		shared := filepath.Join(home, ".agents", "skills", "envctl")
		claude := filepath.Join(home, ".claude", "skills", "envctl")
		env = append(env,
			"ENVCTL_TEST_SKILL_TARGET="+shared,
			"ENVCTL_TEST_SKILL_TARGET_CHANGE=foreign",
		)
		r := runBinary(t, env, "", "skill", "--yes", "--force")
		if r.code != exitUsage {
			t.Fatalf("changed create target: exit %d, want %d (stderr %q)", r.code, exitUsage, r.stderr)
		}
		assertSkillAcceptanceContains(t, r.stderr, "changed since the installation plan", "fresh plan", "--force")
		content, err := os.ReadFile(filepath.Join(shared, "SKILL.md"))
		if err != nil || string(content) != "synthetic foreign target\n" {
			t.Errorf("stale create plan replaced foreign content (read error %v)", err)
		}
		if _, err := os.Lstat(claude); !errors.Is(err, fs.ErrNotExist) {
			t.Error("installation continued to another target after the race refusal")
		}
	})

	t.Run("current plan", func(t *testing.T) {
		ts := newThrowawayService(t)
		env, home := skillAcceptanceEnv(t, ts)
		shared := filepath.Join(home, ".agents", "skills", "envctl")
		claude := filepath.Join(home, ".claude", "skills", "envctl")
		if r := runBinary(t, env, "", "skill", "--yes"); r.code != exitOK {
			t.Fatalf("initial installation: exit %d (stderr %q)", r.code, r.stderr)
		}
		if err := os.Remove(claude); err != nil {
			t.Fatalf("remove second target to exercise the current plan: %v", err)
		}
		env = append(env,
			"ENVCTL_TEST_SKILL_TARGET="+shared,
			"ENVCTL_TEST_SKILL_TARGET_CHANGE=foreign",
		)
		r := runBinary(t, env, "", "skill", "--yes", "--force")
		if r.code != exitUsage {
			t.Fatalf("changed current target: exit %d, want %d (stderr %q)", r.code, exitUsage, r.stderr)
		}
		assertSkillAcceptanceContains(t, r.stderr, "changed since the installation plan", "fresh plan", "--force")
		content, err := os.ReadFile(filepath.Join(shared, "SKILL.md"))
		if err != nil || string(content) != "synthetic foreign target\n" {
			t.Errorf("stale current plan replaced foreign content (read error %v)", err)
		}
		if _, err := os.Lstat(claude); !errors.Is(err, fs.ErrNotExist) {
			t.Error("installation created another target after the current-plan refusal")
		}
	})
}

func TestAcceptanceSkillRollbackPreservesPriorTarget(t *testing.T) {
	for _, mode := range []string{"replacement", "rollback"} {
		t.Run(mode+" failure", func(t *testing.T) {
			ts := newThrowawayService(t)
			env, home := skillAcceptanceEnv(t, ts)
			shared := filepath.Join(home, ".agents", "skills", "envctl")
			writeBundledSkill(t, shared)
			prior := []byte("synthetic compiled prior target\n")
			if err := os.WriteFile(filepath.Join(shared, "SKILL.md"), prior, 0o644); err != nil {
				t.Fatalf("write prior target: %v", err)
			}
			env = append(env,
				"ENVCTL_TEST_SKILL_TARGET="+shared,
				"ENVCTL_TEST_SKILL_RENAME_FAILURE="+mode,
			)
			r := runBinary(t, env, "", "skill", "--agent", "agents", "--yes", "--force")
			if r.code != exitSystem {
				t.Fatalf("injected %s failure: exit %d, want %d (stderr %q)", mode, r.code, exitSystem, r.stderr)
			}
			if mode == "replacement" {
				content, err := os.ReadFile(filepath.Join(shared, "SKILL.md"))
				if err != nil || string(content) != string(prior) {
					t.Errorf("compiled rollback did not restore the prior target (read error %v)", err)
				}
				assertSkillAcceptanceContains(t, r.stderr, "prior target restored at "+shared)
				return
			}
			staging, err := filepath.Glob(filepath.Join(filepath.Dir(shared), ".envctl-install-*"))
			if err != nil || len(staging) != 1 {
				t.Fatalf("recoverable staging = %v, want one directory (error %v)", staging, err)
			}
			previous := filepath.Join(staging[0], "previous", "SKILL.md")
			content, err := os.ReadFile(previous)
			if err != nil || string(content) != string(prior) {
				t.Errorf("compiled rollback failure lost the prior target (read error %v)", err)
			}
			assertSkillAcceptanceContains(t, r.stderr, "rollback failed", filepath.Dir(previous))
		})
	}
}

func TestAcceptanceSkillCleanupFailureIsTruthfulAndRecoverable(t *testing.T) {
	ts := newThrowawayService(t)
	env, home := skillAcceptanceEnv(t, ts)
	shared := filepath.Join(home, ".agents", "skills", "envctl")
	writeBundledSkill(t, shared)
	prior := []byte("synthetic cleanup-failure prior target\n")
	if err := os.WriteFile(filepath.Join(shared, "SKILL.md"), prior, 0o644); err != nil {
		t.Fatalf("write prior target: %v", err)
	}
	env = append(env, "ENVCTL_TEST_SKILL_CLEANUP_FAILURE=1")
	r := runBinary(t, env, "", "skill", "--agent", "agents", "--yes", "--force")
	if r.code != exitSystem {
		t.Fatalf("cleanup failure: exit %d, want %d (stderr %q)", r.code, exitSystem, r.stderr)
	}
	if strings.Contains(r.stdout, "installed copy") {
		t.Errorf("cleanup failure printed a success receipt: %q", r.stdout)
	}
	staging, err := filepath.Glob(filepath.Join(filepath.Dir(shared), ".envctl-install-*"))
	if err != nil || len(staging) != 1 {
		t.Fatalf("retained staging = %v, want one directory (error %v)", staging, err)
	}
	info, err := os.Stat(staging[0])
	if err != nil {
		t.Fatalf("stat private staging: %v", err)
	}
	if info.Mode().Perm() != 0o700 {
		t.Errorf("private staging mode = %v, want 0700", info.Mode().Perm())
	}
	previous := filepath.Join(staging[0], "previous", "SKILL.md")
	content, err := os.ReadFile(previous)
	if err != nil || string(content) != string(prior) {
		t.Errorf("prior target is not recoverable after cleanup failure (read error %v)", err)
	}
	assertSkillAcceptanceContains(t, r.stderr, "cleanup failed", filepath.Dir(previous))
	content, err = os.ReadFile(filepath.Join(shared, "SKILL.md"))
	if err != nil || string(content) != operator.Text {
		t.Errorf("compiled staged replacement did not complete (read error %v)", err)
	}
}

func TestAcceptanceDocumentedSourceInstallation(t *testing.T) {
	home := t.TempDir()
	binDir := filepath.Join(home, ".local", "bin")
	if err := os.MkdirAll(binDir, 0o755); err != nil {
		t.Fatalf("create disposable PATH directory: %v", err)
	}
	binary := filepath.Join(binDir, "envctl")
	build := func() {
		t.Helper()
		cmd := exec.Command("go", "build", "-trimpath", "-o", binary, ".")
		if output, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("documented source build: %v\n%s", err, output)
		}
	}
	build()
	build()
	env := []string{
		"HOME=" + home,
		"ENVCTL_DIR=" + filepath.Join(home, ".config", "envctl"),
		"ENVCTL_SERVICE=envctl_documentation_synthetic",
		"ENVCTL_TUI=never",
		"PATH=" + binDir + ":/usr/bin:/bin",
	}
	runInstalled := func(args ...string) acceptanceRun {
		t.Helper()
		cmd := exec.Command(binary, args...)
		cmd.Env = env
		var stdout, stderr bytes.Buffer
		cmd.Stdout = &stdout
		cmd.Stderr = &stderr
		err := cmd.Run()
		code := 0
		if err != nil {
			var exitErr *exec.ExitError
			if !errors.As(err, &exitErr) {
				t.Fatalf("run documented binary %v: %v", args, err)
			}
			code = exitErr.ExitCode()
		}
		return acceptanceRun{code: code, stdout: stdout.String(), stderr: stderr.String()}
	}
	if r := runInstalled("--version"); r.code != exitOK || r.stdout != "envctl 0.6.0\n" || r.stderr != "" {
		t.Errorf("installed version: exit %d, stdout %q, stderr %q", r.code, r.stdout, r.stderr)
	}
	if r := runInstalled("--help"); r.code != exitOK || !strings.Contains(r.stdout, "envctl skill --print") {
		t.Errorf("installed root help: exit %d, stderr %q", r.code, r.stderr)
	}
	shared := filepath.Join(home, ".agents", "skills", "envctl")
	if r := runInstalled("skill", "--dry-run", "--agent", "agents"); r.code != exitOK ||
		r.stdout != "source version: 0.6.0\ncreate copy "+shared+"\n" || r.stderr != "" {
		t.Errorf("documented selected dry run: exit %d, stdout %q, stderr %q", r.code, r.stdout, r.stderr)
	}
	if r := runInstalled("skill", "--agent", "agents", "--yes"); r.code != exitOK || r.stderr != "" {
		t.Fatalf("documented skill installation: exit %d, stderr %q", r.code, r.stderr)
	}
	content, err := os.ReadFile(filepath.Join(shared, "SKILL.md"))
	if err != nil || string(content) != operator.Text {
		t.Errorf("documented skill installation differs from bundle (read error %v)", err)
	}
	if err := os.WriteFile(filepath.Join(home, ".zshrc"), []byte("eval \"$(envctl export)\"\n"), 0o600); err != nil {
		t.Fatalf("write disposable shell hook: %v", err)
	}
	shell := exec.Command("/bin/zsh", "-fc", "source \"$HOME/.zshrc\"; envctl list")
	shell.Env = env
	if output, err := shell.CombinedOutput(); err != nil || len(output) != 0 {
		t.Errorf("documented shell integration: output %q, error %v", output, err)
	}
	if r := runInstalled("doctor"); r.code != exitOK || r.stderr != "" {
		t.Errorf("documented health check: exit %d, stdout %q, stderr %q", r.code, r.stdout, r.stderr)
	} else {
		assertSkillAcceptanceContains(t, r.stdout, "ok: envctl 0.6.0 on PATH", "ok: shell export hook present")
	}
}

func TestAcceptanceConformanceGuardedShellHook(t *testing.T) {
	cmd := exec.Command("env", "-i", "HOME="+t.TempDir(), "PATH=/usr/bin:/bin", "/bin/zsh", "-c",
		`command -v envctl >/dev/null 2>&1 && eval "$(envctl export)"; print SHELL_OK`)
	output, err := cmd.CombinedOutput()
	if err != nil || string(output) != "SHELL_OK\n" {
		t.Errorf("guarded shell hook without envctl: output %q, error %v", output, err)
	}
}

// TestAcceptanceSetRoundTripThroughRealKeychain covers A2 and A4: a full
// set through the synthetic launcher into the real Keychain, names-only
// caller output, the new-versus-overwrite prompt, and replacement without
// duplication.
func TestAcceptanceSetRoundTripThroughRealKeychain(t *testing.T) {
	ts := newThrowawayService(t)
	env, dir := acceptanceEnv(t, ts)
	ts.track("MY_TOKEN")

	value := "synthetic-acc-set-value-1"
	transcript := filepath.Join(t.TempDir(), "window.log")
	r := runSetSynthetic(t, env, "MY_TOKEN", value+"\n"+value+"\n", transcript)
	if r.code != exitOK {
		t.Fatalf("set: exit %d, want %d (stderr %q)", r.code, exitOK, r.stderr)
	}
	if r.stdout != "MY_TOKEN set\n" {
		t.Errorf("stdout = %q, want exactly the names-only result", r.stdout)
	}
	if r.stderr != "" {
		t.Errorf("expected empty stderr, got %q", r.stderr)
	}
	window := readTranscript(t, transcript)
	if !strings.Contains(window, "MY_TOKEN") || !strings.Contains(window, "New credential") {
		t.Errorf("prompt must name the credential and identify a new credential (A2), transcript %q", window)
	}
	if strings.Contains(window, value) {
		t.Error("window transcript contains the synthetic value")
	}
	if got := indexContent(t, dir); got != "envctl-index v1\nMY_TOKEN export\n" {
		t.Errorf("index = %q, want exactly %q", got, "MY_TOKEN\n")
	}

	// Re-setting replaces the value: the prompt identifies an overwrite
	// and the index keeps a single entry.
	value2 := "synthetic-acc-set-value-2"
	transcript2 := filepath.Join(t.TempDir(), "window2.log")
	r = runSetSynthetic(t, env, "MY_TOKEN", value2+"\n"+value2+"\n", transcript2)
	if r.code != exitOK {
		t.Fatalf("re-set: exit %d, want %d (stderr %q)", r.code, exitOK, r.stderr)
	}
	if !strings.Contains(readTranscript(t, transcript2), "Overwrite") {
		t.Error("prompt must identify an overwrite (A2)")
	}
	if got := indexContent(t, dir); got != "envctl-index v1\nMY_TOKEN export\n" {
		t.Errorf("index = %q, want a single MY_TOKEN entry (A4)", got)
	}

	// The Keychain holds the replacement value byte-identically; the
	// comparison is in memory and never logged.
	cmd := exec.Command(store.SecurityPath, "find-generic-password", "-a", "MY_TOKEN", "-s", ts.name, "-w")
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = io.Discard
	if err := cmd.Run(); err != nil {
		t.Fatalf("read back MY_TOKEN from the Keychain: %v", err)
	}
	if got := strings.TrimSuffix(out.String(), "\n"); got != value2 {
		t.Errorf("Keychain value for MY_TOKEN did not byte-match the replacement (%d bytes, want %d)", len(got), len(value2))
	}
}

// TestAcceptanceSetFailuresStoreNothing covers A3: mismatched entry,
// cancellation, invalid value and failure to open the entry terminal all
// exit 1 with a names-only error, leaving the Keychain and index
// untouched.
func TestAcceptanceSetFailuresStoreNothing(t *testing.T) {
	ts := newThrowawayService(t)
	env, dir := acceptanceEnv(t, ts)
	ts.track("FAIL_CRED")
	entryFailures := []struct {
		label      string
		keystrokes string
		wantErr    string
	}{
		{"mismatch", "synthetic-acc-first\nsynthetic-acc-second\n", "did not match"},
		{"cancellation", "", "cancelled"},
		{"invalid value", "\n\n", "value"},
	}
	for _, tc := range entryFailures {
		r := runSetSynthetic(t, env, "FAIL_CRED", tc.keystrokes, "")
		if r.code != exitUsage {
			t.Errorf("%s: exit %d, want %d", tc.wantErr, r.code, exitUsage)
		}
		if r.stdout != "" {
			t.Errorf("%s: stdout must be empty on an entry failure, got %q", tc.wantErr, r.stdout)
		}
		if !strings.Contains(r.stderr, "FAIL_CRED") || !strings.Contains(r.stderr, tc.wantErr) {
			t.Errorf("%s: stderr must name the credential and the failure, got %q", tc.wantErr, r.stderr)
		}
		for _, marker := range []string{"synthetic-acc-first", "synthetic-acc-second"} {
			if strings.Contains(r.stderr, marker) {
				t.Errorf("%s: stderr must never contain an entered value", tc.wantErr)
			}
		}
		if keychainItemExists(ts.name, "FAIL_CRED") {
			t.Errorf("%s: a Keychain item exists after a failed set (A3)", tc.wantErr)
		}
		if strings.Contains(indexContent(t, dir), "FAIL_CRED") {
			t.Errorf("%s: the index names FAIL_CRED after a failed set (A3)", tc.wantErr)
		}
	}

	// Failure to open the entry terminal: an invalid ENVCTL_TERMINAL makes
	// launcher selection fail before any window is attempted, so this is
	// safe to run against the production launcher path.
	r := runBinary(t, append(append([]string{}, env...), "ENVCTL_TERMINAL=bogus"), "", "set", "FAIL_CRED")
	if r.code != exitUsage {
		t.Errorf("launch failure: exit %d, want %d", r.code, exitUsage)
	}
	if !strings.Contains(r.stderr, "FAIL_CRED") || !strings.Contains(r.stderr, "ENVCTL_TERMINAL") {
		t.Errorf("launch failure: stderr must name the credential and the setting, got %q", r.stderr)
	}
	if keychainItemExists(ts.name, "FAIL_CRED") {
		t.Error("launch failure: a Keychain item exists after a failed set (A3)")
	}
	if strings.Contains(indexContent(t, dir), "FAIL_CRED") {
		t.Error("launch failure: the index names FAIL_CRED after a failed set (A3)")
	}
}

// TestAcceptanceListAndExportShapes covers A5 and the shape of A6 and A7:
// exact plain and JSON list output, exact export lines, and empty-state
// behaviour for all three.
func TestAcceptanceListAndExportShapes(t *testing.T) {
	ts := newThrowawayService(t)
	env, _ := acceptanceEnv(t, ts)

	// Empty state: no plain output, an empty JSON object, no export
	// output, all exit 0 (A5, A7).
	for _, args := range [][]string{{"list"}, {"export"}} {
		r := runBinary(t, env, "", args...)
		if r.code != exitOK {
			t.Errorf("%v on empty state: exit %d, want %d", args, r.code, exitOK)
		}
		if r.stdout != "" {
			t.Errorf("%v on empty state must print nothing, got %q", args, r.stdout)
		}
		if r.stderr != "" {
			t.Errorf("%v on empty state: unexpected stderr %q", args, r.stderr)
		}
	}
	r := runBinary(t, env, "", "list", "--json")
	if r.stdout != "{\"names\":[],\"hidden\":[]}\n" {
		t.Errorf("list --json on empty state = %q, want exactly %q", r.stdout, "{\"names\":[],\"hidden\":[]}\n")
	}

	// Populated state: exact sorted output in every form (A5, A6).
	ts.track("ZEBRA")
	ts.track("ALPHA")
	if r := runSetSynthetic(t, env, "ZEBRA", "synthetic-acc-zebra'quote\nsynthetic-acc-zebra'quote\n", ""); r.code != exitOK {
		t.Fatalf("set ZEBRA: exit %d (stderr %q)", r.code, r.stderr)
	}
	if r := runSetSynthetic(t, env, "ALPHA", "synthetic-acc-alpha\nsynthetic-acc-alpha\n", ""); r.code != exitOK {
		t.Fatalf("set ALPHA: exit %d (stderr %q)", r.code, r.stderr)
	}
	r = runBinary(t, env, "", "list")
	if r.stdout != "ALPHA\nZEBRA\n" {
		t.Errorf("list = %q, want exactly %q", r.stdout, "ALPHA\nZEBRA\n")
	}
	r = runBinary(t, env, "", "list", "--json")
	if r.stdout != "{\"names\":[\"ALPHA\",\"ZEBRA\"],\"hidden\":[]}\n" {
		t.Errorf("list --json = %q, want exactly the one-object form", r.stdout)
	}
	// Export output is compared in memory and never logged (A9).
	wantExport := "export ALPHA='synthetic-acc-alpha'\n" +
		"export ZEBRA='synthetic-acc-zebra'\\''quote'\n"
	r = runBinary(t, env, "", "export")
	if r.code != exitOK {
		t.Fatalf("export: exit %d, want %d (stderr %q)", r.code, exitOK, r.stderr)
	}
	if r.stdout != wantExport {
		t.Errorf("export output mismatch: got %d bytes, want %d", len(r.stdout), len(wantExport))
	}
}

// TestAcceptanceExportNastyValuesRoundTrip covers A6 against the real
// Keychain and the real zsh, batch and interactive: every character class
// must round-trip byte-identically through the whole pipeline.
func TestAcceptanceExportNastyValuesRoundTrip(t *testing.T) {
	ts := newThrowawayService(t)
	env, _ := acceptanceEnv(t, ts)
	for _, nv := range nastyExportValues {
		ts.track(nv.name)
		if r := runSetSynthetic(t, env, nv.name, nv.value+"\n"+nv.value+"\n", ""); r.code != exitOK {
			t.Fatalf("set %s: exit %d (stderr %q)", nv.name, r.code, r.stderr)
		}
	}
	r := runBinary(t, env, "", "export")
	if r.code != exitOK {
		t.Fatalf("export: exit %d, want %d (stderr %q)", r.code, exitOK, r.stderr)
	}
	// The export text stays in memory: it feeds zsh through a pipe and is
	// never written to a file or logged.
	zshRoundTripSafe(t, false, r.stdout, nastyExportValues)
	zshRoundTripSafe(t, true, r.stdout, nastyExportValues)
}

// TestAcceptanceExportMissingItemWarnsAndSkips covers the A7 missing-item
// path against the real Keychain: an indexed name with no Keychain item
// warns names-only on stderr, is skipped, and export still exits 0.
func TestAcceptanceExportMissingItemWarnsAndSkips(t *testing.T) {
	ts := newThrowawayService(t)
	env, dir := acceptanceEnv(t, ts)
	ts.track("PRESENT")
	if r := runSetSynthetic(t, env, "PRESENT", "synthetic-acc-present\nsynthetic-acc-present\n", ""); r.code != exitOK {
		t.Fatalf("set PRESENT: exit %d (stderr %q)", r.code, r.stderr)
	}
	if err := os.WriteFile(filepath.Join(dir, "names"), []byte("GHOST\nPRESENT\n"), 0o600); err != nil {
		t.Fatalf("write index: %v", err)
	}
	r := runBinary(t, env, "", "export")
	if r.code != exitOK {
		t.Fatalf("export: exit %d, want %d: a missing item must not fail export (A7)", r.code, exitOK)
	}
	if !strings.Contains(r.stderr, "GHOST") || !strings.Contains(r.stderr, "warning") {
		t.Errorf("stderr must carry a names-only warning for GHOST, got %q", r.stderr)
	}
	if strings.Contains(r.stderr, "synthetic-acc-present") {
		t.Error("stderr must never contain a value")
	}
	want := "export PRESENT='synthetic-acc-present'\n"
	if r.stdout != want {
		t.Errorf("export output mismatch: got %d bytes, want %d", len(r.stdout), len(want))
	}
}

// TestAcceptanceExportSystemFailureExits2 covers the A7 system-failure
// path. The real /usr/bin/security cannot be made to fail safely on
// demand, so the acceptance build's ENVCTL_TEST_SECURITY seam points the
// store at the same stub the unit tests use; no real Keychain is
// involved.
func TestAcceptanceExportSystemFailureExits2(t *testing.T) {
	stub := filepath.Join(t.TempDir(), "security")
	if err := os.WriteFile(stub, []byte(fakeSecurity), 0o755); err != nil {
		t.Fatalf("install stub security: %v", err)
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "names"), []byte("ONLY\n"), 0o600); err != nil {
		t.Fatalf("write index: %v", err)
	}
	env := []string{
		"ENVCTL_DIR=" + dir,
		"ENVCTL_SERVICE=envctl-acc-stub",
		"ENVCTL_TEST_SECURITY=" + stub,
		"FAKE_SECURITY_DIR=" + t.TempDir(),
		"FAKE_SECURITY_EXIT_FIND=1",
	}
	r := runBinary(t, env, "", "export")
	if r.code != exitSystem {
		t.Errorf("export: exit %d, want %d (system failure)", r.code, exitSystem)
	}
	if r.stdout != "" {
		t.Errorf("stdout must be empty on a system failure, got %q", r.stdout)
	}
	if !strings.Contains(r.stderr, "ONLY") {
		t.Errorf("stderr must name the credential, got %q", r.stderr)
	}
}

func TestAcceptanceSelectiveExport(t *testing.T) {
	ts := newThrowawayService(t)
	env, dir := acceptanceEnv(t, ts)
	for _, name := range []string{"VISIBLE", "OTHER", "PRIVATE_NAME"} {
		ts.track(name)
		r := runSetSynthetic(t, env, name, "synthetic-export-value\nsynthetic-export-value\n", "")
		if r.code != exitOK {
			t.Fatalf("export fixture %s: exit %d", name, r.code)
		}
	}
	const index = "envctl-index v1\nOTHER export\nPRIVATE_NAME hidden\nSTALE export\nVISIBLE export\n"
	if err := os.WriteFile(filepath.Join(dir, "names"), []byte(index), 0o600); err != nil {
		t.Fatal(err)
	}
	r := runBinary(t, env, "", "export", "--only", "VISIBLE,PRIVATE_NAME,STALE,UNKNOWN")
	wantWarnings := "envctl: warning: PRIVATE_NAME is hidden; skipping\n" +
		"envctl: warning: STALE is indexed but missing from the Keychain; skipping\n" +
		"envctl: warning: UNKNOWN is not in the names index; skipping\n"
	if r.code != exitOK || r.stdout != "export VISIBLE='synthetic-export-value'\n" || r.stderr != wantWarnings {
		t.Errorf("selective export did not deliver and warn as specified: exit %d, stderr %q", r.code, r.stderr)
	}
	r = runBinary(t, append(env, "NO_COLOR=1"), "", "--tui", "export", "--only", "PRIVATE_NAME")
	if r.code != exitOK || r.stdout != "" || !strings.Contains(r.stderr, "⚠ Skipped PRIVATE_NAME. It is hidden from shell export.") {
		t.Error("attended export did not report the hidden selection on stderr")
	}
}

func TestAcceptanceRunDelivery(t *testing.T) {
	ts := newThrowawayService(t)
	env, dir := acceptanceEnv(t, ts)
	for _, name := range []string{"VISIBLE", "PRIVATE_NAME"} {
		ts.track(name)
		value := "synthetic-run-" + name
		if r := runSetSynthetic(t, env, name, value+"\n"+value+"\n", ""); r.code != exitOK {
			t.Fatalf("run fixture %s: exit %d", name, r.code)
		}
	}
	const index = "envctl-index v1\nPRIVATE_NAME hidden\nSTALE export\nVISIBLE export\n"
	if err := os.WriteFile(filepath.Join(dir, "names"), []byte(index), 0o600); err != nil {
		t.Fatal(err)
	}
	env = append(env, "VISIBLE=inherited-visible", "UNCHANGED=inherited-extra", "NO_COLOR=1")
	const printEnvironment = `printf '%s\n' "$VISIBLE" "${PRIVATE_NAME-unset}" "$UNCHANGED" "$@"`
	const staleWarning = "envctl: warning: STALE is indexed but missing from the Keychain; skipping\n"
	r := runBinary(t, env, "", "run", "--", "/bin/sh", "-c", printEnvironment, "child")
	if r.code != exitOK || r.stdout != "synthetic-run-VISIBLE\nunset\ninherited-extra\n" || r.stderr != staleWarning {
		t.Errorf("default run did not inject only export-visible credentials: exit %d, stderr %q", r.code, r.stderr)
	}
	r = runBinary(t, env, "", "run", "--only", "PRIVATE_NAME,UNKNOWN,STALE", "--", "/bin/sh", "-c", printEnvironment, "child", "--tui", "--no-interaction")
	if r.code != exitOK || r.stdout != "inherited-visible\nsynthetic-run-PRIVATE_NAME\ninherited-extra\n--tui\n--no-interaction\n" ||
		r.stderr != staleWarning+"envctl: warning: UNKNOWN is not in the names index; skipping\n" {
		t.Errorf("selective run did not preserve child environment and argv: exit %d, stderr %q", r.code, r.stderr)
	}
	for _, tt := range []struct {
		script string
		exit   int
	}{{"exit 23", 23}, {"kill -TERM $$", 143}} {
		r = runBinary(t, env, "", "run", "--only", "VISIBLE", "--", "/bin/sh", "-c", tt.script)
		if r.code != tt.exit || r.stdout != "" || r.stderr != "" {
			t.Errorf("run child result: exit %d, want %d, stdout %q, stderr %q", r.code, tt.exit, r.stdout, r.stderr)
		}
	}
	if r := runBinary(t, env, "", "run", "/bin/sh"); r.code != exitUsage || r.stdout != "" || !strings.Contains(r.stderr, "envctl run --") {
		t.Error("run accepted a missing command separator")
	}
	if r := runBinary(t, env, "", "run", "--only", "VISIBLE", "--", "/no-envctl-acceptance-executable"); r.code != exitSystem || r.stdout != "" || !strings.Contains(r.stderr, "cannot start") {
		t.Error("run did not distinguish a failed launch from a child exit")
	}
}

func TestAcceptanceRunSystemFailurePreventsLaunch(t *testing.T) {
	stub := filepath.Join(t.TempDir(), "security")
	if err := os.WriteFile(stub, []byte(fakeSecurity), 0o700); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "names"), []byte("VISIBLE\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	env := []string{
		"ENVCTL_DIR=" + dir,
		"ENVCTL_SERVICE=envctl-acc-run-stub",
		"ENVCTL_TEST_SECURITY=" + stub,
		"FAKE_SECURITY_DIR=" + t.TempDir(),
		"FAKE_SECURITY_EXIT_FIND=1",
	}
	r := runBinary(t, env, "", "run", "--", "/bin/sh", "-c", "printf launched")
	if r.code != exitSystem || r.stdout != "" || !strings.Contains(r.stderr, "VISIBLE") {
		t.Errorf("run proceeded after a Keychain failure: exit %d, stdout %q, stderr %q", r.code, r.stdout, r.stderr)
	}
}

// TestAcceptanceIndexFailureAfterKeychainWrite covers the A4 recovery path
// end to end against the real Keychain: the index update fails after a
// successful write, so envctl must exit non-zero, report the outcome, and
// remove the new Keychain item — never a false success.
func TestAcceptanceIndexFailureAfterKeychainWrite(t *testing.T) {
	ts := newThrowawayService(t)
	env, _ := acceptanceEnv(t, ts)
	ts.track("NEW_CRED")
	stub := filepath.Join(t.TempDir(), "security")
	const blockIndexAfterAdd = `#!/bin/sh
if [ "$1" = -i ]; then
    /usr/bin/security "$@" || exit $?
    /bin/mkdir "$ENVCTL_DIR/names"
else
    exec /usr/bin/security "$@"
fi
`
	if err := os.WriteFile(stub, []byte(blockIndexAfterAdd), 0o700); err != nil {
		t.Fatalf("install index failure stub: %v", err)
	}
	env = append(env, "ENVCTL_TEST_SECURITY="+stub)
	r := runSetSynthetic(t, env, "NEW_CRED", "synthetic-acc-indexfail\nsynthetic-acc-indexfail\n", "")
	if r.code != exitSystem {
		t.Errorf("set: exit %d, want %d: an index failure must never report success (A4)", r.code, exitSystem)
	}
	if r.stdout != "" {
		t.Errorf("stdout must be empty on failure, got %q", r.stdout)
	}
	if !strings.Contains(r.stderr, "NEW_CRED") ||
		!strings.Contains(r.stderr, "index update failed") ||
		!strings.Contains(r.stderr, "removed") {
		t.Errorf("stderr must name the credential and report the failed index update and the removal, got %q", r.stderr)
	}
	if keychainItemExists(ts.name, "NEW_CRED") {
		t.Error("the new Keychain item survived the failed set: the restore should have removed it (A4)")
	}
}

func TestAcceptanceRemoveWorkflow(t *testing.T) {
	ts := newThrowawayService(t)
	env, dir := acceptanceEnv(t, ts)
	const name = "REMOVE_ME"
	ts.track(name)
	r := runSetSynthetic(t, env, name, "synthetic-remove-value\nsynthetic-remove-value\n", "")
	if r.code != exitOK {
		t.Fatalf("remove fixture: exit %d", r.code)
	}
	originalIndex := indexContent(t, dir)
	r = runBinary(t, append(env, "NO_COLOR=1"), "no\n", "--tui", "remove", name)
	if r.code != exitUsage || !strings.Contains(r.stdout, "↻  Confirmation") ||
		!strings.Contains(r.stdout, "Remove "+name) || !strings.Contains(r.stderr, "• Cancelled. Nothing was removed.\n") {
		t.Errorf("declined removal: exit %d, stdout %q, stderr %q", r.code, r.stdout, r.stderr)
	}
	if r := runBinary(t, env, "yes\n", "remove", name, "--no-interaction"); r.code != exitUsage || r.stdout != "" {
		t.Error("unapproved non-interactive removal prompted or proceeded")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	input, open, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer input.Close()
	defer open.Close()
	cmd := exec.CommandContext(ctx, acceptanceBin, "remove", name)
	cmd.Env = append([]string{"HOME=" + os.Getenv("HOME"), "ENVCTL_TEST_ENTRY_TIMEOUT=150ms"}, env...)
	cmd.Stdin = input
	out, err := cmd.CombinedOutput()
	var childError *exec.ExitError
	if !errors.As(err, &childError) || childError.ExitCode() != exitUsage ||
		!bytes.Contains(out, []byte("removal timed out")) || bytes.Contains(out, []byte(name+" removed")) {
		t.Errorf("removal did not time out with the input still open: %v, %q", err, out)
	}
	if !keychainItemExists(ts.name, name) || indexContent(t, dir) != originalIndex {
		t.Fatal("a declined or timed-out removal changed state")
	}

	for i := 0; i < 2; i++ {
		r := runBinary(t, env, "", "--no-interaction", "remove", name, "--yes")
		if r.code != exitOK || r.stdout != name+" removed\n" || r.stderr != "" {
			t.Errorf("approved removal: exit %d, stdout %q, stderr %q", r.code, r.stdout, r.stderr)
		}
	}
	if keychainItemExists(ts.name, name) || indexContent(t, dir) != "envctl-index v1\n" {
		t.Error("the approved removal did not reconcile both stores")
	}
}

func TestAcceptanceIndexMigration(t *testing.T) {
	ts := newThrowawayService(t)
	env, dir := acceptanceEnv(t, ts)
	const legacy = "ZEBRA\nALPHA\n"
	path := filepath.Join(dir, "names")
	if err := os.WriteFile(path, []byte(legacy), 0o600); err != nil {
		t.Fatal(err)
	}
	if r := runBinary(t, env, "", "list"); r.code != exitOK || r.stdout != "ALPHA\nZEBRA\n" {
		t.Errorf("legacy list did not print sorted names: exit %d", r.code)
	}
	if indexContent(t, dir) != legacy {
		t.Fatal("list rewrote the legacy index")
	}
	ts.track("MIDDLE")
	r := runSetSynthetic(t, env, "MIDDLE", "synthetic-migration-value\nsynthetic-migration-value\n", "")
	if r.code != exitOK || r.stdout != "MIDDLE set\n" {
		t.Fatalf("migration set failed: exit %d", r.code)
	}
	const want = "envctl-index v1\nALPHA export\nMIDDLE export\nZEBRA export\n"
	if indexContent(t, dir) != want {
		t.Error("credential write did not migrate all names and policies")
	}
	if r := runBinary(t, env, "", "list"); r.code != exitOK || r.stdout != "ALPHA\nMIDDLE\nZEBRA\n" {
		t.Errorf("v1 list did not print sorted names: exit %d", r.code)
	}
}

func TestAcceptancePolicyWorkflow(t *testing.T) {
	ts := newThrowawayService(t)
	env, dir := acceptanceEnv(t, ts)
	if err := os.WriteFile(filepath.Join(dir, "names"), []byte("VISIBLE\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if r := runBinary(t, env, "", "unhide", "VISIBLE"); r.code != exitOK || r.stdout != "VISIBLE unhidden\n" {
		t.Fatalf("legacy policy write: exit %d, stdout %q", r.code, r.stdout)
	}
	if indexContent(t, dir) != "envctl-index v1\nVISIBLE export\n" {
		t.Error("first policy write did not migrate the legacy index")
	}
	for _, command := range []string{"set", "ask"} {
		name := strings.ToUpper(command) + "_PRIVATE"
		ts.track(name)
		r := runBinary(t, syntheticEnv(env, ""), "synthetic-hidden-value\nsynthetic-hidden-value\n", command, name, "--hide")
		if r.code != exitOK || r.stdout != name+" set\n" || r.stderr != "" {
			t.Fatalf("hidden %s: exit %d, stdout %q, stderr %q", command, r.code, r.stdout, r.stderr)
		}
		transcript := filepath.Join(t.TempDir(), "should-not-open.log")
		r = runBinary(t, syntheticEnv(env, transcript), "", command, name, "--hide")
		if r.code != exitUsage || r.stdout != "" || !strings.Contains(r.stderr, "already exists") {
			t.Errorf("repeat hidden %s did not refuse: exit %d", command, r.code)
		}
		if _, err := os.Stat(transcript); !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("repeat hidden %s opened a terminal", command)
		}
	}
	r := runBinary(t, syntheticEnv(env, ""), "synthetic-updated-value\nsynthetic-updated-value\n", "ask", "SET_PRIVATE")
	if r.code != exitOK || r.stdout != "SET_PRIVATE rotated\n" {
		t.Fatalf("rotation: exit %d, stdout %q", r.code, r.stdout)
	}
	r = runBinary(t, env, "", "list", "--json")
	if r.stdout != "{\"names\":[\"ASK_PRIVATE\",\"SET_PRIVATE\",\"VISIBLE\"],\"hidden\":[\"ASK_PRIVATE\",\"SET_PRIVATE\"]}\n" || r.code != exitOK {
		t.Errorf("policy list: exit %d, stdout %q", r.code, r.stdout)
	}
	r = runBinary(t, append(env, "NO_COLOR=1"), "", "--tui", "list")
	if r.code != exitOK || !strings.Contains(r.stdout, "◇  Shell\n  VISIBLE\n\n◇  Command\n  ASK_PRIVATE\n  SET_PRIVATE\n") {
		t.Error("attended list did not mark only hidden credentials")
	}
	r = runBinary(t, env, "", "list")
	if r.code != exitOK || r.stdout != "ASK_PRIVATE\nSET_PRIVATE\nVISIBLE\n" {
		t.Error("plain list did not preserve the names-only bytes")
	}
}

// TestAcceptanceConcurrentSets covers A8: twelve concurrent synthetic
// storage operations through the compiled binary and the synthetic
// launcher, preserving every Keychain item and index name, with the
// required file modes.
func TestAcceptanceConcurrentSets(t *testing.T) {
	ts := newThrowawayService(t)
	env, dir := acceptanceEnv(t, ts)
	const n = 12
	fixture := make([]struct{ name, value string }, n)
	for i := range fixture {
		fixture[i].name = fmt.Sprintf("CC_%02d", i+1)
		fixture[i].value = fmt.Sprintf("synthetic-acc-cc-%02d", i+1)
		ts.track(fixture[i].name)
	}
	results := make([]acceptanceRun, n)
	runErrs := make([]error, n)
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start
			keystrokes := fixture[i].value + "\n" + fixture[i].value + "\n"
			results[i], runErrs[i] = runBinaryErr(syntheticEnv(env, ""), keystrokes, "set", fixture[i].name)
		}(i)
	}
	close(start)
	wg.Wait()
	for i := range results {
		if runErrs[i] != nil {
			t.Fatalf("concurrent set %s: %v", fixture[i].name, runErrs[i])
		}
		if results[i].code != exitOK {
			t.Fatalf("concurrent set %s: exit %d (stderr %q)", fixture[i].name, results[i].code, results[i].stderr)
		}
	}

	r := runBinary(t, env, "", "list")
	wantNames := ""
	for _, nv := range fixture {
		wantNames += nv.name + "\n"
	}
	if r.stdout != wantNames {
		t.Errorf("list after concurrent sets = %q, want all %d names sorted (A8)", r.stdout, n)
	}

	// All twelve values must survive: export them and prove the round-trip
	// through real zsh in memory.
	r = runBinary(t, env, "", "export")
	if r.code != exitOK {
		t.Fatalf("export after concurrent sets: exit %d (stderr %q)", r.code, r.stderr)
	}
	zshRoundTripSafe(t, false, r.stdout, fixture)

	// State and index permissions remain restricted.
	dirInfo, err := os.Stat(dir)
	if err != nil {
		t.Fatalf("stat state directory: %v", err)
	}
	if got := dirInfo.Mode().Perm(); got != 0o700 {
		t.Errorf("state directory mode = %04o, want 0700", got)
	}
	indexInfo, err := os.Stat(filepath.Join(dir, "names"))
	if err != nil {
		t.Fatalf("stat names index: %v", err)
	}
	if got := indexInfo.Mode().Perm(); got != 0o600 {
		t.Errorf("names index mode = %04o, want 0600", got)
	}
}

// TestAcceptanceLeakCheck covers A9: a unique synthetic value is stored
// through the full flow, and no captured artifact — caller output, the
// window transcript, the names index or anything else under the state
// directory — may contain it. Export output is the designated value
// surface and is compared in memory only.
func TestAcceptanceLeakCheck(t *testing.T) {
	ts := newThrowawayService(t)
	env, dir := acceptanceEnv(t, ts)
	ts.track("LEAK_CRED")
	marker := "synthetic-acc-leak-marker-7c6d5e"
	transcript := filepath.Join(t.TempDir(), "window.log")
	r := runSetSynthetic(t, env, "LEAK_CRED", marker+"\n"+marker+"\n", transcript)
	if r.code != exitOK {
		t.Fatalf("set: exit %d (stderr %q)", r.code, r.stderr)
	}
	if strings.Contains(r.stdout, marker) || strings.Contains(r.stderr, marker) {
		t.Error("caller output contains the synthetic value (A2)")
	}
	window := readTranscript(t, transcript)
	if strings.Contains(window, marker) {
		t.Error("window transcript contains the synthetic value (A9)")
	}
	if !strings.Contains(window, "LEAK_CRED") {
		t.Error("window transcript must name the credential (A2)")
	}
	if got := indexContent(t, dir); got != "envctl-index v1\nLEAK_CRED export\n" {
		t.Errorf("index = %q, want exactly the names-only entry", got)
	}
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || !d.Type().IsRegular() {
			return nil
		}
		b, rerr := os.ReadFile(path)
		if rerr == nil && bytes.Contains(b, []byte(marker)) {
			t.Errorf("state file %s contains the synthetic value (A9)", path)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walk state directory: %v", err)
	}
	r = runBinary(t, env, "", "list")
	if strings.Contains(r.stdout, marker) || strings.Contains(r.stderr, marker) {
		t.Error("list output contains the synthetic value (A5)")
	}
	// export is the delta's only stdout surface that emits full values
	// (A6): the value must appear there and nowhere on stderr, and the
	// output stays in this test's memory.
	r = runBinary(t, env, "", "export")
	if !strings.Contains(r.stdout, marker) {
		t.Error("export output must carry the value: it is the designated surface (A6)")
	}
	if r.stderr != "" {
		t.Errorf("expected empty stderr from export, got %q", r.stderr)
	}
}

func acceptanceKeychainValue(t *testing.T, service, name string) string {
	t.Helper()
	cmd := exec.Command(store.SecurityPath, "find-generic-password", "-a", name, "-s", service, "-w")
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = io.Discard
	if err := cmd.Run(); err != nil {
		t.Fatalf("read back %s from the Keychain: %v", name, err)
	}
	return strings.TrimSuffix(out.String(), "\n")
}

func TestAcceptanceAskNewRotationAndLeakCheck(t *testing.T) {
	ts := newThrowawayService(t)
	env, dir := acceptanceEnv(t, ts)
	ts.track("ASK_CRED")

	first := "synthetic-acc-ask-first-marker"
	transcript := filepath.Join(t.TempDir(), "ask-new.log")
	r := runBinary(t, syntheticEnv(env, transcript), first+"\n"+first+"\n", "ask", "ASK_CRED")
	if r.code != exitOK || r.stdout != "ASK_CRED set\n" || r.stderr != "" {
		t.Fatalf("new ask: exit %d, stdout %q, stderr %q", r.code, r.stdout, r.stderr)
	}
	window := readTranscript(t, transcript)
	if !strings.Contains(window, "ASK_CRED") || !strings.Contains(window, "New credential") {
		t.Error("new ask prompt must name the credential and its kind")
	}
	if strings.Contains(window, first) || strings.Contains(r.stdout, first) || strings.Contains(r.stderr, first) {
		t.Error("new ask output or transcript contains the synthetic value")
	}
	if got := acceptanceKeychainValue(t, ts.name, "ASK_CRED"); got != first {
		t.Errorf("new ask stored %d bytes, want %d", len(got), len(first))
	}
	if got := indexContent(t, dir); got != "envctl-index v1\nASK_CRED export\n" {
		t.Errorf("index = %q, want one ASK_CRED entry", got)
	}

	second := "synthetic-acc-ask-rotated-marker"
	transcript = filepath.Join(t.TempDir(), "ask-rotated.log")
	r = runBinary(t, syntheticEnv(env, transcript), second+"\n"+second+"\n", "ask", "ASK_CRED")
	if r.code != exitOK || r.stdout != "ASK_CRED rotated\n" || r.stderr != "" {
		t.Fatalf("rotating ask: exit %d, stdout %q, stderr %q", r.code, r.stdout, r.stderr)
	}
	window = readTranscript(t, transcript)
	if !strings.Contains(window, "Overwrite") {
		t.Error("rotating ask prompt must identify the overwrite")
	}
	if strings.Contains(window, second) || strings.Contains(r.stdout, second) || strings.Contains(r.stderr, second) {
		t.Error("rotating ask output or transcript contains the synthetic value")
	}
	if got := acceptanceKeychainValue(t, ts.name, "ASK_CRED"); got != second {
		t.Errorf("rotating ask stored %d bytes, want %d", len(got), len(second))
	}
	if got := indexContent(t, dir); got != "envctl-index v1\nASK_CRED export\n" {
		t.Errorf("index after rotation = %q, want one ASK_CRED entry", got)
	}
	if err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || !d.Type().IsRegular() {
			return nil
		}
		data, readErr := os.ReadFile(path)
		if readErr == nil && (bytes.Contains(data, []byte(first)) || bytes.Contains(data, []byte(second))) {
			t.Errorf("state file %s contains a synthetic value", path)
		}
		return nil
	}); err != nil {
		t.Fatalf("walk state directory: %v", err)
	}
}

func TestAcceptanceAskHelpAndUsageFailures(t *testing.T) {
	ts := newThrowawayService(t)
	env, _ := acceptanceEnv(t, ts)
	r := runBinary(t, env, "", "ask", "--help")
	if r.code != exitOK || r.stderr != "" {
		t.Fatalf("ask --help: exit %d, stderr %q", r.code, r.stderr)
	}
	for _, want := range []string{"Usage:", "Examples:", "envctl ask API_TOKEN", "NAME set", "NAME rotated", "human action required"} {
		if !strings.Contains(r.stdout, want) {
			t.Errorf("ask help missing %q", want)
		}
	}
	root := runBinary(t, env, "", "--help")
	if !strings.Contains(root.stdout, "ask NAME") || !strings.Contains(root.stdout, "3   reserved: human action required") {
		t.Error("root help does not describe ask and reserved exit 3")
	}

	for _, args := range [][]string{{"ask"}, {"ask", "1BAD"}, {"ask", "--bogus"}, {"ask", "A_NAME", "B_NAME"}} {
		transcript := filepath.Join(t.TempDir(), "ask-usage.log")
		r := runBinary(t, syntheticEnv(env, transcript), "", args...)
		if r.code != exitUsage || r.stdout != "" {
			t.Errorf("%v: exit %d, stdout %q; want exit 1 and no stdout", args, r.code, r.stdout)
		}
		if !strings.Contains(r.stderr, "envctl ask API_TOKEN") {
			t.Errorf("%v: stderr missing a correct example: %q", args, r.stderr)
		}
		if _, err := os.Stat(transcript); !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("%v: a terminal opened for invalid arguments", args)
		}
	}
}

func TestAcceptanceAskEntryFailuresPreserveState(t *testing.T) {
	for _, tc := range []struct {
		label      string
		keystrokes string
		wantErr    string
	}{
		{"cancellation", "", "cancelled"},
		{"mismatch", "synthetic-acc-ask-first\nsynthetic-acc-ask-second\n", "did not match"},
	} {
		t.Run(tc.label, func(t *testing.T) {
			ts := newThrowawayService(t)
			env, dir := acceptanceEnv(t, ts)
			ts.track("ASK_KEEP")
			r := runBinary(t, syntheticEnv(env, ""), "synthetic-acc-ask-original\nsynthetic-acc-ask-original\n", "ask", "ASK_KEEP")
			if r.code != exitOK {
				t.Fatalf("seed ask: exit %d (stderr %q)", r.code, r.stderr)
			}
			r = runBinary(t, syntheticEnv(env, ""), tc.keystrokes, "ask", "ASK_KEEP")
			if r.code != exitUsage || r.stdout != "" {
				t.Errorf("failed rotation: exit %d, stdout %q; want exit 1 and no stdout", r.code, r.stdout)
			}
			if !strings.Contains(r.stderr, "ASK_KEEP") || !strings.Contains(r.stderr, tc.wantErr) {
				t.Errorf("stderr must name the credential and failure, got %q", r.stderr)
			}
			if got := acceptanceKeychainValue(t, ts.name, "ASK_KEEP"); got != "synthetic-acc-ask-original" {
				t.Error("failed rotation changed the previous value")
			}
			if got := indexContent(t, dir); got != "envctl-index v1\nASK_KEEP export\n" {
				t.Errorf("index after failed rotation = %q, want one ASK_KEEP entry", got)
			}
		})
	}

	t.Run("launcher failure", func(t *testing.T) {
		ts := newThrowawayService(t)
		env, dir := acceptanceEnv(t, ts)
		ts.track("ASK_NO_WINDOW")
		r := runBinary(t, append(append([]string{}, env...), "ENVCTL_TERMINAL=bogus"), "", "ask", "ASK_NO_WINDOW")
		if r.code != exitUsage || r.stdout != "" || !strings.Contains(r.stderr, "ENVCTL_TERMINAL") {
			t.Errorf("launcher failure: exit %d, stdout %q, stderr %q", r.code, r.stdout, r.stderr)
		}
		if keychainItemExists(ts.name, "ASK_NO_WINDOW") || strings.Contains(indexContent(t, dir), "ASK_NO_WINDOW") {
			t.Error("launcher failure changed credential or index state")
		}
	})
}

func TestAcceptanceAskTimeoutPreservesPreviousState(t *testing.T) {
	ts := newThrowawayService(t)
	env, dir := acceptanceEnv(t, ts)
	ts.track("ASK_TIMEOUT")
	r := runBinary(t, syntheticEnv(env, ""), "synthetic-acc-ask-before-timeout\nsynthetic-acc-ask-before-timeout\n", "ask", "ASK_TIMEOUT")
	if r.code != exitOK {
		t.Fatalf("seed ask: exit %d (stderr %q)", r.code, r.stderr)
	}
	timeoutEnv := append(syntheticEnv(env, ""),
		"ENVCTL_TEST_ENTRY_SILENT=1",
		"ENVCTL_TEST_ENTRY_TIMEOUT=50ms",
	)
	start := time.Now()
	r = runBinary(t, timeoutEnv, "", "ask", "ASK_TIMEOUT")
	if r.code != exitUsage || r.stdout != "" || !strings.Contains(r.stderr, "timed out") {
		t.Errorf("timeout: exit %d, stdout %q, stderr %q; want exit 1, no stdout, timeout error", r.code, r.stdout, r.stderr)
	}
	if elapsed := time.Since(start); elapsed > 5*time.Second {
		t.Errorf("ask returned after %v, want shortly after the synthetic timeout", elapsed)
	}
	if got := acceptanceKeychainValue(t, ts.name, "ASK_TIMEOUT"); got != "synthetic-acc-ask-before-timeout" {
		t.Error("timeout changed the previous value")
	}
	if got := indexContent(t, dir); got != "envctl-index v1\nASK_TIMEOUT export\n" {
		t.Errorf("index after timeout = %q, want one ASK_TIMEOUT entry", got)
	}
}

func TestAcceptanceAskDeadlineBoundaryPrefersCompletedEntry(t *testing.T) {
	ts := newThrowawayService(t)
	env, dir := acceptanceEnv(t, ts)
	ts.track("ASK_BOUNDARY")
	boundaryEnv := append(syntheticEnv(env, ""),
		"ENVCTL_TEST_ENTRY_WAIT=100ms",
		"ENVCTL_TEST_ENTRY_TIMEOUT=50ms",
	)
	marker := "synthetic-acc-ask-boundary-marker"
	r := runBinary(t, boundaryEnv, marker+"\n"+marker+"\n", "ask", "ASK_BOUNDARY")
	if r.code != exitOK || r.stdout != "ASK_BOUNDARY set\n" || r.stderr != "" {
		t.Errorf("deadline boundary: exit %d, stdout %q, stderr %q; want completed entry to win", r.code, r.stdout, r.stderr)
	}
	if got := acceptanceKeychainValue(t, ts.name, "ASK_BOUNDARY"); got != marker {
		t.Error("deadline-boundary entry was not stored byte-identically")
	}
	if got := indexContent(t, dir); got != "envctl-index v1\nASK_BOUNDARY export\n" {
		t.Errorf("index after deadline-boundary entry = %q, want one ASK_BOUNDARY entry", got)
	}
	if strings.Contains(r.stdout, marker) || strings.Contains(r.stderr, marker) {
		t.Error("deadline-boundary caller output contains the synthetic value")
	}
}

func assertAcceptancePeekStateUnchanged(t *testing.T, service, name, dir, wantValue, wantIndex string) {
	t.Helper()
	if got := acceptanceKeychainValue(t, service, name); got != wantValue {
		t.Errorf("peek changed the stored value for %s (%d bytes, want %d)", name, len(got), len(wantValue))
	}
	if got := indexContent(t, dir); got != wantIndex {
		t.Errorf("peek changed the names index for %s", name)
	}
}

func TestAcceptancePeekLengthBoundaryAndUnchangedState(t *testing.T) {
	for _, tc := range []struct {
		label    string
		value    string
		fragment string
		safe     bool
	}{
		{label: "eleven characters", value: "abcdefghijk"},
		{label: "twelve characters", value: "abcdefghijkl", fragment: "abcd…ijkl", safe: true},
	} {
		t.Run(tc.label, func(t *testing.T) {
			ts := newThrowawayService(t)
			env, dir := acceptanceEnv(t, ts)
			ts.track("BOUNDARY")
			if r := runSetSynthetic(t, env, "BOUNDARY", tc.value+"\n"+tc.value+"\n", ""); r.code != exitOK {
				t.Fatalf("seed set: exit %d (stderr %q)", r.code, r.stderr)
			}
			beforeIndex := indexContent(t, dir)
			transcript := filepath.Join(t.TempDir(), "peek-boundary.log")
			r := runBinary(t, syntheticEnv(env, transcript), "\n", "peek", "BOUNDARY")
			if tc.safe {
				if r.code != exitOK || r.stdout != "BOUNDARY peeked\n" || r.stderr != "" {
					t.Errorf("safe peek: exit %d, stdout %q, stderr %q", r.code, r.stdout, r.stderr)
				}
			} else if r.code != exitUsage || r.stdout != "" || r.stderr != "envctl: BOUNDARY is too short to peek safely\n" {
				t.Errorf("short peek: exit %d, stdout %q, stderr %q", r.code, r.stdout, r.stderr)
			}
			if strings.Contains(r.stdout, tc.value) || strings.Contains(r.stderr, tc.value) ||
				(tc.fragment != "" && (strings.Contains(r.stdout, tc.fragment) || strings.Contains(r.stderr, tc.fragment))) {
				t.Error("caller output contains a synthetic value or redacted fragment")
			}
			window := readPeekTranscript(t, transcript)
			if strings.Contains(window, tc.value) {
				t.Error("window transcript contains the full synthetic value")
			}
			if tc.safe && !strings.Contains(window, tc.fragment) {
				t.Error("window does not show the contracted fragment")
			}
			if !tc.safe {
				if !strings.Contains(window, "Too short to peek safely") {
					t.Error("short-value window does not explain the refusal")
				}
				for _, part := range []string{"abcd", "hijk"} {
					if strings.Contains(window, part) {
						t.Error("short-value window shows part of the synthetic value")
					}
				}
			}
			assertAcceptancePeekStateUnchanged(t, ts.name, "BOUNDARY", dir, tc.value, beforeIndex)
		})
	}
}

func TestAcceptancePeekCancellationMissingAndTimeout(t *testing.T) {
	t.Run("cancellation", func(t *testing.T) {
		ts := newThrowawayService(t)
		env, dir := acceptanceEnv(t, ts)
		ts.track("CANCEL_PEEK")
		value := "synthetic-peek-cancel"
		if r := runSetSynthetic(t, env, "CANCEL_PEEK", value+"\n"+value+"\n", ""); r.code != exitOK {
			t.Fatalf("seed set: exit %d (stderr %q)", r.code, r.stderr)
		}
		beforeIndex := indexContent(t, dir)
		transcript := filepath.Join(t.TempDir(), "peek-cancel.log")
		r := runBinary(t, syntheticEnv(env, transcript), "", "peek", "CANCEL_PEEK")
		if r.code != exitUsage || r.stdout != "" || !strings.Contains(r.stderr, "CANCEL_PEEK") || !strings.Contains(r.stderr, "cancelled") {
			t.Errorf("cancelled peek: exit %d, stdout %q, stderr %q", r.code, r.stdout, r.stderr)
		}
		window := readPeekTranscript(t, transcript)
		if strings.Contains(window, value) {
			t.Error("cancelled window contains the full synthetic value")
		}
		assertAcceptancePeekStateUnchanged(t, ts.name, "CANCEL_PEEK", dir, value, beforeIndex)
	})

	t.Run("missing credential", func(t *testing.T) {
		ts := newThrowawayService(t)
		env, _ := acceptanceEnv(t, ts)
		transcript := filepath.Join(t.TempDir(), "peek-missing.log")
		r := runBinary(t, syntheticEnv(env, transcript), "", "peek", "MISSING")
		if r.code != exitUsage || r.stdout != "" || !strings.Contains(r.stderr, "MISSING") {
			t.Errorf("missing peek: exit %d, stdout %q, stderr %q", r.code, r.stdout, r.stderr)
		}
		if _, err := os.Stat(transcript); !errors.Is(err, fs.ErrNotExist) {
			t.Error("missing credential opened a terminal")
		}
	})

	t.Run("timeout", func(t *testing.T) {
		ts := newThrowawayService(t)
		env, dir := acceptanceEnv(t, ts)
		ts.track("TIMEOUT_PEEK")
		value := "synthetic-peek-timeout"
		if r := runSetSynthetic(t, env, "TIMEOUT_PEEK", value+"\n"+value+"\n", ""); r.code != exitOK {
			t.Fatalf("seed set: exit %d (stderr %q)", r.code, r.stderr)
		}
		beforeIndex := indexContent(t, dir)
		timeoutEnv := append(syntheticEnv(env, ""), "ENVCTL_TEST_ENTRY_SILENT=1", "ENVCTL_TEST_ENTRY_TIMEOUT=50ms")
		r := runBinary(t, timeoutEnv, "", "peek", "TIMEOUT_PEEK")
		if r.code != exitUsage || r.stdout != "" || !strings.Contains(r.stderr, "timed out") {
			t.Errorf("peek timeout: exit %d, stdout %q, stderr %q", r.code, r.stdout, r.stderr)
		}
		assertAcceptancePeekStateUnchanged(t, ts.name, "TIMEOUT_PEEK", dir, value, beforeIndex)
	})
}

func TestAcceptancePeekHelpUsageAndOutputContainment(t *testing.T) {
	ts := newThrowawayService(t)
	env, _ := acceptanceEnv(t, ts)
	r := runBinary(t, env, "", "peek", "--help")
	if r.code != exitOK || r.stderr != "" {
		t.Fatalf("peek --help: exit %d, stderr %q", r.code, r.stderr)
	}
	for _, want := range []string{"fresh", "first four", "last four", "too short", "NAME peeked"} {
		if !strings.Contains(r.stdout, want) {
			t.Errorf("peek help missing %q", want)
		}
	}
	if strings.Contains(r.stdout, "…") {
		t.Error("peek help contains an example fragment")
	}
	root := runBinary(t, env, "", "--help")
	for _, want := range []string{"peek NAME", "first four", "last four", "too short", "NAME peeked"} {
		if !strings.Contains(root.stdout, want) {
			t.Errorf("root help's peek description missing %q", want)
		}
	}
	skill := runBinary(t, env, "", "skill", "--print")
	for _, want := range []string{
		"The agent never asks for or receives an identification fragment.",
		"Hand the user the exact command",
		"envctl peek API_TOKEN",
		"do not ask what it showed",
		"values or redacted fragments",
	} {
		if !strings.Contains(skill.stdout, want) {
			t.Errorf("operator skill crosses or omits the human identification boundary %q", want)
		}
	}

	for _, args := range [][]string{{"peek"}, {"peek", "--json"}, {"peek", "--bogus"}, {"peek", "1BAD"}, {"peek", "A_NAME", "B_NAME"}} {
		transcript := filepath.Join(t.TempDir(), "peek-usage.log")
		r := runBinary(t, syntheticEnv(env, transcript), "", args...)
		if r.code != exitUsage || r.stdout != "" || !strings.Contains(r.stderr, "envctl peek API_TOKEN") {
			t.Errorf("%v: exit %d, stdout %q, stderr %q", args, r.code, r.stdout, r.stderr)
		}
		if _, err := os.Stat(transcript); !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("%v opened a terminal", args)
		}
	}
}

func TestAcceptancePeekLaunchFailurePreservesState(t *testing.T) {
	ts := newThrowawayService(t)
	env, dir := acceptanceEnv(t, ts)
	ts.track("NO_WINDOW_PEEK")
	value := "synthetic-peek-no-window"
	if r := runSetSynthetic(t, env, "NO_WINDOW_PEEK", value+"\n"+value+"\n", ""); r.code != exitOK {
		t.Fatalf("seed set: exit %d (stderr %q)", r.code, r.stderr)
	}
	beforeIndex := indexContent(t, dir)
	r := runBinary(t, append(append([]string{}, env...), "ENVCTL_TERMINAL=bogus"), "", "peek", "NO_WINDOW_PEEK")
	if r.code != exitUsage || r.stdout != "" || !strings.Contains(r.stderr, "NO_WINDOW_PEEK") || !strings.Contains(r.stderr, "ENVCTL_TERMINAL") {
		t.Errorf("peek launch failure: exit %d, stdout %q, stderr %q", r.code, r.stdout, r.stderr)
	}
	assertAcceptancePeekStateUnchanged(t, ts.name, "NO_WINDOW_PEEK", dir, value, beforeIndex)
}

func TestAcceptanceArchiveRecipientBackupAndLoad(t *testing.T) {
	ts := newThrowawayService(t)
	env, dir := acceptanceEnv(t, ts)
	for _, name := range []string{"ALPHA", "PRIVATE"} {
		ts.track(name)
	}
	if r := runSetSynthetic(t, env, "ALPHA", "synthetic-acc-alpha\nsynthetic-acc-alpha\n", ""); r.code != exitOK {
		t.Fatalf("seed ALPHA: exit %d", r.code)
	}
	if r := runBinary(t, syntheticEnv(env, ""), "synthetic-acc-private\nsynthetic-acc-private\n", "set", "PRIVATE", "--hide"); r.code != exitOK {
		t.Fatalf("seed PRIVATE: exit %d", r.code)
	}
	identity, err := age.GenerateX25519Identity()
	if err != nil {
		t.Fatal(err)
	}
	identityPath := filepath.Join(t.TempDir(), "identity.txt")
	if err := os.WriteFile(identityPath, []byte(identity.String()+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	env = append(env, "ENVCTL_TEST_BACKUP_TIME=2026-12-10T14:30:00Z")
	outputDir := t.TempDir()
	fullPath := filepath.Join(outputDir, "full.age")
	r := runBinary(t, env, "", "--no-interaction", "backup", "--output", fullPath, "--recipient", identity.Recipient().String())
	wantReceipt := "backup: " + fullPath + " (2 names, service: " + ts.name + ")\n"
	if r.code != exitOK || r.stdout != wantReceipt || r.stderr != "" {
		t.Fatalf("recipient backup: exit %d, stdout %q, stderr %q", r.code, r.stdout, r.stderr)
	}
	ciphertext, err := os.ReadFile(fullPath)
	if err != nil {
		t.Fatal(err)
	}
	for _, marker := range []string{"synthetic-acc-alpha", "synthetic-acc-private"} {
		if bytes.Contains(ciphertext, []byte(marker)) {
			t.Error("ciphertext contains a synthetic value")
		}
	}
	plaintext, err := archive.Decrypt(ciphertext, identity)
	if err != nil {
		t.Fatal(err)
	}
	wantPlaintext := "envctl-backup v2\n" +
		"created 2026-12-10T14:30:00Z\n" +
		"ALPHA export c3ludGhldGljLWFjYy1hbHBoYQ==\n" +
		"PRIVATE hidden c3ludGhldGljLWFjYy1wcml2YXRl\n"
	if string(plaintext) != wantPlaintext {
		t.Errorf("full archive plaintext bytes = %d, want %d", len(plaintext), len(wantPlaintext))
	}
	info, err := os.Stat(fullPath)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Errorf("archive mode = %04o, want 0600", info.Mode().Perm())
	}
	stampPath := filepath.Join(dir, "backup-stamp")
	stamp, err := os.ReadFile(stampPath)
	if err != nil {
		t.Fatal(err)
	}
	wantStamp := "2026-12-10T14:30:00Z 8c6353af8ddbb883af89c1036cf38da7288f8b68de32a13bf836041784e8c735\n"
	if string(stamp) != wantStamp {
		t.Errorf("full stamp = %q, want %q", stamp, wantStamp)
	}

	subsetPath := filepath.Join(outputDir, "subset.age")
	r = runBinary(t, env, "", "--no-interaction", "backup", "--output", subsetPath, "--only", "ALPHA", "--recipient", identity.Recipient().String())
	wantReceipt = "backup: " + subsetPath + " (1 names, service: " + ts.name + ")\n"
	if r.code != exitOK || r.stdout != wantReceipt || r.stderr != "" {
		t.Fatalf("subset backup: exit %d, stdout %q, stderr %q", r.code, r.stdout, r.stderr)
	}
	ciphertext, err = os.ReadFile(subsetPath)
	if err != nil {
		t.Fatal(err)
	}
	plaintext, err = archive.Decrypt(ciphertext, identity)
	if err != nil {
		t.Fatal(err)
	}
	wantPlaintext = "envctl-backup v2\n" +
		"created 2026-12-10T14:30:00Z\n" +
		"ALPHA export c3ludGhldGljLWFjYy1hbHBoYQ==\n"
	if string(plaintext) != wantPlaintext {
		t.Errorf("subset archive plaintext bytes = %d, want %d", len(plaintext), len(wantPlaintext))
	}
	stamp, err = os.ReadFile(stampPath)
	if err != nil {
		t.Fatal(err)
	}
	wantStamp = "2026-12-10T14:30:00Z 635abcf1d09346e230d64d3cd05ba9817711d9fd8ce0252b6234c5fb8200823a\n"
	if string(stamp) != wantStamp {
		t.Errorf("subset stamp = %q, want %q", stamp, wantStamp)
	}

	r = runBinary(t, env, "", "--no-interaction", "load", "--identity", identityPath, "--only", "PRIVATE,ALPHA,MISSING", fullPath)
	wantStdout := "export ALPHA='synthetic-acc-alpha'\n"
	wantStderr := "envctl: warning: MISSING is not in the export-visible archive selection; skipping\n" +
		"envctl: warning: PRIVATE is not in the export-visible archive selection; skipping\n"
	if r.code != exitOK || r.stdout != wantStdout || r.stderr != wantStderr {
		t.Errorf("archive load: exit %d, stdout bytes %d, stderr %q", r.code, len(r.stdout), r.stderr)
	}
	if strings.Contains(r.stdout, "synthetic-acc-private") || strings.Contains(r.stderr, "synthetic-acc-private") {
		t.Error("hidden archive value escaped the load boundary")
	}
	if current, err := os.ReadFile(stampPath); err != nil || string(current) != wantStamp {
		t.Error("read-only load changed the backup stamp")
	}
}

type archivePTYStep struct {
	wait        string
	input       string
	beforeInput func()
}

func runArchiveBinaryPTY(t *testing.T, env []string, args []string, steps ...archivePTYStep) string {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	cmd := ptyCommand(ctx, acceptanceBin, args...)
	cmd.Env = append([]string{"HOME=" + os.Getenv("HOME")}, env...)
	input, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	output, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer input.Close()
	reader := bufio.NewReader(output)
	var captured bytes.Buffer
	for _, step := range steps {
		for !bytes.Contains(captured.Bytes(), []byte(step.wait)) {
			one, err := reader.ReadByte()
			if err != nil {
				t.Fatalf("archive prompt did not reach %q: %v", step.wait, err)
			}
			captured.WriteByte(one)
		}
		if step.beforeInput != nil {
			step.beforeInput()
		}
		if _, err := io.WriteString(input, step.input); err != nil {
			t.Fatal(err)
		}
	}
	rest, err := io.ReadAll(reader)
	captured.Write(rest)
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Wait(); err != nil {
		t.Logf("archive pseudo-terminal status: %v", err)
	}
	return strings.ReplaceAll(captured.String(), "\r\n", "\n")
}

func TestAcceptanceArchivePassphraseBackupAndLoad(t *testing.T) {
	ts := newThrowawayService(t)
	env, _ := acceptanceEnv(t, ts)
	ts.track("ALPHA")
	if r := runSetSynthetic(t, env, "ALPHA", "synthetic-acc-alpha\nsynthetic-acc-alpha\n", ""); r.code != exitOK {
		t.Fatalf("seed ALPHA: exit %d", r.code)
	}
	env = append(env,
		"ENVCTL_TEST_BACKUP_TIME=2026-12-10T14:30:00Z",
		"ENVCTL_TEST_ARCHIVE_PROMPT_TIMEOUT=2s",
		"ENVCTL_TUI=never",
	)
	const passphrase = "synthetic-acc-archive-passphrase"
	outputPath := filepath.Join(t.TempDir(), "passphrase.age")
	output := runArchiveBinaryPTY(t, env, []string{"backup", "--output", outputPath},
		archivePTYStep{wait: "Passphrase:", input: passphrase + "\r"},
		archivePTYStep{wait: "Confirm passphrase:", input: passphrase + "\r"},
	)
	wantReceipt := "backup: " + outputPath + " (1 names, service: " + ts.name + ")\n"
	if !strings.Contains(output, wantReceipt) {
		t.Error("passphrase backup did not print its exact receipt")
	}
	if strings.Contains(output, passphrase) {
		t.Error("passphrase backup echoed the passphrase")
	}
	ciphertext, err := os.ReadFile(outputPath)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(ciphertext, []byte(passphrase)) || bytes.Contains(ciphertext, []byte("synthetic-acc-alpha")) {
		t.Error("passphrase archive contains a passphrase or plaintext value")
	}
	identity, err := archive.PassphraseIdentity(passphrase)
	if err != nil {
		t.Fatal(err)
	}
	plaintext, err := archive.Decrypt(ciphertext, identity)
	if err != nil {
		t.Fatal(err)
	}
	wantPlaintext := "envctl-backup v2\n" +
		"created 2026-12-10T14:30:00Z\n" +
		"ALPHA export c3ludGhldGljLWFjYy1hbHBoYQ==\n"
	if string(plaintext) != wantPlaintext {
		t.Errorf("passphrase archive plaintext bytes = %d, want %d", len(plaintext), len(wantPlaintext))
	}
	output = runArchiveBinaryPTY(t, env, []string{"load", outputPath},
		archivePTYStep{wait: "Passphrase:", input: passphrase + "\r"},
	)
	if !strings.Contains(output, "export ALPHA='synthetic-acc-alpha'\n") || strings.Contains(output, passphrase) {
		t.Error("passphrase load did not preserve its output and masking boundaries")
	}

	output = runArchiveBinaryPTY(t, env, []string{"load", outputPath},
		archivePTYStep{wait: "Passphrase:", input: "\x03\r"},
	)
	if !strings.Contains(output, "passphrase entry cancelled") || strings.Contains(output, "export ALPHA=") {
		t.Error("cancelled passphrase load produced an export or lacked cancellation")
	}

	for _, tc := range []struct {
		label  string
		steps  []archivePTYStep
		errMsg string
	}{
		{label: "empty", steps: []archivePTYStep{{wait: "Passphrase:", input: "\r"}}, errMsg: "must not be empty"},
		{label: "mismatch", steps: []archivePTYStep{
			{wait: "Passphrase:", input: "synthetic-first\r"},
			{wait: "Confirm passphrase:", input: "synthetic-second\r"},
		}, errMsg: "did not match"},
	} {
		t.Run(tc.label, func(t *testing.T) {
			failedPath := filepath.Join(t.TempDir(), "failed.age")
			output := runArchiveBinaryPTY(t, env, []string{"backup", "--output", failedPath}, tc.steps...)
			if !strings.Contains(output, tc.errMsg) {
				t.Errorf("failed passphrase backup lacks %q", tc.errMsg)
			}
			if _, err := os.Stat(failedPath); !errors.Is(err, fs.ErrNotExist) {
				t.Error("failed passphrase backup created an archive")
			}
			for _, marker := range []string{"synthetic-first", "synthetic-second"} {
				if strings.Contains(output, marker) {
					t.Error("failed passphrase backup echoed a passphrase")
				}
			}
		})
	}
	refusedPath := filepath.Join(t.TempDir(), "refused.age")
	r := runBinary(t, env, "", "--no-interaction", "backup", "--output", refusedPath)
	if r.code != exitUsage || r.stdout != "" || !strings.Contains(r.stderr, "requires interaction") {
		t.Errorf("non-interactive passphrase refusal: exit %d, stdout %q, stderr %q", r.code, r.stdout, r.stderr)
	}
	if _, err := os.Stat(refusedPath); !errors.Is(err, fs.ErrNotExist) {
		t.Error("non-interactive passphrase refusal created an archive")
	}
}

func TestAcceptanceArchiveV1ImportAndCorruptInput(t *testing.T) {
	ts := newThrowawayService(t)
	env, stateDir := acceptanceEnv(t, ts)
	identity, err := age.GenerateX25519Identity()
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	identityPath := filepath.Join(dir, "identity.txt")
	if err := os.WriteFile(identityPath, []byte(identity.String()+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	v1Plaintext := "envctl-backup v1\n" +
		"PRIVATE c3ludGhldGljLWFjYy1wcml2YXRl\n" +
		"ALPHA c3ludGhldGljLWFjYy1hbHBoYQ==\n"
	ciphertext, err := archive.Encrypt([]byte(v1Plaintext), identity.Recipient())
	if err != nil {
		t.Fatal(err)
	}
	archivePath := filepath.Join(dir, "v1.age")
	if err := os.WriteFile(archivePath, ciphertext, 0o600); err != nil {
		t.Fatal(err)
	}
	r := runBinary(t, env, "", "--no-interaction", "load", "--identity", identityPath, archivePath)
	want := "export ALPHA='synthetic-acc-alpha'\nexport PRIVATE='synthetic-acc-private'\n"
	if r.code != exitOK || r.stdout != want || r.stderr != "" {
		t.Errorf("v1 load: exit %d, stdout bytes %d, stderr %q", r.code, len(r.stdout), r.stderr)
	}
	entries, err := os.ReadDir(stateDir)
	if err != nil || len(entries) != 0 {
		t.Error("v1 load wrote envctl state")
	}

	corruptPath := filepath.Join(dir, "corrupt.age")
	if err := os.WriteFile(corruptPath, []byte("corrupt synthetic archive"), 0o600); err != nil {
		t.Fatal(err)
	}
	r = runBinary(t, env, "", "--no-interaction", "load", "--identity", identityPath, corruptPath)
	if r.code != exitUsage || r.stdout != "" || r.stderr == "" {
		t.Errorf("corrupt load: exit %d, stdout bytes %d, stderr %q", r.code, len(r.stdout), r.stderr)
	}
	malformedCiphertext, err := archive.Encrypt([]byte("envctl-backup v3\n"), identity.Recipient())
	if err != nil {
		t.Fatal(err)
	}
	malformedPath := filepath.Join(dir, "malformed.age")
	if err := os.WriteFile(malformedPath, malformedCiphertext, 0o600); err != nil {
		t.Fatal(err)
	}
	r = runBinary(t, env, "", "--no-interaction", "load", "--identity", identityPath, malformedPath)
	if r.code != exitUsage || r.stdout != "" || r.stderr == "" {
		t.Errorf("malformed load: exit %d, stdout bytes %d, stderr %q", r.code, len(r.stdout), r.stderr)
	}
}

func TestAcceptanceRestoreV2FlagsReportsAndFreshness(t *testing.T) {
	ts := newThrowawayService(t)
	env, dir := acceptanceEnv(t, ts)
	for _, item := range []struct {
		name  string
		value string
	}{
		{name: "SKIP", value: "synthetic-restore-skip"},
		{name: "OVER", value: "synthetic-restore-current"},
		{name: "KEEP", value: "synthetic-restore-keep"},
		{name: "ABSENT", value: "synthetic-restore-absent"},
	} {
		ts.track(item.name)
		if r := runSetSynthetic(t, env, item.name, item.value+"\n"+item.value+"\n", ""); r.code != exitOK {
			t.Fatalf("seed %s: exit %d", item.name, r.code)
		}
	}
	identityPath, archivePath := writeRestoreArchive(t, []archiveRecord{
		{name: "ADD", policy: store.Hidden, value: "synthetic-restore-add"},
		{name: "SKIP", policy: store.Export, value: "synthetic-restore-skip"},
		{name: "OVER", policy: store.Export, value: "synthetic-restore-archived"},
		{name: "KEEP", policy: store.Hidden, value: "synthetic-restore-keep"},
	})
	stampPath := filepath.Join(dir, "backup-stamp")
	if err := os.WriteFile(stampPath, []byte("previous stamp"), 0o600); err != nil {
		t.Fatal(err)
	}
	r := runBinary(t, env, "", "restore", "--identity", identityPath, "--dry-run", archivePath)
	wantDryRun := "plan (service: " + ts.name + "): add=1 skip=1 overwrite=0 keep=0 conflict=2\n" +
		"  add: ADD\n" +
		"  skip (identical): SKIP\n" +
		"  conflict: KEEP, OVER\n" +
		"envctl: unresolved restore conflicts: KEEP, OVER\n"
	if r.code != exitUsage || r.stdout != "" || r.stderr != wantDryRun {
		t.Errorf("compiled unresolved dry run: exit %d, stdout %q, stderr %q", r.code, r.stdout, r.stderr)
	}
	if stamp, err := os.ReadFile(stampPath); err != nil || string(stamp) != "previous stamp" {
		t.Fatal("unresolved dry run changed the stamp")
	}

	r = runBinary(t, env, "", "--no-interaction", "restore", "--identity", identityPath, "--yes", "--overwrite", "OVER", "--keep", "KEEP", archivePath)
	want := "plan (service: " + ts.name + "): add=1 skip=1 overwrite=1 keep=1 conflict=0\n" +
		"  add: ADD\n" +
		"  skip (identical): SKIP\n" +
		"  overwrite: OVER\n" +
		"  keep: KEEP\n" +
		"restored into service " + ts.name + ": added=1 skipped=1 overwritten=1 kept=1 failed=0\n" +
		"  added: ADD\n" +
		"  skipped: SKIP\n" +
		"  overwritten: OVER\n" +
		"  kept: KEEP\n"
	if r.code != exitOK || r.stdout != want || r.stderr != "" {
		t.Errorf("compiled mixed restore: exit %d, stdout %q, stderr %q", r.code, r.stdout, r.stderr)
	}
	for name, wantValue := range map[string]string{
		"ADD": "synthetic-restore-add", "SKIP": "synthetic-restore-skip", "OVER": "synthetic-restore-archived", "KEEP": "synthetic-restore-keep", "ABSENT": "synthetic-restore-absent",
	} {
		if got := acceptanceKeychainValue(t, ts.name, name); got != wantValue {
			t.Errorf("%s restored %d bytes, want %d", name, len(got), len(wantValue))
		}
	}
	if got := indexContent(t, dir); got != "envctl-index v1\nABSENT export\nADD hidden\nKEEP export\nOVER export\nSKIP export\n" {
		t.Errorf("restored index = %q", got)
	}
	stamp, err := os.ReadFile(stampPath)
	if err != nil {
		t.Fatal(err)
	}
	wantStamp := "2026-12-10T14:30:00Z 335029256e0fefecf235d85378292f7b4dab6470d0e65bfaf30985e63a194294\n"
	if string(stamp) != wantStamp {
		t.Errorf("restore stamp = %q, want %q", stamp, wantStamp)
	}

	if r := runSetSynthetic(t, env, "OVER", "synthetic-restore-new-current\nsynthetic-restore-new-current\n", ""); r.code != exitOK {
		t.Fatalf("reseed OVER: exit %d", r.code)
	}
	r = runBinary(t, env, "", "--no-interaction", "restore", "--identity", identityPath, "--yes", archivePath, "--overwrite")
	if r.code != exitOK || !strings.Contains(r.stdout, "overwritten=2") {
		t.Errorf("compiled bare overwrite: exit %d, stdout %q, stderr %q", r.code, r.stdout, r.stderr)
	}
	if got := acceptanceKeychainValue(t, ts.name, "OVER"); got != "synthetic-restore-archived" {
		t.Error("bare overwrite did not restore OVER")
	}
	index, err := store.New(store.Config{Dir: dir, Service: ts.name}).ReadIndex()
	if err != nil || index["KEEP"] != store.Hidden {
		t.Errorf("bare overwrite did not apply archived policy: %v", index)
	}

	r = runBinary(t, env, "", "hide", "SKIP")
	if r.code != exitOK || r.stdout != "SKIP hidden\n" || r.stderr != staleBackupNote {
		t.Errorf("compiled freshness note: exit %d, stdout %q, stderr %q", r.code, r.stdout, r.stderr)
	}
}

func TestAcceptanceRestoreKeepFirstMenu(t *testing.T) {
	ts := newThrowawayService(t)
	env, dir := acceptanceEnv(t, ts)
	env = append(env, "ENVCTL_TUI=never")
	for _, name := range []string{"ALPHA", "BETA"} {
		ts.track(name)
		if r := runSetSynthetic(t, env, name, "synthetic-menu-current-"+name+"\nsynthetic-menu-current-"+name+"\n", ""); r.code != exitOK {
			t.Fatalf("seed %s: exit %d", name, r.code)
		}
	}
	identityPath, archivePath := writeRestoreArchive(t, []archiveRecord{
		{name: "ALPHA", policy: store.Export, value: "synthetic-menu-archived-ALPHA"},
		{name: "BETA", policy: store.Export, value: "synthetic-menu-archived-BETA"},
	})
	output := runArchiveBinaryPTY(t, env, []string{"restore", "--identity", identityPath, archivePath},
		archivePTYStep{wait: "ALPHA:", input: "o"},
		archivePTYStep{wait: "BETA:", input: "\r"},
		archivePTYStep{wait: "Apply restore plan:", input: "y"},
	)
	for _, want := range []string{"keep current (default)", "overwrite archived", "overwrite: ALPHA", "keep: BETA", "added=0 skipped=0 overwritten=1 kept=1 failed=0"} {
		if !strings.Contains(output, want) {
			t.Errorf("compiled restore menu missing %q", want)
		}
	}
	for _, marker := range []string{"synthetic-menu-current-", "synthetic-menu-archived-"} {
		if strings.Contains(output, marker) {
			t.Error("compiled restore menu displayed a synthetic value")
		}
	}
	if got := acceptanceKeychainValue(t, ts.name, "ALPHA"); got != "synthetic-menu-archived-ALPHA" {
		t.Error("menu overwrite did not restore ALPHA")
	}
	if got := acceptanceKeychainValue(t, ts.name, "BETA"); got != "synthetic-menu-current-BETA" {
		t.Error("menu default did not keep BETA")
	}
	stampPath := filepath.Join(dir, "backup-stamp")
	before, err := os.ReadFile(stampPath)
	if err != nil {
		t.Fatal(err)
	}
	output = runArchiveBinaryPTY(t, env, []string{"restore", "--identity", identityPath, archivePath},
		archivePTYStep{wait: "BETA:", input: "\r"},
		archivePTYStep{wait: "Apply restore plan:", input: "n"},
	)
	if !strings.Contains(output, "restore cancelled") || strings.Contains(output, "restored into service") {
		t.Error("declined menu apply produced a restore report or lacked cancellation")
	}
	after, err := os.ReadFile(stampPath)
	if err != nil || !bytes.Equal(before, after) {
		t.Error("declined menu apply changed the stamp")
	}
	if got := acceptanceKeychainValue(t, ts.name, "BETA"); got != "synthetic-menu-current-BETA" {
		t.Error("declined menu apply changed BETA")
	}
}

func TestAcceptanceRestoreSimpleConfirmation(t *testing.T) {
	ts := newThrowawayService(t)
	env, _ := acceptanceEnv(t, ts)
	env = append(env, "ENVCTL_TUI=never")
	ts.track("ADDED")
	identityPath, archivePath := writeRestoreArchive(t, []archiveRecord{{name: "ADDED", policy: store.Export, value: "synthetic-confirm-add"}})
	output := runArchiveBinaryPTY(t, env, []string{"restore", "--identity", identityPath, archivePath},
		archivePTYStep{wait: "Apply restore plan?", input: "\r"},
	)
	if !strings.Contains(output, "restore cancelled") || strings.Contains(output, "restored into service") || keychainItemExists(ts.name, "ADDED") {
		t.Error("empty confirmation did not cancel without writes")
	}
	output = runArchiveBinaryPTY(t, env, []string{"restore", "--identity", identityPath, archivePath},
		archivePTYStep{wait: "Apply restore plan?", input: "yes\r"},
	)
	if !strings.Contains(output, "added=1") || !keychainItemExists(ts.name, "ADDED") {
		t.Error("explicit confirmation did not apply the restore")
	}
}

func TestAcceptanceRestoreV1Recovery(t *testing.T) {
	ts := newThrowawayService(t)
	env, dir := acceptanceEnv(t, ts)
	ts.track("ALPHA")
	identity, err := age.GenerateX25519Identity()
	if err != nil {
		t.Fatal(err)
	}
	fixtureDir := t.TempDir()
	identityPath := filepath.Join(fixtureDir, "identity.txt")
	if err := os.WriteFile(identityPath, []byte(identity.String()+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	ciphertext, err := archive.Encrypt([]byte("envctl-backup v1\nALPHA c3ludGhldGljLWFscGhh\n"), identity.Recipient())
	if err != nil {
		t.Fatal(err)
	}
	archivePath := filepath.Join(fixtureDir, "v1.age")
	if err := os.WriteFile(archivePath, ciphertext, 0o600); err != nil {
		t.Fatal(err)
	}
	modified := time.Date(2025, time.January, 2, 3, 4, 5, 0, time.UTC)
	if err := os.Chtimes(archivePath, modified, modified); err != nil {
		t.Fatal(err)
	}
	r := runBinary(t, env, "", "--no-interaction", "restore", "--identity", identityPath, "--yes", archivePath)
	want := "plan (service: " + ts.name + "): add=1 skip=0 overwrite=0 keep=0 conflict=0\n" +
		"  add: ALPHA\n" +
		"restored into service " + ts.name + ": added=1 skipped=0 overwritten=0 kept=0 failed=0\n" +
		"  added: ALPHA\n"
	if r.code != exitOK || r.stdout != want || r.stderr != "" {
		t.Errorf("compiled v1 restore: exit %d, stdout %q, stderr %q", r.code, r.stdout, r.stderr)
	}
	stamp, err := os.ReadFile(filepath.Join(dir, "backup-stamp"))
	if err != nil {
		t.Fatal(err)
	}
	wantStamp := "2025-01-02T03:04:05Z 635abcf1d09346e230d64d3cd05ba9817711d9fd8ce0252b6234c5fb8200823a\n"
	if string(stamp) != wantStamp {
		t.Errorf("v1 stamp = %q, want %q", stamp, wantStamp)
	}
}

func TestAcceptanceRestoreReadFailureAndWriteRetry(t *testing.T) {
	stub := filepath.Join(t.TempDir(), "security")
	if err := os.WriteFile(stub, []byte(fakeSecurity), 0o755); err != nil {
		t.Fatal(err)
	}
	identityPath, archivePath := writeRestoreArchive(t, []archiveRecord{{name: "ALPHA", policy: store.Export, value: "synthetic-alpha"}})
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "names"), []byte("envctl-index v1\nALPHA export\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	stampPath := filepath.Join(dir, "backup-stamp")
	if err := os.WriteFile(stampPath, []byte("previous stamp"), 0o600); err != nil {
		t.Fatal(err)
	}
	env := []string{
		"ENVCTL_DIR=" + dir,
		"ENVCTL_SERVICE=envctl-acc-restore-stub",
		"ENVCTL_TEST_SECURITY=" + stub,
		"FAKE_SECURITY_DIR=" + t.TempDir(),
		"FAKE_SECURITY_EXIT_FIND=1",
	}
	r := runBinary(t, env, "", "--no-interaction", "restore", "--identity", identityPath, "--yes", archivePath)
	if r.code != exitSystem || r.stdout != "" || !strings.Contains(r.stderr, "ALPHA") {
		t.Errorf("compiled read failure: exit %d, stdout %q, stderr %q", r.code, r.stdout, r.stderr)
	}
	if stamp, err := os.ReadFile(stampPath); err != nil || string(stamp) != "previous stamp" {
		t.Error("read failure changed the stamp")
	}

	identityPath, archivePath = writeRestoreArchive(t, []archiveRecord{
		{name: "ADD_A", policy: store.Export, value: "synthetic-add-a"},
		{name: "ADD_B", policy: store.Hidden, value: "synthetic-add-b"},
	})
	dir = t.TempDir()
	kcDir := t.TempDir()
	baseEnv := []string{
		"ENVCTL_DIR=" + dir,
		"ENVCTL_SERVICE=envctl-acc-restore-stub",
		"ENVCTL_TEST_SECURITY=" + stub,
		"FAKE_SECURITY_DIR=" + kcDir,
	}
	stampPath = filepath.Join(dir, "backup-stamp")
	if err := os.WriteFile(stampPath, []byte("previous stamp"), 0o600); err != nil {
		t.Fatal(err)
	}
	failedEnv := append(append([]string{}, baseEnv...), "FAKE_SECURITY_EXIT_ADD=1")
	r = runBinary(t, failedEnv, "", "--no-interaction", "restore", "--identity", identityPath, "--yes", archivePath)
	if r.code != exitSystem || !strings.Contains(r.stdout, "failed=2") || !strings.Contains(r.stdout, "failed: ADD_A, ADD_B") {
		t.Errorf("compiled write failures: exit %d, stdout %q, stderr %q", r.code, r.stdout, r.stderr)
	}
	if stamp, err := os.ReadFile(stampPath); err != nil || string(stamp) != "previous stamp" {
		t.Error("write failures changed the stamp")
	}
	r = runBinary(t, baseEnv, "", "--no-interaction", "restore", "--identity", identityPath, "--yes", archivePath)
	if r.code != exitOK || !strings.Contains(r.stdout, "added=2") {
		t.Errorf("compiled retry: exit %d, stdout %q, stderr %q", r.code, r.stdout, r.stderr)
	}
	for name, want := range map[string]string{"ADD_A": "synthetic-add-a", "ADD_B": "synthetic-add-b"} {
		data, err := os.ReadFile(filepath.Join(kcDir, "envctl-acc-restore-stub", name))
		if err != nil || strings.TrimSuffix(string(data), "\n") != want {
			t.Errorf("retry did not store %s", name)
		}
	}
}

func TestAcceptanceRestoreConcurrentMutationCannotUseStalePlan(t *testing.T) {
	ts := newThrowawayService(t)
	env, _ := acceptanceEnv(t, ts)
	env = append(env, "ENVCTL_TUI=never")
	ts.track("ALPHA")
	if r := runSetSynthetic(t, env, "ALPHA", "synthetic-concurrent-before\nsynthetic-concurrent-before\n", ""); r.code != exitOK {
		t.Fatalf("seed ALPHA: exit %d", r.code)
	}
	identityPath, archivePath := writeRestoreArchive(t, []archiveRecord{{name: "ALPHA", policy: store.Export, value: "synthetic-concurrent-archive"}})
	type mutationResult struct {
		run acceptanceRun
		err error
	}
	mutation := make(chan mutationResult, 1)
	output := runArchiveBinaryPTY(t, env, []string{"restore", "--identity", identityPath, archivePath},
		archivePTYStep{wait: "ALPHA:", input: "o", beforeInput: func() {
			go func() {
				r, err := runBinaryErr(syntheticEnv(env, ""), "synthetic-concurrent-newer\nsynthetic-concurrent-newer\n", "set", "ALPHA")
				mutation <- mutationResult{run: r, err: err}
			}()
			time.Sleep(300 * time.Millisecond)
			select {
			case result := <-mutation:
				t.Fatalf("mutation completed while restore held its plan: %v, exit %d", result.err, result.run.code)
			default:
			}
		}},
		archivePTYStep{wait: "Apply restore plan:", input: "y"},
	)
	if !strings.Contains(output, "overwritten=1") {
		t.Error("restore did not apply its planned overwrite")
	}
	select {
	case result := <-mutation:
		if result.err != nil || result.run.code != exitOK || result.run.stdout != "ALPHA set\n" || result.run.stderr != "" {
			t.Errorf("concurrent mutation: %v, exit %d, stdout %q, stderr %q", result.err, result.run.code, result.run.stdout, result.run.stderr)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("mutation remained blocked after restore completed")
	}
	if got := acceptanceKeychainValue(t, ts.name, "ALPHA"); got != "synthetic-concurrent-newer" {
		t.Error("stale restore plan overwrote the newer mutation")
	}
}

func acceptanceDoctorEnvironment(t *testing.T, ts *throwawayService) (env []string, home string) {
	t.Helper()
	env, _ = acceptanceEnv(t, ts)
	home = t.TempDir()
	binDir := t.TempDir()
	binary := "#!/bin/sh\nprintf 'envctl " + envctlVersion + "\\n'\n"
	if err := os.WriteFile(filepath.Join(binDir, "envctl"), []byte(binary), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(home, ".zshrc"), []byte("eval \"$(envctl export)\"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	return append(env, "PATH="+binDir+":/usr/bin:/bin", "ENVCTL_TEST_DOCTOR_HOME="+home), home
}

func runDoctorBinary(t *testing.T, env []string, _ string) acceptanceRun {
	t.Helper()
	return runBinary(t, env, "", "doctor")
}

func TestAcceptanceHealthFindings(t *testing.T) {
	t.Run("healthy and empty state", func(t *testing.T) {
		ts := newThrowawayService(t)
		env, home := acceptanceDoctorEnvironment(t, ts)
		ts.track("ALPHA")
		if r := runSetSynthetic(t, env, "ALPHA", "synthetic-health-alpha\nsynthetic-health-alpha\n", ""); r.code != exitOK {
			t.Fatalf("seed ALPHA: exit %d", r.code)
		}
		stamp := "2026-12-10T14:30:00Z 635abcf1d09346e230d64d3cd05ba9817711d9fd8ce0252b6234c5fb8200823a\n"
		if err := os.WriteFile(filepath.Join(envDir(env), "backup-stamp"), []byte(stamp), 0o600); err != nil {
			t.Fatal(err)
		}
		r := runDoctorBinary(t, env, home)
		want := "ok: Keychain and index are consistent (1 names)\n" +
			"ok: envctl " + envctlVersion + " on PATH\n" +
			"ok: shell export hook present\n" +
			"ok: backup covers the current name-and-policy set (values are not checked)\n"
		if r.code != exitOK || r.stdout != want || r.stderr != "" {
			t.Errorf("compiled healthy doctor: exit %d, stdout %q, stderr %q", r.code, r.stdout, r.stderr)
		}

		emptyTS := newThrowawayService(t)
		emptyEnv, emptyHome := acceptanceDoctorEnvironment(t, emptyTS)
		r = runDoctorBinary(t, emptyEnv, emptyHome)
		want = "ok: Keychain and index are consistent (0 names)\n" +
			"ok: envctl " + envctlVersion + " on PATH\n" +
			"ok: shell export hook present\n" +
			"ok: empty state needs no backup\n"
		if r.code != exitOK || r.stdout != want || r.stderr != "" {
			t.Errorf("compiled empty doctor: exit %d, stdout %q, stderr %q", r.code, r.stdout, r.stderr)
		}
		if entries, err := os.ReadDir(envDir(emptyEnv)); err != nil || len(entries) != 0 {
			t.Error("empty doctor wrote state")
		}
	})

	t.Run("drift and installation failure", func(t *testing.T) {
		ts := newThrowawayService(t)
		env, home := acceptanceDoctorEnvironment(t, ts)
		for _, name := range []string{"INDEXED", "ORPHAN"} {
			ts.track(name)
			if r := runSetSynthetic(t, env, name, "synthetic-health-"+name+"\nsynthetic-health-"+name+"\n", ""); r.code != exitOK {
				t.Fatalf("seed %s: exit %d", name, r.code)
			}
		}
		if err := os.WriteFile(filepath.Join(envDir(env), "names"), []byte("envctl-index v1\nINDEXED export\nMISSING export\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		r := runDoctorBinary(t, env, home)
		want := "FAIL: indexed but missing from Keychain: MISSING — re-enter with envctl set NAME to replace the value\n" +
			"FAIL: Keychain items not in the index: ORPHAN — re-enter with envctl set NAME to replace the value and index it, or remove with envctl remove NAME to delete the Keychain item\n" +
			"ok: envctl " + envctlVersion + " on PATH\n" +
			"ok: shell export hook present\n" +
			"warn: no backup stamp; run: envctl backup\n"
		if r.code != exitUsage || r.stdout != want || r.stderr != "" {
			t.Errorf("compiled doctor drift: exit %d, stdout %q, stderr %q", r.code, r.stdout, r.stderr)
		}

		emptyTS := newThrowawayService(t)
		emptyEnv, emptyHome := acceptanceDoctorEnvironment(t, emptyTS)
		emptyEnv = append(emptyEnv, "PATH="+t.TempDir())
		r = runDoctorBinary(t, emptyEnv, emptyHome)
		if r.code != exitUsage || !strings.Contains(r.stdout, "FAIL: envctl on PATH is missing") {
			t.Errorf("compiled missing installation: exit %d, stdout %q, stderr %q", r.code, r.stdout, r.stderr)
		}
	})
}

func envDir(env []string) string {
	for _, value := range env {
		if strings.HasPrefix(value, "ENVCTL_DIR=") {
			return strings.TrimPrefix(value, "ENVCTL_DIR=")
		}
	}
	return ""
}

func TestAcceptanceHealthConcurrentSnapshot(t *testing.T) {
	ts := newThrowawayService(t)
	env, _ := acceptanceDoctorEnvironment(t, ts)
	ts.track("ALPHA")
	if r := runSetSynthetic(t, env, "ALPHA", "synthetic-health-lock\nsynthetic-health-lock\n", ""); r.code != exitOK {
		t.Fatalf("seed ALPHA: exit %d", r.code)
	}
	s := store.New(store.Config{Dir: envDir(env), Service: ts.name})
	release, err := s.LockIndex(syscall.LOCK_EX)
	if err != nil {
		t.Fatal(err)
	}
	result := make(chan acceptanceRun, 1)
	go func() {
		r, err := runBinaryErr(env, "", "doctor")
		if err != nil {
			t.Errorf("run doctor: %v", err)
			return
		}
		result <- r
	}()
	select {
	case r := <-result:
		t.Fatalf("doctor completed during a mutation: exit %d", r.code)
	case <-time.After(300 * time.Millisecond):
	}
	release.Close()
	r := <-result
	if r.code != exitOK || !strings.Contains(r.stdout, "Keychain and index are consistent") {
		t.Errorf("doctor after mutation: exit %d, stdout %q, stderr %q", r.code, r.stdout, r.stderr)
	}
}

func TestAcceptanceInventoryAndOperator(t *testing.T) {
	ts := newThrowawayService(t)
	env, _ := acceptanceEnv(t, ts)
	for _, item := range []struct {
		name, value string
	}{
		{name: "ALPHA", value: "synthetic-inventory-alpha"},
		{name: "PRIVATE", value: "synthetic-inventory-private"},
	} {
		ts.track(item.name)
		args := []string{"set", item.name}
		if item.name == "PRIVATE" {
			args = append(args, "--hide")
		}
		if r := runBinary(t, syntheticEnv(env, ""), item.value+"\n"+item.value+"\n", args...); r.code != exitOK {
			t.Fatalf("seed %s: exit %d", item.name, r.code)
		}
	}
	wantInventory := "ALPHA=<configured>\nPRIVATE=<configured>\n"
	for _, args := range [][]string{{"manifest"}, {"--tui", "manifest"}} {
		r := runBinary(t, env, "", args...)
		if r.code != exitOK || r.stdout != wantInventory || r.stderr != "" {
			t.Errorf("compiled manifest %v: exit %d, stdout %q, stderr %q", args, r.code, r.stdout, r.stderr)
		}
	}
	output := filepath.Join(t.TempDir(), "manifest")
	r := runBinary(t, env, "", "manifest", "--output", output)
	if r.code != exitOK || r.stdout != "manifest: 2 names -> "+output+"\n" || r.stderr != "" {
		t.Errorf("compiled manifest output: exit %d, stdout %q, stderr %q", r.code, r.stdout, r.stderr)
	}
	data, err := os.ReadFile(output)
	if err != nil || string(data) != wantInventory {
		t.Errorf("manifest bytes = %q, %v", data, err)
	}
	for _, marker := range []string{"synthetic-inventory-alpha", "synthetic-inventory-private"} {
		if bytes.Contains(data, []byte(marker)) || strings.Contains(r.stdout, marker) || strings.Contains(r.stderr, marker) {
			t.Error("manifest leaked a synthetic value")
		}
	}
	r = runBinary(t, env, "", "skill", "--print")
	for _, want := range []string{"envctl-version: 0.6.0", "envctl doctor", "envctl manifest", "never executes backup, restore or load", "never reads, copies or transmits archive or identity files"} {
		if !strings.Contains(r.stdout, want) {
			t.Errorf("compiled operator skill missing %q", want)
		}
	}
	r = runBinary(t, env, "", "--help")
	for _, want := range []string{"doctor", "manifest", "backup", "restore", "load"} {
		if !strings.Contains(r.stdout, want) {
			t.Errorf("root help missing %q", want)
		}
	}
}

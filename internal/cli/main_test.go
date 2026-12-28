package cli

import (
	"bytes"
	"strings"
	"testing"

	"github.com/rcverse/envctl/operator-skill"
)

func runCapture(args ...string) (code int, stdout, stderr string) {
	var outBuf, errBuf bytes.Buffer
	code = Run(args, &outBuf, &errBuf)
	return code, outBuf.String(), errBuf.String()
}

func helpExampleLines(help string) []string {
	var examples []string
	inExamples := false
	for line := range strings.Lines(help) {
		line = strings.TrimRight(line, "\n")
		if line == "Examples:" {
			inExamples = true
			continue
		}
		if inExamples {
			if line == "" {
				inExamples = false
				continue
			}
			examples = append(examples, strings.TrimSpace(line))
		}
	}
	return examples
}

func TestRootHelpSucceedsOnStdout(t *testing.T) {
	code, stdout, stderr := runCapture("help", "all")
	if code != exitOK {
		t.Fatalf("exit code = %d, want %d", code, exitOK)
	}
	if stdout == "" {
		t.Fatal("expected help on stdout, got nothing")
	}
	if stderr != "" {
		t.Fatalf("expected empty stderr, got %q", stderr)
	}
	for _, want := range []string{"Usage:", "Commands:", "Examples:", "ENVCTL_DIR", "ENVCTL_SERVICE", "ENVCTL_TERMINAL", "Exit codes:"} {
		if !strings.Contains(stdout, want) {
			t.Errorf("help missing %q", want)
		}
	}
	for _, command := range []string{"set NAME", "list [--json]", "skill", "export"} {
		if !strings.Contains(stdout, command) {
			t.Errorf("help does not list the delivered command %q", command)
		}
	}
}

func TestRootHelpWithoutConfig(t *testing.T) {
	t.Setenv("ENVCTL_DIR", "")
	t.Setenv("ENVCTL_SERVICE", "not a valid service")
	t.Setenv("HOME", "")
	code, stdout, stderr := runCapture("--help")
	if code != exitOK || stderr != "" {
		t.Fatalf("root help without configuration: exit %d, stderr %q", code, stderr)
	}
	if !strings.Contains(stdout, "Usage:") {
		t.Fatal("root help without configuration did not print usage")
	}
}

func TestGlobalVersionMatchesBundledSkillWithoutConfig(t *testing.T) {
	t.Setenv("ENVCTL_SERVICE", "not a valid service")
	t.Setenv("HOME", "")
	code, stdout, stderr := runCapture("--version")
	if code != exitOK || stderr != "" || stdout != "envctl "+envctlVersion+"\n" {
		t.Fatalf("version: exit %d, stdout %q, stderr %q", code, stdout, stderr)
	}
	if !strings.Contains(operator.Text, "\n  envctl-version: "+strings.TrimSpace(strings.TrimPrefix(stdout, "envctl "))+"\n") {
		t.Error("bundled skill version differs from the binary")
	}
}

func TestRootHelpExamplesAreCopyable(t *testing.T) {
	// Examples run against isolated state so they never touch the owner's
	// real state directory or Keychain service.
	t.Setenv("ENVCTL_DIR", t.TempDir())
	t.Setenv("ENVCTL_SERVICE", "envctl-test-help")
	_, stdout, _ := runCapture("help", "all")
	examples := helpExampleLines(stdout)
	if len(examples) == 0 {
		t.Fatal("no examples found in root help")
	}
	for _, example := range examples {
		fields := strings.Fields(example)
		if len(fields) == 0 || fields[0] != "envctl" {
			t.Errorf("example %q is not a copyable envctl invocation", example)
			continue
		}
		code, _, stderr := runCapture(fields[1:]...)
		if code != exitOK {
			t.Errorf("example %q exits %d (stderr %q), want %d", example, code, stderr, exitOK)
		}
	}
}

func TestRootHelpDescribesPeek(t *testing.T) {
	code, stdout, stderr := runCapture("help", "all")
	if code != exitOK || stderr != "" {
		t.Fatalf("root help: exit %d, stderr %q", code, stderr)
	}
	for _, want := range []string{"peek NAME", "new\n                 window", "first four", "last four", "too short", "NAME peeked"} {
		if !strings.Contains(stdout, want) {
			t.Errorf("root help's peek description missing %q", want)
		}
	}
}

func TestNoArgsPrintsHelp(t *testing.T) {
	code, stdout, _ := runCapture()
	if code != exitOK {
		t.Fatalf("exit code = %d, want %d", code, exitOK)
	}
	if !strings.Contains(stdout, "Usage:") {
		t.Fatal("expected help on stdout")
	}
}

func TestRenderedHelp(t *testing.T) {
	t.Setenv("ENVCTL_TUI", "always")
	t.Setenv("NO_COLOR", "1")
	code, stdout, stderr := runCapture("help", "all")
	if code != exitOK || stderr != "" {
		t.Fatalf("rendered root help: exit %d, stderr %q", code, stderr)
	}
	if !strings.HasPrefix(stdout, "✦ ENVCTL / HELP\n  envctl — keep your API keys in your Mac's Keychain and use them by name.\n\nUsage:\n") {
		t.Errorf("root help lacks the shared header and rule: %q", stdout)
	}
	for _, want := range []string{"Usage:", "Examples:", "•", "--no-tui"} {
		if !strings.Contains(stdout, want) {
			t.Errorf("rendered root help missing %q", want)
		}
	}

	s, _ := newFakeStore(t)
	for _, command := range []string{"set", "ask", "peek", "list", "export", "skill"} {
		code, stdout, stderr = runStoreCapture(s, command, "--help")
		if code != exitOK || stderr != "" {
			t.Errorf("%s help: exit %d, stderr %q", command, code, stderr)
			continue
		}
		if !strings.HasPrefix(stdout, "✦ ENVCTL / HELP\n  envctl "+command+" — ") {
			t.Errorf("%s help lacks the shared header and rule: %q", command, stdout)
		}
		for _, want := range []string{"Usage:", "Examples:", "•", "--no-tui"} {
			if !strings.Contains(stdout, want) {
				t.Errorf("rendered %s help missing %q", command, want)
			}
		}
	}
}

func TestRenderedErrors(t *testing.T) {
	t.Setenv("ENVCTL_TUI", "always")
	t.Setenv("NO_COLOR", "1")
	s, _ := newFakeStore(t)
	code, stdout, stderr := runStoreCapture(s, "list", "--bogus")
	if code != exitUsage || stdout != "" {
		t.Fatalf("rendered argument error: exit %d, stdout %q", code, stdout)
	}
	for _, want := range []string{"✦ ENVCTL / ERROR\n  ✗ This command has no option \"--bogus\".\n    To see its options: envctl list --help\n"} {
		if !strings.Contains(stderr, want) {
			t.Errorf("rendered argument error missing %q: %q", want, stderr)
		}
	}

	t.Setenv("ENVCTL_DIR", "")
	t.Setenv("HOME", "")
	code, stdout, stderr = runCapture("list")
	if code != exitSystem || stdout != "" {
		t.Fatalf("rendered system error: exit %d, stdout %q", code, stdout)
	}
	for _, want := range []string{"✦ ENVCTL / ERROR", "✗ envctl could not find your home folder, because HOME is not set."} {
		if !strings.Contains(stderr, want) {
			t.Errorf("rendered system error missing %q: %q", want, stderr)
		}
	}
}

func TestAttendedListHelpAndJSONBoundary(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	s, _ := newFakeStore(t)
	code, stdout, stderr := runStoreCapture(s, "--tui", "list", "--help", "--bogus")
	if code != exitOK || stderr != "" || !strings.HasPrefix(stdout, "✦ ENVCTL / HELP\n  envctl list — ") {
		t.Errorf("list help: exit %d, stdout %q, stderr %q", code, stdout, stderr)
	}
	code, stdout, stderr = runStoreCapture(s, "--tui", "list", "--json", "--help")
	if code != exitOK || stderr != "" || stdout != listHelp {
		t.Errorf("JSON help: exit %d, stdout %q, stderr %q", code, stdout, stderr)
	}
	code, stdout, stderr = runStoreCapture(s, "--tui", "list", "--json", "--bogus")
	want := "✦ ENVCTL / ERROR\n  ✗ This command has no option \"--bogus\".\n    To see its options: envctl list --help\n"
	if code != exitUsage || stdout != "" || stderr != want {
		t.Errorf("JSON usage failure: exit %d, stdout %q, stderr %q", code, stdout, stderr)
	}
}

func TestPlainHelpAndErrors(t *testing.T) {
	t.Setenv("ENVCTL_TUI", "never")
	code, stdout, stderr := runCapture("--help")
	if code != exitOK || stdout != rootHelp || stderr != "" {
		t.Fatalf("plain root help changed: exit %d, stderr %q", code, stderr)
	}
	for _, want := range []string{"--tui", "--no-tui", "ENVCTL_TUI"} {
		if !strings.Contains(fullHelp, want) {
			t.Errorf("the reference is missing rendering control %q", want)
		}
	}

	s, _ := newFakeStore(t)
	code, stdout, stderr = runStoreCapture(s, "peek", "--help")
	if code != exitOK || stdout != peekHelp || stderr != "" {
		t.Fatalf("plain peek help changed: exit %d, stderr %q", code, stderr)
	}
	if !strings.Contains(stdout, "no window opens") {
		t.Error("peek help does not say what happens when no window opens")
	}

	code, stdout, stderr = runStoreCapture(s, "list", "--bogus")
	if code != exitUsage || stdout != "" || stderr != "envctl: unknown option \"--bogus\"\n  envctl list\n  envctl list --help\n" {
		t.Errorf("plain list error changed: exit %d, stdout %q, stderr %q", code, stdout, stderr)
	}
}

func TestUnknownCommandExitsUsageWithNamesOnlyError(t *testing.T) {
	code, stdout, stderr := runCapture("frobnicate")
	if code != exitUsage {
		t.Fatalf("exit code = %d, want %d", code, exitUsage)
	}
	if stdout != "" {
		t.Fatalf("expected empty stdout, got %q", stdout)
	}
	if !strings.Contains(stderr, `unknown command "frobnicate"`) {
		t.Errorf("stderr missing names-only error, got %q", stderr)
	}
	if !strings.Contains(stderr, "envctl --help") {
		t.Errorf("stderr missing a correct example, got %q", stderr)
	}
}

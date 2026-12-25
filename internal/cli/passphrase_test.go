package cli

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"strings"
	"syscall"
	"testing"
	"time"

	"golang.org/x/sys/unix"
)

type passphrasePTYStep struct {
	wait  string
	input string
}

func TestPassphrasePTYHelper(t *testing.T) {
	if os.Getenv("ENVCTL_TEST_PASSPHRASE_HELPER") != "1" {
		return
	}
	confirm := os.Getenv("ENVCTL_TEST_PASSPHRASE_SINGLE") != "1"
	timeout := 5 * time.Second
	if raw := os.Getenv("ENVCTL_TEST_PASSPHRASE_TIMEOUT"); raw != "" {
		var err error
		timeout, err = time.ParseDuration(raw)
		if err != nil {
			os.Exit(2)
		}
	}
	command := os.Getenv("ENVCTL_TEST_PASSPHRASE_COMMAND")
	if command == "" {
		command = "backup"
	}
	// The terminal settings a case asks for: UTF-8 input, and Ctrl-H as the erase character.
	if mode := os.Getenv("ENVCTL_TEST_PASSPHRASE_TTY"); mode != "" {
		settings, err := unix.IoctlGetTermios(int(os.Stdin.Fd()), ioctlGetTermios)
		if err != nil {
			os.Exit(2)
		}
		settings.Iflag &^= unix.IUTF8
		if strings.Contains(mode, "utf8") {
			settings.Iflag |= unix.IUTF8
		}
		if strings.Contains(mode, "erase-ctrl-h") {
			settings.Cc[unix.VERASE] = 0x08
		}
		if err := unix.IoctlSetTermios(int(os.Stdin.Fd()), ioctlSetTermios, settings); err != nil {
			os.Exit(2)
		}
	}
	reportTTY := os.Getenv("ENVCTL_TEST_PASSPHRASE_REPORT_TTY") == "1"
	if reportTTY {
		fmt.Fprintf(os.Stdout, "helper-pid=%d;", os.Getpid())
	}
	_, err := promptArchivePassphrase(command, "Encrypt a backup", confirm, os.Stdin, os.Stdout, renderState{enabled: true}.onPage(os.Stdout), timeout)
	if err != nil {
		fmt.Fprintf(os.Stdout, "passphrase-error: %v\n", err)
		if reportTTY {
			if mode, ttyErr := unix.IoctlGetTermios(int(os.Stdin.Fd()), ioctlGetTermios); ttyErr == nil && mode.Lflag&unix.ECHO != 0 && mode.Lflag&unix.ICANON != 0 {
				fmt.Fprintln(os.Stdout, "tty-echo-on")
			} else {
				fmt.Fprintln(os.Stdout, "tty-echo-off")
			}
		}
		os.Exit(1)
	}
	fmt.Fprintln(os.Stdout, "passphrase-ok")
	os.Exit(0)
}

func runPassphrasePTY(t *testing.T, steps ...passphrasePTYStep) []byte {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	cmd := ptyCommand(ctx, os.Args[0], "-test.run=^TestPassphrasePTYHelper$")
	cmd.Env = append(os.Environ(), "ENVCTL_TEST_PASSPHRASE_HELPER=1")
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
		prefix, err := reader.ReadString(':')
		captured.WriteString(prefix)
		for err == nil && !bytes.Contains(captured.Bytes(), []byte(step.wait)) {
			prefix, err = reader.ReadString(':')
			captured.WriteString(prefix)
		}
		if err != nil {
			t.Fatalf("passphrase prompt did not reach %q: %v", step.wait, err)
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
		t.Logf("pseudo-terminal child status: %v", err)
	}
	return captured.Bytes()
}

func TestPassphraseMaskedDoubleEntry(t *testing.T) {
	const passphrase = "synthetic-passphrase-marker"
	output := runPassphrasePTY(t,
		passphrasePTYStep{wait: "Passphrase:", input: passphrase + "\r"},
		passphrasePTYStep{wait: "Type it again:", input: passphrase + "\r"},
	)
	for _, want := range []string{"ENVCTL / BACKUP", "Encrypt a backup", "Passphrase:", "Type it again:", "passphrase-ok"} {
		if !bytes.Contains(output, []byte(want)) {
			t.Errorf("terminal output missing %q", want)
		}
	}
	if page := "\r\n\r\n  ✎ Passphrase: \r\n  ✎ Type it again: \r\n"; !bytes.Contains(output, []byte(page)) {
		t.Errorf("the two prompts are not lined up and each ended: %q", output)
	}
	if bytes.Contains(output, []byte(passphrase)) {
		t.Error("terminal output contains the synthetic passphrase")
	}
}

func TestPassphraseMismatch(t *testing.T) {
	const first = "synthetic-first-passphrase"
	const second = "synthetic-second-passphrase"
	output := runPassphrasePTY(t,
		passphrasePTYStep{wait: "Passphrase:", input: first + "\r"},
		passphrasePTYStep{wait: "Type it again:", input: second + "\r"},
	)
	if !bytes.Contains(output, []byte("did not match")) || bytes.Contains(output, []byte("passphrase-ok")) {
		t.Error("mismatched confirmation did not fail")
	}
	for _, passphrase := range []string{first, second} {
		if bytes.Contains(output, []byte(passphrase)) {
			t.Error("mismatch output contains a synthetic passphrase")
		}
	}
}

func TestPassphraseSingleEntryRejectsEmpty(t *testing.T) {
	t.Setenv("ENVCTL_TEST_PASSPHRASE_SINGLE", "1")
	output := runPassphrasePTY(t, passphrasePTYStep{wait: "Passphrase:", input: "\r"})
	if !bytes.Contains(output, []byte("must not be empty")) || bytes.Contains(output, []byte("passphrase-ok")) {
		t.Error("empty single-entry passphrase did not fail")
	}
	if bytes.Contains(output, []byte("Type it again:")) {
		t.Error("single-entry mode asked for confirmation")
	}
}

func TestPassphraseCancellation(t *testing.T) {
	for _, tc := range []struct {
		label string
		key   byte
	}{
		{label: "interrupt", key: 0x03},
		{label: "end of input", key: 0x04},
	} {
		t.Run(tc.label, func(t *testing.T) {
			t.Setenv("ENVCTL_TEST_PASSPHRASE_SINGLE", "1")
			output := runPassphrasePTY(t, passphrasePTYStep{wait: "Passphrase:", input: string([]byte{tc.key, '\r'})})
			if !bytes.Contains(output, []byte("passphrase entry cancelled")) || bytes.Contains(output, []byte("passphrase-ok")) {
				t.Error("terminal cancellation did not fail immediately")
			}
		})
	}
}

func TestPassphraseCancellationDescribesCommand(t *testing.T) {
	for _, tc := range []struct {
		command string
		want    string
	}{
		{command: "backup", want: "passphrase entry cancelled; no archive was created"},
		{command: "restore", want: "passphrase entry cancelled; nothing was changed"},
		{command: "load", want: "passphrase entry cancelled; nothing was loaded"},
	} {
		t.Run(tc.command, func(t *testing.T) {
			t.Setenv("ENVCTL_TEST_PASSPHRASE_SINGLE", "1")
			t.Setenv("ENVCTL_TEST_PASSPHRASE_COMMAND", tc.command)
			output := runPassphrasePTY(t, passphrasePTYStep{wait: "Passphrase:", input: string([]byte{0x03, '\r'})})
			if !bytes.Contains(output, []byte(tc.want)) {
				t.Errorf("cancellation output %q does not contain %q", output, tc.want)
			}
		})
	}
}

func TestPassphraseTimeout(t *testing.T) {
	t.Setenv("ENVCTL_TEST_PASSPHRASE_TIMEOUT", "50ms")
	start := time.Now()
	output := runPassphrasePTY(t)
	if !bytes.Contains(output, []byte("passphrase entry timed out")) || bytes.Contains(output, []byte("passphrase-ok")) {
		t.Error("silent terminal did not time out")
	}
	if elapsed := time.Since(start); elapsed > 3*time.Second {
		t.Errorf("passphrase timeout returned after %v", elapsed)
	}
}

func TestPassphraseRejectsNonTerminal(t *testing.T) {
	input, output, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer input.Close()
	defer output.Close()
	var displayed bytes.Buffer
	_, err = promptArchivePassphrase("load", "Load an archive", false, input, &displayed, renderState{}, time.Second)
	if err == nil || !strings.Contains(err.Error(), "requires a real terminal") {
		t.Error("piped input was accepted as a passphrase terminal")
	}
	if displayed.Len() != 0 {
		t.Error("non-terminal refusal displayed a passphrase prompt")
	}
}

// The first entry uses an editing key; the confirmation types its expected result plainly. The two
// match only when the key edits as the terminal's line discipline and age's password reader do for
// age's own prompt: the terminal's kill, word-erase and erase characters, and Ctrl-H as one byte.
func TestPassphraseLineEditingMatchesAgePrompt(t *testing.T) {
	for _, tc := range []struct {
		name, tty, edited, plain string
		match                    bool
	}{
		{"ctrl-u clears the line", "utf8", "synthetic-wrong\x15synthetic-pass", "synthetic-pass", true},
		{"ctrl-w erases the previous word", "utf8", "synthetic one\x17pass", "synthetic pass", true},
		{"ctrl-w erases trailing blanks and the word", "utf8", "synthetic one  \x17pass", "synthetic pass", true},
		{"delete erases a whole character in UTF-8", "utf8", "synthetic-é\x7fe", "synthetic-e", true},
		{"delete erases one byte without UTF-8", "plain", "synthetic-é\x7fe", "synthetic-\xc3e", true},
		{"ctrl-h erases one byte", "utf8", "synthetic-é\x08e", "synthetic-\xc3e", true},
		{"ctrl-h as the erase character erases a whole character", "utf8,erase-ctrl-h", "synthetic-é\x08e", "synthetic-e", true},
		{"delete is typed when ctrl-h is the erase character", "utf8,erase-ctrl-h", "synthetic-ab\x7f", "synthetic-a", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("ENVCTL_TEST_PASSPHRASE_TTY", tc.tty)
			output := runPassphrasePTY(t,
				passphrasePTYStep{wait: "Passphrase:", input: tc.edited + "\r"},
				passphrasePTYStep{wait: "Type it again:", input: tc.plain + "\r"},
			)
			if matched := bytes.Contains(output, []byte("passphrase-ok")); matched != tc.match {
				t.Errorf("entries matched = %v, want %v: %q", matched, tc.match, lastLine(output))
			}
		})
	}
}

func lastLine(output []byte) string {
	lines := strings.Split(strings.TrimSpace(string(output)), "\n")
	return strings.TrimSpace(lines[len(lines)-1])
}

// A prompt ended by SIGTERM or SIGHUP gives the terminal back in its normal, echoing mode.
func TestPassphraseSignalRestoresTerminal(t *testing.T) {
	for _, sig := range []syscall.Signal{syscall.SIGTERM, syscall.SIGHUP} {
		t.Run(sig.String(), func(t *testing.T) {
			t.Setenv("ENVCTL_TEST_PASSPHRASE_REPORT_TTY", "1")
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			cmd := ptyCommand(ctx, os.Args[0], "-test.run=^TestPassphrasePTYHelper$")
			cmd.Env = append(os.Environ(), "ENVCTL_TEST_PASSPHRASE_HELPER=1")
			input, err := cmd.StdinPipe()
			if err != nil {
				t.Fatal(err)
			}
			defer input.Close()
			output, err := cmd.StdoutPipe()
			if err != nil {
				t.Fatal(err)
			}
			if err := cmd.Start(); err != nil {
				t.Fatal(err)
			}
			reader := bufio.NewReader(output)
			var captured bytes.Buffer
			for !bytes.Contains(captured.Bytes(), []byte("Passphrase:")) {
				chunk, err := reader.ReadString(':')
				captured.WriteString(chunk)
				if err != nil {
					t.Fatalf("prompt not reached: %v", err)
				}
			}
			var pid int
			if _, err := fmt.Sscanf(captured.String()[strings.Index(captured.String(), "helper-pid="):], "helper-pid=%d;", &pid); err != nil {
				t.Fatalf("helper pid not reported: %v", err)
			}
			io.WriteString(input, "synthetic-partial")
			time.Sleep(50 * time.Millisecond)
			if err := syscall.Kill(pid, sig); err != nil {
				t.Fatal(err)
			}
			rest, _ := io.ReadAll(reader)
			captured.Write(rest)
			cmd.Wait()
			out := captured.String()
			if !strings.Contains(out, "passphrase entry interrupted") || !strings.Contains(out, "tty-echo-on") {
				t.Errorf("after %v: want an interrupted entry and an echoing terminal, got %q", sig, lastLine(captured.Bytes()))
			}
			if strings.Contains(out, "synthetic-partial") {
				t.Error("terminal output contains synthetic passphrase input")
			}
		})
	}
}

package cli

import (
	"bytes"
	"crypto/rand"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/rcverse/envctl/internal/store"
)

// The reader is this test binary, started again.
func init() {
	if len(os.Args) > 1 && os.Args[1] == maskCommand {
		os.Exit(runMaskReader(os.Args[2:]))
	}
}

func TestMaskerFindsAValueHoweverItArrives(t *testing.T) {
	keys := []maskedKey{{"SHORT", "ky-abcdef"}, {"LONG", "ky-abcdef-and-more"}, {"INNER", "def-and-m"}, {"OTHER", "zzzzzzzz"}, {"JOINED", "one-ky-"}}
	for _, tc := range []struct{ text, want string }{
		{"no key here, ky-abc only\n", "no key here, ky-abc only\n"},
		{"a=ky-abcdef b\n", "a=[SHORT masked] b\n"},
		{"ky-abcdef-and-more", "[LONG masked]"},
		{"ky-abcdef-and-mo.", "[SHORT masked][INNER masked]o."},
		{"ky-ky-abcdefky-abcdef", "ky-[SHORT masked][SHORT masked]"},
		{"xdef-and-more", "x[INNER masked]ore"},
		{"zzzzzzzzzzz", "[OTHER masked]"},
		{"ends with ky-abcdef-and-m", "ends with [SHORT masked][INNER masked]"},
		{"one-ky-abcdef end", "[JOINED masked][SHORT masked] end"},
		{"one-ky-abcdef-and-more", "[JOINED masked][LONG masked]"},
		{"one-ky-abcdeX", "[JOINED masked]abcdeX"},
	} {
		check := func(how string, pieces ...string) {
			t.Helper()
			var out bytes.Buffer
			m := newMasker(&out, keys)
			for _, piece := range pieces {
				if _, err := m.Write([]byte(piece)); err != nil {
					t.Fatal(err)
				}
			}
			m.flush()
			if out.String() != tc.want {
				t.Errorf("%q %s: %q, want %q", tc.text, how, out.String(), tc.want)
			}
		}
		check("whole", tc.text)
		check("byte by byte", strings.Split(tc.text, "")...)
		for i := range tc.text {
			for j := i; j < len(tc.text); j++ {
				check(fmt.Sprintf("split at %d and %d", i, j), tc.text[:i], tc.text[i:j], tc.text[j:])
			}
		}
	}
}

// A line that is over cannot hold the start of a value back.
func TestMaskerLetsAFinishedLineGo(t *testing.T) {
	var out bytes.Buffer
	m := newMasker(&out, []maskedKey{{"KEY", "ky-abcdef"}})
	m.Write([]byte("tasks\n"))
	if out.String() != "tasks\n" {
		t.Errorf("shown at once: %q", out.String())
	}
}

const printedKey = "synthetic-key-1234567890"

func maskStore(t *testing.T) *store.Store {
	t.Helper()
	s, _ := newFakeStore(t)
	for name, value := range map[string]string{"API_KEY": printedKey, "TINY": "1234567"} {
		if err := s.Set(name, value); err != nil {
			t.Fatal(err)
		}
	}
	return s
}

// collected is what an agent gets from one run: its two streams through pipes, or one pipe for both.
type collected struct {
	code           int
	stdout, stderr string
	took           time.Duration
}

func runForAgent(t *testing.T, s *store.Store, oneStream bool, args ...string) collected {
	t.Helper()
	outR, outW, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	errR, errW, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	read := func(r *os.File) chan string {
		all := make(chan string, 1)
		go func() {
			data, _ := io.ReadAll(r)
			all <- string(data)
		}()
		return all
	}
	out, errs := read(outR), read(errR)
	stderr := errW
	if oneStream {
		stderr = outW
	}
	began := time.Now()
	result := collected{code: runStore(s, args, outW, stderr)}
	result.took = time.Since(began)
	outW.Close()
	errW.Close()
	result.stdout, result.stderr = <-out, <-errs
	return result
}

const maskedNote = "envctl: note: masked API_KEY in the program's output\n"

func TestRunMasksWhatAProgramPrints(t *testing.T) {
	s := maskStore(t)
	for _, tc := range []struct {
		name, script   string
		code           int
		stdout, stderr string
	}{
		{"both streams", `echo "out $API_KEY"; echo "err $API_KEY" >&2`, 0, "out [API_KEY masked]\n", "err [API_KEY masked]\n" + maskedNote},
		{"a whole environment", `env | grep ^API_KEY`, 0, "API_KEY=[API_KEY masked]\n", maskedNote},
		{"no line end", `printf %s "$API_KEY"`, 0, "[API_KEY masked]", maskedNote},
		{"in pieces", `printf %s "${API_KEY%67890}"; sleep .1; printf '%s\n' 67890`, 0, "[API_KEY masked]\n", maskedNote},
		{"exit status", `echo "$API_KEY"; exit 7`, 7, "[API_KEY masked]\n", maskedNote},
		{"a signal", `echo "$API_KEY"; kill -TERM $$`, 143, "[API_KEY masked]\n", maskedNote},
		{"nothing printed", `echo fine; echo well >&2; exit 3`, 3, "fine\n", "well\n"},
		{"silence", `:`, 0, "", ""},
	} {
		got := runForAgent(t, s, false, "run", "--only", "API_KEY", "--", "/bin/sh", "-c", tc.script)
		if got.code != tc.code || got.stdout != tc.stdout || got.stderr != tc.stderr {
			t.Errorf("%s: exit %d, stdout %q, stderr %q", tc.name, got.code, got.stdout, got.stderr)
		}
	}
	got := runForAgent(t, s, false, "run", "--only", "OTHER_NAME=API_KEY", "--", "/bin/sh", "-c", `echo "$OTHER_NAME"`)
	if got.stdout != "[API_KEY masked]\n" || got.stderr != maskedNote {
		t.Errorf("under another name: %+v", got)
	}
}

func TestRunMasksASavedKeyTheProgramInherits(t *testing.T) {
	s := maskStore(t)
	if err := s.Set("LOADED", "synthetic-loaded-by-the-terminal"); err != nil {
		t.Fatal(err)
	}
	t.Setenv("LOADED", "synthetic-loaded-by-the-terminal")
	t.Setenv("API_KEY", "synthetic-an-older-value")
	got := runForAgent(t, s, false, "run", "--only", "TINY", "--", "/bin/sh", "-c", `echo "$LOADED $API_KEY"`)
	if got.stdout != "[LOADED masked] [API_KEY masked]\n" || got.stderr != "envctl: note: masked API_KEY, LOADED in the program's output\n" {
		t.Errorf("%+v", got)
	}
}

func TestRunLeavesShortValuesAndRawOutputAlone(t *testing.T) {
	s := maskStore(t)
	if got := runForAgent(t, s, false, "run", "--only", "TINY", "--", "/bin/sh", "-c", `echo "port 1234567 $TINY"`); got.stdout != "port 1234567 1234567\n" || got.stderr != "" {
		t.Errorf("a short value: %+v", got)
	}
	for _, options := range [][]string{{"--raw-output", "--only", "API_KEY"}, {"--only", "API_KEY", "--raw-output"}, {"--raw-output"}} {
		args := append(append([]string{"run"}, options...), "--", "/bin/sh", "-c", `echo "$API_KEY"`)
		if got := runForAgent(t, s, false, args...); got.stdout != printedKey+"\n" || got.stderr != "" {
			t.Errorf("%v: %+v", options, got)
		}
	}
	if got := runForAgent(t, s, false, "run", "--raw-output", "--raw-output", "--", "true"); got.code != exitUsage {
		t.Errorf("twice: %+v", got)
	}
}

func TestRunKeepsOrderAndEveryByte(t *testing.T) {
	s := maskStore(t)
	want := ""
	for i := range 200 {
		want += fmt.Sprintf("out%d\nerr%d\n", i, i)
	}
	got := runForAgent(t, s, true, "run", "--only", "API_KEY", "--", "/bin/sh", "-c", `i=0; while [ $i -lt 200 ]; do echo out$i; echo err$i >&2; i=$((i+1)); done`)
	if got.stdout != want {
		t.Error("the lines of the two streams changed their order")
	}
	got = runForAgent(t, s, true, "run", "--only", "API_KEY", "--", "/bin/sh", "-c", `echo "$API_KEY" >&2; echo last`)
	if got.stdout != "[API_KEY masked]\nlast\n"+maskedNote {
		t.Errorf("the note does not come last: %q", got.stdout)
	}
	data := make([]byte, 5<<20)
	rand.Read(data)
	file := filepath.Join(t.TempDir(), "data")
	if err := os.WriteFile(file, data, 0o600); err != nil {
		t.Fatal(err)
	}
	if got = runForAgent(t, s, false, "run", "--only", "API_KEY", "--", "/bin/cat", file); got.stdout != string(data) || got.stderr != "" {
		t.Errorf("5 MB came through as %d bytes, stderr %q", len(got.stdout), got.stderr)
	}
}

func TestRunToAFileIsCompleteWhenItReturns(t *testing.T) {
	s := maskStore(t)
	for range 20 {
		file, err := os.Create(filepath.Join(t.TempDir(), "log"))
		if err != nil {
			t.Fatal(err)
		}
		runStore(s, []string{"run", "--only", "API_KEY", "--", "/bin/sh", "-c", `echo "$API_KEY"; echo done`}, file, file)
		data, _ := os.ReadFile(file.Name())
		file.Close()
		if string(data) != "[API_KEY masked]\ndone\n"+maskedNote {
			t.Fatalf("the file holds %q", data)
		}
	}
}

func TestProgramLeftRunningKeepsRunningMasked(t *testing.T) {
	s := maskStore(t)
	done := filepath.Join(t.TempDir(), "done")
	script := `(for i in 1 2 3; do sleep .3; echo "tick $i $API_KEY"; done; echo finished > ` + done + `) & echo started`
	log, err := os.Create(filepath.Join(t.TempDir(), "log"))
	if err != nil {
		t.Fatal(err)
	}
	defer log.Close()
	began := time.Now()
	code := runStore(s, []string{"run", "--only", "API_KEY", "--", "/bin/sh", "-c", script}, log, log)
	if took := time.Since(began); code != exitOK || took > 700*time.Millisecond {
		t.Errorf("exit %d after %v; run waited for the program left behind", code, took)
	}
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if _, err := os.Stat(done); err == nil {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if _, err := os.Stat(done); err != nil {
		t.Fatal("the program left behind was stopped")
	}
	time.Sleep(100 * time.Millisecond)
	data, _ := os.ReadFile(log.Name())
	if want := "started\ntick 1 [API_KEY masked]\ntick 2 [API_KEY masked]\ntick 3 [API_KEY masked]\n"; string(data) != want {
		t.Errorf("the log holds %q, want %q", data, want)
	}
}

// The started program ends while another still has half a key to write.
func TestProgramLeftRunningCannotSplitAKeyAcrossTheEnd(t *testing.T) {
	s := maskStore(t)
	for _, wait := range []string{".1", ".5"} {
		got := runForAgent(t, s, false, "run", "--only", "API_KEY", "--", "/bin/sh", "-c",
			`(printf %s "log ${API_KEY%67890}"; sleep .3; echo "67890 end") & sleep `+wait)
		if got.stdout != "log [API_KEY masked] end\n" {
			t.Errorf("the program ended after %s s: %q", wait, got.stdout)
		}
	}
}

// $(envctl run ...) reads standard output to its end, and a server that kept only standard error must not
// hold it open.
func TestCallersStreamEndsWithTheProgramsOwn(t *testing.T) {
	s := maskStore(t)
	for kept, script := range map[string]string{
		"stderr": `(exec >/dev/null; sleep 1.5; echo late >&2) & echo started`,
		"stdout": `(exec 2>/dev/null; sleep 1.5; echo late) & echo started >&2`,
	} {
		outR, outW, _ := os.Pipe()
		errR, errW, _ := os.Pipe()
		ended, other := outR, errR
		if kept == "stdout" {
			ended, other = errR, outR
		}
		began := time.Now()
		runStore(s, []string{"run", "--only", "API_KEY", "--", "/bin/sh", "-c", script}, outW, errW)
		outW.Close()
		errW.Close()
		if data, _ := io.ReadAll(ended); string(data) != "started\n" || time.Since(began) > time.Second {
			t.Errorf("a server kept %s: the other stream gave %q after %v", kept, data, time.Since(began))
		}
		if data, _ := io.ReadAll(other); string(data) != "late\n" {
			t.Errorf("a server kept %s, which gave %q", kept, data)
		}
	}
}

func TestInheritedKeyWithOddBytesIsMasked(t *testing.T) {
	s := maskStore(t)
	t.Setenv("API_KEY", "synthetic-\xff\xfe-older")
	got := runForAgent(t, s, false, "run", "--only", "TINY", "--", "/bin/sh", "-c", `printf '%s\n' "$API_KEY"`)
	if got.stdout != "[API_KEY masked]\n" {
		t.Errorf("%+v", got)
	}
}

// A neighbour can make the shared output non-blocking. A full pipe then means "wait", not "gone".
func TestSlowCallerWithNonBlockingOutputLosesNothing(t *testing.T) {
	s := maskStore(t)
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	script := `sleep .1; i=0; while [ $i -lt 4000 ]; do echo "line $i 0123456789012345678901234567890123456789"; i=$((i+1)); done; echo last`
	done := make(chan int, 1)
	go func() {
		code := runStore(s, []string{"run", "--only", "API_KEY", "--", "/bin/sh", "-c", script}, w, w)
		w.Close()
		done <- code
	}()
	time.Sleep(50 * time.Millisecond)
	if err := syscall.SetNonblock(int(w.Fd()), true); err != nil {
		t.Fatal(err)
	}
	time.Sleep(400 * time.Millisecond) // the pipe is full by now
	data, _ := io.ReadAll(r)
	if code := <-done; code != exitOK || !strings.HasSuffix(string(data), "last\n") || strings.Count(string(data), "\n") != 4001 {
		t.Errorf("exit %d, %d lines came through", code, strings.Count(string(data), "\n"))
	}
}

// A full disk, for example. The program has gone, so envctl has to say it.
func TestOutputThatCannotBeWrittenIsAnError(t *testing.T) {
	s := maskStore(t)
	path := filepath.Join(t.TempDir(), "closed")
	if err := os.WriteFile(path, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	unwritable, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer unwritable.Close()
	for script, want := range map[string]int{"echo lost": exitSystem, "echo lost; exit 7": 7, ":": exitOK} {
		r, w, err := os.Pipe()
		if err != nil {
			t.Fatal(err)
		}
		code := runStore(s, []string{"run", "--only", "API_KEY", "--", "/bin/sh", "-c", script}, unwritable, w)
		w.Close()
		said, _ := io.ReadAll(r)
		if code != want || strings.HasPrefix(string(said), "envctl: the program's output could not be written: ") != (want != exitOK) {
			t.Errorf("%q: exit %d, stderr %q", script, code, said)
		}
	}
}

// A caller that has read enough, such as head, is no error.
func TestCallerThatStopsReadingIsNoError(t *testing.T) {
	s := maskStore(t)
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	errR, errW, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	r.Close()
	code := runStore(s, []string{"run", "--only", "API_KEY", "--", "/bin/sh", "-c", "echo hi; exit 0"}, w, errW)
	w.Close()
	errW.Close()
	if said, _ := io.ReadAll(errR); code != exitOK || len(said) != 0 {
		t.Errorf("exit %d, stderr %q", code, said)
	}
}

func TestReaderGetsValuesOnlyThroughItsPipe(t *testing.T) {
	s := maskStore(t)
	t.Setenv("API_KEY", printedKey) // what envctl inherits, its reader must not
	var reader *exec.Cmd
	start := maskReader
	t.Cleanup(func() { maskReader = start })
	maskReader = func() (*exec.Cmd, error) {
		var err error
		reader, err = start()
		return reader, err
	}
	listing := filepath.Join(t.TempDir(), "ps")
	// The program lists every process with its arguments and environment while the reader is there.
	got := runForAgent(t, s, false, "run", "--only", "API_KEY", "--", "/bin/sh", "-c", `unset API_KEY; ps -Eww -A -o pid=,command= > `+listing+` 2>/dev/null || ps eww -A > `+listing)
	if got.code != exitOK || reader == nil {
		t.Fatalf("no reader ran: %+v", got)
	}
	if strings.Contains(strings.Join(reader.Args, " "), printedKey) || reader.Env == nil || len(reader.Env) != 0 {
		t.Errorf("the reader was given arguments %q and environment %q", reader.Args, reader.Env)
	}
	data, err := os.ReadFile(listing)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for line := range strings.Lines(string(data)) {
		if strings.Contains(line, maskCommand+" ") {
			found = true
			if strings.Contains(line, printedKey) {
				t.Error("the process list shows a value beside the reader")
			}
		}
	}
	if !found {
		t.Error("the process list does not show the reader, so this test proves nothing")
	}
}

func TestReaderEndsWithTheRun(t *testing.T) {
	s := maskStore(t)
	var reader *exec.Cmd
	start := maskReader
	t.Cleanup(func() { maskReader = start })
	maskReader = func() (*exec.Cmd, error) {
		var err error
		reader, err = start()
		return reader, err
	}
	for _, args := range [][]string{{"/bin/echo", "hi"}, {"/no-such-program"}} {
		runForAgent(t, s, false, append([]string{"run", "--only", "API_KEY", "--"}, args...)...)
		ended := make(chan error, 1)
		go func() { ended <- reader.Wait() }()
		select {
		case <-ended:
		case <-time.After(3 * time.Second):
			t.Errorf("%v: the reader is still there", args)
		}
	}
}

func TestRunRefusesWhenItCannotMask(t *testing.T) {
	s := maskStore(t)
	start := maskReader
	t.Cleanup(func() { maskReader = start })
	maskReader = func() (*exec.Cmd, error) { return exec.Command("/no-such-reader"), nil }
	got := runForAgent(t, s, false, "run", "--only", "API_KEY", "--", "/bin/echo", "ran")
	if got.code != exitSystem || got.stdout != "" || got.stderr != "envctl: cannot mask the program's output; it was not started\n" {
		t.Errorf("%+v", got)
	}
}

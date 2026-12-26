package cli

import (
	"bufio"
	"encoding/json"
	"io"
	"maps"
	"os"
	"os/exec"
	"os/signal"
	"slices"
	"strconv"
	"syscall"

	"github.com/rcverse/envctl/internal/exit"
	"golang.org/x/sys/unix"
	"golang.org/x/term"
)

// A program that envctl run starts can print the keys it was given. When its output goes to an agent, a
// pipe or a file, a reader puts "[NAME masked]" where a whole value stood. A terminal gets the program's
// output untouched.
//
// The reader is a second envctl process, because output can come after envctl is gone: from a program left
// running, or from one that tidies up after an interrupt that ended envctl. It ends when nothing can write
// to its pipes any more. It receives the values on its standard input, which is a private pipe, and never in
// its arguments, its environment or a file.

// shortestMasked is the length under which a value is left alone, because it would match ordinary text.
const shortestMasked = 8

const maskCommand = "__mask"

// pipeHolds is the most that can wait between a program and its reader.
const pipeHolds = 8 << 20

type maskedKey struct {
	Name  string
	Value string
}

// sentKey is how a value travels to the reader: as bytes, because one that envctl did not save can hold any.
type sentKey struct {
	Name  string
	Value []byte
}

// masker replaces whole values in a stream that arrives in pieces.
type masker struct {
	w      io.Writer
	keys   []maskedKey // the longest first, so that a value inside another does not cut it in two
	starts [256]bool
	held   []byte // the end of the stream so far, when it could be the start of a value
	seen   map[string]bool
}

func newMasker(w io.Writer, keys []maskedKey) *masker {
	m := &masker{w: w, keys: slices.Clone(keys), seen: make(map[string]bool)}
	slices.SortStableFunc(m.keys, func(a, b maskedKey) int { return len(b.Value) - len(a.Value) })
	for _, key := range m.keys {
		m.starts[key.Value[0]] = true
	}
	return m
}

func (m *masker) Write(p []byte) (int, error) {
	m.held = append(m.held, p...)
	return len(p), m.pass(false)
}

// flush lets go of what was held, once no more of it can come.
func (m *masker) flush() error { return m.pass(true) }

func (m *masker) pass(end bool) error {
	var out []byte
	rest, at := m.held, 0
scan:
	for at < len(rest) {
		key, unsure := m.find(rest[at:], end)
		if unsure {
			break
		}
		if key == nil {
			at++
			continue
		}
		// Another value can begin inside this one and go on after it.
		names, stop := "["+key.Name+" masked]", at+len(key.Value)
		found := []string{key.Name}
		for next := at + 1; next < stop; next++ {
			key, unsure := m.find(rest[next:], end)
			if unsure {
				break scan
			}
			if key != nil && next+len(key.Value) > stop {
				stop = next + len(key.Value)
				if !slices.Contains(found, key.Name) {
					names, found = names+"["+key.Name+" masked]", append(found, key.Name)
				}
			}
		}
		for _, name := range found {
			m.seen[name] = true
		}
		out = append(append(out, rest[:at]...), names...)
		rest, at = rest[stop:], 0
	}
	out = append(out, rest[:at]...)
	m.held = append(m.held[:0], rest[at:]...)
	if len(out) == 0 {
		return nil
	}
	_, err := m.w.Write(out)
	return err
}

// find returns the longest value that text begins with. It is unsure while text could still become a longer
// one, unless this is the end.
func (m *masker) find(text []byte, end bool) (key *maskedKey, unsure bool) {
	if !m.starts[text[0]] {
		return nil, false
	}
	for i := range m.keys {
		value := m.keys[i].Value
		if len(text) >= len(value) {
			if string(text[:len(value)]) == value {
				return &m.keys[i], false
			}
		} else if !end && value[:len(text)] == string(text) {
			return nil, true
		}
	}
	return nil, false
}

// masksFor are the values to look for: those the program is given, and those it inherits under the name of a
// saved key.
func masksFor(values []deliveryValue, names []string, lookup func(string) (string, bool)) []maskedKey {
	var keys []maskedKey
	add := func(name, value string) {
		if key := (maskedKey{name, value}); len(value) >= shortestMasked && !slices.Contains(keys, key) {
			keys = append(keys, key)
		}
	}
	for _, credential := range values {
		add(credential.name, credential.value)
	}
	for _, name := range names {
		if value, found := lookup(name); found {
			add(name, value)
		}
	}
	return keys
}

// output is where one run's program writes, and the reader between it and the caller.
type output struct {
	stdout, stderr io.Writer
	reader         *exec.Cmd
	control        *os.File // envctl's end: the values, then a byte once the program has ended
	reply          *os.File
	pipes          []*os.File // the program's ends
}

// maskReader is the reader, before it is told how many streams it has. In a test it is the test itself.
var maskReader = func() (*exec.Cmd, error) {
	self, err := os.Executable()
	if err != nil {
		return nil, err
	}
	return exec.Command(self, maskCommand), nil
}

// maskOutput puts a reader between the program and each stream that is not a terminal. With nothing to look
// for, or no such stream, the program writes straight to the caller.
func maskOutput(stdout, stderr io.Writer, keys []maskedKey) (*output, error) {
	o := &output{stdout: stdout, stderr: stderr}
	out, outFile := stdout.(*os.File)
	err, errFile := stderr.(*os.File)
	// Only a test passes anything but a file.
	outMasked := outFile && !term.IsTerminal(int(out.Fd()))
	errMasked := errFile && !term.IsTerminal(int(err.Fd()))
	if len(keys) == 0 || !outMasked && !errMasked {
		return o, nil
	}
	if failed := o.start(out, err, outMasked, errMasked, keys); failed != nil {
		o.close()
		return nil, exit.New(exitSystem, "cannot mask the program's output; it was not started")
	}
	return o, nil
}

func (o *output) start(out, err *os.File, outMasked, errMasked bool, keys []maskedKey) error {
	reader, failed := maskReader()
	if failed != nil {
		return failed
	}
	var theirs []*os.File
	defer func() {
		for _, file := range theirs {
			file.Close()
		}
	}()
	stream := func(to *os.File) (*os.File, error) {
		r, w, err := programPipe()
		if err != nil {
			return nil, err
		}
		theirs, o.pipes = append(theirs, r), append(o.pipes, w)
		reader.ExtraFiles = append(reader.ExtraFiles, r, to)
		return w, nil
	}
	control, ours, failed := os.Pipe()
	if failed != nil {
		return failed
	}
	theirs, o.control = append(theirs, control), ours
	reply, answer, failed := os.Pipe()
	if failed != nil {
		return failed
	}
	theirs, o.reply = append(theirs, answer), reply
	if outMasked {
		if o.stdout, failed = stream(out); failed != nil {
			return failed
		}
	}
	if errMasked {
		// Both to one place: one pipe keeps the order the program wrote in.
		if outMasked && sameFile(out, err) {
			o.stderr = o.stdout
		} else if o.stderr, failed = stream(err); failed != nil {
			return failed
		}
	}
	reader.Args = append(reader.Args, strconv.Itoa(len(reader.ExtraFiles)/2))
	reader.Stdin, reader.Stdout = control, answer
	reader.Env = []string{} // the inherited one can hold keys
	reader.Dir = "/"
	reader.SysProcAttr = &syscall.SysProcAttr{Setsid: true} // an interrupt is for the program, not its reader
	if failed := reader.Start(); failed != nil {
		return failed
	}
	o.reader = reader
	sent := make([]sentKey, len(keys))
	for i, key := range keys {
		sent[i] = sentKey{key.Name, []byte(key.Value)}
	}
	return json.NewEncoder(o.control).Encode(sent)
}

func sameFile(a, b *os.File) bool {
	first, err := a.Stat()
	if err != nil {
		return false
	}
	second, err := b.Stat()
	if err != nil || !os.SameFile(first, second) {
		return false
	}
	// Network sockets have no number of their own to tell them apart by.
	stat, known := first.Sys().(*syscall.Stat_t)
	return known && stat.Ino != 0
}

// started drops envctl's copies of the program's ends, so that the reader sees when the last writer is gone.
func (o *output) started() {
	for _, w := range o.pipes {
		w.Close()
	}
	o.pipes = nil
}

// report is what the reader says once the program has ended.
type report struct {
	Masked []string // the names of the keys that the program printed
	Lost   string   // why output did not reach the caller, when it was not the caller's choice
}

// finish waits until everything the program wrote has reached the caller. A program left running keeps its
// reader.
func (o *output) finish() report {
	o.started()
	if o.reader == nil {
		return report{}
	}
	defer o.close()
	var said report
	if _, err := o.control.Write([]byte("\n")); err != nil {
		return report{Lost: "its reader stopped"}
	}
	if err := json.NewDecoder(o.reply).Decode(&said); err != nil {
		return report{Lost: "its reader stopped"}
	}
	return said
}

func (o *output) close() {
	o.started()
	for _, file := range []*os.File{o.control, o.reply} {
		if file != nil {
			file.Close()
		}
	}
	o.control, o.reply = nil, nil
}

// callerStream is one of the caller's streams. Whoever shares it can have made it non-blocking, and then a
// full pipe asks for patience.
type callerStream int

func (c callerStream) Write(p []byte) (int, error) {
	written := 0
	for written < len(p) {
		n, err := unix.Write(int(c), p[written:])
		if n > 0 {
			written += n
		}
		switch err {
		case nil, unix.EINTR:
		case unix.EAGAIN:
			unix.Poll([]unix.PollFd{{Fd: int32(c), Events: unix.POLLOUT}}, -1)
		default:
			return written, err
		}
	}
	return written, nil
}

// readerStream is one of the program's pipes, and the caller's stream it goes to.
type readerStream struct {
	fd     int
	caller callerStream
	masker *masker
	open   bool
	lost   string
}

// take moves what is there now. At the end of the pipe, or when the caller is gone, it closes both sides, so that
// the program and the caller each see what they would without a reader.
func (s *readerStream) take(buf []byte) int {
	n, err := unix.Read(s.fd, buf)
	if err == unix.EINTR || err == unix.EAGAIN {
		return 0
	}
	ended := n <= 0
	if ended {
		err = s.masker.flush()
	} else {
		_, err = s.masker.Write(buf[:n])
	}
	if err != nil && err != unix.EPIPE && err != unix.ECONNRESET {
		s.lost = err.Error()
	}
	if ended || err != nil {
		unix.Close(s.fd)
		unix.Close(int(s.caller))
		s.open = false
		return 0
	}
	return n
}

// runMaskReader is the reader process: standard input is control, standard output the reply, and from
// descriptor 3 each of the program's pipes is followed by the stream it goes to. args is their number.
func runMaskReader(args []string) int {
	if len(args) != 1 || args[0] != "1" && args[0] != "2" {
		return exitUsage
	}
	signal.Ignore(syscall.SIGINT, syscall.SIGQUIT, syscall.SIGHUP, syscall.SIGTERM, syscall.SIGPIPE)
	control := bufio.NewReader(os.Stdin)
	line, err := control.ReadBytes('\n')
	var sent []sentKey
	if err != nil || json.Unmarshal(line, &sent) != nil || len(sent) == 0 {
		return exitUsage
	}
	keys := make([]maskedKey, len(sent))
	for i, key := range sent {
		keys[i] = maskedKey{key.Name, string(key.Value)}
	}
	seen := make(map[string]bool)
	var streams []*readerStream
	for fd := 3; len(streams) < int(args[0][0]-'0'); fd += 2 {
		caller := callerStream(fd + 1)
		m := newMasker(caller, keys)
		m.seen = seen
		streams = append(streams, &readerStream{fd: fd, caller: caller, masker: m, open: true})
	}
	buf := make([]byte, 64<<10)
	waiting := true // envctl has not asked yet
	for {
		var polls []unix.PollFd
		var open []*readerStream
		for _, s := range streams {
			if s.open {
				open, polls = append(open, s), append(polls, unix.PollFd{Fd: int32(s.fd), Events: unix.POLLIN})
			}
		}
		if len(open) == 0 && !waiting {
			return exitOK
		}
		timeout := -1
		if waiting {
			polls = append(polls, unix.PollFd{Fd: 0, Events: unix.POLLIN})
			if control.Buffered() > 0 { // a quick program had ended when the values were read
				timeout = 0
			}
		}
		if _, err := unix.Poll(polls, timeout); err != nil {
			if err == unix.EINTR {
				continue
			}
			return exitSystem
		}
		for i, s := range open {
			if polls[i].Revents != 0 {
				s.take(buf)
			}
		}
		if waiting && (timeout == 0 || polls[len(polls)-1].Revents != 0) {
			waiting = false
			if _, err := control.ReadByte(); err != nil {
				continue // envctl was stopped; the program may still be writing
			}
			for _, s := range open {
				s.drain(buf)
			}
			var said report
			for _, s := range streams {
				if s.lost != "" {
					said.Lost = s.lost
				}
			}
			said.Masked = slices.Sorted(maps.Keys(seen))
			json.NewEncoder(os.Stdout).Encode(said)
			os.Stdout.Close()
		}
	}
}

// drain passes on everything the ended program wrote. A program left running may write for ever, so it stops
// after more than a pipe can hold. What could be the start of a value stays held for as long as somebody can
// write the rest of it.
func (s *readerStream) drain(buf []byte) {
	for taken := 0; s.open && taken <= 2*pipeHolds; {
		ready := []unix.PollFd{{Fd: int32(s.fd), Events: unix.POLLIN}}
		if n, err := unix.Poll(ready, 0); err == unix.EINTR {
			continue
		} else if err != nil || n == 0 {
			break
		}
		taken += s.take(buf)
	}
}

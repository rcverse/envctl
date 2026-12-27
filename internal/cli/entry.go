package cli

import (
	"errors"
	"io"
	"io/fs"
	"net"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/rcverse/envctl/internal/entry"
	"github.com/rcverse/envctl/internal/exit"
	"github.com/rcverse/envctl/internal/render"
	"github.com/rcverse/envctl/internal/store"
)

// errEntryStopped says that a signal ends envctl. No caller sees it, because envctl is gone first.
var errEntryStopped = exit.New(exitUsage, "entry interrupted")

// errEntryTimeout marks the five-minute limit: the waiting caller must not
// hang forever.
var errEntryTimeout = errors.New("entry timed out")

// Entry collects a credential value in a fresh, frontmost terminal window:
// masked entry with a five-minute limit, and a names-only completion
// for the caller. The value travels only through an in-memory unix socket
// connection — no regular file ever holds it — and the private 0700 workspace
// is removed before Prompt returns; the value never appears in argv, logs,
// persisted state or caller output.
type Entry struct {
	launcher Launcher
	timeout  time.Duration
	poll     time.Duration
	opened   func() // called once the window is there, before the wait for it
	typed    func() // called when the user first types in the terminal they started from
}

// open launches the window and says so. A launch that fails says nothing here.
func (e *Entry) open(script string, first *firstWindow) error {
	launched := make(chan error, 1)
	go func() { launched <- e.launcher.Launch(script) }()
	for opening := true; opening; {
		select {
		case err := <-launched:
			if err != nil {
				return err
			}
			opening = false
		case <-time.After(e.poll):
		}
		// The last turn comes after the launch, so that the page's question about colours finds the terminal quiet.
		if first.tend() {
			return errEntryStopped
		}
	}
	if e.opened != nil {
		e.opened()
	}
	return nil
}

// announcing is e with a word to the terminal the user typed in, for as long as a window is open.
func (e *Entry) announcing(page render.Page, opened func()) *Entry {
	window := *e
	window.opened = opened
	window.typed = func() { page.Message(render.Warn, "What you type here goes nowhere. Use the new window.") }
	return &window
}

// valueResult is the value the accept loop read from the entry script.
type valueResult struct {
	value string
	err   error
}

// Prompt asks for name's value, distinguishing a new credential from an
// overwrite, and blocks until entry completes, is cancelled or times out.
// Every failure is a names-only exit-1 error, per A3.
func (e *Entry) Prompt(name string, overwrite bool, policy store.Policy) (string, store.Policy, error) {
	if err := store.ValidateName(name); err != nil {
		return "", "", exit.New(exitUsage, "%v", err)
	}
	first := holdFirstWindow()
	defer first.end() // last, because a signal ends envctl there
	dir, err := os.MkdirTemp("", "envctl-entry-")
	if err != nil {
		return "", "", exit.New(exitSystem, "cannot prepare entry for %s", name)
	}
	defer os.RemoveAll(dir)
	scope := ""
	if policy != "" {
		scope = policy.Scope()
	}
	script := filepath.Join(dir, "entry.command")
	if err := os.WriteFile(script, []byte(entry.Script(dir, name, overwrite, e.timeout, scope)), 0o700); err != nil {
		return "", "", exit.New(exitSystem, "cannot prepare entry for %s", name)
	}
	// The value returns over an in-memory unix socket connection; the
	// socket path is only a rendezvous point and holds nothing. The
	// accept runs concurrently so the script never blocks on delivery,
	// however entry resolves; listener.Close unblocks it on every exit.
	listener, err := net.Listen("unix", filepath.Join(dir, "value.sock"))
	if err != nil {
		return "", "", exit.New(exitSystem, "cannot prepare entry for %s", name)
	}
	defer listener.Close()
	deadline := time.Now().Add(e.timeout)
	valueCh := make(chan valueResult, 1)
	go func() {
		conn, err := listener.Accept()
		if err != nil {
			valueCh <- valueResult{err: err}
			return
		}
		defer conn.Close()
		data, err := io.ReadAll(conn)
		valueCh <- valueResult{value: string(data), err: err}
	}()
	if err := e.open(script, first); err != nil {
		return "", "", exit.New(exitUsage, "cannot open a terminal window to enter %s: %v", name, err)
	}
	status, err := e.wait(dir, deadline, first)
	if status == "timeout" || errors.Is(err, errEntryTimeout) {
		return "", "", exit.New(exitUsage, "timed out waiting for entry of %s; nothing was stored", name)
	}
	if err != nil {
		return "", "", err
	}
	if status == "cancelled" {
		return "", "", exit.New(exitUsage, "entry cancelled for %s; nothing was stored", name)
	}
	if status == "invalid" {
		return "", "", exit.New(exitUsage, "invalid value for %s: use printable ASCII; nothing was stored", name)
	}
	selected := parseScope(status)
	if selected == "" || (policy != "" && selected != policy) {
		return "", "", exit.New(exitUsage, "entry for %s did not complete", name)
	}
	res, err := waitEntryValue(valueCh, deadline, first)
	if errors.Is(err, errEntryStopped) {
		return "", "", err
	}
	if errors.Is(err, errEntryTimeout) {
		return "", "", exit.New(exitUsage, "timed out waiting for entry of %s; nothing was stored", name)
	}
	if res.err != nil {
		return "", "", exit.New(exitUsage, "entry for %s did not complete", name)
	}
	if err := store.ValidateValue(res.value); err != nil {
		if res.value == "" {
			return "", "", exit.New(exitUsage, "%s: %v", name, err).Say("You typed nothing, so nothing was saved.")
		}
		return "", "", exit.New(exitUsage, "%s: %v", name, err)
	}
	return res.value, selected, nil
}

func waitEntryValue(valueCh <-chan valueResult, deadline time.Time, first *firstWindow) (valueResult, error) {
	timer := time.NewTimer(time.Until(deadline))
	defer timer.Stop()
	select {
	case res := <-valueCh:
		return res, nil
	case first.stop = <-first.stops:
		return valueResult{}, errEntryStopped
	case <-timer.C:
	}
	select {
	case res := <-valueCh:
		return res, nil
	default:
		return valueResult{}, errEntryTimeout
	}
}

// wait polls for the script's status file, which is written only when
// entry resolves one way or another, until the deadline passes.
func (e *Entry) wait(dir string, deadline time.Time, first *firstWindow) (string, error) {
	statusPath := filepath.Join(dir, "status")
	told := false
	for {
		if first.tend() {
			return "", errEntryStopped
		}
		if first.typed && !told && e.typed != nil {
			told = true
			e.typed()
		}
		data, err := os.ReadFile(statusPath)
		if err == nil {
			if s := strings.TrimSpace(string(data)); s != "" {
				return s, nil
			}
		} else if !errors.Is(err, fs.ErrNotExist) {
			return "", exit.New(exitSystem, "cannot read the entry result")
		}
		if time.Now().After(deadline) {
			return "", errEntryTimeout
		}
		time.Sleep(e.poll)
	}
}

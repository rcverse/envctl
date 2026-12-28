package cli

import (
	"errors"
	"io"
	"net"
	"os"
	"path/filepath"
	"time"

	"github.com/rcverse/envctl/internal/entry"
	"github.com/rcverse/envctl/internal/exit"
	"github.com/rcverse/envctl/internal/store"
)

func peekFragment(value string) (string, bool) {
	if len(value) < 12 {
		return "", false
	}
	return value[:4] + "…" + value[len(value)-4:], true
}

func (e *Entry) Peek(name, value string) error {
	if err := store.ValidateName(name); err != nil {
		return exit.New(exitUsage, "%v", err)
	}
	fragment, safe := peekFragment(value)
	first := holdFirstWindow()
	defer first.end() // last, because a signal ends envctl there
	dir, err := os.MkdirTemp("", "envctl-peek-")
	if err != nil {
		return exit.New(exitSystem, "cannot prepare peek for %s", name)
	}
	defer os.RemoveAll(dir)
	script := filepath.Join(dir, "peek.command")
	if err := os.WriteFile(script, []byte(entry.PeekScript(dir, name, safe, e.timeout)), 0o700); err != nil {
		return exit.New(exitSystem, "cannot prepare peek for %s", name)
	}
	listener, err := net.Listen("unix", filepath.Join(dir, "peek.sock"))
	if err != nil {
		return exit.New(exitSystem, "cannot prepare peek for %s", name)
	}
	defer listener.Close()
	delivered := make(chan error, 1)
	go func() {
		conn, err := listener.Accept()
		if err == nil {
			_, err = io.WriteString(conn, fragment+"\n")
			conn.Close()
		}
		delivered <- err
	}()
	if err := e.open(script, first); err != nil {
		return exit.New(exitUsage, "cannot open a terminal window to peek %s: %v", name, exit.Inner{Err: err})
	}
	status, err := e.wait(dir, time.Now().Add(e.timeout), first)
	if errors.Is(err, errEntryTimeout) {
		return exit.New(exitUsage, "timed out waiting for peek of %s", name)
	}
	if err != nil {
		return err
	}
	if status == "cancelled" {
		return exit.New(exitUsage, "peek cancelled for %s", name)
	}
	if status == "short" {
		return exit.New(exitUsage, "%s is too short to peek safely", name)
	}
	if status == "timeout" {
		return exit.New(exitUsage, "timed out waiting for peek of %s", name)
	}
	if status != "ok" {
		return exit.New(exitUsage, "peek for %s did not complete", name)
	}
	if err := <-delivered; err != nil {
		return exit.New(exitUsage, "peek for %s did not complete", name)
	}
	return nil
}

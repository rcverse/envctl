package main

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// errEntryTimeout marks the five-minute limit: the waiting caller must not
// hang forever.
var errEntryTimeout = errors.New("entry timed out")

// Entry collects a credential value in a fresh, frontmost terminal window:
// masked double entry with a five-minute limit, and a names-only completion
// for the caller. The value travels only through an in-memory unix socket
// connection — no regular file ever holds it — and the private 0700 workspace
// is removed before Prompt returns; the value never appears in argv, logs,
// persisted state or caller output.
type Entry struct {
	launcher Launcher
	timeout  time.Duration
	poll     time.Duration
}

// valueResult is the value the accept loop read from the entry script.
type valueResult struct {
	value string
	err   error
}

// Prompt asks for name's value, distinguishing a new credential from an
// overwrite, and blocks until entry completes, is cancelled or times out.
// Every failure is a names-only exit-1 error, per A3.
func (e *Entry) Prompt(name string, overwrite bool) (string, error) {
	if err := ValidateName(name); err != nil {
		return "", failf(exitUsage, "%v", err)
	}
	dir, err := os.MkdirTemp("", "envctl-entry-")
	if err != nil {
		return "", failf(exitSystem, "cannot prepare entry for %s", name)
	}
	defer os.RemoveAll(dir)
	script := filepath.Join(dir, "entry.command")
	if err := os.WriteFile(script, []byte(entryScript(dir, name, overwrite, e.timeout)), 0o700); err != nil {
		return "", failf(exitSystem, "cannot prepare entry for %s", name)
	}
	// The value returns over an in-memory unix socket connection; the
	// socket path is only a rendezvous point and holds nothing. The
	// accept runs concurrently so the script never blocks on delivery,
	// however entry resolves; listener.Close unblocks it on every exit.
	listener, err := net.Listen("unix", filepath.Join(dir, "value.sock"))
	if err != nil {
		return "", failf(exitSystem, "cannot prepare entry for %s", name)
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
	if err := e.launcher.Launch(script); err != nil {
		return "", failf(exitUsage, "cannot open a terminal window to enter %s: %v", name, err)
	}
	status, err := e.wait(dir, deadline)
	if status == "timeout" || errors.Is(err, errEntryTimeout) {
		return "", failf(exitUsage, "timed out waiting for entry of %s; nothing was stored", name)
	}
	if err != nil {
		return "", err
	}
	if status == "mismatch" {
		return "", failf(exitUsage, "the two entries did not match for %s; nothing was stored", name)
	}
	if status == "cancelled" {
		return "", failf(exitUsage, "entry cancelled for %s; nothing was stored", name)
	}
	if status == "invalid" {
		return "", failf(exitUsage, "invalid value for %s: use printable ASCII; nothing was stored", name)
	}
	if status != "ok" {
		return "", failf(exitUsage, "entry for %s did not complete", name)
	}
	res, err := waitEntryValue(valueCh, deadline)
	if errors.Is(err, errEntryTimeout) {
		return "", failf(exitUsage, "timed out waiting for entry of %s; nothing was stored", name)
	}
	if res.err != nil {
		return "", failf(exitUsage, "entry for %s did not complete", name)
	}
	if err := ValidateValue(res.value); err != nil {
		return "", failf(exitUsage, "%s: %v", name, err)
	}
	return res.value, nil
}

func waitEntryValue(valueCh <-chan valueResult, deadline time.Time) (valueResult, error) {
	timer := time.NewTimer(time.Until(deadline))
	defer timer.Stop()
	select {
	case res := <-valueCh:
		return res, nil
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
func (e *Entry) wait(dir string, deadline time.Time) (string, error) {
	statusPath := filepath.Join(dir, "status")
	for {
		data, err := os.ReadFile(statusPath)
		if err == nil {
			if s := strings.TrimSpace(string(data)); s != "" {
				return s, nil
			}
		} else if !errors.Is(err, fs.ErrNotExist) {
			return "", failf(exitSystem, "cannot read the entry result")
		}
		if time.Now().After(deadline) {
			return "", errEntryTimeout
		}
		time.Sleep(e.poll)
	}
}

// shellQuote single-quotes one word for the generated zsh script.
func shellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

// entryScript renders the prompt script run inside the fresh window. The
// prompt names the credential and identifies new versus overwrite (A2).
// The script, its argv and the status file are names-only; the entered
// value leaves the window only through the in-memory unix socket.
func entryScript(dir, name string, overwrite bool, timeout time.Duration) string {
	kind := "New credential"
	heading := "Store a credential"
	if overwrite {
		kind = "Overwrite · replaces the existing value"
		heading = "Replace a credential"
	}
	return fmt.Sprintf(`#!/bin/zsh
emulate -L zsh
unsetopt BG_NICE
umask 077
entry_dir=%s
read_masked() {
  entered=
  local key
  local -i byte
  local -x LC_ALL=C
  while IFS= read -rs -k 1 -u 0 key; do
    case $key in
      ($'\n'|$'\r')
        print
        return 0
        ;;
      ($'\003'|$'\004')
        fail_entry cancelled 'Entry cancelled'
        ;;
      ($'\177'|$'\b')
        if [[ -n $entered ]]; then
          entered=${entered[1,-2]}
          print -rn -- $'\b \b'
        fi
        ;;
      (*)
        printf -v byte '%%d' "'$key"
        if (( byte < 32 || byte > 126 )); then
          fail_entry invalid 'Unsupported input — use printable ASCII'
        fi
        entered+=$key
        print -rn -- "${accent}•${reset}"
        ;;
    esac
  done
  return 1
}
fail_entry() {
  print
  print -r -- "${accent}✧${reset}  ${bold}Result${reset}"
  print -r -- "  ${fail_colour}✗${reset} $2"
  print -r -- "  ${meta}Nothing was stored. You can close this window.${reset}"
  { print -r -- "$1" > "$entry_dir/status"; } 2>/dev/null
  exit 0
}
trap 'fail_entry cancelled "Entry cancelled"' INT TERM HUP
trap 'fail_entry timeout "Entry timed out"' USR1
entry_tty=
watchdog=
cleanup_entry() {
  if [[ -n $watchdog ]]; then
    kill -TERM "$watchdog" 2>/dev/null
    wait "$watchdog" 2>/dev/null
  fi
  if [[ -n $entry_tty ]]; then
    /bin/stty "$entry_tty" <&0 2>/dev/null
  fi
}
trap cleanup_entry EXIT
reset=
bold=
heading_colour=
accent=
meta=
ok_colour=
warn_colour=
fail_colour=
if [[ -z ${NO_COLOR:-} && ${TERM:-dumb} != dumb ]]; then
  reset=$'\033[0m'
  bold=$'\033[1m'
  if [[ $TERM == *256color* ]]; then
    heading_colour=$'\033[1;38;5;223m'
    accent=$'\033[38;5;153m'
    meta=$'\033[38;5;250m'
    ok_colour=$'\033[38;5;193m'
    warn_colour=$'\033[38;5;179m'
    fail_colour=$'\033[38;5;174m'
  else
    heading_colour=$'\033[1;33m'
    accent=$'\033[34m'
    meta=$'\033[90m'
    ok_colour=$'\033[32m'
    warn_colour=$'\033[33m'
    fail_colour=$'\033[31m'
  fi
fi
zmodload zsh/zselect || fail_entry failed 'Could not prepare the entry timer'
(
  zselect -t %d
  kill -USR1 $$ 2>/dev/null
) </dev/null >/dev/null 2>&1 &
watchdog=$!
if [[ -t 0 ]]; then
  entry_tty=$(/bin/stty -g <&0) || fail_entry failed 'Could not prepare masked input'
  /bin/stty raw -echo opost <&0 || fail_entry failed 'Could not prepare masked input'
fi
print -r -- "${heading_colour}✦ ENVCTL${reset} ${meta}/ ENTRY${reset}"
print -r -- "${bold}%s${reset}"
print
print -r -- "${accent}◇${reset}  ${bold}Credential${reset}"
print -r -- "  %s"
print -r -- "  ${meta}%s${reset}"
print
print -r -- "${accent}✎${reset}  ${bold}Value${reset}"
print -r -- '  One bullet per character; backspace erases. Ctrl-C cancels.'
print -rn -- '  Value: '
read_masked || fail_entry cancelled 'Entry cancelled'
first=$entered
print
print -r -- "${accent}↻${reset}  ${bold}Confirmation${reset}"
print -rn -- '  Confirm: '
read_masked || fail_entry cancelled 'Entry cancelled'
second=$entered
if [[ $first != $second ]]; then
  fail_entry mismatch 'Entries did not match'
fi
zmodload zsh/net/socket
if ! zsocket "$entry_dir/value.sock"; then
  print -r -- failed > "$entry_dir/status"
  print -r -- 'envctl: could not return the entry; nothing was stored.'
  exit 0
fi
print -rn -- "$first" >&$REPLY
print
print -r -- "${accent}✧${reset}  ${bold}Result${reset}"
print -r -- ok > "$entry_dir/status"
print -r -- "  ${ok_colour}✓${reset} Entry complete — ${#first} characters"
print -r -- "  ${meta}You can close this window.${reset}"
`, shellQuote(dir), max(1, (timeout+10*time.Millisecond-1)/(10*time.Millisecond)), heading, name, kind)
}

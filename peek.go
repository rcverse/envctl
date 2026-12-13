package main

import (
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"time"
)

func peekFragment(value string) (string, bool) {
	if len(value) < 12 {
		return "", false
	}
	return value[:4] + "…" + value[len(value)-4:], true
}

func (e *Entry) Peek(name, value string) error {
	if err := ValidateName(name); err != nil {
		return failf(exitUsage, "%v", err)
	}
	fragment, safe := peekFragment(value)
	dir, err := os.MkdirTemp("", "envctl-peek-")
	if err != nil {
		return failf(exitSystem, "cannot prepare peek for %s", name)
	}
	defer os.RemoveAll(dir)
	script := filepath.Join(dir, "peek.command")
	if err := os.WriteFile(script, []byte(peekScript(dir, name, safe, e.timeout)), 0o700); err != nil {
		return failf(exitSystem, "cannot prepare peek for %s", name)
	}
	listener, err := net.Listen("unix", filepath.Join(dir, "peek.sock"))
	if err != nil {
		return failf(exitSystem, "cannot prepare peek for %s", name)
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
	if err := e.launcher.Launch(script); err != nil {
		return failf(exitUsage, "cannot open a terminal window to peek %s: %v", name, err)
	}
	status, err := e.wait(dir, time.Now().Add(e.timeout))
	if errors.Is(err, errEntryTimeout) {
		return failf(exitUsage, "timed out waiting for peek of %s", name)
	}
	if err != nil {
		return err
	}
	if status == "cancelled" {
		return failf(exitUsage, "peek cancelled for %s", name)
	}
	if status == "short" {
		return failf(exitUsage, "%s is too short to peek safely", name)
	}
	if status == "timeout" {
		return failf(exitUsage, "timed out waiting for peek of %s", name)
	}
	if status != "ok" {
		return failf(exitUsage, "peek for %s did not complete", name)
	}
	if err := <-delivered; err != nil {
		return failf(exitUsage, "peek for %s did not complete", name)
	}
	return nil
}

func peekScript(dir, name string, safe bool, timeout time.Duration) string {
	return fmt.Sprintf(`#!/bin/zsh
emulate -L zsh
umask 077
entry_dir=%s
show_fragment=%t
reset=
bold=
heading_colour=
accent=
meta=
ok_colour=
fail_colour=
if [[ -z ${NO_COLOR:-} && ${TERM:-dumb} != dumb ]]; then
  reset=$'\033[0m'
  bold=$'\033[1m'
  if [[ $TERM == *256color* ]]; then
    heading_colour=$'\033[1;38;5;223m'
    accent=$'\033[38;5;153m'
    meta=$'\033[38;5;250m'
    ok_colour=$'\033[38;5;193m'
    fail_colour=$'\033[38;5;174m'
  else
    heading_colour=$'\033[1;33m'
    accent=$'\033[34m'
    meta=$'\033[90m'
    ok_colour=$'\033[32m'
    fail_colour=$'\033[31m'
  fi
fi
clear_peek() {
  printf '\033[2J\033[3J\033[H'
}
cancel() {
  trap - INT TERM HUP
  kill $watchdog 2>/dev/null
  clear_peek
  print -r -- "${accent}✧${reset}  ${bold}Result${reset}"
  print -r -- "  ${fail_colour}✗${reset} Peek cancelled"
  print -r -- "  ${meta}You can close this window.${reset}"
  print -r -- cancelled > "$entry_dir/status"
  exit 0
}
timeout_peek() {
  trap - INT TERM HUP
  clear_peek
  print -r -- "${accent}✧${reset}  ${bold}Result${reset}"
  print -r -- "  ${fail_colour}✗${reset} Peek timed out"
  print -r -- "  ${meta}You can close this window.${reset}"
  print -r -- timeout > "$entry_dir/status"
  exit 0
}
trap cancel INT HUP
trap timeout_peek TERM
(
  sleep %.3f
  kill -TERM $$ 2>/dev/null
) &
watchdog=$!
zmodload zsh/net/socket
if ! zsocket "$entry_dir/peek.sock"; then
  print -r -- failed > "$entry_dir/status"
  exit 0
fi
IFS= read -r fragment <&$REPLY || cancel
print -r -- "${heading_colour}✦ ENVCTL${reset} ${meta}/ PEEK${reset}"
print -r -- "${bold}Identify a credential${reset}"
print
print -r -- "${accent}◇${reset}  ${bold}Credential${reset}"
print -r -- '  %s'
print
result=short
if [[ $show_fragment == true ]]; then
  print -r -- "${accent}◈${reset}  ${bold}Permitted fragment${reset}"
  print -r -- "  ${accent}$fragment${reset}"
  result=ok
else
  print -r -- "${accent}⚠${reset}  ${bold}Safety check${reset}"
  print -r -- "  ${fail_colour}✗${reset} Too short to peek safely; no fragment is shown."
fi
print
print -r -- "${accent}↻${reset}  ${bold}Finish${reset}"
print -r -- '  Press Enter to finish; Ctrl-C cancels.'
IFS= read -r _ || cancel
kill $watchdog 2>/dev/null
clear_peek
print -r -- "${accent}✧${reset}  ${bold}Result${reset}"
if [[ $result == ok ]]; then
  print -r -- "  ${ok_colour}✓${reset} Peek complete"
else
  print -r -- "  ${fail_colour}✗${reset} Peek refused — value too short"
fi
print -r -- "  ${meta}You can close this window.${reset}"
print -r -- "$result" > "$entry_dir/status"
`, shellQuote(dir), safe, timeout.Seconds(), name)
}

package entry

import (
	"fmt"
	"strings"
	"time"
)

// ShellQuote single-quotes one word for the generated zsh script.
func ShellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

// Script renders the prompt script run inside the fresh window. The
// prompt names the credential and identifies new versus overwrite (A2).
// The script, its argv and the status file are names-only; the entered
// value leaves the window only through the in-memory unix socket.
func Script(dir, name string, overwrite bool, timeout time.Duration, scope string) string {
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
scope=%s
if [[ -z $scope ]]; then
  scope=shell
  print -r -- "${accent}▤${reset}  ${bold}Delivery scope${reset}   ${meta}↑↓ Choose   Enter Next   Ctrl-C Cancel${reset}"
  scope_line() {
    local option=$1 row=$2 marker='  ' style=
    if [[ $option == $scope ]]; then
      style="${bold}${accent}"
      [[ $row == ' '* ]] || marker='> '
    fi
    # Count wrapped lines before adding colour sequences.
    (( menu_height += 1 + (3 + ${#row}) / width ))
    row=${row//envctl export/${heading_colour}envctl export${reset}${style}}
    row=${row//envctl run --only/${heading_colour}envctl run --only${reset}${style}}
    row=${row//envctl run./${heading_colour}envctl run${reset}${style}.}
    print -r -- "  ${style}${marker}${row}${reset}"
  }
  draw_scope() {
    menu_height=0
    scope_line shell   'Shell     Include in envctl export and envctl run.'
    scope_line shell   '          Automatic loading needs the shell startup hook.'
    scope_line command 'Command   Supply by name with envctl run --only.'
  }
  width=80
  if [[ -t 0 ]]; then
    size=$(/bin/stty size <&0 2>/dev/null)
    width=${size##* }
    (( width > 0 )) || width=80
  fi
  draw_scope
  if [[ -t 0 ]]; then
    while true; do
      IFS= read -rs -k 1 -u 0 key || fail_entry cancelled 'Entry cancelled'
      case $key in
        ($'\n'|$'\r') break ;;
        ($'\003'|$'\004') fail_entry cancelled 'Entry cancelled' ;;
        ($'\e')
          IFS= read -rs -k 1 -u 0 prefix || fail_entry cancelled 'Entry cancelled'
          [[ $prefix == '[' || $prefix == 'O' ]] || fail_entry cancelled 'Entry cancelled'
          IFS= read -rs -k 1 -u 0 arrow || fail_entry cancelled 'Entry cancelled'
          case $arrow in
            (A|B)
              if [[ $scope == shell ]]; then scope=command; else scope=shell; fi
              if [[ ${TERM:-dumb} != dumb ]]; then
                print -rn -- $'\033['"${menu_height}A"$'\r'
              fi
              draw_scope
              ;;
            (*) fail_entry cancelled 'Entry cancelled' ;;
          esac
          ;;
        (*) fail_entry cancelled 'Choose a scope before entering a value' ;;
      esac
    done
  fi
else
  print -r -- "${accent}▤${reset}  ${bold}Delivery scope${reset}"
  print -r -- "  ${(C)scope}"
fi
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
if ! zsocket "$entry_dir/value.sock" 2>/dev/null; then
  fail_entry failed 'Could not return the entry'
fi
print -rn -- "$first" >&$REPLY
print
print -r -- "${accent}✧${reset}  ${bold}Result${reset}"
print -r -- "$scope" > "$entry_dir/status"
print -r -- "  ${ok_colour}✓${reset} Entry complete — ${#first} characters"
print -r -- "  ${meta}You can close this window.${reset}"
`, ShellQuote(dir), max(1, (timeout+10*time.Millisecond-1)/(10*time.Millisecond)), heading, name, kind, ShellQuote(scope))
}

func PeekScript(dir, name string, safe bool, timeout time.Duration) string {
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
`, ShellQuote(dir), safe, timeout.Seconds(), name)
}

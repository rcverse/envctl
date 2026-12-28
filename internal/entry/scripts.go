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

// Both scripts start with zsh -f, so that nothing in the user's ~/.zshenv can stop the window or trace what
// is typed.

// pageRules are the fresh windows' own form of render.Page: emblems at column 0, names and marks at
// column 2, the text after a mark at column 4, and words that wrap at the window's width. Text here is
// ASCII, because the window's locale decides how zsh counts anything else.
const pageRules = `reset=
bold=
heading_colour=
accent=
meta=
ok_colour=
warn_colour=
fail_colour=
# choose_colours [light|unknown]: the background is dark unless it is given.
choose_colours() {
  reset=$'\033[0m'
  bold=$'\033[1m'
  if [[ $TERM == *256color* && ${1:-} == light ]]; then
    heading_colour=$'\033[1;38;5;94m'
    accent=$'\033[38;5;25m'
    meta=$'\033[38;5;241m'
    ok_colour=$'\033[38;5;28m'
    warn_colour=$'\033[38;5;130m'
    fail_colour=$'\033[38;5;124m'
  elif [[ $TERM == *256color* && ${1:-} != unknown ]]; then
    heading_colour=$'\033[1;38;5;223m'
    accent=$'\033[38;5;153m'
    meta=$'\033[38;5;250m'
    ok_colour=$'\033[38;5;193m'
    warn_colour=$'\033[38;5;179m'
    fail_colour=$'\033[38;5;174m'
  else
    # Details keep the terminal's own text colour: themes set the basic grey close to the background.
    heading_colour=$'\033[1;33m'
    accent=$'\033[34m'
    meta=
    ok_colour=$'\033[32m'
    warn_colour=$'\033[33m'
    fail_colour=$'\033[31m'
  fi
}
[[ -n ${NO_COLOR:-} || ${TERM:-dumb} == dumb || ${here:-} == none ]] || choose_colours ${here:-}
marked= # the terminal has said that a paste began, and not yet that it ended
heard_last=
# take [SECONDS] reads one key from the terminal. Every key comes through here, so that a paste is never forgotten in
# its middle.
take() {
  IFS= read -rs ${1:+-t$1} -k 1 -u 0 key || return 1
  heard_last=${heard_last[-5,-1]}$key
  case $heard_last in
    ($'\e[200~') marked=1 ;;
    ($'\e[201~') marked= ;;
  esac
}
# ask_background asks a terminal with 256 colours for its background and chooses the colours again. The caller
# has turned echo off. The terminal's answer ends with what kind of terminal it is. What else was heard is in
# typed_early.
typed_early=
ask_background() {
  local heard= key background= part
  local -x LC_ALL=C
  local -F began light=0
  typeset -F SECONDS
  if [[ -n ${here:-} ]]; then
    # envctl has asked. What was typed since then came before the first question, as it does while a window asks.
    while take 0.01; do typed_early+=$key; done
    typed_early=${typed_early//$'\032'/}
    return 0
  fi
  [[ -n $heading_colour && $TERM == *256color* && -t 0 && -t 1 ]] || return 0
  print -rn -- $'\033]11;?\033\\\033[c'
  began=$SECONDS
  while (( SECONDS - began < 1 )) && take 1; do
    heard+=$key
    [[ ! $heard =~ $'\033\\[\\?[0-9;]*c$' ]] || break
  done
  if [[ $heard =~ $'\033\\]11;rgb:([0-9a-fA-F]{1,4})/([0-9a-fA-F]{1,4})/([0-9a-fA-F]{1,4})(\a|\033\\\\)' ]]; then
    for key part in "$match[1]" 0.2126 "$match[2]" 0.7152 "$match[3]" 0.0722; do
      (( light += part * (16#$key / (16.0 ** ${#key} - 1)) ** 2.2 ))
    done
    background=dark
    (( light <= 0.18 )) || background=light
  fi
  typed_early=${(S)${(S)heard/$'\033]'*($'\a'|$'\033\\')/}/$'\033[?'*c/}
  choose_colours ${background:-unknown}
}
window=80
if [[ -t 0 ]]; then
  window=$(/bin/stty size <&0 2>/dev/null)
  window=${window##* }
  (( window > 0 )) || window=80
fi
columns=$window
(( columns >= 40 )) || columns=100000
menu_height=0
# say LEAD COLUMN STYLE TEXT: the lead stands before the text, which goes on at COLUMN. An underscore
# between two backslashes is a space that must not break.
say() {
  local lead=$1 style=$3 line= word
  local -i at=$2
  for word in ${(s: :)4} ''; do
    if [[ -n $word && ( -z $line || $(( at + ${#line} + 1 + ${#${word//\\_\\/ }} )) -le columns ) ]]; then
      line=${line:+$line }${word//\\_\\/ }
      continue
    fi
    print -r -- "${lead}${style}${line}${style:+$reset}"
    (( menu_height += 1 + (at + ${#line} - 1) / window ))
    lead=${(l:at:)}
    line=${word//\\_\\/ }
  done
}
# heading EMBLEM TEXT [KEY...]: the keys go beside the text, or below it when they do not fit.
heading() {
  local head="${accent}$1${reset} ${bold}$2${reset}" keys row= key
  local -i used=$(( 2 + ${#2} + 3 ))
  shift 2
  keys="${(j:   :)@}"
  if (( $# && used + ${#${keys//↑↓/xx}} <= columns )); then
    print -r -- "$head   ${meta}$keys${reset}"
    return
  fi
  print -r -- "$head"
  for key; do
    if [[ -n $row ]] && (( 2 + ${#${row//↑↓/xx}} + 3 + ${#${key//↑↓/xx}} > columns )); then
      print -r -- "  ${meta}$row${reset}"
      row=
    fi
    row=${row:+$row   }$key
  done
  [[ -z $row ]] || print -r -- "  ${meta}$row${reset}"
}
titled=
title_page() {
  titled=1
  [[ -z ${here:-} ]] || return 0
  print -r -- "${heading_colour}✦ ENVCTL${reset} ${meta}/ $page_name${reset}"
  say '  ' 2 "$bold" "$page_title"
}
# closing MARK COLOUR TEXT: the last line of a page.
closing() {
  [[ -z ${here:-} ]] || return 0
  [[ -n $titled ]] || title_page
  say "  $2$1${reset} " 4 '' "$3"
  say '    ' 4 "$meta" 'You can close this window.'
}
`

// OwnTerminalScript is Script for the terminal that the user started envctl in. envctl writes the title before it and
// the outcome after it, whose words come back in the status file. Background is dark, light, unknown, or none for no
// colours.
func OwnTerminalScript(dir, name string, overwrite bool, timeout time.Duration, scope, background string) string {
	return strings.Replace(Script(dir, name, overwrite, timeout, scope), "\nhere=\n", "\nhere="+ShellQuote(background)+"\n", 1)
}

// Script renders the prompt script run inside the fresh window. The
// prompt names the credential and identifies new versus overwrite (A2).
// The script, its argv and the status file are names-only; the entered
// value leaves the window only through the in-memory unix socket.
func Script(dir, name string, overwrite bool, timeout time.Duration, scope string) string {
	title, kind, colour := "Save a key", "new", "meta"
	if overwrite {
		title, kind, colour = "Replace a key's value", "replaces the saved value", "warn_colour"
	}
	return "#!/bin/zsh -f\nemulate -L zsh\nunsetopt BG_NICE\numask 077\n" +
		"entry_dir=" + ShellQuote(dir) + "\n" +
		"key_name=" + ShellQuote(name) + "\n" +
		"key_kind=" + ShellQuote(kind) + "\n" +
		"here=\n" +
		"page_name=ENTRY\npage_title=" + ShellQuote(title) + "\n" +
		"scope=" + ShellQuote(scope) + "\n" +
		fmt.Sprintf("limit=%d\n", max(1, (timeout+10*time.Millisecond-1)/(10*time.Millisecond))) +
		"kind_role=" + colour + "\n" + pageRules + entryBody
}

const entryBody = `typing=
pasting= # between the marks that the terminal puts round a paste
# pauses says that a key is Ctrl-Z alone. In the user's own terminal it does nothing, because the shell would show what
# is typed. In the middle of a paste it is a part of the value, and refused there.
pauses() { [[ -n $here && $key == $'\032' && -z $pasting ]] && ! zselect -t 0 -r 0; }
# next_key [SECONDS] takes a key that came before the window was ready, and then what the terminal sends.
next_key() {
  if [[ -n $typed_early ]]; then
    key=${typed_early[1]}
    typed_early=${typed_early[2,-1]}
    return 0
  fi
  take $1
}
# escape_sequence reads what follows an Escape: an arrow, the mark that a terminal puts round a paste, or an
# answer from the terminal. After Escape alone it is empty.
escape_sequence() {
  local key
  sequence=
  next_key 0.1 || return 0
  sequence=$key
  if [[ $key == ']' ]]; then
    # A slow terminal's answer about its background. One that stops in its middle counts as Escape alone,
    # because its rest could become part of a key.
    while next_key 0.1; do
      [[ $key != $'\a' ]] || return 0
      if [[ $key == $'\e' ]]; then
        next_key 0.1 || break
        return 0
      fi
    done
    sequence=
    return 0
  fi
  [[ $key == '[' || $key == O ]] || return 0
  while next_key 0.1; do
    sequence+=$key
    (( #key < 64 || #key > 126 )) || return 0
  done
}
# skip_rest drops what else arrives at once, and a marked paste to its end. A pause of 2 seconds ends the wait, here as in
# envctl, for a terminal that never sends the closing mark.
skip_rest() {
  local key
  typed_early=
  [[ ! -t 0 ]] || while take ${${marked:+2}:-0.05}; do :; done
}
# read_masked shows one dot for each character. A long value goes on under its own first dot. The line
# break that a paste often ends with does not end the entry, and no value has one inside it.
read_masked() {
  entered=
  typing=1
  pasting=
  local key broken=
  local -i byte row=$(( columns - 13 ))
  local -x LC_ALL=C
  while next_key; do
    ! pauses || continue
    case $key in
      ($'\n'|$'\r')
        if [[ -n $pasting ]]; then
          [[ -z $entered ]] || broken=1
          continue
        fi
        typing=
        print
        return 0
        ;;
      ($'\e')
        escape_sequence
        case $sequence in
          ('[200~') pasting=1 broken=; continue ;;
          ('[201~') pasting= broken=; continue ;;
          (']'|'[?'*c) continue ;;
        esac
        ;|
      ($'\003'|$'\004')
        cancel_entry
        ;;
      ($'\177'|$'\b')
        if [[ -n $entered ]]; then
          entered=${entered[1,-2]}
          print -rn -- $'\b \b'
          if [[ -n $entered && ${TERM:-dumb} != dumb ]] && (( ${#entered} % row == 0 )); then
            print -rn -- $'\033[A\033['"${columns}G"
          fi
        fi
        ;;
      (*)
        if [[ -n $broken ]]; then
          fail_entry invalid 'The paste had more than one line, and a key has only one. Nothing was saved. Copy only the key, then try again.'
        fi
        printf -v byte '%d' "'$key"
        if (( byte < 32 || byte > 126 )); then
          fail_entry invalid 'The key has a character that envctl cannot save, such as a tab or an accented letter. Nothing was saved. Copy only the key, then try again.'
        fi
        if [[ -n $entered && ${TERM:-dumb} != dumb ]] && (( ${#entered} % row == 0 )); then
          print
          print -rn -- '            '
        fi
        entered+=$key
        print -rn -- "${accent}•${reset}"
        ;;
    esac
  done
  return 1
}
# tell writes the status file: the status and, for the user's own terminal, the outcome's words and whether a paste is
# still open. A shell reads that terminal next, so envctl drops the rest.
tell() {
  local -a lines=("$1")
  if [[ -n $here ]]; then
    [[ $heard_last != *$'\e['(|2|20|200) ]] || marked=1 # the mark that begins a paste can come in two parts
    lines+=("$2" "${marked:+pasting}")
  fi
  { print -rl -- "${lines[@]}" > "$entry_dir/status"; } 2>/dev/null
}
end_entry() {
  trap '' INT TERM HUP USR1
  [[ -z $typing ]] || print
  closing "$2" "$3" "$4"
  tell "$1" "$4"
  exit 0
}
fail_entry() { end_entry "$1" '✗' "$fail_colour" "$2"; }
cancel_entry() { end_entry cancelled '•' "$meta" 'Cancelled. Nothing was saved.'; }
trap cancel_entry INT TERM HUP
trap 'fail_entry timeout "Time ran out. Nothing was saved."' USR1
entry_tty=
marks_pastes=
watchdog=
cleanup_entry() {
  if [[ -n $watchdog ]]; then
    kill -TERM "$watchdog" 2>/dev/null
    wait "$watchdog" 2>/dev/null
  fi
  if [[ -n $entry_tty ]]; then
    # envctl drops the rest, ends the marks and sets the terminal, which can be the shell's by now.
    [[ -z $here ]] || return 0
    [[ -z $marks_pastes ]] || print -rn -- $'\033[?2004l'
    # The rest of a paste must not stay behind for whatever reads this terminal next.
    while IFS= read -rs -t 0.05 -k 1 -u 0 _; do :; done 2>/dev/null
    /bin/stty "$entry_tty" <&0 2>/dev/null
  fi
}
trap cleanup_entry EXIT
zmodload zsh/zselect 2>/dev/null || fail_entry failed 'This window could not start its five-minute timer, so nothing was saved. Try again.'
(
  zselect -t $limit
  kill -USR1 $$ 2>/dev/null
) </dev/null >/dev/null 2>&1 &
watchdog=$!
if [[ -t 0 ]]; then
  entry_tty=$(/bin/stty -g <&0) || fail_entry failed 'This window could not hide what you type, so nothing was saved. Try again.'
  /bin/stty raw -echo opost <&0 || fail_entry failed 'This window could not hide what you type, so nothing was saved. Try again.'
fi
early=
ask_background
[[ $typed_early != *[$'\003\004']* ]] || cancel_entry
if [[ -n $typed_early && -z $scope ]]; then
  # The menu takes no key, and says so. The value prompt takes one that came early as if it came now.
  skip_rest
  early=1
fi
kind_colour=${(P)kind_role}
title_page
print
heading '◇' 'Key'
if (( 2 + ${#key_name} + 3 + ${#key_kind} <= columns )); then
  print -r -- "  ${key_name}   ${kind_colour}${key_kind}${reset}"
else
  print -r -- "  ${key_name}"
  say '    ' 4 "$kind_colour" "$key_kind"
fi
print
who_shell='Every program and agent in a new terminal gets it, and so does every program started with envctl\_\run alone.'
who_shell_more="New terminals need envctl's loading line in ~/.zshrc. Once the key is saved, envctl\_\doctor shows it."
who_command='envctl gives it only to a program started with envctl\_\run\_\--only\_\NAME. If you are not sure, choose\_\this.'
if [[ -t 0 && -t 1 && ${TERM:-dumb} != dumb ]]; then
  marks_pastes=1
  print -rn -- $'\033[?2004h'
fi
if [[ -z $scope ]]; then
  scope=command
  heading '▤' 'Who gets it' '↑↓ Choose' 'Enter Next' 'Ctrl-C Cancel'
  scope_row() {
    local marker='  ' style= option=$1 label=$2 text=$3
    if [[ $option == $scope ]]; then
      style="${bold}${accent}"
      [[ $label == ' '* ]] || marker='> '
    fi
    say "  ${style}${marker}${label}${style:+$reset}" 16 "$style" "$text"
  }
  draw_scope() {
    menu_height=0
    scope_row shell   '◆ Shell     ' "$who_shell"
    scope_row shell   '            ' "$who_shell_more"
    scope_row command '◇ Command   ' "$who_command"
    if [[ -n $early ]]; then
      say "  ${warn_colour}⚠${reset} " 4 '' 'First choose with the arrow keys and Enter. Then paste your key.'
    fi
  }
  redraw_scope() {
    if [[ ${TERM:-dumb} != dumb ]]; then
      print -rn -- $'\033['"${menu_height}A"$'\r\033[J'
    fi
    draw_scope
  }
  draw_scope
  if [[ -t 0 ]]; then
    while true; do
      take || cancel_entry
      ! pauses || continue
      case $key in
        ($'\n'|$'\r')
          # More at once means a paste that begins with a line break.
          take 0.05 || break
          skip_rest
          early=1
          redraw_scope
          ;;
        ($'\003'|$'\004') cancel_entry ;;
        ($'\e')
          escape_sequence
          case $sequence in
            # The arrows stop at the ends, so that "down, then Enter" is always Command.
            ('[A'|OA) scope=shell; redraw_scope ;;
            ('[B'|OB) scope=command; redraw_scope ;;
            ('[200~') skip_rest; early=1; redraw_scope ;;
            ('['*|O*|']') ;;
            (*) cancel_entry ;;
          esac
          ;;
        (*) skip_rest; early=1; redraw_scope ;;
      esac
    done
    if [[ -n $early ]]; then
      early=
      redraw_scope
    fi
  fi
else
  heading '▤' 'Who gets it'
  if [[ $scope == shell ]]; then
    say '  ◆ Shell   ' 12 '' "$who_shell"
    say '            ' 12 '' "$who_shell_more"
  else
    say '  ◇ Command   ' 14 '' "$who_command"
  fi
fi
# keep_value asks once more before anything is saved, and fails when the user wants to start again. What
# arrives all at once is a paste, not an answer.
keep_value() {
  local key
  while true; do
    take || cancel_entry
    ! pauses || continue
    case $key in
      ($'\n'|$'\r') return 0 ;;
      ($'\003'|$'\004') cancel_entry ;;
      ($'\e')
        escape_sequence
        case $sequence in
          ('[200~') skip_rest ;;
          ('['*|O*|']') ;;
          (*) cancel_entry ;;
        esac
        ;;
      (r|R)
        [[ -t 0 ]] || return 1
        take 0.05 || return 1
        skip_rest
        ;;
      (*) skip_rest ;;
    esac
  done
}
while true; do
  print
  heading '✎' 'Paste or type it' 'One dot per character' 'Backspace Erase' 'Ctrl-C Cancel'
  print -rn -- '  Value     '
  read_masked || cancel_entry
  counted="${#entered} characters"
  [[ $counted != '1 characters' ]] || counted='1 character'
  [[ -n $entered ]] || break
  skip_rest
  say "  ${accent}?${reset} " 4 '' "$counted. Save this key?"
  say '    ' 4 "$meta" 'Enter saves. R starts again. Ctrl-C cancels.'
  ! keep_value || break
done
zmodload zsh/net/socket 2>/dev/null
if ! zsocket "$entry_dir/value.sock" 2>/dev/null; then
  fail_entry failed 'This window could not reach envctl, so nothing was saved. Try again.'
fi
print -rn -- "$entered" >&$REPLY
tell "$scope"
if [[ -z $entered ]]; then
  closing '✗' "$fail_colour" 'You typed nothing, so nothing was saved.'
  exit 0
fi
closing '✓' "$ok_colour" "Got it: $counted."
`

func PeekScript(dir, name string, safe bool, timeout time.Duration) string {
	return "#!/bin/zsh -f\nemulate -L zsh\numask 077\n" +
		"entry_dir=" + ShellQuote(dir) + "\n" +
		"key_name=" + ShellQuote(name) + "\n" +
		"page_name=PEEK\npage_title='Check a saved key'\n" +
		fmt.Sprintf("show_fragment=%t\nlimit=%.3f\n", safe, timeout.Seconds()) +
		pageRules + peekBody
}

const peekBody = `peek_tty=
show_typing() {
  [[ -z $peek_tty ]] || /bin/stty "$peek_tty" <&0 2>/dev/null
  peek_tty=
}
clear_peek() {
  printf '\033[2J\033[3J\033[H'
}
# end_peek clears the window, which ends its page, so the closing line gets a page of its own.
end_peek() {
  trap '' INT TERM HUP QUIT # nothing may end the script before the window is clear
  show_typing
  kill $watchdog 2>/dev/null
  clear_peek
  titled=
  closing "$2" "$3" "$4"
  { print -r -- "$1" > "$entry_dir/status"; } 2>/dev/null
  exit 0
}
cancel() { end_peek cancelled '•' "$meta" 'Cancelled. The key is no longer shown.'; }
timeout_peek() { end_peek timeout '✗' "$fail_colour" 'Time ran out. The key is no longer shown.'; }
trap cancel INT HUP QUIT
trap timeout_peek TERM
(
  sleep $limit
  kill -TERM $$ 2>/dev/null
) </dev/null >/dev/null 2>&1 &
watchdog=$!
if [[ -t 0 ]] && peek_tty=$(/bin/stty -g <&0) && /bin/stty -echo -icanon min 1 time 0 <&0; then
  ask_background
  # A slow answer may still come, so what arrives stays hidden until the window is clear.
  show_typing
  peek_tty=$(/bin/stty -g <&0) && /bin/stty -echo <&0
fi
zmodload zsh/net/socket 2>/dev/null
if ! zsocket "$entry_dir/peek.sock" 2>/dev/null; then
  end_peek failed '✗' "$fail_colour" 'This window could not reach envctl, so nothing was shown. Try again.'
fi
IFS= read -r fragment <&$REPLY || cancel
title_page
print
heading '◇' 'Key'
print -r -- "  $key_name"
if [[ $show_fragment == true ]]; then
  print
  heading '◈' 'Its first and last four characters'
  print -r -- "  ${accent}$fragment${reset}"
else
  say "  ${fail_colour}✗${reset} " 4 '' "$key_name has fewer than 12 characters, so envctl shows none of it."
fi
say "  ${meta}•${reset} " 4 '' 'Press Enter to finish. Ctrl-C cancels.'
IFS= read -r _ || cancel
if [[ $show_fragment == true ]]; then
  end_peek ok '✓' "$ok_colour" 'Done. The key is no longer shown.'
fi
end_peek short '✗' "$fail_colour" "$key_name has fewer than 12 characters, so envctl showed none of it."
`

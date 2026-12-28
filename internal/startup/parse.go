package startup

import (
	"regexp"
	"strings"
)

const (
	namePattern = `[A-Za-z_][A-Za-z0-9_]*`
	execCommand = `exec(?:[ \t]+(?:[0-9]*|\{\w+\})[<>][<>&|]*[ \t]*[^\s;&|)}]+)*[ \t]+[^\s;&|<>(){}0-9]`
	// zsh's other names for exit. They are also plain words, so only the start of a command counts.
	logout      = `(?:^|[;&|({)]|[ \t;](?:then|do|else)[ \t])[ \t]*(?:logout|bye)(?:[ \t;)}]|$)`
	envctlFound = `(?:(?:command -v|whence(?: -\w+)?|type|which|hash)[ \t]+envctl(?:[ \t]*(?:[0-9]?>|&>|>&)[ \t]*(?:/dev/null|&[0-9]))*|\(\( ?\$\+commands\[envctl\] ?\)\)|\[\[? -x [^\s;&|]*envctl \]\]?)`
)

var (
	plainExport = regexp.MustCompile(`^([ \t]*)export[ \t]+(` + namePattern + `)=(.*)$`)
	assigned    = regexp.MustCompile(`(?:^|[\s;&|({"'` + "`" + `])((?:export|typeset|declare|local|readonly)[ \t]+(?:-\w+[ \t]+)*)?(` + namePattern + `)\+?=`)
	commented   = regexp.MustCompile(`^[ \t]*#[# \t]*(export[ \t]+)?(` + namePattern + `)=(.*)$`)
	constant    = regexp.MustCompile(`^[A-Z][A-Z0-9_]*$`)
	word        = regexp.MustCompile(namePattern)
	readBefore  = regexp.MustCompile(`\$(?:[#+]|\{(?:\([^)]*\))?[#+^=~]*)?$`)
	writesAfter = regexp.MustCompile(`^:{0,2}=`)

	// A line after one of these belongs to the same command. zsh accepts a file that ends here.
	continues = regexp.MustCompile(`(?:&&|\|\|?&?|\(\))[ \t]*$|\\$|(?:^|[;&|({ \t])function[ \t][^;{(]*$`)
	// exec with only redirections keeps the shell; exec with a command replaces it.
	leavesAll = regexp.MustCompile(`(?:^|[;&|({ \t])(?:exit(?:[ \t;)}]|$)|` + execCommand + `)|` + logout)
	leaves    = regexp.MustCompile(`(?:^|[;&|({ \t])(?:(?:return|exit)(?:[ \t;)}]|$)|` + execCommand + `)|` + logout)
	// A named function's header. zsh runs an unnamed one, () { } or function { }, at once.
	function = regexp.MustCompile(`^[ \t]*(?:function[ \t]+([^\s{(;]+)|([^\s=;&|()]+)[ \t]*\([ \t]*\))`)
	// Usual first lines that stop only shells without a prompt, which do not read ~/.zshrc.
	forScripts = regexp.MustCompile(`^[ \t]*(?:\[\[ -o interactive \]\] \|\| |\[\[ ! -o interactive \]\] && |\[\[ \$- == \*i\* \]\] \|\| |\[\[ \$- != \*i\* \]\] && |\[\[? -z "?\$PS1"? \]\]? && |case \$- in \*i\*\) ?;; \*\) )(?:return|exit)`)

	// The loading line, alone or behind a check that envctl exists.
	hookLine = regexp.MustCompile(`^[ \t]*(?:` + envctlFound + `[ \t]*&&[ \t]*)?eval "\$\(envctl export\)"[ \t]*(?:#.*)?$`)
	noteLine = regexp.MustCompile(`^([ \t]*)# envctl moved (` + namePattern + `) to your Keychain\. To undo: envctl migrate --undo(?:  (#.*?))?\r?$`)
)

// Hook is the line that loads Shell keys in each new interactive zsh.
const Hook = `eval "$(envctl export)"`

// setsZdotdir reports a line that points zsh at another folder. The name inside a longer text does not.
func setsZdotdir(line string) bool {
	if isComment(line) {
		return false
	}
	text, bare := code(line)
	_, changes := uses(bare, "ZDOTDIR")
	return changes || quotedZdotdir.MatchString(text)
}

var quotedZdotdir = regexp.MustCompile(`["']ZDOTDIR["']\+?=|\$\{(?:\([^)]*\))?ZDOTDIR:{0,2}=`)

func note(indent, name, comment string) string {
	line := indent + "# envctl moved " + name + " to your Keychain. To undo: envctl migrate --undo"
	if comment != "" {
		line += "  " + comment
	}
	return line
}

// literal decodes the value of an assignment whose meaning is the same under every zsh option, and
// returns what follows it. It refuses anything zsh might expand, substitute or join differently.
func literal(raw string) (value, rest string, ok bool) {
	var b strings.Builder
	i, afterSingle := 0, false
	for i < len(raw) {
		c := raw[i]
		switch {
		case c == ' ' || c == '\t':
			return b.String(), raw[i:], true
		case c == '\'':
			// RC_QUOTES turns two touching quotes into one quote character.
			end := strings.IndexByte(raw[i+1:], '\'')
			if afterSingle || end < 0 {
				return "", "", false
			}
			b.WriteString(raw[i+1 : i+1+end])
			i += end + 2
			afterSingle = true
			continue
		case c == '"':
			i++
			for {
				if i >= len(raw) || raw[i] == '$' || raw[i] == '`' {
					return "", "", false
				}
				if raw[i] == '"' {
					i++
					break
				}
				if raw[i] == '\\' {
					if i+1 >= len(raw) {
						return "", "", false
					}
					if strings.IndexByte("\\\"$`", raw[i+1]) >= 0 {
						i++
					}
				}
				b.WriteByte(raw[i])
				i++
			}
		case c == '\\':
			if i+1 >= len(raw) || raw[i+1] < ' ' || raw[i+1] > '~' {
				return "", "", false
			}
			b.WriteByte(raw[i+1])
			i += 2
		case c == '=' && (i == 0 || raw[i-1] == ':' || raw[i-1] == '=' || !plainByte(raw[i-1])):
			return "", "", false // zsh may read =name as a command's path, even after empty quotes
		case plainByte(c):
			b.WriteByte(c)
			i++
		default:
			return "", "", false
		}
		afterSingle = false
	}
	return b.String(), "", true
}

func plainByte(c byte) bool {
	return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || strings.IndexByte("_-./:@%+,=", c) >= 0
}

type assignment struct {
	indent, name, value, comment string
}

// movable reads one line as a plain `export NAME=value`, with at most a comment after it.
func movable(line string) (assignment, bool) {
	m := plainExport.FindStringSubmatch(line)
	if m == nil {
		return assignment{}, false
	}
	value, rest, ok := literal(m[3])
	rest = strings.TrimLeft(rest, " \t")
	if !ok || rest != "" && rest[0] != '#' {
		return assignment{}, false
	}
	return assignment{indent: m[1], name: m[2], value: value, comment: rest}, true
}

func isComment(line string) bool {
	return strings.HasPrefix(strings.TrimLeft(line, " \t"), "#")
}

// code returns the line without its trailing comment, and a copy of that in which every quoted
// character is a NUL. What is inside quotes may be part of a value and must not be shown.
func code(line string) (text, bare string) {
	masked := []byte(line)
	var quote byte
	escapes := false // inside $'...', where a backslash escapes
	for i := 0; i < len(line); i++ {
		c := line[i]
		switch {
		case quote != 0:
			masked[i] = 0
			if c == '\\' && (quote == '"' || escapes) && i+1 < len(line) {
				i++
				masked[i] = 0
			} else if c == quote {
				quote = 0
			}
		case c == '\\' && i+1 < len(line):
			masked[i], masked[i+1] = 0, 0
			i++
		case c == '\'' || c == '"':
			quote, escapes = c, c == '\'' && i > 0 && line[i-1] == '$'
			masked[i] = 0
		case c == '#' && (i == 0 || line[i-1] == ' ' || line[i-1] == '\t'):
			return line[:i], string(masked[:i])
		}
	}
	return line, string(masked)
}

// uses reports how a line uses a name. Anything that is not clearly a read may be a change: a quoted
// name, a default in ${NAME:=x}, read, unset, or a way envctl does not know.
func uses(line, name string) (reads, mayChange bool) {
	if !strings.Contains(line, name) || isComment(line) {
		return false, false
	}
	text, _ := code(line)
	for _, at := range word.FindAllStringIndex(text, -1) {
		if text[at[0]:at[1]] != name {
			continue
		}
		if readBefore.MatchString(text[:at[0]]) && !writesAfter.MatchString(text[at[1]:]) {
			reads = true
		} else {
			mayChange = true
		}
	}
	return reads, mayChange
}

// shellSetting names variables that steer the shell or envctl itself. Loading them from envctl, at the
// end of ~/.zshrc, would be too late or circular.
func shellSetting(name string) bool {
	switch name {
	case "PATH", "FPATH", "CDPATH", "MANPATH", "HOME", "SHELL", "USER", "LOGNAME", "TERM", "ZDOTDIR", "ZSH", "TMPDIR", "PWD", "IFS", "HISTFILE":
		return true
	}
	return strings.HasPrefix(name, "ENVCTL_")
}

var (
	keyPrefix = regexp.MustCompile(`^(?:sk-|sk_live_|sk_test_|rk_live_|rk_test_|gh[pousr]_|github_pat_|glpat-|xox[abprs]-|AKIA|ASIA|AIza|npm_|hf_|eyJ|pypi-|dop_v1_)`)
	urlSecret = regexp.MustCompile(`^[a-z][a-z0-9+.-]*://[^/@\s:]*:[^/@\s]+@`)
)

// LikelyKey judges a variable by its value where that is plain, and else by the parts of its name.
func LikelyKey(name, value string) bool {
	if shellSetting(name) {
		return false
	}
	if keyPrefix.MatchString(value) || urlSecret.MatchString(value) {
		return true
	}
	if strings.HasPrefix(value, "/") || strings.HasPrefix(value, "~") || strings.HasPrefix(value, "$HOME") {
		return false
	}
	parts := strings.Split(strings.ToUpper(name), "_")
	switch parts[len(parts)-1] {
	case "PATH", "FILE", "DIR", "TIMEOUT", "URL", "NAME", "TYPE", "COUNT", "LENGTH", "ENABLED":
		return false
	}
	for _, part := range parts {
		switch part {
		case "KEYS", "TOKENS", "SECRETS", "PAT", "PASS", "PWD", "PASSWD", "PASSPHRASE", "CREDENTIAL", "CREDENTIALS":
			return true
		}
		for _, suffix := range []string{"KEY", "TOKEN", "SECRET", "PASSWORD"} {
			if strings.HasSuffix(part, suffix) {
				return true
			}
		}
	}
	return false
}

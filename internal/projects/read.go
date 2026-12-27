// Package projects finds the keys written in the .env files of a folder. It reads those files and never writes, and it
// runs nothing.
package projects

import (
	"cmp"
	"regexp"
	"slices"
	"strings"

	"github.com/rcverse/envctl/internal/startup"
	"github.com/rcverse/envctl/internal/store"
)

const (
	whyReaders = "Programs read this line in different ways, so envctl can't be sure of the value."
	whyQuote   = "A quote or bracket opens here and does not close cleanly, so envctl offers nothing from the rest of this file."
	whyLines   = "It has more than one line. envctl keeps only one-line values."
	whyValue   = "envctl can't store this value."
	whyName    = "What stands before the = looks like a key itself."
	whyLong    = "Its name is too long."
	whyLetters = "Its name has a character that envctl can't use."
)

// longestName keeps a name fit for a screen and for the arguments of the Keychain tool.
const longestName = 255

// entry is one line that sets a name. It has a value or a reason, and never both.
type entry struct {
	line   int    // from 1
	name   string // empty when it is not surely a name
	value  string
	reason string // why the value of a likely key is not used
	likely bool
	old    bool // a later line of the file sets the name again, and the last one counts
}

var (
	// Some programs take any text before the = for a name, so an odd one still says where its value ends.
	assignment = regexp.MustCompile(`^[ \t]*(?:export[ \t]+)?([^=#]*?)([ \t]*=|:[ \t])[ \t]*(.*)$`)
	oddName    = regexp.MustCompile(`^[\w.-]+$`)
	afterQuote = regexp.MustCompile(`^[ \t]*(?:$|[ \t]#)`)
)

// read gives the lines of one file that set a value, and those that seem to hold a key and cannot be used. Readers of
// .env files differ, so a value counts only where they agree; read_test.go names the ones that were compared. What some
// of them take for part of a longer value is never read as a line of its own, because its name would be part of a key.
func read(text string) []entry {
	var entries []entry
	last := map[string]int{}
	lines := strings.Split(strings.TrimPrefix(text, "\ufeff"), "\n")
	for i := 0; i < len(lines); i++ {
		line := strings.TrimSuffix(lines[i], "\r")
		if strings.HasPrefix(strings.TrimLeft(line, " \t"), "#") {
			continue
		}
		e := entry{line: i + 1}
		m := assignment.FindStringSubmatch(line)
		if m == nil {
			m = []string{"", "", "", ""}
		}
		name, raw := m[1], m[3]
		if before, set := last[name]; set {
			entries[before].old = true
			delete(last, name)
		}
		value, reason, more := "", "", 0
		if raw != "" && raw[0] != '#' {
			value, reason, more = valueOf(raw, lines[i+1:])
		}
		if (value == "" || m[2] != "" && m[2][0] == ':') && more == 0 {
			more = goesOn(line, lines[i+1:])
		}
		rest := lines[min(len(lines), i+1):]
		if i += max(0, more); more < 0 {
			i = len(lines)
			if strings.TrimSpace(strings.Join(rest, "")) == "" { // nothing follows that could be missed
				reason = whyReaders
			} else {
				reason = whyQuote
			}
		}
		if (strings.Trim(raw, "=") == "" || raw[0] == '#') && reason != whyQuote { // = alone ends a line of base64
			continue
		}
		seems := likely(name, cmp.Or(value, strings.Trim(raw, "\"'` \t")))
		switch {
		case reason == whyQuote:
			if !seems || !fitName(name) {
				name = ""
			}
			seems = true
		case len(name) > longestName:
			name, reason, seems = "", whyLong, true
		case !oddName.MatchString(name):
			continue
		case store.ValidateName(name) != nil:
			name, reason = "", whyLetters
		case !fitName(name):
			name, reason, seems = "", whyName, true
		case reason != "":
		case m[2][0] == ':':
			reason = whyReaders
		case store.ValidateValue(value) != nil || !store.Fits(store.DefaultService, name, value):
			reason = whyValue
		}
		if e.name, e.reason, e.likely = name, reason, seems; reason == "" {
			e.value = value
		} else if !seems {
			continue
		}
		if name != "" {
			last[name] = len(entries)
		}
		entries = append(entries, e)
	}
	return entries
}

// valueOf reads what follows the equals sign. more counts the lines after it that belong to the same value, and is
// below 0 when nobody can say where the value ends.
func valueOf(raw string, next []string) (value, reason string, more int) {
	quote := raw[0]
	if quote != '"' && quote != '\'' && quote != '`' {
		value, note, _ := strings.Cut(raw, " #")
		value = strings.TrimRight(value, " \t")
		if strings.Contains(note, " #") || strings.ContainsAny(value, " \t\"'`\\$#;<>") || value[0] == '~' || value[0] == '(' || strings.Contains(value, ":~") || leavesOpen(value) != 0 {
			return "", whyReaders, 0
		}
		return value, "", 0
	}
	value, after, closed := strings.Cut(raw[1:], string(quote))
	if closed {
		if quote == '`' || !afterQuote.MatchString(after) || strings.ContainsAny(value, `\$`) || quote == '"' && strings.Contains(value, "`") {
			return "", whyReaders, 0
		}
		return value, "", 0
	}
	for i, line := range next {
		if before, after, closed := strings.Cut(strings.TrimSuffix(line, "\r"), string(quote)); closed {
			if afterQuote.MatchString(after) && !strings.HasSuffix(before, `\`) {
				return "", whyLines, i + 1
			}
			break
		}
	}
	return "", whyQuote, -1
}

// goesOn counts the lines that a shell joins to this one, because of a backslash at its end. It is below 0 when a quote or
// a bracket is still open after them.
func goesOn(line string, next []string) (more int) {
	for {
		open := leavesOpen(line)
		if open != '\\' {
			if open != 0 {
				return -1
			}
			return more
		}
		if more == len(next) {
			return more
		}
		line = strings.TrimSuffix(line, `\`) + strings.TrimSuffix(next[more], "\r")
		more++
	}
}

// leavesOpen reads a line as a shell does, and gives the quote or bracket that it does not close, or the backslash at its
// end.
func leavesOpen(line string) byte {
	var quote byte
	depth := 0
	for i := 0; i < len(line); i++ {
		c, before := line[i], byte(' ')
		if i > 0 {
			before = line[i-1]
		}
		switch {
		case c == '\\' && quote != '\'':
			if i++; i == len(line) {
				return '\\'
			}
		case quote != 0:
			if c == quote {
				quote = 0
			}
		case c == '"' || c == '\'' || c == '`':
			quote = c
		case c == '#' && (before == ' ' || before == '\t'):
			i = len(line)
		case c == '(':
			depth++
		case c == ')' && depth > 0:
			depth--
		}
	}
	if quote == 0 && depth > 0 {
		return '('
	}
	return quote
}

var keyStart = regexp.MustCompile(`^(?:sk|pk|rk|gsk|whsec|hf|npm|gh[pousr]|github_pat|glpat|xox[abprs]|pypi|dop_v1|AIza|eyJ)[_-]?(\w{10,})$|^(A[KS]IA[A-Z0-9]{16})$`)

// fitName reports whether what stands before the = can be shown: it does not have the form of a key itself.
func fitName(name string) bool {
	mixed := func(text string) bool {
		return strings.ContainsAny(text, "0123456789") && strings.ToLower(text) != text && strings.ToUpper(text) != text
	}
	if m := keyStart.FindStringSubmatch(name); m != nil && (m[2] != "" || strings.ContainsAny(m[1], "0123456789") || strings.ToLower(m[1]) != m[1]) {
		return false
	}
	return !slices.ContainsFunc(strings.Split(name, "_"), func(part string) bool { return len(part) >= 12 && mixed(part) })
}

var (
	// What stands in a file until someone puts a key there, or for a key that lives elsewhere.
	unfilled  = regexp.MustCompile(`(?i)change[-_ ]?me|placeholder|example|x{5}|\*{3}|\.{3}|^<.*>$|(?:^|[^a-z0-9])(?:your|todo|fixme|replace|insert|dummy)(?:[^a-z0-9]|$)`)
	everyday  = regexp.MustCompile(`(?i)^(?:postgres(?:ql)?|password\d*|my-?_?password|(?:my|super)?-?_?secret(?:-?_?key)?|development|production|undefined)$`)
	reference = regexp.MustCompile(`^\$|\$[{(]|^(?i:op|vault|doppler|infisical|bws|akv|aws-sm|gcp-sm|gsm|keychain|secrets?|encrypted|arn|ref\+[a-z]+):|^ENC\[`)
	public    = regexp.MustCompile(`(?:^|_)(?:PUBLIC|PUBLISHABLE)(?:_|$)|^(?:VITE|REACT_APP|GATSBY|VUE_APP|NG_APP)_`)
	// Names that decide what a program loads or whom it talks to. A key that stands there is part of a setting.
	steers    = regexp.MustCompile(`^(?:BASH_ENV|ENV|(?:LD|DYLD)_\w+|NODE_OPTIONS|PYTHON(?:STARTUP|PATH|HOME)|PERL5(?:OPT|LIB)|RUBY(?:OPT|LIB)|_?JAVA_(?:TOOL_)?OPTIONS|GIT_(?:SSH|SSH_COMMAND|ASKPASS|EXTERNAL_DIFF|CONFIG\w*)|SSH_ASKPASS)$|_PROXY$|_(?:BASE|INDEX|REGISTRY)_URL$`)
	publicKey = regexp.MustCompile(`^pk_(?:live|test)_`)
	urlHost   = regexp.MustCompile(`^[a-z][a-z0-9+.-]*://[^/\s]*@([^/@?#\s]*)`)
	notLetter = regexp.MustCompile(`[^a-z0-9]`)
	letters   = regexp.MustCompile(`^[a-z]*$`)
)

// shortest is the length from which envctl takes a value for a key. Shorter ones are settings such as dev or admin, and
// turn up in lines that have nothing to do with each other.
const shortest = 8

// likely is startup's judgement for a line of ~/.zshrc, without what only a project's file holds.
func likely(name, value string) bool {
	upper, lower := strings.ToUpper(name), strings.ToLower(value)
	if len(value) < shortest || public.MatchString(upper) || steers.MatchString(upper) || publicKey.MatchString(value) ||
		unfilled.MatchString(value) || everyday.MatchString(value) || reference.MatchString(value) || strings.Trim(value, value[:1]) == "" {
		return false
	}
	// OPENAI_API_KEY=my_openai_api_key
	plain := notLetter.ReplaceAllString(lower, "")
	if own := strings.ToLower(strings.ReplaceAll(name, "_", "")); strings.Contains(name, "_") && strings.Contains(plain, own) && letters.MatchString(strings.Replace(plain, own, "", 1)) {
		return false
	}
	// A password for a database on this Mac, or in a container beside the program, is the project's own.
	if m := urlHost.FindStringSubmatch(lower); m != nil {
		host := m[1]
		if strings.HasPrefix(host, "[::1]") || strings.HasPrefix(host, "127.") || strings.HasPrefix(host, "0.0.0.0") || strings.HasSuffix(strings.Split(host, ":")[0], ".internal") || !strings.Contains(host, ".") && !strings.HasPrefix(host, "[") {
			return false
		}
	}
	return startup.LikelyKey(name, value)
}

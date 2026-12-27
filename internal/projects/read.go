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
	joined := false // Node's own reader takes the next line for the value of "NAME= ", with a blank after the =
	for i := 0; i < len(lines); i++ {
		line := strings.TrimSuffix(lines[i], "\r")
		bare := strings.Trim(line, " \t")
		if bare == "" {
			continue
		}
		inside := joined
		joined = false
		if bare[0] == '#' {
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
		joined = raw == "" && strings.HasSuffix(m[2], "=") && !strings.HasSuffix(line, "=")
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
		case inside:
			name, reason = "", whyReaders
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
		case store.ValidateValue(value) != nil:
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
	return besideHosts(entries)
}

// besideHosts takes a password for a setting when the same file says that its database is on this Mac or in a container.
func besideHosts(entries []entry) []entry {
	split := func(name string) (group, part string) {
		at := strings.LastIndex(name, "_")
		return strings.ToUpper(name[:max(0, at)]), strings.ToUpper(name[at+1:])
	}
	here := map[string]bool{}
	for _, e := range entries {
		if group, part := split(e.name); !e.old && e.value != "" && (part == "HOST" || part == "HOSTNAME") && localHost(strings.ToLower(e.value)) {
			here[group] = true
		}
	}
	for i, e := range entries {
		switch group, part := split(e.name); part {
		case "PASSWORD", "PASS", "PASSWD", "PWD":
			entries[i].likely = e.likely && !here[group]
		}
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
		if strings.Contains(note, " #") || strings.ContainsAny(value, " \t\"'`\\$#;<>") || value[0] == '~' || value[0] == '(' || strings.Contains(value, ":~") || leavesOpen(value) {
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
	var s shell
	for joins := s.read(line); joins && more < len(next); more++ {
		joins = s.read(strings.TrimSuffix(next[more], "\r"))
	}
	if s.open() {
		return -1
	}
	return more
}

// shell follows the quotes and brackets of a command from line to line.
type shell struct {
	quote byte
	depth int
}

func (s *shell) open() bool { return s.quote != 0 || s.depth > 0 }

// read takes one more line, and reports whether a backslash at its end joins the next one to it.
func (s *shell) read(line string) (joins bool) {
	for i := 0; i < len(line); i++ {
		switch c := line[i]; {
		case c == '\\' && s.quote != '\'':
			if i++; i == len(line) {
				return true
			}
		case s.quote != 0:
			if c == s.quote {
				s.quote = 0
			}
		case c == '"' || c == '\'' || c == '`':
			s.quote = c
		case c == '#' && i > 0 && (line[i-1] == ' ' || line[i-1] == '\t'):
			return false
		case c == '(':
			s.depth++
		case c == ')' && s.depth > 0:
			s.depth--
		}
	}
	return false
}

func leavesOpen(value string) bool {
	var s shell
	s.read(value)
	return s.open()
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

// localHost reports whether a host, with its port or without, is this Mac or a container beside the program.
func localHost(host string) bool {
	return strings.HasPrefix(host, "[::1]") || strings.HasPrefix(host, "127.") || strings.HasPrefix(host, "0.0.0.0") || strings.HasSuffix(strings.Split(host, ":")[0], ".internal") ||
		!strings.Contains(host, ".") && !strings.HasPrefix(host, "[")
}

// neverKey reports a name whose value is public, or decides what a program loads or whom it talks to.
func neverKey(name string) bool {
	upper := strings.ToUpper(name)
	return public.MatchString(upper) || steers.MatchString(upper)
}

// likely is startup's judgement for a line of ~/.zshrc, without what only a project's file holds.
func likely(name, value string) bool {
	lower := strings.ToLower(value)
	if len(value) < shortest || neverKey(name) || publicKey.MatchString(value) ||
		unfilled.MatchString(value) || everyday.MatchString(value) || reference.MatchString(value) || strings.Trim(value, value[:1]) == "" {
		return false
	}
	// OPENAI_API_KEY=my_openai_api_key
	plain := notLetter.ReplaceAllString(lower, "")
	if own := strings.ToLower(strings.ReplaceAll(name, "_", "")); strings.Contains(name, "_") && strings.Contains(plain, own) && letters.MatchString(strings.Replace(plain, own, "", 1)) {
		return false
	}
	// A password for a database on this Mac, or in a container beside the program, is the project's own.
	if m := urlHost.FindStringSubmatch(lower); m != nil && localHost(m[1]) {
		return false
	}
	return startup.LikelyKey(name, value)
}

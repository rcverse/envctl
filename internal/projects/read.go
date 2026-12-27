// Package projects finds the keys written in the .env files of a folder. It reads those files and never writes, and it
// runs nothing.
package projects

import (
	"regexp"
	"strings"

	"github.com/rcverse/envctl/internal/startup"
	"github.com/rcverse/envctl/internal/store"
)

const (
	whyReaders = "Programs read this line in different ways, so envctl can't be sure of the value."
	whyQuote   = "A quote opens here and does not close cleanly, so envctl offers nothing from the rest of this file."
	whyLines   = "It has more than one line. envctl keeps only one-line values."
	whyValue   = "envctl can't store this value."
	whyName    = "What stands before the = looks like a key itself."
)

// entry is one line that sets a name. It has a value or a reason, and never both.
type entry struct {
	line   int    // from 1
	name   string // empty when the name could itself be a key
	value  string
	reason string // why the value of a likely key is not used
	likely bool
	old    bool // a later line of the file sets the name again, and the last one counts
}

var (
	assignment = regexp.MustCompile(`^[ \t]*(?:export[ \t]+)?([A-Za-z_][A-Za-z0-9_]*)([ \t]*=|:[ \t])[ \t]*(.*)$`)
	afterQuote = regexp.MustCompile(`^[ \t]*(?:$|[ \t]#)`)
)

// read gives the lines of one file that set a value, and those that seem to hold a key and cannot be used. Readers of
// .env files differ, so a value counts only where they agree; read_test.go names the ones that were compared.
func read(text string) []entry {
	var entries []entry
	last := map[string]int{}
	lines := strings.Split(strings.TrimPrefix(text, "\ufeff"), "\n")
	for i := 0; i < len(lines); i++ {
		m := assignment.FindStringSubmatch(strings.TrimSuffix(lines[i], "\r"))
		if m == nil || m[3] != "" && strings.Trim(m[3], "=") == "" { // = alone ends a line of base64
			continue
		}
		name, e := m[1], entry{line: i + 1, name: m[1]}
		if before, set := last[name]; set {
			entries[before].old = true
			delete(last, name)
		}
		if m[3] == "" || m[3][0] == '#' {
			continue
		}
		var more int // lines that belong to this one
		e.value, e.reason, more = valueOf(m[3], lines[i+1:])
		if strings.HasPrefix(m[2], ":") {
			e.value, e.reason = "", whyReaders
		}
		if e.reason == "" && store.ValidateValue(e.value) != nil {
			e.value, e.reason = "", whyValue
		}
		if startup.LikelyKey("X", name) { // the name decides nothing here, so this asks whether it has the form of a key
			e.name, e.value, e.reason = "", "", whyName
		}
		judged := e.value
		if e.reason != "" {
			judged = strings.Trim(m[3], "\"' \t")
		}
		e.likely = e.reason == whyName || likely(name, judged)
		if e.reason == "" && e.value != "" || e.likely {
			last[name] = len(entries)
			entries = append(entries, e)
		}
		if more < 0 {
			break
		}
		i += more
	}
	return entries
}

// valueOf reads what follows the equals sign. more counts the lines after it that belong to the same value, and is
// below 0 when nobody can say where the value ends.
func valueOf(raw string, next []string) (value, reason string, more int) {
	quote := raw[0]
	if quote != '"' && quote != '\'' {
		value, _, _ = strings.Cut(raw, " #")
		value = strings.TrimRight(value, " \t")
		if strings.HasSuffix(raw, `\`) {
			more = min(1, len(next))
		}
		if strings.ContainsAny(value, " \t\"'`\\$#;<>") || value[0] == '~' || strings.Contains(value, ":~") {
			return "", whyReaders, more
		}
		return value, "", more
	}
	value, after, closed := strings.Cut(raw[1:], string(quote))
	if escaped := strings.HasSuffix(value, `\`); closed && escaped && !strings.ContainsRune(strings.ReplaceAll(after, `\`+string(quote), ""), rune(quote)) {
		return "", whyQuote, -1
	}
	if closed {
		if !afterQuote.MatchString(after) || strings.ContainsAny(value, `\$`) || quote == '"' && strings.Contains(value, "`") {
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

var (
	// What stands in a file until someone puts a key there, or for a key that lives elsewhere.
	unfilled  = regexp.MustCompile(`(?i)change[-_ ]?me|placeholder|example|x{5}|\*{3}|\.{3}|^<.*>$|(?:^|[^a-z0-9])(?:your|todo|fixme|replace|insert|dummy)(?:[^a-z0-9]|$)`)
	everyday  = regexp.MustCompile(`(?i)^(?:postgres(?:ql)?|password\d*|my-?_?password|(?:my|super)?-?_?secret(?:-?_?key)?|development|production|undefined)$`)
	reference = regexp.MustCompile(`^\$|\$[{(]|^(?i:op|vault|doppler|infisical|bws|akv|aws-sm|gcp-sm|gsm|keychain|secrets?|encrypted|arn|ref\+[a-z]+):|^ENC\[`)
	public    = regexp.MustCompile(`(?:^|_)(?:PUBLIC|PUBLISHABLE)(?:_|$)|^(?:VITE|REACT_APP|GATSBY|VUE_APP|NG_APP)_`)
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
	if len(value) < shortest || public.MatchString(upper) || publicKey.MatchString(value) ||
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

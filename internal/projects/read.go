// Package projects finds the keys written in the .env files of a folder. It reads those files and never writes, and it
// runs nothing.
package projects

import (
	"regexp"
	"slices"
	"strings"

	"github.com/rcverse/envctl/internal/startup"
	"github.com/rcverse/envctl/internal/store"
)

// WhyUnsure is the reason of a line that programs read in different ways.
const WhyUnsure = "Some programs read this value differently from others, so envctl did not use it."

const (
	whyQuote   = "It is not clear where the value on this line ends, often because a quote or bracket is still open. So envctl offers no keys from here to the end of the file. If you find one open, close it and scan again."
	whyLines   = "This value runs over several lines. envctl can save only a value that fits on one line."
	whyValue   = "envctl can't store this value."
	whyName    = "The name on this line looks like a secret, so envctl does not show it."
	whyLong    = "This name is too long for envctl."
	whyLetters = "This name has a character that envctl can't use. A name can have letters, digits and _, and does not start with a digit."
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
	lastWord   = regexp.MustCompile(`[\w.-]*$`)
	oddName    = regexp.MustCompile(`^[\w.-]+$`)
	anyName    = regexp.MustCompile(`[A-Za-z_][A-Za-z0-9_]*`)
	blankSign  = regexp.MustCompile(`^[^=]*(?:[ \t]=|=[ \t])`)

	// The forms that every program reads alike. Each took part in the comparison that read_test.go describes.
	bareValue    = regexp.MustCompile(`^([\w./:@%+,=?&|*!^\[\]-]+)[ \t]*$|^([\w./:@%+,=?&|*!^\[\]-]+)[ \t]* #(?:[^#]|[^ ]#)*$`)
	joinsCommand = regexp.MustCompile(`&&|\|\|`)
	quotedValue  = regexp.MustCompile("^(?:\"([^\"\\\\$`]*)\"|'([^'\\\\$]*)')[ \\t]*(?:$|[ \\t]#)")
	document     = regexp.MustCompile(`[ \t]<<-?[ \t]*['"\\]?\w`) // bash: the lines that follow are text
)

// read gives the lines of one file that set a value, and those that seem to hold a key and cannot be used.
//
// Readers of .env files differ, so the rule is strict. A value counts only in a form that all of them read alike. Any other
// line is unclear, and what follows an unclear line may be part of its value. So the search goes on below it only when the line
// ends under every way to read its quotes; if not, the rest of the file is left alone. A name from a file reaches the
// screen only through shownName.
func read(text string) []entry {
	var entries []entry
	last := map[string]int{}
	seen := map[string]bool{} // every word above that some program may take for a name
	replace := func(name string) {
		if before, set := last[name]; set {
			entries[before].old = true
			delete(last, name)
		}
	}
	lines := strings.Split(strings.TrimPrefix(text, "\ufeff"), "\n")
	for i := range lines {
		lines[i] = strings.TrimSuffix(lines[i], "\r")
	}
	inside := false // some programs take this line for the value of the one before
	for i := 0; i < len(lines); {
		at, line, joined := i, lines[i], inside
		bare := strings.Trim(line, " \t")
		i++
		if bare == "" {
			continue
		}
		inside = false
		if bare[0] == '#' {
			continue
		}
		name, sign, raw := "", "", ""
		if m := assignment.FindStringSubmatch(line); m != nil {
			name, sign, raw = m[1], strings.TrimLeft(m[2], " \t")[:1], m[3]
		}
		if raw == "#" || strings.HasPrefix(raw, "# ") {
			raw = "" // a note
		}
		// Node's own reader joins the next line to "NAME= ", with a blank after the first =, and dotenv to "NAME:".
		_, after, signed := strings.Cut(line, "=")
		inside = raw == "" && strings.HasSuffix(bare, ":") || signed && after != "" && strings.TrimSpace(after) == ""
		value, clear := clearValue(raw)
		// A shell reads nothing from a line with blanks round the =, or with a bare & or |, and keeps the value from above.
		clear = clear && !(seen[name] && (blankSign.MatchString(line) || raw != "" && raw[:1] != "'" && raw[:1] != "\"" && strings.ContainsAny(value, "&|")))
		clear = clear && !joined && sign != ":" && !inside && store.ValidateName(name) == nil
		if clear && !closes(line) {
			clear = false
		}
		if clear {
			replace(name)
			seen[name] = true
			if value == "" || strings.Trim(value, "=") == "" { // = alone ends a line of base64
				continue
			}
			e := entry{line: at + 1, name: shownName(name), value: value, likely: likely(name, value)}
			switch {
			case len(name) > longestName:
				e.value, e.reason, e.likely = "", whyLong, true
			case e.name == "":
				e.value, e.reason, e.likely = "", whyName, true
			case store.ValidateValue(value) != nil:
				e.value, e.reason = "", whyValue
			}
			if e.reason == "" || e.likely {
				last[name] = len(entries)
				entries = append(entries, e)
			}
			continue
		}

		// Whatever this line and those that belong to it may set, an earlier value of the same name is no longer sure.
		more, reason := extent(line, raw, lines[i:])
		end := i + more
		if more < 0 {
			end = len(lines)
		}
		for _, line := range lines[at:end] {
			for _, word := range anyName.FindAllString(line, -1) {
				replace(word)
				seen[word] = true
			}
		}
		i = end
		seems := likely(lastWord.FindString(name), strings.Trim(raw, "\"'` \t"))
		e := entry{line: at + 1, name: shownName(name), reason: reason, likely: true}
		hides := more < 0 && strings.TrimSpace(strings.Join(lines[at+1:], "")) != ""
		switch {
		case hides:
			if !seems || joined {
				e.name = ""
			}
		case !seems:
			continue
		case joined:
			e.name = ""
		case e.name != "" || !oddName.MatchString(name):
		case len(name) > longestName:
			e.reason = whyLong
		case store.ValidateName(name) != nil:
			e.reason = whyLetters
		default:
			e.reason = whyName
		}
		if !hides && e.reason == whyQuote {
			e.reason = WhyUnsure // nothing follows that could be missed
		}
		entries = append(entries, e)
	}
	return besideHosts(entries)
}

// shownName is a name as the screen may show it, or nothing: only what is surely a name, and does not have the form of a
// key.
func shownName(name string) string {
	if len(name) > longestName || store.ValidateName(name) != nil || !fitName(name) {
		return ""
	}
	return name
}

// clearValue gives a value that every program reads alike, or an empty one.
func clearValue(raw string) (value string, clear bool) {
	if raw == "" {
		return "", true
	}
	if m := quotedValue.FindStringSubmatch(raw); m != nil {
		return m[1] + m[2], true
	}
	m := bareValue.FindStringSubmatch(raw)
	if m == nil || joinsCommand.MatchString(raw) {
		return "", false
	}
	return m[1] + m[2], true
}

// extent counts the lines after an unclear one that belong to it, and is below 0 when nobody can say.
func extent(line, raw string, next []string) (more int, reason string) {
	// Node's own reader sees only what follows the =, so export "NAME=" opens a quote there.
	_, after, _ := strings.Cut(line, "=")
	opens := opensQuote(raw) || opensQuote(strings.TrimLeft(after, " \t"))
	if closes(line) && !opens {
		return 0, WhyUnsure
	}
	// A value over several lines, such as a private key: one quote opens it, and the next one of its kind ends it.
	// Not every program knows ` for a quote, so there the lines between may hold no other one.
	if opensQuote(raw) && !strings.ContainsAny(strings.TrimSuffix(line, raw), "\"'`") {
		others := ""
		if raw[0] == '`' {
			others = "\"'"
		}
		if strings.HasSuffix(raw, `\`) || strings.ContainsAny(raw, others) {
			return -1, whyQuote
		}
		for i, line := range next {
			if before, after, found := strings.Cut(line, raw[:1]); found {
				if after = strings.TrimLeft(after, " \t"); strings.HasSuffix(before, `\`) || after != "" && after[0] != '#' {
					break
				}
				return i + 1, whyLines
			} else if strings.ContainsAny(line, others) {
				break
			}
		}
		return -1, whyQuote
	}
	// Lines that a backslash joins, when nothing else is open in any of them.
	for !opens && closes(strings.TrimSuffix(line, `\`)) && strings.HasSuffix(line, `\`) {
		if more == len(next) {
			return more, WhyUnsure
		}
		line = next[more]
		more++
		if closes(line) {
			return more, WhyUnsure
		}
	}
	return -1, whyQuote
}

// opensQuote reports whether a value starts with a quote that nothing on its line ends.
func opensQuote(raw string) bool {
	return raw != "" && strings.IndexByte("\"'`", raw[0]) >= 0 && !strings.Contains(raw[1:], raw[:1])
}

// closes reports whether a line ends together with its quotes and brackets, whichever way a program reads a backslash
// before a quote: never as an escape, as a shell does, or always.
func closes(line string) bool {
	if strings.HasSuffix(line, `\`) || document.MatchString(line) {
		return false
	}
	for _, escapes := range []func(line string, i int, quote byte) bool{
		func(string, int, byte) bool { return false },
		func(line string, i int, quote byte) bool { return line[i] == '\\' && quote != '\'' },
		func(line string, i int, quote byte) bool {
			return line[i] == '\\' && strings.IndexByte("\"'`", line[i+1]) >= 0
		},
	} {
		var quote byte
		depth := 0
	read:
		for i := 0; i < len(line); i++ {
			switch c := line[i]; {
			case i+1 < len(line) && escapes(line, i, quote):
				i++
			case quote != 0:
				if c == quote {
					quote = 0
				}
			case c == '"' || c == '\'' || c == '`':
				quote = c
			case c == '#' && i > 0 && (line[i-1] == ' ' || line[i-1] == '\t'):
				break read
			case c == '(':
				depth++
			case c == ')' && depth > 0:
				depth--
			}
		}
		if quote != 0 || depth > 0 {
			return false
		}
	}
	return true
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

package doctor

import (
	"regexp"
	"strings"
)

// shellHookLine matches a ~/.zshrc line that runs the export call: alone, or after a guard ending in
// `&&` such as `command -v envctl >/dev/null 2>&1 &&`, optionally followed by a comment. Text in a
// comment or a quoted string runs nothing, so it does not count.
var shellHookLine = regexp.MustCompile(`^(?:[^#'"]*&&\s*)?eval "\$\(envctl export\)"\s*(?:#.*)?$`)

func HasHook(zshrc []byte) bool {
	for line := range strings.Lines(string(zshrc)) {
		if shellHookLine.MatchString(strings.TrimSpace(line)) {
			return true
		}
	}
	return false
}

package doctor

import (
	"regexp"
	"strings"
)

type Finding struct {
	Kind    string
	Plain   string
	Summary string
	Details []string
}

var shellHookLine = regexp.MustCompile(`^(?:[^#'"]*&&\s*)?eval "\$\(envctl export\)"\s*(?:#.*)?$`)

func HasHook(zshrc []byte) bool {
	for line := range strings.Lines(string(zshrc)) {
		if shellHookLine.MatchString(strings.TrimSpace(line)) {
			return true
		}
	}
	return false
}

func CheckHook(present bool, shellCount int) Finding {
	if present {
		return Finding{
			Kind:    "ok",
			Plain:   "shell export hook present",
			Summary: "~/.zshrc has envctl's loading line. It loads your Shell keys in each new terminal, unless something above it ends the file early.",
		}
	}

	if shellCount == 0 {
		return Finding{
			Kind:    "ok",
			Plain:   "no shell keys, no startup hook needed",
			Summary: "You have no Shell keys, so ~/.zshrc does not need envctl's loading line.",
		}
	}

	if shellCount < 0 {
		return Finding{
			Kind:    "warn",
			Plain:   `shell export hook is missing; add eval "$(envctl export)" to ~/.zshrc`,
			Summary: "envctl did not find its loading line in ~/.zshrc. New terminals need that line to load Shell keys.",
			Details: []string{
				"To add it, put this at the end of ~/.zshrc:",
				`eval "$(envctl export)"`,
			},
		}
	}

	return Finding{
		Kind:    "warn",
		Plain:   `shell export hook is missing; add eval "$(envctl export)" to ~/.zshrc`,
		Summary: "envctl did not find its loading line in ~/.zshrc. Without that line, programs in a new terminal don't get your Shell keys.",
		Details: []string{
			"To add it, put this at the end of ~/.zshrc:",
			`eval "$(envctl export)"`,
			"You can also leave it out, and name a key each time: envctl run --only NAME -- COMMAND",
		},
	}
}

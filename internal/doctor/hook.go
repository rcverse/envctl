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
			Summary: "Your ~/.zshrc has the line that loads your Shell keys.",
		}
	}

	if shellCount == 0 {
		return Finding{
			Kind:    "ok",
			Plain:   "no shell keys, no startup hook needed",
			Summary: "You have no Shell keys, so ~/.zshrc needs no loading line.",
		}
	}

	if shellCount < 0 {
		return Finding{
			Kind:    "warn",
			Plain:   `shell export hook is missing; add eval "$(envctl export)" to ~/.zshrc`,
			Summary: "Your ~/.zshrc does not have envctl's loading line.",
			Details: []string{
				"Add this line to ~/.zshrc:",
				`eval "$(envctl export)"`,
			},
		}
	}

	return Finding{
		Kind:    "warn",
		Plain:   `shell export hook is missing; add eval "$(envctl export)" to ~/.zshrc`,
		Summary: "New terminals do not load your Shell keys. Setting that up is optional.",
		Details: []string{
			"To load them, add this line to ~/.zshrc:",
			`eval "$(envctl export)"`,
		},
	}
}

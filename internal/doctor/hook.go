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
			Summary: "Shell export is set up in ~/.zshrc.",
		}
	}

	if shellCount == 0 {
		return Finding{
			Kind:    "ok",
			Plain:   "no shell keys, no startup hook needed",
			Summary: "No shell keys are set, so no startup hook is needed in ~/.zshrc.",
		}
	}

	if shellCount < 0 {
		return Finding{
			Kind:    "warn",
			Plain:   `shell export hook is missing; add eval "$(envctl export)" to ~/.zshrc`,
			Summary: "Shell export is missing from ~/.zshrc.",
			Details: []string{
				"Add this line to ~/.zshrc:",
				`eval "$(envctl export)"`,
			},
		}
	}

	return Finding{
		Kind:    "warn",
		Plain:   `shell export hook is missing; add eval "$(envctl export)" to ~/.zshrc`,
		Summary: "Shell keys won’t load automatically via ~/.zshrc. Setup is optional.",
		Details: []string{
			"Optionally load shell keys at startup by adding this line to ~/.zshrc:",
			`eval "$(envctl export)"`,
		},
	}
}

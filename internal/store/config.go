package store

import (
	"os"
	"path/filepath"

	"github.com/rcverse/envctl/internal/exit"
)

// Default configuration, per Decisions 4 and 5.
const (
	DefaultService = "envctl"
)

// Config holds the resolved runtime configuration. Dir is the state
// directory (the index lives there in T2); Service is the Keychain
// generic-password service.
type Config struct {
	Dir     string
	Service string
}

// LoadConfig resolves the configuration from the process environment.
// ENVCTL_DIR overrides the default state directory ~/.config/envctl and
// ENVCTL_SERVICE overrides the default Keychain service.
func LoadConfig() (Config, error) {
	dir := os.Getenv("ENVCTL_DIR")
	if dir == "" {
		home, err := os.UserHomeDir()
		if err != nil || home == "" {
			return Config{}, exit.New(exit.System, "cannot resolve home directory; set ENVCTL_DIR")
		}
		dir = filepath.Join(home, ".config", "envctl")
	}
	service := os.Getenv("ENVCTL_SERVICE")
	if service == "" {
		service = DefaultService
	}
	// The service is embedded in the `security -i` command stream, so it
	// must not carry whitespace, quotes, control characters or shell
	// metacharacters. Only the characters the actual service names use.
	if !validService(service) {
		return Config{}, exit.New(exit.Usage, "invalid ENVCTL_SERVICE: must match [A-Za-z0-9_-]+")
	}
	return Config{Dir: dir, Service: service}, nil
}

// validService reports whether s is a non-empty run of the characters the
// service names use: letters, digits, dash and underscore.
func validService(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c >= 'A' && c <= 'Z', c >= 'a' && c <= 'z', c >= '0' && c <= '9', c == '-', c == '_':
		default:
			return false
		}
	}
	return true
}

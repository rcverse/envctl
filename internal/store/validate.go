package store

import "fmt"

// Validation rules, per Decision slice A3: names match
// [A-Za-z_][A-Za-z0-9_]*; values are non-empty, single-line printable
// ASCII. Validation failures map to exit 1.
func ValidateName(name string) error {
	if name == "" {
		return fmt.Errorf("name must not be empty")
	}
	for i, r := range name {
		switch {
		case r >= 'A' && r <= 'Z', r >= 'a' && r <= 'z', r == '_':
		case r >= '0' && r <= '9' && i > 0:
		default:
			return fmt.Errorf("invalid name %q: names match [A-Za-z_][A-Za-z0-9_]*", name)
		}
	}
	return nil
}

// ValidateValue checks a credential value without ever including it in
// the returned error.
func ValidateValue(value string) error {
	if value == "" {
		return fmt.Errorf("value must not be empty")
	}
	for i := 0; i < len(value); i++ {
		if value[i] < 0x20 || value[i] > 0x7E {
			return fmt.Errorf("invalid value for credential: values are non-empty, single-line printable ASCII")
		}
	}
	return nil
}

package store

import (
	"strings"
	"testing"
)

func TestValidateName(t *testing.T) {
	valid := []string{"A", "a", "_", "API_KEY", "_token2", "a1"}
	invalid := []string{"", "1ABC", "9", "api-key", "api.key", "api key", "api$key", "café", "API\nKEY"}

	for _, name := range valid {
		if err := ValidateName(name); err != nil {
			t.Errorf("ValidateName(%q) = %v, want nil", name, err)
		}
	}
	for _, name := range invalid {
		if err := ValidateName(name); err == nil {
			t.Errorf("ValidateName(%q) = nil, want error", name)
		}
	}
}

func TestValidateNameErrorNamesTheName(t *testing.T) {
	err := ValidateName("bad-name")
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "bad-name") {
		t.Errorf("error should name the offending name, got %q", err.Error())
	}
}

func TestValidateValue(t *testing.T) {
	valid := []string{"x", "synthetic-value-123", "with spaces & symbols !'\"$\\|~"}
	invalid := []string{"", "two\nlines", "carriage\rreturn", "tab\there", "non-ascii é", "delete\x7f", "null\x00byte"}

	for _, value := range valid {
		if err := ValidateValue(value); err != nil {
			t.Errorf("ValidateValue(%q) = %v, want nil", value, err)
		}
	}
	for _, value := range invalid {
		if err := ValidateValue(value); err == nil {
			t.Errorf("ValidateValue(%q) = nil, want error", value)
		}
	}
}

func TestValidateValueErrorNeverContainsTheValue(t *testing.T) {
	value := "top-secret-synthetic-value"
	err := ValidateValue(value + "\n")
	if err == nil {
		t.Fatal("expected error")
	}
	if strings.Contains(err.Error(), value) {
		t.Errorf("error must not contain the value, got %q", err.Error())
	}
}

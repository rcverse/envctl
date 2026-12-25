//go:build !darwin

package startup

import "testing"

func macAttributes(*testing.T, string) string { return "" }

func setMacAttributes(*testing.T, string) {}

package cli

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

func TestNearCommand(t *testing.T) {
	for typed, want := range map[string]string{
		"lst": "list", "lsit": "list", "ls": "list", "LIST": "list", "lists": "list", "sett": "set", "st": "set", "rmeove": "remove", "rm": "remove", "removee": "remove",
		"bakcup": "backup", "backpu": "backup", "restroe": "restore", "docter": "doctor", "doc": "doctor", "exprot": "export", "migrte": "migrate", "unhid": "unhide", "hlep": "help", "skil": "skill",
		// Nothing near, or two that are.
		"get": "", "GET": "", "reset": "", "re": "", "frobnicate": "", "show": "", "delete": "", "add": "", "x": "", "": "", "--lst": "", "OPENAI_API_KEY": "",
	} {
		if got := nearCommand(typed); got != want {
			t.Errorf("nearCommand(%q) = %q, want %q", typed, got, want)
		}
	}
}

func TestAMistypedCommandIsNamedAndNotRun(t *testing.T) {
	t.Setenv("ENVCTL_TUI", "never")
	s, _ := newFakeStore(t)
	if err := s.Set("ONE_KEY", "synthetic"); err != nil {
		t.Fatal(err)
	}
	code, stdout, stderr := runStoreCapture(s, "remvoe", "ONE_KEY", "--yes")
	if want := "envctl: unknown command \"remvoe\"\n  Did you mean envctl remove?\n  envctl --help\n"; code != exitUsage || stdout != "" || stderr != want {
		t.Errorf("exit %d, stdout %q, stderr %q, want %q", code, stdout, stderr, want)
	}
	if index, err := s.ReadIndex(); err != nil || len(index) != 1 {
		t.Errorf("the guess ran: %v, %v", index, err)
	}
	if code, _, stderr := runStoreCapture(s, "frobnicate"); code != exitUsage || stderr != "envctl: unknown command \"frobnicate\"\n  envctl --help\n" {
		t.Errorf("exit %d, stderr %q", code, stderr)
	}
	t.Setenv("ENVCTL_TUI", "always")
	t.Setenv("NO_COLOR", "1")
	if _, _, stderr := runStoreCapture(s, "lst"); stderr != "✦ ENVCTL / ERROR\n  ✗ \"lst\" is not an envctl command.\n    Did you mean envctl list?\n    To see every command: envctl --help\n" {
		t.Errorf("the screen says %q", stderr)
	}
}

func TestHelpPages(t *testing.T) {
	t.Setenv("ENVCTL_TUI", "never")
	for _, args := range [][]string{{}, {"help"}, {"--help"}, {"-h"}} {
		if code, stdout, stderr := runCapture(args...); code != exitOK || stdout != rootHelp || stderr != "" {
			t.Errorf("%q: exit %d, stderr %q, not the first page", args, code, stderr)
		}
	}
	if code, stdout, _ := runCapture("help", "all"); code != exitOK || stdout != fullHelp {
		t.Errorf("help all: exit %d, not the reference", code)
	}
	for _, name := range commandNames[:len(commandNames)-1] {
		text, ok := commandHelp(name)
		if code, stdout, _ := runCapture("help", name); !ok || code != exitOK || stdout != text {
			t.Errorf("help %s: exit %d, not the command's own page", name, code)
		}
		if named := regexp.MustCompile(`(?m)^  (?:hide, )?` + name + `\b`); !named.MatchString(rootHelp) || !regexp.MustCompile(`(?m)^  `+name+` `).MatchString(fullHelp) {
			t.Errorf("%s is missing from the first page or the reference", name)
		}
	}
	if code, _, stderr := runCapture("help", "lst"); code != exitUsage || !strings.Contains(stderr, "envctl list?") {
		t.Errorf("help lst: exit %d, stderr %q", code, stderr)
	}
	if first, full := strings.Count(rootHelp, "\n"), strings.Count(fullHelp, "\n"); first > full/2 {
		t.Errorf("the first page has %d lines and the reference %d", first, full)
	}
	for line := range strings.Lines(rootHelp) {
		if len(line) > 80 {
			t.Errorf("wider than 80 columns: %q", line)
		}
	}
}

// Every command that envctl runs can be suggested and has its help.
func TestCommandNamesMatchTheCommands(t *testing.T) {
	source, err := os.ReadFile(filepath.Join("internal", "cli", "run.go"))
	if err != nil {
		t.Fatal(err)
	}
	_, body, _ := strings.Cut(string(source), "	switch args[0] {\n	case \"set\":\n")
	var found []string
	for _, line := range regexp.MustCompile(`(?m)^\tcase (.*):$`).FindAllStringSubmatch("\tcase \"set\":\n"+body, -1) {
		for _, name := range strings.Split(line[1], ", ") {
			found = append(found, strings.Trim(name, `"`))
		}
	}
	want := slices.Clone(commandNames[:len(commandNames)-1])
	slices.Sort(found)
	slices.Sort(want)
	if !slices.Equal(found, want) {
		t.Errorf("envctl runs %v, and suggests %v", found, want)
	}
}

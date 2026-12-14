package main

import (
	"strings"
	"testing"
)

func TestOperatorM3SkillProtocolAndVersion(t *testing.T) {
	code, stdout, stderr := runStoreCapture(nil, "skill", "--print")
	if code != exitOK || stderr != "" {
		t.Fatalf("skill print: exit %d, stderr %q", code, stderr)
	}
	for _, want := range []string{
		"envctl-version: 0.4.1",
		"envctl doctor",
		"envctl manifest",
		"envctl run --only API_TOKEN -- ./my-command",
		"explicitly names that credential",
		"envctl set API_TOKEN --hide",
		"envctl peek API_TOKEN",
		"envctl export --only API_TOKEN",
		"never executes backup, restore or load",
		"never reads, copies or transmits archive or identity files",
		"Recipient and identity modes are human non-interactive paths, not agent exceptions",
	} {
		if !strings.Contains(stdout, want) {
			t.Errorf("operator skill missing %q", want)
		}
	}
	if envctlVersion != "0.4.1" {
		t.Errorf("binary version = %q, want 0.4.1", envctlVersion)
	}
}

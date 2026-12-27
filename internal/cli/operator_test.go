package cli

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
		"envctl-version: 0.8.0",
		"envctl doctor",
		"envctl manifest",
		"envctl run --only API_TOKEN -- ./my-command",
		"explicitly names that credential",
		"envctl set API_TOKEN --hide",
		"envctl --no-tui ask API_TOKEN --scope command",
		"envctl scope API_TOKEN shell",
		"envctl scope API_TOKEN command",
		"Recommend **Command**", "Recommend **Shell**",
		"A recommendation is never permission",
		"Show the user the file path and exact edit",
		"Wait for explicit approval",
		"without repeating the value",
		"Do not run that program with a key again until it no longer prints one.",
		"If the user mentioned a copy in a `.env` file or `~/.zshrc`",
		"do not open the file",
		"suggest they run `envctl migrate` in their own terminal", "Never run it yourself.",
		"suggest they run `envctl scan FOLDER`", "Never run it yourself: envctl refuses it in your",
		"https://github.com/rcverse/envctl/blob/main/docs/agent-setup.md",
		"https://github.com/rcverse/envctl/blob/main/docs/recovery.md",
		"https://github.com/rcverse/envctl/blob/main/docs/usage.md#move-a-key-out-of-env-or-zshrc",
		"https://github.com/rcverse/envctl/blob/main/docs/troubleshooting.md#doctor-findings",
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
	if envctlVersion != "0.8.0" {
		t.Errorf("binary version = %q, want 0.8.0", envctlVersion)
	}
}

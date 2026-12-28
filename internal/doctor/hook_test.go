package doctor

import (
	"reflect"
	"strings"
	"testing"
)

func TestHasHook(t *testing.T) {
	tests := []struct {
		name  string
		zshrc []byte
		want  bool
	}{
		{name: "empty", zshrc: nil, want: false},
		{name: "source hook line", zshrc: []byte("eval \"$(envctl export)\"\n"), want: true},
		{name: "source hook line without final newline", zshrc: []byte("eval \"$(envctl export)\""), want: true},
		{name: "indented hook with trailing comment", zshrc: []byte("  eval \"$(envctl export)\" \t# load envctl\n"), want: true},
		{name: "chained hook", zshrc: []byte("command -v envctl >/dev/null 2>&1 && eval \"$(envctl export)\"\n"), want: true},
		{name: "hook among other lines", zshrc: []byte("export PATH=\"$HOME/bin:$PATH\"\n# setup\n\teval \"$(envctl export)\" # envctl\n"), want: true},
		{name: "commented hook", zshrc: []byte("# eval \"$(envctl export)\"\n"), want: false},
		{name: "quoted command before hook", zshrc: []byte("echo \"x\" && eval \"$(envctl export)\"\n"), want: false},
		{name: "following command", zshrc: []byte("eval \"$(envctl export)\"; true\n"), want: false},
		{name: "single quoted command", zshrc: []byte("true && eval '$(envctl export)'\n"), want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := HasHook(tt.zshrc); got != tt.want {
				t.Fatalf("HasHook(%q) = %v, want %v", string(tt.zshrc), got, tt.want)
			}
		})
	}
}

func TestCheckHookReportsDetectedHook(t *testing.T) {
	want := Finding{
		Kind:    "ok",
		Plain:   "shell export hook present",
		Summary: "~/.zshrc has envctl's loading line. It loads your Shell keys in each new terminal, unless something above it ends the file early.",
	}

	for _, shellCount := range []int{0, 2} {
		got := CheckHook(true, shellCount)
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("CheckHook(true, %d) = %+v, want %+v", shellCount, got, want)
		}
	}
}

func TestCheckHookUnreadableListPreservesOriginalWarning(t *testing.T) {
	got := CheckHook(false, -1)
	want := Finding{
		Kind:    "warn",
		Plain:   `shell export hook is missing; add eval "$(envctl export)" to ~/.zshrc`,
		Summary: "envctl did not find its loading line in ~/.zshrc. New terminals need that line to load Shell keys.",
		Details: []string{
			"To add it, put this at the end of ~/.zshrc:",
			`eval "$(envctl export)"`,
		},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("CheckHook(false, -1) = %+v, want %+v", got, want)
	}
}

func TestCheckHookMissingHookWithoutShellKeysIsHealthy(t *testing.T) {
	got := CheckHook(false, 0)
	if got.Kind != "ok" || got.Plain != "no shell keys, no startup hook needed" {
		t.Fatalf("CheckHook(false, 0) = %+v, want ok with approved plain diagnostic", got)
	}
	if len(got.Details) != 0 {
		t.Fatalf("CheckHook(false, 0) details = %v, want none", got.Details)
	}
	summary := strings.ToLower(got.Summary)
	if !strings.Contains(summary, "no shell keys") || !strings.Contains(summary, "does not need envctl's loading line") {
		t.Fatalf("CheckHook(false, 0) summary = %q, want no-keys/no-hook explanation", got.Summary)
	}
}

func TestCheckHookMissingHookWithShellKeysWarnsAboutOptionalSetup(t *testing.T) {
	got := CheckHook(false, 2)
	wantPlain := `shell export hook is missing; add eval "$(envctl export)" to ~/.zshrc`
	if got.Kind != "warn" || got.Plain != wantPlain {
		t.Fatalf("CheckHook(false, 2) = %+v, want warn with original plain warning", got)
	}
	if !strings.Contains(strings.Join(got.Details, " "), "You can also leave it out") {
		t.Fatalf("CheckHook(false, 2) details = %q, want to hear that the line is optional", got.Details)
	}
	details := strings.ToLower(strings.Join(got.Details, "\n"))
	if !strings.Contains(strings.ToLower(got.Summary), "shell keys") ||
		!strings.Contains(details, "~/.zshrc") ||
		!strings.Contains(details, `eval "$(envctl export)"`) {
		t.Fatalf("CheckHook(false, 2) details = %v, want optional setup explanation and hook command", got.Details)
	}
}

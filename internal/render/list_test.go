package render

import (
	"bytes"
	"testing"
)

func TestCredentialListGrouping(t *testing.T) {
	tests := []struct {
		name      string
		names     []string
		isCommand func(string) bool
		want      string
	}{
		{
			name:  "mixed",
			names: []string{"ALPHA", "BETA", "DELTA", "ZETA"},
			isCommand: func(name string) bool {
				return name == "ALPHA" || name == "ZETA"
			},
			want: `✦ ENVCTL / LIST
4 stored credentials

◇  Shell
  BETA
  DELTA

◇  Command
  ALPHA
  ZETA
`,
		},
		{
			name:  "shell-only singular",
			names: []string{"BETA"},
			isCommand: func(string) bool {
				return false
			},
			want: `✦ ENVCTL / LIST
1 stored credential

◇  Shell
  BETA
`,
		},
		{
			name:  "command-only",
			names: []string{"ALPHA", "ZETA"},
			isCommand: func(string) bool {
				return true
			},
			want: `✦ ENVCTL / LIST
2 stored credentials

◇  Command
  ALPHA
  ZETA
`,
		},
		{
			name:  "empty",
			names: nil,
			isCommand: func(string) bool {
				return false
			},
			want: `✦ ENVCTL / LIST
No stored credentials

  • Add a credential with: envctl set NAME
`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			New(&buf, None).CredentialList(tt.names, tt.isCommand)
			if got := buf.String(); got != tt.want {
				t.Errorf("CredentialList() =\n%q\nwant:\n%q", got, tt.want)
			}
		})
	}
}

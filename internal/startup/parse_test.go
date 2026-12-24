package startup

import (
	"fmt"
	"math/rand"
	"os/exec"
	"strings"
	"testing"
)

func TestLiteralDecodesOrRefuses(t *testing.T) {
	for raw, want := range map[string]string{
		`sk-abc_DEF.123/+x`: "sk-abc_DEF.123/+x",
		`"two words"`:       "two words",
		`'a$b "c" \ '`:      `a$b "c" \ `,
		`"a\$b\"c\\d\e"`:    `a$b"c\d\e`,
		`a"b"'c'`:           "abc",
		`'it'\''s'`:         "it's",
		`a\ b\#c`:           "a b#c",
		`x=y`:               "x=y",
	} {
		if got, rest, ok := literal(raw); !ok || rest != "" || got != want {
			t.Errorf("literal(%s) = %q, %q, %v; want %q", raw, got, rest, ok, want)
		}
	}
	for _, raw := range []string{
		`$X`, `"$X"`, "`id`", `"a` + "`id`" + `"`, `$(id)`, `~/x`, `a:~/x`, `=ls`, `a:=ls`, `a==ls`, `a*b`, `a?b`, `[ab]`, `{a,b}`,
		`(a)`, `a;b`, `a&b`, `a|b`, `a>b`, `a^b`, `a#b`, `'open`, `"open`, `'a''b'`, `$'a\tb'`, `a!b`, `trailing\`, "a\r", "caf\u00e9",
	} {
		if got, _, ok := literal(raw); ok {
			t.Errorf("literal(%s) was accepted as %q", raw, got)
		}
	}
}

// Real zsh is the judge: every value the parser accepts must mean the same to zsh, whatever options
// the user's files turn on.
func TestLiteralAgreesWithZsh(t *testing.T) {
	random := rand.New(rand.NewSource(13))
	pieces := []string{"a", "Z", "0", "_", "-", ".", "/", ":", "@", "%", "+", ",", "=", " ", "'", `"`, `\`, "$", "`", "~", "*", "?", "[", "]", "{", "}", "(", ")", "#", "^", "!", ";", "&", "|", "<", ">", "''", `""`, `\'`, `\"`, "'x'", `"y z"`, "=ls", ":~", "%d", "\\\\"}
	var raws, values []string
	for len(raws) < 4000 {
		var b strings.Builder
		for range 1 + random.Intn(7) {
			b.WriteString(pieces[random.Intn(len(pieces))])
		}
		if value, rest, ok := literal(b.String()); ok && rest == "" {
			raws, values = append(raws, b.String()), append(values, value)
		}
	}
	for _, options := range []string{
		":", "setopt rc_quotes", "setopt extended_glob glob_subst glob_assign", "setopt magic_equal_subst",
		"setopt ksh_arrays sh_word_split brace_ccl csh_junkie_quotes", "emulate sh", "emulate ksh",
	} {
		t.Run(options, func(t *testing.T) {
			t.Parallel()
			var script strings.Builder
			fmt.Fprintln(&script, options)
			for i, raw := range raws {
				fmt.Fprintf(&script, "export V%d=%s\n", i, raw)
			}
			for i := range raws {
				fmt.Fprintf(&script, "print -r -- \"$V%d\"\n", i)
			}
			cmd := exec.Command(zshPath, "-fs")
			cmd.Env = []string{"PATH=/usr/bin:/bin", "HOME=" + t.TempDir()}
			cmd.Stdin = strings.NewReader(script.String())
			out, err := cmd.CombinedOutput()
			got := strings.Split(strings.TrimSuffix(string(out), "\n"), "\n")
			if err != nil || len(got) != len(raws) {
				t.Fatalf("zsh: %v, %d lines for %d values; first lines %q", err, len(got), len(raws), got[:min(3, len(got))])
			}
			for i := range raws {
				if got[i] != values[i] {
					t.Errorf("export V=%s: envctl reads %q, zsh reads %q", raws[i], values[i], got[i])
				}
			}
		})
	}
}

func TestLikelyKey(t *testing.T) {
	for _, c := range []struct {
		name, value string
		want        bool
	}{
		{"OPENAI_API_KEY", "x", true}, {"GITHUB_TOKEN", "x", true}, {"AWS_ACCESS_KEY_ID", "x", true}, {"APIKEY", "x", true},
		{"DB_PASSWORD", "x", true}, {"PLAIN", "sk-abc", true}, {"DATABASE_URL", "postgres://me:pw@host/db", true},
		{"DATABASE_URL", "postgres://host/db", false}, {"EDITOR", "vim", false}, {"KEYTIMEOUT", "1", false},
		{"SSH_KEY_PATH", "~/.ssh/id", false}, {"API_KEY_FILE", "x", false}, {"GPG_KEY", "/tmp/k", false}, {"MONKEY", "x", true},
		{"ENVCTL_TOKEN", "x", false}, {"PATH", "sk-abc", false}, {"PWD", "x", false},
	} {
		if got := likelyKey(c.name, c.value); got != c.want {
			t.Errorf("likelyKey(%s, %s) = %v, want %v", c.name, c.value, got, c.want)
		}
	}
}

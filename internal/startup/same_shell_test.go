package startup

import (
	"fmt"
	"math/rand"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// The promise that matters: whatever the files look like, a new terminal has the same variables after
// every key envctl offers has moved to Shell scope as it had before. One rare difference is allowed, and
// these seeds do not meet it: a line that used a key before the file set it, below an existing loading
// line, now gets the key instead of nothing.
func TestNewTerminalIsTheSameAfterMoving(t *testing.T) {
	for seed := range 150 {
		t.Run(fmt.Sprint(seed), func(t *testing.T) {
			t.Parallel()
			random := rand.New(rand.NewSource(int64(seed)))
			name := func() string { return fmt.Sprintf("K%d_KEY", random.Intn(7)) }
			value := func() string { return fmt.Sprintf("v%d", random.Intn(4)) }
			snippets := []func() string{
				func() string { return "export " + name() + "=" + value() },
				func() string { return "export " + name() + "=" + value() },
				func() string { return "export " + name() + "=\"" + value() + " x\"  # note" },
				func() string { return "export " + name() + "='" + value() + "'\\''q'" },
				func() string { return "export " + name() + "='a''b'" },
				func() string { return name() + "=" + value() },
				func() string { return name() + "+=" + value() },
				func() string { return "if true; then\n  export " + name() + "=" + value() + "\nfi" },
				func() string { return "f() {\n  export " + name() + "=" + value() + "\n}\nf" },
				func() string { return "cat >/dev/null <<EOF\nexport " + name() + "=" + value() + "\nEOF" },
				func() string { return "true &&\nexport " + name() + "=" + value() },
				func() string { return "false &&\nexport " + name() + "=" + value() },
				func() string { return "X='open\nexport " + name() + "=" + value() + "\n'" },
				func() string { return "export COPY" + fmt.Sprint(random.Intn(3)) + "=\"$" + name() + "\"" },
				func() string { return "unset " + name() },
				func() string { return "typeset -xu " + name() + "=" + value() },
				func() string { return "setopt rc_quotes" },
				func() string { return "[[ -f ~/.extra ]] && source ~/.extra" },
				func() string { return "source ~/.more" },
				func() string { return "# export " + name() + "=" + value() },
				func() string { return "[[ -n $NEVER ]] && return" },
				func() string { return "export " + name() + "=$(echo " + value() + ")" },
				func() string { return "alias z='" + name() + "=1 true'" },
				func() string { return Hook },
				func() string { return "" },
			}
			if random.Intn(6) == 0 {
				snippets = append(snippets, func() string { return "return" })
			}
			file := func(most int) string {
				var lines []string
				for range random.Intn(most) {
					line := snippets[random.Intn(len(snippets))]()
					if most == 5 && strings.Contains(line, "source") {
						continue // a loaded file that loads itself never ends
					}
					lines = append(lines, line)
				}
				return strings.Join(lines, "\n") + strings.Repeat("\n", random.Intn(2))
			}
			dir := home(t, map[string]string{".zshrc": file(16), ".extra": file(5), ".more": file(5), ".zprofile": file(4), ".zlogin": file(3)})
			bin := t.TempDir()
			export := func(text string) {
				if err := os.WriteFile(filepath.Join(bin, "envctl"), []byte("#!/bin/sh\ncat <<'END'\n"+text+"\nEND\n"), 0o755); err != nil {
					t.Fatal(err)
				}
			}
			export("")
			terminal := func() string {
				cmd := exec.Command(zshPath, "-lic", "for n in ${(ok)parameters[(I)(K<->_KEY|COPY<->)]}; do print -r -- \"$n ${(Pt)n} <${(P)n}>\"; done")
				cmd.Env = []string{"HOME=" + dir, "TERM=dumb", "PATH=" + bin + ":/usr/bin:/bin"}
				out, _ := cmd.Output()
				return string(out)
			}
			// macOS reorders PATH in a login shell; put the stand-in first again.
			profile := "path=('" + bin + "' $path)\n" + content(t, dir, ".zprofile")
			os.WriteFile(filepath.Join(dir, ".zprofile"), []byte(profile), 0o644)

			files := []string{".zprofile", ".zshrc", ".extra", ".more", ".zlogin"}
			show := func() string {
				var b strings.Builder
				for _, f := range files {
					fmt.Fprintf(&b, "--- %s\n%s\n", f, content(t, dir, f))
				}
				return b.String()
			}
			before, original := terminal(), show()
			s := read(t, dir)
			changes, _ := plan(t, s, moves(s, true), true)
			apply(t, changes)
			var held strings.Builder
			for _, k := range s.Keys {
				fmt.Fprintf(&held, "export %s=%s\n", k.Name, quote(k.Value))
			}
			export(held.String())
			if after := terminal(); after != before {
				t.Errorf("a new terminal changed\nbefore:\n%s\nafter:\n%s\nfiles before:\n%s\nfiles after:\n%s", before, after, original, show())
			}
		})
	}
}

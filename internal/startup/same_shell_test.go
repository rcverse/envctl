package startup

import (
	"context"
	"fmt"
	"math/rand"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// The promise that matters: whatever the files look like, a new terminal has the same variables after
// every key envctl offers has moved to Shell scope as it had before, files envctl cannot follow included. One rare difference is allowed, and
// these seeds do not meet it: a line that used a key before the file set it, below an existing loading
// line, now gets the key instead of nothing.
func TestNewTerminalIsTheSameAfterMoving(t *testing.T) {
	for seed := range 150 {
		t.Run(fmt.Sprint(seed), func(t *testing.T) {
			t.Parallel()
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			defer cancel()
			random := rand.New(rand.NewSource(int64(seed)))
			name := func() string { return fmt.Sprintf("K%d_KEY", random.Intn(7)) }
			value := func() string { return fmt.Sprintf("v%d-synthetic", random.Intn(4)) }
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
				func() string { return "for x in a\nexport " + name() + "=" + value() },
				func() string { return "repeat 0\nexport " + name() + "=" + value() },
				func() string { return "function g\nexport " + name() + "=" + value() },
				func() string { return "function h" },
				func() string { return "time" },
				func() string { return "export \"" + name() + "\"=" + value() },
				func() string { return ": ${" + name() + ":=" + value() + "}" },
				func() string { return "printf -v " + name() + " " + value() },
				func() string { return "[[ -n $HOME ]] && return" },
				func() string { return "if [[ -n $HOME ]]; then\n  return\nfi" },
				func() string { return "k() {\n  return 1\n}" },
				func() string { return "[[ -o interactive ]] || return" },
				func() string { return "alias z='" + name() + "=1 true'" },
				func() string { return "[[ -n $HOME ]] && logout" },
				func() string { return "for x in ~/.parts/*.zsh; do\n  source \"$x\"\ndone" },
				func() string { return "D=$HOME/.parts\nsource $D/a.zsh" },
				func() string { return "unset -m '" + name()[:2] + "*'" },
				func() string { return Hook },
				func() string { return "" },
			}
			if seed%2 == 1 {
				// Plain files, where most keys can move, so that what envctl cannot see decides. They have no
				// loading line: a file envctl cannot see that runs between one and the key's own line can win
				// after the move, and only the check in a new terminal shows that.
				snippets = []func() string{
					snippets[0], snippets[1], snippets[2], snippets[3],
					func() string { return "for x in ~/.parts/*.zsh; do\n  source \"$x\"\ndone" },
					func() string { return "source ~/.more" },
					func() string { return "" },
				}
			} else if random.Intn(6) == 0 {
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
			// A file envctl cannot follow may set a key, unset it, or build another variable from it.
			unseen := []func() string{
				func() string { return "export " + name() + "=" + value() },
				func() string { return "unset " + name() },
				func() string { return "export COPY" + fmt.Sprint(3+random.Intn(3)) + "=\"Bearer $" + name() + "\"" },
			}
			parts := ""
			for range random.Intn(4) {
				parts += unseen[random.Intn(len(unseen))]() + "\n"
			}
			dir := home(t, map[string]string{".parts/a.zsh": parts, ".zshrc": file(16), ".extra": file(5), ".more": file(5), ".zprofile": file(4), ".zlogin": file(3)})
			bin := t.TempDir()
			export := func(text string) {
				if err := os.WriteFile(filepath.Join(bin, "envctl"), []byte("#!/bin/sh\ncat <<'END'\n"+text+"\nEND\n"), 0o755); err != nil {
					t.Fatal(err)
				}
			}
			export("")
			shell := func(flags string) string {
				cmd := exec.CommandContext(ctx, zshPath, flags, "for n in ${(ok)parameters[(I)(K<->_KEY|COPY<->)]}; do print -r -- \"$n ${(Pt)n} <${(P)n}>\"; done")
				cmd.Env = []string{"HOME=" + dir, "TERM=dumb", "PATH=" + bin + ":/usr/bin:/bin"}
				out, _ := cmd.Output()
				return string(out)
			}
			terminal := func() string { return shell("-lic") }
			script := func() string { return shell("-lc") }
			// macOS reorders PATH in a login shell; put the stand-in first again.
			profile := "path=('" + bin + "' $path)\n" + content(t, dir, ".zprofile")
			os.WriteFile(filepath.Join(dir, ".zprofile"), []byte(profile), 0o644)

			files := []string{".zprofile", ".zshrc", ".extra", ".more", ".parts/a.zsh", ".zlogin"}
			show := func() string {
				var b strings.Builder
				for _, f := range files {
					fmt.Fprintf(&b, "--- %s\n%s\n", f, content(t, dir, f))
				}
				return b.String()
			}
			before, original, scriptBefore := terminal(), show(), script()
			env := func() []string {
				cmd := exec.CommandContext(ctx, zshPath, "-lic", "/usr/bin/env")
				cmd.Env = []string{"HOME=" + dir, "TERM=dumb", "PATH=" + bin + ":/usr/bin:/bin"}
				out, _ := cmd.Output()
				return strings.Split(string(out), "\n")
			}()
			if ctx.Err() != nil {
				t.Fatalf("these files never finish loading:\n%s", original)
			}
			s := read(t, dir)
			// Keys that shells without a prompt also get start unticked, so they stay here.
			var ticked []Move
			for _, m := range moves(s, true) {
				if !m.Key.Elsewhere && s.Disagrees(m.Key, env, "", func(string) bool { return false }) == "" {
					ticked = append(ticked, m)
				}
			}
			changes, _ := plan(t, s, ticked, true)
			apply(t, changes)
			var held strings.Builder
			for _, m := range ticked {
				fmt.Fprintf(&held, "export %s=%s\n", m.Key.Name, quote(m.Key.Value))
			}
			export(held.String())
			if after := terminal(); after != before {
				t.Errorf("a new terminal changed\nbefore:\n%s\nafter:\n%s\nfiles before:\n%s\nfiles after:\n%s", before, after, original, show())
			}
			// Without a prompt, an existing loading line may give more keys, and none may be lost.
			after := script()
			if slices.ContainsFunc(strings.Split(scriptBefore, "\n"), func(line string) bool { return !strings.Contains(after, line) }) {
				t.Errorf("a login shell without a prompt lost a key\nbefore:\n%s\nafter:\n%s\nfiles before:\n%s", scriptBefore, after, original)
			}
		})
	}
}

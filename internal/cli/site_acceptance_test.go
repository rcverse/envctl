//go:build acceptance

package cli

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// Every line the website shows in one of envctl's own windows is a line envctl prints. The keys,
// the Keychain services and the passphrase are made up.
func TestAcceptanceSiteShowsRealOutput(t *testing.T) {
	page := readPublicDocument(t, "site/index.html")
	ts, other := newThrowawayService(t), newThrowawayService(t)
	env, dir := acceptanceEnv(t, ts)
	otherEnv, _ := acceptanceEnv(t, other)
	names := []string{"OPENAI_API_KEY", "BRAVE_API_KEY", "GITHUB_TOKEN", "ELEVENLABS_API_KEY"}
	for _, name := range names {
		ts.track(name)
		other.track(name)
	}

	// drive answers each prompt as it appears, in the terminal or in the entry window's transcript.
	columns := "60" // the width of most of the site's windows
	drive := func(env []string, transcript string, answers [][2]string, args ...string) string {
		t.Helper()
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		screen := filepath.Join(t.TempDir(), "screen")
		output, err := os.Create(screen)
		if err != nil {
			t.Fatal(err)
		}
		defer output.Close()
		start := `/bin/stty cols ` + columns + ` rows 60; exec "$@"`
		if transcript != "" {
			start += ` 3<&0 </dev/null` // the keys go to the window alone
		}
		command := ptyCommand(ctx, "/bin/zsh", append([]string{"-fc", start, "site", acceptanceBin}, args...)...)
		command.Env = append([]string{"HOME=" + os.Getenv("HOME"), "TERM=xterm", "ENVCTL_TUI=always"}, env...)
		command.Stdout, command.Stderr = output, output
		input, err := command.StdinPipe()
		if err != nil {
			t.Fatal(err)
		}
		if err := command.Start(); err != nil {
			t.Fatal(err)
		}
		watched := screen
		if transcript != "" {
			watched = transcript
		}
		for _, answer := range answers {
			for {
				seen, _ := os.ReadFile(watched)
				if strings.Contains(withoutColour(string(seen)), answer[0]) {
					break
				}
				if ctx.Err() != nil {
					t.Fatalf("%v never showed %q", args, answer[0])
				}
				time.Sleep(10 * time.Millisecond)
			}
			time.Sleep(50 * time.Millisecond) // the prompt is on screen just before it starts reading
			if _, err := input.Write([]byte(answer[1])); err != nil {
				t.Fatal(err)
			}
		}
		if err := command.Wait(); err != nil {
			t.Fatalf("%v: %v", args, err)
		}
		content, err := os.ReadFile(screen)
		if err != nil {
			t.Fatal(err)
		}
		return withoutColour(string(content))
	}

	printed := map[string]string{}
	const value = "made-up-openai-value-01"
	entered := [][2]string{{"choose this.", "\r"}, {"  Value     ", value + "\r"}, {"Enter saves.", "\r"}}
	printed["set"] = drive(env, "", entered, "set", names[0])
	// The README's clip draws this page from the entry window, and changes these two lines.
	for _, line := range []string{"✦ ENVCTL / SET", "  ✓ Saved OPENAI_API_KEY."} {
		if !strings.Contains(printed["set"], line) {
			t.Errorf("scripts/draw-images shows %q for envctl set, which prints:\n%s", line, printed["set"])
		}
	}
	delete(printed, "set")
	for _, name := range names[1:] {
		if r := runSetSynthetic(t, env, name, "made-up-value\n\n", filepath.Join(t.TempDir(), "window")); r.code != exitOK {
			t.Fatalf("set %s: exit %d, stderr %q", name, r.code, r.stderr)
		}
	}
	for _, name := range []string{"BRAVE_API_KEY", "ELEVENLABS_API_KEY"} {
		if r := runBinary(t, env, "", "scope", name, "command"); r.code != exitOK {
			t.Fatalf("scope %s: exit %d, stderr %q", name, r.code, r.stderr)
		}
	}
	printed["keys"] = drive(env, "", nil, "list")
	const passphrase = "made up words only\r"
	archive := filepath.Join(dir, "my-keys.age")
	printed["backup"] = drive(env, "", [][2]string{{"Passphrase: ", passphrase}, {"Type it again: ", passphrase}}, "backup", "--output", archive)
	printed["restore"] = drive(otherEnv, "", [][2]string{{"Passphrase: ", passphrase}, {"[y/N] ", "y\r"}}, "restore", archive)

	// The home page after a backup and a replaced key, on a Mac where all else is in order.
	if r := runSetSynthetic(t, env, names[0], "made-up-newer-value\n\n", filepath.Join(t.TempDir(), "window")); r.code != exitOK {
		t.Fatalf("replace %s: exit %d, stderr %q", names[0], r.code, r.stderr)
	}
	home, bin := t.TempDir(), t.TempDir()
	if err := os.WriteFile(filepath.Join(home, ".zshrc"), []byte("eval \"$(envctl export)\"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(acceptanceBin, filepath.Join(bin, "envctl")); err != nil {
		t.Fatal(err)
	}
	printed["home"] = drive(append(slices.Clone(env), "ENVCTL_TEST_DOCTOR_HOME="+home, "PATH="+bin+":/usr/bin:/bin"), "", [][2]string{{"See every command", "q"}})

	third := newThrowawayService(t)
	third.track(names[0])
	asked, _ := acceptanceEnv(t, third)
	transcript := filepath.Join(t.TempDir(), "window")
	receipt := drive(append(syntheticEnv(asked, transcript), "ENVCTL_TEST_ENTRY_OWN_TERMINAL=1"), transcript, entered, "--no-tui", "ask", names[0])
	printed["entry"] = withoutColour(readTranscript(t, transcript))
	if heard := siteText(siteBlock(t, page, `id="heard-set">`, "<")); !strings.Contains(receipt, heard+"\r\n") || heard != names[0]+" set" {
		t.Errorf("the site's agent hears %q, and envctl prints %q", heard, receipt)
	}

	// The two commands that bring keys in, in windows wide enough for their lists.
	columns = "96"
	own, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	for _, project := range []string{"meeting-notes", "shop", "voice-memos"} {
		if err := os.MkdirAll(filepath.Join(own, "Projects", project), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(own, "Projects", project, ".env"), []byte("PORT=3000\nOPENAI_API_KEY="+value+"\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	f, _ := newMigrateHome(t, own, names...)
	printed["scan"] = drive(f.env, "", [][2]string{{"Enter Next", "\r"}, {"Save this key?", "y"}}, "scan", filepath.Join(own, "Projects"))
	f.write(".zshrc", "export EDITOR=vim\nexport GITHUB_TOKEN=made-up-github-value-01\nsource ~/.secrets\n")
	f.write(".secrets", "export BRAVE_API_KEY=made-up-brave-value-0001\n")
	screen, code := driveMenu(t, f.terminal("stty cols 96 rows 60; envctl migrate"),
		menuStep{wait: "Enter Next", input: arrowDown + "s\r"}, menuStep{wait: "Copy now?", input: "y"}, menuStep{wait: "Remove these lines?", input: "y"})
	if code != exitOK {
		t.Fatalf("migrate: exit %d\n%s", code, screen)
	}
	printed["migrate"] = withoutColour(screen)

	for window, output := range printed {
		real, apart := map[string]bool{}, map[string]bool{} // each line, and whether a blank one stands between two
		above, gap := "", false
		for _, line := range strings.Split(strings.ReplaceAll(terminalCodes.ReplaceAllString(output, ""), "\r", ""), "\n") {
			if line = strings.TrimRight(line, " "); line == "" {
				gap = true
				continue
			}
			real[line], apart[above+"\n"+line] = true, gap
			above, gap = line, false
		}
		shown := 0
		for _, block := range strings.Split(page, `data-envctl="`)[1:] {
			name, rest, _ := strings.Cut(block, `"`)
			if !slices.Contains(strings.Fields(name), window) {
				continue
			}
			above, gap := "", false
			rest, _, _ = strings.Cut(rest, `class="win`)
			for _, match := range siteLinePattern.FindAllStringSubmatch(rest, -1) {
				line := strings.TrimRight(siteText(match[1]), " ")
				if line == "" {
					gap = true
					continue
				}
				shown++
				if !real[line] {
					t.Errorf("the site's %s window shows %q, which envctl does not print", window, line)
				}
				// The site leaves lines out, so only two that envctl prints one after the other can be compared.
				if parted, next := apart[above+"\n"+line]; next && parted != gap {
					t.Errorf("the site's %s window has a gap above %q: %v, and envctl's page: %v", window, line, gap, parted)
				}
				above, gap = line, false
			}
		}
		if shown == 0 {
			t.Errorf("the site shows no %s window", window)
		}
	}
}

// Every envctl command the website shows is one envctl accepts, with flags its help describes.
func TestAcceptanceSiteShowsRealCommands(t *testing.T) {
	page := readPublicDocument(t, "site/index.html")
	help := func(args ...string) string {
		r := runBinary(t, nil, "", append(args, "--help")...)
		if r.code != exitOK {
			t.Errorf("the site shows envctl %v, which envctl does not have", args)
		}
		return r.stdout
	}
	global, shown := runBinary(t, nil, "", "help", "all").stdout, 0
	for _, match := range siteCommandPattern.FindAllStringSubmatch(page, -1) {
		if strings.Contains(match[0], `class="prose"`) {
			continue // sentences, which name envctl in passing
		}
		for _, line := range strings.Split(siteText(match[1]+match[2]+match[3]), "\n") {
			_, command, found := strings.Cut(line, "envctl ")
			if !found || strings.HasPrefix(line, "Use ") || strings.HasPrefix(line, "Read ") || strings.Contains(line, "`") {
				continue
			}
			command, _, _ = strings.Cut(command, ")")
			command, _, _ = strings.Cut(command, " -- ")
			shown++
			name, described := "", global
			for _, word := range strings.Fields(command) {
				if strings.HasPrefix(word, "--") {
					if !strings.Contains(described, word) {
						t.Errorf("the site shows %q, and envctl's help has no %s there", line, word)
					}
				} else if name == "" {
					name, described = word, help(word)
				}
			}
		}
	}
	if shown < 10 {
		t.Errorf("found only %d commands on the site; the page's markup has changed", shown)
	}
}

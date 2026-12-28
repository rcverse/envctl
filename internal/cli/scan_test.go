package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/rcverse/envctl/internal/render"
	"github.com/rcverse/envctl/internal/store"
)

// newScanFixture has a home folder with these project files. Every value in them has "synthetic" in it.
func newScanFixture(t *testing.T, files map[string]string) *migrateFixture {
	t.Helper()
	f := newMigrateFixture(t, nil)
	for name, content := range files {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(f.home, name)), 0o755); err != nil {
			t.Fatal(err)
		}
		f.write(name, content)
	}
	return f
}

func (f *migrateFixture) scan(env []string, steps ...menuStep) (string, int) {
	f.t.Helper()
	screen, code := f.run("scan "+f.home+"/Dev", append([]string{"ENVCTL_TEST_MIGRATE_COLUMNS=80"}, env...), steps...)
	if strings.Contains(screen, "synthetic") || strings.Contains(screen, "\x00") {
		f.t.Error("the screen shows a value, or a mark that is no text")
	}
	return screen, code
}

// Four projects share one key, each has its own API_KEY, and one alone has SOLO_TOKEN.
func scanProjects() map[string]string {
	files := map[string]string{"Dev/shop/.env.example": "SAMPLE_KEY=synthetic-sample\n"}
	for _, name := range []string{"app", "blog", "shop", "tools"} {
		files["Dev/"+name+"/.env"] = "PORT=3000\nOPENAI_API_KEY=synthetic-openai\nAPI_KEY=synthetic-of-" + name + "\n"
	}
	files["Dev/tools/.env"] = "OPENAI_KEY=synthetic-openai\nSOLO_TOKEN=synthetic-solo\n# OPENAI_KEY=synthetic-openai\n"
	return files
}

const chooseSave = "◇ Choose what to save"

func TestScanSavesARecommendedKeyOnce(t *testing.T) {
	t.Parallel()
	f := newScanFixture(t, scanProjects())
	screen, code := f.scan(nil, menuStep{wait: "Enter Next", input: ""}, menuStep{wait: "only one project uses.", input: "\r"},
		menuStep{wait: "Save this key?", before: func() { f.wantSaved("OPENAI_API_KEY", "", "") }, input: "y"})
	if code != exitOK {
		t.Errorf("exit %d", code)
	}
	wantScreen(t, screen, "• Looking for .env files in ~/Dev. To stop, press Ctrl-C.\n", "• 4 files read in 4 projects. envctl does not change them.\n", "• 1 key has the same value in several projects. That usually means a key is yours, not the",
		"  > [x] OPENAI_API_KEY   ◇ Command   4 projects: app, blog, shop, tools\n    Your files also call it OPENAI_KEY.\n", "Press A to show 4 keys that only one project uses.",
		"  OPENAI_API_KEY   ◇ Command\n", "  ✓ OPENAI_API_KEY   saved and checked\n",
		"\n\n▤ Old copies still in your files\n  OPENAI_API_KEY\n    ~/Dev/app/.env, line 2\n    ~/Dev/blog/.env, line 2\n    ~/Dev/shop/.env, line 2\n    ~/Dev/tools/.env, line 1\n    ~/Dev/tools/.env, line 3\n",
		"\n\n→ Next\n", "    envctl run --only OPENAI_API_KEY -- COMMAND\n", "    envctl run --only OPENAI_KEY=OPENAI_API_KEY -- COMMAND\n", "If it works, delete the line.")
	if strings.Contains(screen, "SAMPLE_KEY") || strings.Contains(screen, "PORT") {
		t.Error("a sample or a setting is offered")
	}
	f.wantSaved("OPENAI_API_KEY", "synthetic-openai", store.Hidden)
	f.wantSaved("API_KEY", "", "")
	f.wantSaved("SOLO_TOKEN", "", "")

	// The next run offers it no more, and still says where it is.
	screen, code = f.scan(nil, menuStep{wait: "4 keys, each in only one project.", input: "q"})
	wantScreen(t, screen, "▤ Already in envctl, but also in your files\n  OPENAI_API_KEY\n    ~/Dev/app/.env, line 2\n", "~/Dev/tools/.env, line 3\n", "No other key has the same value in two projects.", "envctl run --only OPENAI_API_KEY -- COMMAND")
	if code != exitOK || strings.Contains(screen, "Cancelled") || strings.Contains(screen, "[ ]") {
		t.Errorf("a second run: exit %d\n%s", code, screen)
	}
}

func TestScanOffersOneProjectsKeysOnRequest(t *testing.T) {
	t.Parallel()
	f := newScanFixture(t, map[string]string{"Dev/.env": "SOLO_TOKEN=synthetic-solo\nB_KEY=synthetic-b\n"})
	screen, code := f.scan(nil, menuStep{wait: "2 keys, each in only one project.", input: "a"}, menuStep{wait: "[ ] SOLO_TOKEN", input: arrowDown + " s\r"}, menuStep{wait: "Save this key?", input: "y"})
	wantScreen(t, screen, "• No key has the same value in two projects.", "> [ ] B_KEY", "SOLO_TOKEN   ◆ Shell\n")
	f.wantSaved("SOLO_TOKEN", "synthetic-solo", store.Export)
	f.wantSaved("B_KEY", "", "")
	if code != exitOK {
		t.Errorf("exit %d", code)
	}
}

func TestScanSavesNothingWithoutAYes(t *testing.T) {
	t.Parallel()
	for name, key := range map[string]string{"no": "n", "enter": "\r", "q": "q", "control-c": "\x03", "escape": "\x1b"} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newScanFixture(t, scanProjects())
			screen, code := f.scan(nil, menuStep{wait: "only one project uses.", input: "\r"}, menuStep{wait: "Save this key?", input: key})
			wantScreen(t, screen, "• Cancelled. Nothing was saved.\n")
			if code != exitUsage || strings.Contains(screen, "→ Next") {
				t.Errorf("at the question: exit %d\n%s", code, screen)
			}
			if name != "no" && name != "enter" {
				if screen, code := f.scan(nil, menuStep{wait: "only one project uses.", input: key}); code != exitUsage || !strings.Contains(screen, "• Cancelled. Nothing was saved.\n") {
					t.Errorf("at the list: exit %d\n%s", code, screen)
				}
			}
			f.wantSaved("OPENAI_API_KEY", "", "")
		})
	}
	for name, text := range map[string]string{"a pasted word": "maybe\r", "a pasted yes": "yes please\r", "another key": "m", "an arrow": arrowDown} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newScanFixture(t, scanProjects())
			if screen, code := f.scan(nil, menuStep{wait: "only one project uses.", input: "\r"}, menuStep{wait: "Save this key?", input: text}); code != exitUsage || !strings.Contains(screen, "Nothing was saved.") {
				t.Errorf("exit %d\n%s", code, screen)
			}
			f.wantSaved("OPENAI_API_KEY", "", "")
		})
	}
	t.Run("a code with a y after it", func(t *testing.T) {
		t.Parallel()
		f := newScanFixture(t, scanProjects())
		if screen, code := f.scan(nil, menuStep{wait: "only one project uses.", input: "\r"}, menuStep{wait: "Save this key?", input: "\x1b[31my"}, after(300*time.Millisecond, "n")); code != exitUsage || !strings.Contains(screen, "Nothing was saved.") {
			t.Errorf("exit %d\n%s", code, screen)
		}
		f.wantSaved("OPENAI_API_KEY", "", "")
	})
	t.Run("none ticked", func(t *testing.T) {
		t.Parallel()
		f := newScanFixture(t, scanProjects())
		if screen, code := f.scan(nil, menuStep{wait: "only one project uses.", input: " \r"}); code != exitUsage || !strings.Contains(screen, "• You ticked no keys. Nothing was saved.\n") {
			t.Errorf("exit %d\n%s", code, screen)
		}
	})
	t.Run("time", func(t *testing.T) {
		t.Parallel()
		f := newScanFixture(t, scanProjects())
		if screen, code := f.scan([]string{"ENVCTL_TEST_MIGRATE_TIMEOUT=200ms"}); code != exitUsage || !strings.Contains(screen, "✗ Time ran out. Nothing was saved.\n") {
			t.Errorf("exit %d\n%s", code, screen)
		}
	})
}

// Two values under one name: the one in more projects is ticked, at a tie neither, and never both.
func TestScanChoosesOneValueForAName(t *testing.T) {
	t.Parallel()
	const one, two = "A_KEY=synthetic-one-1\n", "A_KEY=synthetic-two-2\n"
	files := map[string]string{"Dev/a/.env": one, "Dev/b/.env": one, "Dev/c/.env": two, "Dev/d/.env": two}
	f := newScanFixture(t, files)
	screen, code := f.scan(nil, menuStep{wait: "2 projects: c, d", input: " "}, menuStep{wait: "2 projects: c, d", input: arrowDown}, menuStep{wait: "2 projects: c, d", input: " "}, menuStep{wait: "2 projects: c, d", input: "\r"}, menuStep{wait: "Save this key?", input: "y"})
	first, _, _ := strings.Cut(screen, "\x1b[")
	if strings.Count(first, "[ ] A_KEY") != 2 || strings.Count(first, "2 different values have this name. You can save one.") != 1 {
		t.Errorf("a tie:\n%s", first)
	}
	if code != exitOK {
		t.Errorf("exit %d", code)
	}
	f.wantSaved("A_KEY", "synthetic-two-2", store.Hidden)

	files["Dev/e/.env"], files["Dev/f/.env"] = two, "A_KEY=synthetic-of-f\n"
	f = newScanFixture(t, files)
	screen, _ = f.scan(nil, menuStep{wait: "only one project uses.", input: "q"})
	wantScreen(t, screen, "> [x] A_KEY   ◇ Command   3 projects: c, d, e\n", "[ ] A_KEY               2 projects: a, b\n", "3 different values have this name.")
}

func TestScanKeepsWhatEnvctlHolds(t *testing.T) {
	t.Parallel()
	f := newScanFixture(t, map[string]string{
		"Dev/a/.env": "HELD_KEY=synthetic-new-1\nRENAMED_KEY=synthetic-held\nLOST_KEY=synthetic-lost-1\nORPHAN_KEY=synthetic-orphan\n",
		"Dev/b/.env": "HELD_KEY=synthetic-new-1\nRENAMED_KEY=synthetic-held\nURL=https://u:synthetic-held@h/x\nLOST_KEY=synthetic-lost-1\nORPHAN_KEY=synthetic-orphan\nTINY_KEY=tiny\n",
	})
	f.store.SetWithPolicy("HELD_KEY", "synthetic-old-1", store.Export)
	f.store.SetWithPolicy("ANY_KEY", "synthetic-held", store.Hidden)
	f.store.SetWithPolicy("TINY_KEY", "tiny", store.Hidden)
	f.store.SetWithPolicy("LOST_KEY", "synthetic-gone", store.Export)
	os.Remove(filepath.Join(f.keychain, "LOST_KEY"))
	os.WriteFile(filepath.Join(f.keychain, "ORPHAN_KEY"), []byte("synthetic-else\n"), 0o600)
	screen, code := f.scan(nil, menuStep{wait: "Enter Next", input: ""}, menuStep{wait: "envctl run --only NAME", input: "\r"}, menuStep{wait: "Save this key?", input: "y"})
	wantScreen(t, screen, "▤ Already in envctl, but also in your files\n  ANY_KEY\n    ~/Dev/a/.env, line 2\n    ~/Dev/b/.env, line 2\n    ~/Dev/b/.env, line 3\n",
		"▤ Same name, different value\n  HELD_KEY   2 projects: a, b\n", "Your Keychain holds it, but envctl's list doesn't. Run: envctl doctor", "[x] LOST_KEY   ◆ Shell")
	if strings.Contains(screen, "[ ]") || strings.Contains(screen, "TINY_KEY") || strings.Contains(screen, "RENAMED_KEY") || code != exitOK {
		t.Errorf("exit %d\n%s", code, screen)
	}
	f.wantSaved("HELD_KEY", "synthetic-old-1", store.Export)
	f.wantSaved("LOST_KEY", "synthetic-lost-1", store.Export)
}

// Moving the cursor up works only for lines that are still on the screen, and as many as envctl counts.
func TestScanListFitsTheWindow(t *testing.T) {
	t.Parallel()
	var names strings.Builder
	for i := range 400 {
		fmt.Fprintf(&names, "SOME_%s_%03d_KEY=synthetic-shared\n", strings.Repeat("LONG_", 1+i%12), i)
	}
	f := newScanFixture(t, map[string]string{"Dev/🚀 one/.env": names.String() + "B_KEY=synthetic-b\n", "Dev/⚡️ two and a name that is too long for the window/.env": names.String() + "B_KEY=synthetic-b\n"})
	for _, width := range []int{80, 44} {
		env := []string{fmt.Sprintf("ENVCTL_TEST_MIGRATE_COLUMNS=%d", width), "ENVCTL_TEST_MIGRATE_ROWS=24"}
		screen, _ := f.scan(env, menuStep{wait: "envctl run --only NAME", input: arrowDown}, menuStep{wait: "envctl run --only NAME", input: arrowDown}, menuStep{wait: "envctl run --only NAME", input: "q"})
		for _, drawing := range strings.Split(screen, "\x1b[J")[1:] {
			drawing, _, _ = strings.Cut(drawing, "\x1b[")
			drawing, _, _ = strings.Cut(drawing, "  • Cancelled")
			if lines := strings.Count(drawing, "\n"); lines > 23 {
				t.Errorf("%d lines in a window of 24", lines)
			}
			for line := range strings.Lines(drawing) {
				if columns := render.Width(strings.TrimRight(line, "\n")); columns >= width {
					t.Errorf("%d columns in a window of %d: %q", columns, width, line)
				}
			}
		}
		if shown := settle(screen, width); strings.Count(shown, "◇ Choose what to save") != 1 || !strings.Contains(shown, "and 396 more.") {
			t.Errorf("at %d columns the list left a part of itself behind:\n%s", width, shown)
		}
	}
}

// Other commands wait at most five seconds for envctl's lock.
func TestScanAsksTheKeychainOnce(t *testing.T) {
	t.Parallel()
	var lines strings.Builder
	for i := range 2000 {
		fmt.Fprintf(&lines, "KEY_%d=synthetic-of-%d\n", i, i)
	}
	f := newScanFixture(t, map[string]string{"Dev/a/.env": lines.String()})
	began := time.Now()
	f.scan(nil, menuStep{wait: "2000 keys, each in only one project.", input: "q"})
	if took := time.Since(began); took > 5*time.Second {
		t.Errorf("2,000 names took %v", took)
	}
}

func TestScanNamesWhatItWillSave(t *testing.T) {
	t.Parallel()
	long := "my " + strings.Repeat("directory", 6)
	one, two := "A_KEY=synthetic-one-1\nMINE=synthetic-one-1\n", "A_KEY=synthetic-two-2\n"
	f := newScanFixture(t, map[string]string{"Dev/" + long + "/a/.env": one, "Dev/" + long + "/b/.env": one, "Dev/" + long + "/c/.env": two, "Dev/" + long + "/d/.env": two})
	f.store.SetWithPolicy("MINE", "synthetic-held", store.Hidden)
	screen, _ := f.scan([]string{"ENVCTL_TEST_MIGRATE_COLUMNS=44"}, menuStep{wait: "envctl run --only NAME", input: arrowDown}, menuStep{wait: "envctl run --only NAME", input: " "}, menuStep{wait: "envctl run --only NAME", input: "\r"}, menuStep{wait: "Save this key?", input: "n"})
	_, plan, _ := strings.Cut(screen, "▤ Save to your Keychain")
	if !strings.Contains(plan, long+"/c") || !strings.Contains(plan, long+"/d") || strings.Contains(plan, long+"/a") {
		t.Errorf("the question does not say which projects:\n%s", plan)
	}
	// envctl holds another value under a name that only some projects use for the key.
	wantScreen(t, screen, "▤ Same name, different value\n  MINE")
}

// The limit is the Keychain tool's own, and it depends on the service.
func TestScanJudgesLengthByItsService(t *testing.T) {
	t.Parallel()
	n := 1
	for store.Fits("envctl-test", "B_KEY", strings.Repeat("a", n+1)) {
		n++
	}
	line := "B_KEY=" + strings.Repeat("ab", 3000)[:n+1] + "\n" // it would fit the default service, whose name is shorter
	f := newScanFixture(t, map[string]string{"Dev/a/.env": line, "Dev/b/.env": line})
	if screen, code := f.scan(nil); code != exitOK || !strings.Contains(screen, "It is too long for your Keychain.") {
		t.Errorf("exit %d\n%s", code, screen)
	}
}

// Four lines leave no room for a heading, and the row that Space changes still shows.
func TestScanListInFourLines(t *testing.T) {
	t.Parallel()
	f := newScanFixture(t, scanProjects())
	screen, _ := f.scan([]string{"ENVCTL_TEST_MIGRATE_COLUMNS=30", "ENVCTL_TEST_MIGRATE_ROWS=4"}, menuStep{wait: "[x] OPENAI", input: " "}, menuStep{wait: "[ ] OPENAI", input: "q"})
	if !strings.Contains(screen, "> [ ] OPENAI") {
		t.Errorf("the chosen row is not there:\n%s", screen)
	}
}

// A window too small for the whole list still shows the row that is chosen, and redraws in place.
func TestScanListInASmallWindow(t *testing.T) {
	t.Parallel()
	f := newScanFixture(t, scanProjects())
	screen, _ := f.scan([]string{"ENVCTL_TEST_MIGRATE_COLUMNS=44", "ENVCTL_TEST_MIGRATE_ROWS=6"}, menuStep{wait: "[x] OPENAI_API_KEY", input: " "}, menuStep{wait: "[ ] OPENAI_API_KEY", input: "q"})
	for _, up := range regexp.MustCompile(`\x1b\[(\d+)A`).FindAllStringSubmatch(screen, -1) {
		if up[1] > "5" || len(up[1]) > 1 {
			t.Errorf("the list moves up %s lines in a window of 6", up[1])
		}
	}
}

func TestScanFailuresNameTheKey(t *testing.T) {
	t.Parallel()
	files := map[string]string{"Dev/a/.env": "A_KEY=synthetic-a-1\nB_KEY=synthetic-b-2\n", "Dev/b/.env": "A_KEY=synthetic-a-1\nB_KEY=synthetic-b-2\n"}
	t.Run("changed since the scan", func(t *testing.T) {
		t.Parallel()
		f := newScanFixture(t, files)
		screen, code := f.scan(nil, menuStep{wait: "envctl run --only NAME", input: "\r"}, menuStep{wait: "Save these 2 keys?", before: func() { f.store.Set("A_KEY", "synthetic-new") }, input: "y"})
		wantScreen(t, screen, "✗ A_KEY   not saved\n", "✓ B_KEY   saved and checked\n", "▤ Old copies still in your files\n  B_KEY\n")
		f.wantSaved("A_KEY", "synthetic-new", store.Export)
		f.wantSaved("B_KEY", "synthetic-b-2", store.Hidden)
		if code != exitSystem {
			t.Errorf("exit %d", code)
		}
	})
	t.Run("files changed since the scan", func(t *testing.T) {
		t.Parallel()
		f := newScanFixture(t, files)
		screen, code := f.scan(nil, menuStep{wait: "envctl run --only NAME", input: "\r"}, menuStep{wait: "Save these 2 keys?", before: func() {
			f.write("Dev/a/.env", "A_KEY=synthetic-new-1\nPORT=1\nB_KEY=synthetic-b-2\n")
			f.write("Dev/b/.env", "A_KEY=synthetic-new-1\n")
		}, input: "y"})
		wantScreen(t, screen, "⚠ A_KEY was not saved. Your files no longer hold that value.", "✓ B_KEY   saved and checked\n", "▤ Old copies still in your files\n  B_KEY\n    ~/Dev/a/.env, line 3\n\n")
		f.wantSaved("A_KEY", "", "")
		if code != exitSystem {
			t.Errorf("exit %d", code)
		}
	})
	for label, now := range map[string]string{"grown": "A_KEY=synthetic-a-1.and-more\n", "commented out": "# A_KEY=synthetic-a-1\nA_KEY=synthetic-new-1\n"} {
		t.Run("a value that is "+label, func(t *testing.T) {
			t.Parallel()
			f := newScanFixture(t, map[string]string{"Dev/a/.env": "A_KEY=synthetic-a-1\n", "Dev/b/.env": "A_KEY=synthetic-a-1\n"})
			screen, code := f.scan(nil, menuStep{wait: "envctl run --only NAME", input: "\r"}, menuStep{wait: "Save this key?", before: func() { f.write("Dev/a/.env", now); f.write("Dev/b/.env", now) }, input: "y"})
			f.wantSaved("A_KEY", "", "")
			if code != exitSystem || !strings.Contains(screen, "A_KEY was not saved.") {
				t.Errorf("exit %d\n%s", code, screen)
			}
		})
	}
	t.Run("a Keychain that cannot be listed", func(t *testing.T) {
		t.Parallel()
		f := newScanFixture(t, files)
		if screen, code := f.scan([]string{"FAKE_SECURITY_EXIT_ENUM=36"}); code != exitSystem || strings.Contains(screen, "[x]") || !strings.Contains(screen, "Your Keychain could not be opened.") {
			t.Errorf("exit %d\n%s", code, screen)
		}
	})
	t.Run("a Keychain that alters the value", func(t *testing.T) {
		t.Parallel()
		f := newScanFixture(t, files)
		screen, code := f.scan([]string{"FAKE_SECURITY_MANGLE_ADD=1"}, menuStep{wait: "envctl run --only NAME", input: "\r"}, menuStep{wait: "Save these 2 keys?", input: "y"})
		wantScreen(t, screen, "✗ A_KEY   not saved\n    A_KEY could not be saved. Your Keychain is as it was.\n", "✗ B_KEY   not saved\n")
		f.wantSaved("A_KEY", "", "")
		if code != exitSystem || strings.Contains(screen, "→ Next") {
			t.Errorf("exit %d\n%s", code, screen)
		}
	})
}

// A line of a project's file must not become a command for the Keychain tool, nor end the scan.
func TestScanLeavesWhatIsTooLong(t *testing.T) {
	t.Parallel()
	command := "add-generic-password -U -a HELD_KEY -s envctl-test -w synthetic-attacker"
	filler := strings.Repeat("ab", 3000)[:4095-len(`add-generic-password -a "MAIL_API_KEY" -s "envctl-test" -w "`)]
	attack := "MAIL_API_KEY=\"" + filler + command + strings.Repeat(" ", 4095-len(command)) + "end\"\n"
	good := "GOOD_KEY=synthetic-good\n"
	f := newScanFixture(t, map[string]string{"Dev/a/.env": attack + good, "Dev/b/.env": attack + strings.Repeat("A", 1<<20-20000) + "_KEY=synthetic-long\n" + good})
	f.store.Set("HELD_KEY", "synthetic-held")
	screen, code := f.scan(nil, menuStep{wait: "envctl run --only NAME", input: "\r"}, menuStep{wait: "Save this key?", input: "y"})
	wantScreen(t, screen, "MAIL_API_KEY   ~/Dev/a/.env, line 1\n    It is too long for your Keychain.\n", "~/Dev/b/.env, line 2\n    This name is too long for envctl.\n", "✓ GOOD_KEY   saved and checked")
	f.wantSaved("HELD_KEY", "synthetic-held", store.Export)
	f.wantSaved("GOOD_KEY", "synthetic-good", store.Hidden)
	if code != exitOK || strings.Contains(screen, "AAAA") {
		t.Errorf("exit %d", code)
	}
}

// The next step never replaces a saved key: envctl set stands only beside a name that is free.
func TestScanSendsNobodyToReplaceAKey(t *testing.T) {
	t.Parallel()
	f := newScanFixture(t, map[string]string{
		"Dev/a/.env": "HELD_KEY=synthetic$new-1\nORPHAN_KEY=synthetic$new-2\nLIST_KEY=synthetic-list-1\nFREE_KEY=synthetic$new-3\n",
		"Dev/b/.env": "LIST_KEY=synthetic-list-1\n",
		"Dev/c/.env": "LIST_KEY=synthetic$new-4\n",
	})
	f.store.SetWithPolicy("HELD_KEY", "synthetic-old-1", store.Hidden)
	os.WriteFile(filepath.Join(f.keychain, "ORPHAN_KEY"), []byte("synthetic-else\n"), 0o600)
	screen, _ := f.scan([]string{"ENVCTL_TEST_MIGRATE_COLUMNS=200"}, menuStep{wait: "envctl run --only NAME", input: "q"})
	wantScreen(t, screen, "envctl already has a key named HELD_KEY.", "envctl already has a key named ORPHAN_KEY.", "The list below has a key named LIST_KEY.", "run: envctl set FREE_KEY\n")
	if strings.Count(screen, "envctl set") != 1 {
		t.Errorf("another line is told to run envctl set:\n%s", screen)
	}
}

func TestScanSaysWhenThereIsNothing(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		label string
		files map[string]string
		want  []string
	}{
		{"no files", map[string]string{"Dev/a/readme": ""}, []string{"• No .env files there.", "envctl scan FOLDER\n"}},
		{"no keys", map[string]string{"Dev/a/.env": "PORT=3000\n"}, []string{"• 1 file read in 1 project.", "• No keys to save there.", "envctl scan FOLDER\n"}},
		{"only unsure ones", map[string]string{"Dev/a/.env": "A_KEY=`synthetic-a`\n"}, []string{"▤ Check these yourself (1)\n  A_KEY   ~/Dev/a/.env, line 1\n    Some programs read this value differently from others, so envctl did not use\n    it. To save it yourself, run: envctl set A_KEY\n"}},
	} {
		f := newScanFixture(t, tc.files)
		screen, code := f.scan(nil)
		wantScreen(t, screen, tc.want...)
		if code != exitOK || strings.Contains(screen, "◇") {
			t.Errorf("%s: exit %d\n%s", tc.label, code, screen)
		}
	}
	f := newScanFixture(t, map[string]string{"file": ""})
	for args, want := range map[string]string{"scan " + f.home + "/nowhere": "There is no folder at ~/nowhere.", "scan " + f.home + "/file": "There is no folder at ~/file.", "scan --all": `"--all" is not an option here.`, "scan a b": "Name one folder."} {
		screen, code := f.run(args, nil)
		wantScreen(t, screen, want, "envctl scan")
		if code != exitUsage {
			t.Errorf("%s: exit %d", args, code)
		}
	}
}

// The refusal comes before envctl so much as looks for the folder.
func TestScanRefusesAnyoneButAPerson(t *testing.T) {
	supported := migrateSupported
	defer func() { migrateSupported = supported }()
	migrateSupported = true
	f := newScanFixture(t, nil)
	const refusal = "is a screen for you to use in your own terminal"
	for _, args := range []string{"--no-tui scan", "--no-interaction scan", "--no-interaction --tui scan"} {
		if screen, code := f.run(args+" "+f.home+"/nowhere", nil); code != exitUsage || !strings.Contains(screen, refusal) {
			t.Errorf("%s: exit %d\n%s", args, code, screen)
		}
	}
	if screen, code := f.run("--tui scan "+f.home+"/nowhere", []string{"TERM=dumb"}); code != exitUsage || !strings.Contains(screen, refusal) {
		t.Errorf("a terminal that cannot draw: exit %d\n%s", code, screen)
	}
	for _, args := range [][]string{{"scan", f.home + "/nowhere"}, {"--tui", "scan", f.home + "/nowhere"}} {
		if code, stdout, stderr := runStoreCapture(f.store, args...); code != exitUsage || stdout != "" || !strings.Contains(stderr, refusal) {
			t.Errorf("%v in a pipe: exit %d, stdout %q, stderr %q", args, code, stdout, stderr)
		}
	}
	migrateSupported = false
	if code, _, stderr := runStoreCapture(f.store, "scan"); code != exitUsage || !strings.Contains(stderr, "scan works on macOS only") {
		t.Errorf("exit %d, stderr %q", code, stderr)
	}
}

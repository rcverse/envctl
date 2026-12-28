package cli

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rcverse/envctl/internal/skill"
	"github.com/rcverse/envctl/operator-skill"
)

func TestSkillDryRunReportsEveryDifferingTarget(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	shared := filepath.Join(home, ".agents", "skills", "envctl")
	claude := filepath.Join(home, ".claude", "skills", "envctl")
	writeBundledSkill(t, shared)
	if err := os.WriteFile(filepath.Join(shared, "SKILL.md"), []byte("different\n"), 0o644); err != nil {
		t.Fatalf("change shared skill: %v", err)
	}
	if err := os.MkdirAll(filepath.Dir(claude), 0o755); err != nil {
		t.Fatalf("create Claude parent: %v", err)
	}
	if err := os.Symlink(filepath.Join(home, "elsewhere"), claude); err != nil {
		t.Fatalf("create differing Claude link: %v", err)
	}

	code, stdout, stderr := runCapture("skill", "--dry-run")
	if code != exitOK {
		t.Fatalf("exit code = %d, want %d (stderr %q)", code, exitOK, stderr)
	}
	want := "source version: 0.8.0\n" +
		"would_replace copy " + shared + "\n" +
		"would_replace symlink " + claude + " -> " + shared + "\n"
	if stdout != want {
		t.Errorf("dry-run output:\n%s\nwant:\n%s", stdout, want)
	}
}

const newSession = "    If your agent is open, start a new session with it, so that it finds the\n    skill.\n"

func TestRenderedSkill(t *testing.T) {
	t.Run("dry run", func(t *testing.T) {
		home := t.TempDir()
		t.Setenv("HOME", home)
		t.Setenv("ENVCTL_TUI", "always")
		t.Setenv("NO_COLOR", "1")
		shared := filepath.Join(home, ".agents", "skills", "envctl")
		claude := filepath.Join(home, ".claude", "skills", "envctl")

		code, stdout, stderr := runCapture("skill", "--dry-run")
		if code != exitOK || stderr != "" {
			t.Fatalf("dry run: exit %d, stderr %q", code, stderr)
		}
		wantScreen := "✦ ENVCTL / SKILL\n  Preview the envctl skill, version " + envctlVersion + "\n  The skill is a page of instructions. It teaches your coding agent to use\n  envctl, and to work with your keys by name.\n\n⇩ Where it goes\n" +
			"  ~/.agents/skills/envctl   will be added\n  ~/.claude/skills/envctl   will link to the one above\n" +
			"  • This was only a preview. Nothing was changed.\n"
		if stdout != wantScreen {
			t.Errorf("rendered dry run =\n%s\nwant\n%s", stdout, wantScreen)
		}

		writeBundledSkill(t, shared)
		if err := os.WriteFile(filepath.Join(shared, "SKILL.md"), []byte("different\n"), 0o644); err != nil {
			t.Fatalf("write differing skill: %v", err)
		}
		if err := os.MkdirAll(filepath.Dir(claude), 0o755); err != nil {
			t.Fatalf("create Claude parent: %v", err)
		}
		if err := os.Symlink(filepath.Join(home, "elsewhere"), claude); err != nil {
			t.Fatalf("create differing Claude link: %v", err)
		}
		code, stdout, stderr = runCapture("skill", "--dry-run")
		if code != exitOK || stderr != "" {
			t.Fatalf("replacement dry run: exit %d, stderr %q", code, stderr)
		}
		for _, want := range []string{
			"  ~/.agents/skills/envctl   will replace what is there\n  ~/.claude/skills/envctl\n    will replace what is there with a link to the one above\n",
			"  • This was only a preview. Nothing was changed.\n    To let envctl replace what is there: envctl skill --force\n",
		} {
			if !strings.Contains(stdout, want) {
				t.Errorf("rendered replacement dry run missing %q: %q", want, stdout)
			}
		}
	})

	t.Run("confirmation defaults to no", func(t *testing.T) {
		home := t.TempDir()
		t.Setenv("HOME", home)
		t.Setenv("ENVCTL_TUI", "always")
		t.Setenv("NO_COLOR", "1")
		oldInput := skillInput
		skillInput = strings.NewReader("\n")
		t.Cleanup(func() { skillInput = oldInput })

		code, stdout, stderr := runCapture("skill")
		if code != exitUsage {
			t.Fatalf("declined installation: exit %d, want %d", code, exitUsage)
		}
		for _, want := range []string{"✦ ENVCTL / SKILL", "\n\n⇩ Where it goes\n", "\n  ? Install the skill? [y/N] "} {
			if !strings.Contains(stdout, want) {
				t.Errorf("rendered confirmation missing %q: %q", want, stdout)
			}
		}
		for _, want := range []string{"\n  • Cancelled. Nothing was installed.\n"} {
			if !strings.Contains(stderr, want) {
				t.Errorf("rendered refusal missing %q: %q", want, stderr)
			}
		}
		entries, err := os.ReadDir(home)
		if err != nil {
			t.Fatalf("read disposable home: %v", err)
		}
		if len(entries) != 0 {
			t.Error("default refusal wrote into the home directory")
		}
	})

	t.Run("replacement refusal", func(t *testing.T) {
		home := t.TempDir()
		t.Setenv("HOME", home)
		t.Setenv("ENVCTL_TUI", "always")
		t.Setenv("NO_COLOR", "1")
		shared := filepath.Join(home, ".agents", "skills", "envctl")
		writeBundledSkill(t, shared)
		if err := os.WriteFile(filepath.Join(shared, "SKILL.md"), []byte("different\n"), 0o644); err != nil {
			t.Fatalf("write differing skill: %v", err)
		}

		code, stdout, stderr := runCapture("skill", "--yes")
		if code != exitUsage || stdout != "" {
			t.Fatalf("replacement refusal: exit %d, stdout %q", code, stdout)
		}
		for _, want := range []string{"✦ ENVCTL / ERROR", "✗ Something else is already at ~/.agents/skills/envctl, so envctl installed", "--force"} {
			if !strings.Contains(stderr, want) {
				t.Errorf("rendered replacement refusal missing %q: %q", want, stderr)
			}
		}
	})

	t.Run("current outcome", func(t *testing.T) {
		home := t.TempDir()
		t.Setenv("HOME", home)
		t.Setenv("ENVCTL_TUI", "always")
		t.Setenv("NO_COLOR", "1")
		shared := filepath.Join(home, ".agents", "skills", "envctl")
		claude := filepath.Join(home, ".claude", "skills", "envctl")
		writeBundledSkill(t, shared)
		if err := os.MkdirAll(filepath.Dir(claude), 0o755); err != nil {
			t.Fatalf("create Claude parent: %v", err)
		}
		if err := os.Symlink(shared, claude); err != nil {
			t.Fatalf("create Claude link: %v", err)
		}

		code, stdout, stderr := runCapture("skill")
		if code != exitOK || stderr != "" {
			t.Fatalf("current outcome: exit %d, stderr %q", code, stderr)
		}
		wantScreen := "✦ ENVCTL / SKILL\n  Install the envctl skill, version " + envctlVersion + "\n\n⇩ Where it goes\n" +
			"  ~/.agents/skills/envctl   is already up to date\n  ~/.claude/skills/envctl   already links to the one above\n" +
			"  ✓ Nothing to do. The skill is already installed.\n"
		if stdout != wantScreen {
			t.Errorf("rendered current outcome =\n%s\nwant\n%s", stdout, wantScreen)
		}
	})

	t.Run("installation outcome", func(t *testing.T) {
		home := t.TempDir()
		t.Setenv("HOME", home)
		t.Setenv("ENVCTL_TUI", "always")
		t.Setenv("NO_COLOR", "1")

		code, stdout, stderr := runCapture("skill", "--yes")
		if code != exitOK || stderr != "" {
			t.Fatalf("installation outcome: exit %d, stderr %q", code, stderr)
		}
		wantScreen := "✦ ENVCTL / SKILL\n  Install the envctl skill, version " + envctlVersion + "\n  The skill is a page of instructions. It teaches your coding agent to use\n  envctl, and to work with your keys by name.\n\n⇩ Where it goes\n" +
			"  ~/.agents/skills/envctl   will be added\n  ~/.claude/skills/envctl   will link to the one above\n" +
			"  ✓ envctl installed the skill. 1 copy added, 1 link added.\n" + newSession
		if stdout != wantScreen {
			t.Errorf("rendered installation outcome =\n%s\nwant\n%s", stdout, wantScreen)
		}
	})
}

func TestAttendedSkillMixedAndPartialOutcomes(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	t.Run("mixed", func(t *testing.T) {
		home := t.TempDir()
		t.Setenv("HOME", home)
		shared := filepath.Join(home, ".agents", "skills", "envctl")
		writeBundledSkill(t, shared)
		code, stdout, stderr := runCapture("--tui", "skill", "--yes")
		if code != exitOK || stderr != "" || !strings.HasSuffix(stdout, "\n  ✓ envctl installed the skill. 1 copy already up to date, 1 link added.\n"+newSession) {
			t.Errorf("mixed result: exit %d, stdout %q, stderr %q", code, stdout, stderr)
		}
	})
	t.Run("later target fails", func(t *testing.T) {
		home := t.TempDir()
		t.Setenv("HOME", home)
		shared := filepath.Join(home, ".agents", "skills", "envctl")
		claude := filepath.Join(home, ".claude", "skills", "envctl")
		oldHook := skill.BeforeTargetRecheck
		skill.BeforeTargetRecheck = func(target skill.Target) error {
			if target.Path == claude {
				return errors.New("synthetic recheck failure")
			}
			return nil
		}
		t.Cleanup(func() { skill.BeforeTargetRecheck = oldHook })
		code, stdout, stderr := runCapture("--tui", "skill", "--yes")
		if code != exitSystem || !strings.HasSuffix(stdout, "\n  ⚠ envctl installed only a part of the skill. 1 copy added.\n") ||
			stderr != "  ✗ envctl could not look at ~/.claude/skills/envctl. Check that your account\n    can open it.\n" {
			t.Errorf("partial result: exit %d, stdout %q, stderr %q", code, stdout, stderr)
		}
		code, stdout, stderr = runCapture("--no-tui", "skill", "--yes")
		wantPlan := "source version: " + envctlVersion + "\ncurrent copy " + shared + "\ncreate symlink " + claude + " -> " + shared + "\n"
		if code != exitSystem || stdout != wantPlan || stderr != "envctl: cannot recheck skill target "+claude+"\n" {
			t.Errorf("plain failure: exit %d, stdout %q, stderr %q", code, stdout, stderr)
		}
	})
}

func TestPlainSkillBytes(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("ENVCTL_TUI", "always")
	shared := filepath.Join(home, ".agents", "skills", "envctl")
	claude := filepath.Join(home, ".claude", "skills", "envctl")

	code, stdout, stderr := runCapture("skill", "--print", "--no-tui")
	if code != exitOK || stdout != operator.Text || stderr != "" {
		t.Errorf("plain print: exit %d, stdout matches skill %v, stderr %q", code, stdout == operator.Text, stderr)
	}

	code, stdout, stderr = runCapture("skill", "--dry-run", "--no-tui")
	want := "source version: 0.8.0\n" +
		"create copy " + shared + "\n" +
		"create symlink " + claude + " -> " + shared + "\n"
	if code != exitOK || stdout != want || stderr != "" {
		t.Errorf("plain dry run: exit %d, stdout %q, stderr %q; want %q", code, stdout, stderr, want)
	}

	code, stdout, stderr = runCapture("skill", "--yes", "--no-tui")
	want = "source version: 0.8.0\n" +
		"create copy " + shared + "\n" +
		"create symlink " + claude + " -> " + shared + "\n" +
		"installed copy " + shared + "\n" +
		"installed symlink " + claude + " -> " + shared + "\n"
	if code != exitOK || stdout != want || stderr != "" {
		t.Errorf("plain installation: exit %d, stdout %q, stderr %q; want %q", code, stdout, stderr, want)
	}

	code, stdout, stderr = runCapture("skill", "--no-tui")
	want = "current copy " + shared + "\n" +
		"current symlink " + claude + " -> " + shared + "\n"
	if code != exitOK || stdout != want || stderr != "" {
		t.Errorf("plain current outcome: exit %d, stdout %q, stderr %q; want %q", code, stdout, stderr, want)
	}
}

func TestSkillDryRunRejectsIncompatibleOptions(t *testing.T) {
	for _, args := range [][]string{
		{"--dry-run", "--yes"},
		{"--dry-run", "--force"},
		{"--dry-run", "--agent"},
		{"--dry-run", "--agent", "bogus"},
		{"--dry-run", "--agent", "agents", "extra"},
	} {
		code, stdout, stderr := runCapture(append([]string{"skill"}, args...)...)
		if code != exitUsage {
			t.Errorf("%v: exit code = %d, want %d", args, code, exitUsage)
		}
		if stdout != "" {
			t.Errorf("%v: expected empty stdout, got %q", args, stdout)
		}
		if !strings.Contains(stderr, "envctl skill --dry-run") {
			t.Errorf("%v: stderr missing a correct dry-run example, got %q", args, stderr)
		}
	}
}

func TestSkillDryRunReportsCurrentCopyAndSymlink(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	shared := filepath.Join(home, ".agents", "skills", "envctl")
	claude := filepath.Join(home, ".claude", "skills", "envctl")
	writeBundledSkill(t, shared)
	if err := os.MkdirAll(filepath.Dir(claude), 0o755); err != nil {
		t.Fatalf("create Claude parent: %v", err)
	}
	if err := os.Symlink(shared, claude); err != nil {
		t.Fatalf("create Claude link: %v", err)
	}

	code, stdout, stderr := runCapture("skill", "--dry-run")
	if code != exitOK {
		t.Fatalf("exit code = %d, want %d (stderr %q)", code, exitOK, stderr)
	}
	want := "source version: 0.8.0\n" +
		"current copy " + shared + "\n" +
		"current symlink " + claude + " -> " + shared + "\n"
	if stdout != want {
		t.Errorf("dry-run output:\n%s\nwant:\n%s", stdout, want)
	}
	if stderr != "" {
		t.Fatalf("expected empty stderr, got %q", stderr)
	}
}

func TestSkillDryRunAgentSelection(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	shared := filepath.Join(home, ".agents", "skills", "envctl")
	claude := filepath.Join(home, ".claude", "skills", "envctl")
	for _, tc := range []struct {
		agent string
		want  string
	}{
		{"agents", "create copy " + shared + "\n"},
		{"claude", "create copy " + claude + "\n"},
	} {
		code, stdout, stderr := runCapture("skill", "--dry-run", "--agent", tc.agent)
		if code != exitOK {
			t.Errorf("--agent %s: exit code = %d, want %d (stderr %q)", tc.agent, code, exitOK, stderr)
			continue
		}
		if stderr != "" {
			t.Errorf("--agent %s: expected empty stderr, got %q", tc.agent, stderr)
		}
		if want := "source version: 0.8.0\n" + tc.want; stdout != want {
			t.Errorf("--agent %s: dry-run output:\n%s\nwant:\n%s", tc.agent, stdout, want)
		}
	}
}

func TestSkillInstallDeclinedConfirmationWritesNothing(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	oldInput := skillInput
	skillInput = strings.NewReader("n\n")
	t.Cleanup(func() { skillInput = oldInput })

	code, stdout, stderr := runCapture("skill")
	if code != exitUsage {
		t.Fatalf("exit code = %d, want %d", code, exitUsage)
	}
	if !strings.Contains(stdout, "[y/N]") {
		t.Errorf("confirmation prompt missing from stdout %q", stdout)
	}
	if !strings.Contains(stderr, "cancelled") {
		t.Errorf("declined confirmation must report cancellation, got %q", stderr)
	}
	entries, err := os.ReadDir(home)
	if err != nil {
		t.Fatalf("read disposable home: %v", err)
	}
	if len(entries) != 0 {
		t.Error("declined confirmation wrote into the home directory")
	}
}

func TestSkillInstallForceStillRequiresConfirmation(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	shared := filepath.Join(home, ".agents", "skills", "envctl")
	writeBundledSkill(t, shared)
	differing := []byte("keep until replacement is confirmed\n")
	if err := os.WriteFile(filepath.Join(shared, "SKILL.md"), differing, 0o644); err != nil {
		t.Fatalf("write differing skill: %v", err)
	}
	oldInput := skillInput
	skillInput = strings.NewReader("no\n")
	t.Cleanup(func() { skillInput = oldInput })

	code, stdout, _ := runCapture("skill", "--force")
	if code != exitUsage {
		t.Fatalf("exit code = %d, want %d", code, exitUsage)
	}
	if !strings.Contains(stdout, "[y/N]") {
		t.Errorf("--force bypassed confirmation; stdout %q", stdout)
	}
	content, err := os.ReadFile(filepath.Join(shared, "SKILL.md"))
	if err != nil {
		t.Fatalf("read differing skill: %v", err)
	}
	if string(content) != string(differing) {
		t.Error("declined forced installation replaced the target")
	}
}

func TestSkillInstallConfirmedForceReplacesEveryDifferingTarget(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	shared := filepath.Join(home, ".agents", "skills", "envctl")
	claude := filepath.Join(home, ".claude", "skills", "envctl")
	writeBundledSkill(t, shared)
	if err := os.WriteFile(filepath.Join(shared, "SKILL.md"), []byte("old shared\n"), 0o644); err != nil {
		t.Fatalf("write old shared skill: %v", err)
	}
	if err := os.MkdirAll(filepath.Dir(claude), 0o755); err != nil {
		t.Fatalf("create Claude parent: %v", err)
	}
	if err := os.Symlink(filepath.Join(home, "old-claude"), claude); err != nil {
		t.Fatalf("create old Claude link: %v", err)
	}

	code, _, stderr := runCapture("skill", "--yes")
	if code != exitUsage {
		t.Fatalf("refusal exit code = %d, want %d", code, exitUsage)
	}
	for _, path := range []string{shared, claude} {
		if !strings.Contains(stderr, path) {
			t.Errorf("refusal does not name differing target %s: %q", path, stderr)
		}
	}
	oldInput := skillInput
	skillInput = strings.NewReader("yes\n")
	t.Cleanup(func() { skillInput = oldInput })
	code, _, stderr = runCapture("skill", "--force")
	if code != exitOK {
		t.Fatalf("confirmed force exit code = %d, want %d (stderr %q)", code, exitOK, stderr)
	}
	content, err := os.ReadFile(filepath.Join(shared, "SKILL.md"))
	if err != nil {
		t.Fatalf("read replaced skill: %v", err)
	}
	if string(content) != operator.Text {
		t.Error("confirmed force did not replace the shared copy")
	}
	linkTo, err := os.Readlink(claude)
	if err != nil {
		t.Fatalf("read replaced Claude link: %v", err)
	}
	if linkTo != shared {
		t.Errorf("replaced Claude link = %q, want %q", linkTo, shared)
	}
}

func TestSkillInstallCurrentTargetsDoNotPromptOrRewrite(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	if code, _, stderr := runCapture("skill", "--yes"); code != exitOK {
		t.Fatalf("initial installation exit code = %d (stderr %q)", code, stderr)
	}
	shared := filepath.Join(home, ".agents", "skills", "envctl")
	claude := filepath.Join(home, ".claude", "skills", "envctl")
	before, err := os.Stat(filepath.Join(shared, "SKILL.md"))
	if err != nil {
		t.Fatalf("stat installed skill: %v", err)
	}
	oldInput := skillInput
	skillInput = strings.NewReader("")
	t.Cleanup(func() { skillInput = oldInput })

	code, stdout, stderr := runCapture("skill")
	if code != exitOK {
		t.Fatalf("current installation exit code = %d, want %d (stderr %q)", code, exitOK, stderr)
	}
	want := "current copy " + shared + "\n" +
		"current symlink " + claude + " -> " + shared + "\n"
	if stdout != want {
		t.Errorf("current output:\n%s\nwant:\n%s", stdout, want)
	}
	after, err := os.Stat(filepath.Join(shared, "SKILL.md"))
	if err != nil {
		t.Fatalf("stat current skill: %v", err)
	}
	if !before.ModTime().Equal(after.ModTime()) {
		t.Error("current installation rewrote SKILL.md")
	}
}

func TestSkillInstallAgentSelectionWritesOnlySelectedCopy(t *testing.T) {
	for _, agent := range []string{"agents", "claude"} {
		t.Run(agent, func(t *testing.T) {
			home := t.TempDir()
			t.Setenv("HOME", home)
			shared := filepath.Join(home, ".agents", "skills", "envctl")
			claude := filepath.Join(home, ".claude", "skills", "envctl")
			code, _, stderr := runCapture("skill", "--agent", agent, "--yes")
			if code != exitOK {
				t.Fatalf("exit code = %d, want %d (stderr %q)", code, exitOK, stderr)
			}
			selected, other := shared, claude
			if agent == "claude" {
				selected, other = claude, shared
			}
			content, err := os.ReadFile(filepath.Join(selected, "SKILL.md"))
			if err != nil {
				t.Fatalf("read selected copy: %v", err)
			}
			if string(content) != operator.Text {
				t.Error("selected copy differs from the bundled skill")
			}
			info, err := os.Lstat(selected)
			if err != nil {
				t.Fatalf("stat selected copy: %v", err)
			}
			if !info.IsDir() {
				t.Error("selected target is not a real copy")
			}
			if _, err := os.Lstat(other); !os.IsNotExist(err) {
				t.Error("installation wrote the unselected target")
			}
		})
	}
}

func TestSkillInstallTargetChangeRequiresFreshPlan(t *testing.T) {
	tests := []struct {
		name           string
		initial        string
		changed        string
		force          bool
		defaultTargets bool
	}{
		{name: "foreign target appears under create plan", changed: "foreign after planning\n", force: true},
		{name: "matching target appears under create plan", changed: operator.Text},
		{name: "current target becomes foreign", initial: operator.Text, changed: "foreign after planning\n", force: true, defaultTargets: true},
		{name: "current target disappears", initial: operator.Text, defaultTargets: true},
		{name: "foreign target changes under replacement plan", initial: "old foreign\n", changed: "new foreign\n", force: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			home := t.TempDir()
			t.Setenv("HOME", home)
			shared := filepath.Join(home, ".agents", "skills", "envctl")
			if tc.initial != "" {
				writeBundledSkill(t, shared)
				if err := os.WriteFile(filepath.Join(shared, "SKILL.md"), []byte(tc.initial), 0o644); err != nil {
					t.Fatalf("write initial target: %v", err)
				}
			}
			oldHook := skill.BeforeTargetRecheck
			skill.BeforeTargetRecheck = func(skill.Target) error {
				if tc.initial == operator.Text && tc.changed == "" {
					return os.RemoveAll(shared)
				}
				writeBundledSkill(t, shared)
				return os.WriteFile(filepath.Join(shared, "SKILL.md"), []byte(tc.changed), 0o644)
			}
			t.Cleanup(func() { skill.BeforeTargetRecheck = oldHook })
			args := []string{"skill", "--agent", "agents", "--yes"}
			if tc.defaultTargets {
				args = []string{"skill", "--yes"}
			}
			if tc.force {
				args = append(args, "--force")
			}
			code, _, stderr := runCapture(args...)
			if code != exitUsage {
				t.Fatalf("exit code = %d, want %d (stderr %q)", code, exitUsage, stderr)
			}
			for _, want := range []string{"changed since the installation plan", "fresh plan"} {
				if !strings.Contains(stderr, want) {
					t.Errorf("refusal missing %q: %q", want, stderr)
				}
			}
			if tc.force && !strings.Contains(stderr, "--force") {
				t.Errorf("foreign-target refusal does not mention fresh force approval: %q", stderr)
			}
			if tc.changed == "" {
				if _, err := os.Lstat(shared); !os.IsNotExist(err) {
					t.Error("stale current plan recreated a removed target")
				}
				return
			}
			content, err := os.ReadFile(filepath.Join(shared, "SKILL.md"))
			if err != nil {
				t.Fatalf("read changed target: %v", err)
			}
			if string(content) != tc.changed {
				t.Error("stale plan replaced the changed target")
			}
		})
	}
}

func TestSkillInstallRollbackFailurePreservesPriorTarget(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	shared := filepath.Join(home, ".agents", "skills", "envctl")
	writeBundledSkill(t, shared)
	prior := []byte("only prior copy\n")
	if err := os.WriteFile(filepath.Join(shared, "SKILL.md"), prior, 0o644); err != nil {
		t.Fatalf("write prior target: %v", err)
	}
	oldRename := skill.Rename
	skill.Rename = func(oldPath, newPath string) error {
		if newPath == shared {
			return errors.New("injected replacement or rollback failure")
		}
		return os.Rename(oldPath, newPath)
	}
	t.Cleanup(func() { skill.Rename = oldRename })

	code, _, stderr := runCapture("skill", "--agent", "agents", "--yes", "--force")
	if code != exitSystem {
		t.Fatalf("exit code = %d, want %d (stderr %q)", code, exitSystem, stderr)
	}
	staging, err := filepath.Glob(filepath.Join(filepath.Dir(shared), ".envctl-install-*"))
	if err != nil || len(staging) != 1 {
		t.Fatalf("recoverable staging directories = %v, want one (error %v)", staging, err)
	}
	previous := filepath.Join(staging[0], "previous", "SKILL.md")
	content, err := os.ReadFile(previous)
	if err != nil || string(content) != string(prior) {
		t.Errorf("prior target is not recoverable at %s (read error %v)", previous, err)
	}
	for _, want := range []string{"rollback failed", filepath.Dir(previous)} {
		if !strings.Contains(stderr, want) {
			t.Errorf("failure does not name rollback and recovery location %q: %q", want, stderr)
		}
	}
}

func TestSkillInstallRollbackSuccessRestoresPriorTarget(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	shared := filepath.Join(home, ".agents", "skills", "envctl")
	writeBundledSkill(t, shared)
	prior := []byte("restore this prior copy\n")
	if err := os.WriteFile(filepath.Join(shared, "SKILL.md"), prior, 0o644); err != nil {
		t.Fatalf("write prior target: %v", err)
	}
	oldRename := skill.Rename
	skill.Rename = func(oldPath, newPath string) error {
		if newPath == shared && filepath.Base(oldPath) == "target" {
			return errors.New("injected replacement failure")
		}
		return os.Rename(oldPath, newPath)
	}
	t.Cleanup(func() { skill.Rename = oldRename })

	code, _, stderr := runCapture("skill", "--agent", "agents", "--yes", "--force")
	if code != exitSystem {
		t.Fatalf("exit code = %d, want %d (stderr %q)", code, exitSystem, stderr)
	}
	content, err := os.ReadFile(filepath.Join(shared, "SKILL.md"))
	if err != nil || string(content) != string(prior) {
		t.Errorf("prior target was not restored (read error %v)", err)
	}
	if !strings.Contains(stderr, "prior target restored at "+shared) {
		t.Errorf("failure does not name the restored target: %q", stderr)
	}
	staging, err := filepath.Glob(filepath.Join(filepath.Dir(shared), ".envctl-install-*"))
	if err != nil || len(staging) != 0 {
		t.Errorf("successful rollback left staging directories %v (error %v)", staging, err)
	}
}

func TestSkillInstallReplacementCleanupFailureIsNotSuccess(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	shared := filepath.Join(home, ".agents", "skills", "envctl")
	writeBundledSkill(t, shared)
	prior := []byte("prior copy retained on cleanup failure\n")
	if err := os.WriteFile(filepath.Join(shared, "SKILL.md"), prior, 0o644); err != nil {
		t.Fatalf("write prior target: %v", err)
	}
	oldRemoveAll := skill.RemoveAll
	skill.RemoveAll = func(string) error { return errors.New("injected cleanup failure") }
	t.Cleanup(func() { skill.RemoveAll = oldRemoveAll })

	code, stdout, stderr := runCapture("skill", "--agent", "agents", "--yes", "--force")
	if code != exitSystem {
		t.Fatalf("exit code = %d, want %d (stderr %q)", code, exitSystem, stderr)
	}
	if strings.Contains(stdout, "installed copy") {
		t.Errorf("cleanup failure printed a successful installation receipt: %q", stdout)
	}
	staging, err := filepath.Glob(filepath.Join(filepath.Dir(shared), ".envctl-install-*"))
	if err != nil || len(staging) != 1 {
		t.Fatalf("retained staging directories = %v, want one (error %v)", staging, err)
	}
	previous := filepath.Join(staging[0], "previous", "SKILL.md")
	content, err := os.ReadFile(previous)
	if err != nil || string(content) != string(prior) {
		t.Errorf("prior target is not recoverable at %s (read error %v)", previous, err)
	}
	for _, want := range []string{"cleanup failed", filepath.Dir(previous)} {
		if !strings.Contains(stderr, want) {
			t.Errorf("cleanup failure missing %q: %q", want, stderr)
		}
	}
	content, err = os.ReadFile(filepath.Join(shared, "SKILL.md"))
	if err != nil || string(content) != operator.Text {
		t.Errorf("staged target was not atomically installed (read error %v)", err)
	}
}

func TestSkillInstallFailureExitsSystem(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	if err := os.WriteFile(filepath.Join(home, ".agents"), []byte("blocks the target parent\n"), 0o644); err != nil {
		t.Fatalf("write blocking parent: %v", err)
	}
	code, _, _ := runCapture("skill", "--agent", "agents", "--yes")
	if code != exitSystem {
		t.Errorf("exit code = %d, want %d", code, exitSystem)
	}
}

func TestSkillInstallRefusesBeforeAnyTargetWrite(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	shared := filepath.Join(home, ".agents", "skills", "envctl")
	claude := filepath.Join(home, ".claude", "skills", "envctl")
	writeBundledSkill(t, shared)
	differing := []byte("keep this differing installation\n")
	if err := os.WriteFile(filepath.Join(shared, "SKILL.md"), differing, 0o644); err != nil {
		t.Fatalf("write differing skill: %v", err)
	}

	code, stdout, stderr := runCapture("skill", "--yes")
	if code != exitUsage {
		t.Fatalf("exit code = %d, want %d", code, exitUsage)
	}
	if stdout != "" {
		t.Fatalf("expected empty stdout, got %q", stdout)
	}
	for _, required := range []string{shared, "--force"} {
		if !strings.Contains(stderr, required) {
			t.Errorf("refusal missing %q, got %q", required, stderr)
		}
	}
	content, err := os.ReadFile(filepath.Join(shared, "SKILL.md"))
	if err != nil {
		t.Fatalf("read differing skill: %v", err)
	}
	if string(content) != string(differing) {
		t.Error("refusal replaced the differing target")
	}
	if _, err := os.Lstat(claude); !os.IsNotExist(err) {
		t.Error("refusal created the other target before checking all targets")
	}
}

func TestSkillInstallYesCreatesDefaultCopyAndSymlink(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	shared := filepath.Join(home, ".agents", "skills", "envctl")
	claude := filepath.Join(home, ".claude", "skills", "envctl")

	code, stdout, stderr := runCapture("skill", "--yes")
	if code != exitOK {
		t.Fatalf("exit code = %d, want %d (stderr %q)", code, exitOK, stderr)
	}
	if stderr != "" {
		t.Fatalf("expected empty stderr, got %q", stderr)
	}
	for _, required := range []string{
		"source version: 0.8.0\n",
		"installed copy " + shared + "\n",
		"installed symlink " + claude + " -> " + shared + "\n",
	} {
		if !strings.Contains(stdout, required) {
			t.Errorf("installation output missing %q; got:\n%s", required, stdout)
		}
	}
	content, err := os.ReadFile(filepath.Join(shared, "SKILL.md"))
	if err != nil {
		t.Fatalf("read installed skill: %v", err)
	}
	if string(content) != operator.Text {
		t.Error("installed copy differs from the bundled skill")
	}
	linkTo, err := os.Readlink(claude)
	if err != nil {
		t.Fatalf("read installed Claude link: %v", err)
	}
	if linkTo != shared {
		t.Errorf("Claude link = %q, want %q", linkTo, shared)
	}
}

func TestSkillDryRunDefaultTargetsCreateWithoutWrites(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	shared := filepath.Join(home, ".agents", "skills", "envctl")
	claude := filepath.Join(home, ".claude", "skills", "envctl")

	code, stdout, stderr := runCapture("skill", "--dry-run")
	if code != exitOK {
		t.Fatalf("exit code = %d, want %d (stderr %q)", code, exitOK, stderr)
	}
	if stderr != "" {
		t.Fatalf("expected empty stderr, got %q", stderr)
	}
	want := "source version: 0.8.0\n" +
		"create copy " + shared + "\n" +
		"create symlink " + claude + " -> " + shared + "\n"
	if stdout != want {
		t.Errorf("dry-run output:\n%s\nwant:\n%s", stdout, want)
	}
	entries, err := os.ReadDir(home)
	if err != nil {
		t.Fatalf("read disposable home: %v", err)
	}
	if len(entries) != 0 {
		t.Error("skill --dry-run wrote into the home directory")
	}
}

func TestSkillHelpDocumentsPrintPreviewAndInstallation(t *testing.T) {
	code, stdout, stderr := runCapture("skill", "--help")
	if code != exitOK {
		t.Fatalf("exit code = %d, want %d (stderr %q)", code, exitOK, stderr)
	}
	if stderr != "" {
		t.Fatalf("expected empty stderr, got %q", stderr)
	}
	for _, required := range []string{
		"Usage:",
		"envctl skill --print",
		"envctl skill --dry-run [--agent agents|claude]",
		"envctl skill [--agent agents|claude] [--yes] [--force]",
		"create", "current", "would_replace", "installed",
		"--force", "--yes", "Exit codes:", "Examples:",
		"0   success", "1   usage", "2   system", "3   reserved",
	} {
		if !strings.Contains(stdout, required) {
			t.Errorf("skill help missing %q", required)
		}
	}
}

func TestSkillPrintRejectsIncompatibleOptions(t *testing.T) {
	for _, args := range [][]string{
		{"--print", "--dry-run"},
		{"--print", "--yes"},
		{"--print", "--force"},
		{"--print", "--agent", "agents"},
		{"--print", "extra"},
	} {
		code, stdout, stderr := runCapture(append([]string{"skill"}, args...)...)
		if code != exitUsage {
			t.Errorf("%v: exit code = %d, want %d", args, code, exitUsage)
		}
		if stdout != "" {
			t.Errorf("%v: expected empty stdout, got %q", args, stdout)
		}
		if !strings.Contains(stderr, "envctl skill --print") {
			t.Errorf("%v: stderr missing a correct print example, got %q", args, stderr)
		}
	}
}

func TestSkillPrintWritesOnlyBundledNamesOnlySkill(t *testing.T) {
	if envctlVersion != "0.8.0" {
		t.Fatalf("compiled version = %q, want 0.8.0", envctlVersion)
	}
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("ENVCTL_DIR", filepath.Join(t.TempDir(), "state"))

	code, stdout, stderr := runCapture("skill", "--print")
	if code != exitOK {
		t.Fatalf("exit code = %d, want %d (stderr %q)", code, exitOK, stderr)
	}
	if stderr != "" {
		t.Fatalf("expected empty stderr, got %q", stderr)
	}
	want, err := os.ReadFile(filepath.Join("operator-skill", "SKILL.md"))
	if err != nil {
		t.Fatalf("read bundled skill fixture: %v", err)
	}
	if stdout != string(want) {
		t.Error("skill --print must write exactly the bundled SKILL.md and nothing else")
	}
	for _, required := range []string{
		"metadata:\n  envctl-version: 0.8.0\n",
		"envctl list",
		"envctl ask API_TOKEN",
		"envctl ask API_TOKEN --hide",
		"envctl --no-interaction hide API_TOKEN",
		"envctl --no-interaction unhide API_TOKEN",
		"envctl --no-interaction remove API_TOKEN --yes",
		"API_TOKEN set",
		"API_TOKEN rotated",
		"do not poll",
		"envctl run --only API_TOKEN -- ./my-command",
		"envctl set API_TOKEN --hide",
		"envctl peek API_TOKEN",
		"envctl export --only API_TOKEN",
		"Never request, capture, print, inspect, or transmit credential values or redacted fragments.",
	} {
		if !strings.Contains(stdout, required) {
			t.Errorf("printed skill missing %q", required)
		}
	}
	for _, forbidden := range []string{"envctl wait"} {
		if strings.Contains(stdout, forbidden) {
			t.Errorf("printed skill advertises forbidden workflow %q", forbidden)
		}
	}
	entries, err := os.ReadDir(home)
	if err != nil {
		t.Fatalf("read disposable home: %v", err)
	}
	if len(entries) != 0 {
		t.Error("skill --print wrote into the home directory")
	}
}

func writeBundledSkill(t *testing.T, target string) {
	t.Helper()
	if err := os.MkdirAll(target, 0o755); err != nil {
		t.Fatalf("create skill target: %v", err)
	}
	content, err := os.ReadFile(filepath.Join("operator-skill", "SKILL.md"))
	if err != nil {
		t.Fatalf("read bundled skill fixture: %v", err)
	}
	if err := os.WriteFile(filepath.Join(target, "SKILL.md"), content, 0o644); err != nil {
		t.Fatalf("write skill fixture: %v", err)
	}
}

// A relative link that resolves to the installed copy, as `npx skills` makes it, is current; a
// relative link that resolves elsewhere is still replaced.
func TestSkillDryRunRelativeSymlink(t *testing.T) {
	for _, tc := range []struct {
		name, link, want string
		hop              bool // the link passes through an intermediate symlink
	}{
		{"to the installed copy", "../../.agents/skills/envctl", "current symlink ", false},
		{"elsewhere", "../../.agents/skills/other", "would_replace symlink ", false},
		{"through a chain to the installed copy", "../../hop/envctl", "current symlink ", true},
		{"text naming the copy but landing elsewhere", "../../hop/../.agents/skills/envctl", "would_replace symlink ", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			home := t.TempDir()
			t.Setenv("HOME", home)
			shared := filepath.Join(home, ".agents", "skills", "envctl")
			claude := filepath.Join(home, ".claude", "skills", "envctl")
			writeBundledSkill(t, shared)
			if err := os.MkdirAll(filepath.Dir(claude), 0o755); err != nil {
				t.Fatal(err)
			}
			if tc.hop {
				// home/hop/envctl -> the installed copy; home/hop/.. lands in a foreign tree whose
				// .agents/skills/envctl is not the installed copy.
				foreign := filepath.Join(t.TempDir(), "foreign")
				writeBundledSkill(t, filepath.Join(foreign, ".agents", "skills", "envctl"))
				if err := os.MkdirAll(filepath.Join(foreign, "inner"), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.Symlink(filepath.Join(foreign, "inner"), filepath.Join(home, "hop")); err != nil {
					t.Fatal(err)
				}
				if err := os.Symlink(shared, filepath.Join(foreign, "inner", "envctl")); err != nil {
					t.Fatal(err)
				}
			}
			if err := os.Symlink(tc.link, claude); err != nil {
				t.Fatal(err)
			}
			code, stdout, stderr := runCapture("skill", "--dry-run")
			if code != exitOK || !strings.Contains(stdout, tc.want+claude+" -> "+shared+"\n") || stderr != "" {
				t.Errorf("relative link %s: exit %d, stdout %q, stderr %q", tc.name, code, stdout, stderr)
			}
		})
	}
}

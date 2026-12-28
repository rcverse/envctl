//go:build acceptance

package cli

import (
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"github.com/rcverse/envctl/internal/exit"
	"github.com/rcverse/envctl/internal/skill"
	"github.com/rcverse/envctl/internal/store"
	"github.com/rcverse/envctl/operator-skill"
)

// Acceptance-build test plumbing, compiled only with -tags=acceptance and
// never part of the shipped binary. It carries no secret
// material: ENVCTL_TEST_LAUNCHER=synthetic swaps the desktop terminal for
// a headless run of the real entry script, with the acceptance process's
// own stdin standing in for keystrokes and ENVCTL_TEST_TRANSCRIPT naming
// an optional window transcript for prompt and leak checks. Synthetic-only
// controls select a silent window, synchronous completion or a short timeout.
// ENVCTL_TEST_SECURITY points the store at a stub security tool so the
// suite can inject Keychain failures the real tool will not produce on demand.
func init() {
	newEntryLauncher = func() Launcher {
		if os.Getenv("ENVCTL_TEST_LAUNCHER") == "synthetic" {
			return syntheticAcceptanceLauncher{}
		}
		return newMacLauncher()
	}
	if path := os.Getenv("ENVCTL_TEST_SECURITY"); path != "" {
		store.SecurityPath = path
	}
	if raw := os.Getenv("ENVCTL_TEST_ENTRY_TIMEOUT"); raw != "" {
		timeout, err := time.ParseDuration(raw)
		if err != nil {
			panic("invalid ENVCTL_TEST_ENTRY_TIMEOUT")
		}
		entryTimeout = timeout
	}
	if raw := os.Getenv("ENVCTL_TEST_BACKUP_TIME"); raw != "" {
		created, err := time.Parse(time.RFC3339, raw)
		if err != nil {
			panic("invalid ENVCTL_TEST_BACKUP_TIME")
		}
		backupNow = func() time.Time { return created }
	}
	if raw := os.Getenv("ENVCTL_TEST_ARCHIVE_PROMPT_TIMEOUT"); raw != "" {
		timeout, err := time.ParseDuration(raw)
		if err != nil {
			panic("invalid ENVCTL_TEST_ARCHIVE_PROMPT_TIMEOUT")
		}
		backupPromptTimeout = timeout
		loadPromptTimeout = timeout
		migrateTimeout = timeout
	}
	if home := os.Getenv("ENVCTL_TEST_DOCTOR_HOME"); home != "" {
		doctorUserHomeDir = func() (string, error) { return home, nil }
		migrateHome = doctorUserHomeDir
	}
	installSkillAcceptanceHooks()
}

func installSkillAcceptanceHooks() {
	if os.Getenv("ENVCTL_TEST_SKILL_CLEANUP_FAILURE") == "1" {
		skill.RemoveAll = func(string) error { return errors.New("synthetic skill cleanup failure") }
	}
	target := os.Getenv("ENVCTL_TEST_SKILL_TARGET")
	if target == "" {
		return
	}
	if change := os.Getenv("ENVCTL_TEST_SKILL_TARGET_CHANGE"); change != "" {
		changed := false
		skill.BeforeTargetRecheck = func(candidate skill.Target) error {
			if changed || candidate.Path != target {
				return nil
			}
			changed = true
			if change == "remove" {
				return os.RemoveAll(target)
			}
			if err := os.MkdirAll(target, 0o755); err != nil {
				return err
			}
			content := []byte("synthetic foreign target\n")
			if change == "current" {
				content = []byte(operator.Text)
			}
			return os.WriteFile(filepath.Join(target, "SKILL.md"), content, 0o644)
		}
	}
	failure := os.Getenv("ENVCTL_TEST_SKILL_RENAME_FAILURE")
	if failure == "" {
		return
	}
	skill.Rename = func(oldPath, newPath string) error {
		if newPath == target {
			base := filepath.Base(oldPath)
			if base == "target" && (failure == "replacement" || failure == "rollback") {
				return errors.New("synthetic skill replacement failure")
			}
			if base == "previous" && failure == "rollback" {
				return errors.New("synthetic skill rollback failure")
			}
		}
		return os.Rename(oldPath, newPath)
	}
}

// syntheticAcceptanceLauncher is the binary-level form of the in-package
// synthetic launcher: it runs the real entry script headlessly instead of
// opening a desktop window.
type syntheticAcceptanceLauncher struct{}

// Launch starts the entry script with the caller's stdin as the window's
// keystrokes and normally returns immediately, as the production launcher
// does. The boundary test waits for the completed script instead. The
// transcript captures window output only; the value travels through the
// in-memory socket, never through this file.
func (syntheticAcceptanceLauncher) Launch(script string) error {
	if os.Getenv("ENVCTL_TEST_ENTRY_SILENT") == "1" {
		return nil
	}
	cmd := exec.Command("/bin/zsh", script)
	cmd.Stdin = os.Stdin
	if os.Getenv("ENVCTL_TEST_ENTRY_OWN_TERMINAL") == "1" {
		cmd.Stdin = os.NewFile(3, "window") // a real window never shares the terminal that envctl holds and empties
	}
	out := io.Writer(io.Discard)
	var f *os.File
	if path := os.Getenv("ENVCTL_TEST_TRANSCRIPT"); path != "" {
		var err error
		f, err = os.Create(path)
		if err != nil {
			return exit.New(exitSystem, "cannot open the acceptance transcript")
		}
		out = f
	}
	cmd.Stdout = out
	cmd.Stderr = out
	run := func() {
		cmd.Run()
		if f != nil {
			f.Close()
		}
	}
	if wait := os.Getenv("ENVCTL_TEST_ENTRY_WAIT"); wait != "" {
		run()
		delay, err := time.ParseDuration(wait)
		if err != nil {
			return exit.New(exitSystem, "invalid ENVCTL_TEST_ENTRY_WAIT")
		}
		time.Sleep(delay)
	} else {
		go run()
	}
	return nil
}

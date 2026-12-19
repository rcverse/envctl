package cli

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func fixtureGitCommand(t *testing.T, directory string, args ...string) *exec.Cmd {
	t.Helper()
	command := exec.Command("git", args...)
	command.Dir = directory
	command.Env = append(os.Environ(),
		"GIT_CONFIG_GLOBAL="+os.DevNull,
		"GIT_CONFIG_NOSYSTEM=1",
		"GIT_AUTHOR_NAME=Clean Test",
		"GIT_AUTHOR_EMAIL=clean@example.invalid",
		"GIT_COMMITTER_NAME=Clean Test",
		"GIT_COMMITTER_EMAIL=clean@example.invalid",
	)
	return command
}

func makeCleanMigrationSource(t *testing.T) string {
	t.Helper()
	source := filepath.Join(t.TempDir(), "source")
	paths := publicFileManifest(t)
	for _, path := range paths {
		content, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("read clean source fixture %s: %v", path, err)
		}
		target := filepath.Join(source, path)
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			t.Fatal(err)
		}
		info, err := os.Stat(path)
		if err != nil {
			t.Fatalf("inspect clean source fixture %s: %v", path, err)
		}
		if err := os.WriteFile(target, content, info.Mode().Perm()); err != nil {
			t.Fatal(err)
		}
	}
	if output, err := fixtureGitCommand(t, source, "init", "-b", "main").CombinedOutput(); err != nil {
		t.Fatalf("initialise source: %v\n%s", err, output)
	}
	if output, err := fixtureGitCommand(t, source, append([]string{"add", "--"}, paths...)...).CombinedOutput(); err != nil {
		t.Fatalf("stage source: %v\n%s", err, output)
	}
	if output, err := fixtureGitCommand(t, source, "commit", "-m", "Synthetic source").CombinedOutput(); err != nil {
		t.Fatalf("commit source: %v\n%s", err, output)
	}
	return source
}

// CLI integration tests exercise the module entry point and repository fixtures.
func init() {
	// Re-executed test helpers inherit the module root from their parent.
	if _, err := os.Stat("go.mod"); err == nil {
		return
	}
	if err := os.Chdir("../.."); err != nil {
		panic(err)
	}
}

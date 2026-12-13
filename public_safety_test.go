package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func publicScanPatterns() map[string]*regexp.Regexp {
	privatePath := regexp.MustCompile(`/` + `Users` + `/[^/\s]+|/` + `home` + `/[^/\s]+|[A-Za-z]:\\` + `Users` + `\\`)
	return map[string]*regexp.Regexp{
		"private-machine path":  privatePath,
		"private key material":  regexp.MustCompile(`AGE-SECRET-` + `KEY-[A-Z0-9]{40,}|BEGIN [A-Z ]*PRIVATE KEY-----[\r\n]+[A-Za-z0-9+/=]{40,}`),
		"common token material": regexp.MustCompile(`sk-[A-Za-z0-9_-]{16,}`),
	}
}

func scanPublicContent(content []byte) []string {
	var classes []string
	for class, pattern := range publicScanPatterns() {
		if pattern.Match(content) {
			classes = append(classes, class)
		}
	}
	return classes
}

func privateSourcePath(path string) bool {
	for _, prefix := range []string{"deltas/", "docs/archive/", "internal/cleanrepository/", "internal/publicsafety/"} {
		if strings.HasPrefix(path, prefix) {
			return true
		}
	}
	for _, private := range []string{"docs/history-audit.md", "history_audit_test.go", "migration_test.go", "private_safety_test.go"} {
		if path == private {
			return true
		}
	}
	return false
}

func readPublicManifest(t *testing.T, root string) []string {
	t.Helper()
	content, err := os.ReadFile(filepath.Join(root, "public-files.txt"))
	if err != nil {
		t.Fatalf("read public file manifest: %v", err)
	}
	return strings.Split(strings.TrimSpace(string(content)), "\n")
}

func publicFileManifest(t *testing.T) []string {
	t.Helper()
	return readPublicManifest(t, ".")
}

func repositoryFiles(t *testing.T, root string) []string {
	t.Helper()
	command := exec.Command("git", "ls-files", "--cached", "--others", "--exclude-standard", "-z")
	command.Dir = root
	output, err := command.Output()
	if err != nil {
		t.Fatalf("list tracked files: %v", err)
	}
	var files []string
	for _, path := range strings.Split(string(output), "\x00") {
		if path != "" {
			files = append(files, path)
		}
	}
	return files
}

// privateArchiveRoot is the root commit of the private development archive, whose delta and
// archive records stay private. Only a repository whose history has that single root treats them as
// private-only. Every other repository, including the clean working repository and any history merged
// with the archive, classifies and scans every file.
const privateArchiveRoot = "4b6e5089dc1498d66b800d592b591dbacf9805c9"

func privateArchiveHistory(roots []string) bool {
	return len(roots) == 1 && roots[0] == privateArchiveRoot
}

func privateOnlyPaths(t *testing.T, root string) func(string) bool {
	t.Helper()
	command := exec.Command("git", "rev-list", "--max-parents=0", "HEAD")
	command.Dir = root
	output, err := command.Output()
	if err != nil {
		t.Fatalf("list root commits: %v", err)
	}
	if privateArchiveHistory(strings.Fields(string(output))) {
		return privateSourcePath
	}
	return func(string) bool { return false }
}

func publicClassificationFindings(t *testing.T, root string) []string {
	t.Helper()
	files := repositoryFiles(t, root)
	privateOnly := privateOnlyPaths(t, root)
	tracked := map[string]bool{}
	for _, path := range files {
		tracked[path] = true
	}
	var findings []string
	listed := map[string]bool{}
	for _, path := range readPublicManifest(t, root) {
		if filepath.IsAbs(path) || filepath.Clean(path) != path || listed[path] {
			findings = append(findings, fmt.Sprintf("invalid or duplicate public manifest path %q", path))
		}
		if privateOnly(path) || !tracked[path] {
			findings = append(findings, fmt.Sprintf("public manifest path %q is private or untracked", path))
		}
		listed[path] = true
	}
	for path := range tracked {
		if !listed[path] && !privateOnly(path) {
			findings = append(findings, fmt.Sprintf("tracked file %s is not listed in public-files.txt", path))
		}
	}
	return findings
}

func publicTreeFindings(t *testing.T, root string) []string {
	t.Helper()
	files := repositoryFiles(t, root)
	privateOnly := privateOnlyPaths(t, root)
	var findings []string
	scanned := 0
	for _, path := range files {
		if privateOnly(path) {
			continue
		}
		content, err := os.ReadFile(filepath.Join(root, path))
		if err != nil {
			t.Fatalf("read tracked public file %s: %v", path, err)
		}
		if classes := scanPublicContent(content); len(classes) != 0 {
			findings = append(findings, fmt.Sprintf("tracked public file %s contains %v", path, classes))
		}
		scanned++
	}
	if scanned == 0 {
		findings = append(findings, "public tracked-tree scan covered no files")
	}
	return findings
}

func TestPublicFileManifest(t *testing.T) {
	for _, finding := range publicClassificationFindings(t, ".") {
		t.Error(finding)
	}
}

func TestPublicTreeScan(t *testing.T) {
	for _, finding := range publicTreeFindings(t, ".") {
		t.Error(finding)
	}
}

func TestPublicChecksCoverWorkingRepositoryRecords(t *testing.T) {
	source := makeCleanMigrationSource(t)
	record := filepath.Join("deltas", "D-999-synthetic", "D-999-status.md")
	if err := os.MkdirAll(filepath.Join(source, filepath.Dir(record)), 0o755); err != nil {
		t.Fatal(err)
	}
	canary := "/" + "Users" + "/synthetic-user/private/notes\n"
	if err := os.WriteFile(filepath.Join(source, record), []byte(canary), 0o644); err != nil {
		t.Fatal(err)
	}
	marker := filepath.Join("internal", "publicsafety", "publicsafety.go")
	if err := os.MkdirAll(filepath.Join(source, filepath.Dir(marker)), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(source, marker), []byte("package publicsafety\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if output, err := fixtureGitCommand(t, source, "add", record, marker).CombinedOutput(); err != nil {
		t.Fatalf("stage synthetic delta record: %v\n%s", err, output)
	}
	if output, err := fixtureGitCommand(t, source, "commit", "-m", "Synthetic delta record").CombinedOutput(); err != nil {
		t.Fatalf("commit synthetic delta record: %v\n%s", err, output)
	}
	if findings := publicTreeFindings(t, source); len(findings) == 0 {
		t.Error("working-repository delta record with a private-path canary passed the public tree scan")
	}
	if findings := publicClassificationFindings(t, source); len(findings) == 0 {
		t.Error("unlisted working-repository delta record passed the public classification check")
	}
}

func TestPrivateArchiveHistoryRule(t *testing.T) {
	other := strings.Repeat("0", 40)
	for _, test := range []struct {
		roots []string
		want  bool
	}{
		{[]string{privateArchiveRoot}, true},
		{[]string{other}, false},
		{[]string{other, privateArchiveRoot}, false},
		{nil, false},
	} {
		if got := privateArchiveHistory(test.roots); got != test.want {
			t.Errorf("privateArchiveHistory(%v) = %v, want %v", test.roots, got, test.want)
		}
	}
}

func TestPublicArtifactScan(t *testing.T) {
	directory := os.Getenv("ENVCTL_RELEASE_DIR")
	if directory == "" {
		t.Skip("ENVCTL_RELEASE_DIR not set; candidate task runs the artifact scan")
	}
	entries, err := os.ReadDir(directory)
	if err != nil {
		t.Fatalf("read candidate directory: %v", err)
	}
	if len(entries) == 0 {
		t.Fatal("candidate directory is empty")
	}
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		content, err := os.ReadFile(filepath.Join(directory, entry.Name()))
		if err != nil {
			t.Fatalf("read candidate %s: %v", entry.Name(), err)
		}
		if classes := scanPublicContent(content); len(classes) != 0 {
			t.Errorf("candidate %s contains %v", entry.Name(), classes)
		}
	}
}

func TestPublicScanCanary(t *testing.T) {
	clean := []byte("synthetic API_TOKEN and a generic public project path\n")
	if classes := scanPublicContent(clean); len(classes) != 0 {
		t.Errorf("synthetic public content did not pass: %v", classes)
	}
	for _, canary := range []struct{ class, content string }{
		{"private-machine path", "/" + "Users" + "/synthetic-user/private/file"},
		{"private key material", "AGE-SECRET-" + "KEY-" + strings.Repeat("SYNTHETIC", 6)},
		{"private key material", "-----BEGIN " + "PRIVATE KEY-----\n" + strings.Repeat("U1lOVEhFVElD", 5) + "\n"},
		{"common token material", "s" + "k-" + strings.Repeat("synthetic", 3)},
	} {
		if classes := scanPublicContent([]byte(canary.content)); len(classes) != 1 || classes[0] != canary.class {
			t.Errorf("%s canary matched %v", canary.class, classes)
		}
	}
}

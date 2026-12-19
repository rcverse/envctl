package cli

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"filippo.io/age"
	"github.com/rcverse/envctl/internal/archive"
	"github.com/rcverse/envctl/internal/store"
)

func TestReleaseCandidateReproductionAndPackageSmoke(t *testing.T) {
	source := makeCleanMigrationSource(t)
	script := filepath.Join(source, "scripts", "release-candidate")
	first := filepath.Join(t.TempDir(), "first")
	second := filepath.Join(t.TempDir(), "second")
	for _, directory := range []string{first, second} {
		command := exec.Command(script, directory)
		command.Dir = source
		if output, err := command.CombinedOutput(); err != nil {
			t.Fatalf("release candidate build: %v\n%s", err, output)
		}
	}
	firstEntries, err := os.ReadDir(first)
	if err != nil {
		t.Fatalf("read first candidates: %v", err)
	}
	if len(firstEntries) != 5 {
		t.Fatalf("candidate files = %d, want four binaries and one checksum manifest", len(firstEntries))
	}
	for _, entry := range firstEntries {
		one, err := os.ReadFile(filepath.Join(first, entry.Name()))
		if err != nil {
			t.Fatalf("read first artifact %s: %v", entry.Name(), err)
		}
		two, err := os.ReadFile(filepath.Join(second, entry.Name()))
		if err != nil {
			t.Fatalf("read reproduced artifact %s: %v", entry.Name(), err)
		}
		if !bytes.Equal(one, two) {
			t.Errorf("artifact %s is not byte-identical across independent builds", entry.Name())
		}
	}
	t.Setenv("ENVCTL_RELEASE_DIR", first)
	TestPublicArtifactScan(t)

	identity, err := age.GenerateX25519Identity()
	if err != nil {
		t.Fatal(err)
	}
	fixtureDir := t.TempDir()
	identityPath := filepath.Join(fixtureDir, "identity.txt")
	if err := os.WriteFile(identityPath, []byte(identity.String()+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	plaintext, err := encodeArchive([]archiveRecord{
		{name: "SYNTHETIC_TOKEN", policy: store.Export, value: "synthetic-package-value"},
		{name: "HIDDEN_TOKEN", policy: store.Hidden, value: "synthetic-hidden-package-value"},
	}, time.Date(2026, time.December, 12, 0, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	ciphertext, err := archive.Encrypt(plaintext, identity.Recipient())
	if err != nil {
		t.Fatal(err)
	}
	archivePath := filepath.Join(fixtureDir, "archive.age")
	if err := os.WriteFile(archivePath, ciphertext, 0o600); err != nil {
		t.Fatal(err)
	}
	binary := filepath.Join(first, "envctl_0.5.0_"+runtime.GOOS+"_"+runtime.GOARCH)
	stateDir := filepath.Join(fixtureDir, "state-must-not-exist")
	command := exec.Command("scripts/package-smoke", binary, archivePath, identityPath, stateDir)
	command.Env = append(os.Environ(), "HOME="+fixtureDir)
	if output, err := command.CombinedOutput(); err != nil {
		t.Fatalf("package smoke: %v\n%s", err, output)
	}
	if _, err := os.Stat(stateDir); !os.IsNotExist(err) {
		t.Error("package load created envctl state")
	}

	load := exec.Command(binary, "--no-interaction", "load", "--identity", identityPath, archivePath)
	load.Env = []string{"HOME=" + fixtureDir, "ENVCTL_DIR=" + stateDir, "ENVCTL_SERVICE=invalid service"}
	var stdout, stderr bytes.Buffer
	load.Stdout = &stdout
	load.Stderr = &stderr
	if err := load.Run(); err != nil {
		t.Fatalf("packaged read-only load: %v (stderr %q)", err, stderr.String())
	}
	want := "export SYNTHETIC_TOKEN='synthetic-package-value'\n"
	if stdout.String() != want || stderr.Len() != 0 {
		t.Errorf("packaged load output mismatch: got %d bytes, want %d; stderr %q", stdout.Len(), len(want), stderr.String())
	}
	if strings.Contains(stdout.String(), "HIDDEN_TOKEN") {
		t.Error("packaged load emitted a hidden credential")
	}
}

func TestReleaseCandidateRejectsDirtyTree(t *testing.T) {
	source := makeCleanMigrationSource(t)
	if err := os.WriteFile(filepath.Join(source, "README.md"), []byte("dirty\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	output := filepath.Join(t.TempDir(), "candidate")
	command := exec.Command(filepath.Join(source, "scripts", "release-candidate"), output)
	command.Dir = source
	result, err := command.CombinedOutput()
	if err == nil || !strings.Contains(string(result), "clean committed source tree") {
		t.Fatalf("dirty candidate build was not refused: %v, output %q", err, result)
	}
}

func TestReleaseCandidateBuildsOnlyCommittedSource(t *testing.T) {
	source := makeCleanMigrationSource(t)
	injected := "package main\n\nimport \"os\"\n\nfunc init() { os.Stderr.WriteString(\"synthetic-ignored-source\\n\") }\n"
	if err := os.WriteFile(filepath.Join(source, "zz_ignored.go"), []byte(injected), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(source, ".git", "info", "exclude"), []byte("zz_ignored.go\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	output := filepath.Join(t.TempDir(), "candidate")
	command := exec.Command(filepath.Join(source, "scripts", "release-candidate"), output)
	command.Dir = source
	if result, err := command.CombinedOutput(); err != nil {
		t.Fatalf("release candidate build: %v\n%s", err, result)
	}
	binary := filepath.Join(output, "envctl_0.5.0_"+runtime.GOOS+"_"+runtime.GOARCH)
	result, err := exec.Command(binary, "--version").CombinedOutput()
	if err != nil {
		t.Fatalf("run candidate: %v\n%s", err, result)
	}
	if strings.Contains(string(result), "synthetic-ignored-source") {
		t.Error("release candidate compiled an ignored, uncommitted Go file")
	}
}

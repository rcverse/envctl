package cli

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"filippo.io/age"
	"github.com/rcverse/envctl/internal/archive"
	"github.com/rcverse/envctl/internal/store"
)

func TestLoadIdentityArchiveWithoutConfigurationOrState(t *testing.T) {
	identity, err := age.GenerateX25519Identity()
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	identityPath := filepath.Join(dir, "identity.txt")
	if err := os.WriteFile(identityPath, []byte(identity.String()+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	created := time.Date(2026, time.December, 10, 14, 30, 0, 0, time.UTC)
	plaintext, err := encodeArchive([]archiveRecord{
		{name: "ZEBRA", policy: store.Export, value: "synthetic-zebra"},
		{name: "PRIVATE", policy: store.Hidden, value: "synthetic-private"},
		{name: "ALPHA", policy: store.Export, value: "synthetic-alpha"},
	}, created)
	if err != nil {
		t.Fatal(err)
	}
	ciphertext, err := archive.Encrypt(plaintext, identity.Recipient())
	if err != nil {
		t.Fatal(err)
	}
	archivePath := filepath.Join(dir, "archive.age")
	if err := os.WriteFile(archivePath, ciphertext, 0o600); err != nil {
		t.Fatal(err)
	}
	stateDir := filepath.Join(dir, "must-not-exist")
	t.Setenv("ENVCTL_DIR", stateDir)
	t.Setenv("ENVCTL_SERVICE", "invalid service that load must ignore")
	t.Setenv("HOME", "")
	code, stdout, stderr := runCapture("--no-interaction", "load", "--identity", identityPath, archivePath)
	want := "export ALPHA='synthetic-alpha'\nexport ZEBRA='synthetic-zebra'\n"
	if code != exitOK || stdout != want || stderr != "" {
		t.Errorf("load: exit %d, stdout bytes %d, stderr %q", code, len(stdout), stderr)
	}
	if _, err := os.Stat(stateDir); !errors.Is(err, os.ErrNotExist) {
		t.Error("load created envctl state")
	}
}

func TestLoadSelectionWarningsAndShellQuoting(t *testing.T) {
	identity, err := age.GenerateX25519Identity()
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	identityPath := filepath.Join(dir, "identity.txt")
	if err := os.WriteFile(identityPath, []byte(identity.String()+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	plaintext, err := encodeArchive([]archiveRecord{
		{name: "QUOTE", policy: store.Export, value: "synthetic'quote"},
		{name: "PRIVATE", policy: store.Hidden, value: "synthetic-private"},
		{name: "ALPHA", policy: store.Export, value: "synthetic-alpha"},
	}, time.Date(2026, time.December, 10, 14, 30, 0, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	ciphertext, err := archive.Encrypt(plaintext, identity.Recipient())
	if err != nil {
		t.Fatal(err)
	}
	archivePath := filepath.Join(dir, "archive.age")
	if err := os.WriteFile(archivePath, ciphertext, 0o600); err != nil {
		t.Fatal(err)
	}
	code, stdout, stderr := runStoreCapture(nil, "load", "--identity", identityPath, "--only", "QUOTE,PRIVATE,UNKNOWN,ALPHA", archivePath)
	wantStdout := "export ALPHA='synthetic-alpha'\nexport QUOTE='synthetic'\\''quote'\n"
	wantStderr := "envctl: warning: PRIVATE is not in the export-visible archive selection; skipping\n" +
		"envctl: warning: UNKNOWN is not in the export-visible archive selection; skipping\n"
	if code != exitOK || stdout != wantStdout || stderr != wantStderr {
		t.Errorf("selective load: exit %d, stdout bytes %d, stderr %q", code, len(stdout), stderr)
	}
	if strings.Contains(stdout, "synthetic-private") {
		t.Error("hidden record entered load output")
	}

	// On a screen, what is for the person comes first and the exports stand apart below it.
	t.Setenv("NO_COLOR", "1")
	var screen, exports strings.Builder
	code = runStore(nil, []string{"--tui", "load", "--identity", identityPath, "--only", "UNKNOWN,ALPHA", archivePath}, io.MultiWriter(&screen, &exports), &screen)
	want := "✦ ENVCTL / LOAD\n  Load a backup\n  ⚠ envctl left out UNKNOWN. This backup has no ◆ Shell key with that name.\n    This command gives only Shell keys.\n\nexport ALPHA='synthetic-alpha'\n"
	if code != exitOK || screen.String() != want || exports.String() != "export ALPHA='synthetic-alpha'\n" {
		t.Errorf("attended load: exit %d, screen\n%s\nwant\n%s", code, screen.String(), want)
	}
}

func TestLoadFailuresHaveEmptyStdout(t *testing.T) {
	identity, err := age.GenerateX25519Identity()
	if err != nil {
		t.Fatal(err)
	}
	wrong, err := age.GenerateX25519Identity()
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	identityPath := filepath.Join(dir, "identity.txt")
	wrongPath := filepath.Join(dir, "wrong.txt")
	if err := os.WriteFile(identityPath, []byte(identity.String()+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(wrongPath, []byte(wrong.String()+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	plaintext, err := encodeArchive([]archiveRecord{{name: "ALPHA", policy: store.Export, value: "synthetic-alpha"}}, time.Date(2026, time.December, 10, 14, 30, 0, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	ciphertext, err := archive.Encrypt(plaintext, identity.Recipient())
	if err != nil {
		t.Fatal(err)
	}
	archivePath := filepath.Join(dir, "archive.age")
	if err := os.WriteFile(archivePath, ciphertext, 0o600); err != nil {
		t.Fatal(err)
	}
	corruptPath := filepath.Join(dir, "corrupt.age")
	if err := os.WriteFile(corruptPath, []byte("not an age archive"), 0o600); err != nil {
		t.Fatal(err)
	}
	malformedCiphertext, err := archive.Encrypt([]byte("envctl-backup v3\n"), identity.Recipient())
	if err != nil {
		t.Fatal(err)
	}
	malformedPath := filepath.Join(dir, "malformed.age")
	if err := os.WriteFile(malformedPath, malformedCiphertext, 0o600); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		label string
		args  []string
	}{
		{label: "missing identity", args: []string{"load", "--identity", identityPath + ".missing", archivePath}},
		{label: "non-interactive passphrase", args: []string{"--no-interaction", "load", archivePath + ".missing"}},
		{label: "corrupt ciphertext", args: []string{"load", "--identity", identityPath, corruptPath}},
		{label: "wrong identity", args: []string{"load", "--identity", wrongPath, archivePath}},
		{label: "malformed plaintext archive", args: []string{"load", "--identity", identityPath, malformedPath}},
		{label: "extra argument", args: []string{"load", "--identity", identityPath, archivePath, "extra"}},
	} {
		t.Run(tc.label, func(t *testing.T) {
			code, stdout, stderr := runStoreCapture(nil, tc.args...)
			if code != exitUsage || stdout != "" || stderr == "" {
				t.Errorf("failed load: exit %d, stdout bytes %d, stderr %q", code, len(stdout), stderr)
			}
			if strings.Contains(stderr, "synthetic-alpha") {
				t.Error("load diagnostic contains a value")
			}
		})
	}
}

func TestLoadHelpWithoutConfiguration(t *testing.T) {
	t.Setenv("ENVCTL_SERVICE", "invalid service")
	t.Setenv("HOME", "")
	code, stdout, stderr := runCapture("load", "--help")
	if code != exitOK || stderr != "" {
		t.Errorf("load help: exit %d, stderr %q", code, stderr)
	}
	for _, want := range []string{"Usage:", "Examples:", "--no-interaction", "It never prints a Command", "prints no key"} {
		if !strings.Contains(stdout, want) {
			t.Errorf("load help missing %q", want)
		}
	}
}

package cli

import (
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rcverse/envctl/internal/exit"
	"github.com/rcverse/envctl/internal/store"
)

func TestLoadConfigDefaults(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("ENVCTL_DIR", "")
	t.Setenv("ENVCTL_SERVICE", "")
	cfg, err := store.LoadConfig()
	if err != nil {
		t.Fatalf("store.LoadConfig: %v", err)
	}
	want := filepath.Join(home, ".config", "envctl")
	if cfg.Dir != want {
		t.Errorf("dir = %q, want %q", cfg.Dir, want)
	}
	if cfg.Service != "envctl" {
		t.Errorf("service = %q, want envctl", cfg.Service)
	}
}

func TestLoadConfigOverrides(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("ENVCTL_DIR", dir)
	t.Setenv("ENVCTL_SERVICE", "envctl-test")
	cfg, err := store.LoadConfig()
	if err != nil {
		t.Fatalf("store.LoadConfig: %v", err)
	}
	if cfg.Dir != dir {
		t.Errorf("dir = %q, want %q", cfg.Dir, dir)
	}
	if cfg.Service != "envctl-test" {
		t.Errorf("service = %q, want envctl-test", cfg.Service)
	}
}

func TestLoadConfigWithoutHomeIsSystemFailure(t *testing.T) {
	t.Setenv("HOME", "")
	t.Setenv("ENVCTL_DIR", "")
	_, err := store.LoadConfig()
	if err == nil {
		t.Fatal("expected error")
	}
	var ce *exit.Error
	if !errors.As(err, &ce) {
		t.Fatalf("error is %T, want *exit.Error", err)
	}
	if ce.Code != exitSystem {
		t.Errorf("exit code = %d, want %d (system failure)", ce.Code, exitSystem)
	}
}

func TestLoadConfigRejectsUnsafeService(t *testing.T) {
	malicious := "envctl\ndelete-generic-password -a API_KEY -s envctl"
	rejected := []string{
		malicious,
		"envctl test",
		"envctl\ttest",
		"envctl\rtest",
		`envctl"test"`,
		"envctl'test",
		"envctl;test",
		"envctl$test",
		"envctl|test",
		"envctl&test",
		"envctl\\test",
		"envctl.test",
		"envctl/test",
		"envctl:test",
		"envctl test\x1b[0m",
	}
	for _, service := range rejected {
		t.Run(service, func(t *testing.T) {
			t.Setenv("ENVCTL_DIR", t.TempDir())
			t.Setenv("ENVCTL_SERVICE", service)
			_, err := store.LoadConfig()
			if err == nil {
				t.Fatalf("store.LoadConfig accepted unsafe service, want error")
			}
			var ce *exit.Error
			if !errors.As(err, &ce) {
				t.Fatalf("error is %T, want *exit.Error", err)
			}
			if ce.Code != exitUsage {
				t.Errorf("exit code = %d, want %d (validation failure)", ce.Code, exitUsage)
			}
			if strings.Contains(ce.Message, malicious) {
				t.Errorf("error echoes the malicious service value: %q", ce.Message)
			}
		})
	}
}

func TestLoadConfigAcceptsKnownServices(t *testing.T) {
	for _, service := range []string{"envctl", "envctl-test", "envctl-poke", "envctl-acc-123"} {
		t.Run(service, func(t *testing.T) {
			t.Setenv("ENVCTL_DIR", t.TempDir())
			t.Setenv("ENVCTL_SERVICE", service)
			cfg, err := store.LoadConfig()
			if err != nil {
				t.Fatalf("store.LoadConfig rejected %q: %v", service, err)
			}
			if cfg.Service != service {
				t.Errorf("service = %q, want %q", cfg.Service, service)
			}
		})
	}
}

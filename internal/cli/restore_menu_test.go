package cli

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/rcverse/envctl/internal/store"
)

type restoreMenuPTYStep struct {
	wait  string
	input string
}

func TestRestoreMenuPTYHelper(t *testing.T) {
	if os.Getenv("ENVCTL_TEST_RESTORE_MENU_HELPER") != "1" {
		return
	}
	timeout := 5 * time.Second
	if raw := os.Getenv("ENVCTL_TEST_RESTORE_MENU_TIMEOUT"); raw != "" {
		var err error
		timeout, err = time.ParseDuration(raw)
		if err != nil {
			os.Exit(2)
		}
	}
	plan := &restorePlan{service: "envctl-test", items: []restoreItem{
		{record: archiveRecord{name: "ALPHA", policy: store.Export, value: "synthetic-menu-alpha"}, action: restoreConflict, exists: true, indexed: true, currentPolicy: store.Hidden},
		{record: archiveRecord{name: "BETA", policy: store.Hidden, value: "synthetic-menu-beta"}, action: restoreConflict, exists: true},
	}}
	confirmed, err := resolveRestoreMenu(plan, os.Stdin, os.Stdout, renderState{enabled: true}.onPage(os.Stdout), timeout)
	for _, item := range plan.items {
		fmt.Fprintf(os.Stdout, "menu-action %s %s\n", item.record.name, item.action)
	}
	if err != nil {
		fmt.Fprintf(os.Stdout, "menu-error: %v\n", err)
		os.Exit(1)
	}
	if confirmed {
		fmt.Fprintln(os.Stdout, "menu-confirmed")
	} else {
		fmt.Fprintln(os.Stdout, "menu-not-confirmed")
	}
	os.Exit(0)
}

func runRestoreMenuPTY(t *testing.T, steps ...restoreMenuPTYStep) string {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	cmd := ptyCommand(ctx, os.Args[0], "-test.run=^TestRestoreMenuPTYHelper$")
	cmd.Env = append(os.Environ(), "ENVCTL_TEST_RESTORE_MENU_HELPER=1")
	input, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	output, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer input.Close()
	reader := bufio.NewReader(output)
	var captured bytes.Buffer
	for _, step := range steps {
		for !strings.Contains(captured.String(), step.wait) {
			one, err := reader.ReadByte()
			if err != nil {
				t.Fatalf("restore menu did not reach %q: %v", step.wait, err)
			}
			captured.WriteByte(one)
		}
		if _, err := io.WriteString(input, step.input); err != nil {
			t.Fatal(err)
		}
	}
	rest, err := io.ReadAll(reader)
	captured.Write(rest)
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Wait(); err != nil {
		t.Logf("restore menu pseudo-terminal status: %v", err)
	}
	return strings.ReplaceAll(captured.String(), "\r\n", "\n")
}

func TestRestoreMenuDefaultsKeepAndConfirms(t *testing.T) {
	output := runRestoreMenuPTY(t,
		restoreMenuPTYStep{wait: "ALPHA:", input: "\r"},
		restoreMenuPTYStep{wait: "BETA:", input: "k"},
		restoreMenuPTYStep{wait: "Apply restore plan:", input: "y"},
	)
	for _, want := range []string{"Needs a decision (2)", "The stored value differs from the archive.", "Current: hidden from shell export", "Archive: included in shell export", "Current: no credential list entry", "Enter/k: keep current (default)", "o: use archive", "q: cancel", "Keep current (2)", "menu-action ALPHA keep", "menu-action BETA keep", "menu-confirmed"} {
		if !strings.Contains(output, want) {
			t.Errorf("menu output missing %q", want)
		}
	}
	if strings.Index(output, "Needs a decision (2)") >= strings.Index(output, "Conflict choices") {
		t.Error("the full plan must appear before conflict choices")
	}
	for _, value := range []string{"synthetic-menu-alpha", "synthetic-menu-beta"} {
		if strings.Contains(output, value) {
			t.Error("restore menu displayed a synthetic value")
		}
	}
}

func TestRestoreMenuOverwriteAndDecline(t *testing.T) {
	output := runRestoreMenuPTY(t,
		restoreMenuPTYStep{wait: "ALPHA:", input: "o"},
		restoreMenuPTYStep{wait: "BETA:", input: "\r"},
		restoreMenuPTYStep{wait: "Apply restore plan:", input: "y"},
	)
	if !strings.Contains(output, "menu-action ALPHA overwrite") || !strings.Contains(output, "menu-action BETA keep") || !strings.Contains(output, "menu-confirmed") {
		t.Error("explicit overwrite and default keep were not applied")
	}
	output = runRestoreMenuPTY(t,
		restoreMenuPTYStep{wait: "ALPHA:", input: "\r"},
		restoreMenuPTYStep{wait: "BETA:", input: "\r"},
		restoreMenuPTYStep{wait: "Apply restore plan:", input: "n"},
	)
	if !strings.Contains(output, "menu-not-confirmed") || strings.Contains(output, "menu-confirmed") {
		t.Error("declined apply choice was treated as confirmation")
	}
}

func TestRestoreMenuCancellation(t *testing.T) {
	for _, key := range []string{"q", "\x03\r"} {
		output := runRestoreMenuPTY(t, restoreMenuPTYStep{wait: "ALPHA:", input: key})
		if !strings.Contains(output, "restore cancelled") || strings.Contains(output, "menu-confirmed") {
			t.Errorf("%q did not cancel the restore menu", key)
		}
	}
}

func TestRestoreMenuTimeout(t *testing.T) {
	t.Setenv("ENVCTL_TEST_RESTORE_MENU_TIMEOUT", "50ms")
	start := time.Now()
	output := runRestoreMenuPTY(t)
	if !strings.Contains(output, "restore conflict menu timed out") || strings.Contains(output, "menu-confirmed") {
		t.Error("idle restore menu did not time out")
	}
	if elapsed := time.Since(start); elapsed > 3*time.Second {
		t.Errorf("restore menu timeout returned after %v", elapsed)
	}
}

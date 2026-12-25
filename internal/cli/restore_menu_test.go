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
		restoreMenuPTYStep{wait: "q Cancel\r\n  ALPHA   ", input: "\r"},
		restoreMenuPTYStep{wait: "\r\n  BETA    ", input: "k"},
		restoreMenuPTYStep{wait: "[y/N] ", input: "y"},
	)
	want := `✦ ENVCTL / RESTORE
  Restore a backup

  • 2 keys in this backup. Both are different.
    Keychain service: envctl-test

▤ In the backup
  ALPHA   ◆ Shell     a different value from the one here, and ◇ Command here
  BETA    ◇ Command
    a different value from the one here, which is not in envctl's list

? Which do you want?   Enter/k This Mac's (default)   o The backup's   q Cancel
  ALPHA   this Mac's
  BETA    this Mac's

▤ What will happen
  ALPHA   ◇ Command   stays as it is
  BETA    ◇ Command
    keeps its value, not the backup's, and will join envctl's list

  ? Restore these keys? [y/N] y
menu-action ALPHA keep
menu-action BETA keep
menu-confirmed
`
	if !strings.HasPrefix(output, want) {
		t.Errorf("menu =\n%s\nwant\n%s", output, want)
	}
	for _, value := range []string{"synthetic-menu-alpha", "synthetic-menu-beta"} {
		if strings.Contains(output, value) {
			t.Error("restore menu displayed a synthetic value")
		}
	}
}

func TestRestoreMenuOverwriteAndDecline(t *testing.T) {
	output := runRestoreMenuPTY(t,
		restoreMenuPTYStep{wait: "q Cancel\r\n  ALPHA   ", input: "o"},
		restoreMenuPTYStep{wait: "\r\n  BETA    ", input: "\r"},
		restoreMenuPTYStep{wait: "[y/N] ", input: "y"},
	)
	if !strings.Contains(output, "menu-action ALPHA overwrite") || !strings.Contains(output, "menu-action BETA keep") || !strings.Contains(output, "menu-confirmed") {
		t.Error("explicit overwrite and default keep were not applied")
	}
	output = runRestoreMenuPTY(t,
		restoreMenuPTYStep{wait: "q Cancel\r\n  ALPHA   ", input: "\r"},
		restoreMenuPTYStep{wait: "\r\n  BETA    ", input: "\r"},
		restoreMenuPTYStep{wait: "[y/N] ", input: "n"},
	)
	if !strings.Contains(output, "menu-not-confirmed") || strings.Contains(output, "menu-confirmed") {
		t.Error("declined apply choice was treated as confirmation")
	}
}

func TestRestoreMenuCancellation(t *testing.T) {
	for _, key := range []string{"q", "\x03\r"} {
		output := runRestoreMenuPTY(t, restoreMenuPTYStep{wait: "q Cancel\r\n  ALPHA   ", input: key})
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

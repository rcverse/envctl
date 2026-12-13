package main

import (
	"os"
	"strings"
	"testing"
)

func TestCheckedInAutomationSelectsPlatformChecks(t *testing.T) {
	content, err := os.ReadFile(".github/workflows/check.yml")
	if err != nil {
		t.Fatalf("read checked-in automation: %v", err)
	}
	workflow := string(content)
	for _, want := range []string{
		"macos-latest",
		"ubuntu-latest",
		"go vet ./...",
		"go test -count=1 ./...",
		"go test -count=1 -run 'TestPublic(Documentation|Security)|TestConformance' ./...",
		"acceptance-macos:",
		"go test -tags=acceptance -count=1 ./...",
		"go test -count=1 -run 'TestPublicTreeScan|TestPublicScanCanary' ./...",
		"release-reproduction:",
		"go test -count=1 -run 'TestReleaseCandidateReproductionAndPackageSmoke' ./...",
	} {
		if !strings.Contains(workflow, want) {
			t.Errorf("checked-in automation missing %q", want)
		}
	}
	acceptance := strings.SplitN(workflow, "acceptance-macos:", 2)[1]
	if strings.Contains(acceptance, "ubuntu-latest") {
		t.Error("compiled synthetic Keychain acceptance is assigned to Linux")
	}
	unit := strings.SplitN(workflow, "acceptance-macos:", 2)[0]
	if strings.Contains(unit, "go test -tags=acceptance") {
		t.Error("Linux unit lane contains the macOS-only acceptance command")
	}
	if strings.Contains(workflow, "scripts/linux-headless-rehearsal") {
		t.Error("checked-in automation claims a real Linux rehearsal that has not been accepted here")
	}
}

package cli

import (
	"bytes"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"time"

	"github.com/rcverse/envctl/internal/doctor"
	"github.com/rcverse/envctl/internal/exit"
	"github.com/rcverse/envctl/internal/render"
	"github.com/rcverse/envctl/internal/store"
)

type doctorFinding struct {
	section string
	kind    string
	plain   string
	summary string
	details []string
}

const (
	doctorCredentials = "Keychain and credential list"
	doctorSetup       = "Installation and shell setup"
	doctorBackup      = "Backup coverage"
)

type doctorReport struct {
	findings     []doctorFinding
	healthFailed bool
	shellCount   int
	index        map[string]store.Policy
}

func (report *doctorReport) record(section, kind, plain, summary string, details ...string) {
	report.findings = append(report.findings, doctorFinding{section: section, kind: kind, plain: plain, summary: summary, details: details})
}

var doctorUserHomeDir = os.UserHomeDir

func doctorLock(s *store.Store) (*os.File, error) {
	file, err := os.OpenFile(filepath.Join(s.Dir, ".index-lock"), os.O_RDWR|syscall.O_NOFOLLOW, 0)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, exit.New(exitSystem, "index lock unavailable")
	}
	deadline := time.Now().Add(5 * time.Second)
	for {
		err := syscall.Flock(int(file.Fd()), syscall.LOCK_SH|syscall.LOCK_NB)
		if err == nil {
			return file, nil
		}
		if (!errors.Is(err, syscall.EWOULDBLOCK) && !errors.Is(err, syscall.EINTR)) || time.Now().After(deadline) {
			file.Close()
			return nil, exit.New(exitSystem, "index lock unavailable")
		}
		time.Sleep(50 * time.Millisecond)
	}
}

func keychainNames(s *store.Store) ([]string, error) {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return nil, exit.New(exitSystem, "cannot locate the login Keychain")
	}
	keychainPath := filepath.Join(home, "Library", "Keychains", "login.keychain-db")
	cmd := exec.Command(s.SecurityBin, "dump-keychain", keychainPath)
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = io.Discard
	if err := cmd.Run(); err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			return nil, errKeychainInaccessible
		}
		return nil, exit.New(exitSystem, "cannot execute the Keychain inventory")
	}
	var names []string
	seen := make(map[string]struct{})
	account := ""
	for line := range strings.Lines(out.String()) {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "keychain: ") {
			account = ""
			continue
		}
		if strings.HasPrefix(line, `"acct"<blob>="`) && strings.HasSuffix(line, `"`) {
			account = strings.TrimSuffix(strings.TrimPrefix(line, `"acct"<blob>="`), `"`)
			continue
		}
		if !strings.HasPrefix(line, `"svce"<blob>="`) || !strings.HasSuffix(line, `"`) {
			continue
		}
		service := strings.TrimSuffix(strings.TrimPrefix(line, `"svce"<blob>="`), `"`)
		if service != s.Service || account == "" {
			account = ""
			continue
		}
		if store.ValidateName(account) != nil {
			return nil, exit.New(exitSystem, "Keychain inventory returned an invalid account name")
		}
		if _, found := seen[account]; found {
			return nil, exit.New(exitSystem, "Keychain inventory returned a duplicate account name")
		}
		seen[account] = struct{}{}
		names = append(names, account)
		account = ""
	}
	slices.Sort(names)
	return names, nil
}

var errKeychainInaccessible = errors.New("Keychain inaccessible")

func doctorStorage(s *store.Store) (doctorReport, error) {
	lock, err := doctorLock(s)
	if err != nil {
		return doctorReport{}, err
	}
	if lock != nil {
		defer lock.Close()
	}
	index, err := s.ReadIndex()
	if err != nil {
		if strings.Contains(err.Error(), "invalid names index") || strings.Contains(err.Error(), "duplicate name in the names index") {
			report := doctorReport{healthFailed: true}
			report.record(doctorCredentials, "FAIL", "names index is malformed; restore or rebuild it manually",
				"The credential list is malformed.", "Restore the list or rebuild it manually.")
			return report, nil
		}
		return doctorReport{}, err
	}
	keychain, err := keychainNames(s)
	if err != nil && !errors.Is(err, errKeychainInaccessible) {
		return doctorReport{}, err
	}
	if lock == nil {
		if _, statErr := os.Lstat(filepath.Join(s.Dir, ".index-lock")); !errors.Is(statErr, os.ErrNotExist) {
			return doctorReport{}, exit.New(exitSystem, "cannot obtain a consistent doctor snapshot")
		}
		current, readErr := s.ReadIndex()
		if readErr != nil || !maps.Equal(index, current) {
			return doctorReport{}, exit.New(exitSystem, "cannot obtain a consistent doctor snapshot")
		}
	}
	report := doctorReport{index: index}
	if errors.Is(err, errKeychainInaccessible) {
		report.healthFailed = true
		report.record(doctorCredentials, "FAIL", "Keychain is inaccessible; unlock it or check Keychain access",
			"Envctl could not access the Keychain.", "Unlock it or check Keychain access.")
		return report, nil
	}
	accessible := make(map[string]struct{}, len(keychain))
	for _, name := range keychain {
		accessible[name] = struct{}{}
	}
	var missing, orphans []string
	for name := range index {
		if _, found := accessible[name]; !found {
			missing = append(missing, name)
		}
	}
	for _, name := range keychain {
		if _, found := index[name]; !found {
			orphans = append(orphans, name)
		}
	}
	slices.Sort(missing)
	slices.Sort(orphans)
	if len(missing) > 0 {
		report.healthFailed = true
		summary := "These credentials are listed but missing from the Keychain."
		details := append(slices.Clone(missing), "Re-enter each missing credential with: envctl set NAME")
		if len(missing) == 1 {
			summary = missing[0] + " is listed but missing from the Keychain."
			details = []string{"Re-enter it with: envctl set " + missing[0]}
		}
		report.record(doctorCredentials, "FAIL", "indexed but missing from Keychain: "+strings.Join(missing, ", ")+" — re-enter with envctl set NAME to replace the value", summary, details...)
	}
	if len(orphans) > 0 {
		report.healthFailed = true
		summary := "These credentials are in the Keychain but missing from the credential list."
		details := append(slices.Clone(orphans), "Replace a value and add it to the list: envctl set NAME", "Remove a Keychain item: envctl remove NAME")
		if len(orphans) == 1 {
			summary = orphans[0] + " is in the Keychain but missing from the credential list."
			details = []string{"Replace the value and add it to the list: envctl set " + orphans[0], "Remove the Keychain item: envctl remove " + orphans[0]}
		}
		report.record(doctorCredentials, "FAIL", "Keychain items not in the index: "+strings.Join(orphans, ", ")+" — re-enter with envctl set NAME to replace the value and index it, or remove with envctl remove NAME to delete the Keychain item", summary, details...)
	}
	if !report.healthFailed {
		report.record(doctorCredentials, "ok", fmt.Sprintf("Keychain and index are consistent (%d names)", len(index)),
			"The Keychain and credential list agree ("+render.Counted(len(index), "credential", "credentials")+").")
	}
	return report, nil
}

func doctorEnvironment(s *store.Store, report doctorReport) (doctorReport, error) {
	path, err := exec.LookPath("envctl")
	if err != nil {
		report.healthFailed = true
		report.record(doctorSetup, "FAIL", "envctl on PATH is missing; install the matching binary",
			"Your shell cannot find envctl.", "Install envctl "+envctlVersion+" on your PATH.")
	} else {
		output, runErr := exec.Command(path, "--version").Output()
		if runErr != nil {
			var exitErr *exec.ExitError
			if !errors.As(runErr, &exitErr) {
				return doctorReport{}, exit.New(exitSystem, "cannot execute envctl on PATH")
			}
		}
		if runErr != nil || string(output) != "envctl "+envctlVersion+"\n" {
			report.healthFailed = true
			report.record(doctorSetup, "FAIL", "envctl on PATH does not match this binary; install envctl "+envctlVersion,
				"Envctl on PATH did not report the expected version.", "Install envctl "+envctlVersion+" to match this binary.")
		} else {
			report.record(doctorSetup, "ok", "envctl "+envctlVersion+" on PATH", "Your shell finds envctl "+envctlVersion+".")
		}
	}
	home, err := doctorUserHomeDir()
	if err != nil || home == "" {
		return doctorReport{}, exit.New(exitSystem, "cannot resolve home for the shell-hook check")
	}
	hook, err := os.ReadFile(filepath.Join(home, ".zshrc"))
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return doctorReport{}, exit.New(exitSystem, "cannot read the shell export hook")
	}
	if report.index == nil {
		report.shellCount = -1
	} else {
		for _, policy := range report.index {
			if policy == store.Export {
				report.shellCount++
			}
		}
	}
	hookCheck := doctor.CheckHook(doctor.HasHook(hook), report.shellCount)
	report.record(doctorSetup, hookCheck.Kind, hookCheck.Plain, hookCheck.Summary, hookCheck.Details...)
	if report.index == nil {
		report.record(doctorBackup, "warn", "backup coverage cannot be checked while the names index is unreadable",
			"Envctl needs a readable credential list to check backup coverage.")
		return report, nil
	}
	stamp, err := os.ReadFile(filepath.Join(s.Dir, "backup-stamp"))
	if errors.Is(err, os.ErrNotExist) {
		if len(report.index) == 0 {
			report.record(doctorBackup, "ok", "empty state needs no backup", "There are no listed credentials to back up.")
		} else {
			report.record(doctorBackup, "warn", "no backup stamp; run: envctl backup",
				"No backup coverage is recorded for these credentials.", "Create a backup with: envctl backup")
		}
		return report, nil
	}
	const invalidStamp = "backup stamp is unreadable or malformed; run: envctl backup"
	const invalidCoverage = "Envctl could not read the backup coverage record."
	const createBackup = "Create a backup with: envctl backup"
	if err != nil {
		report.record(doctorBackup, "warn", invalidStamp, invalidCoverage, createBackup)
		return report, nil
	}
	fields := strings.Fields(string(stamp))
	valid := len(fields) == 2
	if valid {
		_, err = time.Parse(time.RFC3339, fields[0])
		valid = err == nil
	}
	var fingerprint []byte
	if valid {
		fingerprint, err = hex.DecodeString(fields[1])
		valid = err == nil && len(fingerprint) == 32
	}
	if !valid {
		report.record(doctorBackup, "warn", invalidStamp, invalidCoverage, createBackup)
		return report, nil
	}
	records := make([]archiveRecord, 0, len(report.index))
	for name, policy := range report.index {
		records = append(records, archiveRecord{name: name, policy: policy})
	}
	if fields[1] != archiveCoverageFingerprint(records) {
		report.record(doctorBackup, "warn", "backup does not cover the current name-and-policy set — run: envctl backup",
			"Backup coverage differs from the current credential list or its shell-export settings.", createBackup)
	} else {
		report.record(doctorBackup, "ok", "backup covers the current name-and-policy set (values are not checked)",
			"Backup covers every listed credential and its shell-export setting.", "Saved values are outside this check.")
	}
	return report, nil
}

func writeDoctorFindings(w io.Writer, state renderState, report doctorReport) {
	findings := report.findings
	if state.enabled {
		r := render.New(w, state.colour)
		r.Header("doctor", "Check envctl health")
		var failed, warnings int
		for _, finding := range findings {
			switch finding.kind {
			case "FAIL":
				failed++
			case "warn":
				warnings++
			}
		}
		if failed+warnings == 0 {
			r.Message(render.OK, "All checks passed.", "")
		} else {
			var summary []string
			if failed > 0 {
				summary = append(summary, render.Counted(failed, "failed check", "failed checks"))
			}
			if warnings > 0 {
				summary = append(summary, render.Counted(warnings, "warning", "warnings"))
			}
			kind := render.Warn
			if failed > 0 {
				kind = render.Fail
			}
			r.Message(kind, strings.Join(summary, " and ")+".", "")
		}
		section := ""
		for _, finding := range findings {
			if finding.section != section {
				section = finding.section
				if section == doctorSetup && report.index != nil {
					r.Rule()
					r.Section("▤", "Delivery")
					r.Line(fmt.Sprintf("  Shell     %d", report.shellCount))
					r.Line(fmt.Sprintf("  Command   %d", len(report.index)-report.shellCount))
				}
				emblem := "▤"
				if section == doctorCredentials {
					emblem = "◇"
				}
				r.Rule()
				r.Section(emblem, section)
			}
			kind := render.Info
			switch finding.kind {
			case "ok":
				kind = render.OK
			case "warn":
				kind = render.Warn
			case "FAIL":
				kind = render.Fail
			}
			r.Message(kind, finding.summary, "")
			for _, detail := range finding.details {
				r.Line("    " + detail)
			}
		}
		return
	}
	for _, finding := range findings {
		fmt.Fprintf(w, "%s: %s\n", finding.kind, finding.plain)
	}
}

func cmdDoctorRender(s *store.Store, args []string, stdout io.Writer, state renderState) error {
	if len(args) != 0 {
		return exit.New(exitUsage, "doctor takes no arguments\n  envctl doctor")
	}
	report, err := doctorStorage(s)
	if err != nil {
		return err
	}
	report, err = doctorEnvironment(s, report)
	if err != nil {
		return err
	}
	writeDoctorFindings(stdout, state, report)
	if report.healthFailed {
		return childExitCode(exitUsage)
	}
	return nil
}

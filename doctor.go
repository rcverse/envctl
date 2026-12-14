package main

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
	"regexp"
	"slices"
	"strings"
	"syscall"
	"time"
)

type doctorFinding struct {
	kind string
	text string
}

type doctorReport struct {
	findings     []doctorFinding
	healthFailed bool
	index        map[string]deliveryPolicy
}

var doctorUserHomeDir = os.UserHomeDir

func (s *Store) doctorLock() (*os.File, error) {
	file, err := os.OpenFile(filepath.Join(s.Dir, ".index-lock"), os.O_RDWR|syscall.O_NOFOLLOW, 0)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, failf(exitSystem, "index lock unavailable")
	}
	deadline := time.Now().Add(5 * time.Second)
	for {
		err := syscall.Flock(int(file.Fd()), syscall.LOCK_SH|syscall.LOCK_NB)
		if err == nil {
			return file, nil
		}
		if (!errors.Is(err, syscall.EWOULDBLOCK) && !errors.Is(err, syscall.EINTR)) || time.Now().After(deadline) {
			file.Close()
			return nil, failf(exitSystem, "index lock unavailable")
		}
		time.Sleep(50 * time.Millisecond)
	}
}

func (s *Store) keychainNames() ([]string, error) {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return nil, failf(exitSystem, "cannot locate the login Keychain")
	}
	keychainPath := filepath.Join(home, "Library", "Keychains", "login.keychain-db")
	cmd := exec.Command(s.securityBin, "dump-keychain", keychainPath)
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = io.Discard
	if err := cmd.Run(); err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			return nil, errKeychainInaccessible
		}
		return nil, failf(exitSystem, "cannot execute the Keychain inventory")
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
		if ValidateName(account) != nil {
			return nil, failf(exitSystem, "Keychain inventory returned an invalid account name")
		}
		if _, found := seen[account]; found {
			return nil, failf(exitSystem, "Keychain inventory returned a duplicate account name")
		}
		seen[account] = struct{}{}
		names = append(names, account)
		account = ""
	}
	slices.Sort(names)
	return names, nil
}

var errKeychainInaccessible = errors.New("Keychain inaccessible")

func (s *Store) doctorStorage() (doctorReport, error) {
	lock, err := s.doctorLock()
	if err != nil {
		return doctorReport{}, err
	}
	if lock != nil {
		defer lock.Close()
	}
	index, err := s.readIndex()
	if err != nil {
		if strings.Contains(err.Error(), "invalid names index") || strings.Contains(err.Error(), "duplicate name in the names index") {
			return doctorReport{healthFailed: true, findings: []doctorFinding{{kind: "FAIL", text: "names index is malformed; restore or rebuild it manually"}}}, nil
		}
		return doctorReport{}, err
	}
	keychain, err := s.keychainNames()
	if err != nil && !errors.Is(err, errKeychainInaccessible) {
		return doctorReport{}, err
	}
	if lock == nil {
		if _, statErr := os.Lstat(filepath.Join(s.Dir, ".index-lock")); !errors.Is(statErr, os.ErrNotExist) {
			return doctorReport{}, failf(exitSystem, "cannot obtain a consistent doctor snapshot")
		}
		current, readErr := s.readIndex()
		if readErr != nil || !maps.Equal(index, current) {
			return doctorReport{}, failf(exitSystem, "cannot obtain a consistent doctor snapshot")
		}
	}
	report := doctorReport{index: index}
	if errors.Is(err, errKeychainInaccessible) {
		report.healthFailed = true
		report.findings = append(report.findings, doctorFinding{kind: "FAIL", text: "Keychain is inaccessible; unlock it or check Keychain access"})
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
		report.findings = append(report.findings, doctorFinding{kind: "FAIL", text: "indexed but missing from Keychain: " + strings.Join(missing, ", ") + " — re-enter with envctl set NAME to replace the value"})
	}
	if len(orphans) > 0 {
		report.healthFailed = true
		report.findings = append(report.findings, doctorFinding{kind: "FAIL", text: "Keychain items not in the index: " + strings.Join(orphans, ", ") + " — re-enter with envctl set NAME to replace the value and index it, or remove with envctl remove NAME to delete the Keychain item"})
	}
	if !report.healthFailed {
		report.findings = append(report.findings, doctorFinding{kind: "ok", text: fmt.Sprintf("Keychain and index are consistent (%d names)", len(index))})
	}
	return report, nil
}

func (s *Store) doctorEnvironment(report doctorReport) (doctorReport, error) {
	path, err := exec.LookPath("envctl")
	if err != nil {
		report.healthFailed = true
		report.findings = append(report.findings, doctorFinding{kind: "FAIL", text: "envctl on PATH is missing; install the matching binary"})
	} else {
		output, runErr := exec.Command(path, "--version").Output()
		if runErr != nil {
			var exitErr *exec.ExitError
			if !errors.As(runErr, &exitErr) {
				return doctorReport{}, failf(exitSystem, "cannot execute envctl on PATH")
			}
			report.healthFailed = true
			report.findings = append(report.findings, doctorFinding{kind: "FAIL", text: "envctl on PATH does not match this binary; install envctl " + envctlVersion})
		} else if string(output) != "envctl "+envctlVersion+"\n" {
			report.healthFailed = true
			report.findings = append(report.findings, doctorFinding{kind: "FAIL", text: "envctl on PATH does not match this binary; install envctl " + envctlVersion})
		} else {
			report.findings = append(report.findings, doctorFinding{kind: "ok", text: "envctl " + envctlVersion + " on PATH"})
		}
	}
	home, err := doctorUserHomeDir()
	if err != nil || home == "" {
		return doctorReport{}, failf(exitSystem, "cannot resolve home for the shell-hook check")
	}
	hook, err := os.ReadFile(filepath.Join(home, ".zshrc"))
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return doctorReport{}, failf(exitSystem, "cannot read the shell export hook")
	}
	hookPresent := false
	if err == nil {
		for line := range strings.Lines(string(hook)) {
			if shellHookLine.MatchString(strings.TrimSpace(line)) {
				hookPresent = true
				break
			}
		}
	}
	if hookPresent {
		report.findings = append(report.findings, doctorFinding{kind: "ok", text: "shell export hook present"})
	} else {
		report.findings = append(report.findings, doctorFinding{kind: "warn", text: `shell export hook is missing; add eval "$(envctl export)" to ~/.zshrc`})
	}
	if report.index == nil {
		report.findings = append(report.findings, doctorFinding{kind: "warn", text: "backup coverage cannot be checked while the names index is unreadable"})
		return report, nil
	}
	stamp, err := os.ReadFile(filepath.Join(s.Dir, "backup-stamp"))
	if errors.Is(err, os.ErrNotExist) {
		if len(report.index) == 0 {
			report.findings = append(report.findings, doctorFinding{kind: "ok", text: "empty state needs no backup"})
		} else {
			report.findings = append(report.findings, doctorFinding{kind: "warn", text: "no backup stamp; run: envctl backup"})
		}
		return report, nil
	}
	if err != nil {
		report.findings = append(report.findings, doctorFinding{kind: "warn", text: "backup stamp is unreadable or malformed; run: envctl backup"})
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
		report.findings = append(report.findings, doctorFinding{kind: "warn", text: "backup stamp is unreadable or malformed; run: envctl backup"})
		return report, nil
	}
	records := make([]archiveRecord, 0, len(report.index))
	for name, policy := range report.index {
		records = append(records, archiveRecord{name: name, policy: policy})
	}
	if fields[1] != archiveCoverageFingerprint(records) {
		report.findings = append(report.findings, doctorFinding{kind: "warn", text: "backup does not cover the current name-and-policy set — run: envctl backup"})
	} else {
		report.findings = append(report.findings, doctorFinding{kind: "ok", text: "backup covers the current name-and-policy set (values are not checked)"})
	}
	return report, nil
}

// shellHookLine matches a ~/.zshrc line that runs the export call: alone, or after a guard ending in
// `&&` such as `command -v envctl >/dev/null 2>&1 &&`, optionally followed by a comment. Text in a
// comment or a quoted string runs nothing, so it does not count.
var shellHookLine = regexp.MustCompile(`^(?:[^#'"]*&&\s*)?eval "\$\(envctl export\)"\s*(?:#.*)?$`)

func writeDoctorFindings(w io.Writer, state renderState, findings []doctorFinding) {
	if state.enabled {
		r := newLineRenderer(w, state.colour)
		r.header("doctor", "Check envctl health")
		r.section("✧", "Result")
		for _, finding := range findings {
			kind := messageInfo
			switch finding.kind {
			case "ok":
				kind = messageOK
			case "warn":
				kind = messageWarn
			case "FAIL":
				kind = messageFail
			}
			r.message(kind, finding.text, "")
		}
		return
	}
	for _, finding := range findings {
		fmt.Fprintf(w, "%s: %s\n", finding.kind, finding.text)
	}
}

func cmdDoctorRender(s *Store, args []string, stdout io.Writer, state renderState) error {
	if len(args) != 0 {
		return failf(exitUsage, "doctor takes no arguments\n  envctl doctor")
	}
	report, err := s.doctorStorage()
	if err != nil {
		return err
	}
	report, err = s.doctorEnvironment(report)
	if err != nil {
		return err
	}
	writeDoctorFindings(stdout, state, report.findings)
	if report.healthFailed {
		return childExitCode(exitUsage)
	}
	return nil
}

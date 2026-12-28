package cli

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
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
	next    homeStep // what the home page offers for it
}

const (
	doctorCredentials = "Your saved keys"
	doctorSetup       = "Your installation and ~/.zshrc"
	doctorBackup      = "Your backup"
)

type doctorReport struct {
	findings     []doctorFinding
	healthFailed bool
	shellCount   int
	index        map[string]store.Policy
	backedUp     time.Time // when the last backup was made, if envctl can tell
	missing      []string  // listed, and not in the Keychain
	closed       bool      // the Keychain did not open
}

func (report *doctorReport) record(section, kind, plain, summary string, details ...string) {
	report.findings = append(report.findings, doctorFinding{section: section, kind: kind, plain: plain, summary: summary, details: details})
}

// repair names the command that puts the last finding right. Without one, doctor's own details say what to do.
func (report *doctorReport) repair(text string, args ...string) {
	report.findings[len(report.findings)-1].next = commandStep(text, args...)
}

var doctorUserHomeDir = os.UserHomeDir

// keychainNames lists envctl's items in the Keychain. While another program writes to the Keychain, the listing can
// break off, so it is started again, or skip an item, so each name of index it lacks is looked up by itself.
func keychainNames(s *store.Store, index map[string]store.Policy) ([]string, error) {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return nil, exit.New(exitSystem, "cannot locate the login Keychain")
	}
	keychainPath := filepath.Join(home, "Library", "Keychains", "login.keychain-db")
	var out bytes.Buffer
	for range 3 {
		var said bytes.Buffer
		out.Reset()
		cmd := exec.Command(s.SecurityBin, "dump-keychain", keychainPath)
		cmd.Stdout, cmd.Stderr = &out, &said
		// Only a listing that broke off on its way is worth another try.
		if err = cmd.Run(); err == nil || !strings.Contains(said.String(), "SecKeychainSearchCopyNext") {
			break
		}
	}
	if err != nil {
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
	for name := range index {
		if _, found := seen[name]; found {
			continue
		}
		found, err := s.HasLocked(name)
		if err != nil {
			return nil, errKeychainInaccessible
		}
		if found {
			names = append(names, name)
		}
	}
	slices.Sort(names)
	return names, nil
}

var errKeychainInaccessible = errors.New("Keychain inaccessible")

func doctorStorage(s *store.Store) (doctorReport, error) {
	lock, err := s.LockAsFound()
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
				"envctl's list of your keys' names is damaged, so envctl cannot use it.", "To see which line is wrong: envctl list")
			return report, nil
		}
		return doctorReport{}, err
	}
	keychain, err := keychainNames(s, index)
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
		report.healthFailed, report.closed = true, true
		report.record(doctorCredentials, "FAIL", "Keychain is inaccessible; unlock it or check Keychain access",
			"envctl could not open your Keychain.", "Unlock the login keychain in the Keychain Access app, then try again. If it is unlocked, the program you run envctl in may not be allowed to use it.")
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
	report.missing = missing
	if len(missing) > 0 {
		report.healthFailed = true
		summary := "envctl knows the names " + strings.Join(missing, ", ") + ", but their keys are missing from your Mac's Keychain."
		details := []string{"To type a key again: envctl set NAME", "If you no longer need it: envctl remove NAME"}
		if len(missing) == 1 {
			summary = "envctl knows the name " + missing[0] + ", but its key is missing from your Mac's Keychain."
			details = []string{"To type the key again: envctl set " + missing[0], "If you no longer need it: envctl remove " + missing[0]}
		}
		report.record(doctorCredentials, "FAIL", "indexed but missing from Keychain: "+strings.Join(missing, ", ")+" — re-enter with envctl set NAME to replace the value", summary, details...)
		if len(missing) == 1 {
			report.repair("Type "+missing[0]+" again", "set", missing[0])
		}
	}
	if len(orphans) > 0 {
		report.healthFailed = true
		summary := "Your Keychain has keys named " + strings.Join(orphans, ", ") + ", but envctl does not use them, because the names are missing from its list."
		details := []string{"To use one, type the key again: envctl set NAME", "To remove one from your Keychain: envctl remove NAME"}
		if len(orphans) == 1 {
			summary = "Your Keychain has a key named " + orphans[0] + ", but envctl does not use it, because the name is missing from its list."
			details = []string{"To use it, type the key again: envctl set " + orphans[0], "To remove it from your Keychain: envctl remove " + orphans[0]}
		}
		report.record(doctorCredentials, "FAIL", "Keychain items not in the index: "+strings.Join(orphans, ", ")+" — re-enter with envctl set NAME to replace the value and index it, or remove with envctl remove NAME to delete the Keychain item", summary, details...)
	}
	if !report.healthFailed {
		report.record(doctorCredentials, "ok", fmt.Sprintf("Keychain and index are consistent (%d names)", len(index)),
			allFound(len(index)))
	}
	return report, nil
}

// allFound says that the Keychain holds every key that envctl lists.
func allFound(keys int) string {
	switch keys {
	case 0:
		return "You have no saved keys."
	case 1:
		return "Your Keychain has the one key that envctl knows."
	}
	return fmt.Sprintf("Your Keychain has all %d keys that envctl knows.", keys)
}

func doctorEnvironment(s *store.Store, report doctorReport) (doctorReport, error) {
	path, err := exec.LookPath("envctl")
	if err != nil {
		report.healthFailed = true
		report.record(doctorSetup, "FAIL", "envctl on PATH is missing; install the matching binary",
			"Your shell cannot find a command named envctl, so new terminals and your programs cannot use it.", "Install envctl "+envctlVersion+" in a folder that your shell searches. PATH lists those folders.")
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
				"Your shell finds another copy of envctl, which is not version "+envctlVersion+" or does not work.", "This copy is version "+envctlVersion+". To see where the other one is, run command -v envctl. Then update or remove it.")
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
	report.repair("See how to load Shell keys", "doctor")
	if report.index == nil {
		report.record(doctorBackup, "warn", "backup coverage cannot be checked while the names index is unreadable",
			"envctl cannot check your backup until it can read its list of names.")
		return report, nil
	}
	coverage, err := lastBackup(s, report.index)
	if errors.Is(err, os.ErrNotExist) {
		if len(report.index) == 0 {
			report.record(doctorBackup, "ok", "empty state needs no backup", "You have no keys to back up.")
		} else {
			report.record(doctorBackup, "warn", "no backup stamp; run: envctl backup",
				"envctl has no record of a backup of your keys.", "To make one: envctl backup")
			report.repair("Make a backup", "backup")
		}
		return report, nil
	}
	if err != nil {
		report.record(doctorBackup, "warn", "backup stamp is unreadable or malformed; run: envctl backup",
			"envctl cannot read its record of your last backup, so it cannot tell whether that backup is up to date.", newBackup)
		report.repair("Make a new backup", "backup")
		return report, nil
	}
	report.backedUp = coverage.made
	if plain, attended := coverage.warning(); plain != "" {
		report.record(doctorBackup, "warn", plain, attended[0], append(attended[1:], newBackup)...)
		report.repair("Make a new backup", "backup")
	} else {
		report.record(doctorBackup, "ok", "backup covers the current name-and-policy set (values are not checked)",
			"Your last backup has every key you have now, each with its choice of Shell or Command.", "envctl has replaced no key since then. It cannot see a change made outside envctl, or by a version before 0.8.0.")
	}
	return report, nil
}

func writeDoctorFindings(w io.Writer, state renderState, report doctorReport) {
	findings := report.findings
	if state.enabled {
		page := state.page.On(w)
		page.Title("doctor", "Check envctl's health")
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
			page.Message(render.OK, "All checks passed.")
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
			page.Message(kind, strings.Join(summary, " and ")+".")
		}
		section := ""
		for _, finding := range findings {
			if finding.section != section {
				section = finding.section
				if section == doctorSetup && report.index != nil {
					page.Heading("▤", "Who gets them", "")
					page.Rows(
						render.Row{Cells: []string{scopeName(store.Export), render.Counted(report.shellCount, "key", "keys"), shellFor}, Tone: render.Info},
						render.Row{Cells: []string{scopeName(store.Hidden), render.Counted(len(report.index)-report.shellCount, "key", "keys"), commandFor}, Tone: render.Info},
					)
				}
				emblem := "▤"
				if section == doctorCredentials {
					emblem = "◇"
				}
				page.Heading(emblem, section, "")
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
			page.Message(kind, finding.summary, finding.details...)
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

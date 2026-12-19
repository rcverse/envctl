package cli

import (
	"bufio"
	"cmp"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"time"

	"filippo.io/age"
	"github.com/rcverse/envctl/internal/archive"
	"github.com/rcverse/envctl/internal/exit"
	"github.com/rcverse/envctl/internal/render"
	"github.com/rcverse/envctl/internal/store"
)

type restoreAction string

const (
	restoreAdd       restoreAction = "add"
	restoreSkip      restoreAction = "skip"
	restoreConflict  restoreAction = "conflict"
	restoreOverwrite restoreAction = "overwrite"
	restoreKeep      restoreAction = "keep"
)

type restoreItem struct {
	record        archiveRecord
	action        restoreAction
	exists        bool
	indexed       bool
	currentPolicy store.Policy
	valueMatches  bool
}

type restorePlan struct {
	service   string
	items     []restoreItem
	index     map[string]store.Policy
	lock      *os.File
	stampTime time.Time
}

var restorePromptTimeout = 5 * time.Minute

type restoreOptions struct {
	archive      string
	identity     string
	dryRun       bool
	yes          bool
	overwriteSet bool
	overwriteAll bool
	overwrite    []string
	keep         []string
}

func parseRestoreSelection(flag, value string) ([]string, error) {
	names := strings.Split(value, ",")
	for _, name := range names {
		if store.ValidateName(name) != nil {
			return nil, exit.New(exitUsage, "%s requires valid credential names separated by commas\n  envctl restore --help", flag)
		}
	}
	slices.Sort(names)
	return slices.Compact(names), nil
}

func validRestoreSelection(value string) bool {
	_, err := parseRestoreSelection("selection", value)
	return err == nil
}

func parseRestoreOptions(args []string) (restoreOptions, error) {
	var options restoreOptions
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--dry-run":
			options.dryRun = true
		case "--yes":
			options.yes = true
		case "--overwrite":
			if options.overwriteSet {
				return restoreOptions{}, exit.New(exitUsage, "restore accepts --overwrite once\n  envctl restore --help")
			}
			options.overwriteSet = true
			options.overwriteAll = true
			if i+1 < len(args) && !strings.HasPrefix(args[i+1], "-") && validRestoreSelection(args[i+1]) && (options.archive != "" || i+2 < len(args)) {
				options.overwrite, _ = parseRestoreSelection("--overwrite", args[i+1])
				options.overwriteAll = false
				i++
			}
		case "--keep":
			if options.keep != nil || i+1 == len(args) {
				return restoreOptions{}, exit.New(exitUsage, "restore --keep requires credential names\n  envctl restore --help")
			}
			keep, err := parseRestoreSelection("--keep", args[i+1])
			if err != nil {
				return restoreOptions{}, err
			}
			options.keep = keep
			i++
		case "--identity":
			if options.identity != "" || i+1 == len(args) || args[i+1] == "" {
				return restoreOptions{}, exit.New(exitUsage, "restore --identity requires one path\n  envctl restore --help")
			}
			options.identity = args[i+1]
			i++
		default:
			if options.archive != "" || len(args[i]) == 0 || args[i][0] == '-' {
				return restoreOptions{}, exit.New(exitUsage, "restore expects one archive path\n  envctl restore --help")
			}
			options.archive = args[i]
		}
	}
	if options.archive == "" {
		return restoreOptions{}, exit.New(exitUsage, "restore expects one archive path\n  envctl restore --help")
	}
	return options, nil
}

func restorePlanNames(items []restoreItem, action restoreAction) []string {
	var names []string
	for _, item := range items {
		if item.action == action {
			names = append(names, item.record.name)
		}
	}
	return names
}

func resolveRestorePlan(plan *restorePlan, options restoreOptions) error {
	archived := make(map[string]struct{}, len(plan.items))
	for _, item := range plan.items {
		archived[item.record.name] = struct{}{}
	}
	if options.overwriteAll && options.keep != nil {
		return exit.New(exitUsage, "bare --overwrite cannot be combined with --keep")
	}
	keep := make(map[string]struct{}, len(options.keep))
	for _, name := range options.keep {
		if _, found := archived[name]; !found {
			return exit.New(exitUsage, "--keep selection %s is not in the archive", name)
		}
		keep[name] = struct{}{}
	}
	overwrite := make(map[string]struct{}, len(options.overwrite))
	for _, name := range options.overwrite {
		if _, found := archived[name]; !found {
			return exit.New(exitUsage, "--overwrite selection %s is not in the archive", name)
		}
		if _, conflict := keep[name]; conflict {
			return exit.New(exitUsage, "%s is selected by both --overwrite and --keep", name)
		}
		overwrite[name] = struct{}{}
	}
	for i := range plan.items {
		item := &plan.items[i]
		if item.action != restoreConflict {
			continue
		}
		_, namedOverwrite := overwrite[item.record.name]
		if options.overwriteAll || namedOverwrite {
			item.action = restoreOverwrite
		} else if _, kept := keep[item.record.name]; kept {
			item.action = restoreKeep
		}
	}
	return nil
}

func writeRestorePlan(w io.Writer, plan *restorePlan) {
	counts := make(map[restoreAction]int)
	for _, item := range plan.items {
		counts[item.action]++
	}
	fmt.Fprintf(w, "plan (service: %s): add=%d skip=%d overwrite=%d keep=%d conflict=%d\n",
		plan.service, counts[restoreAdd], counts[restoreSkip], counts[restoreOverwrite], counts[restoreKeep], counts[restoreConflict])
	for _, group := range []struct {
		action restoreAction
		label  string
	}{
		{action: restoreAdd, label: "add"},
		{action: restoreSkip, label: "skip (identical)"},
		{action: restoreOverwrite, label: "overwrite"},
		{action: restoreKeep, label: "keep"},
		{action: restoreConflict, label: "conflict"},
	} {
		if names := restorePlanNames(plan.items, group.action); len(names) > 0 {
			fmt.Fprintf(w, "  %s: %s\n", group.label, strings.Join(names, ", "))
		}
	}
}

const restoreFailed restoreAction = "failed"

type restoreReport struct {
	names map[restoreAction][]string
}

func reconcileRestoreIndex(s *store.Store, plan *restorePlan, name string, policy store.Policy) bool {
	next := maps.Clone(plan.index)
	next[name] = policy
	if err := s.WriteIndex(next); err != nil {
		return false
	}
	plan.index = next
	return true
}

func applyRestore(s *store.Store, plan *restorePlan) restoreReport {
	report := restoreReport{names: make(map[restoreAction][]string)}
	for _, item := range plan.items {
		action := item.action
		succeeded := true
		switch item.action {
		case restoreAdd, restoreOverwrite:
			if err := s.AddLocked(plan.lock, item.record.name, item.record.value); err != nil {
				succeeded = false
			} else if value, err := s.GetLocked(item.record.name); err != nil || value != item.record.value {
				succeeded = false
			}
			if succeeded {
				succeeded = reconcileRestoreIndex(s, plan, item.record.name, item.record.policy)
			}
		case restoreSkip, restoreKeep:
			if !item.indexed {
				succeeded = reconcileRestoreIndex(s, plan, item.record.name, item.record.policy)
			}
		default:
			succeeded = false
		}
		if !succeeded {
			action = restoreFailed
		}
		report.names[action] = append(report.names[action], item.record.name)
	}
	return report
}

func writeRestoreReport(w io.Writer, service string, report restoreReport) {
	fmt.Fprintf(w, "restored into service %s: added=%d skipped=%d overwritten=%d kept=%d failed=%d\n",
		service, len(report.names[restoreAdd]), len(report.names[restoreSkip]), len(report.names[restoreOverwrite]), len(report.names[restoreKeep]), len(report.names[restoreFailed]))
	for _, group := range []struct {
		action restoreAction
		label  string
	}{
		{action: restoreAdd, label: "added"},
		{action: restoreSkip, label: "skipped"},
		{action: restoreOverwrite, label: "overwritten"},
		{action: restoreKeep, label: "kept"},
		{action: restoreFailed, label: "failed"},
	} {
		if names := report.names[group.action]; len(names) > 0 {
			fmt.Fprintf(w, "  %s: %s\n", group.label, strings.Join(names, ", "))
		}
	}
}

func confirmRestore(stdin io.Reader, stdout io.Writer, state renderState, timeout time.Duration) error {
	if state.enabled {
		r := render.New(stdout, state.colour)
		r.Section("↻", "Confirmation")
	}
	if _, err := fmt.Fprint(stdout, "Apply restore plan? [y/N] "); err != nil {
		return exit.New(exitSystem, "cannot display restore confirmation")
	}
	answer := make(chan string, 1)
	go func() {
		line, _ := bufio.NewReader(stdin).ReadString('\n')
		answer <- strings.ToLower(strings.TrimSpace(line))
	}()
	timer := time.NewTimer(timeout)
	defer timer.Stop()
	select {
	case <-timer.C:
		return exit.New(exitUsage, "restore confirmation timed out; nothing was restored")
	case decision := <-answer:
		if decision == "y" || decision == "yes" {
			return nil
		}
		return exit.New(exitUsage, "restore cancelled; nothing was restored")
	}
}

func cmdRestoreRender(s *store.Store, args []string, stdout, stderr io.Writer, state renderState, noInteraction bool) error {
	options, err := parseRestoreOptions(args)
	if err != nil {
		return err
	}
	// A dry run writes nothing, so it needs no write confirmation.
	if noInteraction && !options.yes && !options.dryRun {
		return exit.New(exitUsage, "restore requires --yes with --no-interaction")
	}
	if noInteraction && options.identity == "" {
		return exit.New(exitUsage, "restore requires --identity with --no-interaction")
	}
	ciphertext, err := os.ReadFile(options.archive)
	if err != nil {
		return exit.New(exitUsage, "cannot read archive")
	}
	var identities []age.Identity
	if options.identity != "" {
		identities, err = archive.ReadIdentities(options.identity)
	} else {
		passphrase, promptErr := promptArchivePassphrase("restore", "Restore an archive", false, os.Stdin, stderr, state, restorePromptTimeout)
		if promptErr != nil {
			return promptErr
		}
		var identity age.Identity
		identity, err = archive.PassphraseIdentity(passphrase)
		if err == nil {
			identities = []age.Identity{identity}
		}
	}
	if err != nil {
		return err
	}
	plaintext, err := archive.Decrypt(ciphertext, identities...)
	if err != nil {
		return err
	}
	archive, err := decodeArchive(plaintext)
	if err != nil {
		return err
	}
	plan, err := planRestore(s, archive.records)
	if err != nil {
		return err
	}
	defer plan.lock.Close()
	plan.stampTime = archive.created
	if plan.stampTime.IsZero() {
		info, err := os.Stat(options.archive)
		if err != nil {
			return exit.New(exitSystem, "cannot read the archive modification time")
		}
		plan.stampTime = info.ModTime().UTC()
	}
	if err := resolveRestorePlan(plan, options); err != nil {
		return err
	}
	conflicts := restorePlanNames(plan.items, restoreConflict)
	menuResolved := false
	if len(conflicts) > 0 && !options.dryRun && !noInteraction {
		if !state.enabled {
			writeRestorePlan(stdout, plan)
		}
		confirmed, err := resolveRestoreMenu(plan, os.Stdin, stdout, state, restorePromptTimeout)
		if err != nil {
			return err
		}
		if !confirmed {
			return exit.New(exitUsage, "restore cancelled; nothing was restored")
		}
		options.yes = true
		menuResolved = true
	} else if len(conflicts) > 0 {
		writeRestorePlanSurface(stderr, plan, state, options.dryRun)
		if state.enabled {
			return exit.New(exitUsage, "Choose how to handle the credentials that differ.\n  Use --keep NAME to keep the current credential.\n  Use --overwrite NAME to use the archive's credential.")
		}
		return exit.New(exitUsage, "unresolved restore conflicts: %s", strings.Join(conflicts, ", "))
	}
	if options.dryRun {
		writeRestorePlanSurface(stdout, plan, state, true)
		return nil
	}
	if !menuResolved {
		writeRestorePlanSurface(stdout, plan, state, false)
	}
	if !options.yes {
		if err := confirmRestore(os.Stdin, stdout, state, restorePromptTimeout); err != nil {
			return err
		}
	}
	report := applyRestore(s, plan)
	var stampErr error
	if len(report.names[restoreFailed]) == 0 {
		records := make([]archiveRecord, 0, len(plan.items))
		for _, item := range plan.items {
			records = append(records, item.record)
		}
		stampErr = writeAtomicPrivateFile(filepath.Join(s.Dir, "backup-stamp"), archiveStamp(records, plan.stampTime))
	}
	if state.enabled {
		writeAttendedRestoreResult(render.New(stdout, state.colour), plan, report, stampErr)
	} else {
		writeRestoreReport(stdout, plan.service, report)
	}
	if failed := report.names[restoreFailed]; len(failed) > 0 {
		if state.enabled {
			return exit.New(exitSystem, "A credential marked as failed may already have changed. Backup coverage for this run was not recorded.")
		}
		return exit.New(exitSystem, "restore finished with %d failed items; the backup stamp was not written", len(failed))
	}
	if stampErr != nil {
		if state.enabled {
			return exit.New(exitSystem, "Credential work completed, but envctl could not record backup coverage.")
		}
		return exit.New(exitSystem, "restored items were verified but the backup coverage stamp could not be written")
	}
	return nil
}

func planRestore(s *store.Store, records []archiveRecord) (*restorePlan, error) {
	lock, err := s.LockIndex(syscall.LOCK_EX)
	if err != nil {
		return nil, err
	}
	index, err := s.ReadIndex()
	if err != nil {
		lock.Close()
		return nil, err
	}
	records = slices.Clone(records)
	slices.SortFunc(records, func(a, b archiveRecord) int {
		return cmp.Compare(a.name, b.name)
	})
	plan := &restorePlan{service: s.Service, index: index, lock: lock}
	for _, record := range records {
		policy, indexed := index[record.name]
		item := restoreItem{record: record, currentPolicy: policy, indexed: indexed}
		value, err := s.GetLocked(record.name)
		if errors.Is(err, store.ErrNotFound) {
			item.action = restoreAdd
		} else if err != nil {
			lock.Close()
			return nil, err
		} else {
			item.exists = true
			item.valueMatches = value == record.value
			if item.valueMatches && (!item.indexed || item.currentPolicy == record.policy) {
				item.action = restoreSkip
			} else {
				item.action = restoreConflict
			}
		}
		plan.items = append(plan.items, item)
	}
	return plan, nil
}

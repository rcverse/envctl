package cli

import (
	"encoding/hex"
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

	"github.com/rcverse/envctl/internal/render"
	"github.com/rcverse/envctl/internal/store"
)

const (
	staleBackup = "Your last backup does not match the keys you have now."
	newBackup   = "To make a new one: envctl backup"
)

// backupCoverage is how the last backup compares with the keys envctl has.
type backupCoverage struct {
	made    time.Time
	differs bool     // other names or scopes than envctl's list
	older   []string // the same names and scopes, and values changed since
}

var errBackupRecord = errors.New("backup record is unreadable")

// lastBackup compares the record of the last backup with the index. os.ErrNotExist means there is none.
func lastBackup(s *store.Store, index map[string]store.Policy) (backupCoverage, error) {
	stamp, err := os.ReadFile(filepath.Join(s.Dir, "backup-stamp"))
	if errors.Is(err, os.ErrNotExist) {
		return backupCoverage{}, err
	}
	if err != nil {
		return backupCoverage{}, errBackupRecord
	}
	fields := strings.Fields(string(stamp))
	if len(fields) != 2 {
		return backupCoverage{}, errBackupRecord
	}
	created, err := time.Parse(time.RFC3339, fields[0])
	if err != nil {
		return backupCoverage{}, errBackupRecord
	}
	if fingerprint, err := hex.DecodeString(fields[1]); err != nil || len(fingerprint) != 32 {
		return backupCoverage{}, errBackupRecord
	}
	records := make([]archiveRecord, 0, len(index))
	for name, policy := range index {
		records = append(records, archiveRecord{name: name, policy: policy})
	}
	if fields[1] != archiveCoverageFingerprint(records) {
		return backupCoverage{made: created, differs: true}, nil
	}
	changes, err := s.ValueChanges()
	if err != nil {
		return backupCoverage{}, errBackupRecord
	}
	coverage := backupCoverage{made: created}
	for _, name := range slices.Sorted(maps.Keys(changes)) {
		if _, listed := index[name]; listed && !changes[name].Before(created) {
			coverage.older = append(coverage.older, name)
		}
	}
	return coverage, nil
}

// warning is what to say about a backup that no longer matches, plain and on a screen, or nothing. A line after the first
// is a detail.
func (c backupCoverage) warning() (plain string, attended []string) {
	switch {
	case c.differs:
		return "backup does not cover the current name-and-policy set — run: envctl backup",
			[]string{staleBackup, "It lacks a key you have now, has one you removed, or has another choice of Shell or Command for one."}
	case len(c.older) == 1:
		return "backup holds an older value for " + c.older[0] + " — run: envctl backup",
			[]string{"Your last backup has an older value for " + c.older[0] + "."}
	case len(c.older) > 1:
		names := strings.Join(c.older, ", ")
		return "backup holds an older value for " + names + " — run: envctl backup",
			[]string{"Your last backup has older values for " + names + "."}
	}
	return "", nil
}

func currentBackup(s *store.Store) (backupCoverage, error) {
	lock, err := s.LockIndex(syscall.LOCK_SH)
	if err != nil {
		return backupCoverage{}, err
	}
	defer lock.Close()
	index, err := s.ReadIndex()
	if err != nil {
		return backupCoverage{}, err
	}
	return lastBackup(s, index)
}

func mutationFreshnessResult(s *store.Store, stderr io.Writer, state renderState, err error) error {
	if err != nil {
		return err
	}
	// The change itself is done, so a record that cannot be read is left for doctor to report.
	coverage, err := currentBackup(s)
	if err != nil {
		return nil
	}
	if plain, attended := coverage.warning(); plain != "" {
		if state.enabled {
			state.errorPage(stderr).Message(render.Warn, attended[0], append(attended[1:], newBackup)...)
		} else {
			fmt.Fprintln(stderr, "note: "+plain)
		}
	}
	return nil
}

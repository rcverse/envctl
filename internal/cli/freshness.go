package cli

import (
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/rcverse/envctl/internal/render"
	"github.com/rcverse/envctl/internal/store"
)

func backupCoverageStale(s *store.Store) bool {
	lock, err := s.LockIndex(syscall.LOCK_SH)
	if err != nil {
		return false
	}
	defer lock.Close()
	index, err := s.ReadIndex()
	if err != nil {
		return false
	}
	stamp, err := os.ReadFile(filepath.Join(s.Dir, "backup-stamp"))
	if err != nil {
		return false
	}
	fields := strings.Fields(string(stamp))
	if len(fields) != 2 {
		return false
	}
	if _, err := time.Parse(time.RFC3339, fields[0]); err != nil {
		return false
	}
	fingerprint, err := hex.DecodeString(fields[1])
	if err != nil || len(fingerprint) != 32 {
		return false
	}
	records := make([]archiveRecord, 0, len(index))
	for name, policy := range index {
		records = append(records, archiveRecord{name: name, policy: policy})
	}
	return fields[1] != archiveCoverageFingerprint(records)
}

func mutationFreshnessResult(s *store.Store, stderr io.Writer, state renderState, err error) error {
	if err != nil {
		return err
	}
	if backupCoverageStale(s) {
		if state.enabled {
			r := render.New(stderr, state.colour)
			r.Message(render.Warn, "Backup coverage differs from the current credential list or its shell-export settings.", "")
			r.Line("    Create a backup with: envctl backup")
		} else {
			fmt.Fprintln(stderr, "note: backup does not cover the current name-and-policy set — run: envctl backup")
		}
	}
	return nil
}

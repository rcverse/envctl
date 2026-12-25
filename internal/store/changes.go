package store

import (
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"time"

	"github.com/rcverse/envctl/internal/exit"
)

// The value-changes file says when envctl last saved a different value for each name, so that a backup
// made before then is known to hold an older one. It holds names and times. It never holds a value, nor a
// digest of one, which would let somebody test guesses.
func (s *Store) changesPath() string { return filepath.Join(s.Dir, "value-changes") }

var errChangesDamaged = errors.New("value-changes is damaged")

// ValueChanges returns when each name's value last changed. No file means nothing is known to have.
func (s *Store) ValueChanges() (map[string]time.Time, error) {
	changes := make(map[string]time.Time)
	data, err := os.ReadFile(s.changesPath())
	if errors.Is(err, fs.ErrNotExist) {
		return changes, nil
	}
	if err != nil {
		return nil, err
	}
	for line := range strings.Lines(string(data)) {
		name, when, _ := strings.Cut(strings.TrimSuffix(line, "\n"), " ")
		at, err := time.Parse(time.RFC3339, when)
		if err != nil || ValidateName(name) != nil {
			return nil, errChangesDamaged
		}
		changes[name] = at
	}
	return changes, nil
}

// NoteChanged records that names have different values from now on, and NoteCovered that the last backup
// holds the values they have. Both are called with the state lock held, and drop names no longer listed.
func (s *Store) NoteChanged(index map[string]Policy, names ...string) error {
	return s.updateChanges(index, func(changes map[string]time.Time) {
		for _, name := range names {
			changes[name] = time.Now().UTC()
		}
	})
}

func (s *Store) NoteCovered(index map[string]Policy, names ...string) error {
	return s.updateChanges(index, func(changes map[string]time.Time) {
		for _, name := range names {
			delete(changes, name)
		}
	})
}

// MendChanges replaces a damaged file with one in which every value has just changed. A backup made after it
// then covers them all.
func (s *Store) MendChanges() error {
	if _, err := s.ValueChanges(); err == nil {
		return nil
	}
	lock, err := s.LockIndex(syscall.LOCK_EX)
	if err != nil {
		return err
	}
	defer lock.Close()
	index, err := s.ReadIndex()
	if err != nil {
		return err
	}
	if s.NoteChanged(index) != nil {
		return exit.New(exit.System, "cannot write the names index")
	}
	return nil
}

func (s *Store) updateChanges(index map[string]Policy, update func(map[string]time.Time)) error {
	changes, err := s.ValueChanges()
	if err != nil {
		// What the file said is lost, so no backup can be trusted to hold any value.
		changes = make(map[string]time.Time)
		for name := range index {
			changes[name] = time.Now().UTC()
		}
	}
	maps.DeleteFunc(changes, func(name string, _ time.Time) bool { _, listed := index[name]; return !listed })
	update(changes)
	var b strings.Builder
	for _, name := range slices.Sorted(maps.Keys(changes)) {
		fmt.Fprintf(&b, "%s %s\n", name, changes[name].Format(time.RFC3339Nano))
	}
	return s.replaceFile(s.changesPath(), b.String())
}

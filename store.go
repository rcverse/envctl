package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"time"
)

// Store is the credential store, per Decisions 4 and 5: one generic-password
// Keychain item per credential under the configured service, and a sorted
// names index in the state directory. Keychain access runs through
// /usr/bin/security; values travel through the `security -i` command stream,
// never through argv. Messages are names-only and never carry a value.
type Store struct {
	Dir         string
	Service     string
	securityBin string
}

// errNotFound marks an indexed credential missing from the Keychain
// (security exits 44): export warns and skips it, per A7 and Decision 7.
var errNotFound = errors.New("not found in Keychain")

// securityPath is the Keychain tool, per Decision 4. Acceptance builds
// allow a test override through ENVCTL_TEST_SECURITY (acceptance.go) so
// Keychain failures can be injected; the shipped binary always uses the
// real tool.
var securityPath = "/usr/bin/security"

func NewStore(cfg Config) *Store {
	return &Store{Dir: cfg.Dir, Service: cfg.Service, securityBin: securityPath}
}

// kcTok escapes one field for the `security -i` command stream: double-quote
// wrapped, backslash-escaping \ " $ ` — single-quote escaping does not work
// there.
func kcTok(s string) string {
	return `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`, `$`, `\$`, "`", "\\`").Replace(s) + `"`
}

func (s *Store) kcAdd(lock *os.File, name, value string) error {
	// -U makes set add-or-replace: one item, the latest value wins.
	stream := fmt.Sprintf("add-generic-password -a %s -s %s -w %s -U\n",
		kcTok(name), kcTok(s.Service), kcTok(value))
	cmd := exec.Command(s.securityBin, "-i")
	// Keep the transaction locked if envctl dies while security is writing.
	cmd.ExtraFiles = []*os.File{lock}
	cmd.Stdin = strings.NewReader(stream)
	cmd.Stdout = io.Discard
	cmd.Stderr = io.Discard
	if err := cmd.Run(); err != nil {
		var ee *exec.ExitError
		if errors.As(err, &ee) {
			return failf(exitSystem, "cannot store %s: security -i exited %d", name, ee.ExitCode())
		}
		return failf(exitSystem, "cannot store %s: security -i failed", name)
	}
	return nil
}

// get reads one credential value. Item-not-found (exit 44) and system
// failures are distinct outcomes for export, per Decision 7.
func (s *Store) get(name string) (string, error) {
	cmd := exec.Command(s.securityBin, "find-generic-password", "-a", name, "-s", s.Service, "-w")
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = io.Discard
	if err := cmd.Run(); err != nil {
		var ee *exec.ExitError
		if errors.As(err, &ee) && ee.ExitCode() == 44 {
			return "", fmt.Errorf("%s: %w", name, errNotFound)
		}
		return "", failf(exitSystem, "cannot read %s from the Keychain", name)
	}
	return strings.TrimSuffix(out.String(), "\n"), nil
}

func (s *Store) Get(name string) (string, error) {
	lock, err := s.lockIndex(syscall.LOCK_SH)
	if err != nil {
		return "", failf(exitSystem, "cannot read %s: index lock unavailable", name)
	}
	defer lock.Close()
	return s.get(name)
}

// kcDelete reports whether it removed an item. A missing item (exit 44)
// already satisfies the intended end state.
func (s *Store) kcDelete(lock *os.File, name string) (bool, error) {
	cmd := exec.Command(s.securityBin, "delete-generic-password", "-a", name, "-s", s.Service)
	cmd.ExtraFiles = []*os.File{lock}
	cmd.Stdout = io.Discard
	cmd.Stderr = io.Discard
	err := cmd.Run()
	if err == nil {
		if _, err := s.get(name); errors.Is(err, errNotFound) {
			return true, nil
		}
		return false, failf(exitSystem, "cannot confirm removal of %s from the Keychain", name)
	}
	var ee *exec.ExitError
	if errors.As(err, &ee) && ee.ExitCode() == 44 {
		return false, nil
	}
	return false, failf(exitSystem, "cannot delete %s from the Keychain", name)
}

func (s *Store) namesPath() string { return filepath.Join(s.Dir, "names") }

type deliveryPolicy string

const (
	policyExport deliveryPolicy = "export"
	policyHidden deliveryPolicy = "hidden"
	indexHeader                 = "envctl-index v1"
)

// Names returns the sorted names in either supported index format.
func (s *Store) Names() ([]string, error) {
	index, err := s.readIndex()
	if err != nil {
		return nil, err
	}
	return slices.Sorted(maps.Keys(index)), nil
}

func (s *Store) readIndex() (map[string]deliveryPolicy, error) {
	index := make(map[string]deliveryPolicy)
	data, err := os.ReadFile(s.namesPath())
	if errors.Is(err, fs.ErrNotExist) {
		return index, nil
	}
	if err != nil {
		return nil, failf(exitSystem, "cannot read the names index")
	}
	records := string(data)
	first, rest, _ := strings.Cut(records, "\n")
	versioned := first == indexHeader
	lineNumber := 0
	if versioned {
		records = rest
		lineNumber++
	}
	for line := range strings.Lines(records) {
		lineNumber++
		name := strings.TrimSuffix(line, "\n")
		policy := policyExport
		if versioned {
			var flag string
			name, flag, _ = strings.Cut(name, " ")
			policy = deliveryPolicy(flag)
		}
		if ValidateName(name) != nil || (policy != policyExport && policy != policyHidden) {
			return nil, failf(exitSystem, "invalid names index record on line %d", lineNumber)
		}
		if _, found := index[name]; found {
			return nil, failf(exitSystem, "duplicate name in the names index on line %d", lineNumber)
		}
		index[name] = policy
	}
	return index, nil
}

// ensureDir guarantees the state directory exists with mode 0700 (Decision
// 5), including when it pre-existed with a looser mode.
func (s *Store) ensureDir() error {
	if err := os.MkdirAll(s.Dir, 0o700); err != nil {
		return failf(exitSystem, "cannot create the state directory")
	}
	if err := os.Chmod(s.Dir, 0o700); err != nil {
		return failf(exitSystem, "cannot secure the state directory")
	}
	return nil
}

// writeIndex is called with the state lock held.
func (s *Store) writeIndex(index map[string]deliveryPolicy) error {
	tmp, err := os.CreateTemp(s.Dir, "names.tmp.*")
	if err != nil {
		return failf(exitSystem, "cannot write the names index")
	}
	defer os.Remove(tmp.Name())
	var b strings.Builder
	b.WriteString(indexHeader + "\n")
	for _, name := range slices.Sorted(maps.Keys(index)) {
		fmt.Fprintf(&b, "%s %s\n", name, index[name])
	}
	if _, err := io.WriteString(tmp, b.String()); err != nil {
		tmp.Close()
		return failf(exitSystem, "cannot write the names index")
	}
	if err := tmp.Close(); err != nil {
		return failf(exitSystem, "cannot write the names index")
	}
	if err := os.Rename(tmp.Name(), s.namesPath()); err != nil {
		return failf(exitSystem, "cannot write the names index")
	}
	return nil
}

// Keep a stable inode for the advisory lock. The kernel releases ownership
// on last close, including when a writer and its mutation subprocess exit.
func (s *Store) lockIndex(operation int) (*os.File, error) {
	if err := s.ensureDir(); err != nil {
		return nil, err
	}
	file, err := os.OpenFile(filepath.Join(s.Dir, ".index-lock"), os.O_CREATE|os.O_RDWR|syscall.O_NOFOLLOW, 0o600)
	if err != nil {
		return nil, failf(exitSystem, "index lock unavailable")
	}
	deadline := time.Now().Add(5 * time.Second)
	for {
		err := syscall.Flock(int(file.Fd()), operation|syscall.LOCK_NB)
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

// Set stores a credential: validate, Keychain write, verified read-back,
// then the sorted index update, per A3 and A4. Invalid input exits 1 and
// writes nothing; storage and index failures exit 2 naming the credential.
func (s *Store) Set(name, value string) error {
	_, err := s.set(name, value, policyExport)
	return err
}

func (s *Store) set(name, value string, initialPolicy deliveryPolicy) (bool, error) {
	if err := ValidateName(name); err != nil {
		return false, failf(exitUsage, "%v", err)
	}
	if err := ValidateValue(value); err != nil {
		return false, failf(exitUsage, "%v", err)
	}
	lock, err := s.lockIndex(syscall.LOCK_EX)
	if err != nil {
		return false, failf(exitSystem, "cannot store %s: %v", name, err)
	}
	defer lock.Close()
	index, err := s.readIndex()
	if err != nil {
		return false, err
	}
	// Capture the previous state so a post-write index failure can attempt
	// to restore it (Decision 4).
	old, oldErr := s.get(name)
	if oldErr != nil && !errors.Is(oldErr, errNotFound) {
		return false, oldErr
	}
	_, indexed := index[name]
	if initialPolicy == policyHidden && (indexed || oldErr == nil) {
		return false, failf(exitUsage, "%s already exists; use envctl hide %s", name, name)
	}
	if err := s.kcAdd(lock, name, value); err != nil {
		return false, err
	}
	// Read-back byte comparison is mandatory: security -i can exit 0 while
	// corrupting a value, so an unverified write is never trusted.
	rb, err := s.get(name)
	if err != nil {
		return false, s.rollbackSet(lock, name, old, oldErr, "read-back failed")
	}
	if rb != value {
		return false, s.rollbackSet(lock, name, old, oldErr, "read-back mismatch")
	}
	if !indexed {
		index[name] = initialPolicy
	}
	if err := s.writeIndex(index); err != nil {
		return false, s.rollbackSet(lock, name, old, oldErr, "index update failed")
	}
	return oldErr == nil, nil
}

func (s *Store) setPolicy(name string, policy deliveryPolicy) error {
	lock, err := s.lockIndex(syscall.LOCK_EX)
	if err != nil {
		return err
	}
	defer lock.Close()
	index, err := s.readIndex()
	if err != nil {
		return err
	}
	if _, exists := index[name]; !exists {
		return failf(exitUsage, "%s is not in the names index", name)
	}
	index[name] = policy
	return s.writeIndex(index)
}

func (s *Store) remove(name string) error {
	lock, err := s.lockIndex(syscall.LOCK_EX)
	if err != nil {
		return err
	}
	defer lock.Close()
	index, err := s.readIndex()
	if err != nil {
		return err
	}
	_, indexed := index[name]
	removed, err := s.kcDelete(lock, name)
	if err != nil {
		if indexed {
			return failf(exitSystem, "%s remains indexed; could not confirm Keychain removal", name)
		}
		return failf(exitSystem, "%s has no index entry; could not confirm Keychain removal", name)
	}
	if indexed || removed {
		delete(index, name)
		if err := s.writeIndex(index); err != nil {
			return failf(exitSystem, "%s is absent from the Keychain; could not update the names index", name)
		}
	}
	return nil
}

// rollbackSet reports the failed transaction and the outcome of restoring
// the previous Keychain state.
func (s *Store) rollbackSet(lock *os.File, name, old string, oldErr error, reason string) error {
	if oldErr != nil {
		if _, err := s.kcDelete(lock, name); err == nil {
			return failf(exitSystem, "%s for %s; the new Keychain item was removed", reason, name)
		}
	} else if err := s.kcAdd(lock, name, old); err == nil {
		if value, err := s.get(name); err == nil && value == old {
			return failf(exitSystem, "%s for %s; the previous Keychain value was restored", reason, name)
		}
	}
	return failf(exitSystem, "%s for %s and the Keychain restore also failed; the Keychain and the index might disagree", reason, name)
}

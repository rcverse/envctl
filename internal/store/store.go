package store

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

	"github.com/rcverse/envctl/internal/exit"
)

// Store is the credential store, per Decisions 4 and 5: one generic-password
// Keychain item per credential under the configured service, and a sorted
// names index in the state directory. Keychain access runs through
// /usr/bin/security; values travel through the `security -i` command stream,
// never through argv. Messages are names-only and never carry a value.
type Store struct {
	Dir         string
	Service     string
	SecurityBin string
}

// ErrNotFound marks an indexed credential missing from the Keychain
// (security exits 44): export warns and skips it, per A7 and Decision 7.
var ErrNotFound = errors.New("not found in Keychain")

// SecurityPath is the Keychain tool, per Decision 4. Acceptance builds
// allow a test override through ENVCTL_TEST_SECURITY (acceptance.go) so
// Keychain failures can be injected; the shipped binary always uses the
// real tool.
var SecurityPath = "/usr/bin/security"

func New(cfg Config) *Store {
	return &Store{Dir: cfg.Dir, Service: cfg.Service, SecurityBin: SecurityPath}
}

// kcTok escapes one field for the `security -i` command stream: double-quote
// wrapped, backslash-escaping \ " $ ` — single-quote escaping does not work
// there.
func kcTok(s string) string {
	return `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`, `$`, `\$`, "`", "\\`").Replace(s) + `"`
}

// longestCommand is what security -i takes as one command. It runs the rest of a longer line as the next command, so
// such a line must never reach it.
const longestCommand = 4095

// addCommand is the command that saves a value. -U makes it add-or-replace: one item, the latest value wins.
func addCommand(service, name, value string) string {
	return fmt.Sprintf("add-generic-password -a %s -s %s -w %s -U", kcTok(name), kcTok(service), kcTok(value))
}

// Fits reports whether the Keychain tool can take a value under this name.
func Fits(service, name, value string) bool {
	return len(addCommand(service, name, value)) <= longestCommand
}

func (s *Store) checkFits(name, value string) error {
	if strings.ContainsAny(name+s.Service+value, "\n\r") {
		return exit.New(exit.Usage, "the value for %s has more than one line and cannot be stored", name)
	}
	if !Fits(s.Service, name, value) {
		return exit.New(exit.Usage, "the value for %s is too long to store: the limit is about 4000 characters", name)
	}
	return nil
}

func (s *Store) AddLocked(lock *os.File, name, value string) error {
	if err := s.checkFits(name, value); err != nil {
		return err
	}
	stream := addCommand(s.Service, name, value) + "\n"
	cmd := exec.Command(s.SecurityBin, "-i")
	// Keep the transaction locked if envctl dies while security is writing.
	cmd.ExtraFiles = []*os.File{lock}
	cmd.Stdin = strings.NewReader(stream)
	cmd.Stdout = io.Discard
	cmd.Stderr = io.Discard
	if err := cmd.Run(); err != nil {
		var ee *exec.ExitError
		if errors.As(err, &ee) {
			return exit.New(exit.System, "cannot store %s: security -i exited %d", name, ee.ExitCode())
		}
		return exit.New(exit.System, "cannot store %s: security -i failed", name)
	}
	return nil
}

// get reads one credential value. Item-not-found (exit 44) and system
// failures are distinct outcomes for export, per Decision 7.
func (s *Store) GetLocked(name string) (string, error) {
	cmd := exec.Command(s.SecurityBin, "find-generic-password", "-a", name, "-s", s.Service, "-w")
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = io.Discard
	if err := cmd.Run(); err != nil {
		var ee *exec.ExitError
		if errors.As(err, &ee) && ee.ExitCode() == 44 {
			return "", fmt.Errorf("%s: %w", name, ErrNotFound)
		}
		return "", exit.New(exit.System, "cannot read %s from the Keychain", name)
	}
	return strings.TrimSuffix(out.String(), "\n"), nil
}

// HasLocked reports whether the Keychain holds an item for name, without reading its value.
func (s *Store) HasLocked(name string) (bool, error) {
	err := exec.Command(s.SecurityBin, "find-generic-password", "-a", name, "-s", s.Service).Run()
	var ee *exec.ExitError
	if errors.As(err, &ee) && ee.ExitCode() == 44 {
		return false, nil
	}
	return err == nil, err
}

func (s *Store) Get(name string) (string, error) {
	lock, err := s.LockIndex(syscall.LOCK_SH)
	if err != nil {
		return "", exit.New(exit.System, "cannot read %s: index lock unavailable", name)
	}
	defer lock.Close()
	return s.GetLocked(name)
}

// kcDelete reports whether it removed an item. A missing item (exit 44)
// already satisfies the intended end state.
func (s *Store) kcDelete(lock *os.File, name string) (bool, error) {
	cmd := exec.Command(s.SecurityBin, "delete-generic-password", "-a", name, "-s", s.Service)
	cmd.ExtraFiles = []*os.File{lock}
	cmd.Stdout = io.Discard
	cmd.Stderr = io.Discard
	err := cmd.Run()
	if err == nil {
		if _, err := s.GetLocked(name); errors.Is(err, ErrNotFound) {
			return true, nil
		}
		return false, exit.New(exit.System, "cannot confirm removal of %s from the Keychain", name)
	}
	var ee *exec.ExitError
	if errors.As(err, &ee) && ee.ExitCode() == 44 {
		return false, nil
	}
	return false, exit.New(exit.System, "cannot delete %s from the Keychain", name)
}

func (s *Store) NamesPath() string { return filepath.Join(s.Dir, "names") }

type Policy string

const (
	Export      Policy = "export"
	Hidden      Policy = "hidden"
	indexHeader        = "envctl-index v1"
)

// Names returns the sorted names in either supported index format.
func (s *Store) Names() ([]string, error) {
	index, err := s.ReadIndex()
	if err != nil {
		return nil, err
	}
	return slices.Sorted(maps.Keys(index)), nil
}

func (s *Store) ReadIndex() (map[string]Policy, error) {
	index := make(map[string]Policy)
	data, err := os.ReadFile(s.NamesPath())
	if errors.Is(err, fs.ErrNotExist) {
		return index, nil
	}
	if err != nil {
		return nil, exit.New(exit.System, "cannot read the names index")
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
		policy := Export
		if versioned {
			var flag string
			name, flag, _ = strings.Cut(name, " ")
			policy = Policy(flag)
		}
		if ValidateName(name) != nil || (policy != Export && policy != Hidden) {
			return nil, exit.New(exit.System, "invalid names index record on line %d", lineNumber)
		}
		if _, found := index[name]; found {
			return nil, exit.New(exit.System, "duplicate name in the names index on line %d", lineNumber)
		}
		index[name] = policy
	}
	return index, nil
}

// secureForReading closes a folder that others can open, as a write would. A sandbox can refuse that, and the
// read then goes on, unless somebody else could have changed what is in the folder.
func (s *Store) secureForReading() error {
	info, err := os.Stat(s.Dir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return exit.New(exit.System, "cannot secure the state directory")
	}
	stat, known := info.Sys().(*syscall.Stat_t)
	mine := known && int(stat.Uid) == os.Geteuid()
	mode := info.Mode().Perm()
	if mine && mode&0o077 != 0 && os.Chmod(s.Dir, 0o700) == nil {
		return nil
	}
	if !mine || mode&0o022 != 0 {
		return exit.New(exit.System, "cannot secure the state directory")
	}
	return nil
}

// ensureDir guarantees the state directory exists with mode 0700 (Decision
// 5), including when it pre-existed with a looser mode.
func (s *Store) ensureDir() error {
	if err := os.MkdirAll(s.Dir, 0o700); err != nil {
		return exit.New(exit.System, "cannot create the state directory")
	}
	if err := os.Chmod(s.Dir, 0o700); err != nil {
		return exit.New(exit.System, "cannot secure the state directory")
	}
	return nil
}

// writeIndex is called with the state lock held.
func (s *Store) WriteIndex(index map[string]Policy) error {
	var b strings.Builder
	b.WriteString(indexHeader + "\n")
	for _, name := range slices.Sorted(maps.Keys(index)) {
		fmt.Fprintf(&b, "%s %s\n", name, index[name])
	}
	if err := s.replaceFile(s.NamesPath(), b.String()); err != nil {
		return exit.New(exit.System, "cannot write the names index")
	}
	return nil
}

// replaceFile puts a whole new private file in place of an old one, so no reader sees half of it.
func (s *Store) replaceFile(path, text string) error {
	tmp, err := os.CreateTemp(s.Dir, filepath.Base(path)+".tmp.*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := io.WriteString(tmp, text); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}

// Keep a stable inode for the advisory lock. The kernel releases ownership
// on last close, including when a writer and its mutation subprocess exit.
//
// A shared lock is for reading. It creates nothing, because a sandbox may let envctl read the folder and not
// write it. Every write makes the lock file first, so where there is none no write is under way: the lock is
// then nil, which is safe to close.
func (s *Store) LockIndex(operation int) (*os.File, error) {
	if operation == syscall.LOCK_SH {
		if err := s.secureForReading(); err != nil {
			return nil, err
		}
		return s.LockAsFound()
	}
	if err := s.ensureDir(); err != nil {
		return nil, err
	}
	return s.lock(operation, os.O_CREATE|os.O_RDWR)
}

// CheckWritable fails when nothing could be saved, before a user types a key or waits for a backup.
func (s *Store) CheckWritable() error {
	if err := s.ensureDir(); err != nil {
		return err
	}
	file, err := os.OpenFile(filepath.Join(s.Dir, ".index-lock"), os.O_CREATE|os.O_RDWR|syscall.O_NOFOLLOW, 0o600)
	if err != nil {
		return exit.New(exit.System, "index lock unavailable")
	}
	return file.Close()
}

// LockAsFound is a shared lock for doctor, which looks at the folder and repairs nothing.
func (s *Store) LockAsFound() (*os.File, error) { return s.lock(syscall.LOCK_SH, os.O_RDONLY) }

func (s *Store) lock(operation, flags int) (*os.File, error) {
	file, err := os.OpenFile(filepath.Join(s.Dir, ".index-lock"), flags|syscall.O_NOFOLLOW, 0o600)
	if operation == syscall.LOCK_SH && errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, exit.New(exit.System, "index lock unavailable")
	}
	deadline := time.Now().Add(5 * time.Second)
	for {
		err := syscall.Flock(int(file.Fd()), operation|syscall.LOCK_NB)
		if err == nil {
			return file, nil
		}
		if (!errors.Is(err, syscall.EWOULDBLOCK) && !errors.Is(err, syscall.EINTR)) || time.Now().After(deadline) {
			file.Close()
			return nil, exit.New(exit.System, "index lock unavailable")
		}
		time.Sleep(50 * time.Millisecond)
	}
}

// Set stores a credential: validate, Keychain write, verified read-back,
// then the sorted index update, per A3 and A4. Invalid input exits 1 and
// writes nothing; storage and index failures exit 2 naming the credential.
func (s *Store) Set(name, value string) error {
	_, err := s.SetWithPolicy(name, value, "")
	return err
}

func (p Policy) Scope() string {
	if p == Hidden {
		return "command"
	}
	return "shell"
}

// An explicit policy is for creation only. Recheck under the write lock
// because another process can add the name while the window is open.
// An empty policy preserves the indexed setting or defaults to Shell.
func (s *Store) SetWithPolicy(name, value string, initialPolicy Policy) (bool, error) {
	return s.save(name, value, initialPolicy, "")
}

// Replace checks that the user’s displayed scope still applies before writing.
func (s *Store) Replace(name, value string, expected Policy) (bool, error) {
	return s.save(name, value, "", expected)
}

// Seen is what a caller last read for a name, and showed the user.
type Seen struct {
	Value string
	Found bool
}

// ReplaceSeen is Replace for a decision made on a value read earlier. It refuses if the Keychain has
// changed since, so a newer value is never lost.
func (s *Store) ReplaceSeen(name, value string, expected Policy, seen Seen) (bool, error) {
	return s.saveSeen(name, value, "", expected, &seen)
}

// SaveChosen allows a concurrent creation with the scope chosen in the entry window to become a rotation.
// The write must still honour the scope confirmed there.
func (s *Store) SaveChosen(name, value string, chosen Policy) (bool, error) {
	return s.save(name, value, chosen, chosen)
}

func (s *Store) save(name, value string, initialPolicy, expected Policy) (bool, error) {
	return s.saveSeen(name, value, initialPolicy, expected, nil)
}

func (s *Store) saveSeen(name, value string, initialPolicy, expected Policy, seen *Seen) (bool, error) {
	if err := ValidateName(name); err != nil {
		return false, exit.New(exit.Usage, "%v", err)
	}
	if err := ValidateValue(value); err != nil {
		return false, exit.New(exit.Usage, "%v", err).Say("The value for %s is empty, or has a character envctl cannot keep.", name)
	}
	if err := s.checkFits(name, value); err != nil {
		return false, err
	}
	lock, err := s.LockIndex(syscall.LOCK_EX)
	if err != nil {
		return false, exit.New(exit.System, "cannot store %s: %v", name, err)
	}
	defer lock.Close()
	index, err := s.ReadIndex()
	if err != nil {
		return false, err
	}
	current, indexed := index[name]
	if expected != "" && current != expected && (indexed || initialPolicy == "") {
		return false, exit.New(exit.Usage, "%s was removed or its scope changed during entry; try again", name)
	}
	// Capture the previous state so a post-write index failure can attempt
	// to restore it (Decision 4).
	old, oldErr := s.GetLocked(name)
	if oldErr != nil && !errors.Is(oldErr, ErrNotFound) {
		return false, oldErr
	}
	if seen != nil && (seen.Found != (oldErr == nil) || seen.Value != old) {
		return false, exit.New(exit.Usage, "%s changed in the Keychain while envctl was running", name)
	}
	if initialPolicy != "" && expected == "" && (indexed || oldErr == nil) {
		return false, exit.New(exit.Usage, "%s already exists; use envctl scope %s %s", name, name, initialPolicy.Scope())
	}
	if initialPolicy == "" {
		initialPolicy = Export
	}
	if !indexed {
		index[name] = initialPolicy
	}
	// Noted before the write: whatever stops envctl from here on, a backup is taken for older, never for newer.
	if oldErr != nil || old != value {
		if s.NoteChanged(index, name) != nil {
			return false, exit.New(exit.System, "cannot store %s: %v", name, exit.New(exit.System, "cannot write the names index"))
		}
	}
	if err := s.AddLocked(lock, name, value); err != nil {
		return false, err
	}
	// Read-back byte comparison is mandatory: security -i can exit 0 while
	// corrupting a value, so an unverified write is never trusted.
	rb, err := s.GetLocked(name)
	if err != nil {
		return false, s.rollbackSet(lock, name, old, oldErr, "read-back failed")
	}
	if rb != value {
		return false, s.rollbackSet(lock, name, old, oldErr, "read-back mismatch")
	}
	if err := s.WriteIndex(index); err != nil {
		return false, s.rollbackSet(lock, name, old, oldErr, "index update failed")
	}
	return oldErr == nil, nil
}

func (s *Store) SetPolicy(name string, policy Policy) error {
	lock, err := s.LockIndex(syscall.LOCK_EX)
	if err != nil {
		return err
	}
	defer lock.Close()
	index, err := s.ReadIndex()
	if err != nil {
		return err
	}
	if _, exists := index[name]; !exists {
		return exit.New(exit.Usage, "%s is not in the names index", name)
	}
	index[name] = policy
	return s.WriteIndex(index)
}

func (s *Store) Remove(name string) error {
	lock, err := s.LockIndex(syscall.LOCK_EX)
	if err != nil {
		return err
	}
	defer lock.Close()
	index, err := s.ReadIndex()
	if err != nil {
		return err
	}
	_, indexed := index[name]
	removed, err := s.kcDelete(lock, name)
	if err != nil {
		if indexed {
			return exit.New(exit.System, "%s remains indexed; could not confirm Keychain removal", name)
		}
		return exit.New(exit.System, "%s has no index entry; could not confirm Keychain removal", name)
	}
	if indexed || removed {
		delete(index, name)
		if err := s.WriteIndex(index); err != nil {
			return exit.New(exit.System, "%s is absent from the Keychain; could not update the names index", name)
		}
	}
	return nil
}

// rollbackSet reports the failed transaction and the outcome of restoring
// the previous Keychain state.
func (s *Store) rollbackSet(lock *os.File, name, old string, oldErr error, reason string) error {
	if oldErr != nil {
		if _, err := s.kcDelete(lock, name); err == nil {
			return exit.New(exit.System, "%s for %s; the new Keychain item was removed", reason, name)
		}
	} else if err := s.AddLocked(lock, name, old); err == nil {
		if value, err := s.GetLocked(name); err == nil && value == old {
			return exit.New(exit.System, "%s for %s; the previous Keychain value was restored", reason, name)
		}
	}
	return exit.New(exit.System, "%s for %s and the Keychain restore also failed; the Keychain and the index might disagree", reason, name)
}

package cli

import (
	"crypto/sha256"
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

const backupTitle = "Make an encrypted backup"

var backupNow = time.Now
var backupSnapshot = archiveSnapshot // a test changes a key just after it
var backupPromptTimeout = 5 * time.Minute

type backupOptions struct {
	output     string
	only       []string
	recipients []string
}

func parseBackupOptions(args []string) (backupOptions, error) {
	var options backupOptions
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--output":
			if options.output != "" || i+1 == len(args) || args[i+1] == "" {
				return backupOptions{}, exit.New(exitUsage, "backup --output requires one path\n  envctl backup --help")
			}
			options.output = args[i+1]
			i++
		case "--only":
			if options.only != nil || i+1 == len(args) {
				return backupOptions{}, exit.New(exitUsage, "backup accepts --only once\n  envctl backup --help")
			}
			only, err := deliverySelection("backup", args[i:i+2])
			if err != nil {
				return backupOptions{}, err
			}
			options.only = only
			i++
		case "--recipient":
			if i+1 == len(args) {
				return backupOptions{}, exit.New(exitUsage, "backup --recipient requires an age recipient\n  envctl backup --help")
			}
			options.recipients = append(options.recipients, args[i+1])
			i++
		default:
			return backupOptions{}, exit.New(exitUsage, "unknown backup argument %q\n  envctl backup --help", args[i])
		}
	}
	return options, nil
}

func archiveSnapshot(s *store.Store, only []string) ([]archiveRecord, error) {
	lock, err := s.LockIndex(syscall.LOCK_SH)
	if err != nil {
		return nil, err
	}
	defer lock.Close()
	index, err := s.ReadIndex()
	if err != nil {
		return nil, err
	}
	if len(index) == 0 {
		return nil, exit.New(exitUsage, "cannot back up an empty names index")
	}
	names := only
	if names == nil {
		names = slices.Sorted(maps.Keys(index))
	}
	records := make([]archiveRecord, 0, len(names))
	for _, name := range names {
		policy, found := index[name]
		if !found {
			return nil, exit.New(exitUsage, "%s is not in the names index", name)
		}
		value, err := s.GetLocked(name)
		if err != nil {
			if errors.Is(err, store.ErrNotFound) {
				return nil, exit.New(exitSystem, "cannot read %s from the Keychain", name)
			}
			return nil, err
		}
		records = append(records, archiveRecord{name: name, policy: policy, value: value})
	}
	return records, nil
}

func backupOutputPath(requested string, created time.Time) (string, bool, error) {
	if requested != "" {
		return requested, false, nil
	}
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return "", false, exit.New(exitSystem, "cannot resolve the default backup directory")
	}
	name := "envctl-backup-" + created.Format("20060102-150405") + ".age"
	return filepath.Join(home, "Documents", name), true, nil
}

func writeAtomicPrivateFile(path string, data []byte) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), "."+filepath.Base(path)+".tmp.*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Chmod(0o600); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}

func archiveCoverageFingerprint(records []archiveRecord) string {
	records = slices.Clone(records)
	slices.SortFunc(records, func(a, b archiveRecord) int {
		return strings.Compare(a.name, b.name)
	})
	var coverage strings.Builder
	for _, record := range records {
		fmt.Fprintf(&coverage, "%s %s\n", record.name, record.policy)
	}
	fingerprint := sha256.Sum256([]byte(coverage.String()))
	return fmt.Sprintf("%x", fingerprint)
}

// The time is exact, because a value can change in the same second.
func archiveStamp(records []archiveRecord, created time.Time) []byte {
	return []byte(fmt.Sprintf("%s %s\n", created.UTC().Format(time.RFC3339Nano), archiveCoverageFingerprint(records)))
}

func cmdBackupRender(s *store.Store, args []string, stdout io.Writer, state renderState, noInteraction bool) error {
	if len(args) == 1 && (args[0] == "-h" || args[0] == "--help") {
		io.WriteString(stdout, backupHelp)
		return nil
	}
	options, err := parseBackupOptions(args)
	if err != nil {
		return err
	}
	if noInteraction && len(options.recipients) == 0 {
		return exit.New(exitUsage, "passphrase backup requires interaction; use --recipient with --no-interaction")
	}
	recipients, err := archive.ParseRecipients(options.recipients)
	if err != nil {
		return err
	}
	if err := s.CheckWritable(); err != nil {
		return err
	}
	if err := s.MendChanges(); err != nil {
		return err
	}
	created := backupNow().UTC()
	output, defaultOutput, err := backupOutputPath(options.output, created)
	if err != nil {
		return err
	}
	records, err := backupSnapshot(s, options.only)
	if err != nil {
		return err
	}
	if len(recipients) == 0 {
		passphrase, err := promptArchivePassphrase("backup", backupTitle, true, os.Stdin, stdout, state, backupPromptTimeout)
		if err != nil {
			return err
		}
		recipient, err := archive.PassphraseRecipient(passphrase)
		if err != nil {
			return err
		}
		recipients = []age.Recipient{recipient}
	} else if state.enabled {
		state.page.Title("backup", backupTitle)
	}
	if defaultOutput {
		if err := os.MkdirAll(filepath.Dir(output), 0o700); err != nil {
			return exit.New(exitSystem, "cannot create the default backup directory; no archive or stamp was written")
		}
	}
	plaintext, err := encodeArchive(records, created)
	if err != nil {
		return err
	}
	ciphertext, err := archive.Encrypt(plaintext, recipients...)
	if err != nil {
		return err
	}
	if err := writeAtomicPrivateFile(output, ciphertext); err != nil {
		return exit.New(exitSystem, "cannot write backup archive; the previous output and stamp were left unchanged")
	}
	if err := writeAtomicPrivateFile(filepath.Join(s.Dir, "backup-stamp"), archiveStamp(records, created)); err != nil {
		return exit.New(exitSystem, "backup archive completed at %s but its coverage stamp could not be written", output)
	}
	if state.enabled {
		whose := fmt.Sprintf("all %d keys", len(records))
		switch {
		case options.only != nil && len(records) == 1:
			whose = "the key you named"
		case options.only != nil:
			whose = fmt.Sprintf("the %d keys you named", len(records))
		case len(records) == 1:
			whose = "your one key"
		}
		state.page.Message(render.OK, "Saved an encrypted backup of "+whose+".")
		facts := []string{"File", tilde(output)}
		if s.Service != store.DefaultService {
			facts = append(facts, "Keychain service", s.Service)
		}
		state.page.Facts(facts...)
		state.page.Detail("Keep a copy of this file somewhere other than this Mac.")
		return nil
	}
	fmt.Fprintf(stdout, "backup: %s (%d names, service: %s)\n", output, len(records), s.Service)
	return nil
}

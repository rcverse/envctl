package cli

import (
	"cmp"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
	"time"

	"filippo.io/age"
	"github.com/rcverse/envctl/internal/archive"
	"github.com/rcverse/envctl/internal/entry"
	"github.com/rcverse/envctl/internal/exit"
	"github.com/rcverse/envctl/internal/store"
)

const loadTitle = "Load a backup"

var loadPromptTimeout = 5 * time.Minute

type loadOptions struct {
	identity string
	only     []string
	archive  string
}

func parseLoadOptions(args []string) (loadOptions, error) {
	var options loadOptions
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--identity":
			if options.identity != "" || i+1 == len(args) || args[i+1] == "" {
				return loadOptions{}, exit.New(exitUsage, "load --identity requires one path\n  envctl load --help")
			}
			options.identity = args[i+1]
			i++
		case "--only":
			if options.only != nil || i+1 == len(args) {
				return loadOptions{}, exit.New(exitUsage, "load accepts --only once\n  envctl load --help")
			}
			only, err := deliverySelection("load", args[i:i+2])
			if err != nil {
				return loadOptions{}, err
			}
			options.only = only
			i++
		default:
			if options.archive != "" || len(args[i]) == 0 || args[i][0] == '-' {
				return loadOptions{}, exit.New(exitUsage, "load expects one archive path\n  envctl load --help")
			}
			options.archive = args[i]
		}
	}
	if options.archive == "" {
		return loadOptions{}, exit.New(exitUsage, "load expects one archive path\n  envctl load --help")
	}
	return options, nil
}

func cmdLoadRender(args []string, stdout, stderr io.Writer, state renderState, noInteraction bool) error {
	if len(args) == 1 && (args[0] == "-h" || args[0] == "--help") {
		io.WriteString(stdout, loadHelp)
		return nil
	}
	options, err := parseLoadOptions(args)
	if err != nil {
		return err
	}
	if noInteraction && options.identity == "" {
		return exit.New(exitUsage, "load requires --identity with --no-interaction")
	}
	ciphertext, err := os.ReadFile(options.archive)
	if err != nil {
		return exit.New(exitUsage, "cannot read archive")
	}
	var identities []age.Identity
	if options.identity != "" {
		identities, err = archive.ReadIdentities(options.identity)
	} else {
		var passphrase string
		passphrase, err = promptArchivePassphrase("load", loadTitle, false, os.Stdin, stderr, state, loadPromptTimeout)
		if err != nil {
			return err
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
	records := slices.Clone(archive.records)
	slices.SortFunc(records, func(a, b archiveRecord) int {
		return cmp.Compare(a.name, b.name)
	})
	byName := make(map[string]archiveRecord, len(records))
	for _, record := range records {
		byName[record.name] = record
	}
	names := options.only
	if names == nil {
		names = make([]string, 0, len(records))
		for _, record := range records {
			names = append(names, record.name)
		}
	}
	var exports strings.Builder
	var warnings []deliveryWarning
	for _, name := range names {
		record, found := byName[name]
		if !found || record.policy == store.Hidden {
			if options.only != nil {
				warnings = append(warnings, deliveryWarning{name, "is not in the export-visible archive selection", "This backup has no ◆ Shell key with that name.", "This command gives only Shell keys."})
			}
			continue
		}
		fmt.Fprintf(&exports, "export %s=%s\n", record.name, entry.ShellQuote(record.value))
	}
	if state.enabled {
		// Everything for the person comes first, and the exports stand apart below it.
		writeDeliveryWarnings(stderr, state, "load", loadTitle, warnings)
		if exports.Len() > 0 {
			state.errorPage(stderr).Gap()
		}
		io.WriteString(stdout, exports.String())
		return nil
	}
	io.WriteString(stdout, exports.String())
	writeDeliveryWarnings(stderr, state, "load", loadTitle, warnings)
	return nil
}

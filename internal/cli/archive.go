package cli

import (
	"cmp"
	"encoding/base64"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/rcverse/envctl/internal/exit"
	"github.com/rcverse/envctl/internal/store"
)

type archiveRecord struct {
	name   string
	policy store.Policy
	value  string
}

func validateArchiveRecords(records []archiveRecord) error {
	if len(records) == 0 {
		return exit.New(exitUsage, "archive contains no credentials")
	}
	seen := make(map[string]struct{}, len(records))
	for i, record := range records {
		if store.ValidateName(record.name) != nil {
			return exit.New(exitUsage, "invalid archive name at record %d", i+1)
		}
		if record.policy != store.Export && record.policy != store.Hidden {
			return exit.New(exitUsage, "invalid archive policy for %s", record.name)
		}
		if store.ValidateValue(record.value) != nil {
			return exit.New(exitUsage, "invalid archive value for %s", record.name)
		}
		if _, exists := seen[record.name]; exists {
			return exit.New(exitUsage, "duplicate archive name %s", record.name)
		}
		seen[record.name] = struct{}{}
	}
	return nil
}

type decodedArchive struct {
	created time.Time
	records []archiveRecord
}

func decodeArchive(data []byte) (decodedArchive, error) {
	if len(data) == 0 || data[len(data)-1] != '\n' {
		return decodedArchive{}, exit.New(exitUsage, "archive is empty or lacks its final newline")
	}
	lines := strings.Split(string(data), "\n")
	lines = lines[:len(lines)-1]
	var decoded decodedArchive
	start := 1
	switch lines[0] {
	case "envctl-backup v1":
	case "envctl-backup v2":
		start = 2
		if len(lines) < 2 || !strings.HasPrefix(lines[1], "created ") {
			return decodedArchive{}, exit.New(exitUsage, "invalid archive creation timestamp")
		}
		stamp := strings.TrimPrefix(lines[1], "created ")
		created, err := time.Parse(time.RFC3339, stamp)
		_, offset := created.Zone()
		if err != nil || offset != 0 || created.Format(time.RFC3339) != stamp {
			return decodedArchive{}, exit.New(exitUsage, "invalid archive creation timestamp")
		}
		decoded.created = created
	default:
		return decodedArchive{}, exit.New(exitUsage, "unsupported archive format")
	}
	for i, line := range lines[start:] {
		fields := strings.Split(line, " ")
		if (start == 1 && len(fields) != 2) || (start == 2 && len(fields) != 3) {
			return decodedArchive{}, exit.New(exitUsage, "invalid archive record on line %d", start+i+1)
		}
		policy := store.Export
		encoded := fields[1]
		if start == 2 {
			policy = store.Policy(fields[1])
			encoded = fields[2]
		}
		value, err := base64.StdEncoding.Strict().DecodeString(encoded)
		if err != nil {
			return decodedArchive{}, exit.New(exitUsage, "invalid archive value encoding on line %d", start+i+1)
		}
		decoded.records = append(decoded.records, archiveRecord{name: fields[0], policy: policy, value: string(value)})
	}
	if err := validateArchiveRecords(decoded.records); err != nil {
		return decodedArchive{}, err
	}
	return decoded, nil
}

func encodeArchive(records []archiveRecord, created time.Time) ([]byte, error) {

	if created.IsZero() {
		return nil, exit.New(exitUsage, "archive creation timestamp is required")
	}
	if err := validateArchiveRecords(records); err != nil {
		return nil, err
	}
	records = slices.Clone(records)
	slices.SortFunc(records, func(a, b archiveRecord) int {
		return cmp.Compare(a.name, b.name)
	})
	var b strings.Builder
	b.WriteString("envctl-backup v2\n")
	fmt.Fprintf(&b, "created %s\n", created.UTC().Format(time.RFC3339))
	for _, record := range records {
		fmt.Fprintf(&b, "%s %s %s\n", record.name, record.policy, base64.StdEncoding.EncodeToString([]byte(record.value)))
	}
	return []byte(b.String()), nil
}

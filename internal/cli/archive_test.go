package cli

import (
	"testing"
	"time"

	"github.com/rcverse/envctl/internal/store"
)

func TestArchiveCodecV2ExactBytes(t *testing.T) {
	created := time.Date(2026, time.December, 10, 14, 30, 0, 0, time.UTC)
	records := []archiveRecord{
		{name: "ZEBRA", policy: store.Hidden, value: "synthetic-z"},
		{name: "ALPHA", policy: store.Export, value: "synthetic-a"},
	}
	got, err := encodeArchive(records, created)
	if err != nil {
		t.Fatalf("encodeArchive: %v", err)
	}
	want := "envctl-backup v2\n" +
		"created 2026-12-10T14:30:00Z\n" +
		"ALPHA export c3ludGhldGljLWE=\n" +
		"ZEBRA hidden c3ludGhldGljLXo=\n"
	if string(got) != want {
		t.Errorf("archive bytes = %q, want %q", got, want)
	}
}

func TestArchiveCodecRejectsInvalidRecords(t *testing.T) {
	created := time.Date(2026, time.December, 10, 14, 30, 0, 0, time.UTC)
	for _, tc := range []struct {
		label   string
		records []archiveRecord
		created time.Time
	}{
		{label: "empty archive", created: created},
		{label: "zero timestamp", records: []archiveRecord{{name: "ALPHA", policy: store.Export, value: "synthetic"}}},
		{label: "invalid name", created: created, records: []archiveRecord{{name: "BAD-NAME", policy: store.Export, value: "synthetic"}}},
		{label: "invalid policy", created: created, records: []archiveRecord{{name: "ALPHA", policy: "unknown", value: "synthetic"}}},
		{label: "empty value", created: created, records: []archiveRecord{{name: "ALPHA", policy: store.Export}}},
		{label: "multiline value", created: created, records: []archiveRecord{{name: "ALPHA", policy: store.Export, value: "two\nlines"}}},
		{label: "duplicate names", created: created, records: []archiveRecord{
			{name: "ALPHA", policy: store.Export, value: "first"},
			{name: "ALPHA", policy: store.Hidden, value: "second"},
		}},
	} {
		t.Run(tc.label, func(t *testing.T) {
			if _, err := encodeArchive(tc.records, tc.created); err == nil {
				t.Error("encodeArchive accepted invalid records")
			}
		})
	}
}

func TestArchiveCodecDecodesV2AndV1(t *testing.T) {
	v2 := "envctl-backup v2\n" +
		"created 2026-12-10T14:30:00Z\n" +
		"ALPHA export c3ludGhldGljLWE=\n" +
		"ZEBRA hidden c3ludGhldGljLXo=\n"
	archive, err := decodeArchive([]byte(v2))
	if err != nil {
		t.Fatalf("decode v2: %v", err)
	}
	wantCreated := time.Date(2026, time.December, 10, 14, 30, 0, 0, time.UTC)
	if !archive.created.Equal(wantCreated) || len(archive.records) != 2 {
		t.Fatalf("v2 metadata: created %v, %d records", archive.created, len(archive.records))
	}
	if archive.records[0].name != "ALPHA" || archive.records[0].policy != store.Export || archive.records[0].value != "synthetic-a" ||
		archive.records[1].name != "ZEBRA" || archive.records[1].policy != store.Hidden || archive.records[1].value != "synthetic-z" {
		t.Error("v2 records did not round-trip")
	}

	v1 := "envctl-backup v1\n" +
		"ZEBRA c3ludGhldGljLXo=\n" +
		"ALPHA c3ludGhldGljLWE=\n"
	archive, err = decodeArchive([]byte(v1))
	if err != nil {
		t.Fatalf("decode v1: %v", err)
	}
	if !archive.created.IsZero() || len(archive.records) != 2 {
		t.Fatalf("v1 metadata: created %v, %d records", archive.created, len(archive.records))
	}
	for _, record := range archive.records {
		if record.policy != store.Export {
			t.Errorf("v1 record %s has policy %s, want export", record.name, record.policy)
		}
	}
}

func TestArchiveCodecRejectsMalformedInput(t *testing.T) {
	for _, tc := range []struct {
		label string
		data  string
	}{
		{label: "empty input"},
		{label: "unsupported version", data: "envctl-backup v3\n"},
		{label: "empty v1", data: "envctl-backup v1\n"},
		{label: "empty v2", data: "envctl-backup v2\ncreated 2026-12-10T14:30:00Z\n"},
		{label: "missing created line", data: "envctl-backup v2\nALPHA export c3ludGhldGljLWE=\n"},
		{label: "non-UTC timestamp", data: "envctl-backup v2\ncreated 2026-12-10T15:30:00+01:00\nALPHA export c3ludGhldGljLWE=\n"},
		{label: "invalid name", data: "envctl-backup v1\nBAD-NAME c3ludGhldGljLWE=\n"},
		{label: "invalid policy", data: "envctl-backup v2\ncreated 2026-12-10T14:30:00Z\nALPHA unknown c3ludGhldGljLWE=\n"},
		{label: "invalid base64", data: "envctl-backup v1\nALPHA !!!!\n"},
		{label: "non-canonical base64", data: "envctl-backup v1\nALPHA c3ludGhldGljLWF=\n"},
		{label: "empty value", data: "envctl-backup v2\ncreated 2026-12-10T14:30:00Z\nALPHA export \n"},
		{label: "invalid value", data: "envctl-backup v1\nALPHA Cg==\n"},
		{label: "duplicate names", data: "envctl-backup v1\nALPHA c3ludGhldGljLWE=\nALPHA c3ludGhldGljLXo=\n"},
		{label: "extra whitespace", data: "envctl-backup v1\nALPHA  c3ludGhldGljLWE=\n"},
		{label: "blank record", data: "envctl-backup v1\nALPHA c3ludGhldGljLWE=\n\n"},
		{label: "missing final newline", data: "envctl-backup v1\nALPHA c3ludGhldGljLWE="},
	} {
		t.Run(tc.label, func(t *testing.T) {
			archive, err := decodeArchive([]byte(tc.data))
			if err == nil {
				t.Error("decodeArchive accepted malformed input")
			}
			if len(archive.records) != 0 || !archive.created.IsZero() {
				t.Error("decodeArchive returned partial output")
			}
		})
	}
}

package cli

import (
	"bufio"
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"
)

type conformanceCase struct {
	section    string
	kind       string
	occurrence int
	label      string
}

var (
	zshSectionPattern   = regexp.MustCompile(`^print -r -- "== ([0-9]+[a-z]?)\. (.*) =="$`)
	zshCommandPattern   = regexp.MustCompile(`^\s*expect_rc\s+[0-9]+\s+"([^"]+)"`)
	zshAssertionPattern = regexp.MustCompile(`\bpass\s+"([^"]+)"`)
	zshSkipPattern      = regexp.MustCompile(`\bprint -r -- "SKIP\s+([^"]+)"`)
)

func parseZshAcceptance(reader io.Reader) ([]conformanceCase, error) {
	var cases []conformanceCase
	section := "helpers"
	occurrences := map[string]int{}
	scanner := bufio.NewScanner(reader)
	for scanner.Scan() {
		line := scanner.Text()
		if match := zshSectionPattern.FindStringSubmatch(line); match != nil {
			section = match[1]
			cases = append(cases, conformanceCase{section: section, kind: "section", occurrence: 1, label: match[2]})
			continue
		}
		kind, label := "", ""
		if match := zshCommandPattern.FindStringSubmatch(line); match != nil {
			kind, label = "command", match[1]
		} else if match := zshAssertionPattern.FindStringSubmatch(line); match != nil {
			kind, label = "assertion", match[1]
		} else if match := zshSkipPattern.FindStringSubmatch(line); match != nil {
			kind, label = "skip", match[1]
		}
		if kind == "" {
			continue
		}
		key := section + "\x00" + kind + "\x00" + label
		occurrences[key]++
		cases = append(cases, conformanceCase{section: section, kind: kind, occurrence: occurrences[key], label: label})
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return cases, nil
}

func parseConformanceInventory(reader io.Reader) ([]conformanceCase, error) {
	csvReader := csv.NewReader(reader)
	csvReader.Comma = '\t'
	records, err := csvReader.ReadAll()
	if err != nil {
		return nil, err
	}
	if len(records) == 0 || strings.Join(records[0], ",") != "section,kind,occurrence,label" {
		return nil, fmt.Errorf("invalid source-inventory header")
	}
	var cases []conformanceCase
	for line, record := range records[1:] {
		if len(record) != 4 {
			return nil, fmt.Errorf("source inventory line %d has %d fields", line+2, len(record))
		}
		occurrence, err := strconv.Atoi(record[2])
		if err != nil || occurrence < 1 {
			return nil, fmt.Errorf("source inventory line %d has invalid occurrence", line+2)
		}
		cases = append(cases, conformanceCase{section: record[0], kind: record[1], occurrence: occurrence, label: record[3]})
	}
	return cases, nil
}

func readConformanceInventory(t *testing.T, path string) []conformanceCase {
	t.Helper()
	file, err := os.Open(path)
	if err != nil {
		t.Fatalf("open source inventory: %v", err)
	}
	defer file.Close()
	cases, err := parseConformanceInventory(file)
	if err != nil {
		t.Fatalf("parse source inventory: %v", err)
	}
	return cases
}

func conformanceCaseDiff(have, want []conformanceCase) (missing, unexpected []conformanceCase) {
	haveSet := map[conformanceCase]bool{}
	wantSet := map[conformanceCase]bool{}
	for _, item := range have {
		haveSet[item] = true
	}
	for _, item := range want {
		wantSet[item] = true
	}
	for item := range wantSet {
		if !haveSet[item] {
			missing = append(missing, item)
		}
	}
	for item := range haveSet {
		if !wantSet[item] {
			unexpected = append(unexpected, item)
		}
	}
	sortConformanceCases(missing)
	sortConformanceCases(unexpected)
	return missing, unexpected
}

func sortConformanceCases(cases []conformanceCase) {
	sort.Slice(cases, func(i, j int) bool {
		if cases[i].section != cases[j].section {
			return cases[i].section < cases[j].section
		}
		if cases[i].kind != cases[j].kind {
			return cases[i].kind < cases[j].kind
		}
		if cases[i].label != cases[j].label {
			return cases[i].label < cases[j].label
		}
		return cases[i].occurrence < cases[j].occurrence
	})
}

func TestConformanceSourceInventoryMatchesZsh(t *testing.T) {
	inventory := readConformanceInventory(t, "conformance/source-inventory.tsv")
	if len(inventory) == 0 {
		t.Fatal("source inventory is empty")
	}
	source, err := os.Open("../envctl/acceptance.sh")
	if os.IsNotExist(err) {
		t.Log("zsh checkout unavailable; checked-in source inventory is the comparison baseline")
		return
	}
	if err != nil {
		t.Fatalf("open zsh acceptance source: %v", err)
	}
	defer source.Close()
	actual, err := parseZshAcceptance(source)
	if err != nil {
		t.Fatalf("parse zsh acceptance source: %v", err)
	}
	missing, unexpected := conformanceCaseDiff(inventory, actual)
	if len(missing) != 0 || len(unexpected) != 0 {
		t.Errorf("source inventory drift: %d missing, %d unexpected", len(missing), len(unexpected))
	}
}

func TestConformanceCheckerDetectsMissingAndCanaryRows(t *testing.T) {
	source := `pass "helper assertion"
print -r -- "== 1. synthetic section =="
expect_rc 0 "synthetic command" true
pass "synthetic assertion"
`
	actual, err := parseZshAcceptance(strings.NewReader(source))
	if err != nil {
		t.Fatalf("parse synthetic source: %v", err)
	}
	if len(actual) != 4 {
		t.Fatalf("synthetic source produced %d cases, want 4", len(actual))
	}
	missing, unexpected := conformanceCaseDiff(actual[:3], actual)
	if len(missing) != 1 || missing[0].label != "synthetic assertion" || len(unexpected) != 0 {
		t.Errorf("missing-row canary failed: missing %v, unexpected %v", missing, unexpected)
	}
	canary := append(append([]conformanceCase{}, actual...), conformanceCase{section: "1", kind: "assertion", occurrence: 1, label: "unexpected canary"})
	missing, unexpected = conformanceCaseDiff(canary, actual)
	if len(missing) != 0 || len(unexpected) != 1 || unexpected[0].label != "unexpected canary" {
		t.Errorf("unexpected-row canary failed: missing %v, unexpected %v", missing, unexpected)
	}
}

type conformanceRow struct {
	conformanceCase
	disposition string
	evidence    string
	notes       string
}

func readConformanceMatrix(t *testing.T, path string) []conformanceRow {
	t.Helper()
	file, err := os.Open(path)
	if err != nil {
		t.Fatalf("open conformance matrix: %v", err)
	}
	defer file.Close()
	csvReader := csv.NewReader(file)
	csvReader.Comma = '\t'
	records, err := csvReader.ReadAll()
	if err != nil {
		t.Fatalf("parse conformance matrix: %v", err)
	}
	if len(records) == 0 || strings.Join(records[0], ",") != "section,kind,occurrence,label,disposition,evidence,notes" {
		t.Fatalf("invalid conformance matrix header")
	}
	var rows []conformanceRow
	for line, record := range records[1:] {
		if len(record) != 7 {
			t.Fatalf("conformance matrix line %d has %d fields", line+2, len(record))
		}
		occurrence, err := strconv.Atoi(record[2])
		if err != nil || occurrence < 1 {
			t.Fatalf("conformance matrix line %d has invalid occurrence", line+2)
		}
		rows = append(rows, conformanceRow{
			conformanceCase: conformanceCase{section: record[0], kind: record[1], occurrence: occurrence, label: record[3]},
			disposition:     record[4],
			evidence:        record[5],
			notes:           record[6],
		})
	}
	return rows
}

func goTestNames(t *testing.T) map[string]bool {
	t.Helper()
	paths, err := filepath.Glob("internal/*/*_test.go")
	if err != nil {
		t.Fatalf("list Go tests: %v", err)
	}
	pattern := regexp.MustCompile(`(?m)^func (Test[A-Za-z0-9_]+)\(`)
	names := map[string]bool{}
	for _, path := range paths {
		content, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("read Go tests %s: %v", path, err)
		}
		for _, match := range pattern.FindAllSubmatch(content, -1) {
			names[string(match[1])] = true
		}
	}
	return names
}

func validateConformanceRow(row conformanceRow, tests map[string]bool) error {
	switch row.disposition {
	case "ported":
		if row.evidence == "" {
			return fmt.Errorf("ported row has no Go evidence")
		}
	case "adapted":
		if row.notes == "" {
			return fmt.Errorf("adapted row has no approved behavioural difference")
		}
	case "retired":
		if row.evidence != "contract:umbrella" || !strings.HasPrefix(row.notes, "Non-goal:") {
			return fmt.Errorf("retirement is not tied to an approved umbrella Non-goal")
		}
		return nil
	default:
		return fmt.Errorf("unknown disposition %q", row.disposition)
	}
	for _, evidence := range strings.Split(row.evidence, ";") {
		if strings.HasPrefix(evidence, "contract:") && row.disposition == "adapted" {
			continue
		}
		if strings.HasPrefix(evidence, "unit:") || strings.HasPrefix(evidence, "acceptance:") {
			name := strings.SplitN(evidence, ":", 2)[1]
			if !tests[name] {
				return fmt.Errorf("evidence test %s does not exist", name)
			}
			continue
		}
		return fmt.Errorf("invalid Go evidence %q", evidence)
	}
	return nil
}

func TestConformanceMatrixAccountsForEveryCase(t *testing.T) {
	inventory := readConformanceInventory(t, "conformance/source-inventory.tsv")
	rows := readConformanceMatrix(t, "conformance/matrix.tsv")
	var sourceRows []conformanceCase
	enhancements := 0
	for _, row := range rows {
		if row.section == "go" && row.kind == "enhancement" {
			enhancements++
			continue
		}
		sourceRows = append(sourceRows, row.conformanceCase)
	}
	missing, unexpected := conformanceCaseDiff(sourceRows, inventory)
	if len(missing) != 0 || len(unexpected) != 0 {
		t.Errorf("matrix coverage drift: %d missing, %d unexpected", len(missing), len(unexpected))
	}
	if enhancements < 7 {
		t.Errorf("matrix has %d Go enhancement rows, want at least 7", enhancements)
	}
}

func TestConformanceMatrixEvidenceAndDispositions(t *testing.T) {
	tests := goTestNames(t)
	for _, row := range readConformanceMatrix(t, "conformance/matrix.tsv") {
		if err := validateConformanceRow(row, tests); err != nil {
			t.Errorf("%s %s %s: %v", row.section, row.kind, row.label, err)
		}
	}
}

func TestConformanceCheckerRejectsInvalidDispositionAndEvidence(t *testing.T) {
	tests := map[string]bool{"TestGood": true}
	row := conformanceRow{
		conformanceCase: conformanceCase{section: "1", kind: "assertion", occurrence: 1, label: "canary"},
		disposition:     "ported",
		evidence:        "unit:TestMissing",
	}
	if err := validateConformanceRow(row, tests); err == nil {
		t.Error("missing evidence test passed the canary")
	}
	row.disposition = "unknown"
	row.evidence = "unit:TestGood"
	if err := validateConformanceRow(row, tests); err == nil {
		t.Error("unknown disposition passed the canary")
	}
	row.disposition = "retired"
	row.evidence = "unit:TestGood"
	if err := validateConformanceRow(row, tests); err == nil {
		t.Error("unapproved retirement passed the canary")
	}
}

package cli

import (
	"fmt"
	"regexp"
	"strings"
	"testing"
	"unicode"

	"github.com/rcverse/envctl/internal/render"
)

var (
	terminalCodes = regexp.MustCompile("\x1b\\[[0-9;?]*[A-Za-z]")
	pageHeading   = regexp.MustCompile(`^[◇◆▤⇩✎◈→?] \S`)
	taskName      = regexp.MustCompile(`^  [A-Z0-9][^.:?]*$`)
	markedLine    = regexp.MustCompile(`^  [✓⚠✗•] \S`)
	pageCommand   = regexp.MustCompile(`eval "\$\(envctl .*\)"|envctl [a-z-]+.*$`)
	oldWords      = regexp.MustCompile(`(?i)\bcredentials?\b|\barchives?\b|names index|command failed|shell[- ]export|\bhidden from\b`)
)

// scopesExplained starts the one gap that opens no section. Without it, the lines that explain a scope under migrate's
// list look like more keys.
const scopesExplained = "  ◆ Shell     loads in every new terminal"

// layoutFaults holds one page of a screen against the rules every page follows. Help keeps its own
// layout after its title, so it has its own test.
func layoutFaults(screen string, width int) []string {
	var faults []string
	fault := func(line int, format string, args ...any) {
		faults = append(faults, fmt.Sprintf("line %d: ", line+1)+fmt.Sprintf(format, args...))
	}
	screen = terminalCodes.ReplaceAllString(strings.ReplaceAll(screen, "\r\n", "\n"), "")
	lines := strings.Split(strings.TrimSuffix(screen, "\n"), "\n")
	seen := map[string]bool{}
	titles := 0
	chosen := false // the section above is a menu on the home page, with the row that the user chose
	for i, line := range lines {
		previous := ""
		if i > 0 {
			previous = lines[i-1]
		}
		if strings.TrimSpace(line) == "" {
			if i == 0 || i == len(lines)-1 || strings.TrimSpace(previous) == "" {
				fault(i, "a blank line that parts nothing")
			} else if next := lines[i+1]; !pageHeading.MatchString(next) && !strings.HasPrefix(next, scopesExplained) && !(lines[0] == "✦ ENVCTL" && (chosen || taskName.MatchString(next))) {
				fault(i, "a blank line that starts no section")
			}
			chosen = false
			continue
		}
		indent := len(line) - len(strings.TrimLeft(line, " "))
		text := strings.TrimSpace(line)
		chosen = chosen || strings.HasPrefix(line, "  > ")
		switch {
		case strings.Contains(line, "✦ ENVCTL"):
			titles++
			if i > 0 || indent > 0 || titles > 1 {
				fault(i, "a title that does not open the page")
			}
		case pageHeading.MatchString(line):
			if strings.TrimSpace(previous) != "" {
				fault(i, "a heading with no blank line above it")
			}
			if i+1 == len(lines) || strings.TrimSpace(lines[i+1]) == "" {
				fault(i, "a heading over nothing")
			}
		case indent < 2 || indent == 3:
			fault(i, "text at column %d", indent)
		}
		if strings.Contains(line, "[y/N]") && !strings.HasPrefix(line, "  ? ") && !strings.HasPrefix(line, "    ") {
			fault(i, "a question without its mark")
		}
		if render.Width(line) > width && strings.Contains(strings.TrimSpace(pageCommand.ReplaceAllString(text, "")), " ") {
			fault(i, "%d columns wide", render.Width(line))
		}
		if word := oldWords.FindString(line); word != "" {
			fault(i, "it says %q", word)
		}
		if markedLine.MatchString(line) {
			whole := strings.Join(strings.Fields(strings.Join(lines[i:min(len(lines), i+4)], " ")), " ")
			if first := []rune(text)[2]; unicode.IsLower(first) && !strings.HasPrefix(string([]rune(text)[2:]), "envctl ") && !strings.Contains(text, "   ") {
				fault(i, "a sentence with no capital")
			}
			if !strings.ContainsAny(whole, ".?!:") && !strings.Contains(text, "   ") {
				fault(i, "a sentence with no end")
			}
		}
		if strings.Contains(line, "..") && !strings.Contains(line, "...") {
			fault(i, "two full stops")
		}
		if indent >= 4 && i > 0 && strings.TrimSpace(previous) == "" {
			fault(i, "a part that starts with a continued line")
		}
		if sentence := strings.TrimLeft(text, "✓⚠✗•→? "); strings.HasSuffix(sentence, ".") && len(sentence) > 24 {
			if seen[sentence] {
				fault(i, "said twice")
			}
			seen[sentence] = true
		}
	}
	if titles != 1 {
		faults = append(faults, fmt.Sprintf("%d titles", titles))
	}
	return faults
}

func wantLayout(t *testing.T, label, screen string, width int) {
	t.Helper()
	for _, fault := range layoutFaults(screen, width) {
		t.Errorf("%s: %s in\n%s", label, fault, screen)
	}
}

// The check itself must see each fault that 0.6.0 had.
func TestLayoutCheckSeesFaults(t *testing.T) {
	const good = "✦ ENVCTL / REMOVE\n  Remove a key\n  ? Remove A? [y/N] y\n  ✓ Removed A.\n"
	if faults := layoutFaults(good, 80); faults != nil {
		t.Fatalf("a good page has faults: %v", faults)
	}
	long := strings.Repeat("word ", 20)
	for want, page := range map[string]string{
		"title":            good + "\n✦ ENVCTL / ERROR\n",
		"parts nothing":    good + "\n\n▤ Plan\n  A\n",
		"line 3: a blank":  strings.Replace(good, "  ? ", "\n  ? ", 1),
		"line 4: a blank":  strings.Replace(good, "  ✓ ", "\n  ✓ ", 1),
		"line 5: a blank":  good + "\n  ✓ Removed B.\n",
		"line 6: a blank":  good + "  ✓ Removed B.\n\n  A task's name\n",
		"over nothing":     good + "\n▤ Resolved plan\n",
		"column 0":         good + "Remove A?\n",
		"without its mark": strings.Replace(good, "  ? ", "  ", 1),
		"no blank line":    good + "▤ Plan\n  A\n",
		"columns wide":     good + "  " + long + "\n",
		"it says":          good + "    Create an archive.\n",
		"said twice":       good + "    The stored value differs here.\n    The stored value differs here.\n",
		"no capital":       good + "  ✓ removed A.\n",
		"no end":           good + "  ✓ Removed A\n",
		"two full stops":   good + "  ✓ Removed B..\n",
		"continued line":   good + "\n    A_NAME\n",
	} {
		if !strings.Contains(strings.Join(layoutFaults(page, 80), "\n"), want) {
			t.Errorf("no fault says %q for\n%s", want, page)
		}
	}
	const home = "✦ ENVCTL\n  1 key saved on this Mac\n\n→ Next\n  > Save a key\n\n  Give the key a name.\n  ✎ Name: A\n\n  Save a key\n\n◇ Key\n  A\n"
	if faults := layoutFaults(home, 80); faults != nil {
		t.Errorf("a task chosen on the home page starts a section: %v", faults)
	}
	if faults := layoutFaults(strings.Replace(home, "  ✎", "\n  ✎", 1), 80); len(faults) != 1 {
		t.Errorf("a gap inside that task is one fault, not %v", faults)
	}
	if faults := layoutFaults(good+"    envctl run --only A_LONG_NAME_THAT_GOES_ON_AND_ON_AND_ON_AND_ON_AND_ON_AND_ON -- COMMAND\n", 40); faults != nil {
		t.Errorf("a whole command is no fault: %v", faults)
	}
}

package cli

import (
	"go/ast"
	"go/constant"
	"go/parser"
	"go/token"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/rcverse/envctl/internal/entry"
)

// gap stands in a message for a part that envctl fills in.
const gap = "\x00"

// everyMessage is every text in the source that envctl can print, one on each line, with a gap for each part that it fills in.
func everyMessage(t *testing.T) string {
	t.Helper()
	var paths []string
	for _, folder := range []string{"archive", "cli", "doctor", "projects", "skill", "startup", "store"} {
		found, err := filepath.Glob(filepath.Join("internal", folder, "*.go"))
		if err != nil || len(found) == 0 {
			t.Fatalf("no source in %s: %v", folder, err)
		}
		paths = append(paths, found...)
	}
	named := map[string]ast.Expr{}
	var sources []*ast.File
	for _, path := range paths {
		if strings.HasSuffix(path, "_test.go") {
			continue
		}
		source, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		sources = append(sources, source)
		for _, declared := range source.Decls {
			if declared, ok := declared.(*ast.GenDecl); ok && declared.Tok == token.CONST {
				for _, spec := range declared.Specs {
					for i, value := range spec.(*ast.ValueSpec).Values {
						named[spec.(*ast.ValueSpec).Names[i].Name] = value
					}
				}
			}
		}
	}
	delete(named, "envctlVersion") // it changes with each release
	var text func(ast.Expr) string
	text = func(e ast.Expr) string {
		switch e := e.(type) {
		case *ast.BasicLit:
			if e.Kind == token.STRING {
				return constant.StringVal(constant.MakeFromLiteral(e.Value, e.Kind, 0))
			}
		case *ast.BinaryExpr:
			return text(e.X) + text(e.Y)
		case *ast.Ident:
			if value := named[e.Name]; value != nil {
				return text(value)
			}
		}
		return gap
	}
	var all strings.Builder
	for _, source := range sources {
		ast.Inspect(source, func(node ast.Node) bool {
			switch node.(type) {
			case *ast.BasicLit, *ast.BinaryExpr:
				all.WriteString(strings.ReplaceAll(text(node.(ast.Expr)), "\n", " ") + "\n")
			}
			return true
		})
	}
	window := entry.Script("/d", "NAME", true, time.Minute, "") + entry.PeekScript("/d", "NAME", true, time.Minute)
	all.WriteString(regexp.MustCompile(`\$\{[^}]*\}|\$\w+`).ReplaceAllString(window, gap))
	return regexp.MustCompile(`%(?:\[\d\])?[sqvd]`).ReplaceAllString(all.String(), gap)
}

// quotedPart is a part of a quote that stands for what envctl fills in.
var quotedPart = regexp.MustCompile(`\bNAME\b|\bFILE\b|"lst"|…|~/\.zshrc|\b2\b`)

// isSaid reports whether envctl can print a quote.
func isSaid(messages, quote string) bool {
	pattern, at := "", 0
	for _, part := range quotedPart.FindAllStringIndex(quote, -1) {
		pattern += regexp.QuoteMeta(quote[at:part[0]]) + "(?:" + gap + "|" + regexp.QuoteMeta(quote[part[0]:part[1]]) + ")"
		at = part[1]
	}
	return regexp.MustCompile(pattern + regexp.QuoteMeta(quote[at:])).MatchString(messages)
}

// TestTroubleshootingQuotesEnvctl compares each message that the guide quotes with the source, on a screen and in plain output.
func TestTroubleshootingQuotesEnvctl(t *testing.T) {
	guide := readPublicDocument(t, "docs/troubleshooting.md")
	messages := everyMessage(t)
	_, table, _ := strings.Cut(guide, "\n|---|---|---|\n")
	table, _, _ = strings.Cut(table, "\n\n")
	quoted := regexp.MustCompile("`([^`]+)`")
	var quotes []string
	for _, row := range strings.Split(table, "\n") {
		for _, cell := range strings.Split(row, "|")[1:3] {
			quotes = append(quotes, quoted.FindStringSubmatch(cell)[1])
		}
	}
	// A screen's words are bold, and the plain ones follow in brackets.
	for _, message := range regexp.MustCompile("\\*\\*`([^`]+)`\\*\\*(?: \\(([^)]*`)\\))?").FindAllStringSubmatch(guide, -1) {
		quotes = append(quotes, message[1])
		for _, plain := range quoted.FindAllStringSubmatch(message[2], -1) {
			quotes = append(quotes, plain[1])
		}
	}
	if len(quotes) < 90 {
		t.Errorf("found only %d quotes in the guide", len(quotes))
	}
	for _, quote := range quotes {
		if !isSaid(messages, quote) {
			t.Errorf("the guide quotes %q, and envctl has no such message", quote)
		}
	}
}

// releasedHeadings are the addresses in the guides of version 0.8.0. Released copies of the skill, the release notes and
// people's own links point at them.
var releasedHeadings = map[string]string{
	"docs/install.md": `
## Install with Go
## Build from source
## Install on Linux
## Check that it worked
## Update
### Homebrew
### Go
### From source
### Linux
### Then review the bundled skill
## Uninstall
### Delete your keys first (optional)
### Remove the program
### Remove the startup line and the skill
`,
	"docs/agent-setup.md": `
## Install the skill
### With npx skills
## Give your agent a standing instruction
## Ask for what you need
## What the skill tells your agent
## Use it with Claude Code’s sandbox
## What the skill can’t do
`,
	"docs/for-agents.md": `
## 1. Check that envctl fits
## 2. Read the skill before you install anything
## 3. Look at what is there
## 4. Propose the installation and wait for a yes
## 5. Check the installation
## 6. Offer to save the skill
## 7. Return to the task, if there is one
`,
	"docs/usage.md": `
## Add a key
## Choose Shell or Command
## Give a key to one program
### When the program wants another name
### When a program prints a key
## Load Shell keys in every new terminal
## Move a key out of .env or ~/.zshrc
### Keys in your zsh startup files
### Keys in a project's .env file
### Afterwards
## See what is saved
## Check which key you saved
## Replace a key
## Change a key's scope
## Remove a key
## Try it with a made-up key
## What you can store
## Use envctl in scripts and special setups
<a id="export-in-your-own-shell">
`,
	"docs/recovery.md": `
## Move your keys to another Mac
### 1. Back up on this Mac
### 2. Preview on the other Mac
### 3. Restore
### 4. Set up the rest
## Choose what happens to conflicts
## Choose what goes into a backup
## Back up without a passphrase
## Check that your backup is current
## Load keys on Linux
## Import an old zsh backup
<a id="load-on-linux-without-write-back">
`,
	"docs/troubleshooting.md": `
## Take a first look
## My program can't find the key
## Entry window problems
## Migrate problems
## Doctor findings
## Backup, restore and load problems
## Installation and skill problems
## Exit codes
`,
	"docs/security.md": `
## Five common misunderstandings
## Who can read a key, and when
## What you need to protect yourself
## Where values are stored
## How a typed key travels
## How a program's output is masked
## The five ways a full value leaves envctl
## Restoring from a backup
## macOS and Linux
## Release files
## Report a problem
`,
}

func TestReleasedAddressesStillLead(t *testing.T) {
	for path, headings := range releasedHeadings {
		anchors := markdownAnchors(readPublicDocument(t, path))
		for heading := range markdownAnchors(headings) {
			if !anchors[heading] {
				t.Errorf("%s has no place for #%s, which version 0.8.0 had", path, heading)
			}
		}
	}
}

// TestGuidesUseTheReadersWords holds what a guide says to the table in docs/design.md. Code in a guide is a name to type, or a plain message.
func TestGuidesUseTheReadersWords(t *testing.T) {
	code := regexp.MustCompile("(?s)```.*?```|`[^`]*`|\\]\\([^)]*\\)|<a id=[^>]*>")
	for _, path := range userGuides {
		content := readPublicDocument(t, path)
		content = strings.ReplaceAll(strings.ReplaceAll(content, `"credential"`, ""), `"archive"`, "") // the two words of plain messages, explained
		if term := avoided(code.ReplaceAllString(content, "")); term != "" {
			t.Errorf("%s says %q", path, term)
		}
		for _, old := range []string{"checkout", "STRIPE", "e2e"} {
			if strings.Contains(content, old) {
				t.Errorf("%s shows another example: %q", path, old)
			}
		}
	}
}

var userGuides = []string{"docs/README.md", "docs/first-key.md", "docs/install.md", "docs/agent-setup.md", "docs/usage.md", "docs/move-keys.md", "docs/recovery.md", "docs/troubleshooting.md", "docs/scripts.md"}

// TestGuidesAreListed fails for a guide that the list of guides leaves out.
func TestGuidesAreListed(t *testing.T) {
	list := readPublicDocument(t, "docs/README.md")
	record := []string{"docs/README.md", "docs/context.md", "docs/deferrals.md", "docs/irreversibles.md"} // the record of the work, not guides
	for _, pattern := range []string{"docs/*.md", "docs/maintainers/*.md"} {
		paths, err := filepath.Glob(pattern)
		if err != nil || len(paths) == 0 {
			t.Fatalf("no page matches %s: %v", pattern, err)
		}
		for _, path := range paths {
			if !slices.Contains(record, path) && !strings.Contains(list, "]("+strings.TrimPrefix(path, "docs/")+")") {
				t.Errorf("docs/README.md does not list %s", path)
			}
		}
	}
}

package cli

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/rcverse/envctl/internal/archive"
	"github.com/rcverse/envctl/internal/store"
)

var markdownLinkPattern = regexp.MustCompile(`\[[^]]+\]\(([^)]+)\)`)
var shellBlockPattern = regexp.MustCompile("(?s)```sh\\n(.*?)```")
var shellCommandPattern = regexp.MustCompile(`(?m)^[ \t]*envctl(?:[ \t]+--no-interaction)?[ \t]+([a-z]+)`)
var inlineCommandPattern = regexp.MustCompile("`envctl(?: --no-interaction)? ([a-z]+)[^`]*`")

func TestPublicDocumentationCoverage(t *testing.T) {
	required := map[string][]string{
		"README.md": {
			"# envctl",
			"docs/images/command.gif",
			"can get any saved key",
			"macOS’s own `security` tool",
			"nothing asks you first",
			"https://github.com/rcverse/envctl/blob/main/docs/for-agents.md",
			"macOS",
			"Linux",
			`eval "$(envctl export)"`,
			"docs/images/entry.gif",
			"brew install rcverse/tap/envctl\nenvctl skill\n",
			"asks before it adds anything",
			"to wait for your yes twice: before it installs envctl, and before it adds the skill",
			"docs/install.md",
			"docs/agent-setup.md",
			"docs/usage.md",
			"docs/recovery.md",
			"docs/troubleshooting.md",
			"docs/security.md",
		},
		"docs/install.md": {
			"Go 1.27",
			`go build -trimpath -o "$HOME/.local/bin/envctl" .`,
			"envctl skill --dry-run",
			"## Update",
			"## Uninstall",
			"macOS",
			"Linux",
		},
		"docs/agent-setup.md": {
			"https://github.com/rcverse/envctl/blob/main/docs/for-agents.md",
			"npx skills add rcverse/envctl --skill envctl",
			"envctl skill --print",
			"envctl skill --dry-run",
			"envctl skill --yes",
		},
		"docs/for-agents.md": {
			"../operator-skill/SKILL.md",
			"command -v envctl",
			"brew install rcverse/tap/envctl",
			"envctl skill --print",
			"envctl skill --dry-run",
			"envctl doctor",
		},
		"docs/first-key.md": {
			"images/entry.gif",
			"brew install rcverse/tap/envctl",
			"envctl set OPENAI_API_KEY",
			"envctl run --only OPENAI_API_KEY -- python transcribe.py ~/Memos",
		},
		"docs/usage.md": {
			"images/entry.gif",
			"envctl scope OPENAI_API_KEY command",
			"envctl scope OPENAI_API_KEY shell",
			"envctl set OPENAI_API_KEY",
			"envctl ask OPENAI_API_KEY",
			"envctl peek OPENAI_API_KEY",
			"envctl remove OPENAI_API_KEY --yes",
			"envctl export --only OPENAI_API_KEY",
			"envctl run --only OPENAI_API_KEY -- python transcribe.py ~/Memos",
			"--raw-output",
			"envctl doctor",
		},
		"docs/move-keys.md": {
			"envctl migrate --undo",
			"envctl scan ~/Projects",
			"Do not ask an agent to do it",
			"at the service that issued it",
		},
		"docs/scripts.md": {
			"envctl list --json",
			"envctl manifest",
			"envctl hide OPENAI_API_KEY",
			"envctl unhide OPENAI_API_KEY",
			"--no-interaction",
			"ENVCTL_DIR",
			"ENVCTL_SERVICE",
		},
		"docs/recovery.md": {
			"envctl backup",
			"envctl restore FILE --dry-run",
			"--overwrite OPENAI_API_KEY",
			"--keep DATABASE_URL",
			"envctl-backup v1",
			"envctl load --identity PATH FILE",
			"Linux",
			"write-back",
			"values are not checked",
		},
		"docs/troubleshooting.md": {
			"envctl doctor",
			"index lock unavailable",
			"new terminal",
			"passphrase",
			"backup",
			"never repairs",
			"Exit codes",
		},
	}
	for path, wants := range required {
		t.Run(path, func(t *testing.T) {
			content := readPublicDocument(t, path)
			for _, want := range wants {
				if !strings.Contains(content, want) {
					t.Errorf("%s missing %q", path, want)
				}
			}
		})
	}
}

func TestPublicDocumentationLinksAndExamples(t *testing.T) {
	messages := everyMessage(t)
	for _, path := range []string{"README.md", "SECURITY.md", "docs/install.md", "docs/agent-setup.md", "docs/for-agents.md", "docs/README.md", "docs/first-key.md", "docs/usage.md", "docs/move-keys.md", "docs/scripts.md", "docs/recovery.md", "docs/security.md", "docs/troubleshooting.md", "docs/maintainers/release.md", "docs/maintainers/cutover.md", "docs/maintainers/linux-rehearsal.md", "docs/maintainers/website-design.md", "docs/design.md", "docs/product.md", "operator-skill/SKILL.md"} {
		t.Run(path, func(t *testing.T) {
			content := readPublicDocument(t, path)
			for _, match := range markdownLinkPattern.FindAllStringSubmatch(content, -1) {
				target := strings.Split(match[1], "#")[0]
				if target == "" || strings.Contains(target, "://") || strings.HasPrefix(target, "mailto:") {
					continue
				}
				resolved := filepath.Join(filepath.Dir(path), target)
				if _, err := os.Stat(resolved); err != nil {
					t.Errorf("link %q does not resolve: %v", match[1], err)
				}
			}
			for _, match := range markdownLinkPattern.FindAllStringSubmatch(content, -1) {
				if guide := siteRepositoryPattern.FindStringSubmatch(match[1]); guide != nil {
					target, err := os.ReadFile(guide[1])
					if err != nil || (guide[2] != "" && !markdownAnchors(string(target))[guide[2]]) {
						t.Errorf("link %q points at a page or heading this repository does not have", match[1])
					}
					continue
				}
				target, anchor, found := strings.Cut(match[1], "#")
				if !found || strings.Contains(target, "://") {
					continue
				}
				page := path
				if target != "" {
					page = filepath.Join(filepath.Dir(path), target)
				}
				if !markdownAnchors(readPublicDocument(t, page))[anchor] {
					t.Errorf("link %q points at a heading that does not exist", match[1])
				}
			}
			checkCommand := func(command string) {
				if !slices.Contains(commandNames, command) {
					t.Errorf("unknown envctl command in example: %q", command)
				}
			}
			for _, block := range shellBlockPattern.FindAllStringSubmatch(content, -1) {
				for _, command := range shellCommandPattern.FindAllStringSubmatch(block[1], -1) {
					checkCommand(command[1])
				}
			}
			for _, command := range inlineCommandPattern.FindAllStringSubmatch(content, -1) {
				if path == "docs/troubleshooting.md" && isSaid(messages, strings.Trim(command[0], "`")) {
					continue // a message that starts with envctl's name
				}
				checkCommand(command[1])
			}
		})
	}
}

var markdownHeadingPattern = regexp.MustCompile(`(?m)^#{1,6} +(.+?) *$`)
var markdownIDPattern = regexp.MustCompile(`<a id="([^"]+)">`)
var markdownSlugPattern = regexp.MustCompile(`[^\p{L}\p{N}_ -]`)

// markdownAnchors lists the headings a link can point at, named the way GitHub names them.
func markdownAnchors(content string) map[string]bool {
	anchors := map[string]bool{}
	for _, match := range markdownHeadingPattern.FindAllStringSubmatch(content, -1) {
		slug := markdownSlugPattern.ReplaceAllString(strings.ToLower(match[1]), "")
		anchors[strings.ReplaceAll(slug, " ", "-")] = true
	}
	for _, match := range markdownIDPattern.FindAllStringSubmatch(content, -1) {
		anchors[match[1]] = true
	}
	return anchors
}

func TestPublicDocumentationAgentInstruction(t *testing.T) {
	readme := readPublicDocument(t, "README.md")
	_, body, found := strings.Cut(readme, "```markdown\n")
	snippet, _, closed := strings.Cut(body, "\n```")
	if !found || !closed || !strings.Contains(snippet, "envctl ask NAME") ||
		!strings.Contains(readPublicDocument(t, "operator-skill/SKILL.md"), snippet) {
		t.Fatal("README and operator skill must offer the same standing instruction")
	}
}

func TestPublicDocumentationSourceCommands(t *testing.T) {
	required := map[string][]string{
		"README.md": {
			"brew install rcverse/tap/envctl",
			"envctl " + envctlVersion,
			"not notarised",
		},
		"docs/agent-setup.md": {
			"npx skills add rcverse/envctl --skill envctl",
		},
		"docs/install.md": {
			`go build -trimpath -o "$HOME/.local/bin/envctl" .`,
			"git pull --ff-only",
			`rm "$HOME/.local/bin/envctl"`,
			`rm -rf "$HOME/.agents/skills/envctl"`,
			`rm -f "$HOME/.claude/skills/envctl"`,
			"does **not** delete your keys",
			"git clone https://github.com/rcverse/envctl.git",
			"brew install rcverse/tap/envctl",
			"brew upgrade envctl",
			"brew uninstall envctl",
			"https://github.com/rcverse/envctl/releases/download/v" + envctlVersion + "/SHA256SUMS",
			"envctl_" + envctlVersion + "_linux_amd64",
			"sha256sum -c -",
			"go install github.com/rcverse/envctl@v" + envctlVersion,
			"not notarised",
		},
	}
	for path, wants := range required {
		content := readPublicDocument(t, path)
		for _, want := range wants {
			if !strings.Contains(content, want) {
				t.Errorf("%s install lifecycle missing %q", path, want)
			}
		}
		for _, forbidden := range []string{"curl -fsSL", "not yet chosen", "No repository host"} {
			if strings.Contains(content, forbidden) {
				t.Errorf("%s contains unpublished-release wording or a piped installer %q", path, forbidden)
			}
		}
	}
}

func TestReleaseRunbooks(t *testing.T) {
	required := map[string][]string{
		"docs/maintainers/release.md": {
			"scripts/release-candidate",
			"SHA256SUMS",
			"go test -tags=acceptance -count=1 ./...",
			"TestCleanRepositoryMigration",
			"TestReleaseCandidateReproductionAndPackageSmoke",
			"public-files.txt",
			"real Linux headless-load rehearsal",
			"not accepted",
			"publication",
			"owner",
			"## Reproduce a release",
			"GOTOOLCHAIN=",
			".github/workflows/release.yml",
			"/release",
			"scripts/set-version",
			"scripts/homebrew-formula",
			"`release` environment",
			"immutable releases",
			"rcverse/homebrew-tap",
			"private acceptance scan",
			"never replaced",
		},
		"docs/maintainers/cutover.md": {
			"explicit owner approval",
			"real-credential migration",
			"rollback",
			"zsh",
			"does not perform",
		},
		"docs/maintainers/linux-rehearsal.md": {
			"scripts/linux-headless-rehearsal",
			"wrong identity",
			"corrupt",
			"HIDDEN_TOKEN",
			"write-back",
			"Linux",
			"virtual machine",
			"go run ./internal/rehearsal -output",
			"ubuntu-24.04-arm",
		},
	}
	for path, wants := range required {
		content := readPublicDocument(t, path)
		for _, want := range wants {
			if !strings.Contains(content, want) {
				t.Errorf("%s missing %q", path, want)
			}
		}
	}
	fixtureDir := t.TempDir()
	command := exec.Command("go", "run", "./internal/rehearsal", "-output", fixtureDir)
	if output, err := command.CombinedOutput(); err != nil {
		t.Fatalf("prepare synthetic Linux rehearsal: %v\n%s", err, output)
	}
	identities, err := archive.ReadIdentities(filepath.Join(fixtureDir, "identity.txt"))
	if err != nil {
		t.Fatalf("read synthetic rehearsal identity: %v", err)
	}
	ciphertext, err := os.ReadFile(filepath.Join(fixtureDir, "archive.age"))
	if err != nil {
		t.Fatalf("read synthetic rehearsal archive: %v", err)
	}
	plaintext, err := archive.Decrypt(ciphertext, identities...)
	if err != nil {
		t.Fatalf("decrypt synthetic rehearsal archive: %v", err)
	}
	archive, err := decodeArchive(plaintext)
	if err != nil {
		t.Fatalf("decode synthetic rehearsal archive: %v", err)
	}
	visible, hidden := false, false
	for _, record := range archive.records {
		if record.name == "SYNTHETIC_TOKEN" && record.value == "synthetic-linux-value" && record.policy == store.Export {
			visible = true
		}
		if record.name == "HIDDEN_TOKEN" && record.policy == store.Hidden {
			hidden = true
		}
	}
	if len(archive.records) != 2 || !visible || !hidden {
		t.Error("synthetic Linux fixture does not contain the required visible and hidden records")
	}
	for _, name := range []string{"wrong-identity.txt", "corrupt.age"} {
		if _, err := os.Stat(filepath.Join(fixtureDir, name)); err != nil {
			t.Errorf("synthetic Linux fixture missing %s: %v", name, err)
		}
	}
}

func TestPublicSecurityDocumentation(t *testing.T) {
	required := map[string][]string{
		"LICENSE": {"MIT License", "Copyright (c) 2026 envctl contributors", "Permission is hereby granted"},
		"SECURITY.md": {
			"private security advisory",
			"Do not open a public issue",
			"Do not include credentials",
			"https://github.com/rcverse/envctl/security/advisories/new",
		},
		"docs/security.md": {
			"names and delivery policies",
			"Keychain",
			"memory-only",
			"mode 0600",
			"Hidden credentials",
			"run --only",
			"process environment",
			"terminal logging",
			"values are not checked",
			"passphrase",
			"identity",
			"macOS",
			"Linux",
			"unrestricted local execution",
			"An agent that may run any command on your Mac can get any saved key.",
			"through `security`, the tool that macOS has",
			"Nothing asks you first.",
			"not a sandbox",
		},
	}
	for path, wants := range required {
		t.Run(path, func(t *testing.T) {
			content := strings.Join(strings.Fields(readPublicDocument(t, path)), " ")
			for _, want := range wants {
				if !strings.Contains(content, want) {
					t.Errorf("%s missing %q", path, want)
				}
			}
		})
	}
	for _, path := range []string{"README.md", "SECURITY.md", "docs/install.md", "docs/agent-setup.md", "docs/for-agents.md", "docs/README.md", "docs/first-key.md", "docs/usage.md", "docs/move-keys.md", "docs/scripts.md", "docs/recovery.md", "docs/security.md", "docs/troubleshooting.md", "docs/maintainers/release.md", "docs/maintainers/cutover.md", "docs/maintainers/linux-rehearsal.md"} {
		content := readPublicDocument(t, path)
		for _, forbidden := range []string{"/" + "Users" + "/", "BEGIN AGE " + "PRIVATE KEY", "AGE-SECRET-" + "KEY-"} {
			if strings.Contains(content, forbidden) {
				t.Errorf("%s contains private or non-synthetic material %q", path, forbidden)
			}
		}
	}
}

func readPublicDocument(t *testing.T, path string) string {
	t.Helper()
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read public document %s: %v", path, err)
	}
	return string(content)
}

var releaseSkillScriptPattern = regexp.MustCompile(`scripts/[a-z][a-z-]*`)
var releaseSkillInputPattern = regexp.MustCompile(`-f ([a-z_]+)=`)
var releaseSkillDocumentPattern = regexp.MustCompile(`(?:docs/[a-z/-]+|README|SECURITY)\.md`)

func TestReleaseSkill(t *testing.T) {
	skill := readPublicDocument(t, ".claude/skills/release/SKILL.md")
	workflow := readPublicDocument(t, ".github/workflows/release.yml")
	front, _, ok := strings.Cut(strings.TrimPrefix(skill, "---\n"), "\n---\n")
	if !strings.HasPrefix(skill, "---\n") || !ok {
		t.Fatal("release skill has no frontmatter")
	}
	for _, want := range []string{"name: release", "disable-model-invocation: true"} {
		if !strings.Contains(front, want) {
			t.Errorf("release skill frontmatter missing %q", want)
		}
	}
	for _, want := range []string{".github/workflows/release.yml", "`release` environment", "scripts/homebrew-formula", "rcverse/homebrew-tap", ".harness/private-scan.md"} {
		if !strings.Contains(skill, want) {
			t.Errorf("release skill missing %q", want)
		}
	}
	for _, script := range releaseSkillScriptPattern.FindAllString(skill, -1) {
		info, err := os.Stat(script)
		if err != nil || info.Mode()&0o111 == 0 {
			t.Errorf("release skill names %s, which is not an executable script", script)
		}
	}
	for _, match := range releaseSkillInputPattern.FindAllStringSubmatch(skill, -1) {
		if !strings.Contains(workflow, "\n      "+match[1]+":\n") {
			t.Errorf("release skill passes input %q, which the release workflow does not declare", match[1])
		}
	}
	for _, document := range releaseSkillDocumentPattern.FindAllString(skill, -1) {
		if _, err := os.Stat(document); err != nil {
			t.Errorf("release skill names %s, which does not exist", document)
		}
	}
}

// The README answers a reader's questions in the order that they come up, and installing is the first.
func TestPublicReadmeOrder(t *testing.T) {
	readme, at := readPublicDocument(t, "README.md"), 0
	for _, want := range []string{publicHeadline, "\n## Install\n", publicInstall, "**Or ask your agent.**", "\n## How it works\n", "\n### With your coding agent\n", "\n### In your terminal\n",
		"\n## What you can do\n", "\n## Choose who gets each key\n", "\n## What it can’t do\n", "\n## Guides\n"} {
		next := strings.Index(readme[at:], want)
		if next < 0 {
			t.Fatalf("README has no %q after what stands before it", want)
		}
		at += next
	}
}

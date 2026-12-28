package cli

import (
	"html"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

const (
	publicHeadline     = "One place for your API keys on your Mac. Your agent asks. You type the key."
	publicInstall      = "brew install rcverse/tap/envctl"
	publicAgentMessage = "Read https://github.com/rcverse/envctl/blob/main/docs/for-agents.md and help me install envctl on this Mac. Show me what you’ll change before you install anything."
)

var (
	siteTagPattern        = regexp.MustCompile(`(?s)<!--.*?-->|<(script|style|svg)\b.*?</(?:script|style|svg)>|<[^>]*>`)
	siteLinePattern       = regexp.MustCompile(`(?s)<p class="l(?: [^"]*)?"[^>]*>(.*?)</p>`)
	siteCommandPattern    = regexp.MustCompile(`(?s)<p class="(?:row )?cmd"[^>]*>(.*?)</p>|<pre[^>]*>(.*?)</pre>|<code>(.*?)</code>`)
	siteReferencePattern  = regexp.MustCompile(`(?:href|src)="([^"]*)"`)
	siteStyleURLPattern   = regexp.MustCompile(`url\(["']?([^"')]+)`)
	siteIDPattern         = regexp.MustCompile(` id="([^"]+)"`)
	siteLoadedPattern     = regexp.MustCompile(`(?s)<(?:script|img|iframe|source|video|audio)\b[^>]*\bsrc="([^"]*)"|<link\b[^>]*\brel="(?:stylesheet|icon|preload|apple-touch-icon)"[^>]*\bhref="([^"]*)"`)
	siteRepositoryPattern = regexp.MustCompile(`^https://github\.com/rcverse/envctl/blob/main/([^#]+)(?:#(.+))?$`)
)

func siteText(fragment string) string {
	return html.UnescapeString(siteTagPattern.ReplaceAllString(fragment, ""))
}

func siteBlock(t *testing.T, page, open, end string) string {
	t.Helper()
	_, rest, found := strings.Cut(page, open)
	block, _, closed := strings.Cut(rest, end)
	if !found || !closed {
		t.Fatalf("site has no %s block", open)
	}
	return block
}

// The website and the README have different jobs. What must not drift apart is the same on every page that shows it: the
// headline, the install command, the message to an agent and the standing instruction.
func TestPublicSiteSharedWording(t *testing.T) {
	page := readPublicDocument(t, "site/index.html")
	flat := func(text string) string { return strings.Join(strings.Fields(text), " ") }
	pages := map[string]string{"site/index.html": flat(siteText(page))}
	for _, path := range []string{"README.md", "docs/for-agents.md", "docs/agent-setup.md", "docs/install.md"} {
		pages[path] = flat(readPublicDocument(t, path))
	}
	for _, shared := range []struct {
		text  string
		pages []string
	}{
		{publicHeadline, []string{"site/index.html", "README.md"}},
		{publicInstall, []string{"site/index.html", "README.md", "docs/for-agents.md", "docs/install.md"}},
		{publicAgentMessage, []string{"site/index.html", "README.md", "docs/agent-setup.md"}},
	} {
		for _, path := range shared.pages {
			if !strings.Contains(pages[path], shared.text) {
				t.Errorf("%s does not say %q", path, shared.text)
			}
		}
	}
	for _, open := range []string{`<pre id="p-agent">`, `<pre id="p-agent-2">`} {
		if got := siteText(siteBlock(t, page, open, "</pre>")); got != publicAgentMessage {
			t.Errorf("site copies a different agent message from %s: %q", open, got)
		}
	}
	for _, open := range []string{`<pre id="p-cli">`, `<pre id="p-cli-2">`} {
		if got := siteText(siteBlock(t, page, open, "</pre>")); !strings.HasPrefix(got, publicInstall+"\n") {
			t.Errorf("site copies a different install command from %s: %q", open, got)
		}
	}
	instruction := siteBlock(t, readPublicDocument(t, "operator-skill/SKILL.md"), "```markdown\n", "\n```")
	for _, path := range []string{"README.md", "docs/agent-setup.md"} {
		if !strings.Contains(readPublicDocument(t, path), "```markdown\n"+instruction+"\n```") {
			t.Errorf("%s and the skill give different standing instructions", path)
		}
	}
}

// The website speaks the reader's words, shows the one example, and says what envctl cannot stop.
func TestPublicSiteWords(t *testing.T) {
	page := readPublicDocument(t, "site/index.html")
	if term := avoided(siteText(page)); term != "" {
		t.Errorf("the site says %q", term)
	}
	for _, old := range []string{"checkout", "STRIPE"} {
		if strings.Contains(page, old) {
			t.Errorf("the site shows another example: %q", old)
		}
	}
	limits := strings.Join(strings.Fields(siteText(siteBlock(t, page, `<section class="limits"`, "</section>"))), " ")
	for _, limit := range []string{
		"can get any saved key, through envctl or through macOS’s own security tool, and nothing asks you first",
		"Every program and agent you start there can read it", "The program can send the key anywhere", "but not always",
		"You run envctl backup yourself", "for one person on a Mac", "only load your Shell keys from a backup", "of one line", "not a lock",
	} {
		if !strings.Contains(limits, limit) {
			t.Errorf("the site's limits do not say %q", limit)
		}
	}
}

// Every file, heading and guide the site points at exists, and the page loads nothing from elsewhere.
func TestPublicSiteLinksAndAssets(t *testing.T) {
	page := readPublicDocument(t, "site/index.html")
	ids := map[string]bool{}
	for _, match := range siteIDPattern.FindAllStringSubmatch(page, -1) {
		if ids[match[1]] {
			t.Errorf("site uses the id %q twice", match[1])
		}
		ids[match[1]] = true
	}
	local := func(reference string) {
		if _, err := os.Stat(filepath.Join("site", reference)); err != nil {
			t.Errorf("site file %q is missing", reference)
		}
	}
	for _, match := range siteLoadedPattern.FindAllStringSubmatch(page, -1) {
		if reference := match[1] + match[2]; strings.Contains(reference, "//") {
			t.Errorf("site loads %q from elsewhere", reference)
		}
	}
	for _, match := range siteReferencePattern.FindAllStringSubmatch(page, -1) {
		reference := match[1]
		if anchor, found := strings.CutPrefix(reference, "#"); found {
			if !ids[anchor] {
				t.Errorf("site links to %q, which is not on the page", reference)
			}
		} else if guide := siteRepositoryPattern.FindStringSubmatch(reference); guide != nil {
			content, err := os.ReadFile(guide[1])
			if err != nil {
				t.Errorf("site links to %s, which is not in the repository", guide[1])
			} else if guide[2] != "" && !markdownAnchors(string(content))[guide[2]] {
				t.Errorf("site links to a missing heading %q", reference)
			}
		} else if !strings.HasPrefix(reference, "https://") {
			local(reference)
		}
	}
	for _, match := range siteStyleURLPattern.FindAllStringSubmatch(readPublicDocument(t, "site/style.css"), -1) {
		if strings.HasPrefix(match[1], "data:") {
			continue
		}
		if strings.Contains(match[1], "//") {
			t.Errorf("site style loads %q from elsewhere", match[1])
			continue
		}
		local(match[1])
	}
	const base = "https://rcverse.github.io/envctl/"
	for _, name := range []string{"social.png", "favicon.svg", "icon-32.png", "icon-180.png"} {
		local(name)
	}
	if !strings.Contains(page, `<link rel="canonical" href="`+base+`">`) || !strings.Contains(page, `content="`+base+`social.png"`) {
		t.Error("site does not name its own address and social image")
	}
	fonts, err := filepath.Glob("site/fonts/*.woff2")
	if err != nil || len(fonts) == 0 {
		t.Fatalf("site has no fonts: %v", err)
	}
	licences, _ := filepath.Glob("site/fonts/*-OFL.txt")
	for _, font := range fonts {
		family, licensed := strings.ReplaceAll(filepath.Base(font), "-", ""), false
		for _, licence := range licences {
			if strings.HasPrefix(family, strings.ToLower(strings.TrimSuffix(filepath.Base(licence), "-OFL.txt"))) {
				licensed = true
			}
		}
		if !licensed {
			t.Errorf("%s has no licence beside it", font)
		}
	}
}

# D-011 — communication
D-011-communication · depth: normal · 2026-12-24 · source: the ask

envctl's public words and pictures were written one at a time. The owner asked for a website, then
widened it: "This is a communication upgrade project - not just website". The website, README, agent
guide and user guides should tell one story in one style, each with its own job.

## The brief

**What you will get**
- A finished one-page website, ready to open on this Mac: Two sides, Sumi, "Your agent asks. You type
  the key.", with an agent / terminal demo, animations and sections on Shell or Command, how a key
  reaches a program, moving Macs, limits and installing.
- A README of about 1,000 words that says what envctl is, installs it, shows one example and its limits,
  and points onward. It gets a banner and clips in the website's style, for light and dark GitHub.
- A new install guide holding what leaves the README: other install routes, Linux, update, uninstall.
- A sharper agent guide that checks whether envctl fits first, then walks through setup in short steps.
- User guides built around what a reader came to do, in plainer words with matching terms. A further
  guide is added only where a reader's need has no home, and each page has one purpose.
- A name-tag logo: a key's label that shows the name and never the key. The same tag crosses the page in
  the demo.
- A written design system, and a check that fails when the website, README and agent guide disagree on
  the headline, install command or agent message.
- A publishing workflow, off until the owner says go.

**What it will not do**
- Push, publish or change GitHub settings overnight. The repository description is the one exception,
  corrected when the owner approved this brief.
- Build a documentation website. Guides stay on GitHub.
- Change the envctl program, its help text or its bundled skill. Suggested skill edits come as a list.
- Weaken or drop a safety warning, or change what the security guide promises.
- Touch maintainer runbooks, old release notes, or the owner's real keys.
- Name the other tool in envctl's public files.

**How you will be shown that it works**
- The website to open and play; the README before and after, rendered as GitHub shows it.
- A list of every fact and warning that left the README, with where it lives now.
- My checks: five widths, keyboard, motion off, terminal lines against envctl 0.5.0, links, full tests.
- Fresh reviewers for look and motion, and one reader who sees only the public pages and tries to
  explain and install envctl from them.

**Your calls**
1. Look — **Ruled:** Two sides, Sumi, headline A.
2. Overnight working on a local branch — **Ruled:** "yes, autonomously".
3. `.claude/settings.json` — **Ruled:** "keeping it"; on this Mac, out of git through .git/info/exclude.
4. Logo with a key/secret touch — I recommended 2 Keyhole. **Ruled:** "i like 4", the name tag.
5. README trimmed to about 1,000 words, tests that pin its old shape updated — I
   recommended yes. **Ruled:** "yes - you can set new doc if needed - each doc serves specific purpose".
6. Guides: plain-language pass, or leave — I recommended the pass, skill left alone.
   **Ruled:** "yes - think from user's perspective on what they need to see".
7. GitHub description contradicts the security guide — I recommended replacing it at once.
   **Ruled:** yes; replaced and confirmed on 2026-12-24.

## The working contract

### Acceptance
1. The page is static HTML, CSS and script with self-hosted fonts and no runtime dependency or
   third-party request. One command builds it and one serves it locally.
2. The first screen says what envctl is, for whom (Mac users with API keys and coding agents), and offers
   both install routes, matching README's agent message and `brew install rcverse/tap/envctl` exactly.
3. Tabs work by click and arrow keys with correct roles. Both timelines can pause and replay. Frames
   keep a constant size. With reduced motion or without script, the finished state is readable.
4. The story follows README: the agent loads the envctl skill; Command chosen for `STRIPE_API_KEY`; `envctl --no-tui ask STRIPE_API_KEY`
   waits; the entry window uses envctl's real wording; the agent gets `STRIPE_API_KEY set`; then
   `envctl run --only STRIPE_API_KEY -- npm run test:checkout`. The terminal tab uses `envctl set`.
5. Terminal text comes from envctl 0.5.0 source or from runs with synthetic values and isolated state.
   A check fails if a shown command or line drifts. Agent chat and test results are labelled illustrative.
6. The limits section says that the receiving program can print or send a key, that an agent with
   unrestricted shell access in an exported shell can read exported values, and that envctl is no sandbox.
   No headline or note claims more than `docs/security.md` supports.
7. Body contrast is at least 4.5:1, focus is visible, and nothing overflows at 390, 768, 1024, 1440 and
   1920 px.
8. Social image, favicon, title and description are present.
9. GitHub automation is ready on the branch. A Pages workflow builds the site, stops if its checks fail,
   and deploys only from main, on site changes or a manual run, with the least permissions it needs. The
   existing `check` workflow also builds the site and runs the shared-wording, link and terminal-text
   checks on every push and pull request. The release workflow keeps working unchanged. Every step's
   command is run locally first and the workflow files are validated. What only GitHub can prove (the first
   hosted run, the deploy, the live address) is listed as unproven, with the exact go-live steps for the
   owner: enable Pages with Actions as its source, push, watch both workflows, check the live page, then
   set the homepage field. Pages stays disabled until then.
10. README, website and docs/for-agents.md share the headline promise, one-sentence description, install
    command and agent message; an automated check compares them.
11. README keeps: install by Homebrew and by agent, one agent story, the standing instruction (still equal
    to the skill's copy), Shell or Command, limits, links. All else moves to docs/install.md or a guide.
    No warning or fact is lost; a move table proves it. Existing anchors used by for-agents.md, the skill
    or other guides are repointed or kept.
12. documentation_test.go changes only where a pinned line moved file; each needle still exists somewhere
    and no check is deleted. operator-skill/SKILL.md and Go product code are unchanged.
13. docs/for-agents.md opens with a fit check, then keeps every consent gate it has today.
14. README images: banner in light and dark, clips redrawn in the site's style from real entry text.
15. Each public page serves one named reader and one question, listed in a short page map in
    `docs/design.md`. A page opens with what that reader needs to do or decide; background follows.
16. The logo is the name tag as vector outlines, with light and dark forms and an icon that reads at 16 px.
17. Every new tracked file is in `public-files.txt`; both trusted checks pass.
18. The built page passes an end-to-end visual check in a real browser: scrolled top to bottom at every width
    in 7, both demo tabs played, paused and replayed, every link, tab, copy button and menu used, with
    screenshots looked at and faults fixed and captured again.

### Decisions
1. Established visual family: large tight Archivo headings, STIX Two Text body, JetBrains Mono for
   literal text, handwriting for notes, square corners, dark windows for software, one ink per site.
2. envctl's own idea is the boundary: the agent's side is paper, the owner's side is ink, a name crosses
   and the value stays covered. It carries through every section.
3. Code-led build without generated images, so no paid image key is used.
4. The page links to guides on GitHub; one source of documentation truth.
5. No Go dependency and no Node toolchain in the repo.

### Touched seams
- README.md, docs/install.md (new), docs/for-agents.md, usage, recovery, troubleshooting, security, docs/images, documentation_test.go.
- New site folder and Pages workflow; `public-files.txt`; `docs/design.md` (public website section) and
  `docs/product.md` (public surfaces) at close; font licences beside the fonts.

### Deferrals
- Operator skill wording — next release, because the binary carries its copy and npx skills follows main.
- Homebrew description — next release.
- Push, enabling Pages, and the repository's homepage field and social image — at the owner's go-ahead.
- Custom domain — when the owner wants one.
Ledger: none due.

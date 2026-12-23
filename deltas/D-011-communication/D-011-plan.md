# D-011 — tasks

## Tasks

- [x] T1 The name-tag logo, icons, fonts and licences — serves 16, 17 · respects Decision 1 · boundary: site/ assets · check: render each form at shipped size and look; every font has its licence
- [x] T2 The whole website page with its two-tab demo and scenes — serves 1, 2, 3, 4, 6, 7 · respects Decisions 1, 2, 4, 5 · boundary: site/ · check: drive it in a browser at five widths, both tabs to the end, reduced motion and no script
- [x] T3 A check that ties the site, README and agent guide to each other and to envctl's real text — serves 5, 10, 1 · boundary: internal/cli site test · check: `go test -run TestPublicSite ./internal/cli` — red on a changed install command, a drifted entry line, an outside asset and a broken link
- [x] T4 README banner, clips and social image drawn from the site — serves 8, 14 · boundary: docs/images, site/social.png, scripts/draw-images · check: redraw, then look at each in light and dark
- [x] T5 README, install, agent setup and agent guide — serves 11, 12, 13, 15 · boundary: README.md, docs/install.md, docs/agent-setup.md, docs/for-agents.md, documentation test, scripts/set-version · check: documentation tests, plus a move table with no fact unplaced
- [x] T6 User guides rebuilt around the reader's task — serves 15, 11 · boundary: docs/usage.md, recovery.md, troubleshooting.md, security.md · check: documentation tests, plus a read of each page against the old one for lost facts and warnings
- [x] T7 GitHub automation — serves 9 · boundary: .github/workflows/check.yml, pages.yml · check: actionlint, and every step's command run here
- [ ] T8 End-to-end visual check and reviews — serves 18, 7 · boundary: fixes inside T1 to T6 · check: screenshots at five widths by mouse and keyboard, looked at; reviewers' material findings fixed
- [x] T9 Design system and product record — serves 15 · boundary: docs/design.md, docs/product.md, public-files.txt · check: both trusted checks

poke: the look, words and motion of the page, and the shorter README, at acceptance.

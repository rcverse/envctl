# D-012 — tasks

## Tasks

- [x] T1 Restore counts additions apart from updates and calls a new key "not on this Mac", and the guide and website show the same words — serves 4, 5, 6, 7 · respects Decision 1 · boundary: internal/cli restore view and its tests, docs/recovery.md, site/index.html, public-files.txt · check: TDD, `go test -run 'Restore' ./internal/cli` and `go test -tags=acceptance -run TestAcceptanceSite ./internal/cli`; the same archive previewed by 0.5.0 and the new build — red on an addition counted as an update, and on a real missing value shown as "not on this Mac"
- [x] T2 Homebrew describes envctl in the website's words — serves 8 · boundary: scripts/homebrew-formula · check: the formula generated from the 0.5.0 checksums passes `brew style` and differs from the published one in that line alone — red on a description that starts with an article
- [x] T3 The skill handles a printed key, reminds about old copies and links to the guides — serves 1, 2, 3, 7 · respects Decisions 2, 3, 4 · boundary: operator-skill/SKILL.md, docs/agent-setup.md, internal/cli documentation and operator tests · check: `go test -run 'TestPublicDocumentation|TestOperator' ./internal/cli`, a diff that only adds lines to the skill, and two fresh agents, one per skill version, each given both situations with a made-up key — red on a link to a heading that does not exist
- [x] T4 Both trusted suites on the finished tree — serves 9 · boundary: none · check: `go vet ./...`, `go test -count=1 ./...`, `go test -tags=acceptance -count=1 ./...`
- [x] T5 The review's findings: a program that printed a key is not run with a key again until it stops, an unnamed key is not hunted for, a copy already gone is not mentioned, and a kept value joining the list has its test — serves 1, 2, 4 · boundary: operator-skill/SKILL.md, operator and restore tests, public-files.txt, reviews/ · check: `go test -run 'TestOperator|TestAttendedRestore' ./internal/cli`, a repeated trial, and both trusted suites — red on the missing sentence and on a kept value left out of the count

review: a security auditor — can any new line in the skill lead an agent to read, repeat or keep a key's value?

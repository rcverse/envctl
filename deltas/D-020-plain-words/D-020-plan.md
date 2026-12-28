# D-020 — tasks

## Tasks

- [x] T1 every sentence on a screen names who acts and what to do next, and one list holds the terms to avoid — serves {1, 2, 3, 4, 6} · respects {Decision 1, 2, 5, 7} ·
  boundary: the attended words in `internal/cli/`, `internal/doctor/`, `internal/projects/`, `internal/startup/`, `internal/entry/`, their tests, the words section of
  `docs/design.md`, the entry lines on `site/index.html` · check: a new test reads the list from `docs/design.md` and holds every screen, message and window script to it;
  `scripts/compare-plain fa1b9fe` shows no difference — red on a term planted in a screen, a message and a window script
- [x] T2 every help page in the same words, with each option, exit code and limit it states today — serves {2, 3, 4, 5} · respects {Decision 5} ·
  boundary: `internal/cli/help.go`, help tests · check: the terms test covers each help page; a test holds the options, exit codes and limits of the old pages; a read of old beside new —
  red on a term planted in a help page and on an option taken out
- [x] T3 the skill has the agent speak to the user in these words, with every rule kept — serves {4, 7, 13} · boundary: `operator-skill/SKILL.md`, `skill_test.go` ·
  check: the skill tests, and a rule-by-rule table of old and new
- [x] T4 the security guide says that an agent that may run any command can get any saved key, and nothing asks first; every limit is still there — serves {1, 12, 13} ·
  boundary: `docs/security.md`, its tests · check: a limit-by-limit table of old and new; the documentation tests
- [x] T5 the README from the approved preview, complete for a reader who never opens the website: what envctl is for, installing, setting up an agent, the commands, who gets a key, the limits —
  serves {4, 8, 12, 13, 15} · respects {Decision 6, 7} · boundary: `README.md`, the headline on `site/index.html`, `docs/for-agents.md`, `docs/agent-setup.md`, the tests of shared words ·
  check: `go test -run 'TestPublic' ./internal/cli`; each limit of the old README found in the new one or in the security guide — red on a headline or an install command that differs
  review T5: a security auditor — does any plainer sentence promise more, or drop a rule that kept a value from an agent? Over T3, T4 and T5
- [x] T6 the runbooks for maintainers stand in `docs/maintainers/` — serves {9, 10} · respects {Decision 4} · boundary: the four files, every link to them, `public-files.txt`, the release skill,
  tests · check: the link tests, and a search for the old paths outside the archive
- [x] T7 the guides in the order a new user needs them: a list of them all, a first-key page, and pages for moving keys out of files and for scripts — serves {1, 3, 4, 9, 10, 11, 13} ·
  respects {Decision 3} · boundary: `docs/README.md`, `docs/first-key.md`, `docs/usage.md`, the new pages, the other user guides, the page map in `docs/design.md`, tests · check: a test
  that every address of the last release still leads to a heading; a test that compares each message quoted in troubleshooting with the screens — red on a changed quote and a removed heading
- [x] T8 the website shows what envctl is, why someone would want it and how it feels to use, with the voice memos, light on detail, and its look as it was — serves {12, 13, 14, 15} ·
  respects {Decision 7} · boundary: `site/`, its tests, `docs/maintainers/website-design.md` · check: `scripts/check-site`; the site tests, acceptance ones included; a look at desktop and
  phone widths
- [x] T9 the two moving pictures and the still ones show the new example and the new words — serves {8, 13, 14} · boundary: `scripts/draw-images`, `docs/images/`, the images in `site/` ·
  check: the drawn files looked at frame by frame
- [x] T10 two fresh readers, one new to secrets managers and one professional, read the README, the first-key page and the screens; each wrong answer is repaired — serves {1, 3} ·
  boundary: any words above · check: a second reading of each repaired place gives the right answer
- [x] T11 before and after, side by side, for every sentence that changed on a screen — serves {1, 6} · boundary: `.harness/staging/D-020/` · check: made by running both versions;
  `scripts/compare-plain` differs in help alone
- [x] T12 the README opens on installing, with Homebrew first and then by asking an agent, and shows how envctl works with an agent and in a terminal — serves {8, 13, 15} · respects {Decision 7} ·
  boundary: `README.md`, its tests, the picture's caption · check: `go test -run 'TestPublic|TestGuides' ./internal/cli`, with a test of the order of the sections; each sentence and limit of the README before is
  still there or named in the commit — red on Install moved below How it works
  review T5-2: a security auditor — does any sentence of the reshaped README promise more, or drop a limit or a consent?

poke: the README, the website beside the old one, and one made-up key saved from the new window

notes: `.harness/staging/D-020/compare/` holds every old screen, message and help page in `before/`, made from fa1b9fe by `dump_test.go`: copy that file to `internal/cli/zz_dump_test.go`, run
`ENVCTL_DUMP=FOLDER go test -run 'TestDump$' ./internal/cli`, and trash the copy. T11 pairs the two folders. · `skill-rules.md` and `security-limits.md` beside it pair old rules and limits
with new for the reviewer. · The words are held by the table in `docs/design.md` and `avoided()` in `wording_test.go`; what the skill has an agent say is held by `operator_test.go`. · The standing
instruction stands in three files (skill, README, agent guide) and a test compares them. · Acceptance tests share the login Keychain: at more than five parts at once they fail by
accident, and `TestAcceptanceHealthFindings` then loses a listed key. · After a change to words on `site/`, run `scripts/check-site` too: T1's longer window text and headline had broken the opening, and no Go test saw it. · The website before this delta is in `.harness/staging/D-020/site-before/site`, and `look.py SITE OUT WIDTH HEIGHT` beside it takes a picture of each section. · Run both suites, acceptance too, after any change to words that tests quote: T3 left an old quote that only acceptance held. · A plant is proof only when its
test is green without the plant: `TestPublicFileManifest` and `TestPublicTreeScan` fail in every planted copy, so name the exact test.

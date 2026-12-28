# Review request — D-020, the whole delta

Commits: from `fa1b9fe` (before the work) to `1ade23f` (after it). Compare with `git diff fa1b9fe HEAD -- PATH`.
Read `deltas/D-020-plain-words/D-020-spec.md` first (the brief is the owner's, the working contract under it is the agents'), then `D-020-plan.md` (the tasks) and `D-020-status.md` (the rulings and
the lines that begin with `settled`). `AGENTS.md` and the section "Words for the reader" in `docs/design.md` hold the repo's rules. Read the quality baseline that the prompt names, whole.

Two parts. Answer each under a heading of its own, and never merge their findings.

## Part 1 — the contract

- Does the product do everything the working contract promises, items 1 to 15, and nothing it does not?
- Does the working contract deliver every line of the brief? Does each `settled` line leave the brief true?
- Does each demonstration below show what it says?
- Would the owner be surprised by anything here that neither the brief nor a `settled` line tells them?

Demonstrations:
1. Before and after for every sentence that changed on a screen: 50 screens, 160 messages, 20 help pages, made by running both versions. The page is outside the repository, so check the screens with `go test` and
   `internal/cli/screens_test.go`.
2. `scripts/compare-plain fa1b9fe`: 223 plain cases, 25 differ, all of them help pages or the printed skill.
3. Two fresh readers read the README, the first-key page and 20 screens; what they got wrong was repaired in the commit of T10, and a third reader gave the right answer at each repaired place.
4. `scripts/check-site`: 33 of 33 at each of six widths.
5. `scripts/run-suites`: 447 plain and 508 acceptance tests pass at this commit.
Still for the owner: reading the README, the website beside the old one, and saving one made-up key.

## Part 2 — the critic

Read as a hostile technical editor who knows macOS, zsh and secrets tools. One question: **which sentence, on a screen, in help, in the README, on the website, in a guide or in the skill, is untrue in some case that a
reader will meet, or promises more than the code does?**

Start with what no reviewer has read: `docs/README.md`, `first-key.md`, `usage.md`, `move-keys.md`, `scripts.md`, `recovery.md`, `troubleshooting.md`, `install.md`, `agent-setup.md`, `for-agents.md`,
`site/index.html`, `internal/cli/help.go`, `internal/cli/wording.go`, and the screen texts in `internal/cli`, `internal/doctor`, `internal/startup`, `internal/projects` and `internal/entry`. An earlier review covered the
skill, the security guide and the README up to `9832b19`; read what changed in them since. Look too at whether any fact or limit of the old guides (`git show fa1b9fe:docs/usage.md` and the others) was lost.

## How

- Check claims against the code, and try them where they can be run. `scripts/play` prints a shell with a made-up home, made-up keys and a stand-in for the Keychain. Never touch the real Keychain, `~/.config/envctl` or
  a real key. The acceptance suite needs the login Keychain, so leave it out; `go test ./...` is enough.
- For each finding: file and line, the sentence, the case in which it is wrong, how you know (the command and its output, or the word "judgement"), and the words you would use. Mark it must-fix or noted. Must-fix: it breaches
  correctness or safety, misses the brief or the contract, or tells a reader something false that they will act on.
- Skip what a test or a linter already blocks, and matters of taste.
- Name files by their path in the repository, and leave this computer's paths out of what you quote. Propose, and do not edit the work. Say what you did not check.

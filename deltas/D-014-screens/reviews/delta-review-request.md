# Review request — D-014, the whole delta

Two parts, answered apart in one reply. Commits: `6d6eca4..HEAD` on branch `D-014`; 0.6.0 is tag `v0.6.0`.

## Part 1 — the contract
Read `deltas/D-014-screens/D-014-spec.md` whole (the brief is the owner's, the working contract is what build worked from),
`D-014-status.md` (each `settled` line is something decided along the way; one line is open for the owner) and `D-014-plan.md`.

- Does the product do everything the working contract's 21 acceptance items and 6 decisions promise, and nothing they do not?
- Does the contract deliver every line of the brief, and does each `settled` line leave the brief true?
- Does each demonstration below show what it says?
- Would the owner be surprised by anything here that neither the brief nor a `settled` line tells them?

The owner approved the words and look of the plain-words demo, `.harness/staging/D-014/demo-approved-words.txt`; a screen it does not
show takes the same voice, for ordinary users who work with an agent.

**The demonstrations**
1. Every screen captured in a real terminal emulator, old beside new: `.harness/staging/D-014/before/` and `after/`, shown by
   `viewer.py` (`--print` for text). 229 captures of the new version.
2. The findings' fault counts, by `.harness/staging/D-014/measure.py FOLDER`: 0.6.0 has 10 kinds of fault over 161 screens; the new
   screens, none over 171.
3. Plain, JSON, `export`, `load` and `manifest` output compared byte for byte with 0.6.0 by `.harness/staging/D-014/plain.py`: 211
   cases, 0 differ.
4. The website's windows against real output: `TestAcceptanceSiteShowsRealOutput`; and `scripts/check-site`.
5. Both suites, `scripts/run-suites`: every part passes.

## Part 2 — the critic
Read as **the maintainer of the scripts and agents that call envctl, who will also add its next command**: does anything a machine reads
differ from 0.6.0, and will the page hold when someone who has not read this delta adds a screen?

Look at `internal/render/page.go`, `internal/cli/wording.go`, `internal/exit/exit.go`, the callers in `internal/cli/`, the scripts in
`internal/entry/scripts.go`, and the tests that hold the rules: `layout_test.go`, `screens_test.go`, `wording_test.go`,
`internal/render/page_test.go`. The windows had a security review of their own (`S4-review-reply.md`); check that its two must-fix
findings are repaired, and spend no more on it than that.

Worth trying: exit codes and streams at each ending, with the page on and off; stdout or stderr sent elsewhere; terminals of odd widths;
long names, wide characters, spaces in paths; an error at each step of a run with several; a prompt answered by a pipe, by end of input,
or early; combinations of flags the captures do not cover.

## How to answer
Standards: `AGENTS.md`, `docs/design.md`, `docs/context.md`, and the baseline whose path your prompt gives. Truth files (`docs/product.md`,
`docs/design.md`, `docs/deferrals.md`) are written back after acceptance, so their old wording is no finding.
Show each finding with a file and line, what you ran and what it printed; label the rest as judgement. For each, say whether it is new
since 0.6.0 and what a user would meet. Keep the parts under their own headings, with no shared ranking. No findings is a valid answer.

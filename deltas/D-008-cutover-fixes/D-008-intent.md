# D-008 — intent
D-008-cutover-fixes · depth: normal · 2026-12-14 · source: the ask (the D-007 cutover follow-ups)

## What
Fix the five product flaws the cutover to the Go envctl exposed, together with the passphrase
terminal repair due at the same moment, and move the owner's installation to the fixed build.

## Why
The owner met each flaw in real use during the cutover and asked for them fixed now rather than left
for the first public release. The installation is one versioned link, so the fixed build reaches daily
use as a one-step upgrade with a one-step way back.

## What changes for the user
- Passphrase prompts: Ctrl-U and Ctrl-W add invisible bytes → they clear the line and erase a word, as
  at `age`'s own prompt.
- `backup --recipient` with a key from today's `age-keygen`: refused as invalid → accepted.
- `doctor` on a guarded `~/.zshrc` export line: false "hook is missing" warning → hook present.
- A dry-run restore without interaction: demands `--yes` → prints the plan.
- `envctl skill --dry-run` after an `npx skills` install: `would_replace` → `current`.
- The owner's `envctl`: 0.4.0 → 0.4.1.

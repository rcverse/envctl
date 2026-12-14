# D-009 — intent
D-009-attended-output · depth: normal · 2026-12-14 · source: owner's restore dry run on 0.4.1

## What
Make envctl's attended terminal output read naturally. Review every command and address machine
records and similarly hard-to-read output wherever a person is meant to read it.

## Why
The owner now uses envctl daily. A restore dry run put `add=0 skip=10 overwrite=0 keep=0 conflict=0`
and `skip (identical)` inside the rendered plan. A person should be able to see at a glance that
their ten credentials already match the archive and that the dry run made no changes.

## What changes for the user
Attended plans, outcomes and warnings lead with what matters and keep the relevant names, paths and
next actions easy to find. Piped and opted-out output, JSON, agent output and exit codes retain the
existing contract.

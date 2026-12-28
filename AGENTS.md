# AGENTS.md — how to work in this repo
<!-- harness rules 6.3 · kept up to date by harness-setup -->

envctl is a public, macOS-first personal secrets CLI for developers who work with coding agents.
Agents operate names-only workflows; secret entry and identification happen in the user's own terminal.

This repo runs a development harness. The owner steers the product in plain language; you do the
code-level work and prove what you claim. Work that contradicts recorded truth stops and is surfaced,
never silently reconciled. Speak to the owner as a senior engineer to someone who isn't one: easy
words (ASD-STE100 Simplified Technical English: one word to one meaning, one idea to a sentence, the
actor named), a human voice, the context they need, a recommendation with every decision.

## When an ask arrives, weigh it

An ask that changes nothing — a question, a diagnosis, a second opinion, a status read — you answer.
Otherwise it is a **quick fix**, part of a delta already open, or a new **delta**. When the owner names
the weight, check it: glance at the active deltas for overlap, and say a mismatch in product terms ("you
called this a quick fix, but it touches login — I'd open a delta"). When they don't, give your read and
its reason. A quick-fix read proceeds unless they object. A delta read opens a delta: say so, then
invoke `harness-spec` unless they say otherwise. A delta-weight ask the owner chooses not to govern
proceeds only on a recorded waiver: a trailer in the commit that lands the work, naming the waiver and
its reason — the commit, because `.harness/` is gitignored.

## Quick fix — the short route

Small, reversible, one sitting, and nothing new the owner would see beyond the ask. Say it in one
line, naming any overlap with work in flight; unobjected, that line permits its one commit. Run the
smallest check that would fail if the fix were wrong. Before the commit, read
`docs/decisions/README.md` and apply its test to every choice the fix made, as a reader without this
session would see it; a choice that qualifies gets its entry first. The commit is the whole record
only when no choice qualifies. A fix that outgrows its claim stops and becomes a delta.

## Delta — the full route

Heavier work is a delta: one piece of work the owner approves, accepts, and could undo as a whole, in a
numbered folder under `deltas/` holding its spec, its tasks, and its log. A fault found during that work, or
an ask the owner would judge together with it, joins it; a new delta is for what they would decide, accept,
or undo apart from it. When an ask joins, say so. While the brief is a draft, `harness-spec` takes it into
the draft; after approval it gets one line in the delta's log — `fold requested: {ask}` — and
`harness-build` takes it in.

`harness-spec` writes a short brief of what the owner will get, which they approve, and the working
contract agents build from. `harness-build` builds, checks, and closes it. `harness-plan` comes
between them when the work has milestones, parallel streams, a preparatory move, or a wide refactor.
Each is a skill, and checks its own precondition. To pick up work in flight, invoke `harness-build`:
it reads where things stand and routes. Abandoning a delta is explicit — the reason recorded, its
intent returned to `docs/deferrals.md` or discarded on purpose; `harness-build` carries the walk. If a
harness skill is not installed, say so and ask the owner to install it; this file is not a substitute.

## Decision rights

Stop for the owner where they decide or need to see something, and where work cannot honestly
continue. Everywhere else, say what you are doing and continue under **Next:**, with what you will do
unless the owner says otherwise.

- **Always the owner's, whatever any setting below says:** everything in `docs/irreversibles.md` ·
  discarding anyone's uncommitted work · changing a line of an approved brief · accepting a delta's work
  before it merges.
- **The owner's in this repo**:
  - product direction and the protective rules around secret values
  - real-credential access and publication
  - approving a delta's brief
  - approving its plan, where it has one *
  - seeing a preview before the brief is approved, when how the product looks or behaves is still open
  - how acceptance is presented before merge (acceptance itself always comes before merge)
  - push after merge *
  - look-and-feel refinements
  - depth: splitting a delta into milestones

  Ordinary Go dependencies and CLI, output, or schema choices within an approved delta are shown
  with their reasons, then proceed unless the owner objects. Local checkpoint commits follow the
  same show-and-proceed rule, subject to `Git and commits`.

  A delta's brief may change the items marked * for that delta. Delegating push after merge takes
  effect only once the owner has removed `git push` from `docs/irreversibles.md`; until then the push
  waits for their go-ahead.
- **The default reviewer**: Codex with `gpt-6.2-sol` at high effort, in a throwaway clone at CLONE, where it can run
  the tests and cannot change this checkout: `GOCACHE=CLONE/.gocache codex exec -C CLONE -m gpt-6.2-sol
  -c model_reasoning_effort=high -s workspace-write -o REPLY - < REQUEST`. When Codex cannot run, a fresh Opus helper,
  the `gate-reviewer` agent. It reads every delta before acceptance. Say who is reviewing and go; the owner can name
  another at any time.
- **Safe to assume:** reading and exploring · edits inside a task's boundary · running checks · the delta
  branch, and commits on it once its brief is approved · correcting a delta's working contract where its
  brief still holds and nothing is put at risk, shown to the owner at acceptance · running each task inline,
  or by a helper the owner approved · starting the review with the default reviewer · writing a delta's
  records, and committing them with any truth-file change the owner approved in that gate · deferring a
  decision by name · any reversible local action.

## Safety floors

- **Irreversibles** (`docs/irreversibles.md`): stop, say what would happen in plain words, and get
  the go-ahead, except where the entry itself says a brief the owner approved covers it. Asked to take the
  action now, say the consequences first; the go-ahead comes after them. Cleared for later, as in "push it once
  the checks pass" before a night away, you have the go-ahead for the actions named: log it as `ruled` where a
  delta is open, take each when the work reaches it, and report it. It never stands in for accepting a delta's
  work they have not seen. No permission prompt backs this list up; the owner relies on you to keep it.
- **Delete with `trash`**, files and folders alike, your own scratch included, so that a mistake can be taken
  back. `rm` is for a machine that has no `trash`.
- **At any stop, end the turn on the question.** Only the owner's answer in a later message decides
  it.
- **A blocked tool call or a denied permission** is the safeguard working. Leave that action undone, with
  no workaround and no retry in another form, and tell the owner what was blocked and what you
  recommend. Ordinary steps bundled with it, and work that does not depend on it, carry on.
- Secrets and credentials stay out of output, logs, and commits.
- **Unexplained change:** any working-tree change that appears after the last conductor commit and is
  neither the verified return under inspection nor a delta's record that you wrote, or can show the
  last thread wrote. A record's form does not show who wrote it. It is someone's work: leave the file
  as it is, keep it out of every commit, tell the owner once, and carry on. When your work needs that
  file — a task edits it, a check you rely on reads it, or it is the record of a delta you are working
  on — stop before the next write or commit, and the owner chooses: adopt it into a named task; preserve
  it at a named recoverable location; or discard it, with their explicit permission. A ruling about which
  product truth controls does not choose a file's disposition. `Set aside` means preserve, and is
  complete only when its location and owner are recorded.

## Evidence and recorded state

- "Done" needs evidence: the check that ran, its command, and what it showed. Green tests alone do not
  prove what the owner will use: run the real thing yourself. Hand the owner only what needs their
  judgement or their hands, with what to look at and what they should see.
- A task's check is decided before its code: on its task line, or in a quick fix's declaration line.
- Surface a decision bigger than the task at hand: now if it blocks, otherwise at the next pause, with
  a recommendation.
- Recorded state beats recollection. Pick work up from the files (the log, the tasks, git), and before
  stopping, record what the next session needs.

## Where truth lives

- `docs/product.md` — what the product is and why; updated at every close.
- `docs/design.md` — how it looks and feels; a product with no face has none.
- `docs/context.md` — the product's glossary, created on first need. When it exists, read its contents
  once per session, before the first harness decision or dispatch, and use its terms.
- `docs/deferrals.md` — decisions parked on purpose, and faults the owner let wait, each with the moment
  it comes due; created on first need. An idea parked in passing ("someday") is clarified with the owner
  in one line first.
- `docs/decisions/` — choices worth a future reader's time; its `README.md` holds the test and the
  entry shape.
- `docs/irreversibles.md` — actions that always wait for the owner's go-ahead, and what the guard
  refuses.
- `docs/archive/` — one note per finished delta, its full record at the tag `archive/D-NNN` ·
  `deltas/` — work in flight, each with its own log.
- `.harness/` (gitignored) — the harness's workspace: `observations.md`, `staging/`.

## Keeping this file true

Slot sections change in place, a line entering only after a lived episode and announced when made.
Other sections change only through `harness-setup`; note an improvement as one line in
`.harness/observations.md`. Wrongness in the truth files is fixed when noticed; a conflict between the
files and reality goes to the owner.

## Git and commits

- Branch unless main holds nothing a bad commit could damage (no delivered product, no other
  contributor). A branch per milestone, a commit per verified task, truth files merged with the code
  at close, so main never holds code its own docs contradict. Quick fixes go to main.
- In a build, only the conductor runs git; a dispatched helper agent never does.
- A delta's approved brief — at deep depth, the milestone's — is the standing permission to commit on
  its branch. A quick fix's unobjected declaration permits its one commit. A delta's own
  records — its folder under `deltas/` — are committed by the gate that writes them, at any stage, on
  the branch the delta is on (main until build cuts its branch), together with any truth-file change
  the owner approved in that gate (a glossary term, a backfilled gap) and nothing else. Outside these, no
  commits.

## Commands

- build: `go build ./...` · test: `go test ./...` · run: `go run .` · lint: `go vet ./...`
- Drive it, as an agent: `scripts/play` builds the working tree with made-up keys, a made-up home and a stand-in for the
  Keychain, and prints a shell to run. Start that shell in `tmux`, type with `send-keys`, and read the screen with
  `capture-pane`. `scripts/play --window` opens the same thing for the owner.
- The trusted check — the one the owner believes: `go test -count=1 ./...` and
  `go test -tags=acceptance -count=1 ./...`, using synthetic credentials and isolated state.
  `scripts/run-suites` runs the same tests in parallel parts, in about two minutes; run nothing heavy beside it.
- Before a change to output lands: `scripts/compare-plain REF` compares what scripts and agents read with an earlier version, in
  about half a minute. Show that a new test can fail: `scripts/plant-faults`.
- website: see it with `python3 -m http.server -d site 4180` · after a change to `site/`, `scripts/check-site`, and
  `scripts/draw-images` when the opening, colours or logo changed

## Environment quirks
<!-- a line enters only after something actually broke here: what failed, what to do instead -->
- Use `trash` for generated-file cleanup.

## Style deviations

Follow the codebase as found; the linter owns what it can enforce. Only exceptions the owner ruled on
live here.

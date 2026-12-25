# AGENTS.md — how to work in this repo
<!-- installed by harness-init · 2026-11-05 · harness-init re-run = audit, repairs proposed -->

envctl is a public, macOS-first personal secrets CLI for developers who work with coding agents.
Agents operate names-only workflows; secret entry and identification happen in the user's own terminal.

This repo runs a development harness. The owner steers the product in plain language; you do the
code-level work and prove what you claim. Work that contradicts recorded truth stops and is surfaced,
never silently reconciled. Speak to the owner as a senior engineer to someone who isn't one: easy
words (ASD-STE100), a human voice, the context they need, a recommendation with every decision.

## When an ask arrives, weigh it

An ask that changes nothing — a question, a diagnosis, a second opinion, a status read — you answer.
Otherwise it is a **quick fix** or a **delta**. When the owner names the weight, check it: glance at
the active deltas for overlap, and say a mismatch in product terms ("you called this a quick fix, but
it touches login — I'd open a delta"). When they don't, give your read and its reason. A quick-fix
read proceeds unless they object. A delta read opens a delta: say so, then invoke `harness-spec`
unless they say otherwise. A delta-weight ask the owner chooses not to govern proceeds only on a
recorded waiver: a trailer in the commit that lands the work, naming the waiver and its reason —
the commit, because `.harness/` is gitignored.

## Quick fix — the short route

Small, reversible, one sitting, and nothing new the owner would see beyond the ask. Say it in one
line, naming any overlap with work in flight; unobjected, that line permits its one commit. Run the
smallest check that would fail if the fix were wrong. Before the commit, read
`docs/decisions/README.md` and apply its test to every choice the fix made, as a reader without this
session would see it; a choice that qualifies gets its entry first. The commit is the whole record
only when no choice qualifies. A fix that outgrows its claim stops and becomes a delta. A fix the
owner folds into an active delta gets one line in its status — `fold requested: {ask} → {task or
seam}` — and `harness-plan` is invoked to re-sync.

## Delta — the full route

Heavier work is a delta: a numbered folder under `deltas/` holding its intent, spec, status, and
plan. Its gates run in order, each a skill: `harness-spec` settles the contract, `harness-plan`
arranges the work, and `harness-build` builds, checks, and closes it. Each gate checks its own
precondition. To pick up work in flight, invoke `harness-build`: it reads where things stand and
routes. Abandoning a delta is explicit — the reason recorded, its intent returned to
`docs/deferrals.md` or discarded on purpose; `harness-build` carries the walk. If a harness skill is
not installed, say so and ask the owner to install it; this file is not a substitute.

## Decision rights

Stop for the owner where they decide or need to see something, and where work cannot honestly
continue. Everywhere else, say what you are doing and continue under **Next:**, with what you will do
unless the owner says otherwise.

- **Always the owner's, whatever any setting below says:** everything in `docs/irreversibles.md` ·
  discarding anyone's uncommitted work · changing what the product promises once its contract is
  approved · accepting a delta's work before it merges.
- **The owner's in this repo**:
  - product direction and the protective rules around secret values
  - real-credential access, publication, and replacement of the zsh product
  - approving a delta's contract
  - approving its plan *
  - seeing a preview before the contract, when how the product looks or behaves is still open
  - how acceptance is presented before merge (acceptance itself always comes before merge)
  - push after merge *
  - look-and-feel refinements
  - depth, normal or deep

  Ordinary Go dependencies and CLI, output, or schema choices within an approved delta are shown
  with their reasons, then proceed unless the owner objects. Local checkpoint commits follow the
  same show-and-proceed rule, subject to `Git and commits`.

  A delta's contract may change the items marked * for that delta. Delegating push after merge takes
  effect only once the owner has removed `git push` from `docs/irreversibles.md`; until then the push
  waits for their go-ahead.
- **Safe to assume:** reading and exploring · edits inside a task's boundary · running checks · the
  delta branch, and commits on it once its plan stands · dispatching helper agents, with their order,
  tier, and split · writing a delta's records, and committing them with any truth-file change the
  owner approved in that gate · deferring something by name · any reversible local action.

## Safety floors

- **Irreversibles** (`docs/irreversibles.md`): stop, say what would happen in plain words, and get
  the go-ahead. A direct ask for the action is the intent; the go-ahead comes after the consequences
  are said. Where the runtime supports it, an installed guard enforces this.
- **At any stop, end the turn on the question.** Words the owner said before seeing what they now
  decide — the original ask included — name where they want to go; they do not decide it. Only their
  answer in a later message does.
- A blocked tool call or a denied permission is a signal: stop and surface it, with no workaround.
- Secrets and credentials stay out of output, logs, and commits.
- **Unexplained change:** any working-tree change that appears after the last conductor commit and is
  not the verified return under inspection. Stop before the next write or commit. The owner chooses
  one disposition — offer all three, with your recommendation: adopt it into a named task; preserve it
  at a named recoverable location; or discard it. Discarding needs their explicit permission. A ruling about which product truth controls does not
  choose a file's disposition. `Set aside` means preserve, and is complete only when its location and
  owner are recorded.

## Evidence and recorded state

- "Done" needs evidence: the check that ran, its command, and what it showed. Green tests alone do not
  prove what the owner will use: run the real thing yourself. Hand the owner only what needs their
  judgement or their hands, with what to look at and what they should see.
- A task's check is decided before its code: in the plan, or in a quick fix's declaration line.
- Surface a decision bigger than the task at hand: now if it blocks, otherwise at the next pause, with
  a recommendation.
- Recorded state beats recollection. Pick work up from the files (status, plan, git log), and before
  stopping, record what the next session needs.

## Where truth lives

- `docs/product.md` — what the product is and why; updated at every close.
- `docs/design.md` — how it looks and feels; a product with no face has none.
- `docs/context.md` — the product's glossary, created on first need. When it exists, read its contents
  once per session, before the first harness decision or dispatch, and use its terms.
- `docs/deferrals.md` — decisions parked on purpose, each with the moment it comes due; created on
  first need. An idea parked in passing ("someday") is clarified with the owner in one line first.
- `docs/decisions/` — choices worth a future reader's time; its `README.md` holds the test and the
  entry shape.
- `docs/irreversibles.md` — actions that always wait for the owner's go-ahead; the guard is generated
  from it.
- `docs/archive/` — finished deltas · `deltas/` — work in flight, each with its own status file.
- `.harness/` (gitignored) — the harness's workspace: `observations.md`, `staging/`.

## Keeping this file true

Slot sections change in place, a line entering only after a lived episode and announced when made.
Other sections change only through `harness-init`'s audit; note an improvement as one line in
`.harness/observations.md`. Wrongness in the truth files is fixed when noticed; a conflict between the
files and reality goes to the owner.

## Git and commits

- Branch unless main holds nothing a bad commit could damage (no delivered product, no other
  contributor). A branch per milestone, a commit per verified task, truth files merged with the code
  at close, so main never holds code its own docs contradict. Quick fixes go to main.
- In a build, only the conductor runs git; a dispatched helper agent never does.
- A delta's plan, once approved or standing under a delegated approval, is the standing permission to
  commit on its branch. A quick fix's unobjected declaration permits its one commit. A delta's own
  records — its folder under `deltas/` — are committed by the gate that writes them, at any stage, on
  the branch the delta is on (main until build cuts its branch), together with any truth-file change
  the owner approved in that gate (a glossary term, a backfilled gap) and nothing else. Outside these, no
  commits.

## Commands

- build: `go build ./...` · test: `go test ./...` · run: `go run .` · lint: `go vet ./...`
- The trusted check — the one the owner believes: `go test -count=1 ./...` and
  `go test -tags=acceptance -count=1 ./...`, using synthetic credentials and isolated state.
  `scripts/run-suites` runs the same tests in parallel parts, in about 40 seconds; run nothing heavy beside it.
- website: see it with `python3 -m http.server -d site 4180` · after a change to `site/`, `scripts/check-site`, and
  `scripts/draw-images` when the opening, colours or logo changed

## Environment quirks
<!-- a line enters only after something actually broke here: what failed, what to do instead -->
- `rm` is blocked by the safety hook; use `trash` for generated-file cleanup.

## Style deviations

Follow the codebase as found; the linter owns what it can enforce. Only exceptions the owner ruled on
live here.

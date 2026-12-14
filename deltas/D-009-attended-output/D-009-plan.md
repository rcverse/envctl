# D-009 — plan
D-009-attended-output · governed by: D-009-spec.md · depth: normal · approved: 2026-12-14

## Arrangement
Linear. Prove the outcome-first layout through the restore flow, then apply its language and
hierarchy to the remaining inventory. The direction is in Decision 1 and `docs/design.md`.
Verified task commits go on `D-009`. Main receives the work after the owner's acceptance.
Milestone review: independent agent review waived by the owner on 2026-12-14 for the
presentation-scoped change. Conductor checked behaviour and compatibility. Owner judges the
attended result using the compiled walkthrough.

## Slices — one working set each
- S1 Restore — serves A1, A2, A7 · slice check: synthetic dry runs, conflict-menu runs and apply
  results show every outcome, including index-only work, partial failure and a missed coverage
  stamp. The existing plain command and PTY checks preserve their output, choices and statuses.
  Restore is one conversation from plan through application, with locked state shared by the views.
  review: none
  tasks: T1
  carry-forward: use `counted` for count wording and `deliverySetting` for shell-export settings.
  The restore view keeps the existing plain writers and separates updates to already-matching
  values' list entries. Keep the same presentation and machine-output boundary in S2.
- S2 Other attended commands — serves A3, A4, A5, A6, A7 · slice check: synthetic runs exercise
  the reviewed command inventory, including failure and mixed-outcome paths. Compare exact plain
  output, errors, exit status and explicit payloads with the baseline cases and run the trusted
  suites. Check both no-colour and coloured attended presentation. Judge the live layout together
  with Restore at acceptance, using output generated with synthetic state.
  review: none
  tasks: T2, T3, T4, T5
  carry-forward: the built candidate and 0.4.1 match stdout, stderr and exit status in 47
  synthetic invocations. Both trusted suites passed on the same product source. The acceptance
  walkthrough pairs seven captures from the two binaries in
  `.harness/staging/D-009/attended-comparison.md`. At retirement swap the delta's manifest entries
  for its archive note.

## Tasks — each slice's join here when it unfolds

- T1 Restore plan, choices and receipts · serves A1, A2, A7 · respects Decisions 1–3 ·
  boundary: restore presentation and its tests, shared names for delivery settings ·
  check: `go test -count=1 -run '^(Test(AttendedRestore|Restore|StoreRestore))' .` — red on
  machine plan records, hidden index-only changes, or a conflict menu that omits the full plan and
  choices. Plain output, exit status and menu input remain covered by the existing cases ·
  venue: inline
  status: done · red: `go test -count=1 -run '^(Test(AttendedRestore|Restore|StoreRestore))' .` →
  missing full conflict plan, index-only detail and readable partial result · green: same command
  → all pass, including plain output and menu choices · files: restore.go, restore_view.go,
  restore_menu.go, restore_test.go, restore_menu_test.go, render.go
  Re-verified after the compiled walkthrough exposed an unclear value-only conflict: red:
  `go test -count=1 -run '^TestRestoreMenuDefaultsKeepAndConfirms$' .` → value difference missing ·
  green: full T1 command → all pass · files: restore_view.go, restore_menu_test.go

- T2 Doctor findings and backup coverage receipts · serves A3, A4, A7 · respects Decisions 1–3 ·
  boundary: doctor and backup rendering and tests · check:
  `go test -count=1 -run '^(Test(AttendedDoctor|AttendedBackup|Doctor|Backup))' .` — red on an
  ungrouped finding, an unlabelled backup path or a receipt that obscures a coverage-write failure ·
  venue: inline
  status: done · red: `go test -count=1 -run '^(Test(AttendedDoctor|AttendedBackup|Doctor|Backup))' .`
  → no grouped doctor findings or full/selected backup wording · green: same command → all pass,
  including exact plain findings and saved-archive coverage failure · files: doctor.go,
  doctor_test.go, backup.go, backup_test.go

- T3 Skill installation plans and outcomes · serves A5, A7 · respects Decisions 1–3 ·
  boundary: skill rendering, install progress reporting and its tests · check:
  `go test -count=1 -run '^(Test(AttendedSkill|Skill|PlainSkillBytes|RenderedSkill))' .` — red on a
  current target counted as installed or an earlier success missing from a later failure ·
  venue: inline
  status: done · red: `go test -count=1 -run '^(Test(AttendedSkill|Skill|PlainSkillBytes|RenderedSkill))' .`
  → mixed count wrong and earlier success absent · green: same command → all pass, including
  exact plain output on a later failure · files: skill.go, skill_test.go, acceptance_test.go

- T4 Shared attended caller output · serves A4, A6, A7 · respects Decisions 1–3 ·
  boundary: list, manifest receipt, shared guidance, freshness and delivery warnings, caller
  receipts, attended help and fresh entry failure, and their tests · check:
  `go test -count=1 -run '^(Test(Attended|Rendered|Plain|GlobalTUI|List|Manifest|BackupFreshness))' .`
  — red on merged guidance, a raw manifest receipt, an unexplained list marker, a raw freshness
  warning or a changed machine payload · venue: inline
  status: done · red: `go test -count=1 -run '^(Test(Attended|Rendered|Plain|GlobalTUI|List|Manifest|BackupFreshness))' .`
  → merged guidance, old receipts, unframed lookup/help and freshness paths · green: same command
  → all pass, including forced JSON success, errors and help, and unchanged manifest file bytes ·
  files: main.go, tui.go, help.go, commands.go, ask.go, remove.go, manifest.go, freshness.go,
  entry.go, delivery.go, load.go and their targeted and acceptance test updates
  Acceptance recheck: red: `go test -tags=acceptance -count=1 ./...` → the hidden-selection
  assertion still expected the former attended wording · green:
  `go test -tags=acceptance -count=1 -run '^TestAcceptanceSelectiveExport$' .` → passes with the
  revised attended assertion and the byte-exact plain assertion · files: acceptance_test.go

- T5 Sync the public source manifest · serves A7 · respects Decision 3 · boundary:
  `public-files.txt` entries for files created by D-009 · check:
  `go test -count=1 -run '^(TestPublicFileManifest|TestPublicTreeScan|TestReleaseCandidate)' .` — red
  when a tracked file is unclassified or the source fixture cannot build · venue: inline
  status: done · red: `go test -count=1 ./...` → unlisted delta records and restore view, missing
  restore renderer in release fixtures · green: `go test -count=1 -run '^(TestPublicFileManifest|TestPublicTreeScan|TestReleaseCandidate)' .`
  → manifest, scan and release-fixture checks pass · files: public-files.txt

## Coverage
A1 and A2 belong to Restore. A3 through A6 belong to the other attended commands. A7 applies to
both slices and to the combined check against 0.4.1. Every slice serves the contract and keeps its
checks within the synthetic-state and presentation boundary.
T1 covers A1, A2 and A7. T2 covers A3, backup in A4, and A7. T3 covers A5 and A7. T4 covers
list in A4, A6 and A7. T5 checks the source inventory and packaged commands for A7. Every
criterion and task has a check.

Acceptance walkthrough: steps 1–3 show A1–A2 (restore plan, choices and result). Step 4 shows A3
(doctor). Steps 5–6 show A4 (list and backup). Step 7 shows A5 (skill). The task checks cover A6
(other attended results) and A7 (compatibility and protection).

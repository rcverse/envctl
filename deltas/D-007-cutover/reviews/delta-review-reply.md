## Part 1 — The contract

**D-007 delivered the switch and retirement, but four acceptance criteria are partly met.** The candidate acceptance came after installation work began, the recovery record proves counts rather than exact name-set equality, and the everyday-use evidence and close records overstate what was checked.  
I reviewed `6c3ba4a` against `cfd087d`. Branch `D-007` has since advanced to `c0a26cf`.

### Findings

1. **Must-fix — A1. Candidate acceptance came after the first live change.** `D-007-spec.md:15–17` puts acceptance before any live change. `D-007-status.md:18,24–26` records the versioned binary being copied into the owner's installation, the backup and dry run, and then candidate acceptance. The PATH switch did wait for acceptance. Record the earlier installation as a variance against A1, and put explicit candidate acceptance before installation and recovery work in the walkthrough.

2. **Must-fix — A2. Four matching counts leave an exact-name gap.** `D-007-status.md:22–25` records a complete zsh backup, ten `skip` results and a verified snapshot of ten names. `restore.go:421–435` can return `skip` for a matching Keychain item absent from the index. The backup and parity counts give evidence of coverage, but the record does not establish that the archive and saved index held the same set. Use existing owner-held evidence of an exact comparison if available. Otherwise record the limit and require an owner-side set comparison that reports only equality and counts.

3. **Must-fix — A8. The everyday-use run skips required observations.** `.harness/staging/D-007/e2e:126–151` checks rotation with a value probe and `doctor`, checks show-again with a fresh shell and `run`, and checks backup and dry restore with the archive and plan summary. None of those sections runs all three required checks. `.harness/staging/D-007/evidence/e2e-5-live.log:12–27` confirms the coverage, while `D-007-plan.md:150` says `doctor` passed after every step. The later typed-entry check covers entry and removal. Correct the claims in the plan and `docs/cutover.md:58`, then obtain the missing per-step evidence or record an owner-approved variance. Check command exit status alongside output so an error cannot satisfy an absence check.

4. **Must-fix — A8 and the old-state-copy non-goal. Cleanup reaches beyond the run's files.** `.harness/staging/D-007/e2e:159–165` sends every matching preserved Go index to the Trash, including any that predated the drill. The fingerprint check comes afterwards. The live log records a matching fingerprint, so it supplies no evidence that an older regular file was moved in this run. Track the exact copy created by the drill, trash that copy, and include cleanup success in the final result. The current success line precedes the EXIT trap at `e2e:92–105,170–175`.

5. **Must-fix — A10. The plan and operative runbook contradict the accepted route.** `D-007-plan.md:4–8` still puts seven days before retirement. `docs/cutover.md:7–12,21–32` makes publication choices a precondition, directs readers to import credentials, and calls for a shell-hook update. Decisions 1, 5, 6, 7 and 10 prescribe in-place adoption, retaining the working hook, and retirement after the drill and acceptance. `docs/deferrals.md:12–15` also leaves the settled name and host open. Align the active instructions with those decisions. Give deliberate archive import its own clearly labelled recovery route.

6. **Noted — A4. The rehearsed rollback is harder to find than the manual route.** The tested helper is in gitignored staging. `docs/cutover.md:45,60` describes the manual operations, while `D-007-plan.md:30–34` carries the helper's operating instructions. Give the owner a durable pointer to the pinned helper, including the quiescence and fresh-shell checks. The accepted amendment superseded the proposed rollback card.

### Acceptance against the evidence

| Criterion | Verdict | Evidence |
| --- | --- | --- |
| A1 — Accepted candidate | **Partly met** | T1 records matching builds, mechanical gates and the D-006 Linux checksum match. `docs/release.md:48–56` identifies the Linux receipt. Status lines 18 and 26 put acceptance after the inactive binary was copied. |
| A2 — Recovery point | **Partly met** | T2 and status lines 22–25 record a complete encrypted backup, ten identical skips and byte-checked private copies of the index and backup-state file. Exact set equality is unverified. |
| A3 — Value parity | **Met** | Status line 25 records ten matches before the switch. `cutover:68–85,112–132` compares decoded values against the indexed set. `rehearsal-5.log:12–46` covers matches, omissions, a planted mismatch and malformed export output. |
| A4 — Rehearsed rollback | **Met** | T4 and `rehearsal-5.log:89–144` show a Go write, refusal while a Go process was active, restoration of all five original synthetic exports and a repeat rollback. The live drill used the same pinned helper. |
| A5 — Switch | **Met** | T5–T6 record the accepted binary on PATH, identical pre- and post-switch shell name lists, the exact indexed names, no Keychain/index drift and the owner-selected `run --only` passing its negative and positive checks. |
| A6 — Go backup coverage | **Met** | T7 records the owner's Go backup and `doctor` changing from no stamp to current name-and-policy coverage. Status line 40 records full coverage after the typed-entry check. |
| A7 — Agent surface | **Met** | T8 records the owner-visible preview and the version-matched `npx skills` install in both homes. T9 records the negative configuration search with a planted positive control. |
| A8 — Everyday use, drill and acceptance | **Partly met** | T10 and the live log show the operation sequence, rollback and switch forward, and matching final fingerprints. Status lines 39–41 record the withdrawn premature acceptance, the typed-entry check and informed acceptance. The per-step checks and cleanup have the gaps above. |
| A9 — Retirement | **Met** | T12 records rename, archive, updated local origin, successful remote resolution and an account listing with the old name free. The old URL redirects. Status line 41 puts owner acceptance and authorisation first. |
| A10 — Records | **Partly met** | T13 and `docs/cutover.md:52–60` record the installed checksum, route and outcome. `docs/product.md:58–62` and `docs/release.md:64` agree on the completed switch. The active runbook and the A8 claims need correction. |

### Checked and found sound

- The amendment carries through to the live drill, the corrected acceptance record and the rename-before-archive sequence. The retained zsh tool, checkout and archives support a later return.
- The pinned diff changes records, documentation and the manifest. The recorded live work adopted the existing store. I found no evidence of a push, Go repository creation, publication, real credential rotation, service or state-directory change, or headless consumer migration. The cleanup glob is the reachable exception to preserving older state copies.
- The synthetic rehearsal and live logs distinguish several real failures from passing paths, including the former late-writer failure and the planted hide and stamp failures.

**Counts.** 5 must-fix, 1 noted. 6 criteria met, 4 partly met, 0 not met.

**Ran.** Read-only Git history, diff, tree and blob commands, and Python for line numbering, inspection and SHA-256 comparison. **Read.** The brief and quality baseline in full, repository rules, contract, plan, status, all four earlier replies, changed docs, named tests, relevant Go source, the four staging scripts and the named rehearsal and e2e logs. Test and live-operation results above are recorded evidence.

## Part 2 — Security audit

**Yes. Real credential names entered private scratch records and process arguments, and failure paths could send names or ambient values to captured output.**  
I found no evidence of a real value in the reviewed output, or of a real credential name or reconstructible absolute home path in the pinned public files.

### Findings

1. **Must-fix — Real names leave the comparison process.** `D-007-plan.md:98–112` records `NAME set|unset` rows in before-and-after scratch files and allows a list mismatch to print the names that differ. `.harness/staging/D-007/shell-names:4–10` emits one row per snapshot name. In the live drill, `.harness/staging/D-007/e2e:59–76` also passes every snapshot name in the login shell's arguments. The live log carries the resulting count. Keep the exact comparison inside an owner-run process, have the child read the private snapshot itself, and return counts and a verdict. Handle the existing name-bearing files privately.

2. **Must-fix — Live failure output can disclose names that the green log never exercised.** `.harness/staging/D-007/e2e:134,141,159–165` lets default `run` diagnostics reach the log and republishes both streams from rollback and switch. `delivery.go:73–76,99–100,135–145` can warn with a real indexed name. `cutover:172–178` prints real names when the Go index has additions, removals or hidden entries. The saved live log shows paths and outcomes at `e2e-5-live.log:35–45`. Keep detailed diagnostics in the owner's terminal and emit a separate receipt with phase, exit status and counts for the agent.

3. **Must-fix — The live helper still trusts an environment that can contain credentials.** `.harness/staging/D-007/cutover:13–22,69–72` clears six settings but trusts the inherited rehearsal flag and derives printed paths from inherited `HOME`. The rehearsal case at `rehearse:67–71` explicitly unsets the flag. If the flag were inherited with the enabling value, or `HOME` itself held a credential value, a setting or path could reach argv or an error message. The red rehearsal log at `rehearsal-4-red.log:47–50` demonstrates the earlier path leak with a planted value. Start live operations from a trusted minimal environment and give synthetic overrides an explicit entry point. Cover flag and home collisions with synthetic inputs.

4. **Noted — The public scan cannot establish the absence of arbitrary credential names.** `public_safety_test.go:13–19,128–150` scans three generic pattern classes. The manifest test checks file membership and the documentation tests check wording, links and examples. Preserve those checks and use a private, owner-side exact-name comparison before publication, emitting only locations and counts. Home-relative paths and backup timestamps in `D-007-status.md:22–25` and `D-007-plan.md:119` describe private artefacts, but the reviewed files supply no local account component that resolves them into absolute paths.

### Checked and found sound

- The final parity decoder accepts quoted export assignments without evaluating them. It captures the values in memory and drops export stderr. The earlier value disclosures recorded in T3 and the red rehearsal used synthetic inputs.
- The live e2e log contains counts, outcomes and private machine paths. The backup is scoped to the synthetic entry. The default `run` probes receive real export-visible values in the child's environment as part of ordinary delivery, and their probe bodies test the synthetic entry without printing those values.
- The 104 manifest entries match the 104 paths at the pinned head. All four earlier replies are listed, and staging is absent from the tree. I screened all 104 blobs, the 65 distinct changed blobs across the 41 delta commits, and commit messages for private path and credential-shaped material. The D-007 examples I identified use placeholders, setting names or synthetic fixtures.

**Counts.** 3 must-fix, 1 noted.

**Ran.** Read-only Git object inspection and Python scans that reported locations and counts, with home paths redacted from displayed evidence. **Read.** The pinned public tree and delta history, plus the named staging sources and logs. The live stores, backup archives, Keychain and the two name-list files were outside the inspection. No envctl binary, `security`, staging script or delta check was run. No files were changed.
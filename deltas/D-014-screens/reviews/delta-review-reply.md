# Review reply: D-014, the whole delta

Reviewed: branch `D-014` at de7944e against `v0.6.0`, both built from `git archive` copies in /tmp/delta-review. Made-up values only.

**In short.** What a machine reads is unchanged, as far as I could make it differ. The contract is delivered except for four small faults on
screens. I would repair 1.1, 1.2 and 1.3 before acceptance; each is a few lines. 1.4 can be left and logged. 1.5 is inside the contract, but the
owner may notice it. Nothing I found touches a key's value, an exit code or a stream.

# Part 1: the contract

## Findings

### 1.1 An empty value no longer says it was empty. New since 0.6.0.
`internal/cli/wording.go:97`, for the message `"%s: %v"` raised in `entry.go` after the window closes.

I opened the window for `envctl set A_KEY --scope shell` and pressed Enter twice.

    window, new      ✓ Got it: 0 characters.
    caller, 0.6.0    ✗ A_KEY: value must not be empty
    caller, new      ✗ The value for A_KEY is not one envctl can keep. Nothing was saved.

The window already refuses every unsupported character, so by reading, an empty value is the only ordinary way to reach this sentence. A user
who presses Enter too soon sees a tick, then an error that does not name the one thing that was wrong. The plain message still does.
Repair: give the empty case its own words, such as "You typed nothing, so nothing was saved." `store.go:291` drops the reason the same way.

### 1.2 A name wider than the window gets a blank line above it and moves to column 4. New since 0.6.0. Acceptance 3 and 20.
`internal/render/page.go:233`, in `Columns.Row`. With one cell, nothing stands before the last cell, so the second case prints an empty lead line.

`envctl list`, 44 columns, a name of 48 characters:

    ◆ Shell
      A
      
        NEXT_PUBLIC_FIREBASE_MESSAGING_SENDER_ID_STAGING
      Z

0.6.0 printed that name at column 2 with no gap. It happens whenever a name is longer than the window less 2 columns; 40, 44 and 48 columns
showed it, 50 did not. By reading, a nameless place under `migrate`'s "Left for you" takes the same path.
Repair: a case for `last == 0` before the others, printing `lead + end(row.Cells[0])`. In a scratch copy that gave the right list, and the
render tests passed. Only excluding `last == 0` from the second case is not enough: by reading, the default case would then index an empty slice.

### 1.3 `migrate` breaks a path at its spaces. Acceptance 9.
Places in tables are kept whole. Paths inside sentences are not. At 60 columns, with keys in a file whose folder has spaces:

    ⚠ STRIPE_API_KEY is still in
      ~/.my settings for work/private and secret keys file, line 1.
      envctl did not change ~/.my settings for work/private
      and secret keys file: envctl could not write beside it.

I saw the same in "Another line may set it: …" (undo) and "It loads … inside a longer command or block".
Where: `migrate.go:534, 539, 657, 726, 731`; `internal/startup/edit.go:49`; `internal/startup/scan.go:288`. I ran 539, 657 and
`scan.go:288`; the others are by reading. 0.6.0 also broke such lines, at the window's edge, so this is a promise not met rather than a step
back. It needs a startup file with a space in its path. Repair: `render.Whole` around each path.

### 1.4 An answer typed before the question appears loses the blank line after it. Acceptance 3.
`internal/cli/remove.go:81-82`, in `readYes`. The page assumes the terminal showed Enter on the question's line. If Enter came earlier, it did not.

    y
    ✦ ENVCTL / REMOVE
      Remove a key

      ? Remove GITHUB_TOKEN from your Keychain and envctl's list? [y/N] 
      ✓ Removed GITHUB_TOKEN.

The same in `skill` and `restore`. It is better than 0.6.0, where `remove` and `skill` printed a second title on the question's own line. The
answer is still obeyed, as before. I would log it and leave it: dropping early input would change which keys answer.

### 1.5 Help still has uneven paragraphs. Judgement; inside the contract.
`internal/render/page.go:312`, in `Help`. Help is stored with its own line ends, and the page breaks each stored line by itself. A stored line
that is slightly too long leaves a stub in the middle of a paragraph. `envctl restore --help` at 80 columns:

    Application requires confirmation or --yes. --no-interaction requires
    --identity,
    and --yes unless --dry-run. Identity decryption works headlessly; otherwise a
    real terminal asks
    for a masked passphrase once with a five-minute limit. Per-item verified writes

At 80 columns only `restore` shows stubs like these; at 60 its whole text does. 0.6.0 broke the same lines inside words, so this is better than
it was, and acceptance 16 and a `settled` line both keep help's layout. But "uneven line break" is what the owner first complained of.
Joining the lines of a paragraph before breaking it would keep every word. I would do it, or name it in the closing brief.

## The four questions
- **The 21 items and 6 decisions.** Delivered, apart from 1.2, 1.3 and 1.4. Decision 6 holds in part; see 2.1. I found no behaviour that the
  contract, the brief or a `settled` line leaves out.
- **The brief, and the `settled` lines.** Every line of the brief is delivered, and no `settled` line makes it untrue. The closest is `load`
  giving warnings before exports on a screen. Each stream keeps its own bytes, and with stdout redirected the output is plain, so it stands.
- **Would the owner be surprised?** One thing deserves more weight than its line gives it. The open question about the bundled skill now
  reaches the public pages: `README.md` and `docs/agent-setup.md` show an agent saying "once more at Again", while the skill envctl ships still
  says "again at Confirm", "Delivery scope" and "Entry complete" (`operator-skill/SKILL.md:39, 74-92`). Until that is ruled on, agents will
  direct people to labels the window does not have. I agree with the recommendation to allow the change, and would not release without it.
- **The words.** I read the new captures of every command beside the demo's text, except the narrow and mode variants and most help pages. They keep
  its voice.

## The demonstrations
1. **Captures: confirmed.** I ran the whole sweep again with my own build: 231 text files, 229 without the two set-up ones. All 462 files,
   colour included, match `after/` once the throwaway folder's name is evened out. `viewer.py --print` works.
2. **Fault counts: confirmed.** 10 kinds over 161 screens for 0.6.0, none over 171 for the new ones. It counts none of 1.1 to 1.5: no
   capture meets the first four, and it has no count for stubs.
3. **Plain comparison: confirmed.** 211 cases, 0 differ.
4. **Website: confirmed.** `TestAcceptanceSiteShowsRealOutput` passes; `scripts/check-site` gives 35/35 at all six widths.
5. **Both suites: not run**, as I was told. By reading, `scripts/run-suites` gives each test in `internal/cli` to exactly one part.

# Part 2: the critic

## Does anything a machine reads differ from 0.6.0?
I found nothing.
- 1,100 random command lines, old beside new: pipes and `--no-tui` terminals, failing Keychain calls, a damaged list, a locked or read-only
  state folder, wrong options, piped answers. 0 differ in bytes, exit code, Keychain or list. Most were usage errors: 824 ended in
  1, 238 in 0, 34 in 2, and 4 reached my time limit in both versions.
- With `ENVCTL_TUI=always` in a pipe, stdout is the same for `list --json`, `export`, `manifest`, `load`, `run`, `--version` and
  `skill --print`. Warnings on stderr have the new words, as intended.
- With the page on, 32 endings gave the same exit code, and an error or warning on stderr in the same cases: yes, no, end of input, time
  limits, a partial failure, a mismatch, quitting a menu.

## Findings

### 2.1 The layout check passes faults that the contract rules out
`internal/cli/layout_test.go:21`. Decision 6 says a new command cannot drift. I gave `layoutFaults` seven bad pages, and it reported none:

    columns out of line          []      two full stops               []
    blank line inside a list     []      lower case, no full stop     []
    path broken at its spaces    []      scope without its word       []
    heading over one outcome     []

1.2 and 1.3 are real faults of the second and third kind, and no test saw them. A command that goes through `Rows` and `Message` gets most of this
right by itself. One that pads by hand, or puts a path in a sentence, gets no warning.
Cheapest step: add runs to `screens` with a name longer than 44 characters and with a spaced path, and flag a list that goes on at column 4
after a blank line. The rest can wait.

### 2.2 A message that ends in another error gets two full stops
`internal/cli/wording.go:265-292`. `exit.New(code, "%v", err)`, a form this code already uses, reads `The reason given..` when it has no entry
in `said`. `TestWordingOfEveryMessage` runs that very format and accepts it, because it only asks that a line end in a full stop
(`wording_test.go:132`). By reading, no user can reach it today: names are checked before those calls (`store.go:288`, `entry.go:64`,
`peek.go:25`). The next command can. Repair: do not add a stop after a final `%v`, and make the test refuse `..`.

### 2.3 Two rules have no test behind them
I broke 11 things in scratch copies and ran the related tests. Nine were caught, including the peek window's signal trap, the entry window's
`-f`, the blank line before a program's output, `~` in paths, and speaking before the window opens. These two were not:
- **The peek window's `-f`** (`internal/entry/scripts.go:292`). Without it the peek tests still pass, in both builds;
  `TestEntryWindowIgnoresTheUsersShellSettings` covers the entry window alone.
- **`restore`'s warning colour** (`internal/cli/restore_view.go:68`; acceptance 6). With "will be replaced by the backup's value" given the
  quiet colour, the restore, screen, colour and website tests still pass.

### 2.4 Left behind
`deliverySetting` (`internal/cli/delivery.go:170`) has no caller now. 0.6.0 used it in three files. It still says "hidden from shell export".

## The window review's two must-fix findings
Both are repaired.
- **A signal just after Enter:** `scripts.go:305` ignores signals until the window is clear. Putting the old line back makes
  `TestPeekClearsWhenASignalFollowsEnter` fail.
- **The user's zsh settings:** both scripts start with `zsh -f`. I ran each by its first line with a `~/.zshenv` that aliases `say`, `heading`
  and `closing`, locks `columns` and `window`, and turns tracing on. Both finished normally and showed no trace.

## Judgement, no action needed
- A wrong first key in the scope menu shows ✗ and the reason in the window, while the caller says "• Cancelled. Nothing was saved." The caller
  knows no more than that, and 0.6.0 also called it cancelled.
- `restore --dry-run --keep A` with another key unsettled lists `A` as different but not as settled. The error names only the unsettled one.

## Not checked
Real Ghostty or Terminal.app windows, the real Keychain, Safari's engine for the website, and the full suites. I looked at the dark banner but
not at the animated clips. The repository was not changed. Scripts are in /tmp/delta-review/work; throwaway folders are there, in /tmp/dr14-*
and in /tmp/de-*.

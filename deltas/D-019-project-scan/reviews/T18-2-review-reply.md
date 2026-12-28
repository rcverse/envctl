# D-019 T18-2 — security review of the words of `scan` and `migrate`

Commit `ef14406` against `d6bba55`. I read `read.go`, `find.go`, `scan.go`, `migrate.go`, `migrate_picker.go`, `startup/scan.go` and `run.go`, and drove the real screens in a
scratch copy with made-up keys. "Proved" means that I ran it. "Judgement" is marked.

## The answer

**Do the new words stay true in every case that shows them?** No. Four sentences are false, or advise a wrong step, in cases that ordinary files reach. One of those steps
replaces a key that envctl already holds.

**Does any show more than before?** No. The commit changes fixed sentences only. No sentence takes in a new name, path or value, and the places that decide whether a name is
shown are unchanged.

| # | Finding | Weight |
| --- | --- | --- |
| 1 | "To save it yourself, run: envctl set NAME" stands beside a key that envctl already holds, and that step replaces it | must-fix |
| 2 | "that program reads only its .env file" is often not the reason why the test failed | must-fix |
| 3 | "This line has a quote or bracket that is not closed properly. Correct the line" stands at lines that have none | must-fix |
| 4 | "every program and agent in a new terminal gets it" is false after `scan` when `~/.zshrc` has no loading line | must-fix, small |
| 5 to 10 | See below | noted |

## Must-fix

### 1. The advice to run `envctl set` can replace a saved key (`internal/projects/read.go:15`, shown through `internal/cli/scan.go:177`)

`sortFound` takes the lines that the reader could not use as they are. It never compares their names with envctl's list. The old sentence gave no step, so this did no harm.
Now the step is a command, and nothing on the page says that the name is taken.

*Proved, in the shell of `scripts/play`:* envctl holds `GITHUB_TOKEN`. A project has `GITHUB_TOKEN=made-up$other-value-77`.

```text
▤ Check these yourself (1)
  GITHUB_TOKEN   ~/Case/two/.env, line 1
    Some programs read this value differently from others, so envctl did not guess. To save it
    yourself, run: envctl set NAME
```

I followed the advice. The saved value was gone afterwards, and envctl keeps no older one. `set` does say "replaces the saved value", but `scan` has just told the user to do it. The
brief promises the opposite: "envctl keeps its own and says so". Two more forms, also proved:

- The line holds the *same* value, such as `HELD_KEY: value`. One page then lists the key under "Already in envctl" and tells the user to save it.
- Two projects share `A_KEY`, and a third has `A_KEY=x$y`. The user saves the recommended key, follows the advice for the third line, and replaces what was saved a minute ago.

*Repair:* give the command only when the name is free. Otherwise say that envctl already has a key with this name. A name that is recommended in the same list is not free either.

### 2. A failed test does not mean that the program reads only its `.env` file (`internal/cli/scan.go:295`)

The old sentence said "the program *may* read only its .env file". The new one states it as a fact, and says "with the command above", which names one key only.

*Proved:* envctl holds `OPENAI_API_KEY`. A project has the same value as `CLAUDE_KEY`. Its program reads `CLAUDE_KEY` from its environment first, and from `.env` second. With the `#` in place:

```text
% envctl run --only OPENAI_API_KEY -- myapp
myapp: no key
% envctl run --only CLAUDE_KEY=OPENAI_API_KEY -- myapp
myapp: works
```

So the page tells the user to keep the plain-text line, for a reason that is false. The cases that reach this:

- A key that was already saved and has another name in the file. `afterwards(held, nil)` never gives the line "In a project that calls it…".
- Two or more keys. The command has only the first name, and the page lists the old lines of all of them.
- Three or more names for one key. Only the first other name gets a command.
- A key inside a longer value, such as `OLD_URL=https://me:KEY@…`, which the acceptance test's own page lists. The `#` switches off the whole address.
- A key inside a value over several lines. There a `#` does not switch the line off. It becomes part of the value: bash gave back `#  "key": "…"` as text.

`docs/usage.md`, step 3, still says it correctly: the program "may read only its `.env` file, or expect another name".

*Repair:* put "may" back, name the second cause, and say that the command needs the key and the name of that line.

### 3. The sentence on quotes stands at lines without an open quote (`internal/projects/read.go:16`, from `extent`)

`extent` gives `whyQuote` whenever it cannot tell where a line ends. An open quote is only one of the reasons. The old sentence had this gap too, but the new one tells the user to
correct the line.

*Proved*, each with a key on the line below, which is then not offered:

| Line that is named | What is there |
| --- | --- |
| `SIZE="5\" wide"` | The quote is closed. bash and zsh both read `5" wide` and then the next line. A user who "corrects" it breaks a line that works. |
| `DATA_DIR=C:\data\`, and `GREETING=it's fine` below it | No quote and no bracket. The apostrophe is on the next line, which the page does not name. |
| `PROMPT_TEXT=cat <<EOF` | No quote and no bracket. |

*Repair:* say what is always true, for example "envctl can't tell where this line's value ends. Often a quote or bracket is not closed." Advise a correction only if the user finds one.

### 4. Shell needs the loading line, and `scan` does not add it (`internal/cli/migrate_picker.go:270`)

`migrate` adds the line to `~/.zshrc`. `scan` does not, and does not mention it. The home page offers `scan` to someone who has no keys yet, and that person usually has no such line.

*Proved:* in the shell of `scripts/play` I saved `ANTHROPIC_API_KEY` from `scan` with Shell. A new login terminal did not have it.

The fault errs on the safe side, because fewer programs get the key than the page says. But this is the sentence on which the user chooses, and it is untrue in the usual first run. The old
words had the same gap. The entry window already has the missing part: "Needs envctl's loading line in ~/.zshrc."

## Noted

5. **"It skipped the rest of this file" is not true for saved keys** (`internal/projects/read.go:16`, `internal/cli/help.go:329`). `Places` still searches every line. *Proved:* with `GREETING=it's fine` on line 1
   and a saved key on line 2, one page lists line 2 under "Already in envctl" and says that everything after line 1 was skipped. The old "offers nothing from the rest of this file" was true.
6. **The advice to use `envctl set` cannot work for some values** (`internal/projects/read.go:15`). *Proved:* `MAIL_PASSWORD=synthetic-pässwörd` without quotes gets this sentence, and `set` refuses the
   accent. With quotes the same value correctly gets "envctl can't store this value." A value that is unclear and over about 4,000 characters is refused by `set` as well. Both refusals are clear
   and save nothing.
7. **"Put what you normally type to start it" fails for common forms** (`internal/cli/scan.go:285`). *Proved:* `NODE_ENV=dev myapp`, `source .env && myapp` and an alias all give "The program could not be
   started." `cd one && myapp` is worse: envctl gives the key to `cd`, and `myapp` then starts without it, in the wrong folder, with no warning. After finding 2 the user would blame the program.
8. **"Only a program *you* start"** (`internal/cli/migrate_picker.go:271`). An agent can start one too, and envctl does not ask. *Proved:* a program without a terminal ran `envctl run --only` for a Command key
   and its child had the key. `docs/security.md` says this plainly. *Judgement:* "a program started with" is as short and promises less.
9. **Help says that every unsure line is shown** (`internal/cli/help.go:327`). *Proved:* `GREETING="hello $USER, good day"` is not listed. Only lines that look like a key are, or lines that hide the rest of the
   file. The old help said the same.
10. **Small untruths in the count and in two reasons.** *Proved:* with two values of `API_KEY`, each in two projects, the page says "2 keys have the same value … they are worth saving", and then "2 different values have
    this name. You can save one." The line `ghp_…KEY: value` gets "The text before the =", and has no `=`. With several rows, "Same name, different value" still says "a key with this name".

## What stood up

- No value, or part of one, was on any screen that I drove. The acceptance tests that search the output for each made-up value pass.
- True wherever I could make them appear: the sentences on a value over several lines, on a name that is too long and on a name with a wrong character; the headings "Already in envctl, but also in your
  files", "Old copies still in your files" and "Check these yourself", the last one in `migrate` too; and "Your files also call it".
- `migrate` with Command chosen and the old line kept still says that programs can read the key in the file.
- The list keeps inside its window at nine sizes, from 80×24 to 30×20. The longer lines leave less room: at 44×16 one key shows at a time, where two did.
- In the scratch copy: `go vet ./...`, the tests of `projects`, `startup` and `render`, the plain tests for scan, migrate and home, and the acceptance tests for scan and migrate all pass. No scan test
  has an unclear line whose name envctl already holds, so none can fail on finding 1.

## Not checked

- The full suites. I ran the parts that touch the change.
- Readers other than bash 3.2, zsh and Node's own on the line in finding 3.
- The real Keychain, and a real Ghostty window. I used the stand-in and `tmux`.

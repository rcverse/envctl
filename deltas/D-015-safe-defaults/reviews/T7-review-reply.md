# Review reply — masking, the entry window and the state files (T1 to T7)

Reviewed: commit `8a7594a`, beside `v0.7.0`, both built with `-tags=acceptance` in a scratch folder, with a stand-in Keychain and
made-up values. macOS 27.3, Go 1.27.5. Line numbers are those of `8a7594a`.

## The answer

**Yes, by the request's own measure: a key that masking promises to hide can be shown.** It happens in the ordinary case of a program left
running (finding 1), and always when an agent runs its commands in a terminal of its own (finding 2). Two narrow cases show part of a key or
an odd one (findings 3 and 4).

In each of those cases 0.7.0 showed the key too, so masking adds no exposure there. It does less than it promises. I found no new route for a value
through the reader's arguments, environment or files, through the entry window, or through the state files. One old guard is weaker: reads
now accept a folder that envctl cannot secure, or leaves open to others (finding 5).

Finding 1 should be repaired before release. Finding 2 needs the owner's decision, because it touches the promise. Finding 6 is no leak, but it breaks
a promise in the brief and has a small repair.

## Findings

### 1. High — a key is shown whole when the started program ends while a piece of the key is held back
`internal/cli/mask.go:366-368`, called from `runMaskReader` when `run` finishes. New since 0.7.0: the promise is new.

The reader holds back the end of the output when it could be the start of a key. When the started program ends, `drain` lets go of that piece, also
when a program left behind still writes to the same pipe. The rest of the key then arrives, matches nothing, and is passed on.

    envctl run --only API_KEY -- sh -c '(printf "%s" "log: ${API_KEY%567890}"; sleep .6; echo "567890 end"; echo "again $API_KEY") & sleep .3' | cat
    log: made-up-value-1234567890 end
    again [API_KEY masked]

It needs no trick. A Perl server left running, which logs lines holding its key through normal buffered output (8 KB blocks that end
anywhere), showed the whole key in **6 of 24 runs**. I varied only the moment at which the started program ended. `drain` also stops after 1 MiB
and lets go in the same way in the middle of a busy stream; that part is from reading the code.

This breaks acceptance items 1 and 4 together. Repair I tried: remove the `if s.open { s.masker.flush() }` at the end of `drain`. A pipe with
no writer left has already been flushed at its end, inside `take`. In a scratch copy the command above then gave `log: [API_KEY masked] end`, and the
masking and `run` tests passed. The cost: a held piece arrives after `run` returns, and only when something is still writing.

### 2. Medium — an agent that runs commands in a terminal gets no masking, and Decision 1 says there is no such agent
`internal/cli/mask.go:144-145`; `D-015-spec.md:89` ("agents never have one"); `internal/cli/help.go:136`. The premise is new.

On a pseudo-terminal the key comes through as it is:

    script -q /dev/null envctl run --only API_KEY -- sh -c 'echo "$API_KEY"'
    made-up-value-1234567890

Agents do have terminals. The command tool in the installed Codex (0.180.0) describes an option with the words "True allocates a PTY for the
command; false or omitted uses plain pipes", which I read in its program file. I did not run Codex. From memory, unchecked: some editor agents and
other command-line agents work in a terminal by default.

The brief promises "your agent sees `[OPENAI_API_KEY masked]`". Choices for the owner: say in the help, the guides and the operator skill that an agent
must run `envctl run` without a terminal; or add a way to ask for masking on a terminal, which the skill then always uses. I recommend the
wording for this release and the option later.

### 3. Low — where two keys overlap, the end of the second is shown
`internal/cli/mask.go:80`. The search goes on after the first match, so a longer key that began inside it is not found.

    ONE=AAAA-made-up-shared   TWO=made-up-shared-secret-tail-9876
    envctl run --only ONE,TWO -- sh -c 'echo "AAAA-$TWO"' | cat
    [ONE masked]-secret-tail-9876

TWO was printed whole, 17 of its 31 characters came through, and the note names ONE alone. It takes two keys where one ends as the other begins,
and output that joins them so. A key fully inside another is masked correctly. Repair: mask the union of all matches, or say so in the security guide.

### 4. Low — an inherited key with bytes that are not UTF-8 is not masked
`internal/cli/mask.go:212`. The values go to the reader as JSON, and Go's JSON replaces such bytes, so the reader looks for another value. With a saved
name `OLDPASS` and an inherited value holding the byte `ff`, the value came through whole. envctl cannot save such a value itself, so only
the inherited kind of acceptance item 1 is touched. Repair: send the values as `[]byte`.

### 5. Low — reads accept a folder that envctl cannot secure, and nothing says so
`internal/store/store.go:225-226`. New since 0.7.0. Item 11 wants reads to leave the mode alone; these are its side effects.

- **Loose mode.** After one `export` or `run`, 0.7.0 had turned a 777 folder into 700. The new version leaves it at 777 until the next write.
  While it is open, another account that can reach the folder can replace the names file and turn a Command key into a Shell key, and the next
  `export` prints it. `doctor` says nothing about the mode.
- **A folder that envctl may not change.** I used a locked folder (`chflags uchg`) to stand for one with another owner. 0.7.0 `export` stopped with
  "cannot secure the state directory". The new version printed the Shell key.

Reaching this takes a folder someone loosened, or an `ENVCTL_DIR` that points at someone else's. Repair: `doctor` warns, and `run` and `export`
refuse a folder that others can write to or that another account owns. A sandbox that only denies writing passes both checks.

### 6. Medium, no leak — a caller can wait until a server left running ends
`internal/cli/mask.go:277` and `:300`. New since 0.7.0. When one of the program's pipes ends, the reader closes its own end but keeps the caller's stream
open until both pipes have ended. A caller that reads standard output to its end, as `$(...)` does, then waits for a server that kept only
standard error:

    program: sh -c '(exec >/dev/null; sleep 4; echo done >&2) & echo started', with the two streams on separate pipes
    0.7.0   stdout ended after 0.02 s
    new     stdout ended after 4.03 s

With a real server that is for ever. The other way round is the same. Repair I tried: close the caller's stream where the pipe is closed. The
wait was gone, and the masking and `run` tests passed.

## Other things I saw

**Backup record**
- **Low: a kill can hide a changed value.** `saveSeen` writes the Keychain at `store.go:337` and notes the change at `:353`. I killed envctl between them: the
  Keychain had the new value, there was no `value-changes` file, and `doctor` said `ok: backup covers`. `restore` notes first, for this very reason.
- **Low: a clock that was ahead hides changed values.** `freshness.go:66`, `restore.go:411`. I restored a backup stamped ten minutes ahead, as from a Mac
  with a fast clock, and then replaced a key. `doctor` still said `ok: backup covers`. Repair: a restore stamps the earlier of the
  backup's time and the present.

**Running programs**
- **Low: a server left running can be ended.** `mask.go:270-279`. If a neighbour that shares envctl's output makes it non-blocking and the
  caller is slow, the reader takes "try again" for a caller that is gone and closes the pipe. The server then dies of a broken pipe. In 0.7.0 the
  same server lost some output and finished.
- **Low: the end of an unfinished line waits.** With a key that begins with `m`, a program that printed `Confirm` and waited showed `Confir`. It can
  confuse an agent that answers prompts. It follows from the design and is worth a line in the guide.
- **Trivial:** two TCP sockets count as one place (`mask.go:215`), so standard error came out on standard output. Pipes, files and Unix sockets are
  told apart.

**The reader as a place where keys live**
- It holds every value for as long as anything can write to the output, also when what is left has dropped the key from its environment
  (`env -i`). It ignores an ordinary `kill`; I saw both. This follows from Decision 2 and is no finding, but the security guide should say it.

**Entry window**
- **Low:** without paste marks, a paste that begins with a line break chooses Command and lands in the value (`scripts.go:294`). Item 8 says a line break inside a
  paste chooses nothing. Nothing is shown, and saving still needs an Enter. It affects only terminals that do not mark pastes.

**Tests that prove less than their names say**
- `TestValueChangedDuringABackupIsNotCovered` (`value_changes_test.go:102`) takes the time and writes the record itself, and never runs `backup`. I moved the
  time in `cmdBackupRender` to after the values are read, which is the fault it is named for. It passed, and so did the other backup and restore tests.
- `TestProgramLeftRunningKeepsRunningMasked` (`mask_test.go:222`) prints whole lines only, after the program has ended. No piece is ever held at that moment, so it
  cannot see finding 1. This case fails today:
  `(printf %s "${API_KEY%67890}"; sleep .5; echo 67890) & sleep .2`

## What I tried that held

- **Splits.** 200,000 random texts made of five overlapping keys: no whole key was left, and a random split never changed the result.
- **Size.** 60 keys of 5,000 characters each, all masked, in 0.2 s.
- **The reader, looked at.** `ps` shows `envctl __mask 2` and no environment. Its open files are pipes, the caller's two streams and `/dev/null`, and it runs in `/`.
- **The reader, attacked.** TERM, INT, HUP, QUIT, USR1, USR2 and ALRM left it masking. After ABRT or KILL the program lost its output and nothing came through
  unmasked.
- **envctl killed** with half a key written: the key was still masked.
- **Streams.** A terminal on one stream and a file on the other: only the file is masked. A caller that stops reading ends the program, as before.
- **`--only A=B`.** Two sources for one variable and malformed forms stop before any Keychain read. `export` and `backup` refuse the form.
- **Entry window**, on a pseudo-terminal: marked and unmarked pastes, early, repeated, with several lines, up to 20,000 characters, and with a character it
  refuses. No pasted text appeared in the window. If the rest of a refused paste comes 30 ms late, it stays for the next program in that terminal; 0.7.0 does
  the same.
- **State files.** Names, scopes, times and the names fingerprint only, all mode 600. Two writers at once, a damaged record, and removal followed by a restore
  came out right.

## What I could not check

- The real Keychain, real Ghostty and Terminal.app windows, and Claude Code's sandbox. For the last I relied on the locked folder above.
- A folder owned by another account. That part of finding 5 is judgement from the locked folder and the code.
- Whether a debugger can read the reader's memory. I judge it no worse than reading the program's own.
- Codex or another agent really running `envctl run` in its terminal. I showed the effect with `script`.
- The whole acceptance suite, which the brief told me not to run.

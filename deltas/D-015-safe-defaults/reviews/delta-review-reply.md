# Review reply — D-015, the whole delta

Reviewed: commit `b3438b8` beside `v0.7.0`, both built with `-tags acceptance` in a scratch folder, with the stand-in Keychain and made-up
values. macOS 27.3, Node 24.21. Line numbers are those of `b3438b8`. "New" means new since 0.7.0. Everything below was run unless it
says judgement.

## Part 1 — the contract

**Does the product do what the 14 items and 6 decisions promise?** Almost. Items 2 and 3 do not hold when the output goes to a **file** (findings 1
and 2), and two help pages still promise what item 9 took away (finding 3). I found nothing that the contract does not mention, apart from the
effects of findings 1 and 2.

**Does the contract deliver every line of the brief?** One line fails: "Every command you run in a terminal, and every message scripts read, compared
with 0.7.0. Only the changes named here may differ." Findings 1 and 2 are differences that nobody named. The rest is there. The `settled` lines leave the
brief true. Items 11 and 12 and Decision 1 were reworded in `b3438b8`, after approval; the log tells the owner so for item 11 and Decision 1, and the
sentence added to item 12 only promises more.

**Does each demonstration show what it says?**
1. Yes. I ran `show.sh b3438b8`, and its output is identical to `show.txt`.
2. Yes, as far as it goes: 211 cases, the same 7 differ. It reads every program through a pipe, never through a file, so it could not see finding 1. It also
   shows that `set --help` and `ask --help` did not change, which is finding 3.
3. Not run, because it opens a window. I drove the same entry script on a pseudo-terminal instead: early paste, early typing, restart, late cancel and a paste
   that ends in a line break all did what items 7 to 9 say.
4. Yes for `run`: in the same sandbox component, with the stand-in Keychain, it works, and 0.7.0 fails. I did not repeat the test with the real Keychain.
5. The counts are right (338 and 398). I ran the tests for masking, pasting, backup records, restore, folders, scope and entry, and they pass. I did not run either
   whole suite or `scripts/check-site`. The website has indeed not changed since `bf75cc0`.
   The server test gave 72 of 72 for 0.7.0 and 0 of 72 for the new version.

**Would the owner be surprised?** Yes, by findings 1 and 2: a command can lose most of its output, or fail to write it, and still report success.

**The security review's findings** are repaired as the log says. The tests for them pass. I put two of the old faults back in a scratch copy, the early release of a held
piece and the late backup time, and the two tests that were weak before now fail on them. Not checked: a folder that another account owns.

### 1. High — a Node program's output to a file is cut short, and `run` still reports success
`internal/cli/mask.go:201-213` (`os.Pipe` in place of the caller's file). New. Breaks item 2, "byte-identical".

    envctl run --only SHOP_API_KEY -- node -e 'console.log(JSON.stringify({items:"x".repeat(200000)})); process.exit(0)' > out 2>&1
    0.7.0   exit 0   200013 bytes
    new     exit 0    65536 bytes, no message

Node writes to a file at once, but to a pipe only as fast as the pipe empties, and `process.exit()` drops what is left. Many command-line tools
written in Node end that way. Short lines are lost too: 200,000 lines and then `process.exit()` came out short in 7 of 15 runs, once with 26,624 lines left. 0.7.0:
0 of 15. With `--raw-output` the output is whole.

This is the ordinary case for an agent. In the Claude Code session I worked in, the command tool's standard output and standard error are one regular
file. In 0.7.0 the program wrote to that file itself. When the caller itself uses a pipe, 0.7.0 lost the same output, so only files are worse.

The same cause has a second, smaller effect: a program that must move about in its output file now fails. `ffmpeg ... -f mp4 /dev/stdout > film.mp4` wrote 2849
bytes in 0.7.0; the new version ends with 234, "muxer does not support non seekable output". `zip -q - FILE > a.zip` still gives a good
file, with other bytes in it. Judgement, not run: `pg_dump -Fc > file` is likely to lose the offsets that a parallel restore needs.

Repair to consider: a socket pair with large buffers in place of the pipe. In a small test outside envctl, a Node program that wrote 1 MB and exited lost nothing
through a pair with 1 MB buffers, and kept 8 KB with the default ones. A larger burst would still be cut, so the usage and troubleshooting
guides also need a line: "output that stops early: use `--raw-output`".

### 2. Medium — when the output cannot be written, `run` says nothing and exits with 0
`internal/cli/mask.go:277-288` and `:331-347`. New. Breaks item 3, "Exit codes … as in 0.7.0".

The program writes into the pipe and ends well. The reader then fails to write, closes the stream and tells nobody. On a small disk image that was full:

    envctl run --only SHOP_API_KEY -- /bin/dd if=/dev/zero bs=60000 count=1 >> full-disk/f
    0.7.0   exit 1   dd: stdout: No space left on device
    new     exit 0   dd reports 60000 bytes transferred

A nightly script that writes an export through `envctl run` would take a cut or empty file for a good one. From the code, `finish` also ignores a reader that died. Repair: the reader's reply
says that a write failed, other than for a caller that has gone, and `run` prints it and does not exit with 0.

### 3. Low — `set --help` and `ask --help` still say that the key is entered twice
`internal/cli/help.go:191`, `:297`, `:307`. New: true in 0.7.0, untrue now.

    envctl set --help   Terminal.app) and waits for masked, matching double entry.
    envctl ask --help   … Cancellation, mismatch, timeout or launcher failure prints no stdout

There is no second entry and no mismatch. The guides, the skill and the website are right; an agent that reads the help tells the user the old steps. Neither page says that Command starts
selected. `doctor --help` (`:471-474`) lists what makes a backup stale and leaves out a replaced value, which `doctor` now warns about.

## Part 2 — the critic, as someone who upgrades tonight

What I tried that held: captured, piped, redirected and teed output; 50 MB of binary data and a 30 MB line; progress bars; standard input, prompts and closed streams; exit
statuses and signals; nested runs; `A=B` with malformed, repeated and swapped names; servers left running; state files of each version read by the other. `run` takes about 1.5 ms
longer to start.

### 1. Medium — an agent with the 0.7.0 skill now talks the user into Shell when it means Command
`internal/entry/scripts.go:261`. New. `operator-skill/SKILL.md:74` of 0.7.0 has the agent say: "the `>` starts beside Shell. Press the down arrow once to highlight Command,
then Enter." With the new window those keys choose Shell. I pressed them:

    envctl --no-tui ask STRIPE_API_KEY   (down, Enter, paste, Enter, Enter)
    STRIPE_API_KEY set
    envctl list --json   … "hidden":["BLOG_API_KEY","SHOP_API_KEY"]

The key the agent wanted kept to one test loads in every terminal, and the receipt does not say so. The `>` on the screen is the only sign. The other direction goes wrong as
well: "Shell is already selected, so press Enter" saves a Command key, which `export` leaves out. An installed skill stays old until the user replaces it, and `doctor` does not
mention it: with the 0.7.0 skill in place it printed four lines and none about the skill. The update steps (`docs/install.md:128`) ask for a look at the skill but not why.

Repair: say it in the update steps and the release notes first of all, and let `doctor` warn about an installed skill that differs from the bundled one. Or name the scope in the
plain receipt, though scripts read that line. The same update steps are the place to say that a script which captures a key from `run` needs `--raw-output`.

### 2. Medium — after the upgrade, `doctor` says that no value changed since the backup, when one did
`internal/cli/doctor.go:248-249`. New. I made a backup with 0.7.0, replaced a key with 0.7.0, and then ran the new version:

    ✓ Your last backup covers every key and its scope.
      envctl has saved no other value since. It cannot see changes made outside
      envctl.

envctl did save another value: 0.7.0 did. 0.7.0 said "This does not check the saved values", which was true. The guides mention changes "before envctl 0.8.0", the screen
does not, and tonight is when it matters. The same happens if an older envctl is used again later. Plain output is still right. Repair: a record written by 0.7.0 can be told by its time without a
fraction of a second; for that one, keep the old sentence or advise a new backup.

### 3. Medium — the guide says that Claude Code's masking keeps the key from a command, but envctl hands it over inside the sandbox
`docs/agent-setup.md:119-121`: "a command never holds it … An unsandboxed command can still use a saved key through envctl." New, and so is the way round: 0.7.0's `run`
failed there. A sandboxed command can use it too. In the sandbox component, with a stand-in value in the variable:

    in env: stand-in-value
    envctl run --only SHOP_API_KEY -- …   program holds 24 characters, starts made      (the saved value)
    0.7.0                                 envctl: cannot secure the state directory

The same page says so itself at line 94. Someone who follows this recipe for a key they want out of reach has it in reach. Repair: "Any command that may run envctl, in the sandbox or not, can still get a saved
key." The security guide needs the same sentence.

### 4. Low — the skill's advice for a terminal hides a failed program
`operator-skill/SKILL.md:131`: "end the command with `2>&1 | cat`". New. The exit status is then that of `cat`:

    envctl run --only SHOP_API_KEY -- sh -c "echo test failed; exit 7" 2>&1 | cat; echo $?
    0

Line 123 asks the agent to report the program's exit status, so it would report success. Repair: add `set -o pipefail` to the advice, or redirect to a file and print that.

### 5. Low — for a damaged `value-changes` file, the remedy does not work
`internal/cli/freshness.go:62`, `internal/cli/backup.go:207`. New. I wrote one bad line into the file:

    envctl doctor   warn: backup stamp is unreadable or malformed; run: envctl backup
    envctl backup   backup: … (2 names, service: envctl)
    envctl doctor   warn: backup stamp is unreadable or malformed; run: envctl backup

It goes round for ever, until some key gets another value; then every key counts as changed and the next backup clears it. The warning also names the wrong file. The file is replaced in
one step, so damage is unlikely. Repair: `backup` writes the file anew when it cannot read it.

### 6. Low — where envctl may not write, `ask` and `backup` find out too late
`internal/cli/commands.go:191-232`, `internal/cli/backup.go:174-208`. New. In 0.7.0 the first read failed at once. Now the read passes, so in a sandbox that refuses writes to
envctl's folder:

    ask     0.7.0   envctl: cannot read NEW_KEY: index lock unavailable        (before any window)
            new     the window takes the key, says "Got it: 19 characters.", and then: cannot store NEW_KEY: … cannot secure the state directory
    backup  0.7.0   envctl: cannot secure the state directory
            new     the file is written, but its record is not, and the exit status is 2

In Claude Code's sandbox component as it comes, `ask` stops before the window with "cannot prepare entry for NEW_KEY", because sockets are refused. Neither that message nor the skill tells the agent
that the sandbox is the reason. With sockets allowed it goes as above. Repair: check that the folder can be written before the window opens.

### 7. Low — sentences that say more than is true
- `README.md:115` and `site/index.html:244`: "your agent sees `[NAME masked]` instead, unless the program changed the key first". Also not for a key under 8 characters, nor in a terminal of the agent's own.
  The guides say so. "Usually" would do.
- `docs/recovery.md:13-14` and `site/index.html:216`: a copied Keychain file "opens on another Mac only together with" a system file, and copying "is no longer enough". Apple's note says "might":
  "not every keychain file has an associated protected entropy file".
- `docs/agent-setup.md:120` links to `sandboxing#mask-credentials`. That page has no such section today and never mentions masking. The settings are described under
  `settings-reference#sandbox-credentials-envvars`, and the recipe agrees with that page.
- `docs/usage.md:132-135`: the paragraph about unknown names and exit statuses now stands under "When a program prints a key", where nobody looks for it.
- `conformance/matrix.tsv`, lines 72 to 76 and 218 to 220, still record double entry and its mismatch as covered by tests that no longer test it.

## What I could not check

- Real Ghostty and Terminal.app windows, the real Keychain, and Claude Code itself with its sandbox turned on.
- The whole of both suites, `scripts/check-site`, `scripts/draw-images` and `play.sh`.
- Which Node tools the owner uses that end with `process.exit()`. I showed the loss with short Node programs.
- A folder that another account owns, and network output over sockets.

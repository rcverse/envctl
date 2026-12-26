# D-017 — first window: what is typed there while envctl waits is hidden and dropped
D-017-first-window · depth: normal · 2026-12-27 · source: ledger item "Typing in the first window while the entry window is open"

The owner approved this brief on 2026-12-27.

The owner's ask: "hide and drop what is typed in the first window while set, ask and peek wait". Today a key pasted into the wrong window
stays on the screen, and the shell reads it afterwards.

## The brief

**What you will get**
- While `set`, `ask` or `peek` waits for its new window, nothing you type or paste in the first window shows, and none of it reaches your
  shell afterwards, whatever its length.
- The first time you type there, one line tells you: "⚠ What you type here goes nowhere. Use the new window."
- Ctrl-C still stops the command, after a long paste too. Ctrl-Z still pauses it, and `fg` goes on with typing hidden again.
- However the command ends, your terminal shows what you type again, exactly as before.
- Ctrl-C, or an agent that stops the command, no longer leaves envctl's temporary folder behind. The folder holds the key's name, never its value.

**What it will not do**
- Protect a key pasted into your agent's chat. When an agent runs `ask`, the first window belongs to the agent, and envctl cannot reach it.
- Hide what you type before the command starts or after it ends.
- Change the entry and peek windows, what is saved, exit codes, or any text that scripts and agents read.
- Close the new window when you stop the command in the first one. As today, a key typed there then is not saved, and the window says so.
- Import `.env` files, or publish anything. Both come separately.

**How you will be shown that it works**
- The same made-up key pasted into the first window, in the version of today and in the new one: on the screen, and at the shell afterwards.
- Each way the command can end or pause, with the terminal's settings compared before and after: saved, cancelled, time ran out, Ctrl-C, Ctrl-\,
  Ctrl-Z and `fg`, and the window closed. A paste of more than 1,000 characters is among them.
- The plain output of `set`, `ask` and `peek` compared with today's.
- A second check by a security reviewer: can a key typed in the first window still show, stay, or reach the shell?
- One try by you, in real windows with made-up keys: paste into the wrong window, and judge the line that answers.

**Your calls**
1. What happens to commands that were already waiting when the command started, as when you paste two `envctl set` lines at once into bash? I
   recommend that they stay and run afterwards, as today. To drop them too is simpler to build, but your second command would vanish without a word.
   **Ruled:** they stay and run afterwards.
2. Should the first window say that typing goes nowhere? I recommend the one line above, shown once. Without it, someone who pastes into the wrong
   window sees nothing happen and may paste again.
   **Ruled:** yes, the line above, shown once.

## The working contract

### Acceptance
1. With stdin a terminal and envctl in its foreground, echo is off from before the new window is asked for until the wait ends, for `set`, `ask` and
   `peek`, with structure or plain, and also when `set` starts from the home page. The Keychain is read before that time and written after it.
2. What arrives in that time is read and dropped while the wait goes on. However much it is, Ctrl-C and Ctrl-Z work. The end of a paste that
   is still arriving when the wait ends is dropped with it.
3. What waited before that time goes back to the terminal unchanged and in order, once, while echo is off (call 1). Where the system refuses
   to take it back, it is dropped. Ctrl-C, Ctrl-\ and Ctrl-Z drop it, as the terminal itself does in 0.8.0.
4. With structure on, the first key or paste adds one ⚠ message to the page, once. An answer that the terminal itself sends, late ones included, adds none.
   Without structure nothing is added.
5. SIGINT, SIGTERM, SIGHUP and SIGQUIT during the wait give the terminal its settings back, remove the private folder, and end envctl by that same signal, so
   the caller sees the same status as in 0.8.0. The last two points hold without a terminal too. A signal ignored at the start stays ignored.
6. Ctrl-Z gives the settings back before envctl stops. `fg` hides typing again; `bg` leaves the terminal alone, and so does a start in the background.
   Where no shell could resume envctl, Ctrl-Z stops nothing and typing shows for about 0.2 seconds.
7. The settings after the command equal those before it, on success, cancel, timeout, a window that fails to open, and each signal above.
8. Without a terminal on stdin, envctl neither opens nor changes any terminal, because it could be the agent's own.
9. The colour question, its answers and every plain, JSON and exit-code contract are as before.
10. Every new page text passes the layout checks at 80 and 44 columns.

### Decisions
1. Only stdin is taken, never `/dev/tty`: a program that runs envctl with other input may be reading that terminal itself.
2. The terminal keeps making signals from Ctrl-C and Ctrl-\, so that they reach every program of a pipeline as before. envctl reads Ctrl-Z as a
   key, gives the terminal back, and then suspends the whole job itself, because Go cannot suspend a program from a suspend signal it has caught.
3. The wait drops input as it comes, rather than once at its end, so that Ctrl-Z is seen and the user is told at once. In 0.8.0 a paste of over 1,000
   characters with line breaks holds Ctrl-C back until the time limit.
4. A forced kill (SIGKILL) cannot be caught. Tried on 2026-12-27: zsh and bash both show typing again at their next prompt.
   zsh keeps Ctrl-Z and Ctrl-Y off in that window until `stty susp '^Z' dsusp '^Y'` or a new window; bash does not.
5. The test `TestEntryDeliveredValueSurvivesExpiredReadDeadline` gives a real script 10 ms and fails about once in 20 runs, alone. It is made
   reliable here, because it guards the wait that this delta changes.

### Touched seams
- The entry window's wait, shared by `set`, `ask` and `peek`; the terminal helpers shared with the colour question and the menus; signals; the page's
  message; their tests.
- Guides: usage, troubleshooting and security, where they speak of the first window.
- Truth files: `docs/product.md` (current implementation), `docs/design.md` (the user's own terminal), `docs/deferrals.md`. No other delta is active.

### Deferrals
- One-time `.env` import, and a search for leftover copies — after this delta.
- Early keys in the entry window — the next change to how the window is launched; this delta leaves the launch as it is.
Ledger: settled — typing in the first window. Postponed — early keys in the entry window · shared scaffold of the two window flows (no third flow here).
None other due.

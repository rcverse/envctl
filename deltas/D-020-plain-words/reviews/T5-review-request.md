# Review request — D-020, tasks T3, T4 and T5

Read as a security auditor. One question: **does any plainer sentence promise more than envctl does, or drop a rule that kept a value from an agent?**

Commits: from `607b6c7` (before the work) to `cfb48fd` (after it). Compare with `git diff 607b6c7 cfb48fd -- PATH` and `git show 607b6c7:PATH`.

What to read:
1. `operator-skill/SKILL.md`: instructions that a coding agent follows. Each rule on values, approval and refusal has to be there still, with the same force. What the agent says to the user
   (the quoted blocks, the “quoted” questions, the standing instruction) was put into plain words.
2. `docs/security.md`: rewritten. Each limit of the old page has to be stated still, and each sentence has to be true of the code.
3. `README.md`: rewritten. Its section "What it can't do", its account of Shell and Command, and every promise in it.

Check claims against the code and not against the old text alone: `internal/cli/` (`delivery.go`, `mask.go`, `own_terminal.go`, `first_window.go`, `skill.go`), `internal/entry/scripts.go`,
`internal/store/`. Where a sentence can be tried, try it in a scratch copy with made-up keys. `scripts/play` prints a shell with a made-up home and a stand-in for the Keychain. Never touch the real
Keychain, `~/.config/envctl` or any real key.

The contract items: the skill keeps each of its rules on values, approval and refusal; every limit in `docs/security.md` and in the README's list before the work is still stated; the README and the
security guide say that an agent that may run any command can get any saved key, through envctl or through macOS's `security` tool, and that nothing asks first; Shell and Command have one
explanation, which says that `envctl run` alone gives Shell keys and that a Command key needs `--only`; each sentence is true in every case.

Write the answer to the question first. Then list each finding with its file and line, the sentence, what is wrong, how you know (the command and its output, or "judgement"), and the words you
would use. Then list anything else you saw, apart. Say what you did not check. Propose and do not edit the work. Leave this computer's paths out of what you quote. Write the report as you go.

# Review request — D-020, task T12: the README's new shape

Read as a security auditor. One question: **does any sentence of the reshaped README promise more than envctl does, or drop a limit or a consent that the README had?**

Compare `git show 44ce7ae:README.md` with `README.md` at the commit you are given. The owner asked for this order: installing first, with Homebrew and then by asking an agent; then how envctl works, with a
coding agent and in the user's own terminal; then the rest.

Look hardest at what is new or has moved:
- the section Install: `brew install rcverse/tap/envctl` and then `envctl skill`, with "It shows where the skill goes and asks before it adds anything"; and "Your agent installs envctl, checks it and offers to add
  the skill. It asks for your yes before each of the two". Check the first against `internal/cli/skill.go` and by running it in a real terminal session in a made-up home, and the second against `docs/for-agents.md`.
- the section How it works, both halves, beside the pictures `docs/images/command.gif` and `docs/images/entry.gif`;
- whether each limit, warning and link of the old README still stands, close enough to where a reader needs it.

`scripts/play` prints a shell with a made-up home and a stand-in for the Keychain. Never touch the real Keychain, `~/.config/envctl`, the real skill folders or a real key. Leave the acceptance suite out.

Answer the question first. Then each finding: line, sentence, the case in which it is wrong, how you know (the command and its output, or "judgement"), the words you would use, and must-fix or noted. Then what
you did not check. Leave this computer's paths out of what you quote. Propose, and do not edit the work.

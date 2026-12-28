# Review T5-2 — D-020, task T12: the README's new shape

Reviewed `README.md` at `bc6bd1f` against `44ce7ae:README.md`.

## The answer

**Nearly. One sentence promises too much, and one limit lost its place. No consent was lost.**

- **Promises more than envctl does:** line 33 says that your agent "asks for your yes before each of the two". envctl does not hold an agent to that. One must-fix (finding 1).
- **A limit that now stands on one route only:** "It works with agents that run commands on your Mac" is gone as a general statement. It survives inside "Or ask your agent", which a Homebrew reader skips (finding 2).
- **`envctl skill` keeps its promise.** It showed both places, waited, and added nothing until `y`.
- **Every other limit, warning and link still stands.** The sections on who gets a key and on what envctl can't do are word for word as before.

## Must-fix

### 1. Line 33 promises a consent that only the agent can keep

> Your agent installs envctl, checks it and offers to add the skill. It asks for your yes before each of the two.

- **Wrong when:** the agent may run any command and skips the question, or cannot open the guide and installs from memory. The pasted message asks it only to "show me what you'll change", not to wait for a yes.
- **How I know:** `docs/for-agents.md` does ask for both. Step 4: "Show the command, and run it only after they agree." Step 6: "Wait for agreement before you run `envctl skill --yes`". These are instructions, and `--yes` skips envctl's own question. README line 121 says that an agent can ignore the skill. That an agent may skip the guide is judgement; I did not run one.
- **Also:** "each of the two" follows three actions: installs, checks, offers.
- **Words I would use:** "The guide tells your agent to install envctl, check it and offer the skill, and to wait for your yes twice: before it installs envctl, and before it adds the skill."
- `internal/cli/documentation_test.go` pins "asks for your yes before each of the two", so the test changes with the sentence.

## Noted

### 2. Lines 23 and 41: which agents it works with

- **Sentence:** "a page of instructions that teaches your coding agent to use envctl". The old line 25 said: "It works with agents that run commands on your Mac, such as Claude Code and Codex."
- **Wrong when:** a Homebrew reader uses an agent in a browser or on a remote machine. The skill goes to two folders on the Mac, and that agent never reads them.
- **How I know:** comparison of the two files; the two places that `envctl skill` printed. No key is at risk, so I do not call it must-fix.
- **Words I would use,** at line 41: "This works with agents that run commands on your Mac, such as Claude Code and Codex. You say what you want done, and your agent works with the key's name:"

### 3. Line 85: the picture of `envctl set` is shortened, and nothing says so

- **Sentence, in `docs/images/entry.gif`:** "Shell: Every program and agent in a new terminal gets it, and so does every program started with envctl run alone."
- **Wrong when:** `~/.zshrc` has no loading line, as on every new installation.
- **How I know:** I ran `envctl set NEW_KEY`. The real screen goes on: "New terminals need envctl's loading line in ~/.zshrc. Once the key is saved, envctl doctor shows it." The picture leaves that out. Line 49 says "shortened" for the other picture only. Line 109 and the real screen both give the condition.
- **Words I would use,** under the picture: "*The key is made up. The text is envctl's own, shortened.*"

### 4. Line 87: "right there" does not say whose terminal

- **Sentence:** "`envctl set` asks for the key right there". The old one said "right in your terminal". The picture's title is "The same terminal", and here it follows the agent's half.
- **Wrong when:** a reader runs `set` in a terminal that the agent controls. The key then passes through the agent.
- **How I know:** `docs/security.md`: "Run `set` only in a terminal that is yours. envctl cannot tell your terminal from one that an agent controls." The old README did not give this limit either; the heading "In your terminal" carries it now. That a reader could mistake it is judgement.
- **Words I would use:** "`envctl set` asks for the key right in your terminal and shows a dot for each character. Run it in a terminal of your own, [not one that an agent controls](docs/security.md#how-a-typed-key-travels)."

### 5. Lines 19, 35, 81–87, 95 and 100: Homebrew's 0.8.0 is not yet what the page describes

- **Wrong when:** someone installs before the next release.
- **How I know:** I built the tag `v0.8.0` and ran it. `envctl set OTHER_KEY` said "A new window is open. Type the value there." `envctl scan ~/Dev` said "\"scan\" is not an envctl command." Both builds print `envctl 0.8.0`, so the reader cannot tell them apart. `envctl skill` does ask in 0.8.0 too, so line 23 holds there.
- **Not new:** the old README and the README on `main` have the same gap. This change makes it easier to meet, because the page opens on `brew install`.
- **What I would do:** no new words. Publish the release together with this README, or soon after.

### 6. Lines 25–33: the reader calls in an agent before any limit

- **The case:** line 129 says to read the security guide "before you let an agent run commands on your Mac". Line 25 has asked for just that, 104 lines earlier.
- **How I know:** judgement. The old README had the same order of these two, and the owner chose installing first. The link at line 12 helps.
- **Words I would use,** if any, after line 33: "[What it can't do](#what-it-cant-do) says what an agent can still reach."

## What I checked, and what it showed

In a made-up home from `scripts/play`, in a real terminal session (tmux):

| Check | Result |
|---|---|
| `envctl skill`, before an answer | Shows `~/.agents/skills/envctl` "will be added" and `~/.claude/skills/envctl` "will link to the one above", then "Install the skill? [y/N]". No file had changed |
| Enter alone | "Cancelled. Nothing was installed." No file had changed |
| `y` | One copy and one link added, in the two places shown |
| Run again | "Nothing to do. The skill is already installed." |
| A different skill already there | Refuses, installs nothing, and names `--dry-run` and `--force` |
| Two commands pasted together, with `true` in place of `brew install` | Stops at the question; nothing added |
| No terminal and no answer | "skill installation cancelled"; nothing added |
| `envctl set`, then `run --only` | Command chosen at first, one dot for each character, the count, Enter saves. The program had the key and the terminal did not |
| `envctl --no-tui ask`, with its window script | The caller read only `ASKED_KEY set`. The window matched `docs/images/command.gif`, shortened as line 49 says |
| A program that prints its key through a pipe | `[ASKED_KEY masked]` |

**What left the old README:**

- `envctl skill --dry-run` and `--yes`: the question in `envctl skill` does the work of both. No consent is lost.
- "`envctl doctor` checks your setup": the commit names it. Line 97 and `docs/install.md` still send the reader to doctor.
- "You don't need to learn the commands": not a limit.
- The general line about which agents it works with: finding 2. The commit does not name it.

Every link to a guide is still there. The two old section addresses, `#use-it-with-your-coding-agent` and `#use-it-yourself`, are used nowhere in `docs` (its archive left out), `site`, `operator-skill`, `SECURITY.md` or `internal`. `go test -run 'TestPublicDoc|TestPublicReadme|TestGuides' ./internal/cli` passes.

## What I did not check

- A real `brew install`, the published Homebrew file and its checksum, or anything on the network.
- A real agent that follows `docs/for-agents.md`.
- The window that `ask` opens on the desktop. I ran its script in a second terminal.
- "envctl itself never connects to the internet", Intel, notarisation and Linux: the words are as before, and I did not test them again.
- Every frame of the two pictures. I looked at eight of each.
- The acceptance suite, as asked. `TestPublic` as a whole failed in this clone: the lines I saw came from its safety test, which was reading the build cache that I was told to keep inside the clone. I did not run that test in a clean copy.
- How the page looks on GitHub.

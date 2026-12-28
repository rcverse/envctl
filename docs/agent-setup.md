# Set up your coding agent

Your agent can ask for keys by name, wait while you type them, and start your programs with them. It learns
how from envctl’s skill, a page of instructions that agents such as Claude Code and Codex can load.

[Install envctl](install.md) first. If you’d rather have your agent do all of this, paste this message:

> Read https://github.com/rcverse/envctl/blob/main/docs/for-agents.md and help me install envctl on this Mac. Show me what you’ll change before you install anything.

## Install the skill

The first command shows where the skill would go. The second prints it, if you want to read it. Neither changes anything.

```sh
envctl skill --dry-run
envctl skill --print
```

By default, envctl copies the skill to `~/.agents/skills/envctl` and links `~/.claude/skills/envctl` to that
copy. If those paths look right, run:

```sh
envctl skill --yes
```

If an open agent session does not find the skill, start a new session.

To install it for one tool, add `--agent agents` or `--agent claude` to both commands. If something else is
already there, envctl stops. Look at what it is before you use `--force` to replace it.

This copy always fits the envctl you have. After you update envctl, [update the skill too](install.md#then-review-the-bundled-skill).

### With npx skills

```sh
npx skills add rcverse/envctl --skill envctl
```

This takes the skill from GitHub, so it can be newer than the envctl you have. `npx skills update` updates it. Use one
of the two ways, not both.

## Give your agent a standing instruction

Add this to your global instructions, such as `~/.claude/CLAUDE.md` or your agent’s `AGENTS.md`. It reminds
the agent in every project, before it has loaded the skill.

```markdown
Use envctl for my API keys, tokens and passwords. Work with their names, and never
ask me to paste one into chat, a file or a command. Before you run `envctl ask NAME`,
tell me what the key is for, whether you'd choose Shell or Command and why, and what
to press. Let me choose in the window. Wait until envctl has saved the key, then run
the program I asked for with `envctl run --only NAME -- COMMAND`. Never look at or
print one.
```

If your agent notices a task about to put a key in a file or chat, the skill tells it to offer you this
wording, and to wait for your approval of the exact edit.

## Ask for what you need

Say what you want done. You do not need envctl’s commands. If your agent has slash commands for skills, you can start with `/envctl`.

> **You** Transcribe the voice memos in `~/Memos` with OpenAI.
>
> **Agent** The script needs OPENAI_API_KEY, and envctl doesn’t have it yet. I’ll open a new window for it, so the key stays out of this chat. Press Enter to keep Command, so that envctl gives it only to programs started with this key’s name. Then paste the key, press Enter, check the number of characters, and press Enter again. I’ll wait here, and start the script with the key once envctl has saved it.

The agent runs `envctl --no-tui ask OPENAI_API_KEY`. `--no-tui` gives the agent a plain text reply, and changes nothing in your window.
Once envctl has saved the key and checked it, the agent sees `OPENAI_API_KEY set`, or `OPENAI_API_KEY rotated` if you replaced one, and starts
the script. [Everyday use](usage.md#add-a-key) shows the window.

The next time a program needs that key, you type nothing. The agent asks whether it may use the saved key, unless you named the key yourself.

## What the skill tells your agent

| Your agent may | It leaves to you |
|---|---|
| List the names of your keys and who gets each one, and run `envctl doctor` | Typing a key, and looking at a part of one with `envctl peek` |
| Open the window for a key that a task needs | Choosing Shell or Command in the window |
| Change who gets a key, when you ask for that | Running `envctl export`, or adding the loading line to `~/.zshrc` |
| Remove a key, once you have said yes to that name | `envctl backup`, `envctl restore` and `envctl load`, in every form |
| Start a program you asked for, with the keys you named | Your backup files, identity files and passphrases |
| Suggest [`envctl migrate` and `envctl scan`](move-keys.md) for keys in your files | Running them, in your own terminal |

These are instructions, and envctl does not enforce them. envctl does not ask you each time a key is used, so an agent that may run commands can
name a key itself.

The skill also tells the agent to wait until envctl has saved the key before it goes on, and never to ask for a key in chat.

If a program prints a key, envctl puts `[NAME masked]` in its place in what your agent sees, unless the agent runs the command in a terminal of its
own, and the skill tells it not to. Your agent should tell you which program did it. If a key gets through all the same, the agent should stop, name the key and
suggest that you replace it. If you mentioned an old copy in a `.env` file or `~/.zshrc`, the agent should remind you that the copy is still there and
say how to move it.

## Use it with Claude Code’s sandbox

Claude Code can [limit what its commands may write and reach](https://code.claude.com/docs/en/sandboxing). `envctl list` and
`envctl run` work inside that limit, because they only read. The program you run is limited too, so allow the sites it
needs. Saving or changing a key writes to envctl’s own folder, which the sandbox refuses: do that in your own terminal.

Claude Code can also keep a key from its commands altogether. It shows them a stand-in, and puts the real key only into
requests to the sites you name. Start Claude Code with the key from your own terminal:

```sh
envctl run --only GH_TOKEN -- claude
```

Then list the key and its sites in `~/.claude/settings.json`:

```json
{
  "sandbox": {
    "enabled": true,
    "network": { "tlsTerminate": {}, "allowedDomains": ["api.github.com"] },
    "credentials": {
      "envVars": [{ "name": "GH_TOKEN", "mode": "mask", "injectHosts": ["api.github.com"] }]
    }
  }
}
```

Commands that read `GH_TOKEN` then find the stand-in. It suits a key that is used over HTTPS with known sites.
[Claude Code’s settings reference](https://code.claude.com/docs/en/settings-reference#sandbox-credentials-envvars) has the details and the limits.

**This does not take the key away from envctl.** Any command that may run envctl, in the sandbox or not, can still get a saved key with
`envctl run`, or with macOS’s own `security` tool. If the agent must not have your keys, deny it `envctl` and `security`, and any command that can start them.

## What the skill can’t do

**The skill is guidance, not a lock.** An agent that ignores it, or that may run any command on your Mac, can
go further. If you run an unrestricted agent, keep keys on Command, leave the automatic loading line out, and
limit what the agent may run. [What envctl protects, and what it doesn’t](security.md) explains why.

# Set up your coding agent

Your agent can ask for keys by name, wait while you type them, and run your programs with them. It learns
how from envctl’s skill, a short set of instructions that agents such as Claude Code can load. You can use
envctl without it.

[Install envctl](install.md) first. If you’d rather have your agent do all of this, paste this message:

> Read https://github.com/rcverse/envctl/blob/main/docs/for-agents.md and help me install envctl on this Mac. Show me what you’ll change before you install anything.

## Install the skill

See where it would go, and read it if you like. Neither command changes anything.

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

For one tool, add `--agent agents` or `--agent claude` to both the preview and the install. If a different
copy is already there, envctl stops. Review the difference before you use `--force` to replace it.

This copy always matches the envctl you have installed. After you update envctl, [review the skill too](install.md#update).

### With npx skills

```sh
npx skills add rcverse/envctl --skill envctl
```

This takes the skill from the repository, so it can be ahead of your installed envctl. Use `npx skills update`
to update it. Pick one of the two routes for each destination.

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

Name the key and the task. If your agent supports the skill as a slash command, you can start with that.

> **You** /envctl I need to add an OpenAI key. I’ll use it for the summariser and my other terminal tools.
>
> **Agent** I’d choose Shell for your three tools. With automatic loading set up, they’ll pick up the key when you start them in a fresh terminal. Other programs you launch there can get it too.
>
> I’ll open a separate terminal for OPENAI_API_KEY. Command is selected at first, so press the up arrow once for Shell, then Enter. Paste the key at Value and press Enter. Check the number of characters, then press Enter to save. Ctrl-C cancels. I’ll let you know when it’s saved.

The agent runs `envctl --no-tui ask OPENAI_API_KEY`. The flag gives the agent a plain text reply, and you
still get the menu in your window. Once envctl has checked the saved key, the agent sees `OPENAI_API_KEY set`,
or `OPENAI_API_KEY rotated` if you replaced one. [Everyday use](usage.md#add-a-key) shows the window.

## What the skill tells your agent

| Your agent may | It leaves to you |
|---|---|
| List key names and scopes, and run `doctor` and `manifest` | Typing a key, and checking one with `peek` |
| Ask for a new or replacement key with `ask` | Choosing the scope in the window |
| Change a scope when you ask | Running `envctl export`, or adding it to `~/.zshrc` |
| Remove a key once you’ve approved that name | `backup`, `restore` and `load`, in every form |
| Run a program you asked for, with the keys you named | Your backup files, identity files and passphrases |
| Suggest `envctl migrate` for keys in your zsh startup files, and `envctl scan` for keys in your projects | Running them, in your own terminal |

envctl does not ask you again each time a key is used. An agent that may run commands can name a key itself.

The skill also tells it to wait for envctl’s confirmation before it carries on, and never to ask for a key in chat.
If a program prints a key, envctl shows your agent `[NAME masked]` in its place, unless the agent runs the command in a terminal of its
own. The skill tells it not to. Your agent should tell you which
program did it. If a value gets through all the same, it should stop, name the key and suggest replacing it. If you
mentioned an old copy in a `.env` file or `~/.zshrc`, it should remind you that the copy is still there and say how to move it.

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
`envctl run`. Deny `envctl run` to the agent if it must not have that.

## What the skill can’t do

**The skill is guidance, not a lock.** An agent that ignores it, or that may run any command on your Mac, can
go further. If you run an unrestricted agent, keep keys on Command, leave the automatic loading line out, and
limit what the agent may run. [What envctl protects, and what it doesn’t](security.md) explains why.

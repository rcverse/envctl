# Scripts and settings

In your own terminal, envctl shows pages in colour and asks questions. In a pipe, in a script or for an agent, it prints short plain
text that a program can read. This page is for the second case, and for
the settings that change either one.

## Plain output

| Command | What it prints when it worked |
|---|---|
| `envctl ask NAME` | `NAME set`, or `NAME rotated` when it replaced a value |
| `envctl set NAME` | `NAME set`, for a new key and for a replaced one |
| `envctl list` | One name on each line, sorted |
| `envctl list --json` | `names` with every name, and `hidden` with the Command ones |
| `envctl scope NAME command` | `NAME command` |
| `envctl scope NAME shell` | `NAME shell` |
| `envctl remove NAME --yes` | `NAME removed` |
| `envctl peek NAME` | `NAME peeked`, after you press Enter in the window |

The exit code says whether it worked. [All exit codes](troubleshooting.md#exit-codes) are in the troubleshooting guide. In plain
messages a key is a "credential", and a backup is an "archive".

`envctl` on its own prints the first help page in a pipe or a script. `envctl help all` lists every command and setting, and a command's own help has its options.

## Options for every command

| Option | What it does |
|---|---|
| `--no-interaction` | envctl never asks a question. `envctl` on its own shows its page without the menu. `set`, `ask`, `peek`, `migrate` and `scan` need you, so they cannot run with it. Where a command needs a yes, such as `remove`, add `--yes` |
| `--no-tui` | envctl prints plain text |
| `--tui` | envctl prints pages with structure and colour, as in your terminal |

## Settings

These are environment variables.

| Setting | What it does |
|---|---|
| `NO_COLOR` | Takes only the colour away. Without it, envctl uses darker colours when your terminal says that its background is light |
| `ENVCTL_TUI=auto\|always\|never` | Says when envctl prints pages. The default is `auto` |
| `ENVCTL_DIR` | Another folder for envctl's own files. The default is `~/.config/envctl` |
| `ENVCTL_SERVICE` | Another name for envctl's keys in your Keychain, where it is called the service. The default is `envctl` |
| `ENVCTL_TERMINAL=auto\|ghostty\|terminal` | The program that opens the window for `ask` and `peek`. The default is Ghostty if you have it, or else Terminal |

For an experiment, set `ENVCTL_DIR` and `ENVCTL_SERVICE` to something other than what your real keys use.

## A list of names for a tool

```sh
envctl manifest
envctl manifest --output "$HOME/.config/envctl/manifest"
```

envctl prints one line for each key, Shell and Command, sorted by name: `NAME=<configured>`. With `--output`, it writes the lines
to that file in one step, in place of what was there. Names alone can tell others what you use, so treat the file as private.

## A program whose output has a key on purpose

When a program's output goes to a script, a pipe or a file, envctl puts `[NAME masked]` in the place of a key. If your script needs
the key itself from that output, add [`--raw-output`](usage.md#when-a-program-prints-a-key).

## Commands that older scripts use

| Command | The same as | What it prints |
|---|---|---|
| `envctl hide OPENAI_API_KEY` | `envctl scope OPENAI_API_KEY command` | `OPENAI_API_KEY hidden` |
| `envctl unhide OPENAI_API_KEY` | `envctl scope OPENAI_API_KEY shell` | `OPENAI_API_KEY unhidden` |

For a new key, `envctl set OPENAI_API_KEY --hide` and `envctl ask OPENAI_API_KEY --hide` choose Command.

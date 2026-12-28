# Your first key

At the end of this page, one key is saved in your Mac's Keychain, and one program runs with it. It takes about five
minutes. You need a key from any service, and a program that uses it. To practise first, use [a made-up key](usage.md#try-it-with-a-made-up-key).

If you would rather have your coding agent take you through this, see [Set up your coding agent](agent-setup.md).

## 1. Install envctl

With [Homebrew](https://brew.sh), run this in your terminal:

```sh
brew install rcverse/tap/envctl
envctl --version
```

The second command prints the version that you have. No Homebrew? [Install the file directly](install.md#install-without-homebrew).

## 2. Save the key

Copy the key from the service that issued it. Then run:

```sh
envctl set NAME
```

In place of `NAME`, type the environment variable that your program looks for. Its documentation says which one, for example
`OPENAI_API_KEY`. Type only the name here, and never the key itself. envctl asks for the key in three steps:

1. **Who gets it.** Command is chosen at first. Press Enter to keep it. envctl then gives the key only to a program that you
   start with the key's name.
2. **Paste or type it.** Paste the key at **Value** and press Enter. You see one dot for each character.
3. **Save this key?** envctl says how many characters it has, so that you can see whether the whole key arrived. Press Enter
   to save it, or R to start again.

![Command is chosen at first. Enter goes on to the key, which shows as dots. envctl says how many characters it has, and Enter saves it.](images/entry.gif)

`Saved`, with the key's name, means that the key is in your Mac's Keychain, the encrypted store that macOS has for passwords.

## 3. Start a program with it

Put the key's name after `--only`, and your usual command after the two dashes:

```sh
envctl run --only NAME -- COMMAND
```

For a script that transcribes voice memos with OpenAI, the line could be
`envctl run --only OPENAI_API_KEY -- python transcribe.py ~/Memos`.

The program finds the key in the environment variable with that name. envctl gave it to that program and not to
your terminal. The key stays saved. Next time, run the same line. You do not type the key again.

No program at hand? This one says that the key arrived, and does not show it. Put your key's name in place of `NAME` both times:

```sh
envctl run --only NAME -- sh -c 'test -n "$NAME" && echo "The key is here."'
```

If your program does not find the key, see [My program can't find the key](troubleshooting.md#my-program-cant-find-the-key).

## What to do next

- **Another of your programs needs the same key?** Start it the same way. The key is already saved.
- **Do you have keys in files?** [Move them](move-keys.md). Until the old line is gone, any program or agent that can read the
  file can read the key.
- **Do several of your tools need one key?** [Shell](usage.md#choose-shell-or-command) gives it to every new terminal, once
  you have added one line to `~/.zshrc`.
- **Make a backup** with `envctl backup`, and keep a copy somewhere other than this Mac. [The backup guide](recovery.md) has the steps.
- **Not sure what comes next?** Run `envctl` on its own. It says what needs your attention and offers the next step.

# Move keys out of your files

When you save a key in envctl, every other copy stays where it was. While a key is still in a `.env` file or in an `export`
line in `~/.zshrc`, any program or agent that can read the file can read the key.

| Where your keys are | What to run | Who removes the old line |
|---|---|---|
| `~/.zshrc` and your other zsh startup files | [`envctl migrate`](#keys-in-your-zsh-startup-files) | envctl, after you agree |
| The `.env` files of your projects | [`envctl scan ~/Projects`](#keys-in-your-projects-env-files) | You, in your own editor |

Run both yourself, in your own terminal. They show names, files and line numbers, and never a value. envctl refuses
to run them in a pipe or a script.

## Keys in your zsh startup files

Open a new terminal and run:

```sh
envctl migrate
```

envctl looks in `~/.zshenv`, `~/.zprofile`, `~/.zshrc` and `~/.zlogin`, and in personal files that those load, such as
`~/.secrets`. It reads the files and does not run them. It does not open a `.env` or `.envrc` file or look in your projects;
[`envctl scan`](#keys-in-your-projects-env-files) does that.

1. **Choose.** Press Space to tick a key or take the tick away, and S to change between
   [Shell and Command](usage.md#choose-shell-or-command). Keys start on Shell, so that they still load in every new terminal,
   where an agent can read them. If only one program needs a key, change it to Command. Press Enter when you are ready.
2. **Copy.** Answer `y`. envctl saves each key in your Keychain and checks the copy. Your files stay as they are.
3. **Remove.** Answer `y` again. envctl removes each old line, but only if your Keychain holds exactly that value. A note with the
   key's name takes the line's place. If a Shell key needs it, envctl also adds its
   [loading line](usage.md#load-shell-keys-in-every-new-terminal) to the end of `~/.zshrc`. That line loads all your Shell keys.
4. **Check.** Open a new terminal window and run `envctl migrate` again. It says whether the Shell keys you moved load there.
   Then try your programs.

You can stop at any step and run it again later. If envctl already holds a different value for a name, it keeps its own
unless you press U.

Some keys start without a tick, because they are in a file that scripts or editors read without reading `~/.zshrc`. Those
programs would lose the key. Tick one only if you know what uses it.

### Keys that envctl leaves where they are

envctl leaves a key in its file when it can't move it safely, and says why:

- A command or another variable works out the value.
- The line is inside a block, such as an `if`.
- Your files set the name to two different values.
- Your startup files use the key themselves.
- chezmoi manages the file. Remove the line from chezmoi's own copy yourself.

envctl can't follow every file that yours load, such as a folder loaded in a loop. Your terminal has already loaded them all,
so envctl compares each key with what the terminal has. If the terminal has a different value, or another variable holds the
key too, the line stays, and envctl says why.

### Put the lines back

```sh
envctl migrate --undo
```

You choose the keys. envctl writes them as plain text again, where their notes are, with the value that is in your Keychain now, and keeps its own copy. envctl's loading line stays in `~/.zshrc`.

<a id="keys-in-a-projects-env-file"></a>

## Keys in your projects' .env files

A project's own keys can stay in its `.env` file. That is their normal place. A key that is yours, and that you pasted into one project
after another, is better in envctl. To find those, name the folder with your projects:

```sh
envctl scan ~/Projects
```

envctl reads the files named `.env` or `.env.something` there, and changes none of them.

1. **Choose.** A key with the same value in two or more projects is probably your own, so it has a tick. Look at which projects
   those are. Press A to see the keys that only one project uses. New keys start on
   [Command](usage.md#choose-shell-or-command); press S to change that.
2. **Save.** Press Enter, look at which projects each key comes from, and answer `y`. envctl reads the files once more, saves each key
   once and checks the copy. Then it lists every file and line that still has the key.
3. **Test.** Start your program with `envctl run --only NAME -- COMMAND`: the key's name, and your usual command. Then put a `#` in front of the old line and start the program
   again. If it works, it uses the saved key. If not, take the `#` away. The program may read only its `.env` file, or expect
   another name: look for a setting that makes it read environment variables, or
   [give it the key under that name](usage.md#when-the-program-wants-another-name).
4. **Delete the old line** yourself, in your own editor. Do not ask an agent to do it, because the agent would read the key.

Run `envctl scan ~/Projects` again at any time. It lists the copies that are left of every key envctl holds. It leaves out a saved key with
fewer than 8 characters, because so short a text turns up in lines that have nothing to do with the key.

### What scan leaves out

- **Files:** samples such as `.env.example`, files over 1 MiB, links, hidden folders, folders such as `node_modules`, `~/Library` and other disks, unless you
  name one of them.
- **Values that are probably not your keys:** placeholders, references to another variable or a vault, public settings such as
  `NEXT_PUBLIC_` names, passwords for a database on your Mac or in a container, names that decide what a program loads, such as
  `BASH_ENV`, and values under 8 characters.
- **A line that programs read in different ways,** such as one with a `$` in its value. envctl names it, and you can save that key
  yourself with `envctl set NAME`.
- **A name under which envctl already holds another value.** envctl keeps its own.

It does not look in code, `.envrc`, other settings files or Git history.

## Afterwards

Was the key ever committed to Git, pasted into a chat or shared? Replace it at the service that issued it, then
[save the new one](usage.md#replace-a-key). Removing the line does not remove the key from those places, or from backups of the file.

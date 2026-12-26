# Review reply — the entry window since the last review (T7-2)

Reviewed: `git diff 634c9e6..623d033 -- internal`, in scratch copies of both commits, with made-up values. macOS 27.3, Go 1.27.5.
Line numbers are those of `623d033`.

## The answer

**No. The change does not let any of a key be shown, kept or sent elsewhere.** It takes one colour code out of the window's script and does nothing
else there. I generated the entry and peek scripts from both commits: they differ in the removed `meta=$'\033[90m'` line and one added comment.

With basic colours `meta` is an empty variable. That is safe in every place that uses it:

- It is always set, at `internal/entry/scripts.go:24`, so a variable called `meta` in the user's environment cannot supply it.
- Where it is passed on as an argument it is in quotes (`:103`, `:214`, `:367`, `:405`, and `kind_colour` at `:250`), so an empty value keeps its place
  and no text moves into another argument. `end_entry` and `end_peek` pass it on in quotes too (`:209`, `:401`).
- Elsewhere it is only text inside a printed string (`:79`, `:85`, `:90`, `:95`, `:247`, `:431`).
- None of these lines touches the typed value. `dumb` and `NO_COLOR` already ran with an empty `meta` before this change.

In `internal/render/render.go` an empty colour prints the text as it is (`:58`), and the page measures widths before it adds colour.

## Findings

None.

## What I ran

**Both versions side by side, on a pseudo-terminal: 216 runs, no difference that matters.** There were 18 cases, each with `TERM=xterm-ghostty`, `xterm`,
`xterm-256color`, `dumb`, with `NO_COLOR`, and with planted `meta`, `kind_colour` and `style` variables in the environment.

- Entry: a save from the menu, a typed save, a replacement, a value wider than the window, a cancel in the menu, while typing and at the question, a time
  limit while typing and at the question, an early paste with and without paste marks, starting again, a paste at the question, and a bad character
  inside a paste. Some of these ran at 44 columns.
- Peek: finish, cancel, time limit, and a key too short to show.

What each run showed:

- **Shown:** no five characters in a row of a key were on the screen. In peek, the fragment was there before the clear and not after it.
- **Kept:** the window's folder held the script and the status file, with no part of a key. After the entry window nothing was left in the terminal's input,
  and its settings were back as they were.
- **Sent:** the socket got the whole value once after a save, and nothing after a cancel, a limit or a bad character.
- **Old against new:** with `xterm-256color`, `dumb` and `NO_COLOR` the output was the same byte for byte. With basic colours it was the same once
  the grey code and the resets were taken out.

I then repeated the entry cases with `xterm-ghostty`, `dumb` and `NO_COLOR` (84 runs), and took out colour codes and spaces before the search, so that a key
printed one character at a time would be found. None was. The same check did catch a script that I had broken to print the typed characters.

**The repository's tests.** `go test -count=1 ./internal/render ./internal/cli -run 'Entry|Peek|Palette|Pasting'` passed. The three changed tests, run
against the old colours, failed on the basic-colour case, as the plan says they should.

## Not run

Real Ghostty and Terminal.app windows, and how the text looks in a theme. That the result there is the same is my judgement: the program that runs
in them is the one I drove. I did not run the full test suite, or read again the parts of the window that this change leaves alone.

## Other things I saw

Nothing to act on. With basic colours the window still sends a colour reset after some details that no longer have a colour, such as `/ ENTRY`. It has
no effect on the screen. The tests check the empty colour on the title line only; the other lines are covered by the `NO_COLOR` tests, which use the same
empty variable.

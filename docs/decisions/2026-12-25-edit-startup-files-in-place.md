# Move keys by editing startup files without running them

`migrate` reads zsh startup files as text, refuses any line it cannot read with certainty, and replaces a
removed line with a names-only note. It never runs the files, because they are the user's code, and it saves
no copy of the original, because that would be another plain-text leak. Undo therefore takes the value from
the Keychain and the place from the note.

## Consequences

Text alone cannot show everything zsh does: two reviews each found new ways, and the list has no end. The
terminals the user opens have the last word instead. The one `migrate` runs in must be newer than the files
and agree with them before a key moves, and a new one shows afterwards whether the keys load. What a program
does silently while a terminal starts stays invisible, and the guide says so.

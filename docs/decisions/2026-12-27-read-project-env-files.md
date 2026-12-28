# Read a project's `.env` files when asked, and never write them

envctl used to leave project files closed, because a project's environment belongs to the project. But people paste their own keys into project after
project, where every agent that works there can read them, and nobody remembers all the places. So `envctl scan FOLDER` opens the `.env` files in a folder that
the user names. A value that stands in two or more projects is taken for the user's own, because a name cannot tell: `API_KEY` often has a value for each
project. It changes no file. A program that reads only its `.env` stops working without the line, and envctl cannot see which programs do.

## Consequences

- The copies stay readable until the user deletes them, so the page lists every file and line, and says how to test without one.
- The files are other people's text. A value counts only where the common readers of `.env` files agree on it, no part of a longer value is shown as a name,
  and a project is named by the folder that holds the file, whatever its `.git` claims.
- Loading keys when a folder is entered stays out: it would show them to every program in that shell.
- There is no plain or JSON form, because it would give an agent a map of readable keys.

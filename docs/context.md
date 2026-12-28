# envctl — context

**Clean public snapshot**: an independent public repository containing the approved envctl product
files under one new root commit, with the private development history and its Git objects absent.
_Avoid_: history rewrite, sanitised clone.

**Shell**: a key that envctl gives to every program and agent in a new terminal, once `~/.zshrc` has the loading line, and to every
program started with `envctl run` alone.
_Avoid_: Shell scope and scope (except in a command to type), Shell environment, auto.

**Command**: a key that envctl gives only to a program started with `envctl run --only NAME`. `export`, `load` and `envctl run` alone leave it out.
_Avoid_: Command scope, hidden, private, "only that program gets it" (other software on the Mac can still get the key).

**Loading line**: `eval "$(envctl export)"` in `~/.zshrc`, which gives a new terminal the Shell keys.
_Avoid_: hook, automatic loading.

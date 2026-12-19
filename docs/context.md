# envctl — context

**Clean public snapshot**: an independent public repository containing the approved envctl product
files under one new root commit, with the private development history and its Git objects absent.
_Avoid_: history rewrite, sanitised clone.

**Shell scope**: A saved credential eligible for shell export and default command delivery.
Automatic loading depends on shell startup configuration.
_Avoid_: Shell environment, auto.

**Command scope**: A saved credential available to a program through explicit selection by name,
excluded from shell export, default command delivery and archive load output.
_Avoid_: On demand only, private.

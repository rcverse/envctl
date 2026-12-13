# Blocking ask completion

Agents need to request human secret entry without receiving the value or inferring success from the names index. `ask NAME` is one blocking command for new entry and rotation, sharing `set`'s verified storage transaction and returning only `NAME set` or `NAME rotated` after completion. Presence polling was rejected because it cannot prove a rotation finished and would split one human request across separate command and wait workflows.

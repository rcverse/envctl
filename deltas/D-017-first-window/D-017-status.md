# D-017 — log
D-017-first-window · opened 2026-12-27

- 2026-12-27 · brief approved · next: harness-build
- 2026-12-27 · review: delta — Codex, gpt-6.2-sol at high effort — no reply: its provider's filter stopped it as a possible security risk. Two leads from its notes
  are repaired in T7
- 2026-12-27 · review: delta, contract and a security auditor — a fresh Opus gate-reviewer, because Codex could not finish — contract: 2 must-fix, 3 noted; critic: 1
  must-fix, 3 noted. Repaired in T8, except the two that wait below: after Ctrl-C the shell ran what had waited, Ctrl-Z was lost while the window opened, two
  ends could hang, a paste that starts as the wait ends could leave its end, and typing showed after a stop from another program
- 2026-12-27 · settled: Ctrl-C, Ctrl-\ and Ctrl-Z in the first window also drop the commands that waited there — the terminal did that before this work, and a user who
  stops a pasted list of commands wants all of it to stop
- 2026-12-27 · waits: after a forced stop (`kill -9`) in zsh, Ctrl-Z stays off in that window — nothing can catch a forced stop, and the way round it makes every ordinary
  Ctrl-Z more complicated; troubleshooting gives the repair
- 2026-12-27 · waits: typing still shows for about 0.03 seconds before the hiding starts and 0.1 seconds while the key is saved — hiding it there too would hold back a
  request to stop while the Keychain waits to be unlocked
- 2026-12-27 · ruled: the two finds that waited, Ctrl-Z after a forced stop and the short moments in which typing shows — "ok, close d017 first", after a
  recommendation to let both wait → docs/deferrals.md §Screens
- 2026-12-27 · acceptance: approved at f4a8786 — the owner had the try-out window; they reported nothing on its three steps
- 2026-12-27 · close: delta — ready to merge

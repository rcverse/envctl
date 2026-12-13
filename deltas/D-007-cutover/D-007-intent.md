# D-007 — intent
D-007-cutover · depth: normal · 2026-12-13 · source: the ask

## What
Make the Go envctl the owner's daily secrets tool in place of the installed zsh envctl, using the
owner's real credentials, and retire the zsh repository under the name `envctl-zsh` so the name
`envctl` passes to the Go version.

## Why
Product-level success is the owner choosing envctl over the zsh tool. The Go build is verified on
synthetic state only; daily use with real credentials is the test that matters, and it should
happen before anyone else sees the product. Retiring the zsh repository also frees the public name
for the later public release.

## What changes for the user
Before: every new shell exports credentials through the zsh tool, and agents operate the zsh tool.
After: the same credentials arrive in every new shell through the Go binary, with hide, `run --only`,
peek, doctor and backup available; the zsh tool stays on disk as a tested way back until the owner
accepts the switch, then its repository is renamed and archived.

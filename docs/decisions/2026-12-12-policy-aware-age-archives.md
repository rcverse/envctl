# Policy-aware age archives

Go backups use a strict, sorted `envctl-backup v2` line envelope inside age ciphertext, with a UTC
creation timestamp and one name, delivery policy and base64 value per credential. Restore also reads
zsh v1 archives as export-visible, while new backups always write v2 so recovery preserves delivery
policy without abandoning existing archives.

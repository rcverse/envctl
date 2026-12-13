# Security policy

## Report privately

Use the repository host's **private security advisory** mechanism for this repository. Describe the
affected version, the boundary involved, a synthetic reproduction and the impact. Do not open a
public issue for a suspected vulnerability.

Do not include credentials, credential values or fragments, real credential names, private identity
files, archive contents, passphrases or private-machine details in a report. Use synthetic names,
values, recipients, identities and paths. A report must not depend on sending envctl's maintainers a
secret.

Private advisory enablement and a public repository host remain publication decisions. If private
advisories are not enabled for this repository, do not disclose the issue publicly or send secrets to
an unverified contact; wait for the owner to enable a private reporting route.

## Scope

Please report cases where envctl exposes a value outside its documented boundaries, replaces or
loses user files without the required approval, falsely reports storage or recovery success, or
loads hidden archive records into export output. Include install-race, symlink, rollback and cleanup
behaviour in that boundary.

The [security and threat-model guide](docs/security.md) defines the supported boundaries and their
limits. An agent with unrestricted local execution in an exported shell is outside the isolation
claim; envctl does not sandbox child commands or erase terminal captures.

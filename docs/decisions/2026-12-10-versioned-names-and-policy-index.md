# Versioned names-and-policy index

The [names-only index](2026-11-07-names-only-index.md) is the enumeration source for the Keychain.
The `names` file uses an `envctl-index v1` header followed by sorted `NAME export` or `NAME hidden`
records, so policy and enumeration can be replaced atomically in one names-only file. Reads accept
legacy names as export-visible and the first successful credential or policy write persists that
interpretation in v1.

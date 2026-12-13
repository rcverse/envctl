# Real Linux headless-load rehearsal

This is a release-candidate gate. The prepared Linux arm64 candidate passed it on 2026-12-12; owner
acceptance and publication remain separate. Use a real Linux machine, a local candidate binary and the
synthetic fixtures from this repository. Do not use real credentials, live envctl state or an installed
operator skill.

## Prepare

From the accepted source checkout, build local unpublished candidates:

```sh
scripts/release-candidate .harness/staging/linux-rehearsal-candidate
```

Copy the candidate directory and this source checkout's rehearsal files to the Linux machine through
your chosen private local route. Select `envctl_0.4.0_linux_amd64` on x86-64 or
`envctl_0.4.0_linux_arm64` on ARM64. No external `age` executable is needed.

## Run

From the source checkout on Linux:

```sh
scripts/linux-headless-rehearsal .harness/staging/linux-rehearsal-candidate/envctl_0.4.0_linux_arm64
```

Use the amd64 binary instead when that matches the machine. The script generates a disposable age
identity, a wrong identity, a mode-0600 archive with one visible and one hidden synthetic record,
and corrupt input. Preparation uses the checked-in Go module; the packaged binary performs every
load without Keychain access or an external age process.

You should see exactly:

```text
Linux headless-load rehearsal passed
```

The script proves:

- exact export-visible output for `SYNTHETIC_TOKEN`;
- no `HIDDEN_TOKEN` output;
- exit 1 with empty stdout for a wrong identity and corrupt input;
- no envctl state or write-back in the disposable home; and
- execution on real Linux, not a cross-build or macOS imitation.

If the script cannot prove a condition, it exits non-zero without a passed receipt. Preserve that
result as an unmet gate. To reuse already prepared fixtures, pass their directory as the second
argument; the script treats it as read-only.

## Record the result

Report the machine architecture, candidate checksum and passed/failed outcome to the release review.
Do not include identity material, archive contents or exported values. A successful result satisfies
only the Linux runtime gate; the owner still decides release acceptance, publication and cutover.
See [the release runbook](release.md) and [cutover runbook](cutover.md).

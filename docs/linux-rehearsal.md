# Real Linux headless-load rehearsal

This is a release gate: every release's `linux_amd64` and `linux_arm64` binaries pass it before
publication. [The release workflow](release.md) runs it on GitHub's hosted Linux machines,
`ubuntu-24.04` for `amd64` and `ubuntu-24.04-arm` for `arm64`, against the exact files it built.

To run it by hand, use real Linux: a physical machine or a local Linux virtual machine, which runs a
real Linux kernel and so qualifies; an `amd64` virtual machine may run under emulation on an ARM
host. Use the exact candidate binary to be published and the synthetic fixtures from this
repository. Do not use real credentials, live envctl state or an installed operator skill.

## Prepare

From the release commit's source checkout, build the candidates:

```sh
scripts/release-candidate .harness/staging/candidate-a
```

Copy the candidate directory and this source checkout's rehearsal files to the Linux machine through
your chosen private local route. Select `envctl_X.Y.Z_linux_amd64` on x86-64 or
`envctl_X.Y.Z_linux_arm64` on ARM64, where `X.Y.Z` is the version being released. No external `age`
executable is needed.

The rehearsal script generates its synthetic fixtures with Go. On a Linux machine without Go,
generate them on the Mac instead and copy the directory across with the candidate:

```sh
go run ./internal/rehearsal -output FIXTURE_DIR
```

## Run

From the source checkout on Linux:

```sh
scripts/linux-headless-rehearsal .harness/staging/candidate-a/envctl_X.Y.Z_linux_arm64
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

Report the machine architecture, candidate checksum and passed/failed outcome to the release review;
the release notes list each rehearsed checksum.
Do not include identity material, archive contents or exported values. A successful result satisfies
only the Linux runtime gate; the owner still decides release acceptance, publication and cutover.
See [the release runbook](release.md) and [cutover runbook](cutover.md).

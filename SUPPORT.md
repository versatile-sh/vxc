# Support

## Getting help

- Questions and bugs: open an issue with the matching template.
- Security problems: follow [SECURITY.md](SECURITY.md), never a public issue.

## Supported versions

vxc is before 1.0. Only the latest release is supported: it receives bug fixes and security fixes, and a release
reaches its end of support on the day the next release is published. Fixes land on `main` and ship in the next
release; there are no backport branches.

| Version | Status |
| --- | --- |
| Latest release | Supported |
| Any earlier release | End of support |

When 1.0 is released, this page will state how long each major version is supported.

## Platforms and toolchain

- Release archives: Linux and macOS, amd64 and arm64. Elsewhere, `go install` builds from source.
- Building from source needs the Go version of the `go` line in each `go.mod` or later. The `toolchain` line names the
  patch release the project is built and tested with. Releases are built with the newest Go patch release, which
  carries the latest Go security fixes.

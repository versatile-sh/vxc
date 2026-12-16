# Security policy

## Reporting a vulnerability

Report a vulnerability privately through GitHub: open the repository's **Security** tab and choose **Report a
vulnerability** (private vulnerability reporting). Do not open a public issue, discussion or pull request for it. If
the form is unavailable, open a public issue that asks a maintainer to contact you, with no detail of the problem.

Include the affected version or commit, the tool (`vxc`, `vxlint`, `vxfmt`, `vxtest`), the steps to reproduce and the
impact you observed.

## What happens next

| Step | Target |
| --- | --- |
| Acknowledgement of the report | 3 business days |
| Triage: confirmed or not, severity (CVSS) and affected versions | 7 days |
| Fix released for a critical or high severity issue | 30 days |
| Fix released for a medium or low severity issue | 90 days |

The fix is prepared in a private fork of the advisory. The reporter is kept informed, can review the fix and is credited
in the advisory unless they ask not to be. Disclosure is coordinated: the advisory is published when the fixed
release is out, and no later than 90 days after the report unless the reporter and the maintainers agree otherwise.

## Advisories and CVE identifiers

Every confirmed vulnerability gets a GitHub security advisory on this repository, and a CVE identifier requested from
GitHub, which is a CVE Numbering Authority. The advisory names the affected and fixed versions. A vulnerability in an
importable package is also reported to the Go vulnerability database (https://go.dev/s/vulndb-report-new), so that
`govulncheck` reports it to users.

## Supported versions

Only the latest release receives security fixes. See [SUPPORT.md](SUPPORT.md).

## Verifying a release

Each release after v0.5.1 carries `SHA256SUMS`, an SPDX 2.3 SBOM (`vxc_<version>_sbom.spdx.json`), a CycloneDX 1.6
SBOM (`vxc_<version>_sbom.cdx.json`) and GitHub artifact attestations made on a GitHub-hosted runner. The provenance
bundle is also a release asset (`vxc_<version>_provenance.sigstore.json`), so it can be checked without GitHub's
attestation API. Each archive carries `LICENSE`, `NOTICE` and `THIRD_PARTY_LICENSES`.

```sh
sha256sum -c --ignore-missing SHA256SUMS
gh attestation verify vxc_<version>_linux_amd64.tar.gz -R versatile-sh/vxc
gh attestation verify vxc_<version>_linux_amd64.tar.gz -R versatile-sh/vxc --predicate-type https://spdx.dev/Document/v2.3
gh attestation verify vxc_<version>_linux_amd64.tar.gz -R versatile-sh/vxc --bundle vxc_<version>_provenance.sigstore.json \
  --signer-workflow versatile-sh/vxc/.github/workflows/release.yml --deny-self-hosted-runners
```

## Scope

vxc reads the source files of the module it checks, runs the `go` command, and `vxtest` builds and runs the module's
test binaries; `vxbench` runs the commands of a benchmark suite. Treat a module, a test and a suite file like a script:
run only code you trust. What each tool reads, writes, executes and sends over the network is listed in
[docs/threat-model.md](docs/threat-model.md).

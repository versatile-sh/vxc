# Trust

This page is for teams that review vxc before they approve it. Each statement links to the file, check or workflow that
proves it, so you can verify it instead of taking our word. The same facts are in machine-readable form in
[security-insights.yml](../security-insights.yml) (OpenSSF Security Insights 2.2.0).

## Releases you can verify

- **Where releases are built.** Release archives are built by [release.yml](../.github/workflows/release.yml) on a
  GitHub-hosted runner, from a pushed tag. The workflow never creates a tag or publishes a release; a maintainer
  publishes the draft after the assets verify ([GOVERNANCE.md](../GOVERNANCE.md#releases)).
- **What each release carries:**
  - `SHA256SUMS`;
  - an SPDX 2.3 and a CycloneDX 1.6 SBOM built from the binaries themselves ([tools/release/sbom](../tools/release/sbom/main.go));
  - SLSA build provenance and SBOM attestations;
  - the provenance bundle as a release asset.

  Each archive also carries `LICENSE`, `NOTICE` and `THIRD_PARTY_LICENSES`.
- **How to verify:** the commands are in [SECURITY.md](../SECURITY.md#verifying-a-release). The strictest form pins the
  signing workflow:

  ```sh
  gh attestation verify vxc_<version>_linux_amd64.tar.gz -R versatile-sh/vxc \
    --signer-workflow versatile-sh/vxc/.github/workflows/release.yml --deny-self-hosted-runners
  ```

- **First release.** These assets start with the first release after v0.5.1. v0.5.1 and earlier were built on a
  maintainer's machine and have only `SHA256SUMS`.
- **Repository posture:** [OpenSSF Scorecard](https://scorecard.dev/viewer/?uri=github.com/versatile-sh/vxc), from
  [scorecard.yml](../.github/workflows/scorecard.yml).

## What the tools do with your code and your network

- **No telemetry.** No tool contacts a Versatile service or any host you did not name.
- **The guard behind that statement.** [tools/no-network.sh](../tools/no-network.sh) runs in the check every change
  passes. It lists every package linked into the released binaries that imports a network package (`net`, `net/http`,
  `crypto/tls` and others), and fails when one is not in [tools/network-allow.txt](../tools/network-allow.txt) with its
  reason.
- **The opt-in connections.** The allow-list names the only code that can connect:
  - the remote cache client;
  - `vxlint cache-server`;
  - the vxtest OTLP exporter;
  - the local daemon's Unix socket.

  The other entries use network types or constants only. The programs the tools start, `go` and, when a golangci-lint
  configuration asks for it, `golangci-lint`, use the network under their own settings (`GOPROXY`, `GOTOOLCHAIN`).
- **What each tool reads, writes, runs and sends.** [docs/threat-model.md](threat-model.md) lists it and names the code.
  - vxtest exports OTLP traces when the standard `OTEL_EXPORTER_OTLP_*` variables are set, not only with `-otlp`.
  - `OTEL_SDK_DISABLED=true` turns the export off.
- **What vxtest runs.** vxtest builds and runs your tests, like `go test`. Run it only on code you trust.

## Vulnerabilities

- **Reporting:** privately, through GitHub. [SECURITY.md](../SECURITY.md) gives the response targets and the CVE route.
- **Checks:**
  - [govulncheck](../.github/workflows/govulncheck.yml) runs on every module that ships, weekly and on demand;
  - the release workflow runs `govulncheck -mode=binary` on the binaries;
  - [CodeQL](../.github/workflows/codeql.yml) analyses the Go code weekly and on demand.
  - GitHub secret scanning with push protection, Dependabot alerts and Dependabot security updates are on.
- **Supported versions:** the latest release ([SUPPORT.md](../SUPPORT.md)). Releases are built with the newest Go patch
  release.

## Dependencies

- **Licences.** The binaries link only permissively licensed code: MIT, BSD-2-Clause, BSD-3-Clause, Apache-2.0, ISC,
  Unlicense or 0BSD.
  - [tools/licence-gate.ts](../tools/licence-gate.ts) enforces it on every change, for Linux, macOS and Windows builds.
  - The gate also checks that every module's NOTICE file is reproduced in [NOTICE](../NOTICE).
- **Copied upstream code.** It keeps its licence file and is described in NOTICE.
  - [tools/vendored-code.json](../tools/vendored-code.json) lists each copied folder with its upstream module and version.
  - It shows `null` where NOTICE does not state them.
  - The licence gate fails when that list and the folders differ.
  - It also fails on a Go file with a Go Authors copyright header when no licence file in its folder or a parent
    covers it.
- **Updates.** [Dependabot](../.github/dependabot.yml) proposes updates weekly for every Go module and for GitHub
  Actions. Minor and patch updates are grouped, and an update waits seven days after it is published.
- **Actions pinning.** Every GitHub Action is pinned to a full commit SHA, and the repository refuses a workflow that is
  not.

## Performance claims

- **How every number is measured.** The procedure is in [docs/benchmarks/methodology.md](benchmarks/methodology.md).
  Two tools are compared only after they are shown to do the same work, with many alternating runs and medians with
  confidence intervals.
- **Where each number comes from.** [docs/benchmarks/results.md](benchmarks/results.md) says where, when and with which
  versions and corpora its numbers were measured, on a developer machine or a GitHub-hosted runner, and it labels
  preliminary runs.
- **Raw data:**
  - [history.jsonl](benchmarks/history.jsonl);
  - [tables.json](benchmarks/tables.json);
  - [scenarios.json](benchmarks/scenarios.json).
- **Re-running a comparison yourself.** The [measure](../.github/workflows/measure.yml) workflow times the first run of
  two vxc refs against each other on GitHub-hosted runners. In a fork, run it with
  `gh workflow run measure.yml -f old=<ref> -f new=<ref> -f tool=vxlint`. It compares vxc with vxc. The comparisons
  with other tools follow the commands in methodology.md.

## Licence and contributions

- **Licence.** vxc is MIT licensed ([LICENSE](../LICENSE)). What the licence grants and excludes, including warranty
  and patents, is for your counsel to read in its text; this page gives no legal advice.
- **Contributions** are accepted under the same licence (inbound = outbound). There is no CLA. A Developer
  Certificate of Origin sign-off is proposed in [GOVERNANCE.md](../GOVERNANCE.md#contribution-terms-draft) and is not
  required yet.
- **The names.** A trademark policy for the names vxc, vxlint, vxfmt and vxtest is in [TRADEMARKS.md](../TRADEMARKS.md).
  It is a draft, pending review by a lawyer.

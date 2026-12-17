# Threat model and data handling

What `vxc`, `vxlint`, `vxfmt` and `vxtest` read, write, execute and send, so a security review can place them. Each
statement names the code that implements it. It describes the released binaries; a build with the `vxcdebug` tag adds
the debug server described at the end.

## Trust assumptions

- **The module under check is trusted code.** `vxtest` compiles and runs its tests, and `vxlint` and `vxtest` run the
  `go` command in it, which honours its `go.mod`, `go.work`, `GOFLAGS`, toolchain lines and build tags and may download
  modules and toolchains through `GOPROXY`. Run the tools on untrusted code only inside a sandbox, as you would
  `go test`.
- **Configuration files are trusted.** `vxc.yml`, `.vxlint.yml`, `.golangci.yml` and `vxtest` configuration can enable
  linters, change cache folders and name a remote cache.
- **Anyone who can write a shared cache is trusted like a committer.** See "Remote caches".

## What runs

| Tool | Runs | Where |
| --- | --- | --- |
| `vxlint` | `go list`, `go env` for package loading | `lint/app/typed.go` |
| `vxlint` | `golangci-lint` from `PATH`, only for linters a golangci-lint config enables and vxlint does not implement; `-delegate=false` turns it off | `lint/app/delegate.go` |
| `vxlint` | a background type-checking daemon of the same binary, on a Unix socket | `lint/app/engine.go` |
| `vxlint` | `git`, to find the changed lines for `-new-from-rev` and `-new-from-patch` | `lint/app/newcode.go`, `kit/diff/diff.go` |
| `vxtest` | `go` to build test binaries, then the test binaries themselves, and `go vet`; `git` to find changed files | `test/app/`, `test/gitdiff/` |
| `vxtest` | on Linux, test binaries whose package starts other programs under `ptrace`, to see which files those programs read; `VXTEST_SPAWNTRACE=off` turns it off | `test/spawntrace/` |
| `vxtest` | with `-build scheduled` on linux/amd64 and outside CI, in the background: the `go` command, to build a copy of the user's own Go linker that saves its state, and that linker, for at most 5 minutes after a run; `VXTEST_PATCH_LINK=off` turns it off | `test/app/patchlink.go`, `test/linktool/`, `test/relink/` |
| `vxfmt` | nothing from its own code (`fmt/`); it links `kit/diff` and `golang.org/x/tools` packages that can start `git` or `go` | `fmt/app/` |

## Files written

| Tool | Path | Contents |
| --- | --- | --- |
| `vxlint` | `vxc/lint`, `vxc/typed`, `vxc/typed-deps` under the user cache directory (`$XDG_CACHE_HOME` or `~/.cache` on Linux, `~/Library/Caches` on macOS, `%LocalAppData%` on Windows), or `-cache-dir` | findings and type information keyed by file content; folders `0750`, entries `0600` (`kit/cache/files.go`) |
| `vxlint` | `vxc/daemon/<hash>.sock` and `.log` under the user cache directory, or `vxc-<uid>/` under the temporary directory when the path is too long | daemon socket and log; folder `0700`, log `0600` |
| `vxlint -fix`, `vxfmt -w` | the source files named | the rewritten files |
| `vxfmt` | `$VXFMT_CACHE`, else the user cache directory | a stat and content cache |
| `vxtest` | `vxc/test` under the user cache directory, `$VXTEST_CACHE` or `-cache` | test results and build outputs keyed by content |
| `vxtest` | `vxc/linkers` under the user cache directory | the copies of the Go linker, at most 4 |
| `vxtest` | the files `-junit`, `-report` and `-trace` name | reports |

`-no-cache` (vxlint, vxfmt) runs without reading or writing a cache.

## Network access

There is no telemetry: no tool contacts a Versatile service or any host the user did not name. Network traffic
happens only in the cases below. `tools/no-network.sh` checks on every change that only the packages listed in
`tools/network-allow.txt`, each with its reason, import a network package.

The cases:

- **The `go` command** the tools run, under its own settings (`GOPROXY`, `GOSUMDB`, `GOTOOLCHAIN`).
- **Remote cache, opt-in.** `vxlint -remote-cache URL` and `vxtest -remote URL` (or `VXTEST_REMOTE`) read and write
  `http(s)://` or `s3://` stores (`kit/cache/open.go`). HTTP stores send `VXC_CACHE_TOKEN` as a bearer token when it is
  set, and vxlint warns when it would go in clear text to a non-loopback host. S3 stores sign with
  `AWS_ACCESS_KEY_ID`, `AWS_SECRET_ACCESS_KEY` and `AWS_SESSION_TOKEN`.
- **Cache server, opt-in.** `vxlint cache-server` listens on `127.0.0.1:7878` by default and refuses a non-loopback
  address without `VXC_CACHE_TOKEN` unless `-insecure` is passed (`lint/app/remote.go`).
- **OTLP export from vxtest.** `vxtest` sends OTLP/HTTP JSON traces and metrics of a run when `-otlp URL` is passed
  **or** when one of the standard `OTEL_EXPORTER_OTLP_ENDPOINT`, `OTEL_EXPORTER_OTLP_TRACES_ENDPOINT` or
  `OTEL_EXPORTER_OTLP_METRICS_ENDPOINT` variables is set, with `OTEL_EXPORTER_OTLP_HEADERS` as headers
  (`test/telemetry/config.go`). An environment that sets these variables for other tools therefore also receives
  vxtest runs: package and test names, outcomes, timings, the revision and CI metadata. `OTEL_SDK_DISABLED=true` turns
  the export off.

## Remote caches

Remote entries carry a SHA-256 checksum of their key and body (`kit/cache/remote.go`). It detects corruption, not
tampering: a client that can write the store can write any entry with a valid checksum. A planted `vxlint` entry can
hide or invent findings; a planted `vxtest` entry can report a test as passed, and because `vxtest` shares Go build
outputs through the same store (`GOCACHEPROG`), it can place compiled code into the binaries it builds and runs.

- Give write access only to trusted CI jobs; give developer machines and pull requests from forks read access
  (`-remote-cache-readonly`, `VXC_CACHE_READONLY=1`).
- Use `https://` or a loopback address, never send the token in clear text.
- Scope tokens and S3 credentials to the cache prefix, and prefer short-lived credentials (OIDC).

## Secrets and metadata

The tools read `VXC_CACHE_TOKEN`, the AWS variables above and `OTEL_EXPORTER_OTLP_HEADERS` from the environment to
authenticate to the store or endpoint they configure. The CI metadata that `vxtest` puts in its reports and OTLP export
is limited to the provider, repository, run id, job, ref and revision (`test/telemetry/ci.go`).

## Debug builds

A binary built with `-tags vxcdebug` can serve `net/http/pprof` and a status page on a TCP address
(`kit/debug/live_on.go`). Released binaries are built without that tag.

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/assets/banner-hero-dark.svg">
    <img src="docs/assets/banner-hero-light.svg" alt="vxc: High-performance Go tools: lint, format and test in milliseconds. vxlint lints today; vxfmt and vxtest are planned." width="100%">
  </picture>
</p>

<p align="center">
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-MIT-informational" alt="License: MIT"></a>
  <img src="https://img.shields.io/badge/go-1.27-informational" alt="Go 1.27">
  <a href="https://vxc.versatile.sh"><img src="https://img.shields.io/badge/docs-vxc.versatile.sh-c6f432" alt="Docs: vxc.versatile.sh"></a>
  <a href="https://discord.gg/h92jrzRK2H"><img src="https://img.shields.io/badge/discord-join-5865F2" alt="Discord"></a>
  <a href="https://github.com/versatile-sh"><img src="https://img.shields.io/badge/github-versatile--sh-informational" alt="GitHub: versatile-sh"></a>
</p>

<p align="center">
  <b><a href="#quick-start">Quick start</a></b> &nbsp;·&nbsp;
  <b><a href="#results">Results</a></b> &nbsp;·&nbsp;
  <a href="#how-it-works">How it works</a> &nbsp;·&nbsp;
  <a href="https://vxc.versatile.sh">Website</a> &nbsp;·&nbsp;
  <a href="docs/README.md">Docs</a>
</p>

vxc is a suite of high-performance Go tools, in the spirit of oxc: the repository is the suite and each tool is its own binary. Today it ships `vxlint`, a linter that runs a syntax rule on each file as soon as it is parsed, with no package loading and no type checking. It is for teams whose linter is slow enough to be skipped before a commit.

The documentation, in English and Portuguese, is at [vxc.versatile.sh](https://vxc.versatile.sh).

<sub>vxc stands for versatile experience compiler. Built by [versatile.sh](https://versatile.sh).</sub>

<a id="what-it-is"></a>

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/assets/section-what-it-is-dark.svg">
  <img src="docs/assets/section-what-it-is-light.svg" alt="What it is" width="100%">
</picture>

vxc is a suite of Go tools, each its own binary:

| Tool | Does | Status |
|---|---|---|
| `vxlint` | Linter | Available |
| `vxbench` | Benchmark and probes for developers of the suite | Developer tool |
| `vxfmt` | Formatter: gofmt, gofumpt, goimports and gci in one pass, byte-identical to each ([docs/vxfmt.md](docs/vxfmt.md)) | Available |
| `vxtest` | Runs only the tests your change affects | In research, not built |

`vxlint` runs syntax rules per file without loading packages; a typed tier is planned. What ships today:

| Command | Does |
|---|---|
| `vxlint` | Runs the syntax rules over a module, in parallel, and prints findings sorted by position |
| `vxfmt` | Formats Go files with gofmt (`-s`, `-r`), gofumpt, goimports and gci in one pass, with a cache; `-l`, `-w`, `-d`, `-check`, standard input; `vxfmt migrate` reads golangci-lint formatter settings |
| `vxbench probe` | Measures the parts of a typed lint run: package listing (with `go list` or with `kit/load`, vxc's own loader), type checking, parsing, and in-memory rechecks |
| `vxbench run` | Runs a benchmark suite file and reports wall time, CPU time and peak memory of every command |
| `vxbench compare` | Interleaves two commands and reports medians, the B/A ratio with a bootstrap interval and a Mann-Whitney p-value |
| `vxbench mutate` | Injects known violations into a copy of a module and reports each tool's recall with a Wilson interval and McNemar's test |

It ships the five syntax rules of [go-lint](https://github.com/versatile-sh/go-lint): `doc-comment` (a doc comment of at most two lines on exported symbols, no other comment), `adr-ref`, `clock-seam`, `env-root` and `layout`. Each is checked against `vlint -<rule>` by the parity test. Three more are the syntax-only linters of the shared golangci config, checked against `golangci-lint` by the same test: `no-init` (gochecknoinits), `forbid-call` (forbidigo) and `deny-import` (depguard). It does not replace golangci-lint: typed rules, a fixer and editor integration are not in this release.

| For | You get | Start with |
|---|---|---|
| **A team running go-lint** | The doc-comment check in milliseconds, before every commit | [Quick start](#quick-start) |
| **Someone measuring linters** | A reproducible suite runner and the probes | [Usage](#usage) |

<a id="how-it-works"></a>

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/assets/section-how-it-works-dark.svg">
  <img src="docs/assets/section-how-it-works-light.svg" alt="How it works" width="100%">
</picture>

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/assets/diagram-flow-dark.svg">
  <img src="docs/assets/diagram-flow-light.svg" alt="How a lint run flows. The walker lists the Go files the go tool would build, skipping nested modules and honouring build constraints. A pool of workers parses each file once and runs every syntax rule on it. Typed rules, when enabled, check packages against dependencies kept in memory. The reporter sorts every finding by file, line and column." width="100%">
</picture>

1. The walker lists the files `go list ./...` would see: it stops at nested modules and skips `testdata`, `vendor` and hidden folders.
2. A pool of workers, one per core, loads each file under the build constraints of the current platform and parses it once.
3. Every syntax rule runs on that tree. A rule never sees types, so nothing is compiled.
4. Findings are sorted by file, line and column, so the output is the same on every run.

Details: [ARCHITECTURE.md](ARCHITECTURE.md).

<a id="results"></a>

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/assets/section-results-dark.svg">
  <img src="docs/assets/section-results-light.svg" alt="Results" width="100%">
</picture>

The same rule with the same findings, at four cores:

| prometheus, 751 files | vxlint | vlint, warm cache | vlint, cold cache |
|---|---|---|---|
| Wall time | 0.152 s | 2.33 s | 220 s |
| Peak memory | 33 MB | 871 MB | 2,989 MB |
| Findings | 15,381 | 15,381 | 15,381 |

`vlint` is the linter Versatile runs today (go-lint v0.3.1); `vlint -doccomment` runs only the doc-comment rule, the same rule vxlint runs here, so the findings match and the ratio compares equal work. That is 15x faster warm and about 1,500x cold. Method, every table and the caveats: [docs/benchmarks/results.md](docs/benchmarks/results.md). Open [docs/benchmarks/index.html](docs/benchmarks/index.html) in a browser for the sortable tables.

<a id="quick-start"></a>

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/assets/section-quick-start-dark.svg">
  <img src="docs/assets/section-quick-start-light.svg" alt="Quick start" width="100%">
</picture>

Requires Go 1.27 or later.

```sh
go install github.com/versatile-sh/vxc/lint/cmd/vxlint@latest
cd your-module
vxlint
```

On cobra it ends with one line per finding (576 of them) and a summary on standard error:

```text
args.go:22:6: exported PositionalArgs has no doc comment
files=36 excluded=1 bytes=511547 findings=576 errors=0 warnings=0
```

The exit status is 0 with no error findings, 1 with at least one, and 2 when a flag, the config file or a file is bad. A finding at `warn` level is printed but does not fail the run.

<a id="usage"></a>

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/assets/section-usage-dark.svg">
  <img src="docs/assets/section-usage-light.svg" alt="Usage" width="100%">
</picture>

```sh
vxlint -count .                            # totals only
vxlint migrate -write .                    # write .vxlint.yml from a golangci-lint, revive or staticcheck config
vxlint -workers 4 -schedule batch .        # fix the core budget and the schedule
vxbench probe phases .                     # where a typed linter spends its time on this module
vxbench probe daemon -limit 100 .          # recheck latency with packages kept in memory
vxbench probe load -cache ~/.cache/vxc-load .  # list packages as go list -deps -test does, with kit/load, no go command
vxbench run -out out/ bench/suites/go/suite.json  # a reproducible benchmark run
vxbench compare -runs 20 -ok-exit 0,1,3 -dir corpus -a "vxlint -count ." -b "vlint -doccomment ./..."  # A against B with a confidence interval
vxbench compare -runs 20 -reset-a "golangci-lint cache clean" -findings 3 -history docs/benchmarks/history.jsonl -a "golangci-lint run ./..." -b "vxlint ."  # a cache reset before every run of A, the shared finding count in the history rows
vxbench mutate -corpus corpus -rule doc-comment -n 50 -seed 1 -tools vxlint,vlint  # detection recall per tool
```

Write a rule: [docs/rules/authoring.md](docs/rules/authoring.md). Reproduce the numbers: [docs/benchmarks/methodology.md](docs/benchmarks/methodology.md).

<a id="configuration"></a>

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/assets/section-configuration-dark.svg">
  <img src="docs/assets/section-configuration-light.svg" alt="Configuration" width="100%">
</picture>

| Flag or variable | Default | What it does |
|---|---|---|
| `-workers` | `GOMAXPROCS` | Parallel workers for `lint` and the `schedules`, `parse` and `scan` probes |
| `-schedule` | `pool` | `pool`, `batch`, `shards` or `perfile`; all give the same findings |
| `-full-parse` | off | Parse every file in full: the default skips function bodies no rule reads, so a syntax error inside one is not reported; use it in CI |
| `-config`, `-no-config` | the nearest `.vxlint.yml` up to the module root | Use a given config file, or ignore any |
| `-rules` | the enabled rules | Run exactly these rules; beats the config file |
| `-format` | `text` | `text`, `json`, `sarif` (2.1.0) or `github` (Actions annotations) |
| `-pattern` | `./...` | Package pattern of the typed probes |
| `GOOS`, `GOARCH`, `GOFLAGS=-tags=...` | the host | The build constraints `lint` honours, read by `go/build` |

A `.vxlint.yml` sets each rule, or a whole category of rules, to `off`, `warn` or `error`, the options of a rule, per-file overrides of levels and options, shared settings and excluded files, can `extends` other files and the `vxc:recommended` preset, and is validated strictly: an unknown key or rule is an error with its line number. A `//nolint:rule` comment silences a finding with the semantics of golangci-lint, and the golangci linter names `gochecknoinits`, `forbidigo` and `depguard` are accepted.

```yaml
extends: [vxc:recommended]
categories:
  restriction: warn
rules:
  doc-comment: warn
  nolint-unused: warn
options:
  forbid-call:
    exclude-dirs: [app, cmd, tools]
overrides:
  - files: ["internal/legacy/**"]
    rules: {doc-comment: off}
  - files: ["tools/**"]
    options:
      forbid-call: {exclude-dirs: [tools]}
exclude: ["*.pb.go"]
```

Every key, option and default: [docs/configuration.md](docs/configuration.md), with a JSON Schema for editors in [docs/vxlint.schema.json](docs/vxlint.schema.json).

A suite file for `vxbench run` names a directory, an environment, a CPU list, a niceness, the warm-up and run counts, and the commands; a command may set `ok_exit` (accepted exit codes, default 0 and 1), `cold_runs` with `reset` paths or a `reset_cmd` (cache reset before each cold run), and an unset `${VAR}` is an error; `${VAR}` is expanded from the environment. Examples: `bench/suites/go/suite.json`, `bench/suites/typescript/suite.json`.

<a id="development-and-tests"></a>

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/assets/section-development-and-tests-dark.svg">
  <img src="docs/assets/section-development-and-tests-light.svg" alt="Development and tests" width="100%">
</picture>

```sh
mise install && lefthook install
mise run check                                   # lint, race tests, fuzz, Rust probe, README lint, docs site, Semgrep
go test -race ./kit/... ./lint/... ./bench/...    # the tests alone, from the workspace root
VX_PARITY_DIR=/path/to/module mise run parity   # same findings as vlint on a real module
```

The tests cover the rule with want-annotated fixtures and a fuzz target, the walker and build constraints, identical output across every schedule and worker count under the race detector, the measurement runner, and the command line. Requirements and code rules: [CONTRIBUTING.md](CONTRIBUTING.md).

<a id="security"></a>

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/assets/section-security-dark.svg">
  <img src="docs/assets/section-security-light.svg" alt="Security" width="100%">
</picture>

`vxlint` only reads files. `vxbench run` runs the commands of the suite you give it: treat a suite file like a script. To report a vulnerability, see [SECURITY.md](SECURITY.md).

<a id="contributing"></a>

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/assets/section-contributing-dark.svg">
  <img src="docs/assets/section-contributing-light.svg" alt="Contributing" width="100%">
</picture>

See [CONTRIBUTING.md](CONTRIBUTING.md). How it is built: [ARCHITECTURE.md](ARCHITECTURE.md). Changes: [CHANGELOG.md](CHANGELOG.md).

<a id="license"></a>

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/assets/section-license-dark.svg">
  <img src="docs/assets/section-license-light.svg" alt="License" width="100%">
</picture>

MIT. The doc-comment rule and its fixtures are adapted from go-lint, also MIT; see [NOTICE](NOTICE). See [LICENSE](LICENSE).

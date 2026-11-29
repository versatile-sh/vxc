<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/assets/banner-hero-dark.svg">
    <img src="docs/assets/banner-hero-light.svg" alt="vxc: High-performance Go tools: lint, format and test in milliseconds. vxlint lints, vxfmt formats and vxtest runs only the affected tests today." width="100%">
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

vxc is a suite of high-performance Go tools, in the spirit of oxc: the repository is the suite and each tool is its own binary. Today it ships `vxlint`, a linter that runs a syntax rule on each file as soon as it is parsed, with no package loading and no type checking, and typed `go/analysis` analyzers on packages checked one at a time against a persistent cache. It is for teams whose linter is slow enough to be skipped before a commit.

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
| `vxtest` | Runs only the tests your change affects | Available on `main`, not yet released |

`vxlint` runs syntax rules per file without loading packages, and with `-typed` it runs typed analyzers per package. `vxtest` runs `go test` on the packages a change can affect. What ships today:

| Command | Does |
|---|---|
| `vxlint` | Runs the syntax rules over a module, in parallel, and prints findings sorted by position |
| `vxlint -typed` | Runs typed analyzers (every go vet pass of golangci-lint's `govet`, the SA, S, ST and QF checks of staticcheck, golangci-lint linters hosted under their names, two of go-lint) on type-checked packages, with a cache per package |
| `vxfmt` | Formats Go files with gofmt (`-s`, `-r`), gofumpt, goimports and gci in one pass, with a cache; `-l`, `-w`, `-d`, `-check`, standard input; `vxfmt migrate` reads golangci-lint formatter settings |
| `vxtest` | Runs `go test` on only the packages the change since a base can affect, with the reason for each |
| `vxbench probe` | Measures the parts of a typed lint run: package listing (with `go list` or with `kit/load`, vxc's own loader), type checking, parsing, and in-memory rechecks |
| `vxbench run` | Runs a benchmark suite file and reports wall time, CPU time and peak memory of every command |
| `vxbench compare` | Interleaves two commands and reports medians, the B/A ratio with a bootstrap interval and a Mann-Whitney p-value |
| `vxbench mutate` | Injects known violations into a copy of a module and reports each tool's recall with a Wilson interval and McNemar's test |
| `vxbench conform` | Runs every conformance scenario on each vxc tool and on the tools it replaces, and fails on any difference its `DIVERGENCES.md` does not list |

It ships the five syntax rules of [go-lint](https://github.com/versatile-sh/go-lint): `doc-comment` (a doc comment of at most two lines on exported symbols, no other comment), `adr-ref`, `clock-seam`, `env-root` and `layout`. Each is checked against `vlint -<rule>` by the parity test. Three more are the syntax-only linters of the shared golangci config, checked against `golangci-lint` by the same test: `no-init` (gochecknoinits), `forbid-call` (forbidigo) and `deny-import` (depguard). `blank-assign` is golangci-lint's `dogsled`, written from a black-box specification and checked against golangci-lint's output on its cases. `named-result` is golangci-lint's `nonamedreturns`, written from a black-box specification and checked against golangci-lint's output on its cases. `max-line-length` is golangci-lint's `lll`, written from a black-box specification and checked against golangci-lint's output on its cases. `file-header` is golangci-lint's `goheader`, written from a black-box specification and checked against golangci-lint's output on its cases. `decl-groups` is golangci-lint's `grouper`, written from a black-box specification and checked against golangci-lint's findings on its cases. Typed analyzers run with `-typed`: `copylocks`, `errorsas`, `lostcancel`, `nilness`, `printf` and `unusedresult` give the findings of `go vet` and of golangci-lint's `govet` with the same analyzers, the 95 SA checks those of `staticcheck` and of golangci-lint's `staticcheck`, and `errstring` and `noskipenv` those of `vlint`, each checked by a parity test. Eleven golangci-lint linters run hosted under their own names, among them `errcheck`, `ineffassign` and `unused` ([docs/linters-coverage.md](docs/linters-coverage.md)). It does not replace golangci-lint: the other typed linters, a fixer and editor integration are not in this release. [docs/linters-coverage.md](docs/linters-coverage.md) lists every golangci-lint linter with its status.

| For | You get | Start with |
|---|---|---|
| **A team running go-lint** | The doc-comment check in milliseconds, before every commit | [Quick start](#quick-start) |
| **Someone measuring linters** | A reproducible suite runner and the probes | [Usage](#usage) |
| **A team waiting on `go test ./...`** | The tests of the changed packages and of everything that imports them | [How it works](#how-it-works) |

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

**vxtest** runs `go test` on the packages a change can affect, and on no other. It lists the files changed since the merge base of `--base` (default `origin/main`) and `HEAD`, or since `--since <rev>`, including staged, unstaged and untracked files, loads the package graph with `kit/load` (no `go list`), and selects every package that owns a changed file plus every package whose test binary imports one of those, through its own imports, its tests' imports or its external `_test` package. When unsure it selects more:

| Changed file | Selects |
|---|---|
| A `.go` file of a package, also one excluded by build constraints or deleted | That package and its dependents (`go`, `build-constraint`) |
| A `_test.go` file | That package only (`test`) |
| An embedded file, a file under `testdata/` or `_dir/`, any other file in a package directory | The owning package and its dependents (`embed`, `testdata`, `data`) |
| A C, C++, assembly or header file | Its package, every cgo package, and their dependents (`cgo`) |
| A package that a `main` package imports | Also every test package that runs a subprocess: one that imports `os/exec` in its tests or through a helper package unless the test binary kept for the same sources links no function that makes a command or its last run started no child process (`exec`), because a test that builds and runs a binary does not import it |
| A `go.mod` whose diff only changes `require` versions (go 1.17 or later, same `go`, `toolchain`, `replace` and `exclude`) | The packages of the bumped modules and their dependents (`require`); its `go.sum` change goes with it |
| Any other `go.mod`, `go.sum`, `go.work`, `go.work.sum` change, `vendor/` | Every package (`module`) |
| A `.go` file in a directory with no package (a deleted or new package) | Every package (`orphan-go`) |
| A file a test opens by a literal path (`os.Open`, `os.ReadFile`, `os.Stat`, `filepath.Join` of literals), names in a godog-style `Paths: []string{...}` list (Gherkin `.feature` files), or opened or stat'ed in its last recorded run, wherever it is | That test package (`test-input`) |
| Any file that is not a `.go` file | Also every package with tests and no complete record of what its last run read: no run with the result cache yet, other flags, or a test binary that can start a process or load a plugin and did so in its last run (`unrecorded`) |
| A deleted file under a package that embeds files | That package too (`embed`) |
| Any other file outside every package: CI, config, docs, scripts | Only the tests above by default; `--outside all` runs every package (`outside`), `--ignore` drops a path everywhere |
| No git, an unknown `--since`, no merge base (a shallow clone), a module that fails to load | Every package, with a warning |

Whether a test's outcome depends on a change is undecidable in general (Rice's theorem), so vxtest over-approximates: the import graph covers the code, and files read at run time are covered by literal paths, by the reads the last run with the same source key recorded in its test log, and, with no such record, by selecting the package on any non-Go change. Known limits: a `.go` file read as data through a path built at run time by a package with no recorded run; a file read by a computed path during package initialization; anything outside the repository (toolchain, environment, network, clock). Run the full suite without caches periodically as the safety net: `vxtest --all -- -count=1` (`--all` alone still answers from the result cache).

```sh
go install github.com/versatile-sh/vxc/test/cmd/vxtest@latest
vxtest                                     # go test on the selection against origin/main
vxtest --dry-run --explain                 # the selection and the reason for each package, nothing run
vxtest --dry-run --format json             # the same as JSON, every changed file with its class
vxtest --since HEAD~1 -- -race -count=1    # flags after -- go to go test unchanged
gotestsum --raw-command -- vxtest -- -json  # -json passes through, so gotestsum and tparse keep working
vxtest --all ./...                         # no selection
vxtest --no-cache                          # plain go test on the selection, without the result cache
vxtest --vet auto                          # skip the go test vet analyzers that .vxlint.yml's typed: list already runs
```

vxtest runs `go test` with your environment, so the selected run shares the build cache (`GOCACHE`) of every other `go test` run: a selection never pays to rebuild what a full run already compiled. Over the last 200 commits of etcd and prometheus, the default runs every package on 22 and 5 commits and selects a mean of 22% and 14% of the packages ([results](docs/benchmarks/results.md#vxtest-selection-on-etcd-and-prometheus)). The selection summary goes to standard error, so standard output stays what `go test` prints; under `-json` it and the phases line are left out (`--explain` still prints), because a reader of standard error such as gotestsum counts every line as an error. The exit status is `go test`'s, 0 when nothing is selected, and 2 for a bad flag or an unparsable `-timeout`. A package outside the selection whose last recorded run failed, with the same sources and flags, still fails the run (exit 1) and is named on standard error, as it would under `go test ./...`; this holds for `-c` too, and `--all` runs every package. A test binary that outlives `-timeout` by a minute is sent SIGQUIT and then killed, as `go test` does, and test flags in `GOFLAGS` apply. `-tags` after `--` also applies to the package graph.

**Result cache.** vxtest keeps passing results in `vxc/test` under the user cache directory (`--cache dir` or `VXTEST_CACHE` to move it, `--no-cache` to run plain `go test`). It keys each test binary on what goes into it, without building it: the toolchain, platform and flags, the module versions it links and the bytes of every file in the directories of its other packages; a binary that links a non-standard cgo package is built first and keyed by its bytes. It reuses a result when that key, the test flags and the content of every file and environment variable the last run read (`-test.testlogfile`) are unchanged, so a hit costs no compile, no link and no run. Go's own test cache compares file modification times, so a fresh CI checkout misses it; this one compares content, so a fresh checkout at the same path with the same toolchain hits, and the directory can be shared between machines. Failures are never stored, nor is a run that wrote no test log (a `TestMain` that exits before `m.Run`, such as a skip in `-short` mode: what it read is unknown, and `go test` does not cache it either), machine-local variables (`HOME`, `PATH`, `TMPDIR`, the Go cache paths) do not count, the key also covers each module's `go.mod` (its `go` and `godebug` lines change what the same source means) and `go.work`, a stat'ed file counts by its size, files a test file names by a literal path count even when read before the test log starts, a package whose test binary can start a process or load a plugin and whose last run with the same sources did start a child process (Linux: the child counters of its `/proc` stat after exit; elsewhere every such run counts; one that only imports `os/exec` is run like any other) runs under a tracer on Linux (amd64, arm64), which lists the files that test process and every process it starts open, stat, read as links or execute under the repository root, and its result is then served while those files, the tool environment variables (`GO*`, `CGO_*`, `CC`, `CXX`, `CI`, `TZ`, `LANG`, `LC_*`) and what its own log recorded hash the same: editing a script or a `main` package that no subprocess reads re-runs nothing, editing the one a subprocess reads re-runs that package only, and a traced run that fails is run again untraced; where tracing is unavailable (another OS, `ptrace` forbidden, `VXTEST_SPAWNTRACE=off`, a trace that lost a read) it needs the git work tree unchanged where a subprocess can read it (every file of `HEAD` and every changed or untracked one, git-ignored files apart, except the Go sources of packages that neither that test binary nor any `main` package links; a `main` package outside the load or a load error makes it the whole tree), because what a subprocess reads is not in the log, and always runs outside git or with a narrowed `-run`, and a flag outside `-run`, `-skip`, `-short`, `-v`, `-json`, `-timeout`, `-parallel`, `-cpu`, `-shuffle`, `-count=1`, `-p`, `-tags`, `-race` and `-vet` runs plain `go test`. `-count=1` runs every selected test again and stores no result, as `go test` does; the cache then saves links only. Every package that runs keeps its linked test binary in `bin` inside the cache folder, one per package, keyed by what goes into the link and not by the test flags (the test flags in `GOFLAGS` included), so a rerun with other flags, a changed testdata file or environment variable, `-count=1`, a failure or a `TestMain` that never calls `m.Run` runs it again without linking. Test binaries are linked as `go test` links the ones it runs, without DWARF and the symbol table (`-ldflags=-s -w`, appended to an `-ldflags` in `GOFLAGS`): `go test -c` keeps them, and dropping them makes each link cheaper with the same output, stack traces and `runtime.Caller` lines.

**Cost.** Every test binary vxtest runs is timed and its peak memory recorded in the cache folder, per repository, with the source key of its run when it failed. The summary then gives the selected share of the recorded test time, not only of the packages (`cost` in `--dry-run --format json`), and runs start longest first.

**Remote cache.** `--remote URL` (or `VXTEST_REMOTE`) shares the build cache and the test results between machines: vxtest runs every go command with `GOCACHEPROG` set to `vxtest cacheprog`, a server of Go's cache protocol that keeps outputs in `go` next to the result cache folder and reads and writes the remote, and layers the result cache over the same remote. A fresh CI runner with an empty `GOCACHE` reuses the packages and test results that another runner built. The remote is an `http(s)` server such as `vxlint cache-server -dir` or an `s3://bucket/prefix` (AWS Signature Version 4, `AWS_*` variables), the same stores as `vxlint -remote-cache`; an unreachable remote costs one failure per run, never the run. `vxtest cacheprog [-dir d] [-remote url]` can also be set as `GOCACHEPROG` for plain `go` commands.

**Phases.** Every run, except under `-json`, ends with one line on standard error: wall and CPU seconds of the whole run and of each phase (selection, compile, link, vet, test execution, the go command's own work), with the actions that ran and those served from a cache, and the tests run and skipped. It comes from go's `-debug-actiongraph` for the build and from the rusage of each test process. `--trace FILE` writes the same per package as JSON and, next to it, `FILE.chrome.json` in the Chrome Trace Event format (open it in ui.perfetto.dev or chrome://tracing: one row per worker, a bar per compile, link, vet or test action, idle gaps visible). `vxtest stats --phases` prints the last run's, costliest packages first; `--from FILE` reads a trace file instead and `--html PAGE` writes a self-contained page with stacked phase bars per package, cache hits and tests run and skipped.

**Per-test stats.** Test binaries run under `go tool test2json`, so every test's time and outcome go into the cost book as well; `vxtest stats [-top N] [-format json]` lists the slowest packages and tests and the tests that have both passed and failed (flaky candidates).

**Resources.** Each control applies to vxtest, the go command and the test binaries; with none given, `go test`'s behaviour is kept.

| Control | vxtest | go test | gotestsum | Bazel |
|---|---|---|---|---|
| Test binaries at once | `--procs N` (default `-p`, else `--cpus`) | `-p N` | `-p` passed to go test | `--local_test_jobs`, `--jobs` |
| Threads in each binary | `--threads N` (`GOMAXPROCS`; default unchanged, or `--cpus` / `--procs`) | `GOMAXPROCS`, `-cpu` (repeats the tests per value) | as go test | `--test_env=GOMAXPROCS=N` |
| Cores for the whole run | `--cpus N` | no | no | `--local_cpu_resources` |
| CPU affinity | `--cpuset 0-3,8` (Linux) | no (`taskset`) | no | no |
| Memory | `--memory 8G`: binaries start only while the sum of their recorded peaks fits, each gets its share as `GOMEMLIMIT`; `auto` (default) is half the available memory for the scheduler, without `GOMEMLIMIT` | no | no | `--local_ram_resources`, from declared estimates |
| Priority | `--nice N` (Linux) | no (`nice`) | no | no |
| Order | longest recorded run first | package order | as go test | not by recorded duration |
| CI shards | `--shard i/n`, balanced by recorded run time | no | `tool ci-matrix` (p85 of past runs) | `--test_sharding_strategy` inside a target |

Shards of one CI run must read the same cost book: restore the cache folder before the matrix starts.

**Vet.** `go test` runs twelve `go vet` analyzers before the tests (Go 1.27's default list, checked by a test against the installed toolchain). `--vet off` passes `-vet=off`; `--vet auto` drops the ones the `typed:` list of `.vxlint.yml` already runs (`errorsas` and `printf` for `govet` or `all`) and passes `-vet=off` only when none is left. The default, `--vet on`, leaves `go test` as it is.

**Keep a full run.** Selection reads code and files, not the environment: a test that depends on an environment variable, the network, the clock, or another GOOS or tag set can fail without any change vxtest sees. Every company that selects tests in production also runs the whole suite on a schedule or after merge; do the same, for example `vxtest --all -- -count=1` nightly or on `main` (`-count=1` keeps the result cache from answering).

Proof (`mise run replay`): on etcd and prometheus, every package that failed in a full `go test` run after a fault was injected into one library file was selected (10 faults, up to 59 failing packages), and a change to the etcd server binary selects the e2e tests that run it. The replay of 13 recorded commits passes too, but each of those full runs had one failing package, the same on every commit of its repository, so it shows little.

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

<!-- generated: verdicts.mjs floor -->
vxc's target: at least 10x against every peer in every scenario, on wall time, CPU time, peak memory and, where recorded, instructions. Only records of the current binary count: 0 scenario metrics met, 0 below 10x (none), 87 stale (recorded on an older binary or peer, re-measuring) across 8 pairs and 88 unmeasured across 12 pairs; [every row with its gap](docs/benchmarks/results.md#the-10x-floor).
<!-- /generated -->

<a id="quick-start"></a>

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/assets/section-quick-start-dark.svg">
  <img src="docs/assets/section-quick-start-light.svg" alt="Quick start" width="100%">
</picture>

Install `vxc` and the typed engine it runs, `vxc-typed`, from the release archive for your platform (Linux or macOS, amd64 or arm64, checked against the release's `SHA256SUMS`), or with Go 1.21 or later:

```sh
go install vxc.versatile.sh/cmd/vxc@latest vxc.versatile.sh/cmd/vxc/vxc-typed@latest
cd your-module
vxc migrate          # from a .golangci.yml: the vxc.yml it would write, and what it does not carry
vxc lint
```

In GitHub Actions, `uses: versatile-sh/vxc@v1.0.0` installs the archive of its tag and runs `vxc lint` with annotations, the cache and `only-new-issues`. Every way to install, step by step: [Getting started](https://vxc.versatile.sh/docs/guide/getting-started).

Each tool also installs as its own binary. This `vxlint` links the typed engine. For the fastest start when most runs need only the syntax rules, install the syntax-only `vxlint` and the typed engine it starts next to it, `vxlint-typed`; the findings are the same ([Where the typed engine runs](docs/configuration.md#where-the-typed-engine-runs)):

```sh
go install github.com/versatile-sh/vxc/lint/cmd/vxlint@latest
go install github.com/versatile-sh/vxc/lint/cmd/lean/vxlint@latest github.com/versatile-sh/vxc/lint/cmd/vxlint-typed@latest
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
vxlint -rules none -typed all .            # only the typed analyzers, cached per package
vxlint migrate -write .                    # write .vxlint.yml from a golangci-lint, revive or staticcheck config
vxlint -workers 4 .                       # fix the core budget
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
| `-workers` | `GOMAXPROCS` | Parallel workers for `lint` and the `parse` and `scan` probes |
| `-full-parse` | off | Build every function body into the tree, even when no rule reads it. A syntax error inside a body is reported either way, so the flag is kept for compatibility |
| `-max-same-issues`, `-max-issues-per-linter` | the config, else no cap | Keep at most this many findings with the same text, or per linter, as golangci-lint does; `0` keeps every one; beats the same keys of a read golangci-lint config |
| `-uniq-by-line` | on | Keep one finding per file and line, as golangci-lint does (the rule that sorts first wins); `-uniq-by-line=false`, or `uniq-by-line: false` in `.vxlint.yml`, reports every finding |
| `-config`, `-no-config` | the `lint:` section of the nearest `vxc.yml`, else the nearest `.vxlint.yml`, up to the module root | Use a given config file (a `vxc.yml` reads its `lint:` section), or ignore every one (`vxlint` then runs golangci-lint's default set, `vxfmt` plain gofmt) |
| `-explain-config` | off | Print the config file the run uses, and any it ignores |
| `-rules` | the enabled rules | Run exactly these rules, or `none`; beats the config file |
| `-typed` | the `typed` list of the config file | Typed analyzers to run, `all` or `none` |
| `-cache-dir`, `-no-cache` | `vxc` in the user cache directory | Where the cache of both tiers lives (`lint/`, `typed/`), or run without it |
| `-delegate` | on | When vxlint runs a `.golangci.yml` directly, run golangci-lint for the enabled linters vxlint has nothing for and merge their findings; `-delegate=false` skips them |
| `-physical-positions` | off | Report a finding where the file holds it, not at the position a `//line` directive names; golangci-lint reports the directive position, which is the default here |
| `-fail-unreadable` | off | Exit 2 on a Go file without read permission; by default it is skipped silently, as golangci-lint does |
| `-ignore-nolint` | off | Report what `//nolint` directives would silence, to compare with `go vet` or `staticcheck`, which do not read them |
| `-timings` | off | Print the calls and the time of each syntax rule and phase (load, parse, bodies) to stderr, to see where a run spends its time; use it with `-no-cache`, since files replayed from the cache run no rule |
| `-remote-cache` | none | A shared typed cache behind the local one: `http(s)://host/prefix` (`vxlint cache-server`) or `s3://bucket/prefix` |
| `-typed-engine`, `VXLINT_TYPED_ENGINE` | `auto` | Configurable, also `typed-engine` in `.vxlint.yml`: where the typed analyzers run, `auto`, `inprocess`, `subprocess`, `daemon` or `off`; `auto` is `inprocess` in a binary that links the typed engine and `subprocess` in the syntax-only one ([Where the typed engine runs](docs/configuration.md#where-the-typed-engine-runs)) |
| `-typed-executable`, `VXLINT_TYPED_EXECUTABLE` | this binary, else `vxlint-typed` next to it, else on `PATH` | Configurable, also `typed-executable` in `.vxlint.yml`: the typed engine that `subprocess` and `daemon` start |
| `-daemon` | off | The same as `-typed-engine daemon`: a background daemon keeps the typed cache in memory; `vxlint daemon -stop` stops it |
| `-loader` | `kit` | How the typed tier lists packages: `kit` (vxc's own loader, with a `go list` fallback) or `go-list` |
| `-typed-off` | none | Engine levers to switch off for measurement; findings do not change |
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

One `vxc.yml` can hold the config of the whole suite, a section per tool (`lint:`, `fmt:`, `test:`), each with exactly the keys of the tool's own file; `.vxlint.yml`, `.vxfmt.yml` and `.vxtest.yml` keep working, and `vxc migrate -write` joins them (or a `.golangci.yml`) into one file. Unknown keys fail with the closest key (`did you mean "rules"?`).

```yaml
# yaml-language-server: $schema=https://raw.githubusercontent.com/versatile-sh/vxc/main/docs/vxc.schema.json
lint:
  rules: {layout: warn}
fmt:
  enable: [gofmt, goimports]
test:
  granularity: test
```

Every key, option, default and the precedence of flags, environment and files: [docs/configuration.md](docs/configuration.md), with JSON Schemas for editors in [docs/vxc.schema.json](docs/vxc.schema.json) and [docs/vxlint.schema.json](docs/vxlint.schema.json).

A suite file for `vxbench run` names a directory, an environment, a CPU list, a niceness, the warm-up and run counts, and the commands; a command may set `ok_exit` (accepted exit codes, default 0 and 1), `cold_runs` with `reset` paths or a `reset_cmd` (cache reset before each cold run), and an unset `${VAR}` is an error; `${VAR}` is expanded from the environment. Examples: `bench/suites/go/suite.json`, `bench/suites/typescript/suite.json`.

<a id="development-and-tests"></a>

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/assets/section-development-and-tests-dark.svg">
  <img src="docs/assets/section-development-and-tests-light.svg" alt="Development and tests" width="100%">
</picture>

```sh
mise install && lefthook install
mise run check                                   # lint, race tests, fuzz, conformance, Rust probe, README lint, docs site, Semgrep
mise run conform                                 # every tool against its peers: at least 100 equal scenarios each
go test -race ./kit/... ./lint/... ./test/...     # the tests alone, from the workspace root (bench: cd bench && go test -race ./...)
VX_PARITY_DIR=/path/to/module mise run parity   # same findings as vlint on a real module
```

The tests cover the rule with want-annotated fixtures and a fuzz target, the walker and build constraints, identical output across every worker count under the race detector, the measurement runner, and the command line. Requirements and code rules: [CONTRIBUTING.md](CONTRIBUTING.md).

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

<a id="sponsors"></a>

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/assets/section-sponsors-dark.svg">
  <img src="docs/assets/section-sponsors-light.svg" alt="Sponsored by" width="100%">
</picture>

<table align="center">
  <tr>
    <td align="center" width="140"><a href="https://github.com/versatile-sh/vxc/issues/new?title=Sponsor"><strong>?</strong><br><sub>your logo here</sub></a></td>
    <td align="center" width="140"><a href="https://github.com/versatile-sh/vxc/issues/new?title=Sponsor"><strong>?</strong><br><sub>your logo here</sub></a></td>
    <td align="center" width="140"><a href="https://github.com/versatile-sh/vxc/issues/new?title=Sponsor"><strong>?</strong><br><sub>your logo here</sub></a></td>
    <td align="center" width="140"><a href="https://github.com/versatile-sh/vxc/issues/new?title=Sponsor"><strong>?</strong><br><sub>your logo here</sub></a></td>
    <td align="center" width="140"><a href="https://github.com/versatile-sh/vxc/issues/new?title=Sponsor"><strong>?</strong><br><sub>your logo here</sub></a></td>
  </tr>
</table>

vxc has no sponsors yet. It is built in the open and stays MIT. If your team runs Go in CI and wants faster lint, format and test runs, sponsoring pays for the maintenance and the benchmark hardware, and puts your logo here. [Open an issue titled "Sponsor"](https://github.com/versatile-sh/vxc/issues/new?title=Sponsor) to talk.

<a id="license"></a>

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/assets/section-license-dark.svg">
  <img src="docs/assets/section-license-light.svg" alt="License" width="100%">
</picture>

MIT. The doc-comment rule and its fixtures are adapted from go-lint, also MIT; see [NOTICE](NOTICE). See [LICENSE](LICENSE).

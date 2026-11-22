# Benchmark results

Measured on 2026-11-21 on an 8-core AMD Ryzen 7 5700X with 48 GB of RAM installed (the kernel reports a MemTotal of about 46 GiB because of reserved memory), Linux, following [methodology.md](methodology.md): four physical cores, `nice 19`, one warm-up and five runs, median (minimum). A desktop session was running on the machine.

## Go: the same rule, the same findings

Rule `doc-comment`, corpora at pinned commits, `vlint` v0.3.1 (go-lint a4a87c7), golangci-lint 2.15.0, Go 1.27.3. Both tools report the same findings, checked by the `parity` test on each corpus.

| Corpus | Findings (both) | vxlint | vlint, warm build cache | vlint, empty build cache | Speedup warm | Speedup cold |
|---|---|---|---|---|---|---|
| prometheus 06170caae, 751 files | 15,381 | 0.152 s (0.134), 0.44 s CPU, 33 MB | 2.33 s (2.20), 6.6 s CPU, 871 MB | 219.7 s, 807 s CPU, 2,989 MB | 15x | about 1,500x |
| cobra adbc881, 36 files | 576 | 0.010 s (0.009), 10 MB | 0.168 s (0.158), 43 MB | 7.24 s, 264 MB | 17x | about 720x |

`vlint` is the linter Versatile runs today (go-lint v0.3.1); `vlint -doccomment` runs only the doc-comment rule, the same rule vxlint runs here, so the findings match and the ratio compares equal work. The cold ratio compares cold with cold: vxlint cold 0.145 s against vlint cold 219.7 s.

`vlint` loads every package with types even for a rule that only reads syntax; the cold column is the cost of compiling every dependency into an empty build cache, which is what a fresh CI runner pays.

The parser alone, walking the same files with four threads:

| Corpus | `vxbench probe parse` (vxlint · parse only, floor) | tree-sitter-go 0.25 (`tools/rust/treesitter-probe`) | |
|---|---|---|---|
| prometheus | 0.114 s, 27 MB | 0.464 s, 66 MB | go/parser 4.1x faster |
| cobra | 0.009 s | 0.025 s | go/parser 2.8x faster |

Other linters on the same corpora, warm build cache, different rule sets (no ratio):

| Corpus | `vlint ./...` (all analyzers) | `golangci-lint run` (repository config) | `go vet ./...` |
|---|---|---|---|
| prometheus | 2.46 s, 892 MB | 2.04 s, 167 MB (72.1 s with an empty build cache) | 0.87 s, 143 MB (29.3 s cold) |
| cobra | 0.169 s | 0.573 s | 0.070 s |

## Same work as golangci-lint

Three rules ported from golangci-lint, `no-init`, `forbid-call` and `deny-import`, against golangci-lint 2.15.0 (Go 1.27.3) with only `gochecknoinits`, `forbidigo` and `depguard` enabled, the settings of the parity test (`internal/paritytest`), `--max-issues-per-linter=0 --max-same-issues=0`. vxlint runs `vxlint -rules no-init,forbid-call,deny-import .`, golangci-lint runs `golangci-lint run -c golangci-equal.yml ./...`. Both exit 1 on findings. Session `golangci-equal-2026-11-22` in `history.jsonl`, vxlint at the commit of that session's code change.

Before any timing, the findings of both tools were sorted as `file:line:col: message` and compared on all five corpora: they are identical on every one (cobra 3, etcd 44, prometheus 82, hugo 161, kubernetes 838; golangci-lint exits 1 with only a nolint warning on stderr for kubernetes).

Warm: `vxbench compare`, 20 interleaved runs after one discarded pair, seed 1, four cores (`taskset -c 0-3`, `nice 19`, `GOMAXPROCS=4`, `MemoryMax=8G`), golangci-lint's build cache (`GOCACHE`) warm and `golangci-lint cache clean` run before every golangci-lint run, so there is a warm build cache and no result cache. Cold: `vxbench run`, 3 runs, `GOCACHE` and the result cache emptied before each golangci-lint run; vxlint has no cache. The ratio is golangci-lint over vxlint, with the 95% bootstrap interval of the medians; p is two-sided Mann-Whitney on wall time.

| cobra adbc881, 36 files, 3 findings in both | golangci-lint | vxlint | Ratio |
|---|---|---|---|
| Warm wall, median (min) | 0.434 s (0.375) | 0.031 s (0.022) | 14.1x, 95% CI [13.1, 16.6], p < 0.001 |
| Warm CPU, peak memory | 0.68 s, 120 MB | 0.02 s, 14 MB | |
| Cold, median of 3 | 10.7 s | 0.030 s | 362x |

| etcd f872eb4, 44 findings in both | golangci-lint | vxlint | Ratio |
|---|---|---|---|
| Warm wall, median (min) | 0.743 s (0.662) | 0.032 s (0.024) | 23.3x, 95% CI [21.4, 25.6], p < 0.001 |
| Warm CPU, peak memory | 1.49 s, 221 MB | 0.02 s, 15 MB | |
| Cold, median of 3 | 31.4 s | 0.028 s | 1,125x |

| prometheus 06170caae, 82 findings in both | golangci-lint | vxlint | Ratio |
|---|---|---|---|
| Warm wall, median (min) | 5.098 s (4.815) | 0.184 s (0.117) | 27.8x, 95% CI [26.3, 29.7], p < 0.001 |
| Warm CPU, peak memory | 9.26 s, 1,097 MB | 0.30 s, 57 MB | |
| Cold, median of 3 | 270.0 s | 0.138 s | 1,962x |

Not measured: hugo (161 findings in both) and kubernetes (838 findings in both) were verified identical but not timed, because the run was stopped to hand the work over. The cold ratios have 3 runs per side, too few for an interval or a Mann-Whitney p below 0.1, so they carry none. The machine was shared with other sessions' benchmarks and a desktop (load average about 14), each holding the measurement lock for its own run, so the vxlint minimum on prometheus (0.117 s) is far from its median (0.184 s); the intervals above are wide enough to show the ratio is stable, the absolute vxlint times are not tight. vxlint reads syntax only and golangci-lint type-checks each package (`forbidigo` with `analyze-types: true`), which is the cost these rows measure.

## vxlint performance round 1

All five rules (`doc-comment`, `adr-ref`, `clock-seam`, `env-root`, `layout`), `vxlint -count -workers 4 .`, four physical cores, `nice 19`, one warm-up and ten runs (five on kubernetes), median (minimum). The machine was shared with a desktop session, so each lever was compared with the previous binary in the same session; findings are byte-identical to the baseline on both corpora after every lever.

| Corpus | Baseline | After round 1 | Peak memory |
|---|---|---|---|
| prometheus, 15,594 findings | 0.2205 s (0.213) | 0.1215 s (0.114) | 33 MB to 66 MB |
| kubernetes, 65,471 findings | 0.984 s (0.940) | 0.581 s (0.575) | 102 MB to 225 MB |

| Lever | Result |
|---|---|
| Read each file once for the build constraints | kept: prometheus 0.2100 to 0.2015 s, kubernetes 0.936 to 0.903 s |
| GC target 400 percent | kept: prometheus 0.202 to 0.171 s, kubernetes 0.92 to 0.85 s. GC off with a 1 GiB limit was slower on kubernetes (0.977 s, 892 MB) because of page faults; 1000 percent was no better |
| Reuse read buffers with a pool | reverted: no gain (prometheus 0.1775 s, kubernetes 0.893 s, against 0.171 s and 0.85 s) |
| Parallel or overlapped directory walk | not built: the walk takes 2.6 ms on prometheus and 25 ms on kubernetes, under the 3 percent threshold even if free |
| Parse without comments | not applicable: `doc-comment` and `adr-ref` need them, and the five rules always run; parse-only time moved from 0.117 s to 0.110 s, inside the noise |
| Skip the `adr-ref` regexp on text without "adr" | kept, found by profiling: the regexp was 45 percent of CPU on kubernetes; prometheus 0.171 to 0.1195 s, kubernetes 0.85 to 0.572 s |

Profile of the final version on kubernetes (CPU, four threads): `go/parser` is 58 percent (the scanner alone 29 percent), the rules' `ast.Walk` 15 percent, `source.Load` 10 percent (nearly all of it `go/build` reading the file header to match build constraints), and `adr-ref` 10 percent. Allocation is 895 MB per run, led by `parseIdent` (15 percent), `os.ReadFile` (10 percent) and `parseCallOrConversion` (7 percent).

## vxlint performance round 2

Same method as round 1, plus an alternating A/B script (25 to 60 runs per binary, medians, four cores, `nice 19`) because the suite medians drifted by 5 percent between sessions on a shared machine. Findings and stderr are byte-identical to the baseline on prometheus and kubernetes after every lever.

| Corpus | Round 1 binary | After round 2 | CPU |
|---|---|---|---|
| prometheus | 0.0869 s | 0.0847 s (-2.5%; -3.8% in an earlier 40-run pair) | 0.300 s to 0.292 s |
| kubernetes | 0.5599 s and 0.5187 s | 0.5269 s and 0.4915 s (-5.9% and -5.2%) | 1.883 s to 1.776 s |

| Lever | Result |
|---|---|
| Build constraints from the file name and the `//go:build` or `// +build` lines, without `go/build`'s import reader | kept: kubernetes 0.5756 to 0.5506 s, prometheus 0.1038 to 0.0999 s. A differential test equals `build.Default.MatchFile` on every .go file of cobra (36), etcd (1107), prometheus (768) and kubernetes (18371), with identical decisions |
| One shared walk per file for the node rules | reverted: kubernetes 0.5385 to 0.5396 s and 0.5354 to 0.5438 s in two 40-run pairs, prometheus 0.1109 to 0.1122 s |
| Byte checks instead of the `directive` and `exampleOutput` regexps in `doc-comment` | reverted: kubernetes 0.5440 to 0.5421 s, prometheus 0.0988 to 0.1003 s; the regexps only run on comments |
| Reuse one read buffer per worker | reverted: kubernetes 0.5340 to 0.5394 s, prometheus 0.1040 to 0.1036 s |
| A new `token.FileSet` per file | reverted: kubernetes 0.5342 to 0.5328 s, prometheus 0.0928 to 0.0960 s |

Profile of the final version on kubernetes (CPU, four threads): `go/parser.ParseFile` is 63 percent (the scanner 29 percent, `token.Lookup` keyword map 4.6 percent, `growslice` in the parser 9 percent), `ast.Walk` from the rules 14 percent, `adr-ref` 9 percent, `mallocgc` 10 percent, file reads (syscalls) 5.5 percent.

A custom scanner and declaration-level parser is the only large lever left. The five rules need the comments, the imports, the top-level declarations with their docs and struct fields, string literals and `pkg.Name` selectors; function bodies can be skipped by brace matching after scanning them for comments and strings. Estimate: 2 to 3 times less CPU than `go/parser` plus the walks, which would put kubernetes near 0.2 s and prometheus near 0.05 s on four cores, with the file reads and the directory walk as the floor. The cost is exact equivalence for `doc-comment` (grouped declarations, directives) and for the shadowing logic of `clock-seam`, which needs a real scope model.

## Package loading: kit/load against go list

`kit/load` is vxc's own package loader (see [ARCHITECTURE.md](../../ARCHITECTURE.md#package-loading)). Before any timing, `mise run parity-load` compared it with `go list -e -deps -test -json ./...` on the five corpora for the default build, `GOOS=windows` and `-tags=withdeploy,providerless,integration`, with and without its cache: the package set (cobra 155, etcd 686, prometheus 1,876, hugo 3,462, kubernetes 5,665 in the default build, test variants included) and, per package, the name, directory, `GoFiles`, `CgoFiles`, `TestGoFiles`, `XTestGoFiles`, `EmbedFiles`, `Imports`, module, `ForTest`, `DepOnly`, `Standard` and error presence are identical: 0 differences in 15 comparisons.

`vxbench compare`, 20 interleaved runs after the warm-up, seed 1, four cores (`taskset -c 0-3`, `nice 19`, `GOMAXPROCS=4`, `MemoryMax=8G`), under the measurement lock, Go 1.27.3 (etcd's `go.work` selects the go1.27.4 toolchain for both sides). kit/load runs as `vxbench probe load -workers 4 [-cache dir] .`, which includes one `go env -json` (about 6 ms) and the process start. The ratio is go list over kit/load, with the 95% bootstrap interval of the medians; p < 0.001 on wall time for every row except cobra cold (p = 0.049) and cobra full JSON (no significant difference). Session `kit-load-2026-11-22` in `history.jsonl`. Wall time is median (minimum). A desktop session and other workloads ran on the remaining cores, which is visible in the gap between median and minimum. Both caches, go list's `GOCACHE` and the kit/load cache, lived on tmpfs. go list encodes and writes its JSON output; `vxbench probe load` prints one line.

Warm: go list with a warm `GOCACHE` (its module index), asked for the same fields (`-json=ImportPath,Name,Dir,GoFiles,CgoFiles,TestGoFiles,XTestGoFiles,EmbedFiles,Imports,Module,ForTest,DepOnly,Standard,Error`); kit/load with a warm cache.

| Corpus | go list | kit/load | Wall ratio [95% CI] | CPU ratio | RSS ratio |
|---|---|---|---|---|---|
| cobra | 0.134 s (0.120), 0.12 s CPU, 27 MB | 0.054 s (0.041), 0.04 s CPU, 15 MB | 2.5x [2.3, 2.9] | 3.2x | 1.8x |
| etcd | 0.106 s (0.093), 0.20 s CPU, 40 MB | 0.064 s (0.056), 0.10 s CPU, 15 MB | 1.7x [1.6, 1.8] | 2.0x | 2.6x |
| prometheus | 1.028 s (0.420), 1.31 s CPU, 109 MB | 0.267 s (0.110), 0.31 s CPU, 22 MB | 3.9x [2.4, 5.7] | 4.2x | 4.9x |
| hugo | 0.659 s (0.432), 0.86 s CPU, 68 MB | 0.185 s (0.099), 0.24 s CPU, 20 MB | 3.6x [2.5, 4.5] | 3.6x | 3.2x |
| kubernetes | 2.958 s (1.946), 6.23 s CPU, 275 MB | 0.463 s (0.326), 1.33 s CPU, 50 MB | 6.4x [4.3, 7.0] | 4.7x | 5.5x |

Cold: go list's `GOCACHE` and kit/load's cache deleted before every run. The module cache and the page cache stay warm for both, so cold here means "no index", not "nothing read from disk".

| Corpus | go list | kit/load | Wall ratio [95% CI] | CPU ratio | RSS ratio |
|---|---|---|---|---|---|
| cobra | 0.363 s (0.161), 0.34 s CPU, 27 MB | 0.310 s (0.171), 0.28 s CPU, 22 MB | 1.2x [1.0, 1.3] | 1.2x | 1.2x |
| etcd | 0.290 s (0.245), 0.79 s CPU, 45 MB | 0.212 s (0.179), 0.41 s CPU, 22 MB | 1.4x [1.3, 1.6] | 1.9x | 2.0x |
| prometheus | 2.181 s (1.755), 3.73 s CPU, 135 MB | 0.539 s (0.367), 1.29 s CPU, 25 MB | 4.0x [3.2, 4.6] | 2.9x | 5.3x |
| hugo | 1.498 s (0.737), 1.71 s CPU, 71 MB | 0.686 s (0.276), 0.75 s CPU, 22 MB | 2.2x [1.6, 3.0] | 2.3x | 3.1x |
| kubernetes | 3.484 s (2.318), 6.12 s CPU, 268 MB | 0.675 s (0.406), 1.46 s CPU, 49 MB | 5.2x [2.2, 10.1] | 4.2x | 5.5x |

Without the kit/load cache, against `go list -json` with every field and a warm `GOCACHE` (what a tool that decodes the whole `go list` output pays):

| Corpus | go list | kit/load | Wall ratio [95% CI] | CPU ratio | RSS ratio |
|---|---|---|---|---|---|
| cobra | 0.222 s (0.088), 0.21 s CPU, 31 MB | 0.137 s (0.052), 0.15 s CPU, 14 MB | 1.6x [0.9, 3.1] | 1.5x | 2.2x |
| etcd | 0.252 s (0.211), 0.50 s CPU, 62 MB | 0.150 s (0.117), 0.34 s CPU, 17 MB | 1.7x [1.3, 2.2] | 1.5x | 3.6x |
| prometheus | 1.267 s (0.970), 2.44 s CPU, 149 MB | 0.454 s (0.341), 1.18 s CPU, 24 MB | 2.8x [2.2, 3.3] | 2.1x | 6.0x |
| hugo | 1.453 s (1.183), 2.39 s CPU, 149 MB | 0.163 s (0.118), 0.41 s CPU, 20 MB | 8.9x [7.3, 9.7] | 5.8x | 7.4x |
| kubernetes | 5.018 s (4.293), 10.12 s CPU, 493 MB | 0.407 s (0.335), 1.23 s CPU, 48 MB | 12.3x [9.3, 14.7] | 8.2x | 10.2x |

kit/load reads each directory with `go/build` and spends most of an uncached run in file headers (open, read, `go/parser` on the import block). Comparing its own medians across the warm and the full-JSON tables (same session, different pairs): with the cache cobra 0.054 s against 0.137 s without, etcd 0.064 against 0.150, prometheus 0.267 against 0.454; hugo (0.185 against 0.163) and kubernetes (0.463 against 0.407) show no gain within this session's noise. kubernetes vendors its dependencies and `vendor/` is never cached, so only its GOROOT packages hit the cache. In process (`BenchmarkLoad` under the `parity` tag, `-count 10`, cores 4-7 and 12-15, `nice 19`, `GOMAXPROCS=4`, benchstat), the cache cuts allocated bytes per load by 90% on cobra, 75% on etcd, 85% on prometheus, 65% on hugo and 9% on kubernetes (p < 0.001 each). The times of that run spread from 4% to 808% around the median because other workloads held those cores, so they support no claim; the direct cached/uncached wall-time A/B is still to be run on idle cores.

## Market use cases and savings

The equal-work pair of the benchmarks (vxlint `no-init`, `forbid-call`, `deny-import` against golangci-lint 2.15.0 with only `gochecknoinits`, `forbidigo`, `depguard`) timed where a company pays for linting, by the scripts of `bench/usecases/` and the procedure of [methodology.md](methodology.md#market-use-cases). Lint stage only: checkout, module download, build and tests are outside every number. Session `usecases-2026-11-22`; the machine was shared with other sessions' builds and fuzzers (load average 39 to 58 on 16 threads), which slows both sides. A cell marked pending is queued on the measurement lock and not measured yet; vxfmt and vxtest do not ship yet, so their vxc side is empty.

### Measured

| Use case | Corpus, scope | golangci-lint | vxlint | Ratio |
|---|---|---|---|---|
| 1. Inner loop, 1-file edit (PR merge `112c4b98a8b`, `pkg/features`), caches warm, 1 finding in both | kubernetes `43cbb94ee` | 0.955 s (0.751), 1.75 s CPU, 111 MB | 0.031 s (0.024), 0.02 s CPU, 14 MB | 30.6x wall, 95% CI [28.1, 32.8], p < 0.001; 88.3x CPU |
| 1. Inner loop, 10-file edit (PR merge `5ea8f9b0cf0`) | kubernetes | pending | pending | pending |
| 2. PR CI, fresh runner, 8 merged commits | prometheus | pending | pending | pending |
| 2. PR CI, caches restored from `main`, 8 merged commits | prometheus | pending | pending | pending |
| 2. PR CI, fresh runner, 4 merged PRs | kubernetes | pending | pending | pending |
| 2. PR CI, caches restored from `main`, 4 merged PRs | kubernetes | pending | pending | pending |
| 3. Monorepo full run, warm build cache | kubernetes | pending | pending | pending |
| 3. Monorepo full run, cold | kubernetes | pending | pending | pending |

Inner loop: 20 interleaved runs per side after one discarded pair, every run preceded by a new edit of the PR's files, so golangci-lint's result cache misses for the edited package as it does on a developer machine; median (minimum).

The same 1-file and 10-file edits through `gofmt -l`, `goimports -l` (x/tools v0.53.0) and `go test` of the edited packages are recorded as the incumbent cost for vxfmt and vxtest: pending.

### Derived from the measured rows

| Use case | golangci-lint | vxlint |
|---|---|---|
| 4. Nightly full run, kubernetes, cost per run and per year | pending (row 3 cold) | pending |
| 5. Merge queue, PRs per hour one runner validates, lint stage | pending (row 2) | pending |

### Projections

Every figure here is a projection from a measured row, with the formulas and prices of [the economics model](methodology.md#the-economics-model) (GitHub `linux_4_core` 0.012 USD a minute, Azure `Standard_D4s_v5` 0.048 USD a vCPU-hour, 3.76 W a busy vCPU, read on 2026-11-22).

| Per 1,000 PRs a month | golangci-lint | vxlint | Saved |
|---|---|---|---|
| Runner minutes | pending (row 2) | pending | pending |
| GitHub cost, lint as a step | pending | pending | pending |
| GitHub cost, lint as its own job (rounded up per job) | pending | pending | pending |
| Cloud CPU cost | pending | pending | pending |
| Energy | pending | pending | pending |

| Per 100 engineers a month (10 PRs and 20 linted edits a day each, 21 workdays) | golangci-lint | vxlint | Saved |
|---|---|---|---|
| Developer wait on the 1-file inner-loop lint, 42,000 edits | 11.1 hours | 0.36 hours | 10.8 hours |
| CI runner minutes, 1,000 PRs | pending (row 2) | pending | pending |

The developer-wait row is arithmetic on the measured 1-file medians: 42,000 x 0.955 s = 11.1 hours against 42,000 x 0.031 s = 0.36 hours. It is time a developer waits for the hook, not money; no wage is assumed.

## vxtest: selection on etcd and prometheus

vxtest at the commit of this section, on full-history clones of etcd (`f872eb465`) and prometheus (`06170caae`), every workspace module (`go.work` use directories), Go 1.27.3, `GOPROXY=off`.

### Safety

`mise run replay` (selection only; the oracle is a full `go test -short -count=1 -json` run recorded at each commit, or a full `go test -run ^$` run after one injected fault):

| Check | etcd | prometheus | Missed |
|---|---|---|---|
| `init` panic injected into one library file, every failing package selected | 6 faults, 2 to 59 failing packages | 4 faults, 1 to 10 failing packages | 0 |
| A change to `server/main.go` selects `tests/v3/e2e`, whose tests run the built `bin/etcd` | selected (22 of 185 packages) | n/a | 0 |
| Recorded commits: packages failing in the full run | 4 commits | 9 commits | 0 under the default policy |

Each recorded full run had exactly one failing package, the same on every commit of its repository (`server/v3/embed`, `cmd/prometheus`): a failure of the environment, not of the change. It is reported apart, as a baseline failure, and it is the only package a docs-only commit misses when `--ignore` drops the docs. The commit replay therefore shows little; the injected faults are the proof.

### How much it selects

Over the last 200 first-parent commits (selected packages over all packages of the workspace, test-less packages included):

| Corpus | Policy | Mean | Median | p90 | Commits that run every package |
|---|---|---|---|---|---|
| etcd | default | 0.216 | 0.005 | 1.000 | 22 |
| etcd | `--outside all` | 0.699 | 1.000 | 1.000 | 129 |
| prometheus | default | 0.135 | 0.098 | 0.279 | 5 |
| prometheus | `--outside all` | 0.466 | 0.198 | 1.000 | 79 |

Under `--outside all`, a file outside every package forced a full run on 89 etcd commits (`CHANGELOG/` 59, `.github/` 44, `scripts/` 35, `Documentation/` 8) and 65 prometheus commits (`docs/` 52, `.github/` 21, `.agents/` 9), and a `go.mod`, `go.sum` or `go.work` change on 40 and 14. The default now selects a package for an outside file only when one of its tests opens that file by a literal path, and a `go.mod` diff that only moves `require` versions selects the packages of those modules and their dependents; the full runs left are module changes that are not pure bumps (a `go` or `toolchain` line, `replace`, `go.work`) and Go files with no package. The injected faults above stay 0 missed under the default; the recorded commits' only misses are the baseline failures, on a docs-only commit (etcd `c13fd851a6a3`) and a jsonnet-only one (prometheus `1ef2a2952c2f`).

Package counts over-promise. Weighted by each package's run time in the recorded full run, the selection is a larger share:

| Commit | Packages selected | Share of the run time selected |
|---|---|---|
| etcd 7294df1ec72f | 33 of 100 | 18.1 of 96.8 s (0.19) |
| etcd 8d2f46d8895e | 53 of 100 | 70.0 of 96.3 s (0.73) |
| prometheus 9aee60fd0d7f | 9 of 92 | 327.7 of 449.9 s (0.73) |
| prometheus b50814fd7d2d | 15 of 92 | 342.3 of 441.4 s (0.78) |
| prometheus df0d3cc5bde0 | 16 of 92 | 394.3 of 435.5 s (0.91) |
| prometheus 963274c60e35 | 27 of 92 | 395.2 of 430.6 s (0.92) |
| prometheus e298fe608727, a601c670cc21 | 34 of 92 | 398.9 of 431.1 s, 430.5 of 462.8 s (0.93) |

On prometheus the run time sits in a few packages (`tsdb`, `promql`, `scrape`, `cmd/prometheus`) that most changes reach, so selection saves little there; the lever on prometheus is inside those packages (per-test selection, sharding), not package selection. These times are the packages' own `Elapsed`; compile and link of the selected packages come on top.

## TypeScript linters, for reference

The same procedure applied to the TypeScript tools, on a private React application of 2,562 files and 240,137 lines. A ratio is given only where both tools reported the same findings.

| Equal work | Slower tool | Faster tool | Speedup |
|---|---|---|---|
| 11 built-in rules, 1,557 findings in both (same file and line) | ESLint 9.39.5: 15.28 s (13.83), 639 MB | oxlint 1.94.0: 0.126 s (0.114), 97 MB | 121x |
| 26 custom JavaScript rules, the same code in both hosts, 36 findings in both | ESLint: 14.06 s (12.82), 531 MB | oxlint `jsPlugins`: 1.44 s (1.37), 193 MB | 9.8x |
| Type check, the same errors | TypeScript 6.0.3 `tsc`: 44.17 s, 2,066 MB | TypeScript 7.0.2 `tsc`: 7.17 s, 1,976 MB | 6.2x |

Other rows, different rule sets, not comparable to each other:

| Command | Wall | Peak RSS |
|---|---|---|
| ESLint, the application's full configuration | 55.97 s | 886 MB |
| the same with `--concurrency=4` | 37.70 s | 2,916 MB |
| the same with `--cache`, cold then warm | 63.86 s, then 0.786 s | 224 MB warm |
| oxlint, default rules | 0.159 s | 98 MB |
| oxlint `--type-aware` | 3.13 s | 1,213 MB (largest process only) |
| Biome 2.6.8, default rules | 1.18 s | 327 MB |
| `tsgo` 7.0.0-dev.20260707.2 | 8.15 s | 1,885 MB |

Notes:

- `react-hooks/exhaustive-deps` reported 106 findings in ESLint and 114 in oxlint, so it is not in the equal-rule set.
- Columns differ on 43 of the 1,557 built-in findings, all on lines with non-ASCII characters: the two tools count columns in different units.
- The full-configuration ESLint row varied between sessions: a second clean session measured 65.3 s (59.8 s minimum). One run of the first session overlapped other work and is excluded.

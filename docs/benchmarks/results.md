# Benchmark results

Measured on 2026-11-21 on an 8-core AMD Ryzen 7 5700X with 48 GB of RAM installed (the kernel reports a MemTotal of about 46 GiB because of reserved memory), Linux, following [methodology.md](methodology.md): four physical cores, `nice 19`, one warm-up and five runs, median (minimum). A desktop session was running on the machine.

## Preliminary scoreboard (2026-11-22, load average 50-75)

PRELIMINARY. Measured on vxc main at 62aa088, outside the measurement lock, on a machine running other heavy work (load average 50 to 75 on 16 threads, other benchmark jobs on the same cores 12-15). Every command ran under `systemd-run --user --scope -p CPUQuota=400% -p MemoryMax=6G -p MemorySwapMax=0` with `nice -n 19 taskset -c 12-15`. CPU-s is user plus system of the whole process tree and peak RSS is the largest of the tree, both from `wait4` (the same numbers as GNU `time -f '%U %S %M'`, which this machine lacks); both stay meaningful under load. Wall time is reported but is noisy and must not be ranked. The clock behind CPU-s ticks at 10 ms, so a ratio over a vxc CPU under 0.015 s is a lower bound. Medians of n runs (n is in each table; less than 5 where the machine was too slow to finish in the time box). No p-values, no confidence intervals. Corpora at their pinned commits, read-only, with `-no-cache` and private caches (copies for the rows that edit or check out). Peers at the mise pins (golangci-lint 2.15.0, go 1.27.3). Raw per-run data is not committed; the medians are in `history.jsonl` under session `preliminary-2026-11-22` (marked `preliminary`).

Same work: row 1 checked parity first, with the finding lines normalised as in [methodology.md](methodology.md#how-parity-is-proven): cobra 3 findings and etcd 44 findings, equal in both tools, 0 differences. Rows 2 and 3 use the same configuration (`bench/usecases/golangci-equal.yml` against `-rules no-init,forbid-call,deny-import`).

Not measured in this pass (the golangci-lint side did not finish inside the time box on the loaded cores; its cold build of these corpora needs many CPU-minutes): row 1 on prometheus and kubernetes (warm and cold), row 1 cold with n=2 only on cobra and etcd, row 2 only the kubernetes `pkg/features` directory, row 3 vxlint side only (the three prometheus merges 097e4784abcf, 930ee31a6ea0 and 4b8e14e6180f, each with 0 new findings; golangci-lint `--new-from-rev` not timed). Row 5 is not equal work: vxc_parser keeps function bodies lazy and go/parser parses them all; the third and fourth lines are the comparable ones. A process-level number includes reading the files and one untimed warm-up pass. Row 4 `kit/load (own cache)` reads its own on-disk index, primed by one earlier run.

Against v0.3.0 (rows 1 and 2): the CPU of the syntax rules is at or below the 10 ms clock on both versions on these corpora, so no change in CPU-s can be shown yet; v0.3.0 has no cache and no `-no-cache` flag. Peak RSS of main is higher (17-23 MB against 11-12 MB). Rerun on a quiet machine with a larger corpus before claiming an improvement.

**Row 1: cobra, cold**

| Tool | n | Wall (s, noisy) | CPU-s | RSS (MB) | CPU-s vs vxc |
|---|---|---|---|---|---|
| vxlint | 2 | 0.12 | 0.03 | 23 | 1.0x (reference) |
| golangci-lint 2.15.0 | 2 | 89.61 | 28.50 | 273 | 1139.8x |

**Row 1: cobra, warm**

| Tool | n | Wall (s, noisy) | CPU-s | RSS (MB) | CPU-s vs vxc |
|---|---|---|---|---|---|
| vxlint | 5 | 0.13 | 0.02 | 23 | 1.0x (reference) |
| vxlint v0.3.0 | 5 | 0.27 | 0.03 | 12 | 1.5x |
| golangci-lint 2.15.0 | 5 | 5.88 | 0.69 | 122 | 34.5x |

**Row 1: etcd, cold**

| Tool | n | Wall (s, noisy) | CPU-s | RSS (MB) | CPU-s vs vxc |
|---|---|---|---|---|---|
| vxlint | 2 | 0.06 | 0.01 | 17 | 1.0x (reference) |
| golangci-lint 2.15.0 | 2 | 270.25 | 103.88 | 279 | >10388x (vxc CPU under 0.015 s: below clock resolution) |

**Row 1: etcd, warm**

| Tool | n | Wall (s, noisy) | CPU-s | RSS (MB) | CPU-s vs vxc |
|---|---|---|---|---|---|
| vxlint v0.3.0 | 5 | 0.07 | 0.01 | 11 | 0.5x |
| vxlint | 5 | 0.08 | 0.02 | 17 | 1.0x (reference) |
| golangci-lint 2.15.0 | 5 | 5.06 | 1.50 | 220 | 75.0x |

**Row 2: kubernetes, inner**

| Tool | n | Wall (s, noisy) | CPU-s | RSS (MB) | CPU-s vs vxc |
|---|---|---|---|---|---|
| vxlint | 5 | 0.05 | 0.00 | 15 | 1.0x (reference) |
| vxlint v0.3.0 | 5 | 0.12 | 0.02 | 11 | >2x (vxc CPU under 0.015 s: below clock resolution) |
| golangci-lint 2.15.0 | 5 | 2.57 | 0.60 | 100 | >60x (vxc CPU under 0.015 s: below clock resolution) |

**Row 3: prometheus-097e4784abcf, new-from-rev**

| Tool | n | Wall (s, noisy) | CPU-s | RSS (MB) | CPU-s vs vxc |
|---|---|---|---|---|---|
| vxlint | 5 | 0.32 | 0.05 | 21 | 1.0x (reference) |

**Row 3: prometheus-4b8e14e6180f, new-from-rev**

| Tool | n | Wall (s, noisy) | CPU-s | RSS (MB) | CPU-s vs vxc |
|---|---|---|---|---|---|
| vxlint | 5 | 0.58 | 0.14 | 31 | 1.0x (reference) |

**Row 3: prometheus-930ee31a6ea0, new-from-rev**

| Tool | n | Wall (s, noisy) | CPU-s | RSS (MB) | CPU-s vs vxc |
|---|---|---|---|---|---|
| vxlint | 5 | 0.29 | 0.05 | 16 | 1.0x (reference) |

**Row 4: cobra, warm**

| Tool | n | Wall (s, noisy) | CPU-s | RSS (MB) | CPU-s vs vxc |
|---|---|---|---|---|---|
| kit/load (own cache) | 5 | 0.49 | 0.03 | 15 | 1.0x (reference) |
| kit/load (no cache) | 5 | 0.96 | 0.12 | 17 | 4.0x |
| go list -e -deps -test -json | 5 | 1.46 | 0.16 | 32 | 5.3x |

**Row 4: etcd, warm**

| Tool | n | Wall (s, noisy) | CPU-s | RSS (MB) | CPU-s vs vxc |
|---|---|---|---|---|---|
| kit/load (own cache) | 5 | 2.59 | 0.19 | 21 | 1.0x (reference) |
| kit/load (no cache) | 5 | 3.78 | 0.49 | 19 | 2.6x |
| go list -e -deps -test -json | 5 | 5.63 | 0.58 | 65 | 3.1x |

**Row 4: kubernetes, warm**

| Tool | n | Wall (s, noisy) | CPU-s | RSS (MB) | CPU-s vs vxc |
|---|---|---|---|---|---|
| kit/load (own cache) | 3 | 7.06 | 1.81 | 53 | 1.0x (reference) |
| kit/load (no cache) | 3 | 8.31 | 1.93 | 51 | 1.1x |
| go list -e -deps -test -json | 3 | 78.64 | 16.03 | 456 | 8.9x |

**Row 4: prometheus, warm**

| Tool | n | Wall (s, noisy) | CPU-s | RSS (MB) | CPU-s vs vxc |
|---|---|---|---|---|---|
| kit/load (own cache) | 5 | 1.17 | 0.28 | 26 | 1.0x (reference) |
| kit/load (no cache) | 5 | 5.81 | 1.28 | 31 | 4.6x |
| go list -e -deps -test -json | 5 | 11.40 | 2.65 | 163 | 9.5x |

**Row 5: cobra, warm**

| Tool | n | Wall (s, noisy) | CPU-s | RSS (MB) | CPU-s vs vxc |
|---|---|---|---|---|---|
| vxc_parser (lazy bodies) | 5 | 0.16 | 0.02 | 15 | 1.0x (reference) |
| vxc_parser + go/ast converter | 5 | 0.14 | 0.03 | 16 | 1.5x |
| shallow + go/parser (vxlint today) | 5 | 0.21 | 0.04 | 18 | 2.0x |
| go/parser (all bodies) | 5 | 0.23 | 0.05 | 17 | 2.5x |

**Row 5: etcd, warm**

| Tool | n | Wall (s, noisy) | CPU-s | RSS (MB) | CPU-s vs vxc |
|---|---|---|---|---|---|
| vxc_parser (lazy bodies) | 5 | 0.49 | 0.13 | 28 | 1.0x (reference) |
| vxc_parser + go/ast converter | 5 | 0.70 | 0.18 | 38 | 1.4x |
| shallow + go/parser (vxlint today) | 5 | 0.83 | 0.26 | 41 | 2.0x |
| go/parser (all bodies) | 5 | 1.13 | 0.36 | 44 | 2.8x |

**Row 5: kubernetes, warm**

| Tool | n | Wall (s, noisy) | CPU-s | RSS (MB) | CPU-s vs vxc |
|---|---|---|---|---|---|
| vxc_parser (lazy bodies) | 4 | 8.18 | 2.41 | 365 | 1.0x (reference) |
| vxc_parser + go/ast converter | 4 | 10.38 | 3.20 | 558 | 1.3x |
| shallow + go/parser (vxlint today) | 4 | 15.32 | 4.94 | 559 | 2.1x |
| go/parser (all bodies) | 4 | 20.72 | 6.10 | 559 | 2.5x |

**Row 5: prometheus, warm**

| Tool | n | Wall (s, noisy) | CPU-s | RSS (MB) | CPU-s vs vxc |
|---|---|---|---|---|---|
| vxc_parser (lazy bodies) | 5 | 0.68 | 0.19 | 42 | 1.0x (reference) |
| vxc_parser + go/ast converter | 5 | 0.80 | 0.25 | 52 | 1.3x |
| shallow + go/parser (vxlint today) | 5 | 1.18 | 0.43 | 62 | 2.3x |
| go/parser (all bodies) | 5 | 1.81 | 0.61 | 66 | 3.2x |

## Verdicts

One line per vxc tool and peer doing the same work: whether the result is the same, then the ratios of the peer over vxc (time, CPU time, peak memory) as the range over the measured corpora. A ratio appears only where the same result was proven before timing; `pending` and `partial` rows carry none. Generated by `node docs/benchmarks/src/verdicts.mjs` from `history.jsonl`, the parity data and `src/verdict-spec.json`; the targets and their reasons are in [methodology.md](methodology.md#verdict-targets).

| Tool | Peer | Same result | Warm | Cold | CPU | Memory | Cost per 1,000 PRs | Target | Status |
|---|---|---|---|---|---|---|---|---|---|
| vxlint | golangci-lint 2.15.0 | yes, 5 corpora | 14.1-27.8x | 362-1,962x | 29.1-67.5x | 8.4-19.2x | not priced yet | warm >= 30x: not met, 23.3x, gap 1.3x; cold >= 100x: met; cpu >= 30x: not met, 29.1x, gap 1.0x | measured |
| vxfmt | golangci-lint fmt 2.15.0 | yes, 5 corpora | 4.8-15.8x | 4.8-13.2x | 1.8-5.0x | 0.4-2.0x | not priced yet | rerun >= 10x: not met, 4.7x, gap 2.1x; cold >= 3x: met | measured |
| kit/load | go list (all fields) 1.27.3, 1.27.4 | yes, 5 corpora | 1.6-12.3x |  | 1.5-8.2x | 2.2-10.2x | not priced yet | warm >= 5x: met | measured |
| vxfmt | goimports 0.53.0 | yes, 5 corpora | 2.9-10.7x | 3.0-6.2x | 2.0-5.1x | 0.2-1.1x | not priced yet | none set | measured |
| kit/load | go list 1.27.3, 1.27.4 | yes, 5 corpora | 1.7-6.4x | 1.2-5.2x | 2.0-4.7x | 1.8-5.5x | not priced yet | warm >= 5x: met | measured |
| vxfmt | gci 0.14.0 | yes, 5 corpora | 1.1-1.7x |  | 1.2-1.7x | 0.9-3.1x | not priced yet | none set | measured |
| vxfmt | gofmt 1.27.3 | yes, 5 corpora | 1.3-1.5x | 1.0-1.8x | 1.2-1.4x | 0.4-1.2x | not priced yet | none set | measured |
| vxfmt | gofumpt 0.12.0 | yes, 5 corpora | 0.8-1.4x |  | 0.7-1.2x | 0.5-2.1x | not priced yet | none set | measured |
| vxc_parser | go/parser | yes, 6 corpora |  |  |  |  | not priced yet | none set | partial |
| vxlint | revive | not proven |  |  |  |  | not priced yet | none set | pending |
| vxlint | staticcheck | not proven |  |  |  |  | not priced yet | none set | pending |
| vxlint typed tier | staticcheck | not proven |  |  |  |  | not priced yet | warm >= 5x (blocker): unmeasured; ram >= 1x (blocker): unmeasured | pending |
| vxlint typed tier | go vet | not proven |  |  |  |  | not priced yet | none set | pending |
| vxlint typed tier | golangci-lint | not proven |  |  |  |  | not priced yet | none set | pending |
| vxtest | go test | not proven |  |  |  |  | not priced yet | roadmap | pending |
| vxtest | gotestsum | not proven |  |  |  |  | not priced yet | none set | pending |
| vxtest | gta | not proven |  |  |  |  | not priced yet | none set | pending |

**vxlint vs golangci-lint.** Does the same work as golangci-lint (no-init, forbid-call, deny-import against gochecknoinits, forbidigo, depguard with the same settings) with the same result on kubernetes, hugo, prometheus, etcd, cobra; 14.1-27.8x faster warm, 362-1,962x cold, 29.1-67.5x less CPU, 8.4-19.2x less memory. More: No package loading and no build cache: a cold run costs what a warm run costs; Config migration from other linters. Less: Typed rules (go/types); SSA and data-flow rules; Runs existing go/analysis analyzers; Result cache; Autofix; Only new issues since a revision; Eight ported rules against more than a hundred linters.

**vxfmt vs golangci-lint fmt.** Does the same work as golangci-lint fmt (the gofmt, gofumpt, goimports and gci chain in golangci-lint's order, byte-identical output) with the same result on cobra, etcd, prometheus, hugo, kubernetes; 4.8-15.8x faster warm, 4.8-13.2x cold, 1.8-5.0x less CPU, 0.4-2.0x less memory. More: Cache of unchanged files; -r rewrite rules. Less: Long-line shortening; Missing-import resolution.

**kit/load vs go list (all fields).** Does the same work as go list (all fields) (go list -e -deps -test -json with every field, which a tool decoding the whole output pays; kit/load without its cache) with the same result on cobra, etcd, prometheus, hugo, kubernetes; 1.6-12.3x faster warm, 1.5-8.2x less CPU, 2.2-10.2x less memory. More: Lists packages without running the go command. Less: Only the loader fields: no compiled files, export data or staleness.

**vxfmt vs goimports.** Does the same work as goimports (goimports on every file, byte-identical output) with the same result on cobra, etcd, prometheus, hugo, kubernetes; 2.9-10.7x faster warm, 3.0-6.2x cold, 2.0-5.1x less CPU, 0.2-1.1x less memory. More: Cache of unchanged files; Stricter style rules. Less: Missing-import resolution.

**kit/load vs go list.** Does the same work as go list (go list -e -deps -test with the loader fields, the same package set and fields) with the same result on cobra, etcd, prometheus, hugo, kubernetes; 1.7-6.4x faster warm, 1.2-5.2x cold, 2.0-4.7x less CPU, 1.8-5.5x less memory. More: On-disk index cache of its own, kept apart from GOCACHE; Lists packages without running the go command. Less: Only the loader fields: no compiled files, export data or staleness.

**vxfmt vs gci.** Does the same work as gci (gci with the same sections on every file, byte-identical output) with the same result on cobra, etcd, prometheus, hugo, kubernetes; 1.1-1.7x faster warm, 1.2-1.7x less CPU, 0.9-3.1x less memory. More: Cache of unchanged files; Stricter style rules; -r rewrite rules.

**vxfmt vs gofmt.** Does the same work as gofmt (gofmt -s on every file, byte-identical output) with the same result on cobra, etcd, prometheus, hugo, kubernetes; 1.3-1.5x faster warm, 1.0-1.8x cold, 1.2-1.4x less CPU, 0.4-1.2x less memory. More: Cache of unchanged files; Bounded per-file parallelism; Import grouping and sorting.

**vxfmt vs gofumpt.** Does the same work as gofumpt (gofumpt on every file, byte-identical output) with the same result on cobra, etcd, prometheus, hugo, kubernetes; 0.8-1.4x faster warm, 0.7-1.2x less CPU, 0.5-2.1x less memory. More: Cache of unchanged files; Import grouping and sorting; -r rewrite rules.

**vxc_parser vs go/parser.** Same result proven (a go/ast tree of every file; go/parser parses every body and vxc_parser keeps bodies lazy, so no equal-work timing exists yet); not timed as equal work yet. More: Lazy function bodies; Flat node store with generated accessors and visitors. Less: Function bodies are not parsed into the store yet; No public API.

CPU ratios below 0.05 s of vxc CPU time are coarse: the clock that records them ticks at 10 ms. Cost stays empty until the use-case economics are merged.

## Measurement backlog

Generated with the verdicts: every measured pair whose CPU time, peak memory or p-value was not recorded, and every verdict still without timing.

| Pair | Corpus | Scenario | Missing |
|---|---|---|---|
| vxlint vs golangci-lint | cobra | warm | p_value |
| vxlint vs golangci-lint | cobra | warm | cpu_s resolution: 0.0235 s is under 0.05 s, CPU ratio is coarse |
| vxlint vs golangci-lint | etcd | warm | p_value |
| vxlint vs golangci-lint | etcd | warm | cpu_s resolution: 0.0221 s is under 0.05 s, CPU ratio is coarse |
| vxlint vs golangci-lint | prometheus | warm | p_value |
| vxlint vs revive | all | all | parity proof and timing |
| vxlint vs staticcheck | all | all | parity proof and timing |
| vxlint typed tier vs staticcheck | all | all | parity proof and timing |
| vxlint typed tier vs go vet | all | all | parity proof and timing |
| vxlint typed tier vs golangci-lint | all | all | parity proof and timing |
| kit/load vs go list | cobra | warm | p_value |
| kit/load vs go list | cobra | cold | p_value |
| kit/load vs go list | cobra | warm | cpu_s resolution: 0.0382 s is under 0.05 s, CPU ratio is coarse |
| kit/load vs go list | etcd | warm | p_value |
| kit/load vs go list | etcd | cold | p_value |
| kit/load vs go list | prometheus | warm | p_value |
| kit/load vs go list | prometheus | cold | p_value |
| kit/load vs go list | hugo | warm | p_value |
| kit/load vs go list | hugo | cold | p_value |
| kit/load vs go list | kubernetes | warm | p_value |
| kit/load vs go list | kubernetes | cold | p_value |
| kit/load vs go list (all fields) | cobra | warm | p_value |
| kit/load vs go list (all fields) | etcd | warm | p_value |
| kit/load vs go list (all fields) | prometheus | warm | p_value |
| kit/load vs go list (all fields) | hugo | warm | p_value |
| kit/load vs go list (all fields) | kubernetes | warm | p_value |
| vxc_parser vs go/parser | all | all | timing of the proven equal work |
| vxtest vs go test | all | all | parity proof and timing |
| vxtest vs gotestsum | all | all | parity proof and timing |
| vxtest vs gta | all | all | parity proof and timing |
| vxc_parser vs shallow parse | prometheus | warm | cpu_s |
| vxc_parser+goast vs shallow parse | prometheus | warm | cpu_s |
| go/parser vs shallow parse | prometheus | warm | cpu_s |
| vxc_parser vs shallow parse | kubernetes | warm | cpu_s |
| vxc_parser+goast vs shallow parse | kubernetes | warm | cpu_s |
| go/parser vs shallow parse | kubernetes | warm | cpu_s |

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

## vxlint performance round 3: the oxlint steal list

Items from oxc's linter (research-harness `studies/go-versatile-lint/notes/oxlint-internals.md` and `vxlint-steal-list.md`). Preliminary: one CPU (`CPUQuota=100%`, cores 14-15, `nice 19`) on a loaded machine, so instructions (`perf stat -e instructions:u`, 5 runs, prometheus, `-no-cache -typed none -workers 1`) are the stable metric; `BenchmarkStorePass` (10 runs, benchstat) is the in-process check. Findings: 150 outputs (cobra, etcd, hugo, prometheus, kubernetes; 10 rule selections; text, json, text `-full-parse`) byte-identical to main, stderr and exit codes included.

| Tactic | Result |
|---|---|
| `-timings`: calls and time per rule and per phase (load, parse, check-bodies, parse-bodies), off by default | kept: instructions 2.039G to 2.032G with the flag off (within noise), `BenchmarkStorePass` 14.55 to 14.61 ms (p=0.53, no change) |
| `Tree.Generated` reads comment bytes, no string copy per comment (it runs once per rule per file) | kept: instructions 2.032G to 2.009G (-1.1 percent), cycles 853M to 840M, allocations per `BenchmarkStorePass` -1.4 percent |

What `-timings` shows on kubernetes (one worker): load 94 ms, parse-bodies 92 ms (824 files), doc-comment 61 ms, clock-seam 54 ms over 471,624 node visits, check-bodies 38 ms, adr-ref 30 ms; the other rules under 15 ms each.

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

## vxfmt against its peers

vxfmt and each peer format the same files with the same settings and report the same set of unformatted files (`equal.sh`: the lists are identical on cobra, etcd, prometheus and hugo; on kubernetes the golangci-lint profile reports 4,645 files for vxfmt against 4,641 for golangci-lint fmt, the 4 extra files import `crypto/mldsa`, which the vxfmt 0.1.0 binary of the first rows put outside the standard section as standalone gci does; checked on the 4 files, vxfmt 0.1.1-dev and golangci-lint fmt both report none, so the other 24 pairs and this one are equal work). Each side gets the explicit file list of golangci-lint's own selection, in list mode (`-l`, `golangci-lint fmt --diff`), four threads (`GOMAXPROCS=4`). Profiles: `gofmt` (no `-s`), `gofumpt`, `goimports`, `gci` (default sections), and `all`, the four in golangci-lint's order against `golangci-lint fmt`. Session `vxfmt-v1-2026-11-22`; `vxbench compare`, interleaved, 3 to 10 runs by cost (3 or 5 on kubernetes and on the slow profiles), cores 4-7 and 12-15, 8 GB. Peers: gofmt Go 1.27.3, gofumpt v0.12.0, goimports x/tools v0.53.0, gci v0.14.0, golangci-lint 2.15.0.

- Warm: peer with its build and linter caches warm; vxfmt with `-no-cache`, so every file is formatted.
- Cold: the peer's caches and vxfmt's cache directory removed before every run (measured for gofmt, goimports and the all profile).
- No-change rerun: vxfmt with its cache of files known to be formatted, filled by a first run; the peer has no such cache and does all the work again. A file that is not formatted is never in the cache, so on a corpus with many of them (gofumpt and gci on kubernetes, the all profile on etcd and kubernetes) the rerun still formats those files every time.

The machine was shared with other sessions' builds and test runs (load average 22 to 57 on 16 threads) while this ran, which slows both sides; the p-value is the Mann-Whitney test of `vxbench compare` on the wall times, and three runs cannot go below p = 0.1. vxfmt was 0.1.0 (8bb9c4f) for the first rows and 0.1.1-dev (gci takes the toolchain's standard packages) from the 07:55 swap on; `history.jsonl` records the version per row. Where vxfmt is slower than the peer (gofumpt on kubernetes warm, 0.8x) the table shows it.


### Warm

| Corpus | Profile | Peer | Peer s | vxfmt s | Peer over vxfmt | Peer CPU s | vxfmt CPU s | Peer RSS MB | vxfmt RSS MB | runs | p |
|---|---|---|---|---|---|---|---|---|---|---|---|
| cobra | gofmt | gofmt | 0.069 | 0.055 | 1.2 | 0.09 | 0.07 | 12 | 21 | 10 | 0.009 |
| cobra | gofumpt | gofumpt | 0.185 | 0.158 | 1.2 | 0.13 | 0.17 | 14 | 27 | 10 | 0.631 |
| cobra | goimports | goimports | 0.285 | 0.100 | 2.9 | 0.22 | 0.11 | 16 | 26 | 5 | 0.008 |
| cobra | gci | gci | 0.062 | 0.044 | 1.4 | 0.11 | 0.06 | 21 | 24 | 10 | < 0.001 |
| cobra | all | golangci-lint | 1.736 | 0.362 | 4.8 | 0.94 | 0.36 | 72 | 46 | 5 | 0.008 |
| etcd | gofmt | gofmt | 0.906 | 0.595 | 1.5 | 1.20 | 0.92 | 55 | 53 | 10 | 0.063 |
| etcd | gofumpt | gofumpt | 0.505 | 0.417 | 1.2 | 1.53 | 1.32 | 64 | 53 | 10 | 0.143 |
| etcd | goimports | goimports | 8.181 | 0.764 | 10.7 | 7.92 | 1.57 | 69 | 66 | 5 | 0.008 |
| etcd | gci | gci | 0.275 | 0.240 | 1.1 | 0.98 | 0.83 | 64 | 56 | 10 | < 0.001 |
| etcd | all | golangci-lint | 21.063 | 2.678 | 7.9 | 18.99 | 5.21 | 118 | 67 | 5 | 0.008 |
| prometheus | gofmt | gofmt | 0.560 | 0.406 | 1.4 | 1.99 | 1.46 | 67 | 61 | 10 | < 0.001 |
| prometheus | gofumpt | gofumpt | 1.266 | 1.028 | 1.2 | 3.17 | 2.61 | 86 | 67 | 10 | 0.165 |
| prometheus | goimports | goimports | 6.577 | 0.797 | 8.3 | 5.59 | 2.38 | 24 | 76 | 5 | 0.008 |
| prometheus | gci | gci | 1.193 | 0.970 | 1.2 | 3.20 | 2.76 | 104 | 70 | 10 | 0.019 |
| prometheus | all | golangci-lint | 14.332 | 2.377 | 6.0 | 15.65 | 8.80 | 85 | 100 | 5 | 0.008 |
| hugo | gofmt | gofmt | 0.252 | 0.195 | 1.3 | 0.86 | 0.65 | 42 | 34 | 10 | < 0.001 |
| hugo | gofumpt | gofumpt | 0.558 | 0.388 | 1.4 | 1.33 | 1.12 | 77 | 37 | 10 | 0.123 |
| hugo | goimports | goimports | 3.226 | 0.579 | 5.6 | 2.50 | 1.08 | 21 | 67 | 5 | 0.008 |
| hugo | gci | gci | 1.145 | 0.686 | 1.7 | 1.45 | 1.02 | 50 | 44 | 10 | < 0.001 |
| hugo | all | golangci-lint | 13.175 | 0.835 | 15.8 | 14.40 | 2.86 | 123 | 63 | 5 | 0.008 |
| kubernetes | gofmt | gofmt | 7.336 | 4.877 | 1.5 | 22.87 | 18.29 | 90 | 242 | 5 | 0.008 |
| kubernetes | gofumpt | gofumpt | 10.467 | 13.410 | 0.8 | 29.51 | 41.57 | 125 | 248 | 5 | 0.095 |
| kubernetes | goimports | goimports | 63.024 | 9.184 | 6.9 | 56.88 | 27.82 | 92 | 381 | 3 | 0.100 |
| kubernetes | gci | gci | 14.314 | 13.464 | 1.1 | 33.13 | 26.10 | 810 | 257 | 5 | 0.421 |
| kubernetes | all | golangci-lint | 207.007 | 28.322 | 7.3 | 233.31 | 103.18 | 165 | 447 | 3 | 0.100 |

### Cold

| Corpus | Profile | Peer | Peer s | vxfmt s | Peer over vxfmt | Peer CPU s | vxfmt CPU s | Peer RSS MB | vxfmt RSS MB | runs | p |
|---|---|---|---|---|---|---|---|---|---|---|---|
| cobra | gofmt | gofmt | 0.071 | 0.057 | 1.2 | 0.09 | 0.07 | 13 | 22 | 5 | 0.056 |
| cobra | goimports | goimports | 0.177 | 0.059 | 3.0 | 0.17 | 0.10 | 14 | 26 | 3 | 0.400 |
| cobra | all | golangci-lint | 1.781 | 0.372 | 4.8 | 0.94 | 0.38 | 72 | 48 | 3 | 0.100 |
| etcd | gofmt | gofmt | 0.908 | 0.515 | 1.8 | 1.24 | 0.95 | 50 | 54 | 5 | 0.032 |
| etcd | goimports | goimports | 2.657 | 0.427 | 6.2 | 6.16 | 1.46 | 63 | 57 | 3 | 0.100 |
| etcd | all | golangci-lint | 14.889 | 1.469 | 10.1 | 17.19 | 4.82 | 117 | 58 | 3 | 0.100 |
| prometheus | gofmt | gofmt | 0.764 | 0.736 | 1.0 | 2.31 | 1.92 | 78 | 64 | 5 | 0.421 |
| prometheus | goimports | goimports | 7.551 | 1.310 | 5.8 | 6.38 | 2.61 | 25 | 89 | 3 | 0.100 |
| prometheus | all | golangci-lint | 20.284 | 3.844 | 5.3 | 16.19 | 10.33 | 87 | 98 | 3 | 0.100 |
| hugo | gofmt | gofmt | 0.677 | 0.484 | 1.4 | 1.08 | 0.82 | 45 | 37 | 5 | 0.032 |
| hugo | goimports | goimports | 1.363 | 0.272 | 5.0 | 1.55 | 0.92 | 20 | 68 | 3 | 0.100 |
| hugo | all | golangci-lint | 12.857 | 0.972 | 13.2 | 14.46 | 3.04 | 132 | 66 | 3 | 0.100 |
| kubernetes | gofmt | gofmt | 10.648 | 6.359 | 1.7 | 24.83 | 19.95 | 96 | 237 | 3 | 0.400 |
| kubernetes | goimports | goimports | 85.373 | 18.445 | 4.6 | 69.82 | 34.50 | 85 | 477 | 3 | 0.100 |
| kubernetes | all | golangci-lint | 204.638 | 28.261 | 7.2 | 229.30 | 103.54 | 163 | 490 | 3 | 0.100 |

### No-change rerun (vxfmt cache against the peer, which has none)

| Corpus | Profile | Peer | Peer s | vxfmt s | Peer over vxfmt | Peer CPU s | vxfmt CPU s | Peer RSS MB | vxfmt RSS MB | runs | p |
|---|---|---|---|---|---|---|---|---|---|---|---|
| cobra | gofmt | gofmt | 0.069 | 0.029 | 2.4 | 0.09 | 0.01 | 11 | 11 | 10 | < 0.001 |
| cobra | gofumpt | gofumpt | 0.152 | 0.159 | 1.0 | 0.13 | 0.14 | 13 | 26 | 10 | 0.971 |
| cobra | goimports | goimports | 0.259 | 0.040 | 6.5 | 0.21 | 0.02 | 15 | 11 | 5 | 0.008 |
| cobra | gci | gci | 0.056 | 0.023 | 2.5 | 0.11 | 0.01 | 19 | 11 | 10 | < 0.001 |
| cobra | all | golangci-lint | 1.695 | 0.360 | 4.7 | 0.94 | 0.30 | 71 | 41 | 5 | 0.008 |
| etcd | gofmt | gofmt | 1.093 | 0.075 | 14.7 | 1.22 | 0.03 | 58 | 14 | 10 | < 0.001 |
| etcd | gofumpt | gofumpt | 1.295 | 0.333 | 3.9 | 1.64 | 0.36 | 70 | 50 | 10 | < 0.001 |
| etcd | goimports | goimports | 2.854 | 0.069 | 41.2 | 6.39 | 0.08 | 64 | 26 | 5 | 0.008 |
| etcd | gci | gci | 0.373 | 0.259 | 1.4 | 1.29 | 0.83 | 55 | 42 | 10 | 0.001 |
| etcd | all | golangci-lint | 23.130 | 2.113 | 10.9 | 18.81 | 4.75 | 118 | 67 | 5 | 0.008 |
| prometheus | gofmt | gofmt | 0.756 | 0.037 | 20.5 | 2.27 | 0.02 | 73 | 13 | 10 | < 0.001 |
| prometheus | gofumpt | gofumpt | 1.804 | 0.201 | 9.0 | 3.26 | 0.24 | 79 | 32 | 10 | < 0.001 |
| prometheus | goimports | goimports | 7.276 | 0.136 | 53.5 | 6.26 | 0.07 | 26 | 21 | 5 | 0.008 |
| prometheus | gci | gci | 1.604 | 1.192 | 1.3 | 3.32 | 2.48 | 114 | 85 | 10 | 0.052 |
| prometheus | all | golangci-lint | 24.160 | 2.632 | 9.2 | 20.23 | 9.25 | 86 | 100 | 5 | 0.008 |
| hugo | gofmt | gofmt | 0.520 | 0.042 | 12.3 | 1.03 | 0.03 | 38 | 14 | 10 | < 0.001 |
| hugo | gofumpt | gofumpt | 0.897 | 0.182 | 4.9 | 1.47 | 0.26 | 63 | 32 | 10 | < 0.001 |
| hugo | goimports | goimports | 1.635 | 0.047 | 34.7 | 1.71 | 0.05 | 21 | 21 | 5 | 0.008 |
| hugo | gci | gci | 0.377 | 0.152 | 2.5 | 1.24 | 0.44 | 49 | 38 | 10 | < 0.001 |
| hugo | all | golangci-lint | 13.531 | 0.809 | 16.7 | 15.26 | 2.18 | 127 | 63 | 5 | 0.008 |
| kubernetes | gofmt | gofmt | 6.736 | 0.127 | 53.0 | 21.93 | 0.15 | 95 | 30 | 5 | 0.016 |
| kubernetes | gofumpt | gofumpt | 12.771 | 10.395 | 1.2 | 30.77 | 31.81 | 124 | 252 | 5 | 0.548 |
| kubernetes | goimports | goimports | 73.903 | 4.430 | 16.7 | 63.70 | 6.01 | 90 | 405 | 3 | 0.100 |
| kubernetes | gci | gci | 15.094 | 7.003 | 2.2 | 32.13 | 14.54 | 740 | 238 | 5 | 0.008 |
| kubernetes | all | golangci-lint | 246.260 | 28.506 | 8.6 | 233.87 | 90.60 | 163 | 410 | 3 | 0.100 |

The ratios, CPU time and peak memory of the same pairs, as ranges over the five corpora, are in the Verdicts table. Peak memory is where vxfmt loses on the largest corpora (kubernetes: 237 to 490 MB against 85 to 165 MB for the peers); the cause is not profiled yet.

## vxfmt token check (kubernetes)

Layer 1 of the [printer ADR](../vxfmt-printer.md): `-token-check` proves an already formatted file with vxc_parser and `vxc_printer` (a port of go/printer to the node store) before the go/parser and go/printer pipeline runs. Gofmt profile only. Preliminary numbers: kubernetes 43cbb94ee84, `vxfmt -no-config -no-cache -l -workers 1 .` (gofmt `-s`; 13,927 files walked, 3,912 generated ones skipped by `exclusions.generated: lax`, 4 listed), `perf stat -e instructions:u,task-clock`, one CPU (`CPUQuota=100%`, cores 14-15, `nice 19`) on a shared machine, three runs each. Session `vxfmt-printer-2026-11-22`.

| | Instructions | CPU s | Listed files |
|---|---|---|---|
| Before (go/parser and go/printer for every file) | 89.9-90.2 G | 8.30-8.59 | 4 |
| After (`-token-check`) | 49.9-50.0 G | 4.80-4.85 | 4, the same list |

Correctness, all byte for byte:

| Check | Result |
|---|---|
| `vxc_printer` against go/printer (`gofmt.Config`), every file that go/parser accepts, formatted or not | cobra 36/36, etcd 1,107/1,107, prometheus 768/768, hugo 913/913, kubernetes 18,371/18,371, `GOROOT/src` 8,042/8,042 |
| Files the check calls formatted that gofmt `-s` (or plain gofmt) would change | 0 on the five corpora and `GOROOT/src` |
| Share of gofmt-clean files the check proves | cobra, etcd, prometheus, hugo 100%; kubernetes 18,197 of 18,219; `GOROOT/src` 7,791 of 7,792 |
| `FuzzGofmtClean` (a "formatted" verdict must equal gofmt's output, with and without `-s`) | 1,208,910 executions in 8 minutes, no failure |

The cut is smaller than the ADR's budget (400 instructions per token for a proved file): the check runs a full printer port, `text/tabwriter` and a subtree print per measured size, so it is layer 2's printer used as a proof. The remaining cost and the next steps are in the ADR's order of work.

## vxfmt cost breakdown (kubernetes)

Where a vxfmt run spends its time, per profile, and what the dev loop costs. kubernetes 43cbb94ee84: 13,927 files, 151.6 MB, 4.22 M lines, 23.27 M tokens (go/scanner, comments included). Cold means `-no-cache -l`, the explicit file list of the golangci-lint selection, `GOMAXPROCS=4`, cores 12-15, `CPUQuota=200%`, `nice 19`, binary built from main at a59a5d7 plus a CPU profile switch that is not in the repository; instructions from `perf stat`, CPU seconds and peak RSS from getrusage. The machine was shared (load average 35 on 16 threads), so wall times are not comparable between rows and are given only as ranges; instructions and CPU seconds are. One run per cell. Session `vxfmt-breakdown-2026-11-22`.

### Instructions per profile

| Profile | Instructions | CPU s | Peak RSS MB | Instructions per token |
|---|---|---|---|---|
| gofmt | 123.0 G | 15.0 | 73 | 5,290 |
| gofumpt | 379.2 G | 40.6 | 74 | 16,300 |
| gci | 159.6 G | 17.6 | 74 | 6,860 |
| goimports | 167.5 G | 20.4 | 152 | 7,200 |
| golines | 873.4 G | 98.5 | 79 | 37,530 |
| all (gofmt, gofumpt, goimports, gci) | 771.1 G | 85.2 | 146 | 33,140 |

The gofumpt row was 165.5 G in a separate change and is 379.2 G on main at a59a5d7 minus the fix below: commit 19ed5a6 (gofumpt runs to a fixed point, correct for gofumpt issue 365) took the printed fast path away from gofumpt-only, so each of the 3,118 unformatted files was parsed, rewritten and printed again in the chain. Built from the parent of 19ed5a6 the same run is 162.4 G, 15.3 CPU s.

### Phase breakdown

CPU seconds in the pprof profile of each run, cumulative (a stage includes what it calls, so rows overlap: golines and gci run their own parse and print inside their rows). Percent of the profile total.

| Stage | gofmt | gofumpt | gci | goimports | golines | all |
|---|---|---|---|---|---|---|
| Profile total | 14.5 s | 40.2 s | 17.4 s | 19.7 s | 97.4 s | 84.6 s |
| Read | 0.7 (5%) | 0.3 (1%) | 0.3 (2%) | 0.7 (4%) | 0.8 (1%) | 0.9 (1%) |
| go/parser | 2.3 (16%) | 6.3 (16%) | 5.1 (29%) | 5.9 (30%) | 19.4 (20%) | 19.4 (23%) |
| vxc_parser to go/ast conversion | 0 (not used) | 0 | 0 | 0 | 0 | 0 |
| go/printer | 10.3 (71%) | 23.4 (58%) | 10.0 (57%) | 9.3 (47%) | 50.9 (52%) | 49.8 (59%) |
| gofmt -s simplify | below 0.2 | | | | below 0.2 | 0.5 (1%) |
| gofumpt rewrite | | 8.5 (21%) | | | | 6.9 (8%) |
| gci | | | 7.1 (41%) | | | 6.8 (8%) |
| goimports (Clean, Process, index and resolve) | | | | 6.2 (31%) | | 8.2 (10%) |
| golines (Process) | | | | | 79.0 (81%) | |
| GC (background mark, assist, sweep) | 0.6 (4%) | 2.1 (5%) | 0.9 (5%) | 0.7 (4%) | 9.0 (9%) | 3.4 (4%) |
| Diff and cache | not run (`-l`, `-no-cache`) | | | | | |

Reading the table: `go/printer` is the largest stage in every profile (47-71%), `go/parser` second (16-30%), and the rewrites are small (gofumpt 21%, gci and goimports a share of their own profile). Inside `go/printer`, `nodeSize` is 31% of the gofumpt profile (it prints subtrees to measure them). The gofmt profile prints every file to learn that it equals its source: 13,923 of 13,927 are already formatted. vxfmt does not use vxc_parser yet, so the conversion stage is zero; the design that does is [vxfmt-printer.md](../vxfmt-printer.md).

### Parsers on the same files

All 13,927 files, one pass each, instructions from `perf stat` of a test binary, with the file read included (1.04 G):

| Stage | Instructions | Per token (read removed) |
|---|---|---|
| Read | 1.04 G | |
| go/scanner, comments kept | 11.86 G | 465 |
| go/parser (comments, no object resolution) | 31.31 G | 1,300 |
| vxc_parser, every body parsed | 12.95 G | 510 |
| vxc_parser and the go/ast converter | 21.92 G | 900 |

### Fixed point of gofumpt

| Step | gofumpt profile instructions | CPU s |
|---|---|---|
| Before 19ed5a6 (one pass, not idempotent) | 162.4 G | 15.3 |
| main (fixed point, parse twice more) | 374.8 G | 35.2 |
| a separate change: the fast path's pass is the first pass of the fixed point | 269.5 G | 25.4 |

Byte-identical to main by the hash of `-d` on cobra, etcd, prometheus, hugo, kubernetes and GOROOT/src; `FuzzPipeline` 90 s, 190,738 executions. Parity against the fixed point: since a separate change `mise run fmt-parity` runs the standalone gofumpt v0.12.0 until it lists nothing (at most three passes); profile `gofumpt`, inputs as they are, 0 differing files on cobra (36 files, 9 changed by the reference), etcd (1,096, 22), prometheus (768, 1), hugo (913, 43), kubernetes (13,936, 2,729) and the breaking suite (13, 10). The 270 G is the floor of the fixed point (two passes per unformatted file); lower needs the printer of the ADR.

### Dev loop (cache on, kubernetes)

The cache is filled by one run, then: no-change rerun (nothing touched), and a one-file edit (`pkg/kubelet/kubelet.go`, a blank line and a comment appended, formatted code). CPU ms is the process's user plus system time; wall ms is a range over the runs on a loaded machine. "Before" is main at 19ed5a6 and later; "after" adds a separate change (the cache also records files the configuration changes, used by listing runs `-l` and `-check`, which answer from it without reading the file).

| Profile | Files the profile changes | No-change rerun before, CPU | No-change rerun after, CPU | After, wall | One-file edit after, CPU | After, wall |
|---|---|---|---|---|---|---|
| gofmt | 4 | 116 ms | 102-109 ms | 164-235 ms | 134-136 ms | 237-294 ms |
| gofumpt | 3,118 | 32.0-33.7 s | 149-158 ms | 255-350 ms | 525-536 ms | 1.1 s |
| goimports | 263 | 4.2-4.6 s | 126-134 ms | 228-340 ms | 493-530 ms | 0.8-1.4 s |
| gci | 2,774 | 9.7-10.4 s | 148-182 ms | 223-362 ms | 304-309 ms | 0.5-0.6 s |
| golines | 9,052 | 93.5-94.3 s | 188-201 ms | 394-487 ms | 1.56-1.59 s | 3.4-3.9 s |
| all | 4,641 | 73.0-75.4 s | 173-182 ms | 376-582 ms | 1.79-1.87 s | 3.1-3.8 s |

Before a separate change a file the profile changes was never cached, so on kubernetes every rerun of gofumpt, gci, goimports, golines and `all` formatted the same thousands of files again; the gofmt profile (4 files) was already at the floor. The floor is 100-200 ms CPU: stat of 13,927 files, the cache load and the module scan. The one-file edit costs more than the floor for goimports, gci, golines and `all` because their result reads the sibling files, so every file of the edited directory is formatted again (15 to 39 files in `pkg/kubelet`). Same measurement before, one-file edit with formatted code: gofmt 130-140 ms CPU, goimports 4.3-4.7 s.

### What this says

- The cost is the printer: 47-71% of every profile, then the parser (16-30%). The rewrites are secondary.
- The dev loop was dominated by files that stay unformatted, not by the formatters; a negative cache removed 99% of it.
- Printing every file to prove it equals its source is the structural waste of the gofmt profile (99.97% of kubernetes is already formatted).

## Market use cases and savings

The equal-work pair of the benchmarks (vxlint `no-init`, `forbid-call`, `deny-import` against golangci-lint 2.15.0 with only `gochecknoinits`, `forbidigo`, `depguard`) timed where a company pays for linting, by the scripts of `bench/usecases/` and the procedure of [methodology.md](methodology.md#market-use-cases). Lint stage only: checkout, module download, build and tests are outside every number. Session `usecases-2026-11-22`; the machine was shared with other sessions' builds and fuzzers (load average 39 to 58 on 16 threads), which slows both sides. A cell marked pending is not measured yet; vxfmt and vxtest do not ship yet, so their vxc side is empty.

### Measured

| Use case | Corpus, scope | golangci-lint | vxlint | Ratio |
|---|---|---|---|---|
| 1. Inner loop, 1-file edit (PR merge `112c4b98a8b`, `pkg/features`), caches warm, 1 finding in both | kubernetes `43cbb94ee` | 0.955 s (0.751), 1.75 s CPU, 111 MB | 0.031 s (0.024), 0.02 s CPU, 14 MB | 30.6x wall, 95% CI [28.1, 32.8], p < 0.001; 88.3x CPU |
| 1. Inner loop, 10-file edit (PR merge `5ea8f9b0cf0`, 3 directories), caches warm, 56 findings in both | kubernetes `43cbb94ee` | 9.53 s, 25.4 s CPU, 2,075 MB | 0.105 s, 0.14 s CPU, 25 MB | 90.5x wall, 95% CI [75.0, 99.8], p < 0.001; 181.8x CPU |
| 2. PR CI, fresh runner, 8 merged commits, 81 or 82 findings in both on each | prometheus | 223.6 s, 792 s CPU, 3,105 MB | 0.114 s, 0.24 s CPU, 49 MB | 1,935x wall, 95% CI [1,260, 2,234], sign test p = 0.008; 3,332x CPU |
| 2. PR CI, caches restored from `main`, the same 8 commits | prometheus | 60.6 s, 225 s CPU, 2,070 MB | 0.111 s, 0.23 s CPU, 48 MB | 509x wall, 95% CI [363, 746], sign test p = 0.008; 951x CPU |
| 2. PR CI, fresh runner, 4 merged PRs | kubernetes | not comparable yet (see below) | | |
| 2. PR CI, caches restored from `main`, 4 merged PRs | kubernetes | not comparable yet (see below) | | |
| 3. Monorepo full run, warm build cache, 3,623 findings in both | kubernetes `43cbb94ee84` | 11.40 s, 35.0 s CPU, 3,873 MB | 0.093 s, 0.081 s CPU, 53 MB | 123x wall, 95% CI [115, 134], p = 0.008; 433x CPU (5 runs) |
| 3. Monorepo full run, cold, 3,623 findings in both | kubernetes `43cbb94ee84` | 457 s, 1,743 s CPU, 3,744 MB | 0.112 s, 0.083 s CPU, 53 MB | no ratio: 3 runs per side cannot reach p < 0.1 under the bootstrap |

Inner loop: 20 interleaved runs per side after one discarded pair, every run preceded by a new edit of the PR's files, so golangci-lint's result cache misses for the edited package as it does on a developer machine; median (minimum).

PR CI: one run per tool per commit, the two tools alternating on the same checkout; median over the 8 commits of each side, and the ratio is the median of the per-commit ratios with a seeded bootstrap interval over commits and an exact two-sided sign test (8 of 8 commits faster gives p = 0.008). Every commit had identical findings in both tools. In the restored rows golangci-lint ranged from 47 s to 225 s: the cache of the pinned head did not help commit `930ee31a6ea0`.

Kubernetes, whole module: both tools report 3,623 findings with 0 differences after the `_test.go` forbidigo exclusion was dropped from `golangci-equal.yml`, the cause of the 7 extra findings of the earlier 838 against 831. The full-run rows were measured with the machine loaded (load average 25 to 28 on 16 threads); vxlint ran without `-no-cache`, as the uc3 script has it.

The same edits through the formatter and test incumbents, every run after a fresh edit, median; vxfmt and vxtest do not ship yet, so there is no vxc side and no ratio:

| Edit | `gofmt -l` (20 runs) | `goimports -l`, x/tools v0.53.0 (20 runs) | `go test` of the edited packages (3 runs) |
|---|---|---|---|
| 1 file | 0.025 s, 8 MB | 0.041 s, 12 MB | 1.01 s, 0.65 s CPU, 92 MB |
| 10 files | 0.051 s, 10 MB | 0.091 s, 13 MB | 16.0 s, 29.1 s CPU, 2,949 MB; exit 1 on every run, as `test/e2e_node` needs its own harness |

### Derived from the measured rows

| Use case | golangci-lint | vxlint |
|---|---|---|
| 4. Nightly full run, kubernetes, cold, cost per run and per year | 0.0232 USD of cloud CPU per run, 8.48 USD a year; 0.096 USD per run as a GitHub 4-core step | 0.000001 USD per run, 0.0004 USD a year; 0.012 USD per run as a GitHub step (billed minimum) |
| 5. Merge queue, prometheus, PRs per hour one runner validates, lint stage, caches restored | 59 | about 32,600 |
| 5. Merge queue, prometheus, fresh runner per PR | 16 | about 31,700 |

### Projections

Every figure here is a projection from a measured row, with the formulas and prices of [the economics model](methodology.md#the-economics-model) (GitHub `linux_4_core` 0.012 USD a minute, Azure `Standard_D4s_v5` 0.048 USD a vCPU-hour, 3.76 W a busy vCPU, read on 2026-11-22).

| Per 1,000 PRs a month, prometheus, caches restored from `main` (the conservative case) | golangci-lint | vxlint | Saved |
|---|---|---|---|
| Runner minutes | 1,010 | 1.8 | 1,008 |
| GitHub cost, lint as a step | 12.12 USD | 0.02 USD | 12.10 USD |
| GitHub cost, lint as its own job (rounded up per job) | 24.00 USD | 12.00 USD | 12.00 USD |
| Cloud CPU cost | 3.00 USD | 0.003 USD | 3.00 USD |
| Energy | 0.235 kWh | 0.0002 kWh | 0.235 kWh |

| Per 100 engineers a month (10 PRs and 20 linted edits a day each, 21 workdays) | golangci-lint | vxlint | Saved |
|---|---|---|---|
| Developer wait on the 1-file inner-loop lint, 42,000 edits | 11.1 hours | 0.36 hours | 10.8 hours |
| CI runner minutes, 1,000 PRs (prometheus, restored caches) | 1,010 | 1.8 | 1,008 |

On a fresh runner with no cache the same 1,000 PRs cost 3,727 runner minutes, 44.72 USD as a step (48.00 USD as its own job) and 10.56 USD of cloud CPU for golangci-lint, against 1.9 minutes, 0.02 USD (12.00 USD as its own job, the one-minute floor) and 0.003 USD for vxlint. These are cents to tens of dollars per 1,000 PRs for three rules; the money scales with PR volume and with the rule set, which this equal-work pair does not measure.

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

### Test granularity (`--granularity test`)

`mise run replay` with the `replay` tag, `TestReplayInjectedFunctionFaults`: one body-level fault injected into one function of etcd (`f872eb465`), a full `go test -short -count=1 -json` run as the oracle, then the selection of `--granularity test` compared with it. A fault is missed when a test that fails in the oracle is not in the selection.

| Fault | Package mode: packages, failing (tests, packages) | Test mode: tests run | Missed |
|---|---|---|---|
| `lessor.Grant` | 53, 3 tests in 3 packages | 826 | 0 |
| `storeTxnCommon.rangeKeys` | 51, 2 tests in 4 packages | 1093 | 0 |
| `WAL.Reopen` | 63, none | 792 | 0 |
| `OpResponse.Put` | 79, none | 1229 | 0 |
| `writeFields` | 53, 1 test in 1 package | 1102 | 0 |
| `RaftCluster.Member` | 61, 5 tests in 5 packages | 1189 | 0 |
| `wrapTLS` | 82, 3 tests in 3 packages | 376 | 0 |
| `batchTx.Lock` | 60, 6 tests in 6 packages | 1162 | 0 |
| `fifo.Schedule` | 52, 3 tests in 7 packages | 899 | 0 |
| `fifo.Pending` | 52, none | 311 | 0 |

10 faults, 0 missed. On etcd commit `f60b69af` test granularity narrowed the selection from 34 to 9 packages. The default stays `package`. CPU seconds saved were not measured in this pass: the replay checks selection, not timing.

## vxtest vs go test and gotestsum (etcd, typical PR)

Full suite against the affected subset, n=3 per side. Session `vxtest-v1-2026-11-22` in `history.jsonl`. etcd at three real first-parent commits, labelled by what drives the cost (the packages the change reaches), not by diff size, every `go.work` module, `-short -count=1`; vxtest selects against the parent commit with `--no-cache` (selection only, the result cache off). `vxbench compare`, interleaved runs, cores 0-3, `GOMAXPROCS=4`, `MemoryMax=8G`, under the measurement lock, warm build cache shared by both sides, Go 1.27.3. Median (CPU seconds are user plus system of the whole process tree). With 3 runs per side the smallest possible Mann-Whitney p is 0.1, so no row is significant at 0.05; more runs follow.

| Commit (change) | Tool | CPU s | Wall s | Peak RSS MB | CPU vs vxtest | p (CPU) |
|---|---|---|---|---|---|---|
| `5b75ac62cf04` (test-only change: 2 test files (+53 -20), 2 of 184 packages selected) | go test | 71.0 | 76.7 | 445 | 21.7x | 0.1 |
| | vxtest | 3.3 | 2.8 | 443 | 1x | |
| `f60b69afdf11` (leaf CLI change pulled in by the e2e framework: 1 line deleted in `etcdctl/ctlv3/command`, 34 of 185 packages selected (`tests/framework` imports it)) | go test | 71.4 | 53.7 | 442 | 2.6x | 0.1 |
| | gotestsum | 70.2 | 39.3 | 442 | 2.5x | 0.1 |
| | vxtest | 27.6 | 10.8 | 443 | 1x | |
| `7294df1ec72f` (server storage change: `server/storage/quota.go` and its test (+86 -4), 45 of 183 packages selected) | go test | 67.6 | 48.5 | 442 | 1.9x | 0.2 |
| | vxtest | 36.1 | 14.6 | 443 | 1x | |

The comparison is the full suite against the affected subset with a proven-equal outcome. For each commit, the full suite ran at the commit and at its parent and vxtest ran at the commit, all with `-short -count=1 -json` (cores 12-15, outside the lock, timings not used):

| Commit | Packages vxtest ran | Packages it skipped | Tests compared in the run packages | Mismatches against the full run (tests / packages) | Tests compared in the skipped packages, parent against commit | Mismatches (tests / packages) | Skipped packages failing at parent and commit | Exit go test / vxtest |
|---|---|---|---|---|---|---|---|---|
| `5b75ac62cf04` (test-only change: 2 test files (+53 -20), 2 of 184 packages selected) | 2 | 182 | 280 | 0 / 0 | 2,789 | 0 / 0 | 1 | 1 / 0 |
| `f60b69afdf11` (leaf CLI change pulled in by the e2e framework: 1 line deleted in `etcdctl/ctlv3/command`, 34 of 185 packages selected (`tests/framework` imports it)) | 34 | 151 | 1,077 | 0 / 0 | 2,001 | 0 / 0 | 1 | 1 / 0 |
| `7294df1ec72f` (server storage change: `server/storage/quota.go` and its test (+86 -4), 45 of 183 packages selected) | 45 | 138 | 1,394 | 0 / 0 | 1,675 | 0 / 0 | 0 | 1 / 1 |

Every test vxtest ran had the full run's result, and every skipped package had the same results before and after the change, so nothing skipped could have changed. The exit codes differ on the small and medium commits for one reason: `server/v3/embed` fails on this machine at the parent and at the commit (a baseline failure of the environment, not of the change); vxtest skips it there and exits 0, and runs it on the large commit, where it fails in both. Not yet measured: prometheus, the no-change rerun with the result cache, a fresh CI runner, `--vet off`.

### Where the CPU goes (etcd, preliminary)

The same three commits traced with `--trace` (one run each, cores 12-15 outside the lock, a warm build cache primed by `go test -run ^$`, `-short -count=1`). go test is `vxtest --all --no-cache`, which runs `go test` with `-debug-actiongraph`; for it, test execution and the go command's own work are one number. CPU seconds:

| Commit | Tool | Total | Link (binaries) | Compile | Vet | Test execution (+ go) | Selection |
|---|---|---|---|---|---|---|---|
| test-only change | go test | 75.1 | 59.9 (99) | 0.0 | 0.0 | 14.7 | 0.5 |
| | vxtest | 3.7 | 1.9 (2) | 0.0 | 0.0 | 1.0 | 0.8 |
| leaf CLI change | go test | 73.3 | 57.9 (100) | 0.0 | 0.0 | 14.9 | 0.5 |
| | vxtest | 28.7 | 25.4 (25) | 0.0 | 0.0 | 2.5 | 0.8 |
| server storage change | go test | 87.2 | 62.5 (100) | 0.0 | 0.0 | 24.0 | 0.7 |
| | vxtest | 40.6 | 33.1 (33) | 0.0 | 1.1 | 5.4 | 0.9 |

With a warm build cache, linking test binaries is 70 to 80% of the CPU of both tools: go never caches a linked test binary, and `-count=1` relinks every one. vxtest's gain is fewer links, one per selected package with tests; on the leaf CLI change the 25 binaries it links run mostly skipped tests under `-short`, so link time dominates the selection too. The result cache removes the link on a hit (source keys, no build).

### Links without debug information (etcd, preliminary)

`go test` links every binary it runs with `-s -w` (`cmd/go/internal/test/test.go`, `OmitDebug` unless `-c` or a profile flag); vxtest builds with `go test -c`, which keeps DWARF and the symbol table, so each of its links cost more than go test's (about 1.0 against 0.6 CPU s per binary in the table above). vxtest now passes `-ldflags=-s -w` (appended to an `-ldflags` in `GOFLAGS`). `go test -c` of five etcd server test binaries (`etcdserver`, `storage/mvcc`, `storage/backend`, `embed`, `etcdserver/api/v3rpc`) at `f872eb4`, warm build cache, heavy lock, one CPU on a loaded machine, two alternating runs each, `perf stat` counting the go command and its children:

| Link | Instructions | CPU s | Binaries |
|---|---|---|---|
| with DWARF (before) | 33.1e9, 33.2e9 | 4.99, 5.08 | 142.5 MB |
| `-s -w` (after) | 19.5e9, 19.1e9 | 3.41, 3.06 | 97.7 MB |

42% fewer instructions and about 36% less CPU per link, 31% less disk for the binaries kept in the cache folder. Output is unchanged: `TestStrippedBinariesPrintWhatGoTestPrints` compares vxtest's `-json` events with go test's (a `runtime.Caller` line, a failing subtest, a nil-map panic trace), with and without `-race`.

### Rerun with other test flags (etcd, preliminary)

Kept linked binaries are keyed by their link inputs (toolchain, platform, build flags and sources), no longer by the test flags, and every package that runs keeps its binary. etcd `client/pkg` at `f872eb4` (8 packages with tests), `vxtest --all --cache C -- -short`, then the same with `-- -short -run Test`, heavy lock, one CPU on a loaded machine, one run each, `perf stat` over vxtest and its children:

| vxtest | Instructions | CPU s | Links | Kept binaries |
|---|---|---|---|---|
| before | 19.7e9 | 3.74 | 8 run | 14 MB (uncached packages only) |
| after | 2.1e9 | 0.45 | 0 run, 8 reused | 69 MB (every package, before `-s -w`) |

The same reuse holds after a changed testdata file or environment variable a test read, and under `-count=1`: the tests run again, the link does not. The cost is disk, one binary per tested package.

### No-change rerun (etcd, preliminary)

etcd at `f60b69afdf11`, every `go.work` module, `vxtest --all --cache` then the same command again with nothing changed, `-short`, cores 12-15 outside the lock, `GOMAXPROCS=4`, warm build cache; one warm-up run, then n=3. Before, from the earlier trace; after, with the linked test binary kept for each package whose result is not cached:

| vxtest | CPU s | Link (binaries) | Test execution | Results cached |
|---|---|---|---|---|
| before | 9.2 | 6.9 (5) | 0.4 | 95 of 100 |
| after (3 runs) | 1.1, 1.2, 1.2 | 0.0 (0 run, 5 reused) | 0.3 | 95 of 100 |

The five packages that rerun are two that fail on this machine at every commit (`pkg/v3/expect`, `server/v3/embed`) and three whose `TestMain` never calls `m.Run` under `-short`, so they write no test log (`tests/v3/common`, `tests/integration/clientv3/concurrency`, `tests/integration/clientv3/examples`). go test does not cache them either (no test log, no inputs to key on), so their results still run; only their link is saved. The kept binaries take 142 MB for these five. go test's own rerun on the same tree was 6.2 to 7.3 CPU s in the earlier session; the locked comparison of both is pending (measurements paused by the machine load cap).

### Injected faults on tsuru (missed-failure check)

`init` panics injected into six library files of tsuru (`28b7842cf`), each compared with a full `go test -count=1 -run ^$ ./...`: vxtest left out `volume` (two faults) and `provision/kubernetes` (one) although they failed. Neither imports the faulted package, and both fail on the clean tree with no fault (two runs, each after a 30 s timeout: `TestMain` needs MongoDB at `127.0.0.1:27017`). They are failures of the environment, not misses: no fault reaches them, so none is observable through them.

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

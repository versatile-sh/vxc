# Benchmark methodology

Every number in [results.md](results.md) comes from the procedure below. A number measured any other way does not enter the results.

## In short

1. Two tools are compared only when they do the same work: the same rules, reporting the same findings on the same code. That is checked before anything is timed.
2. Each tool runs many times, alternating with the other, on a fixed set of cores, with nothing else heavy running.
3. The result is the middle run (the median), a range that the true ratio very likely falls in, and a test of whether the difference could be luck.

The rest of this page says each step precisely.

## Same work

A linter's time depends on which rules it runs and how much it loads to run them. A ratio between a tool running three rules and a tool running a hundred measures the choice of rules, not the speed of either tool. So a speedup is claimed only between runs that report the same findings.

Each row of the results has a tier:

| Tier | Meaning | Ratio allowed |
|---|---|---|
| `equal` | Same rules, same findings in both tools | Yes |
| `tool` | One tool on its own defaults | No: context |
| `project` | A project's own configuration | No: context |
| `per-linter` | One golangci-lint linter alone | No: context |
| `parser`, `typecheck` | A phase, not a linter | No: context |

The `equal` pairs today are vxlint's `no-init`, `forbid-call` and `deny-import` against golangci-lint with only `gochecknoinits`, `forbidigo` and `depguard` enabled, with the same settings.

## How parity is proven

Before any timing, on every corpus:

1. Run both tools on the corpus at its pinned commit, with the same rule settings and golangci-lint's per-linter limits off (`--max-issues-per-linter=0 --max-same-issues=0`).
2. Keep only the finding lines. Fail if the reference tool printed an error of its own, such as a type-check failure, instead of findings.
3. Normalise each finding to `file:line:col: message`, with the path relative to the corpus root, and sort the list.
4. Compare the two lists line by line. Any line in one list and not the other fails the check and prints both differences. Zero findings on both sides passes only when the reference tool also exited 0.

The check is the parity test in `lint/internal/paritytest`: `VX_PARITY_DIR=<corpus> go test -tags parity -count=1 -run TestGolangciRulesMatchGolangciLint ./lint/internal/paritytest`. The finding counts it confirmed are in the results, per corpus and rule.

## Warm and cold

| Scenario | Go build cache (`GOCACHE`) | golangci-lint result cache | Models |
|---|---|---|---|
| Warm | Full, from earlier runs | Emptied before every run with `golangci-lint cache clean` | A developer machine that has built the project before; the linter still analyses every package |
| Cold | Deleted before every run | Deleted before every run | A CI runner that starts with no cache restored |

golangci-lint keys its result cache on file contents only, not on the environment: the same files linted under `GOOS=windows` and then on Linux replay the Windows issues (reproduced with golangci-lint 2.15.0: a `b_windows.go` with an `init` is reported on Linux from the shared cache, and not with an empty one). So a run that changes `GOOS`, `GOARCH`, tags or `CGO_ENABLED` never shares a golangci-lint cache with a run under another environment: each environment gets its own cache folder (`GOLANGCI_LINT_CACHE`), as the conformance suite does, or the cache is emptied. A shared cache would credit golangci-lint with work it did not do, and could report findings that are wrong for the build.

vxlint has no cache of any kind, so its warm and cold runs do the same work. The module download cache stays filled in both scenarios: no network time is measured. A CI runner that restores a build cache is closer to warm.

## The machine

| Part | Value |
|---|---|
| CPU | AMD Ryzen 7 5700X, 8 cores, 16 threads; runs use 4 physical cores |
| Memory | 48 GB of RAM |
| System | Linux, with a desktop session running |
| Go | 1.27.3 |

The tool versions and the measurement dates of each result are listed with it.

## The corpora

Public repositories at pinned commits. "Go files" is what vxlint lints in the module at the repository root, after build constraints; nested modules are not part of it.

| Corpus | What it is | Commit | Go files |
|---|---|---|---|
| [cobra](https://github.com/spf13/cobra) | A library for command-line applications; small | `adbc881` | 36 |
| [etcd](https://github.com/etcd-io/etcd) | A distributed key-value store; most code is in nested modules, so the root module is small | `f872eb4` | 46 |
| [prometheus](https://github.com/prometheus/prometheus) | A monitoring system and time-series database; mid-sized | `06170caae` | 751 |
| [hugo](https://github.com/gohugoio/hugo) | A static site generator; mid-sized | `68434ddaf` | 913 |
| [kubernetes](https://github.com/kubernetes/kubernetes) | A container orchestrator; the largest | `43cbb94ee` | 5,820 |

## Isolation

Each run is isolated the same way:

| Control | How | Why |
|---|---|---|
| Fixed cores | `taskset -c 0-3` on four distinct physical cores, checked with `lscpu -e`; their SMT siblings stay idle | Every tool gets the same compute, and no tool borrows a busy sibling |
| Threads | `GOMAXPROCS=4` | A Go tool does not start more threads than cores |
| Priority | `nice 19` | Background work of the desktop keeps its share predictable |
| Memory cap | Each run in a `systemd-run --user --scope` with `MemoryMax=8G` and `MemorySwapMax=0` (`vxbench compare -memory`) | A tool that exceeds the cap is stopped and reported, never swapped |
| One at a time | A measurement lock; a run that overlapped other heavy work is discarded and repeated | Two benchmarks on one machine slow each other |
| Pinned inputs | Each corpus at a recorded commit; each tool at a recorded version | The result can be reproduced |

## Runs and statistics

In plain words: run both tools many times, taking turns, so that a slow minute of the machine hits both. Report the middle run, because one slow run should not move the result. Give a range for the ratio rather than one number, and say whether the difference is larger than the noise.

Precisely, `vxbench compare -a "<cmd A>" -b "<cmd B>"`:

- Runs A and B alternately (A, B, A, B, ...) after one discarded warm-up pair, for `-runs` measured runs each. Published ratios use 20 runs per side.
- Reports, for wall time, CPU time and peak memory, the median and the minimum of each side, the ratio of the medians B/A, its 95% interval and a p-value, then one verdict line per metric.

| Method | Use | Assumptions and limits |
|---|---|---|
| Median and minimum | The median resists the occasional slow run; the minimum bounds what the tool can do | Neither is a mean, so totals do not add up |
| Bootstrap, percentile | 95% interval of the ratio of medians: both sides are resampled with replacement 10,000 times from a seeded generator, and the 2.5th and 97.5th percentiles of the resampled ratios are the bounds. The same runs and seed give the same interval | Runs are independent within a side. With about 10 runs the interval is a little too narrow, which is why published ratios use 20 or more |
| Mann–Whitney U, two-sided | Whether one side's times tend to be larger, without assuming a normal distribution | Independent samples. Exact distribution with no ties and at most 25 runs per side, otherwise the normal approximation with tie and continuity correction. It tests a shift, not the ratio |

The verdict says "A faster" or "B faster" only when p < 0.05 and the interval excludes 1; otherwise it says "no significant difference", which is not evidence of equality. No correction for multiple comparisons is applied: each published ratio is its own claim on its own corpus. Cold runs are slow, so they get three runs per side and a ratio of medians with no interval or p-value: with three runs per side the smallest two-sided Mann–Whitney p is 0.1, so no verdict is possible, however large the gap.

`-ok-exit` lists the exit codes that count as a valid run (default 0 and 1, since a linter exits 1 on findings); a run outside it is dropped and reported. `-reset-a` and `-reset-b` run a command, unmeasured, before every run of that side, such as a cache clean. `-out` writes every raw run as TSV.

## What is measured

`vxbench` reads the kernel's accounting of each child process at `wait4`:

| Column | Source | Caveat |
|---|---|---|
| `wall_s` | Monotonic clock around the child | Includes process start |
| `user_s`, `sys_s` | `rusage` of the child and the descendants it waited for | A daemon a tool leaves running is not counted |
| `maxrss_kib` | `ru_maxrss` | The peak of the largest single process in the tree, not the sum |
| `exit` | Exit status | 1 usually means findings; 2 means a configuration or fatal error |

## Reproduce

Build the tools:

```sh
(cd lint && go build -o ../vxlint ./cmd/vxlint)
(cd bench && go build -o ../vxbench ./cmd/vxbench)
```

Check parity on a corpus checkout, then time one pair:

```sh
VX_PARITY_DIR=/path/to/prometheus go test -tags parity -count=1 -run TestGolangciRulesMatchGolangciLint ./lint/internal/paritytest

./vxbench compare -runs 20 -dir /path/to/prometheus \
  -a "golangci-lint run -c golangci-equal.yml ./..." -reset-a "golangci-lint cache clean" \
  -b "$PWD/vxlint -rules no-init,forbid-call,deny-import ." \
  -out runs.tsv
```

`golangci-equal.yml` enables only `gochecknoinits`, `forbidigo` and `depguard`, with the settings of the parity test (`lint/internal/paritytest/golangci_test.go`). For a suite file of commands, such as `bench/suites/go/suite.json`, `vxbench run -out out <suite.json>` runs each one with a warm-up and five runs under the same isolation, with `GO_CORPUS`, `VXLINT`, `VXBENCH`, `VX_GOCACHE` and `VX_TREESITTER` set to the corpus, the binaries and an empty build cache.

## The TypeScript suite

Install the pinned tools of `bench/suites/typescript/package.json` in their own directory (`TS_TOOLS`), copy `bench/suites/typescript/eslint.parity.mjs` and `oxlint.parity.json` into the application (`TS_APP`), and run `./vxbench run bench/suites/typescript/suite.json`. Every tool there runs with `RAYON_NUM_THREADS=4` and oxlint `--threads 4`. `maxrss_kib` under-reports a tool that spawns a helper, such as oxlint `--type-aware` running `tsgolint`.

## Detection quality: `vxbench mutate`

`vxbench mutate -corpus dir -rule <id> -n N -seed S -tools vxlint` measures recall. It copies the corpus under `~/.cache/gvl-bench/mutate/` (the original is never written), injects one violation per mutant at a random eligible site, runs each tool on every mutant, and removes the copy when it ends. A mutant is detected when the tool reports a finding at the injected file and line. `golangci=<config>` adds a golangci-lint configuration that implements the same rule.

| Rule | Mutators |
|---|---|
| `doc-comment` | Delete the doc comment of an exported function; add a comment as the first line of a function body (alternating) |
| `clock-seam` | `_ = time.Now()` at the top of a function in a package that is not a composition root, test kit or clock package, adding the import |
| `env-root` | `_ = os.Getenv("...")` in the same kind of package, adding the import |
| `layout` | A blank import, from a `core/` or `port/` file, of a package those layers may not import |
| `adr-ref` | A comment holding a design-record id in a function body |

| Method | Use | Assumptions and limits |
|---|---|---|
| Wilson score interval | 95% interval of recall = detected / N | Mutants are independent draws from the eligible sites. Recall is a property of the injected patterns, not of every real violation |
| McNemar's test | Whether two tools differ on the same mutants, from the mutants only one of them detected | Paired outcomes. Exact binomial when the discordant count is under 25, chi-square with continuity correction otherwise |

## The scanner

`vxbench probe scan [-engine custom|std] [-workers n] <dir>` reads every `.go` file under the directory (vendor and testdata included) into memory, tokenizes them once to warm up, then once timed, and prints MB/s, tokens/s, ns per token, allocations and the garbage collector's share. Run the two engines alternately, ten times each, under the isolation above with at least 10 GB of memory free, and report the median and the minimum. `go/scanner` pays for a line table that `parser/scan` does not build; the report says so next to the ratio. The parity gate is `VX_SCAN_CORPUS=<dir> mise run parity-scan`.

`vxbench probe parser [-parser vxc|vxc-goast|shallow|goparser] [-workers n] <dir>` reads every `.go` file under the directory into memory, parses them once to warm up, then once timed, and prints the time, MB/s, allocations per file, the garbage collector's share and peak RSS. `vxc` is vxc_parser into its node store with lazy bodies, `vxc-goast` adds the conversion to go/ast, `shallow` is today's vxlint path (scan, bodies cut out of the text, go/parser) and `goparser` parses every body. `vxc-goast` and `shallow` do the same work (a go/ast tree without statements in bodies); `vxc` is the store a rule would read once rules move to it. Run the four engines in turn, ten rounds, under the isolation above, and read the ratios paired by round. `BenchmarkParse` in `bench/probe` (`VX_PARSER_CORPUS=<dir> VX_PARSER_BENCH=<corpus>`) runs the same four in one process for benchstat. The equality gate is `VX_PARSER_CORPUS=<dir> mise run parity-parser`.

## Micro-benchmarks

`mise run bench` runs `BenchmarkLint` ten times per schedule on a generated corpus and writes `bench.out`. Compare two revisions with [benchstat](https://pkg.go.dev/golang.org/x/perf/cmd/benchstat). A change to the engine that slows any schedule by more than the noise benchstat reports is not merged without a reason in its pull request.

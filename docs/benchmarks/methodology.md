# Benchmark methodology

Every number in [results.md](results.md) comes from the procedure below. A number measured any other way does not enter the results.

## Principles

1. **Equal work first.** A speedup is claimed only between runs that report the same findings. Where the rule sets differ, the row is labelled with its tier and never turned into a ratio against another tier.
2. **One benchmark at a time.** Two measurements on the same machine contaminate each other. A run that overlapped other heavy work is discarded and repeated; the results say which.
3. **A fixed core budget.** Every tool runs pinned to four physical cores (`taskset -c 0-3` on a machine where CPUs 0 to 3 are distinct cores, checked with `lscpu -e`) at `nice 19`, with `GOMAXPROCS=4`, `RAYON_NUM_THREADS=4`, oxlint `--threads 4`. The SMT siblings of those cores stay idle.
4. **Warm-up, then repeat.** One discarded warm-up run, then five measured runs. The results report the median and the minimum wall time, the median CPU time and the median peak RSS.
5. **Cold means an empty cache, and only where a cache exists.** A cold run deletes the tool's cache first (`GOCACHE` for Go tools, `.eslintcache` for ESLint). In a suite that is the `reset` list: the warm-up run of such a command is the cold run, and it is reported separately.
6. **Pinned inputs.** Every corpus is a public repository at a recorded commit; every tool has a recorded version.

## What is measured

`gvbench run` runs each command of a suite file through `measure.Run`, which reads the kernel's accounting of the child at `wait4`:

| Column | Source | Caveat |
|---|---|---|
| `wall_s` | monotonic clock around the child | includes process start |
| `user_s`, `sys_s` | `rusage` of the child and the descendants it waited for | a daemon a tool leaves running is not counted |
| `maxrss_kib` | `ru_maxrss` | the peak of the **largest single process** in the tree, not the sum; a tool that spawns a helper (oxlint `--type-aware` runs `tsgolint`) is under-reported |
| `exit` | exit status | 1 usually means findings; 2 means a configuration or fatal error, read the output |

## Reproduce

```sh
go build -o gvlint ./cmd/gvlint
go build -o gvbench ./cmd/gvbench
(cd rust/treesitter-probe && cargo build --release)

export GO_CORPUS=/path/to/prometheus GVLINT=$PWD/gvlint GVBENCH=$PWD/gvbench GV_GOCACHE=$(mktemp -d) GV_BENCH=$PWD/bench
export GV_TREESITTER=$PWD/rust/treesitter-probe/target/release/treesitter-probe
mkdir -p out && ./gvbench run -out out bench/go/suite.json > go.tsv
```

For the TypeScript suite, install the pinned tools of `bench/typescript/package.json` in their own directory (`TS_TOOLS`), copy `bench/typescript/eslint.parity.mjs` and `oxlint.parity.json` into the application (`TS_APP`), and run `./gvbench run bench/typescript/suite.json`.

Parity on a Go module:

```sh
GV_PARITY_DIR=/path/to/module mise run parity
```

The test fails, never skips, when the directory is missing or `vlint` reports nothing.

## Micro-benchmarks

`mise run bench` runs `BenchmarkLint` ten times per schedule on a generated corpus and writes `bench.out`. Compare two revisions with [benchstat](https://pkg.go.dev/golang.org/x/perf/cmd/benchstat):

```sh
git stash; mise run bench; mv bench.out old.out; git stash pop
mise run bench; benchstat old.out bench.out
```

A change to the engine that slows any schedule by more than the noise benchstat reports is not merged without a reason in its pull request.

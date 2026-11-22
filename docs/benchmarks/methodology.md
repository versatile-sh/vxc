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

`vxbench run` runs each command of a suite file through `measure.Run`, which reads the kernel's accounting of the child at `wait4`:

| Column | Source | Caveat |
|---|---|---|
| `wall_s` | monotonic clock around the child | includes process start |
| `user_s`, `sys_s` | `rusage` of the child and the descendants it waited for | a daemon a tool leaves running is not counted |
| `maxrss_kib` | `ru_maxrss` | the peak of the **largest single process** in the tree, not the sum; a tool that spawns a helper (oxlint `--type-aware` runs `tsgolint`) is under-reported |
| `exit` | exit status | 1 usually means findings; 2 means a configuration or fatal error, read the output |

## Statistics

Two commands turn runs into claims. Both use only the standard library; the arithmetic is in the `stats` package and is tested against hand-computed and enumerated values.

### `vxbench compare`

`vxbench compare -a "<cmd A>" -b "<cmd B>"` runs A and B alternately (A, B, A, B, ...) so slow drift of the machine hits both equally, after `-warmup` discarded pairs. For wall time, CPU time and peak RSS it prints the median and minimum of each side, the ratio of medians B/A with a 95% bootstrap interval, the two-sided Mann-Whitney U p-value and a verdict line. `-ok-exit` lists the exit codes that count as a valid run (default 0 and 1; `vlint` exits 3 on findings); a run outside it is dropped and reported. `-out` writes every raw run as TSV. `-reset-a` and `-reset-b` run a command, unmeasured, before every run of that side (a cache clean); `-findings` records the shared finding count in the history rows.

| Method | Use | Assumptions and limits |
|---|---|---|
| Bootstrap, percentile | Interval of the ratio of medians: both samples are resampled with replacement at least 10,000 times from a seeded generator, so the same runs and seed give the same interval | Runs are independent and identically distributed within a side. With about 10 runs the percentile interval is a little too narrow; use 20 or more for a claim |
| Mann-Whitney U | Whether one side tends to be larger, without assuming a normal distribution | Independent samples. Exact distribution when there are no ties and both sides have at most 25 runs; otherwise the normal approximation with tie and continuity correction. It tests a shift of the distribution, not the ratio |
| Median and minimum | The median resists the occasional slow run; the minimum bounds what the tool can do | Neither is a mean, so totals do not add up |

The verdict says "A faster" or "B faster" only when p < 0.05 and the interval excludes 1; otherwise it says "no significant difference", which is not evidence of equality. Raising `-runs` narrows the interval; a noisy machine widens it, so a run that overlapped other heavy work is discarded as in Principle 2.

### `vxbench mutate`

`vxbench mutate -corpus dir -rule <id> -n N -seed S -tools vxlint,vlint` measures detection quality. It copies the corpus under `~/.cache/gvl-bench/mutate/` (the original is never written), injects one violation per mutant at a random eligible site, and removes the copy when it ends. Each mutant carries the file and line a tool must report:

| Rule | Mutators |
|---|---|
| `doc-comment` | delete the doc comment of an exported function; add a comment as the first line of a function body (alternating) |
| `clock-seam` | `_ = time.Now()` at the top of a function in a package that is not a composition root, test kit or clock package, adding the import |
| `env-root` | `_ = os.Getenv("...")` in the same kind of package, adding the import |
| `layout` | a blank import, from a `core/` or `port/` file, of a package those layers may not import; none when the corpus has no such pair |
| `adr-ref` | a comment holding a design-record id in a function body |

Each tool runs on every mutant: `vxlint` in process with only that rule, `vlint -<rule>`, and optionally `golangci=<config>` for a golangci-lint configuration that implements the same rule. A mutant is detected when the tool reports a finding at the injected file and line. Findings that are neither at that line nor in the tool's unmutated baseline (shifted for the edit) are counted as new findings, a sign of a false positive or of a mutant that does not compile.

| Method | Use | Assumptions and limits |
|---|---|---|
| Wilson score interval | 95% interval of recall = detected / N | Mutants are independent draws from the eligible sites. It stays inside [0, 1] and is usable at 0 and N, where the Wald interval is not. Recall is a property of the injected patterns, not of every real violation |
| McNemar's test | Whether two tools differ on the same mutants, from the discordant counts b (only the first detected) and c (only the second) | Paired outcomes, the same mutants for both tools. Exact binomial when b + c < 25, chi-square with continuity correction otherwise. Mutants both tools detect or both miss carry no information about the difference |

Mutants keep the file parseable, not necessarily type-correct: a typed tool that cannot load the mutated package may miss it, and a `layout` mutant can create an import cycle. Run both commands under the lock and the core budget of the principles above.

## Reproduce

```sh
(cd lint && go build -o ../vxlint ./cmd/vxlint)
(cd bench && go build -o ../vxbench ./cmd/vxbench)
(cd tools/rust/treesitter-probe && cargo build --release)

export GO_CORPUS=/path/to/prometheus VXLINT=$PWD/vxlint VXBENCH=$PWD/vxbench VX_GOCACHE=$(mktemp -d) VX_BENCH=$PWD/bench
export VX_TREESITTER=$PWD/tools/rust/treesitter-probe/target/release/treesitter-probe
mkdir -p out && ./vxbench run -out out bench/suites/go/suite.json > go.tsv
```

For the TypeScript suite, install the pinned tools of `bench/suites/typescript/package.json` in their own directory (`TS_TOOLS`), copy `bench/suites/typescript/eslint.parity.mjs` and `oxlint.parity.json` into the application (`TS_APP`), and run `./vxbench run bench/suites/typescript/suite.json`.

Parity on a Go module:

```sh
VX_PARITY_DIR=/path/to/module mise run parity
```

The test fails, never skips, when the directory is missing or `vlint` reports nothing.

## The scanner

`vxbench probe scan [-engine custom|std] [-workers n] <dir>` reads every `.go` file under the directory (vendor and testdata included) into memory, tokenizes them once to warm up, then once timed, and prints MB/s, tokens/s, ns per token, allocations and the garbage collector's share. Run the two engines alternately (ABAB), ten times each, under the measurement lock, pinned to four physical cores at `nice 19` with `GOMAXPROCS=4` inside `systemd-run --user --scope -p MemoryMax=8G -p MemorySwapMax=0`, with at least 10 GB of memory available, and report the median and the minimum. `go/scanner` pays for a line table that `lint/golang/scan` does not build; the report says so next to the ratio. The parity gate is `VX_SCAN_CORPUS=<dir> mise run parity-scan`.

`vxbench probe lint` runs the five rules with the garbage collector target vxlint sets (400) and reads `runtime/metrics`; `probe parse` runs the parser alone at the default target. The GC share is `/cpu/classes/gc/total` over `/cpu/classes/total` minus `/cpu/classes/idle`.

## Micro-benchmarks

`mise run bench` runs `BenchmarkLint` ten times per schedule on a generated corpus and writes `bench.out`. Compare two revisions with [benchstat](https://pkg.go.dev/golang.org/x/perf/cmd/benchstat):

```sh
git stash; mise run bench; mv bench.out old.out; git stash pop
mise run bench; benchstat old.out bench.out
```

A change to the engine that slows any schedule by more than the noise benchstat reports is not merged without a reason in its pull request.

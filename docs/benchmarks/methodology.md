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

The `equal` pairs are grouped in [same-work cases](#same-work-cases): vxlint's `no-init`, `forbid-call` and `deny-import` against golangci-lint with only `gochecknoinits`, `forbidigo` and `depguard` enabled and against the stand-alone forbidigo (case 1), and the missing-doc part of `doc-comment` against revive's `exported`, alone and inside golangci-lint (case 2).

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

vxlint's cache has result tiers and a dependency tier. The result tiers are `lint/` (per-file results of the syntax rules) and `typed/` (the project's typed packages and listings). The dependency tier is `typed-deps/` and `load/`: the typed packages and listings of the standard library, the module cache and the module's `vendor/` folder (vendored packages are keyed by their file contents).

In the warm scenario, every peer keeps its Go build cache. Its export data and vet results for the standard library and module-cache dependencies are its warm state (go vet's warm run replays them from `GOCACHE`), and only its result cache is emptied. vxlint does the equal work: `vxlint cache clean -results` before every run empties the result tiers and keeps the dependency tier warm. A syntax-rule timing has no dependency work, so for it this is the same work as `-no-cache`, which those timings use. Cold deletes every tier. A rerun served from result caches is its own scenario (`rerun`), with every tool cached. The module download cache stays filled in both scenarios: no network time is measured. A CI runner that restores a build cache is closer to warm.

## Now only

Every number shown, compared or used as a verdict (a ratio, a best or worst case, a parity, a headline) comes from records taken on the current binary against the current peer version. Older records stay in `history.jsonl`, which is immutable, as the history of the specs; they are never a ratio, a headline or a parity claim.

- A vxc record is current when every source path of its tool has the same git tree at the record's commit (`vxlint_commit`) as at the checkout's `HEAD` (`origin/main` for `/turbo finish` and releases). The source paths are the tool's module, the vxc modules its `go.mod` requires, transitively, and `cmd/vxc`, `go.work` and `go.work.sum` (`current` in `src/verdict-spec.json`: vxlint is `lint`, vxfmt `fmt`, vxtest `test`, kit/load `bench`, vxc_parser `parser`). A commit that changed only other modules, the docs or the site keeps the record current. A commit that git cannot resolve, a record without a commit and a tool name outside the list are stale.
- A peer record is current when its recorded version equals the pin of `kit/peers/peers.toml`; a record without a version is stale.
- `src/current.mjs` decides it, and every consumer reads it: `verdicts.mjs` (the 10x floor, the verdicts, `results.md`, the README line) and the docs site (the landing hero, the savings calculator, the benchmark grid). A pair counts only when both of its records are current. In the floor a stale pair is listed apart with the reason and counts as unmeasured: never met, never below. On the site it shows as "re-measuring", with no number.
- `verdicts.mjs` writes `src/current.json`, the ids of the current records, for a build without git (the site's container image); `verdicts.mjs --check` fails when it is out of date.

## Floor decisions

Seven rows of the 10x floor cannot reach 10x on the terms first measured, whatever vxc does (the "impossible after every lever" list of the path-to-100x spec). The owner decided each on 2026-11-22; `verdicts.mjs` applies them.

| # | Rows | Decision | What the gate does |
|---|---|---|---|
| I1 | Peak memory against a peer whose whole run fits in a few MB (gofmt, gofumpt and goimports on cobra; no Go process fits under their tenth) | Memory is judged as the working set above each side's own idle process | Each record carries `idle_rss_mb`, the median peak of the same binary doing no work (`idle` in `scenarios.json`: `vxc version`, `gofmt` on empty input, `go version`), measured in the same record. The rss metric is `rss_mb - idle_rss_mb` on both sides, labelled "rss above idle"; the raw ratio stays recorded and is printed next to a row below the floor. A record without `idle_rss_mb` leaves the metric unmeasured |
| I2 | vxfmt on one file from the command line against gofmt (3.77 ms, under ten times the 1.79 ms of a minimal Go binary) | The editor scenario is `vxfmt lsp`, resident, per save, against gofmt per save | `fmt-editor-1file-vxfmt-lsp` is the judged row (pending its LSP save driver); `fmt-editor-1file-vxfmt-cli` stays as information (`"floor": false`) |
| I3 | Tier T warm (build cache warm, no result cache) for analyzer sets that read every body | Warm is "GOCACHE warm with whatever each tool keeps there" | The `tier-t-*-restored-*` scenarios already run vxlint with its typed results warm, as go vet replays its verdicts from GOCACHE; the typed tier's warm target follows this definition |
| I4 | Tier T cold on kubernetes-class modules once peers run Go 1.28 | The cold floor applies to small and medium modules; large ones are bounded | `floor.bounded` in `src/verdict-spec.json` lists `tier-t-*` cold rows on large corpora with the arithmetic, apart from the red list. The CI headline is "PR CI with a shared cache from main" |
| I5 | vxtest on a pull request whose change is executed by more than a tenth of the peer's test CPU (`R <= 1/s`) | The PR scenario is judged on the distribution over 200 commits: p50 at least 10x, p90 reported | `vxtest-pr-distribution-etcd-200-*` (`"judge": "distribution"`, pending its replay driver): the record's `distribution` holds `n`, `p50`, `p90` and the commits with `s` above 0.1, which are listed as bounded with their `s` |
| I6 | vxtest peak memory, set by the largest test binary on both sides | vxtest's memory is its own overhead: the vxtest process against the go command, test binaries excluded | The vxtest, go test and gotestsum scenarios carry `"rss": "self"`; the metric reads `self_rss_mb`, labelled "rss (own process)", and stays unmeasured until the runner records it |
| I7 | vxc_parser against go/parser when the output must be go/ast | Equal work is "a complete tree with every body, in vxc's store, the same information" | The parser verdict's work says so; the acceptance is staged 4x, then 6x, then 10x |

A scenario with `pending` set is defined but not measurable yet: `vxbench scenario run` refuses it with the reason, and the floor lists it as unmeasured.

## Verdict targets

Each verdict carries targets next to its measurement. A target is met when the lowest ratio over the corpora in its scope reaches it; the gap is the target over that lowest ratio. Corpus sizes: cobra small; etcd, prometheus and hugo medium; kubernetes large. A blocker target must be met before that tool is released. Generated from `src/verdict-spec.json`.

| Tool | Peer | Target | Scope | Why |
|---|---|---|---|---|
| vxlint | golangci-lint | warm >= 30x | medium and large corpora | golangci-lint pays for loading and type-checking every package even for these syntax rules; vxlint's floor is one parse of each file, and the measured warm ratio already grows with the corpus. Small corpora are dominated by process start, so they are not held to it. |
| vxlint | golangci-lint | cold >= 100x | every corpus | A fresh CI runner compiles every dependency for golangci-lint; vxlint needs no build cache, so a cold run with -no-cache costs what a warm one does. |
| vxlint | golangci-lint | cpu >= 30x | every corpus | CPU is what a shared runner bills; skipping the package load removes most of the peer's CPU on every corpus size. |
| vxlint typed tier | staticcheck | warm >= 5x, blocker | every corpus | Warm is GOCACHE warm with whatever each tool keeps there (I3, owner, 2026-11-22): go vet replays its verdicts from GOCACHE and vxlint keeps its typed results with the build cache's lifetime. A release blocker for the typed tier. |
| vxlint typed tier | staticcheck | ram >= 1x, blocker | every corpus | Peak memory at or below staticcheck's, so the typed tier fits wherever staticcheck runs today. A release blocker. |
| vxfmt | golangci-lint fmt | rerun >= 10x | every corpus | A rerun with no change is the common case on a developer machine and in pre-commit; vxfmt's cache answers by stat and content hash, while the chain formats every file four times. |
| vxfmt | golangci-lint fmt | cold >= 3x | every corpus | With no cache, vxfmt still parses and prints each file once for the four formatters, against four passes and golangci-lint's start in the chain. |
| kit/load | go list | warm >= 5x | large corpora | go list's per-package work grows with the module; kit/load reads only file headers and its cache, so the gap shows on large modules, where a typed tier spends its load time. |
| kit/load | go list (all fields) | warm >= 5x | large corpora | The same target as with the loader fields: the cost a typed tool pays on a large module. |
| vxtest | go test | none for v1 | | At least 3x faster on fresh-CI pull requests once the shared content cache exists; a roadmap item, not a v1 target. |

`warm`, `cold` and `rerun` are wall-time ratios of the peer over vxc; `cpu` is the ratio of CPU seconds; `ram` the ratio of peak memory, so `ram >= 1x` means vxc uses no more than the peer.

Above every target sits the floor: vxc's target: at least 10x against every peer in every scenario, on wall time, CPU time, peak memory and, where both records hold them, instructions. A pair or metric with no record is unmeasured, which is not met. Peak memory is judged as the working set above each side's own idle process (idle_rss_mb, the same binary doing no work, measured in the same record; raw RSS stays recorded and shown), and vxtest's as its own process against the go command, test binaries excluded (owner decisions I1 and I6, 2026-11-22). The section "The 10x floor" of `docs/benchmarks/results.md` lists each peer, corpus, scenario and metric below it, and `mise run bench:verdict` fails while any is listed. A cached vxc run counts against a peer only under the cache fairness rule: the peer has no equivalent cache, or it runs with the cache its users have. A row turns green only through records: once both sides of a `scenarios.json` scenario are recorded with `mise run bench`, that pair replaces the session row of the same pair, corpus and mode.

## The machine

| Part | Value |
|---|---|
| CPU | AMD Ryzen 7 5700X, 8 cores, 16 threads; runs use 4 physical cores |
| Memory | 48 GB of RAM installed; the kernel reports a MemTotal of about 46 GiB because part of it is reserved (firmware, integrated devices) |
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

## The 100-repository run: what it covers

The CI run on 100 public Go repositories times golangci-lint and vxlint on pinned commits, each repository on its own config (or none, then golangci-lint's default linters and the same rules in vxlint). The run of 2026-12-08 is CI run 48100731112, vxc `9ccb1ec9`, golangci-lint 2.15.0 built with Go 1.27.3; every number of it is committed in `acceptance/2026-12-08/bench-summary.json`, its report in `bench-report.md` of the same folder, and the parity run of the same release (CI run 48100708524) in `accept/results/2026-12-08-gha/`.

Each job runs both tools on one GitHub-hosted runner (4 vCPU; the run drew 7 CPU models), in three phases: **cold**, with the Go build cache, both linters' caches and `XDG_CACHE_HOME` emptied, as on a fresh CI runner; **edit**, caches warm, after `const _ = 0` is appended to one Go file; **noop**, an unchanged rerun answered from the caches. The run repeats every job in three waves. A ratio is golangci-lint over vxlint of wall time, CPU time (user plus system) or peak memory, taken within one job so both tools share the machine, and the published ratio of a repository is the median of its waves.

The run publishes ratios for 67 of 100 repositories. A repository counts only when both tools did the same work on it: the same findings, checked before any timing. The other 33 are out of the ratios, not hidden: golangci-lint reported a type-check diagnostic on the runner that the parity check did not treat as the same work (24, including pingcap/tidb), a version 1 config, which the benchmark times only after a separate same-work check of its migration (6), the normalized diagnostics of the tools differ (1, v2fly/v2ray-core), golangci-lint itself fails on the tree and vxc fails the same way (1, mudler/LocalAI), and a parity verdict known only through a documented difference (1, Tencent/WeKnora). A repository outside the 67 shows no ratio, the same rule as a row with no ratio elsewhere on this page.

Every ratio is judged against the A/A noise band of its phase and metric: the same tool run twice in one job, whose largest observed deviation sets the band, with a floor of 5%. A ratio inside the band is a tie, not a win, whatever its median says. The run measured the band on the Go 1.27.3 jobs; the 15 repositories that ran on Go 1.27.4 carry their ratios unjudged; the run also leaves the noop wall and memory ratios of k3s-io/k3s and hashicorp/consul unjudged. On this run every one of the 67 has vxlint ahead in wall and CPU time, cold and after an edit, with the smallest unjudged ratio (2.71x cold, 1.57x after an edit) above the band. The unchanged rerun and peak memory are not one-sided: 27 of the 50 judged noop wall ratios are ties, and vxlint used more memory than golangci-lint on 11 repositories in the noop phase.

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

The verdict says "A faster" or "B faster" only when p < 0.05 and the interval excludes 1; otherwise it says "no significant difference", which is not evidence of equality. In a same-work case several peers are compared with vxlint on the same corpus, so their p-values are adjusted together with Holm's method (see [Statistics of a case](#statistics-of-a-case)). The cold runs of the `golangci-equal-2026-11-22` session used `vxbench run` with three runs per side and carry a ratio of medians only; the cold CI runs of the cases use `vxbench compare -mode cold`, with an interval and a p-value. With three runs per side the smallest two-sided Mann–Whitney p is 0.1, with five 0.008, so a three-run pair reports its ratio and interval but no verdict, however large the gap.

`-ok-exit` lists the exit codes that count as a valid run (default 0 and 1, since a linter exits 1 on findings); a run outside it is dropped and reported. `-reset-a` and `-reset-b` run a command, unmeasured, before every run of that side, such as a cache clean. `-out` writes every raw run as TSV.

## What is measured

`vxbench` reads the kernel's accounting of each child process at `wait4`:

| Column | Source | Caveat |
|---|---|---|
| `wall_s` | Monotonic clock around the child | Includes process start |
| `user_s`, `sys_s` | `rusage` of the child and the descendants it waited for | A daemon a tool leaves running is not counted |
| `maxrss_kib` | `ru_maxrss` | The peak of the largest single process in the tree, not the sum |
| `exit` | Exit status | 1 usually means findings; 2 means a configuration or fatal error |

## Same-work cases

A **case** is one job that vxlint and a well-known Go tool both do: the same rules, on the same files, reporting the same findings. Only then does "N times faster" mean anything, because both programs answered the same question. A tool that checks more, or less, or other files, is a different job, and its time says nothing about ours.

Each case has a vxlint command, one or more **peers** (the other tools, each with a recorded version and configuration), five corpora and two **scenarios**:

| Scenario | What it simulates | How |
|---|---|---|
| `warm` | A developer running the linter again on a machine that has built the project before | The Go build cache (`GOCACHE`) is warm; golangci-lint's result cache is cleaned before every golangci-lint run, so it re-analyses instead of replaying a cached answer. vxlint runs with `-no-cache` for syntax rules; with typed rules its result tiers (`lint/`, `typed/`) are emptied before every run (`vxlint cache clean -results`) and its dependency tier (`typed-deps/`, `load/`) stays warm, as `GOCACHE` does |
| `cold-ci` | A fresh CI runner | Before every run of **both** tools: a fresh `git clone` of the corpus at its pinned commit, an empty `GOCACHE` and an empty golangci-lint cache (`bench/suites/go/cases` has no other cache to empty: revive and forbidigo keep none of their own, staticcheck is not a peer). The clone and the cache cleaning are outside the timer. The module cache (`GOMODCACHE`) stays warm, so no number includes a network download |

No result cache serves an answer in either scenario: golangci-lint's is cleaned or emptied, revive and forbidigo keep none, and vxlint runs with `-no-cache` (the binary of the `cases-2026-11-22` session predates vxlint's per-file result cache and has none). A rerun served from result caches is a different job and, when measured, a separate `cached` scenario with both tools cached.

The configurations live in [`bench/suites/go/cases`](../../bench/suites/go/cases): `golangci-equal.yml`, `golangci-revive.yml`, `revive-exported.toml` and `forbid-noexcl.vxlint.yml`.

### Case 1 · init functions, forbidden calls, denied imports

vxlint runs `vxlint -no-config -rules no-init,forbid-call,deny-import .`; the peer is golangci-lint 2.15.0 with only `gochecknoinits`, `forbidigo` (`analyze-types: true`) and `depguard`, the settings of the Versatile shared configuration (`golangci-equal.yml`), `--max-issues-per-linter=0 --max-same-issues=0`. Parity is `TestGolangciRulesMatchGolangciLint`, one linter at a time.

The three linters exist as stand-alone programs only in part:

| Linter | Stand-alone program | In the case |
|---|---|---|
| `forbidigo` | `github.com/ashanbrown/forbidigo/v2` v2.3.1, the version inside golangci-lint 2.15.0 | Yes, as its own pair: it cannot express golangci-lint's path exclusions, so vxlint runs `forbid-call` with no excluded folders or files (`forbid-noexcl.vxlint.yml`) and forbidigo runs `-tests=false -analyze_types` with the two shared patterns. Parity: `TestForbidCallMatchesForbidigoCLI` |
| `gochecknoinits` | `github.com/leighmcculloch/gochecknoinits` v0.0.0-20210416043744, a different code base from golangci-lint's built-in copy | No: it walks every `.go` file under the path, across nested modules (etcd `api/`, prometheus `documentation/examples`), files excluded by build constraints (hugo `commands/hugo_windows.go`, `magefile.go`) and generated files, and has no option to stop. On etcd it reports 68 init functions where vxlint and golangci-lint report 14 |
| `depguard` | None: v2 is a library, run through golangci-lint only | No |

### Case 2 · doc comments on exported symbols

vxlint's `doc-comment` checks more than any peer: a missing doc comment on an exported symbol, but also doc comments longer than two lines, doc comments on unexported symbols, and every inline, trailing or block comment. It has no option to check less. The peers check, by their documentation and their source:

| Tool and check | What it reports | Overlap with `doc-comment` |
|---|---|---|
| revive 1.17.1 `exported` | An exported function, method, type, const or var without a doc comment (once per declaration group for const and var); a doc comment that does not start with the name; names that repeat the package name. It skips test files, package `main`, methods named `Error`, `Read`, `ServeHTTP`, `String`, `Write`, `Unwrap`, and `Len`, `Less`, `Swap` on sortable types, and treats a doc comment that starts with `Deprecated: ` as missing | The missing doc comment of an exported function, method or type |
| revive `package-comments` | A package with no package comment, or one of the wrong form | None: vxlint does not require a package comment |
| staticcheck 2026.2.2 `ST1000` | A package with no package comment | None |
| staticcheck `ST1020`, `ST1021`, `ST1022` | The **form** of an existing doc comment of an exported function, type, var or const | None: vxlint never reads the first word of a doc comment |
| golangci-lint `revive`, `stylecheck` (staticcheck's ST checks, merged into `staticcheck` in v2) | The same as the tool it wraps | As above |

staticcheck, `ST1000`/`ST1020`/`ST1021`/`ST1022` through golangci-lint, and revive `package-comments` therefore have **no parity** with `doc-comment` and are not peers: on prometheus staticcheck reports 342 `ST1000` and 4 `ST1020` findings and none of them is a missing doc comment on a symbol. The peers are revive and golangci-lint running revive, with `exported` configured to the closest semantics (`disableChecksOnConstants`, `disableChecksOnVariables`, `disableStutteringCheck`). revive runs on the root module only, as vxlint and golangci-lint do: `-exclude vendor/...` and one `-exclude <dir>/...` per nested `go.mod`.

The findings are compared on the **largest common subset**, defined by properties of the declaration and applied identically to both sides (`TestDocCommentMatchesRevive`, `TestDocCommentMatchesGolangciRevive`):

1. Keep the missing-doc findings only: vxlint's `exported X has no doc comment`, revive's `exported function|method|type X should have comment or be unexported`.
2. Normalise both to `file:line: Name` (revive names a method `T.Name`, vxlint `Name`; revive points at `func`, vxlint at the name, on the same line).
3. Drop, on both sides: const and var declarations, files of package `main`, generated files, methods named `Error`, `Read`, `ServeHTTP`, `String`, `Write`, `Unwrap`, `Len`, `Less` or `Swap`, symbols whose doc comment starts with `Deprecated: `, and files the go command does not build for the host (none were found).
4. The two sorted lists must be equal.

The test logs how many findings each clause removed from each side; the counts are in [results.md](results.md). vxlint still runs the whole rule in the timed command, so its time includes the checks no peer makes.

### Case 5 · cold CI

The `cold-ci` scenario of every pair of cases 1 and 2, gathered in one case because it is the one a CI runner pays on every fresh checkout: the typed peers compile every dependency into an empty build cache before they can check anything, and vxlint reads only syntax.

### Parity of the cases

Before any timing, each pair runs its parity test on all five corpora (`VX_PARITY_DIR=<corpus> mise run parity`, with the peer binaries first on `PATH`; a broken `revive` shim from mise must not shadow the real binary). The comparison is on sorted `file:line:col: message` lines, after this normalisation and nothing else:

- paths made relative to the corpus root, golangci-lint's ` (linter)` suffix and `exported: ` prefix removed;
- forbidigo prints `message at path:line:col` and is turned into `path:line:col: message`; the stand-alone forbidigo has no option to skip generated files, so its findings in files `go/ast.IsGenerated` reports as generated are removed and counted (prometheus 7, all in `promql/parser/generated_parser.y.go`; none on the other corpora);
- gochecknoinits prints no column: it is not a peer, so this never applies;
- case 2 applies the subset above.

A pair is published only when the lists are equal on **every** corpus; one difference anywhere drops the peer, with the reason, from that case. The timed command of a stand-alone forbidigo passes the patterns without their messages, because `vxbench compare` splits a command on spaces; the messages change the text of a finding, not the work.

### Statistics of a case

Every pair is a `vxbench compare` with the peer as A and vxlint as B, under the [isolation](#isolation) above: interleaved, four physical cores, `nice 19`, `GOMAXPROCS=4`, the 8 GB cap, the measurement lock (`flock ~/.cache/gvl-bench/measure.lock`), and only once at least 10 GB of memory is available. Every corpus is a private clone at its pinned commit, so no other session can add or change a file under a measurement.

| Scenario | Runs per side | Warm-up |
|---|---|---|
| `warm` | 20 | one discarded pair |
| `cold-ci` | 5 (3 for the typed peers on hugo and kubernetes, where one cold run takes many minutes) | none: every run is cold |

Each history row records the median, the minimum, the 95% bootstrap interval of the median (`ci95`), the median CPU time and peak memory; the vxlint row also records the ratio of medians, its 95% bootstrap interval (`ratio_ci95`) and the two-sided Mann-Whitney p of wall time (`p_value`). Within one case, scenario and corpus the peers form one family, and their p-values are adjusted with Holm's method (`p_holm` in the `cases` of `data.json`), so a claim that every peer is slower holds at 5% for the family, not only for each pair. Cores busy is CPU time over wall time. With 5 runs per side the smallest possible two-sided Mann-Whitney p is 0.008, with 3 runs 0.1: a 3-run cold pair reports its ratio and interval but cannot reach significance, and says so.

Each pair has its own vxlint runs, so a case has one vxlint median per peer; the `cases` block shows each peer against the vxlint runs of its own pair.

## Records: what a published number is

Every number in `results.md` and in the measured blocks of `src/data.json` comes from a record of `history.jsonl`, the one source of truth.

### The record

One line of `history.jsonl` is one measured command on one corpus. A record is immutable: it is never edited or removed, a later record corrects it, and its id is the first 10 hex digits of the SHA-256 of its line. `vxbench results -check` fails when a line present on `origin/main` was changed or removed. The file at a release tag is that release's record set: `git show vX.Y.Z:docs/benchmarks/history.jsonl`.

A correction is a record with `source: correction`, `corrects` (the ids it corrects) and the reason in `note`; with `invalid: true` the records it names are not publishable: every generated table, the verdicts and the report leave them out, a document that cites them fails the check, and the Re-measure list shows them with the reason. The first corrections mark the kubernetes full-run rows of session `usecases-2026-11-22-k8s` invalid (vxlint cached against golangci-lint with its caches reset) and name the binary of the vxfmt 0.1.1-dev gofumpt row.

A record of format 2 (`"v": 2`, written by `vxbench scenario run`) holds every field needed to run it again:

| Field | Holds |
|---|---|
| `scenario`, `command` | The scenario id of `scenarios.json` and its argv, with the `{vxc}`, `{root}` and `{cache}` placeholders unresolved |
| `vxlint_commit`, `tool_version`, `binary_sha256` | The vxc commit built, and the SHA-256 of the binary measured; for a peer, `peers` (the pins of `kit/peers/peers.toml`, checked before the run) and `peer_sha256` |
| `corpus`, `corpus_commit`, `corpus_tree` | The corpus id, its full pinned commit and git tree hash; a checkout at another commit, tree or with local changes fails the run |
| `cache` | The declared cache state of each side, `result=<state>` for the tool's result cache and `build=<state>` for the Go build cache: `none` (no cache: `-no-cache` for vxc, the `reset` paths deleted before every run for a peer), `cold` (deleted before every run) or `warm` (primed once by the `prime` command) |
| `env` | A hash of `/etc/machine-id`, the CPU model, kernel, governor, boost, Go version, the pinned CPUs, `GOMAXPROCS`, `GOGC`, whether ASLR was off (`setarch -R`), the memory ceiling and the load average before and after |
| `lock` | The lock file held for the whole measurement, or `none` |
| `samples` | Every measured run in order: `wall_s`, `cpu_s` (user plus system), `rss_kib` and `instructions` (retired, user space, `perf stat -e instructions:u`) |
| `instructions` | The median of the instruction samples: the headline number |
| `work` | The exact result: exit code, number of output lines and the SHA-256 of the sorted output lines (the corpus path removed). Every run, warm-ups included, must give the same work or the run fails as not deterministic |
| `preliminary` | `true` when the scenario ran outside the measurement lock or with less than its runs |

Records without `v` are legacy (written before 2026-11-23 or imported with `source: import` and a `provenance` that names the raw file they come from). They carry medians, sometimes raw samples, but no scenario, binary hash or pins, so they cannot be run again as they were; the generated Re-measure list of `results.md` counts them per session. After 2026-11-22 every new record must be format 2.

### What is deterministic, what is not, and the tolerances

| Metric | Kind | Tolerance on `mise run bench:verify` |
|---|---|---|
| `work` (exit, output lines, output hash) | Exact, machine-independent | Must be identical |
| `corpus_tree` | Exact | Must be identical |
| `instructions` | Deterministic for one binary on one CPU model: one pinned core, `GOMAXPROCS=1` by the CPU list, `GOGC` fixed, ASLR off | Within 1% of the record (`tolerance` per scenario), compared only when the binary hash is the record's |
| Wall time, CPU seconds, peak RSS | Machine and load dependent | Not verified; always reported with n, median, minimum and every run, labelled as machine-dependent |

Allocation counts and the tools' own work counters (files parsed, packages loaded, binaries linked, tests run) are not recorded yet: they need each tool to report them, and they will join `work` when it does.

### Producing a number

1. Add the scenario to `scenarios.json`: tool, corpus, mode, argv, cache state, CPUs, runs. Build placeholders (`{vxc}` built from `./cmd/vxc`) make the vxc binary part of the record. The runner refuses a scenario whose cache declaration its command does not enforce (a vxc side with no result cache that lacks `-no-cache`, a peer with no result cache and no `reset`, a warm cache with no `prime`) and a pair whose sides differ in whether a result cache serves the answer: equal work is checked before anything runs.
2. `VX_BENCH_LOCK=<lock file> mise run bench -- <scenario-id>...`, from a committed checkout (it refuses uncommitted changes, so the record's commit names the measured source), builds the binaries with `-trimpath -buildvcs=false` (the hash depends on the source and the toolchain only), checks the corpus pin and the peer pins, primes or resets the caches, runs the warm-up and the runs under `taskset`, `nice 19` and the memory ceiling, counts instructions with `perf stat`, and appends one format-2 record per scenario. A scenario with `baseline` measured in the same call gets the ratio, its bootstrap interval and the Mann-Whitney p.
3. Add a table to `tables.json` (the records it selects and its columns) and a `<!-- table:<id> -->` block to `results.md`, then `mise run results`. A table of `results.md` that is not generated must carry `<!-- unbacked: reason -->`, which puts it on the Re-measure list.
4. `mise run check` runs `vxbench results -check` (in `conform:fast`): it fails when `results.md` is stale, a table has neither a block nor an unbacked mark, a session or record cited in `results.md`, this file or the README, or a `session` of `data.json`, is not in `history.jsonl`, a measured object of `data.json` has no session nor `unbacked` reason, a format-2 record lacks a reproduction field, a record dated after 2026-11-22 is not format 2, or a line of `origin/main` was edited.

### Proving a version's number

`mise run bench:verify -- <scenario-id|commit>` re-runs the latest record of each scenario (or every scenario recorded at that commit): it builds vxc at the record's commit in a temporary worktree, checks the same corpus tree and peer pins, runs the same command and fails when the work differs or the instructions drift beyond the tolerance. `conform:fast` runs the scenarios tagged `fast` (small corpora) with `-at head -work-only`: the exact work of the current tree must equal the latest record, so a change of behaviour on those corpora must come with a new record.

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

`mise run bench:engine` runs `BenchmarkLint` ten times per schedule on a generated corpus and writes `bench.out`. Compare two revisions with [benchstat](https://pkg.go.dev/golang.org/x/perf/cmd/benchstat). A change to the engine that slows any schedule by more than the noise benchstat reports is not merged without a reason in its pull request.

## Market use cases

The tables above time one tool on one corpus. The use cases time the same equal-work pair in the situations where a company pays for linting, and turn the measured seconds into money and energy. Each one is a script in `bench/usecases/`, run under the isolation above (`flock` on the measurement lock, `vxbench compare` with `taskset -c 0-3`, `nice 19`, `GOMAXPROCS=4` and a `systemd-run` scope of `MemoryMax=8G`, `MemorySwapMax=0`). The scripts work on clones of the corpora under `~/.cache/gvl-bench/usecases/work`; the corpora themselves are never written.

How large companies run these checks, from the market notes of the study (`studies/go-versatile-lint/notes/vxtest-market.md`, `vxfmt-market.md`, `bench-market.md`, `peers.md` in the research harness): every one that selects work per change also runs everything on a schedule (Google post-submit, Meta every few hours, Microsoft TIA, Shopify every deploy); Uber validates thousands of diffs a day through a merge queue on a Bazel monorepo; CI runners start from a fresh clone and restore build caches when they can, and Go's own test cache misses on a fresh checkout because it keys files by modification time. The five use cases follow that shape.

| Use case | Script | What runs | Statistic |
|---|---|---|---|
| Developer inner loop | `uc1-inner-loop.sh` | kubernetes at `43cbb94ee`, the files of a real merged PR edited again before every run: the most recent of the last 200 PR merges that touched exactly one `.go` file of the root module outside `test/` (`112c4b98a8b`, `pkg/features/kube_features.go`), and the most recent that touched exactly ten (`5ea8f9b0cf0`); both tools lint the smallest set of directories that holds the files, recursively; build and lint caches warm, as on a developer machine. The gofmt, goimports and `go test` runs of the same edit are recorded beside it, with no vxc side until vxfmt and vxtest ship | `vxbench compare`, 20 interleaved runs, bootstrap interval and Mann-Whitney p |
| Pull-request CI | `uc2-pr-replay.sh` | real merged PRs checked out one at a time: 8 prometheus commits from the study's replay list, stratified by changed files, and 4 kubernetes PR merges, stratified the same way from the last 200 first-parent merges; the whole module linted, once with every cache empty (a fresh runner) and once with the build and lint caches restored from a snapshot taken at the pinned head (a runner that restores the cache of `main`) | one run per tool per PR, both from the same checkout; the ratio is the median over PRs of the per-PR ratio, with a seeded bootstrap interval over PRs and an exact two-sided sign test |
| Monorepo full run | `uc3-full-run.sh` | kubernetes, whole module, warm build cache with the lint result cache emptied (20 runs), and cold (3 runs); vxlint always with `-no-cache` (the first session ran it cached, so its rows are invalid) | as in Runs and statistics; cold rows carry no interval |
| Nightly full run | none, derived | the cold full run of the previous row, priced | arithmetic on measured medians |
| Merge-queue throughput | none, derived | PRs per hour one runner validates one at a time: 3600 divided by the median per-PR wall time of the PR-CI rows | arithmetic on measured medians |

Cache state is part of each scenario. The inner loop is a cached rerun on both sides: golangci-lint keeps its build and result caches and misses only on the edited packages, and vxlint keeps its per-file result cache the same way. Pull-request CI on a fresh runner and the cold full run start with every cache of both tools empty; there `VX_NOCACHE=-no-cache` makes the scripts run vxlint without its cache. The vxlint measured in session `usecases-2026-11-22` (main at `048f231`) has no cache, so its warm and cold runs do the same work.

Before any ratio, the findings of both tools are compared line by line for that exact scope and commit (`parity.sh` for the inner loop and the full run; the outputs of the measured runs themselves for the PR replay). A PR whose findings differ, or where golangci-lint fails instead of reporting, is dropped and counted.

Out of every number: the clone, the module download (the module cache stays filled, which favours golangci-lint, the only side that needs modules), restoring the cache (unmeasured, before the timed run), the build and the tests. The use-case session measured the lint pair; its formatter and test rows hold the incumbent's time only. vxfmt and vxtest against their incumbents are measured in their own sections of results.md.

### The economics model

Every money or energy figure is a projection from a measured row, marked as such and kept apart from the measurements. Prices were read from the official pages on 2026-11-22:

| Input | Value | Source |
|---|---|---|
| GitHub-hosted runner, Linux 4-core x64 (`linux_4_core`) | 0.012 USD per minute; each job is rounded up to the whole minute | [GitHub Actions runner pricing](https://docs.github.com/en/billing/reference/actions-runner-pricing) |
| GitHub-hosted runner, Linux 2-core x64 (`actions_linux`) | 0.006 USD per minute | same page |
| Cloud vCPU, Azure `Standard_D4s_v5`, Linux, East US, pay-as-you-go | 0.192 USD per hour for 4 vCPU, so 0.048 USD per vCPU-hour | [Azure Retail Prices API](https://prices.azure.com/api/retail/prices) |
| Energy per busy vCPU | 3.76 W (Azure average maximum, no data-centre overhead added) | [Cloud Carbon Footprint methodology](https://www.cloudcarbonfootprint.org/docs/methodology) |

| Projection | Formula |
|---|---|
| Runner minutes per 1,000 PRs | 1,000 x median wall seconds / 60 |
| GitHub cost, lint as a step | runner minutes x 0.012 USD; the step lives in a job that runs anyway, so no rounding is charged to it |
| GitHub cost, lint as its own job | 1,000 x ceil(median wall seconds / 60) x 0.012 USD |
| Cloud CPU cost | 1,000 x median CPU seconds x 0.048 / 3600 USD; one measured core counted as one vCPU |
| Energy | 1,000 x median CPU seconds x 3.76 W / 3600 / 1000 kWh |
| PRs per runner-hour | 3600 / median wall seconds |
| Developer wait, 100 engineers | 100 x 20 linted edits a day x 21 workdays x median inner-loop wall seconds / 3600 hours |

The assumptions lean against vxc: the four measured cores are physical cores, priced as four cloud vCPUs (two physical cores); the measured machine was loaded, which slows both sides; restoring a multi-gigabyte cache costs the incumbent time that is not counted; the team figures (10 PRs per engineer a month, 20 linted edits a day) are round numbers chosen for the arithmetic, not survey data. The savings apply to this equal workload, not to a project's whole golangci-lint configuration.

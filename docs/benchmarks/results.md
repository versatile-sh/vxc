# Benchmark results

Measured on 2026-11-21 on an 8-core AMD Ryzen 7 5700X with 46 GB of memory, Linux, following [methodology.md](methodology.md): four physical cores, `nice 19`, one warm-up and five runs, median (minimum). A desktop session was running on the machine.

## Go: the same rule, the same findings

Rule `doccomment`, corpora at pinned commits, `vlint` v0.3.1 (go-lint a4a87c7), golangci-lint 2.15.0, Go 1.27.3. Both tools report the same findings, checked by the `parity` test on each corpus.

| Corpus | Findings (both) | gvlint | vlint, warm build cache | vlint, empty build cache | Speedup warm | Speedup cold |
|---|---|---|---|---|---|---|
| prometheus 06170caae, 751 files | 15,381 | 0.152 s (0.134), 0.44 s CPU, 33 MB | 2.33 s (2.20), 6.6 s CPU, 871 MB | 219.7 s, 807 s CPU, 2,989 MB | 15x | about 1,450x |
| cobra adbc881, 36 files | 576 | 0.010 s (0.009), 10 MB | 0.168 s (0.158), 43 MB | 7.24 s, 264 MB | 17x | about 720x |

`vlint` loads every package with types even for a rule that only reads syntax; the cold column is the cost of compiling every dependency into an empty build cache, which is what a fresh CI runner pays.

The parser alone, walking the same files with four threads:

| Corpus | `gvbench probe parse` (gvlint · parse only, floor) | tree-sitter-go 0.25 (`rust/treesitter-probe`) | |
|---|---|---|---|
| prometheus | 0.114 s, 27 MB | 0.464 s, 66 MB | go/parser 4.1x faster |
| cobra | 0.009 s | 0.025 s | go/parser 2.8x faster |

Other linters on the same corpora, warm build cache, different rule sets (no ratio):

| Corpus | `vlint ./...` (all analyzers) | `golangci-lint run` (repository config) | `go vet ./...` |
|---|---|---|---|
| prometheus | 2.46 s, 892 MB | 2.04 s, 167 MB (72.1 s with an empty build cache) | 0.87 s, 143 MB (29.3 s cold) |
| cobra | 0.169 s | 0.573 s | 0.070 s |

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

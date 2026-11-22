# Architecture

vxc is a suite of Go tools: `vxlint` (linter, available), `vxbench` (benchmark and probes, for developers), `vxfmt` (formatter, planned) and `vxtest` (runs only the tests your change affects, without missing a failure, in research). `vxlint` runs each rule with only the information that rule needs. A rule that reads syntax runs on one parsed file at a time and never waits for package loading or type checking. Measured effect: [docs/benchmarks/results.md](docs/benchmarks/results.md).

## Tiers

Every rule belongs to one tier. The engine runs a tier only when an enabled rule needs it.

| Tier | Input | Parallel unit | In this release |
|---|---|---|---|
| **S** (syntax) | One parsed file, no types | File | Yes: `port.SyntaxRule`, `service.Lint` |
| **T** (typed) | Packages type-checked against dependencies held in memory | Package | Measured by `vxbench probe daemon`; no typed rule ships yet |

## A Tier S run

```
source.Files(root)        the go list ./... file set, in lexical order
      │                   skips nested modules, testdata, vendor, "." and "_" names
      ▼
service.Lint              W workers, each with its own token.FileSet
      │   per file:       Build.Load (go env tags, cgo, GOOS, GOARCH) ─► go/parser, or the shallow parse
      │                   ─► every SyntaxRule.Check ─► findings with resolved positions
      ▼
port.SortFindings         file, line, column, rule, message
```

- **One parse per file**, shared by every rule. A rule gets `port.File` (the tree, the source bytes, whether it is a test file, its path, its package import path, its module-relative directory and the module path) and a `port.Report` callback.
- **Two speeds.** When every rule is a `port.BodyRule`, `lint/golang/shallow` scans the file once, cuts each function body down to its comments and hands that text to `go/parser`; the tree has the real declarations, imports, comments, lines and columns, and empty bodies. A file goes to the full parse when a rule needs a body for it: `clock-seam`, `env-root` and `forbid-call` only for a body that names one of their qualified functions, `adr-ref` only for a body with "adr" in a string literal. It also goes there on a lexical error, unbalanced braces, a `//line` directive, a rule that does not declare its needs, or, when a `Filter` is set, a file its `FilterBodies` names (the `//nolint` reader needs the bodies of files that mention `nolint`). Offsets of a shallow tree are shorter than the file's, so the engine rebuilds `Position.Offset` from the line and column; findings are identical to the full parse (`TestShallowPassFindsWhatGoParserFinds`, and the five corpora under the `parity` tag). A syntax error inside a body that scans cleanly is not reported on the shallow path; `-full-parse` (or `full-parse: true`) forces `go/parser` for every file.
- **Findings carry resolved `token.Position` values**, so they outlive the worker's file set. Each file's findings are appended under one lock, once.
- **Build constraints** are decided by `source.Build` from the file name and the leading `//go:build` lines, under the tags, cgo setting, GOOS and GOARCH that `go env` reports. A parity test compares the resulting file set with `go list -json ./...`.
- **Errors are data.** A file that fails to load or parse is listed in `Result.Errors`, printed, and makes the command exit 2.
- **Policy runs after the rules.** With a `Filter`, the engine hands each file's findings to `app`'s filter, which drops those of an `off` rule, sets the severity of the rest from the config and the file, applies `//nolint` and appends unused-directive findings. A rule never learns about levels or directives.
- **Output is deterministic.** Findings are sorted, so the same input gives the same output on any schedule and any worker count.

## Schedules

`service.Schedule` selects how files reach the workers. All four return identical findings (`TestEveryScheduleAndWorkerCountGivesTheSameFindings`); they differ only in time, measured by `vxbench probe schedules`.

| Schedule | How |
|---|---|
| `Pool` (default) | One buffered channel of paths, W workers |
| `PackageBatch` | One directory per channel item |
| `StaticShards` | Worker i takes every file i mod W |
| `GoroutinePerFile` | One goroutine per file behind a semaphore of W |

## Probes

`vxbench probe` measures the parts of a lint run that the engine does not own:

| Probe | Measures |
|---|---|
| `phases` | `packages.Load` with names and imports only, with types for the root packages, and with types for every package from source |
| `schedules` | The doc-comment run under each schedule |
| `parse` | Walk, load and parse with no rule, the parser's own cost |
| `golist` | `go list -deps -json`, the floor of any loader that uses the go command, with or without test variants |
| `typed` | A direct `go/types` loader: one `go list`, then every package parsed and checked in parallel along the import graph; bodies for root packages, optionally for dependencies |
| `analyze` | The typed loader plus a minimal `go/analysis` driver with an in-memory fact store, running errcheck and printf; compare with `errcheck` and `go vet -printf` |
| `parse` | Walk, load and parse with no rule, the parser's own cost, with the garbage collector's CPU share |
| `scan` | Tokenize every `.go` file (vendor and testdata included) with `lint/golang/scan` or `go/scanner`: MB/s, tokens/s, ns/token, allocations and GC share |
| `daemon` | One full load, then re-parse and re-type-check of single packages against the resident dependencies, with one typed rule; latency p50, p90 and max |

`tools/rust/treesitter-probe` is a separate Cargo crate that walks the same file set and parses it with tree-sitter-go, for a parser comparison against `vxbench probe parse`.

## Code layout

One Go workspace (`go.work`) with three modules; dependencies point inward and `bench` imports `lint`, never the reverse. Each module keeps the port, core, service, app and cmd layers it needs. `vxfmt/` and `vxtest/` are planned modules and do not exist yet.

| Module | Folder | Role | Imports |
|---|---|---|---|
| `kit` | `kit/port/` | Contract: `Finding`, `File`, `Report`, `SyntaxRule`, `Clock` | standard library only |
| | `kit/engine/` | Schedules over workers, finding order and the once-per-package rule; no language knowledge | `port` |
| | `kit/config/` | Configuration file parsing, strict validation with lines, rule levels per file | `nolint`, `go.yaml.in/yaml/v3` |
| | `kit/nolint/` | Pure: `//nolint` directive placement, suppression and unused detection | `port`, standard library |
| | `kit/output/` | Pure: text, JSON, SARIF 2.1.0 and GitHub annotation output | `port`, standard library |
| `lint` | `lint/golang/` | Go front end: file walk, build-constraint load, module paths | standard library |
| | `lint/golang/scan/` | A Go scanner that writes a flat token stream into reused buffers; proven against `go/scanner` by the `parity` tag and a fuzz test | standard library |
| | `lint/golang/shallow/` | Per-file choice between the shallow parse and `go/parser`, from the token stream of `scan` | `scan`, `kit/port` |
| | `lint/rules/<rule>/` | The rules, one folder each: pure, no I/O | `kit/port`, `lint/rules/internal` |
| | `lint/rules/internal/` | Where a package sits in its module and where a rule's names are used | standard library |
| | `lint/rules/` | The rule registry (`Build`, `Default`) and the `.vxlint.yml` options and schema | the rules, `kit/config` |
| | `lint/service/` | One run: parse, rule dispatch, an optional `Filter` per file | `kit/engine`, `lint/golang` |
| | `lint/app/` | Composition root: flags, config discovery, the findings filter (levels, nolint) | everything in `kit` and `lint` |
| | `lint/cmd/vxlint/` | Thin main | `lint/app` |
| | `lint/internal/breaking/` | Table-driven scenarios that run the built `vxlint` on broken inputs and environments and assert exit code, stderr and findings | `lint/app` |
| | `lint/internal/bite/` | Bite check, behind the `bite` tag: alters each rule and fails when its golden tests still pass | none |
| | `lint/internal/paritytest/` | Differential test against `vlint`, behind the `parity` build tag | everything |
| `bench` | `bench/probe/` | Adapter: `packages.Load` phases and the daemon recheck | `kit/port`, `golang.org/x/tools/go/packages` |
| | `bench/measure/` | Adapter: child wall, CPU and peak RSS from `wait4`; suite files; history rows | `kit/port` |
| | `github.com/versatile-sh/bench-engine/core/stats` | Statistics for `vxbench compare` and `vxbench mutate`: bootstrap ratio interval, Mann-Whitney, Wilson, McNemar (imported, not part of this repository) | standard library only |
| | `bench/mutate/` | Pure mutators, one strategy per rule: where a known violation can be injected and which line a tool must report | standard library only |
| | `bench/suites/` | Benchmark suite files for the Go and TypeScript comparisons | none |
| | `bench/app/` | Composition root: the benchmark runner, compare, mutate and probes | everything |
| | `bench/cmd/vxbench/` | Thin main | `bench/app` |
| | `tools/rust/treesitter-probe/` | Cargo crate for the parser comparison | tree-sitter, rayon |

Nothing outside `app/`, `cmd/` and tests reads the wall clock: probes and the benchmark runner take a `port.Clock`, and `app/` passes `time.Now`. The generated lint configuration lives in `.config/lint/`.

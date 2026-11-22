# Architecture

go-versatile-lint runs each rule with only the information that rule needs. A rule that reads syntax runs on one parsed file at a time and never waits for package loading or type checking. Measured effect: [docs/benchmarks/results.md](docs/benchmarks/results.md).

## Tiers

Every rule belongs to one tier. The engine runs a tier only when an enabled rule needs it.

| Tier | Input | Parallel unit | In this release |
|---|---|---|---|
| **S** (syntax) | One parsed file, no types | File | Yes: `port.SyntaxRule`, `service.Lint` |
| **T** (typed) | Packages type-checked against dependencies held in memory | Package | Measured by `gvl probe daemon`; no typed rule ships yet |

## A Tier S run

```
source.Files(root)        the go list ./... file set, in lexical order
      │                   skips nested modules, testdata, vendor, node_modules, "." and "_" names
      ▼
service.Lint              W workers, each with its own token.FileSet
      │   per file:       source.Load (build constraints of go/build.Default) ─► go/parser
      │                   ─► every SyntaxRule.Check ─► findings with resolved positions
      ▼
port.SortFindings         file, line, column, rule, message
```

- **One parse per file**, shared by every rule. A rule gets `port.File` (the tree, and whether it is a test file) and a `port.Report` callback.
- **Findings carry resolved `token.Position` values**, so they outlive the worker's file set. Each file's findings are appended under one lock, once.
- **Build constraints** go through `go/build.MatchFile`: a `//go:build windows` file is not linted on Linux, as `go list` sees it.
- **Errors are data.** A file that fails to load or parse is listed in `Result.Errors`, printed, and makes the command exit 2.
- **Output is deterministic.** Findings are sorted, so the same input gives the same output on any schedule and any worker count.

## Schedules

`service.Schedule` selects how files reach the workers. All four return identical findings (`TestEveryScheduleAndWorkerCountGivesTheSameFindings`); they differ only in time, measured by `gvl probe schedules`.

| Schedule | How |
|---|---|
| `Pool` (default) | One buffered channel of paths, W workers |
| `PackageBatch` | One directory per channel item |
| `StaticShards` | Worker i takes every file i mod W |
| `GoroutinePerFile` | One goroutine per file behind a semaphore of W |

## Probes

`gvl probe` measures the parts of a lint run that the engine does not own:

| Probe | Measures |
|---|---|
| `phases` | `packages.Load` with names and imports only, with types for the root packages, and with types for every package from source |
| `schedules` | The doccomment run under each schedule |
| `parse` | Walk, load and parse with no rule, the parser's own cost |
| `daemon` | One full load, then re-parse and re-type-check of single packages against the resident dependencies, with one typed rule; latency p50, p90 and max |

`rust/treesitter-probe` is a separate Cargo crate that walks the same file set and parses it with tree-sitter-go, for a parser comparison against `gvl probe parse`.

## Code layout

Dependencies point inward.

| Folder | Role | Imports |
|---|---|---|
| `port/` | Contract: `Finding`, `File`, `Report`, `SyntaxRule`, `Clock` | standard library only |
| `core/doccomment/` | The doccomment rule: pure, no I/O | `port` |
| `service/` | The engine: schedules, parse, rule dispatch, sorting | `port` |
| `source/` | Adapter: file walk and build-constraint load | standard library |
| `probe/` | Adapter: `packages.Load` phases and the daemon recheck | `port`, `golang.org/x/tools/go/packages` |
| `measure/` | Adapter: child wall, CPU and peak RSS from `wait4`; suite files | `port` |
| `app/` | Composition root: flags, wiring, the real clock | everything |
| `cmd/gvl/` | Thin main | `app` |
| `internal/paritytest/` | Differential test against `vlint`, behind the `parity` build tag | everything |
| `rust/treesitter-probe/` | Cargo crate for the parser comparison | tree-sitter, rayon |

Nothing outside `app/`, `cmd/` and tests reads the wall clock: probes and the benchmark runner take a `port.Clock`, and `app/` passes `time.Now`.

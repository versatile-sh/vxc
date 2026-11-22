# Architecture

vxc is a suite of Go tools: `vxlint` (linter, available), `vxbench` (benchmark and probes, for developers), `vxfmt` (formatter, available) and `vxtest` (runs only the tests your change affects, without missing a failure, available on `main`). `vxlint` runs each rule with only the information that rule needs. A rule that reads syntax runs on one parsed file at a time and never waits for package loading or type checking. Measured effect: [docs/benchmarks/results.md](docs/benchmarks/results.md).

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
- **Two speeds.** When every rule is a `port.BodyRule`, `lint/golang/shallow` parses the file with vxc_parser (`parser/`), which builds the declarations, imports and comments and leaves every function body, function literals included, as its matched braces; the converter hands the rules the go/ast tree with the file's real offsets, lines and columns, and empty bodies. A file goes to `go/parser`'s full parse when a rule needs a body for it: `clock-seam`, `env-root` and `forbid-call` only for a body that names one of their qualified functions, `adr-ref` only for a body with "adr" in a string literal. It also goes there when vxc_parser rejects the file (a lexical error, unbalanced brackets, a syntax error outside the bodies), for a rule that does not declare its needs, or, when a `Filter` is set, for a file its `FilterBodies` names (the `//nolint` reader needs the bodies of files that mention `nolint`). Findings are identical to the full parse (`TestShallowTreeMatchesFullTree`, and the five corpora under the `parity` tag). A syntax error inside a body is not reported on the shallow path; `-full-parse` (or `full-parse: true`) forces `go/parser` for every file.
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
| `scan` | Tokenize every `.go` file (vendor and testdata included) with `parser/scan` or `go/scanner`: MB/s, tokens/s, ns/token, allocations and GC share |
| `parser` | Parse every `.go` file in memory with vxc_parser (`-parser vxc`), vxc_parser plus the go/ast converter (`vxc-goast`), the shallow path (`shallow`) or `go/parser` (`goparser`): MB/s, allocations per file, GC share and peak RSS; `BenchmarkParse` in `bench/probe` times the same four for benchstat |
| `daemon` | One full load, then re-parse and re-type-check of single packages against the resident dependencies, with one typed rule; latency p50, p90 and max |
| `load` | `kit/load` on the pattern, after one `go env -json`: packages, roots, errors, the time of `go env` and of the load; `-cache dir` keeps the GOROOT and module cache packages between runs |

`tools/rust/treesitter-probe` is a separate Cargo crate that walks the same file set and parses it with tree-sitter-go, for a parser comparison against `vxbench probe parse`.

## A vxfmt run

```
walk.Files(paths)          golangci-lint fmt's selection; exclusions.paths, then exclusions.generated
      │
      ▼
kit/engine Pool            W workers, one file each at a time
      │   per file:        cache by stat, then by content hash ─► skip
      │                    format.Pipeline.File:
      │                      single pass: one parse; gci layout check, goimports fix and order check on the tree;
      │                                   gofumpt rules or -s; one print; equal to the input ─► done
      │                      else: gofmt ─► gofumpt ─► goimports ─► gci, each exactly as its command
      ▼
results in walk order      -l, -w, -d, -check or the formatted source; the cache is saved
```

- **Byte-identical by construction.** The chain path runs the reference code itself: `cmd/gofmt` and `x/tools/internal/imports` vendored at their pinned versions by `fmt/internal/vendor`, gofumpt and gci as module dependencies. The single pass only ever answers "unchanged"; its checks are conservative (a comment inside an import block, two import declarations, an unsorted run all send the file to the chain), and `FuzzPipeline` checks it against the chain.
- **No go command.** `gomod` reads go.work, go.mod, `vendor/` and the module cache paths from disk; goimports gets a `Source` that resolves package names and missing imports from the main modules, the build list or `vendor/`, and GOROOT, with a package index persisted per immutable root (module cache, GOROOT) under the user cache directory.
- **The cache** is a map from path to size, modification time and content key in one file per namespace (vxfmt version, pins, Go release, config, project); entries that depended on sibling files carry a stamp of their directory.

## vxc_parser

The `parser` module is vxc's own Go parser. Phases 1 and 2 of its plan are built: the whole grammar, with go/parser's errors and error recovery, function bodies lazy by default and parsed on demand, and a version pass; `vxlint`'s shallow path runs on it through the go/ast converter.

```
parser/scan          tokens as flat arrays (kind, start, end), line directives
      │
parser/syntax        bracket matching and comment groups in one pass over the tokens, then a recursive descent that
      │              follows go/parser's decisions, errors and recovery; with Lazy bodies (the default) a function
      │              body is its matched braces until ParseBody, with All every body is parsed
      ▼
parser/ast           the node store: Kind, Tok (main token), A, B, Parent per node, lists in Extra, names interned
      │              per file, comment groups, line starts; no pointers, buffers reused by the next Parse
      ▼
parser/goast         Convert: the go/ast tree go/parser builds with ParseComments and SkipObjectResolution,
                     with a token.File carrying the same lines and line directives; lazy bodies have no statements
parser/semantic      scopes, symbols and what each identifier refers to in its file, as go/parser's object
                     resolution computes them, in arrays indexed by node id
parser/version       the version pass: the gates that need no types (type alias, generic type alias, type
                     parameters, generic methods, Go 1.13 number literals) with go/types' messages and positions
```

- **One schema.** `parser/internal/schema` lists every node kind, its main token and its fields, and how each maps to go/ast. It generates the kinds, constructors, accessors and setters, the child visitor (`Children`, used by `Walk` and `SetParents`) and the converter (`mise run parser-gen`). The generated files are checked in, and a test fails when they differ from a fresh generation.
- **Errors like go/parser.** A broken file gets the same tree (`BadExpr`, `BadStmt`, `BadDecl`, made-up `_` names) and the same error list: the same messages at the same offsets, the same synchronisation points, the same bailout after ten errors with the line table go/scanner had read by then. Lexical errors interleave as go/scanner reports them because the scanner records which token each one belongs to.
- **Differential oracle.** `parser/internal/differ` parses a file with both parsers and compares the trees field by field, every position as offset, line, column and file (with and without line directives), and the error lists. `Compare` parses every body and requires equal trees and errors, broken files included; `CompareLazy` keeps bodies lazy; `CompareOnDemand` parses every lazy body with `ParseBody`; `CompareVersions` type-checks the file with go/types at go1.13, 1.18, 1.21, 1.22 and 1.27 and requires the version pass to report the same gated errors. `mise run parity-parser` runs it on `GOROOT/src`, `GOROOT/test`, the five corpora and, with `VX_PARSER_MODCACHE`, the module cache; `FuzzParse` runs the first three on arbitrary input.
- **Resolution.** `parser/semantic` walks the store as go/parser's resolver walks go/ast: the same scopes (including the scope a type parameter list leaves open to the following specs of its declaration), the same objects for labels, receiver type parameters and range variables, and the same unresolved identifiers, which a rule reads to tell a package name from a local one. `CompareResolution` checks every identifier's object, kind, declaration and data and the unresolved list against go/parser without `SkipObjectResolution`.
- **Gate table.** A test extracts every version gate from the go/types sources and fails when one appears that neither the version pass nor its list of type-checker gates names.
- **Phases.** Next, vxlint's syntax rules on the store (phase 3).

## Code layout

One Go workspace (`go.work`) with six modules; dependencies point inward: `lint` and `bench` import `parser`, `bench` imports `lint`, never the reverse; `test` imports only `kit`. Each module keeps the port, core, service, app and cmd layers it needs.

| Module | Folder | Role | Imports |
|---|---|---|---|
| `kit` | `kit/port/` | Contract: `Finding`, `File`, `Report`, `SyntaxRule`, `Clock` | standard library only |
| | `kit/engine/` | Schedules over workers, finding order and the once-per-package rule; no language knowledge | `port` |
| | `kit/config/` | Configuration file parsing, strict validation with lines, rule levels per file | `nolint`, `go.yaml.in/yaml/v3` |
| | `kit/nolint/` | Pure: `//nolint` directive placement, suppression and unused detection | `port`, standard library |
| | `kit/output/` | Pure: text, JSON, SARIF 2.1.0 and GitHub annotation output | `port`, standard library |
| | `kit/load/` | Package loader: what `go list -e -deps [-test]` lists, without the go command (see below) | `golang.org/x/mod`, standard library |
| `lint` | `lint/golang/` | Go front end: file walk, build-constraint load, module paths | standard library |
| | `lint/golang/scan/` | Former path of the scanner, aliasing `parser/scan` until its callers move | `parser/scan` |
| | `lint/golang/shallow/` | Per-file choice between vxc_parser with lazy bodies and `go/parser`'s full parse, from the rules' body needs | `parser`, `kit/port` |
| | `lint/rules/<rule>/` | The rules, one folder each: pure, no I/O | `kit/port`, `lint/rules/internal` |
| | `lint/rules/internal/` | Where a package sits in its module and where a rule's names are used | standard library |
| | `lint/rules/` | The rule registry (`Build`, `Default`) and the `.vxlint.yml` options and schema | the rules, `kit/config` |
| | `lint/service/` | One run: parse, rule dispatch, an optional `Filter` per file | `kit/engine`, `lint/golang` |
| | `lint/app/` | Composition root: flags, config discovery, the findings filter (levels, nolint) | everything in `kit` and `lint` |
| | `lint/cmd/vxlint/` | Thin main | `lint/app` |
| | `lint/internal/breaking/` | Table-driven scenarios that run the built `vxlint` on broken inputs and environments and assert exit code, stderr and findings | `lint/app` |
| | `lint/internal/bite/` | Bite check, behind the `bite` tag: alters each rule and fails when its golden tests still pass | none |
| | `lint/internal/paritytest/` | Differential test against the reference linters on real modules, behind the `parity` build tag | everything |
| `parser` | `parser/scan/` | A Go scanner that writes a flat token stream into reused buffers and keeps line directives; proven against `go/scanner` by the `parity` tag and a fuzz test | standard library |
| | `parser/ast/` | The node store, its generated kinds, accessors and visitor, `Walk`, `Each`, the per-file name table | `parser/scan` |
| | `parser/syntax/` | The parser: the whole grammar, comment groups, go/parser's errors and recovery, lazy bodies and `ParseBody` | `parser/ast`, `parser/goast`, `parser/scan` |
| | `parser/version/` | The version pass and its gate table | `parser/ast`, `go/version` |
| | `parser/semantic/` | Scopes, symbols and identifier resolution over the store | `parser/ast`, `parser/scan` |
| | `parser/goast/` | The go/ast converter, generated per node kind | `parser/ast`, `go/ast`, `go/token` |
| | `parser/internal/schema/` | The node schema and its generator | standard library |
| | `parser/internal/differ/` | The differential comparison with go/parser and go/types, and `FuzzParse` | everything in `parser`, `go/parser`, `go/types` |
| `bench` | `bench/probe/` | Adapter: `packages.Load` phases, the daemon recheck and the `kit/load` run | `kit/port`, `kit/load`, `golang.org/x/tools/go/packages` |
| | `bench/measure/` | Adapter: child wall, CPU and peak RSS from `wait4`; suite files; history rows | `kit/port` |
| | `github.com/versatile-sh/bench-engine/core/stats` | Statistics for `vxbench compare` and `vxbench mutate`: bootstrap ratio interval, Mann-Whitney, Wilson, McNemar (imported, not part of this repository) | standard library only |
| | `bench/mutate/` | Pure mutators, one strategy per rule: where a known violation can be injected and which line a tool must report | standard library only |
| | `bench/conformance/` | `vxbench conform`: txtar scenarios run on each vxc tool and its peers, compared after documented normalisers, with each module's `DIVERGENCES.md`; the generators of the scenarios are its tests | `kit/load`, `parser`, the tool binaries and the peers |
| | `bench/suites/` | Benchmark suite files for the Go and TypeScript comparisons | none |
| | `bench/app/` | Composition root: the benchmark runner, compare, mutate and probes | everything |
| | `bench/cmd/vxbench/` | Thin main | `bench/app` |
| | `tools/rust/treesitter-probe/` | Cargo crate for the parser comparison | tree-sitter, rayon |
| `fmt` | `fmt/format/` | One file through the enabled formatters: the single pass, else the chain | `gomod`, `fmt/internal/*`, gofumpt, gci |
| | `fmt/gomod/` | Module context from disk: main modules, build list, vendoring, each file's go.mod, goimports' `Source` and the package index | `fmt/internal/goimports`, `golang.org/x/mod` |
| | `fmt/config/` | `.vxfmt.yml`: strict parsing, defaults, the cache hash | `go.yaml.in/yaml/v3` |
| | `fmt/walk/` | File selection and generated-file matching | standard library |
| | `fmt/cache/` | Files known formatted, by stat and content key | standard library |
| | `fmt/migrate/` | golangci-lint formatter settings to `.vxfmt.yml` | `config`, yaml, toml |
| | `fmt/internal/gofmt/`, `goimports/`, `stdlib/`, `diff/` | Generated from GOROOT and x/tools by `fmt/internal/vendor`, plus a hand-written file that exposes each as a library | standard library, `astutil` |
| | `fmt/internal/paritytest/` | Differential test against the reference binaries, behind the `parity` tag, with the breaking suite in `testdata/breaking` | everything |
| | `fmt/app/`, `fmt/cmd/vxfmt/` | Composition root (flags, environment, config, workers, output modes) and the thin main | everything in `fmt`, `kit/engine` |
| `test` | `test/selection/` | Pure: the trigger class of each changed file, its owning package, the reverse-dependency closure through test imports and the subprocess rule | `kit/load` |
| | `test/gitdiff/` | Adapter: the changed files since a revision or a merge base, from `git diff --name-status --no-renames -z` and `git ls-files --others` | `test/selection` |
| | `test/app/` | Composition root: flags, `go env -json`, `kit/load`, the summary, `go test` with the passthrough flags; the `replay` tag replays etcd and prometheus faults and commits | everything in `test`, `kit/load` |
| | `test/cmd/vxtest/` | Thin main | `test/app` |

## Test selection

`vxtest` turns a change set into a package list in one pass, with no go command until `go test` itself:

```
gitdiff.Since(dir, base, merge)  changed files: diff against the merge base (or --since), plus untracked; renames as delete + add
load.Load(cfg, patterns)         Tests=true, tags from GOFLAGS and the -tags after --
selection.Select                 per file: ignored | module | orphan-go | outside | embed | test | go | build-constraint |
                                 cgo | testdata | data, by owning directory walking up to the nearest package
                                 dependents: reverse edges of every non-test package and recompiled variant
                                 a root is selected if it is a dependent, its tests changed, one of its TestImports or
                                 XTestImports is a dependent, or (a main's closure changed) its tests can run a binary
go test [flags] <selected>       the exit status, standard output and -json stream are go test's
```

- **Ownership is by directory, not by file list,** so a file excluded by build constraints, a deleted file and any non-Go file still reach the package that holds them. A non-Go file in a subdirectory of a root package is `outside`, so a repository whose root is a package does not treat `docs/` or `.github/` as its data.
- **The subprocess rule** comes from the etcd e2e tests, which build `bin/etcd` and never import `server/etcdmain`: a change in the closure of any `main` package selects every test package that imports `os/exec` in its tests or through a non-main helper outside every `main` closure.
- **Fallbacks run everything** with a warning: no git, an unknown revision, no merge base, a load error.
- **Proof.** `mise run replay` re-applies recorded injected faults (an `init` panic in one library file, then a full `go test -run ^$`) and replays the commits whose full `go test -short -count=1` run was recorded; every failing package must be selected.

## Package loading

`kit/load` lists the packages that patterns match and everything they import, with the fields of `go list -e -deps -test -json` that a typed tier reads: import path, name, directory, `GoFiles`, `CgoFiles`, `TestGoFiles`, `XTestGoFiles`, `EmbedFiles`, resolved `Imports`, module, `ForTest`, `DepOnly`, `Standard` and the error. It runs no go command; the caller passes the settings in `load.Config`, built from `go env -json` by `load.FromGoEnv`, so the package reads no environment.

```
load.Load(cfg, "./...")
  modules     go.work or go.mod (golang.org/x/mod/modfile), replace and exclude, vendor/modules.txt;
              versions: the root requirements of a pruned module, else the pruned module graph read from
              GOMODCACHE/cache/download/*/@v/*.mod, as cmd/go's readModGraph does
  match       directory patterns walk the tree: skip testdata, "." and "_" names, nested modules, below vendor
  per package GOROOT (with GOROOT/src/vendor for standard importers), the main modules, then vendor/ or the module
              cache; go/build.ImportDir under explicit GOOS, GOARCH, tags, cgo and go1.N release tags; embed
              patterns resolved like cmd/go; packages load in parallel as their importers find them
  checks      internal/ visibility, import cycles, case-insensitive import path and file name collisions
  tests       "p [p.test]", "p_test [p.test]", "p.test" and the dependencies recompiled for the test, as cmd/go
```

- **Implicit dependencies.** `Imported` holds what the build links: the resolved imports plus `unsafe`, `runtime/cgo` and `syscall` for a cgo package and `runtime` for a main package, as in `cmd/go`; `Imports` keeps the source list with `"C"`. A cgo package is flagged in `Package.Cgo` and needs no `go list` fallback for listing.
- **Errors are data.** An unreadable `go.mod` or `go.work`, or no module at all, fails the load. A missing module (`module x@v is not in the module cache`), a replacement directory that does not exist, an import no module provides, an ambiguous import, a cycle, an internal import and a collision become the package's `Err`, as with `go list -e`. Nothing is fetched.
- **Cache.** With `Config.CacheDir`, the result of reading a directory under `GOROOT/src` or `GOMODCACHE` (immutable trees) is stored under a key of the directory and the build settings and read back on the next load. Main module and `vendor/` directories are always read.
- **Parity.** `mise run parity-load` compares the result with `go list -e -deps -test -json ./...` on cobra, etcd, prometheus, hugo and kubernetes, for the default build, `GOOS=windows` and `-tags=withdeploy,providerless,integration`, with and without the cache: the same package set and, per package, the same name, directory, file lists, imports, module, `ForTest`, `DepOnly`, `Standard` and error presence. The `GoFiles` of a `p.test` package are not compared: `go list` names a generated file in its build cache.
- **Not supported.** The patterns `all`, `std`, `cmd` and `...` wildcards other than a trailing `/...`; `-buildmode`, `-race`, `-cover`, `-linkshared` and `-ldflags=-linkmode=external`, which add implicit dependencies; `exclude` redirection to the next version (an excluded requirement is dropped); the `ignore` directive of `go.mod`; GOPATH mode; overlays.

Nothing outside `app/`, `cmd/` and tests reads the wall clock: probes and the benchmark runner take a `port.Clock`, and `app/` passes `time.Now`. The generated lint configuration lives in `.config/lint/`.

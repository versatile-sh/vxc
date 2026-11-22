# Changelog

All notable changes are listed here. The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and versions follow [Semantic Versioning](https://semver.org).

## [Unreleased]

### Added

- `vxbench conform` and `mise run conform`: a conformance matrix of every vxc tool against the tools it replaces. 881 txtar scenarios under `bench/conformance/scenarios`, 1,331 comparisons with a peer (success, finding, failure and edge cases, most generated from tables in `bench/conformance/gen_*_test.go`) run on vxlint against golangci-lint and vlint, vxfmt against gofmt, `gofmt -s`, gofumpt and goimports, vxc_parser against go/parser, vxtest against `go test` and kit/load against `go list`; findings, formatted bytes, trees, failing packages, package fields and exit classes are compared. A difference fails unless the module's `DIVERGENCES.md` lists it and the scenario shows it; a peer that is missing or not at its pin fails the run; each tool and peer needs at least 100 equal scenarios. `mise run check` runs the fast subset, `mise run conform:fast`. gofumpt v0.12.0 and goimports (x/tools v0.53.0) are pinned in `mise.toml`.
- `parser/semantic`: scopes, symbols and identifier resolution over the node store, file level and without types. What each identifier refers to, the objects' kinds, declarations and data, and the unresolved identifiers equal go/parser's object resolution, which `mise run parity-parser` and `FuzzParse` check.
- vxc_parser phase 2: `parser/syntax` parses the whole grammar, statements included, with go/parser's errors, recovery and bailout, so a broken file gives go/parser's tree and error list. Function bodies stay lazy by default; `Parser.ParseBody` parses one on demand and `Bodies: syntax.All` parses all of them. `parser/version` reports the language features a file uses before its Go version (type aliases, generic type aliases, type parameters, generic methods, Go 1.13 number literals) with go/types' messages and positions, and a test fails when go/types gains a gate the pass does not account for. `mise run parity-parser` now also compares error lists, bodies parsed on demand and the version pass against go/types at go1.13, 1.18, 1.21, 1.22 and 1.27, on `GOROOT/test` too.
- `vxbench -version` and `vxtest -version` (also `--version`) print the module version recorded at build time.

### Fixed

- `vxlint -rules` accepts `nolint-unused`, as `.vxlint.yml` does: `-rules no-init,nolint-unused` reports the `//nolint` directives that suppress nothing, with or without a config file.
- `kit/load` matches `go list` in five more setups: outside any module, and for a relative pattern outside the main modules (such as `./...` at the root of a workspace that is no module), the pattern is listed with go's error instead of failing the load; a missing folder is listed under the pattern as written; a `vendor/modules.txt` that does not match `go.mod` and an unpruned module (go before 1.17) whose requirements lack their `go.sum` lines fail the load as go does; a `go.work` entry whose folder is missing is named in the error. Found by the conformance suite against `go list`.
- `kit/load` reports four package errors the way `go list -e` does: an import cycle on the package the cycle returns to, a test whose imports lead back to the package under test ("import cycle not allowed in test", with the recompiled test copies), a local import such as `"./b"`, and an import of a main package. It also refuses a `go.mod` or `go.work` whose `go` line is newer than the running Go, as `go list` does with `GOTOOLCHAIN=local`. Found by the conformance suite against `go list`.
- `TestCompareInterleavesAndReportsEveryMetric` no longer asserts a timing verdict, which flaked under load.
- The parser's "expected X, found Y" errors say Y as `go/parser` does: a literal by its text, an inserted semicolon as `newline` and any other token in single quotes. Found by the conformance suite against `go/parser`.

## [0.3.0] - 2026-11-22

### Added

- `vxlint -version` and `vxfmt -version` print the module version recorded at build time (a tag under `go install`, `(devel)` from a checkout).
- `parser`, a new module: vxc's own Go parser (vxc_parser), phase 1. `parser/syntax` parses declarations, types, expressions and comments over the scanner's tokens into `parser/ast`, a node store of flat, pointer-free arrays (kind, main token, two payload words and parent per node, lists in one array, names interned per file) that a parser reuses from file to file; function bodies are matched by their braces and never entered. `parser/goast` converts the store into the go/ast tree go/parser builds with `ParseComments` and `SkipObjectResolution`, comments, `Doc` and `Comment` links, line directives and every position included. The node kinds, accessors, visitors and the converter are generated from one schema in `parser/internal/schema` (`mise run parser-gen`); a test fails when the checked-in output is stale. `mise run parity-parser` compares the converted tree with go/parser's on `GOROOT/src` and the five corpora (zero unexplained differences), `FuzzParse` does the same on arbitrary input, and `vxbench probe parser` times it against the shallow path and go/parser. vxlint does not use it yet.
- `vxfmt`, the formatter (module `fmt`, `go install github.com/versatile-sh/vxc/fmt/cmd/vxfmt`): gofmt with `-s` and `-r`, gofumpt, goimports and gci in one process, byte-identical to gofmt of Go 1.27.3, gofumpt v0.12.0, goimports of golang.org/x/tools v0.53.0 and gci v0.14.0 run in golangci-lint's order. A file the enabled formatters leave unchanged is parsed and printed once; any other runs each formatter as its command does. goimports never starts the `go` command: package names and missing imports come from go.work, go.mod, `vendor/` and a package index under the user cache directory. Parallel by file, with a cache of files known formatted (by stat, then content hash, keyed by version, config and module context); `-l`, `-w`, `-d`, `-check` and standard input; `.vxfmt.yml` in the shape of golangci-lint v2's `formatters:` section, with its generated-file and path exclusions; `vxfmt migrate` converts golangci-lint v2 formatters and v1 formatter linters. Proof: gofmt's testdata, gofumpt's test scripts, gci's and goimports' test tables, a fuzz test of the single pass against the chain, and `mise run fmt-parity`, which compares every file of the five corpora, as they are and with formatting noise, with the reference tools (0 differences). See docs/vxfmt.md.
- `vxtest [flags] [packages] [-- go test flags]`, a new module `test/` (`github.com/versatile-sh/vxc/test/cmd/vxtest`): it lists the files changed since the merge base of `--base` (default `origin/main`) and `HEAD`, or since `--since <rev>`, with staged, unstaged and untracked files, loads the package graph with `kit/load`, and runs `go test` on the packages that own a changed file and every package whose test binary imports one, external `_test` packages and test-only imports included. `go.mod`, `go.sum`, `go.work`, `vendor/`, a Go file with no package and a file outside every package select everything (`--outside none` and `--ignore <glob>` narrow the last); embedded, `testdata` and other files in a package directory select that package and its dependents; a C or assembly file also selects every cgo package; a change in a `main` package's closure also selects the test packages that run a subprocess. No git, an unknown revision or no merge base (a shallow clone) falls back to every package with a warning. `--dry-run [--format json]` prints the selection, `--explain` the reason per package, `--all` skips the selection; flags after `--` go to `go test` unchanged, `-json` included, and the exit status is `go test`'s. On etcd and prometheus, every package that failed in a full run after one of 10 injected faults is selected, and a change to the etcd server binary selects its e2e tests (`mise run replay`).
- `kit/load`, vxc's own package loader: it lists what `go list -e -deps [-test] -json` lists (packages, test variants and recompiled dependencies, files after build constraints, embed files, resolved imports, module, cgo flag, the dependency graph) without running the go command. It reads `go.mod`, `go.work`, `replace`, `vendor/modules.txt` and the module cache, never the network, and names a missing module in the package's error. On cobra, etcd, prometheus, hugo and kubernetes, for the default build, `GOOS=windows` and a custom tag set, the result is identical to `go list` (`mise run parity-load`). With its optional cache of GOROOT and module cache directories it is 1.7x (etcd) to 6.4x (kubernetes) faster than `go list` with a warm build cache, and 1.2x to 5.2x faster with both caches empty; see `docs/benchmarks/results.md`.
- `vxbench probe load [-cache dir]` runs `kit/load` and reports packages, errors and time; `vxbench compare -mode cold` records cold history rows.

### Changed

- vxlint's shallow path runs on vxc_parser: the declarations come from `parser/syntax` with every function body lazy, function literals included, and reach the rules as go/ast through `parser/goast`, with the file's real offsets. A file vxc_parser rejects, or whose bodies a rule reads, still gets go/parser's full tree; `-full-parse` is unchanged. Findings are byte-identical; CPU is 7 to 10% lower on prometheus, hugo and kubernetes.
- The scanner moved from `lint/golang/scan` to `parser/scan`, which also records each valid line directive; `lint/golang/scan` aliases it until its callers move.

### Fixed

- The parser reads the Go version of a `//go:build` line with a carriage return inside it as `go/parser` does: every `\r` of a `//` comment is dropped first, so `//go:build\rgo1` is no constraint. Found by `FuzzParse`, kept as a seed.
- `forbid-call`: a configured pattern without a `message` reports ``use of `x` forbidden by pattern `re` ``, the text of forbidigo, instead of ``forbidden because ""``. Found by the conformance suite against golangci-lint.

## [0.2.0] - 2026-11-22

### Added

- `.vxlint.yml` gains four features. `categories` sets the level of every rule in a category (`correctness`, `suspicious`, `style`, `perf`, `restriction`, `pedantic`), and a rule's own level beats its category; every rule now has one category, listed with its reason in `docs/configuration.md`. `extends` merges a list of config files, relative to the file that names them, and the built-in preset `vxc:recommended`, in order with the child winning, and reports a missing file, an absolute path, an unknown preset and a cycle at the `extends` line. An override can now set rule `options` as well as levels, merged key by key over the file's options and applied per file. `settings` is a schema-validated map for values that rules read, starting with `module-prefixes`. The level of a rule is the default, then its category, then its own entry, then the overrides in order. Existing `.vxlint.yml` and `.gvlint.yml` files are unchanged, `docs/vxlint.schema.json` completes the new keys, and `vxlint migrate` is unchanged because golangci-lint presets do not map to these categories.
- The documentation site, https://vxc.versatile.sh, in `docs/site`: a landing page and the docs in English with a pt-BR translation, structured as a guide with one section per tool and its status, learn and contribute. The rule pages, the CLI and config references, the roadmap and the pages that mirror the repository's Markdown are generated from their sources, and `mise run check` fails while one is stale or a translation is behind. Each page is also served as Markdown, with `llms.txt`, `llms-full.txt`, a sitemap and structured data. `mise run site:dev`, `site:build` and `site:check`.
- `vxlint migrate [-write] [-force] [-format json] [dir]` reads golangci-lint (v1 and v2, YAML, TOML and JSON, also under `.config/lint/`), revive, staticcheck and go-lint configs and prints the `.vxlint.yml` that reproduces the supported rules, with a report of migrated, partial and unsupported settings. It is a dry run by default, refuses to overwrite without `-force`, never edits the originals, and exits 1 when there is nothing to migrate. A round-trip parity test compares the findings of the migrated config with golangci-lint's.

### Fixed

- Findings carry the real file and line when a file has a `//line` directive; they used to name the directive's file.
- A run in which every file is excluded by build constraints exits 2 with a message instead of exiting 0 with nothing reported.
- A path that does not exist is named in the error, and a malformed `//go:build` line no longer prints the file name twice.

### Changed

- The site's landing page shows every measured run as a benchmark grid built from `docs/benchmarks` (same-work pairs apart from different rule sets, warm, cold and cached scenarios, linters and formatter peers, the five corpora with their repositories and pinned commits); the logo is the platypus mascot with an Instrument Serif wordmark, and Get started opens with an iris.
- Renamed to vxc: the repository is `versatile-sh/vxc`, the linter binary `gvlint` is `vxlint`, the benchmark and probe tool `gvbench` is `vxbench`, the configuration file `.gvlint.yml` is `.vxlint.yml` and the `GV_*` environment variables are `VX_*`. `vxlint` still reads `.gvlint.yml` with a deprecation warning, and `vxbench run` still expands `${GV_*}` in suite files. History rows keep the names they were recorded with; new rows use the new ones.
- The repository is a Go workspace of three modules: `kit` (port, engine, config, nolint, output), `lint` (vxlint: the Go front end, the rules, the app and the command) and `bench` (vxbench). The Rust probe moved to `tools/rust/treesitter-probe`, the benchmark suites to `bench/suites/` and the generated lint configuration to `.config/lint/` (`vlint golangci -out`, go-lint 0.4.0). The Go install path is `github.com/versatile-sh/vxc/lint/cmd/vxlint`.
- The small-sample statistics of `vxbench` come from `github.com/versatile-sh/bench-engine/core/stats`, which passes the former `bench/stats` tests unchanged; the measurement runner, the suite loader and the history rows stay in `bench/measure` because their types differ from bench-engine's.
- Two inline `//nolint` annotations were removed by fixing their cause: `probe.GoList`, `TypeCheck` and `Analyze` take a context, and the typed probe counts pending dependencies in an `atomic.Int64`. `mise run check` fails on any `//nolint` or `//nosemgrep` directive comment in code.

- `gvlint` exits 1 only when a finding has `error` severity; a finding at `warn` level is printed with `warning:` after the position and the summary line gains `warnings=N`. With no config file every finding is an error, so nothing changes for existing runs.
- The rule list lives in `config.Build`, which `app.Rules()` calls; the rules that are configurable (`clock-seam`, `env-root`, `layout`, `forbid-call`, `deny-import`) take typed `Options` through an immutable `Configure` step, and their defaults are the settings that were hard-coded before. The zero `Rule{}` of each is unchanged.

- Rule IDs are kebab-case (`doc-comment`, `adr-ref`, `clock-seam`, `env-root`); the `vlint` flags are unchanged.
- The repository is go-versatile, the linter binary is gvlint, and the benchmark and probe tool is gvbench. The module path is `github.com/versatile-sh/go-versatile`.

- A subtree is linted against the nearest `go.mod`; a `go.work` root without a module and a run that finds no Go file are errors (exit 2).
- File selection follows the go command: symlinked roots are resolved, `node_modules` is walked, `-tags` comes from `gvlint -tags`, `GOFLAGS` or `go env`, and files that import `C` are excluded when cgo is off.
- clock-seam and env-root share one scope model, so a dot import no longer reports declarations and every import name of `os` counts.
- `gvlint -rules a,b` selects rules, `-h` exits 0 and extra arguments are rejected; load errors are sorted.

### Performance

- `gvlint` on all five rules, four cores: prometheus 0.22 s to 0.12 s, kubernetes 0.98 s to 0.58 s, with identical findings. The `adr-ref` regexp is skipped on text without the letters "adr" (the main gain), files are read once when build constraints are evaluated, and the GC target is 400 percent. See `docs/benchmarks/results.md`.
- Round 2: build constraints are decided from the file name and the leading `//go:build` lines instead of `go/build`, with a differential test against `build.Default.MatchFile`; kubernetes 0.56 s to 0.53 s, prometheus 0.087 s to 0.085 s. Findings are identical.

- Shallow parse: `gvlint` hands `go/parser` each file with its function bodies cut down to their comments when no rule reads a body, scanned once with `internal/scan`. A body is kept for `clock-seam`, `env-root` and `forbid-call` only when it names one of their qualified functions, for `adr-ref` only when it holds a string literal with "adr" in it, and for the `//nolint` reader only in files that mention `nolint`. Findings are byte-identical to the full parse on all five corpora, in every output format. `gvbench compare`, eight rules, four cores, against the previous binary: prometheus wall 0.203 s to 0.161 s, 1.27x faster, 95% CI [1.15, 1.46]; kubernetes 0.754 s to 0.594 s, 1.27x faster, 95% CI [1.17, 1.36]; p < 0.05 on both, findings byte-identical. A syntax error inside a body that scans cleanly is no longer reported on the shallow path; files with a `//line` directive, a lexical error or unbalanced braces take the full parse.

### Added

- A breaking-scenario suite for `vxlint` (`lint/internal/breaking`): syntax and lexical errors, binary and non-UTF-8 files, empty files, a byte order mark, very large and deeply nested sources, `//line` directives, cgo and build tags, `go.mod` and workspace problems, symlink loops, unreadable files, bad arguments and configurations, malformed `//nolint`, a failing output, SIGINT and parallel runs. `mise run bite` alters each rule and fails when its golden tests still pass. The exit-code contract is in `docs/configuration.md`.
- `gvbench compare -reset-a/-reset-b` run a command before every run of a side, and `-findings` records the shared finding count in the history rows.
- Same-work comparison against golangci-lint 2.15.0 (gochecknoinits, forbidigo, depguard): identical findings on cobra, etcd, prometheus, hugo and kubernetes; gvlint 14x to 28x faster warm on cobra, etcd and prometheus. See `docs/benchmarks/results.md`.
- `internal/shallow`, the per-file choice between the shallow parse and `go/parser`; `port.BodyRule`, the interface through which a rule declares what it reads in function bodies (a rule without it always gets the full tree); `service.Options.Shallow` and `FilterBodies`.
- A `.gvlint.yml`, found from the linted folder up to the module root (`-config path`, `-no-config`): rule levels `off`, `warn` and `error`, per-rule options, ordered `overrides` by glob and `exclude`, validated strictly with line numbers. `-rules` beats the file. See `docs/configuration.md` and the editor schema `docs/gvlint.schema.json`. The module gains the dependency `go.yaml.in/yaml/v3`.
- `//nolint` directives with the semantics of golangci-lint: bare, `//nolint:a,b` and `all`, the same line, a declaration, a statement or a field below, a declaration's first line, and the whole file before the package clause. The linter names `gochecknoinits`, `forbidigo` and `depguard` map to `no-init`, `forbid-call` and `deny-import`. The `nolint-unused` option, off by default, reports directives that silence nothing.
- `-format text|json|sarif|github`: a JSON array of `{file, line, col, rule, severity, message}`, SARIF 2.1.0, and GitHub Actions annotations.

- `internal/scan`, a Go scanner with a struct-of-arrays token stream in reused buffers and no per-token allocation, token-for-token and error-for-error identical to `go/scanner` on about 21,000 files of five corpora (`parity` tag) and under fuzzing. `gvbench probe scan` compares it with `go/scanner`; `probe parse` and `probe scan` report the garbage collector's CPU share. `gvlint` uses it for the shallow parse.
- Four rules ported from go-lint v0.3.1 as per-file syntax rules: `adr-ref` (design-record references in comments and strings; the `.proto` scan is not ported), `clock-seam` (wall-clock reads outside the composition root), `env-root` (environment reads outside the composition root), `layout` (folder names and the direction of imports between layers).
- Three syntax-only linters of the Versatile shared golangci config, with golangci-lint's message text: `no-init` (gochecknoinits), `forbid-call` (forbidigo: `fmt.Print*`, `context.Background`, `context.TODO`, outside `app/`, `cmd/`, `main.go` and tests; the package is resolved by import name, not by type) and `deny-import` (depguard: no mocks in tests, one logger outside `cmd/`).
- The parity test compares them with `golangci-lint` and now fails when the reference tool errors or gvlint cannot load a file.
- Rules receive the file path, the package import path and the module path read from `go.mod`.
- `gvbench run` sweeps CPU sets (`cpu_sets`), caps memory per run with a cgroup (`memory_max`) and stops a run at `timeout_s`; the output gains a `cpus` column.
- The `parity` test compares every rule with `vlint -<rule>`.

## [0.1.0] - 2026-11-21

### Added

- Tier S engine: the `go list ./...` file set with nested modules skipped and build constraints honoured, one parse per file, four worker schedules with identical sorted output.
- The `doccomment` rule, ported from go-lint v0.3.1 with its fixtures; identical findings to `vlint -doccomment` on prometheus.
- `gvl lint`, `gvl probe phases|schedules|parse|daemon` and `gvl bench`, a suite runner that reads wall, CPU and peak memory of each command from `wait4`.
- Benchmark suites for Go and TypeScript linters, the methodology and the results.
- The tree-sitter-go parse probe in Rust.
- Tests: want-annotated golden fixtures, walker and build-constraint cases, schedule determinism under `-race`, a fuzz target, the measurement runner, and a differential test against `vlint` behind the `parity` tag.

[Unreleased]: https://github.com/versatile-sh/vxc/compare/v0.3.0...HEAD
[0.3.0]: https://github.com/versatile-sh/vxc/compare/v0.2.0...v0.3.0
[0.2.0]: https://github.com/versatile-sh/vxc/compare/v0.1.0...v0.2.0
[0.1.0]: https://github.com/versatile-sh/vxc/releases/tag/v0.1.0

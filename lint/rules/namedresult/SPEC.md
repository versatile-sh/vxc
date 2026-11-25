# nonamedreturns: black-box specification of golangci-lint 2.15.0

Issue a separate change (task `gpl-nonamedreturns-spec`). The peer is the `nonamedreturns` linter ("Reports all named returns") as golangci-lint 2.15.0 runs it. Everything here was observed by running the `golangci-lint` 2.15.0 binary on fixtures of our own and by reading the public documentation (the linter's README and golangci-lint's `.golangci.reference.yml`). The linter's source code was never opened. A reimplementation (vxc is MIT) works from this file and from the fixtures in `testdata/spec/`.

vxc has no native `nonamedreturns` under `lint/rules/`; `docs/linters-coverage.md` lists it as `missing`. "vxc today" below compares the peer with what `vxlint` does at origin/main (2cda5089).

## Fixtures

`testdata/spec/<NN-case>/` holds one run of golangci-lint each, in the format of the `lll` spec:

| File | Meaning |
| --- | --- |
| `.golangci.yml` | The configuration (version 2). `nonamedreturns` only, `exclusions.generated: disable` unless the case tests it, `issues.max-issues-per-linter: 0`, `max-same-issues: 0`, `uniq-by-line: false` unless the case tests the defaults |
| `go.mod.txt`, `**/*.go.txt` | The sources, stored with a `.txt` suffix so gofmt, vxfmt and the Go tool leave them alone. Materialised by dropping the suffix |
| `NOTE` | One sentence on what the case pins |
| `expected.txt` | Stdout of `golangci-lint run --output.text.path stdout --output.text.print-issued-lines=false --show-stats=false --path-mode=abs ./...`, absolute paths made relative to the case root |
| `expected.json` | Issues of the same run with `--output.json.path stdout`: linter, text, file, line, column, offset |
| `expected.stderr` | Stderr when non-empty |
| `exit` | The exit code: 0 clean, 1 issues, 3 run or configuration error |

`testdata/spec/regen.ts` regenerates every golden from the golangci-lint on PATH (`bun run regen.ts [case-prefix...]`); with `VXLINT=<path>` it also prints the "vxc today" comparison. Two runs give byte-identical goldens. `spec_test.go` is the consistency runner: each case has its files, exit codes agree with the goldens, the text and JSON goldens list the same issues, every message has one of the two known shapes, no blank name is reported, and the reported byte column points at the quoted result name. It does not implement the linter.

## What the linter does

For every function declaration, method and function literal with a body, each **named, non-blank** result is a candidate. A candidate is reported unless a setting exempts it. One issue per name, so `(x, y int)` gives two issues when `uniq-by-line` is off (case 01); with the default `uniq-by-line: true` one issue per line is kept, so `func E() (a, b int, c string)` gives only `a` and the names give separate issues only on separate lines (case 46 runs with it off).

Not candidates (case 01): unnamed results, blank results `_` (alone or beside named ones), interface methods, function types (`type F func() (k int)`, `var vf func() (vv int)`).

### Settings (`linters.settings.nonamedreturns`)

| Key | Type | Default | Effect |
| --- | --- | --- | --- |
| `report-error-in-defer` | bool | false | true removes the error-in-defer exemption: every candidate is reported |
| `allow-unused-named-returns` | bool | false | true replaces the default rule: a candidate is reported only when referenced in the body or filled by a naked return |

Observed value handling:

- `nonamedreturns: null`, both keys `null` and an unknown key (`report-error`) give the defaults (cases 02, 03, 23).
- Both keys are decoded loosely: `"true"`, `"T"`, `1`, `-1`, `0.5` and the YAML hex integer `0x1` mean true; `0` and `""` mean false (cases 10 to 16, 20, 21, 35 to 39, 42, 43). A non-zero number is true whatever its sign or form. Strings appear to go through Go's `strconv.ParseBool` (inferred from the error text and from `"T"` being accepted), so `"0x1"` and `yes` are configuration errors: exit 3, stdout empty, stderr `cannot parse 'linters.settings.nonamedreturns.report-error-in-defer' as bool: strconv.ParseBool: parsing "yes": invalid syntax`, printed twice (`Error: can't load config: ...` and `The command is terminated due to an error: ...`) (cases 17, 18, 22, 40). A list is `expected type 'bool', got unconvertible type '[]interface {}'`, exit 3 (cases 19, 41).
- `nonamedreturns` is not in any default set. With nothing enabled golangci-lint fails with `Running error: no linters enabled`, exit 3 (case 30).

### Default rule: the error-in-defer exemption (case 04; case 05 reports all of them)

A candidate is exempt when all three hold:

1. its type is identical to the built-in `error`; an alias `type E = error` counts, a defined `type myErr error` does not;
2. the same variable is referenced inside a deferred function literal: `defer func() { ... }()`, also when that `defer` sits in a function literal nested in the function (`d12`); not when the deferred call is a plain call taking it (`defer cleanup(&err)`, `d9`), not in a `go func`, not when the defer body declares its own `err :=` (`d10`);
3. the variable is assigned somewhere in the function: a plain or tuple assignment in the body or in the defer, `for _, err = range`, or a `return <values>` (which fills every named result). A named error read in a defer but never assigned and left by a naked `return` is reported (`d2`).

Exemption is per name: in `(n int, err error)` only `n` is reported; in `(e1, e2 error)` with only `e1` in the defer, only `e2` is reported.

### `allow-unused-named-returns: true` (cases 06 to 09)

A candidate is reported when the body references that variable (read or assigned, in a defer too, `return sum`) or when the function has a naked `return` anywhere in its own body, `if` branches included. Otherwise it is allowed. Observations:

- Per name: `(x, y int)` with `x = 1; return x, 2` reports only `x`.
- A naked `return` in a nested function literal fills that literal's results, not the outer function's: the literal's own named result is reported, the outer one is not.
- A shadowing declaration (`sum := 3` in an inner block) is a different variable and does not count.
- The error-in-defer exemption no longer applies (case 07 reports every candidate of the defer fixture), and `report-error-in-defer` has no further effect (case 08 equals case 06).
- Interface methods and function types stay unreported (case 09).

## Issues

| When | Text |
| --- | --- |
| default rule | `named return "<name>" with type "<type>" found` |
| `allow-unused-named-returns: true` | `named return "<name>" with type "<type>" must not be referenced or used by a naked return` |

Position: the result's name identifier (file, line, byte column; case 33 shows columns after multi-byte identifiers and names on their own lines). Linter name `nonamedreturns`, no severity, no suggested fix. Text output form: `path:line:col: text (nonamedreturns)`.

`<type>` is the type expression printed as written in the source, one line, no type information (cases 01, 34, 46): an import alias is kept (`str.Builder`, `xhttp.Handler`), grouped fields and parameters stay grouped (`struct{a, b int}`, `func(a, b int)`), parentheses stay (`chan (<-chan int)`, `(int)`), interface methods keep source order, struct tags are dropped, a type spanning lines prints on one. Examples from the cases: local types unqualified (`Local`, `<-chan Local`), an alias by its alias name (`Alias`, `E`), imported types qualified by package name (`*bytes.Buffer`, `io.Reader`, `fmt.Stringer`), type parameters by name (`T`, `P`), instantiations with `, ` (`*Pair[int, T]`), literal types without spaces inside braces (`struct{A int}`, `interface{M()}`), `func(int) error`, `map[string][]int`, `[2]error`, `any`. Names that shadow builtins or packages are reported as any other (`error error`, `fmt fmt.Stringer`, `int int`).

### Ordering

By file path compared bytewise, then line, then column (case 31): `B.go`, `a.go`, `a_b/a.go`, `sub/b.go`, `z.go`.

### Not reported

- Any run where a package does not type-check: a syntax error, a type error alone or an unresolved import alone in one package gives only the `typecheck` issues and no `nonamedreturns` issue anywhere, not even in a healthy sibling package (cases 28, 29, 44, 45).
- `_test.go` files when `run.tests: false`; by default both in-package and external test files are linted (cases 24, 25).
- Findings silenced by golangci-lint's own processors (case 26: trailing `//nolint:nonamedreturns` on a one-line function, an own-line directive before the function, and a trailing directive on the line of one result in a multi-line list silence it; a directive after the opening `(` of a multi-line result list silences nothing; `//nolint:govet` silences nothing; case 27: the default `exclusions.generated: lax` skips a generated file; case 32: the default `max-same-issues: 3` keeps the first three identical texts and every distinct one).

## vxc today

Measured with `vxlint` built from origin/main (2cda5089) on the 45 fixtures. Reproduce with `VXLINT=<vxlint> bun run testdata/spec/regen.ts`.

Native (`-delegate=false`): `nonamedreturns` is not run. Every fixture gives 0 findings and exit 0; case 28 (syntax error) exits 2.

Delegated (default): vxlint runs golangci-lint for `nonamedreturns` and reprints the findings. Differences from the peer:

1. The ` (nonamedreturns)` and ` (typecheck)` suffixes are not printed. Apart from that, texts, positions, counts and order are identical in every case that exits 0 or 1, the type-error cases 29, 44 and 45 included.
2. Exit codes: a configuration error of the peer (exit 3) is exit 2 (cases 17, 18, 19, 22, 40, 41); a syntax error is exit 1 for the peer and exit 2 for vxlint, which adds its own parse error line (case 28).
3. Case 30 (not enabled): the peer fails with `Running error: no linters enabled`, exit 3; vxlint exits 0.

## Open questions

- Methods with a receiver of a generic type and results named in a function literal inside a generic function were not pinned separately.
- Whether a reference through a pointer taken outside any defer (`p := &err`) counts as "assigned" for the exemption.
- Windows paths were not run (Linux only).

## Open decisions

- Whether a native `nonamedreturns` keeps the peer's silence on packages with type errors, as the parity map says.

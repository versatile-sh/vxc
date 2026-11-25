# gosmopolitan: black-box specification of golangci-lint 2.15.0

Issue a separate change (task `gpl-gosmopolitan-spec`). The peer is the `gosmopolitan` linter ("Report certain i18n/l10n anti-patterns in your Go codebase") as golangci-lint 2.15.0 runs it. Everything here was observed by running the `golangci-lint` 2.15.0 binary on fixtures of our own and by reading the public documentation (the linter's README and golangci-lint's `.golangci.reference.yml`). The linter's source code was never opened. A reimplementation (vxc is MIT) works from this file and from the fixtures in `testdata/spec/`.

vxc has no native `gosmopolitan` under `lint/rules/`; `docs/linters-coverage.md` lists it as `missing`. "vxc today" below compares the peer with what `vxlint` does at origin/main (2cda5089).

## Fixtures

`testdata/spec/<NN-case>/` holds one run of golangci-lint each, in the format of the `lll` spec:

| File | Meaning |
| --- | --- |
| `.golangci.yml` | The configuration (version 2). `gosmopolitan` only, `exclusions.generated: disable` unless the case tests it, `issues.max-issues-per-linter: 0`, `max-same-issues: 0`, `uniq-by-line: false` unless the case tests the defaults |
| `go.mod.txt`, `**/*.go.txt` | The sources, stored with a `.txt` suffix so gofmt, vxfmt and the Go tool leave them alone. Materialised by dropping the suffix |
| `NOTE` | One sentence on what the case pins |
| `expected.txt` | Stdout of `golangci-lint run --output.text.path stdout --output.text.print-issued-lines=false --show-stats=false --path-mode=abs ./...`, absolute paths made relative to the case root |
| `expected.json` | Issues of the same run with `--output.json.path stdout`: linter, text, file, line, column, offset |
| `expected.stderr` | Stderr when non-empty |
| `exit` | The exit code: 0 clean, 1 issues, 3 run or configuration error |

`testdata/spec/regen.ts` regenerates every golden from the golangci-lint on PATH (`bun run regen.ts [case-prefix...]`); with `VXLINT=<path>` it also prints the "vxc today" comparison. Two runs give byte-identical goldens. `spec_test.go` is the consistency runner: each case has its files, exit codes agree with the goldens, the text and JSON goldens list the same issues, every issue has a known message, and the reported byte column points at `Local` (time.Local issues) or at a rune of the named script (string issues). It does not implement the linter.

## What the linter does

Two checks, both needing type information:

1. **Writing systems.** Every string literal (`"..."` and `` `...` ``) whose **source text** contains a rune of a watched Unicode script is reported once.
2. **`time.Local`.** Every use of an object named `Local` that belongs to package `time` is reported.

### Settings (`linters.settings.gosmopolitan`)

| Key | Type | Default | Effect |
| --- | --- | --- | --- |
| `allow-time-local` | bool | false | true turns check 2 off |
| `escape-hatches` | list of string | `[]` | Fully qualified `import/path.Name` of functions and types whose call or composite-literal arguments are exempt from check 1 |
| `watch-for-scripts` | list of string | `["Han"]` | Unicode script names (Go's `unicode.Scripts` keys) watched by check 1 |

`ignore-tests`, a golangci-lint v1 key, is not in the 2.15.0 reference and has no effect: `true` and `false` both lint test files (cases 33, 34). Test files are governed by `run.tests` alone (cases 31, 32).

Observed value handling:

- `gosmopolitan: null`, a key set to `null` and an unknown key (`watch-scripts`) all give the defaults (cases 02, 03, 41).
- `watch-for-scripts: []` gives the default `["Han"]`, not "watch nothing" (case 06). A scalar string is taken as a one-element list (`Cyrillic`, case 07). A duplicate is harmless (case 10).
- `watch-for-scripts` names are case-sensitive Go script names. An unknown name (`han`, `Klingon`, the category `L`, `""`) is a **run error**, not a configuration error: exit 3, stdout empty, stderr `gosmopolitan: invalid Unicode script name: <name>` in a `[runner] Can't run linter goanalysis_metalinter` warning and a `Running error` (cases 08, 09, 13, 44). An integer is turned into its decimal string and fails the same way (`invalid Unicode script name: 1`, case 14). A map is a configuration error: exit 3, `'linters.settings.gosmopolitan.watch-for-scripts[0]' expected type 'string', got unconvertible type 'map[string]interface {}'` (case 15).
- `allow-time-local` is decoded loosely: `"true"`, `1`, `-1`, `0.5` and the YAML hex integer `0x1` mean true, and so does the string `"T"`; `0` and `""` mean false (cases 18, 19, 20, 45, 46, 47, 48, 52). A non-zero number is true whatever its sign or form. Strings appear to go through Go's `strconv.ParseBool` (inferred from the error text and from `"T"` being accepted), so `"0x1"` (case 49), `yes` and `maybe` are configuration errors (`cannot parse 'linters.settings.gosmopolitan.allow-time-local' as bool: strconv.ParseBool: parsing "yes": invalid syntax`, exit 3, cases 21, 22); so is a list (`expected type 'bool', got unconvertible type '[]interface {}'`, case 23).
- `escape-hatches` as a scalar string is a one-element list (case 28); an integer becomes the string `1` and matches nothing (case 29); a map is a configuration error (case 30). Names that do not resolve (a bare `T`, `i18n.U` without the import path, method forms `pkg.Msg.M` and `(pkg.Msg).M`, a missing package) are silently ignored (case 27).
- `gosmopolitan` is not in any default set. With nothing enabled golangci-lint fails with `Running error: no linters enabled`, exit 3 (case 39).

Configuration errors print the error twice on stderr (`Error: can't load config: ...` and `The command is terminated due to an error: ...`); run errors print a warning and an error line.

### Check 1: writing systems

- The text examined is the literal **as written in the source, delimiters included**, not its value. Escapes are not decoded: `"中"`, `"\xe4\xb8\xad"` and `"\U00004e2d"` are not Han (case 25); with `Latin` watched, `"\t"` and `"é"` are reported at the `t` and the `u` (case 11); with `Common` watched every literal is reported at its opening quote, the empty `""` included (case 12).
- Runes are scanned in source order; the first rune that belongs to any watched script decides. One issue per literal, naming that rune's script; the order of `watch-for-scripts` does not matter (cases 04, 05: `"ひら中"` is Hiragana, `"中ひら"` is Han, `"カ한"` is Katakana under both orders).
- Position: the byte offset of that rune, so the column is a byte column (`"é 中 é"` reports at the byte of `中`, case 25; case 43 has literals after multi-byte literals on the same line); in a multi-line raw string, the line and column of the rune inside it (case 25, line 28 column 1).
- Examined: variable and constant initialisers, both operands of a constant concatenation, call arguments, conversions (`[]byte("中")`), map keys, `case` values, literals in generic functions (case 25).
- Not examined: import paths and struct tags (case 11, case 25 line 22), rune literals (`'中'`), comments, identifiers (`var 世界`) (case 01).

Escape hatches (case 26, hatches `i18n.T`, `i18n.Msg`, `i18n.Raw`, `i18n.G`, and `p.Local` in the package under analysis):

- Exempt: every literal anywhere inside the arguments of a call to a hatch function or conversion to a hatch type, at any depth (`i18n.T(fmt.Sprint("癸"))`, a function literal called inside the argument list), and every literal inside a hatch struct literal (`i18n.Msg{...}`, `&i18n.Msg{...}`); a generic hatch called with inferred type arguments (`i18n.G("辛")`); a hatch in the package under analysis.
- Still reported: a non-hatch call next to a hatch (`fmt.Sprint(i18n.T("子"), "丑")` reports only `丑`); a method of a hatch type (`i18n.Msg{}.M("卯")`); a hatch called through explicit instantiation (`i18n.G[string]("壬")`), through parentheses (`(i18n.T)("申")`) or through a variable holding it; composite literals whose type is elided (`[]i18n.Msg{{ID: "己"}}`, `map[string]i18n.Msg{"午": {ID: "未"}}`, both key and value reported).

### Check 2: `time.Local`

Reported at the `Local` identifier (case 24): `time.Local` as a value, through a renamed import (`tt.Local`) and a dot import (`Local`), its address, a method call on it (`time.Local.String()`), an element of a composite literal, an assignment target (`time.Local = time.UTC`), an argument (`In(time.Local)`), and also **the method `time.Time.Local`** (`t.Local()` reports `usage of time.Local`). Not reported: `time.UTC`, `time.LoadLocation("Local")`, a field `Local` of a local variable named `time`.

## Issues

| When | Text | Position |
| --- | --- | --- |
| a literal contains a watched rune | `string literal contains rune in <Script> script` (`<Script>` the Go script name) | the file, line and byte column of the first watched rune |
| `time.Local` | `usage of time.Local` | the `Local` identifier |

Linter name `gosmopolitan`, no severity, no suggested fix. Text output form: `path:line:col: text (gosmopolitan)`.

### Ordering

By file path compared bytewise, then line, then column (case 40): `B.go`, `a.go`, `a_b/a.go`, `sub/b.go`, `z.go`.

### Not reported

- Any run where a package does not type-check: a syntax error, a type error alone or an unresolved import alone in one package gives only the `typecheck` issues and no `gosmopolitan` issue anywhere, not even in a healthy sibling package (cases 37, 38, 50, 51). This differs from `lll`, which still reports beside type errors.
- `_test.go` files when `run.tests: false`; by default both in-package and external test files are linted (cases 31, 32).
- Findings silenced by golangci-lint's own processors (case 35: trailing `//nolint:gosmopolitan`, `//nolint`, `//nolint:all`, own-line `//nolint:gosmopolitan` before a function; `//nolint:govet` silences nothing; case 36: the default `exclusions.generated: lax` skips a file with `// Code generated ... DO NOT EDIT.`; case 42: the default `max-same-issues: 3` keeps the first three identical texts).

## vxc today

Measured with `vxlint` built from origin/main (2cda5089) on the 52 fixtures. Reproduce with `VXLINT=<vxlint> bun run testdata/spec/regen.ts`.

Native (`-delegate=false`): `gosmopolitan` is not run. Every fixture gives 0 findings and exit 0, so every peer issue is missing; case 37 (syntax error) exits 2.

Delegated (default): vxlint runs golangci-lint for `gosmopolitan` and reprints the findings. Differences from the peer:

1. The ` (gosmopolitan)` and ` (typecheck)` suffixes are not printed. Apart from that, texts, positions, counts and order are identical in every case that exits 1, the type-error cases 38, 50 and 51 included.
2. Exit codes: a run or configuration error of the peer (exit 3) is exit 2 (cases 08, 09, 13, 14, 15, 21, 22, 23, 30, 44, 49); a syntax error is exit 1 for the peer and exit 2 for vxlint, which adds its own parse error line and `1 files failed to load or parse` (case 37).
3. Case 39 (not enabled): the peer fails with `Running error: no linters enabled`, exit 3; vxlint exits 0.
4. The peer's stderr is wrapped as `golangci-lint for gosmopolitan: exit status 3: ...`.

## Open questions

- Whether a composite literal of a hatch type nested inside a non-hatch call is exempt (only top-level hatch calls and literals were pinned).
- Whether `Inherited` and other special script names behave like `Common` (only `Common` and `Latin` among the broad scripts were run).
- Windows paths and CRLF-on-disk checkouts were not run (Linux only).

## Open decisions

- Whether a native `gosmopolitan` keeps the peer's surprising cases (the `time.Time.Local` method reported as `usage of time.Local`; escapes not decoded; `watch-for-scripts: []` meaning Han; no issue at all in a package with a type error), the parity map says yes.
- Whether an invalid script name stays a run error (exit 3 at analysis time) or becomes a configuration error at load time; the exit code is the same.

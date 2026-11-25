# blank-assign (golangci-lint `dogsled`): black-box specification (golangci-lint 2.15.0)

The native rule is `blank-assign`, mapped from golangci-lint's `dogsled` (decision 3 of a separate change); this directory is `lint/rules/blankassign/` so the rule lands here. Findings are reported under the rule name `blank-assign`, as `no-init` is for `gochecknoinits`; the golden test renders them with the peer's ` (dogsled)` suffix.

Source of truth: the output of `golangci-lint` 2.15.0 on the fixtures in `testdata/spec/`, plus the linter's public documentation and golangci-lint's reference config. The linter's source code was never opened. Every claim below is either backed by a case (named in backticks) or marked "not observable" or "open".

Regenerate the goldens with `testdata/spec/regen.sh [case]`. `spec_test.go` checks that fixtures, configs and goldens agree (see "Consistency test").

## What it does

Reports an assignment statement whose left-hand side holds more blank identifiers (`_`) than a limit. One finding per such statement. No suggested fix, no severity, no related positions.

Only a statement that sits **directly in the body of a function declaration** is examined. Methods, generic functions, `init` and ordinary functions all count. Everything nested deeper, and everything outside a function declaration, is never examined (see "Scope").

## Setting

| Key | Type | Default | Effect |
| --- | --- | --- | --- |
| `linters.settings.dogsled.max-blank-identifiers` | int | `2` | An assignment is reported when its blank count is strictly greater than this value. |

The count is the number of left-hand-side operands that are the bare identifier `_`. Operands that are not a plain identifier never count: `x.f`, `m[k]`, `*p`, and a parenthesised `(_)` (`parenthesized`). Operands that are other identifiers do not count. The count for `a, _, _ := f()` is 2.

Message uses the count, not the limit, and has no plural handling: `declaration has 1 blank identifiers`.

### Value handling (golangci-lint's config loader, not the linter)

| Written value | Behaviour | Case |
| --- | --- | --- |
| absent, empty `dogsled: {}`, or `null` | default 2 | `settings-default`, `settings-empty-section`, `settings-max-null` |
| `0` | every assignment with at least one `_` is reported | `settings-max-0` |
| `1`, `2`, `3`, `4` | strictly greater than the value is reported; `4` reports nothing on a file whose maximum is 4 | `settings-max-1`, `settings-max-2`, `settings-max-3`, `settings-max-4` |
| negative (`-1`, `-5`) | accepted at run time; every assignment in scope is reported, including ones with 0 blanks (`declaration has 0 blank identifiers`) | `settings-max-negative`, `settings-max-negative-large` |
| `4294967297` | accepted, nothing reported (int is 64-bit) | `settings-max-huge` |
| `9223372036854775808` (beyond int64) | wraps negative: behaves like a negative limit | `settings-max-overflow` |
| `"1"` (quoted number) | accepted, read as 1 | `settings-max-string-number` |
| `""` (empty string) | accepted, read as 0 | `settings-max-string-empty` |
| `1.9` | accepted, truncated to 1 | `settings-max-float` |
| `true` | accepted, read as 1 | `settings-max-bool` |
| `0x1` | accepted, read as 1 | `settings-max-hex` |
| `abc` | `can't load config ... cannot parse ... as int`, exit 3, nothing on stdout | `settings-max-text` |
| a list or a map | `expected type 'int', got unconvertible type`, exit 3 | `settings-max-list`, `settings-max-map` |
| an unknown key under `dogsled:` | ignored by `run`, exit as if absent | `settings-unknown-key` |

Observed by hand with `golangci-lint config verify` (not a golden): a negative value fails the schema (`minimum: got -1, want 0`) and an unknown key under `dogsled:` fails it (`additional properties 'foo' not allowed`); both exit 3. `run` does not verify the schema.

## Behaviour table

Columns: line:col is the start of the statement (the first left-hand operand), 1-based, column counted in bytes (`layout`: `/* 日本語 */ _` puts the finding at byte column 18, an emoji comment shifts it by its UTF-8 length). "End" is not observable: text and JSON output carry only the start position (`Pos.Filename/Offset/Line/Column`), so the span is open.

| Input (default limit 2) | Result | Case |
| --- | --- | --- |
| `x := 1; _ = x` | none (0 or 1 blank) | `basic` |
| `_, _ = f()`, `a, _ := f()` | none (at the limit) | `basic`, `settings-default` |
| `_, _, _ = f()` | `declaration has 3 blank identifiers` at the statement start | `basic` |
| `_, _, _, _ = f()` | `... has 4 ...` | `basic` |
| `_, _, _, _, _ = f()` | `... has 5 ...` | `basic` |
| `a, _, _ := f()` (2 blanks) | none | `basic` |
| `a, _, _, _ := f()`, `_, b, _, _ :=`, `_, _, c, _ :=`, `_, _, _, d :=` | 3 | `basic` |
| `s.a, _, _, _ = f()`, `m["k"], _, _, _ =`, `*p, _, _, _ =`, `arr[0], _, _, _ =`, `(*p), _, _, _ =` | 3 each; non-identifier targets do not count | `basic` |
| `s.a, s.b, _, _ = f()` | none (2) | `basic` |
| `_, _ = m[k]`, `_, _ = <-c`, `_, _ = i.(T)` | none (2) | `basic` |
| right-hand side shape (`1, "s", os.Args, nil`, call, literals) | irrelevant, only the left side is read | `basic` |
| `(_), (_), (_), _ = f()` | counts 1 only; parenthesised blanks are not blank identifiers | `parenthesized` (limit 0) |
| `_,` newline `_,` newline `_,` newline `_ = f()` | one finding at the line and column of the first `_` | `layout` |
| `func F() { _, _, _ = f() }` (body on one line) | reported at the column of the statement | `layout` |
| two statements on one line, both over the limit | two findings on the same line with different columns | `layout` (`uniq-by-line: false`) |

### Scope: what is examined

Reported (statement is a direct child of a function declaration body, `scopes`): plain function, value-receiver method, pointer-receiver method, method on a generic type, generic function, `init`.

Never reported, even over the limit (`scopes`):

- the same statement inside `if`, `for`, `range`, `switch` and type-switch cases, `select` cases, a bare block `{ }`;
- inside an `if` init clause or a `for` init clause;
- inside any function literal: called inline, `go func`, `defer func`, assigned to a variable, or a package-level `var Package = func() int { ... }()` and its single-line variant;
- under a label (`L: _, _, _, _ = f()` is a labeled statement, not an assignment, so it is skipped);
- `var _, _, _, _ = f()` and `var a, _, _, _ = f()` (declarations, not assignments), including at package level;
- `const _, _, _, _ = ...`;
- range clauses: `for _, _ = range x` is a range statement, not an assignment (probed by hand, reported nothing; not kept as a fixture because `gofmt -s` rewrites it);
- a function declaration without a body.

Test files are examined like any file (`tests-included`); `run.tests: false` drops them (`tests-excluded`). External test packages (`package m_test`) are examined.

### Files and packages

| Situation | Result | Case |
| --- | --- | --- |
| type errors in a package (`string = 1`, undefined name) | dogsled still reports; no typecheck issue is printed | `type-error` |
| a syntax error in any file | only `expected operand, found '}' (typecheck)` is printed, and dogsled reports nothing at all, in any package | `syntax-error` |
| `//go:build` tag not enabled, `//go:build ignore`, `_windows.go` on linux | file not analysed | `build-tags-off` |
| `run.build-tags: [special]` | the tagged file is analysed | `build-tags-on` |
| `vendor/`, `testdata/`, `_x/`, `.x/` directories | not analysed; a plain subdirectory is | `ignored-dirs` |
| `//line a.go:3:7` before a statement | the finding carries the remapped file, line and column (the directive's column 7 plus the statement's offset in its line) and the quoted source line is the remapped one | `line-directive` |

Ordering of the text output: files sorted by relative path as a string (`a.go`, `alpha/alpha.go`, `b.go`, `mid/mid.go`, `zeta/zeta.go`), then line, then column (`order`).

### Output format

```
<path>:<line>:<col>: declaration has <N> blank identifiers (dogsled)
<the source line, verbatim>
<spaces up to the column>^
```

then `<K> issues:` and `* dogsled: <K>` (plural "issues" even for 1). With no findings the whole stdout is `0 issues.`. With `print-linter-name: true` the suffix is ` (dogsled)`. The caret line reproduces the line's leading tabs as tabs only when the config prints issued lines; the goldens use `print-issued-lines: true`.

Exit codes: `0` nothing to report, `1` at least one issue (typecheck issues included), `3` configuration error (message on stderr, `stderr.golden`).

### Layers owned by golangci-lint, not by the linter

These shape what a vxc implementation must deliver but are generic to every linter:

- `//nolint` (`nolint`, `nolint-file`): `//nolint`, `//nolint:dogsled`, `//nolint:all`, the trailing-reason form, a list containing `dogsled`, a space after `//` and after the colon, and a different case (`Dogsled`) all silence it; `//nolint:govet` and `//nolint:unused` do not. A directive on the line above a statement silences only that next statement (the one after it is reported); one on the line above a function silences the whole function; a directive separated from the statement by a blank line does nothing; for a statement written over several lines, a directive on its last line does not silence it while one on its first line does. A directive before `package` silences the whole file (`nolint-file`) and only that file.
- `linters.exclusions.rules` by `path` or `text` (`exclusion-rules`).
- Generated files (`generated-*`), the mode set by `linters.exclusions.generated`:
  - `disable` (`generated-disable`): every file is analysed.
  - `lax` (`generated-lax`): drops a file whose header or package comments mention generation in any of the variants tried (`// Code generated ... DO NOT EDIT.`, lowercase `code generated`, `autogenerated file`, `DO NOT EDIT`, a comment after the package clause, a block comment, the package doc, a file named `zz_generated.go` with the canonical header). Keeps a file without such a comment and a file whose only such comment follows its last declaration.
  - `strict` (`generated-strict`), and the default when `exclusions` is absent (`generated-default`, identical output): drops only a file with the canonical `// Code generated ... DO NOT EDIT.` line comment before or in the package doc (canonical, adjacent to `package`, inside the package doc). Keeps lowercase, `autogenerated`, bare `DO NOT EDIT`, block-comment, after-package and trailing variants.

## Implementation (`blank-assign`)

- Native rule `blank-assign` in this directory, off unless a config or `-rules` turns it on (category `pedantic`), as golangci-lint's default set leaves `dogsled` out. `max-blank-identifiers` is `options.blank-assign.max-blank-identifiers` in `.vxlint.yml`; `lint/migrate` maps `dogsled` and `linters.settings.dogsled.max-blank-identifiers`, and `//nolint:dogsled` is an alias of the rule.
- Decisions on the open questions: a negative limit is accepted and reports every assignment in scope (`run`'s behaviour, not `config verify`'s); the loose int decoding is reproduced by `lint/migrate` (`true` is 1, `""` is 0, `1.9` is 1, a quoted number is read, a value beyond int64 wraps to the minimum), and a value that is not a number, a list or a map is a configuration error (`vxlint migrate` fails with golangci-lint's message).
- `lint/app/blankassign_golden_test.go` runs `vxlint` on every case and compares the findings, rendered as golangci-lint prints them, and the exit code with the goldens. 35 of the 41 cases match on stdout and exit code. The 6 that differ are listed with their reason in `dogsledDivergences`: `generated-disable` and `generated-lax` (a separate change, a separate change: `exclusions.generated` is not read; only the strict marker skips a file), `syntax-error` (a separate change: a file that does not parse is a load error of that file only, exit 2, instead of a typecheck issue and exit 1) and `settings-max-text`, `settings-max-list`, `settings-max-map` (a separate change: vxlint exits 2 with its own message, golangci-lint 2.15.0 exits 3).

## Open questions

1. End position: golangci-lint 2.15.0 text and JSON expose only the start. Whether the upstream issue carries an end range internally is not observable from the binary.
2. Negative limits: reproduce `run` (accept, report everything including 0-blank assignments) or `config verify` (reject, exit 3)? The project decides; this spec records both.
3. Loose int decoding (`true` is 1, `""` is 0, `1.9` is 1, int64 overflow wraps): reproduce for drop-in parity or reject as invalid? The goldens record the behaviour; a stricter vxc would be a documented divergence.
4. Naming: decided, native `blank-assign` mapped from `dogsled` (see the top of this file).
5. A `//nolint` directive on the last line of a multi-line statement does not silence it; that is golangci-lint's nolint processor, owned by `kit/nolint/`, not by this rule.
6. Not covered: cgo files (excluded by brief), `go:generate`-driven files, `GOFLAGS`/`GOOS` cross targets beyond `os_windows.go` on linux, `--fix`, `--new*` flags, `severity` rules, `uniq-by-line: true`.

## Consistency test

`spec_test.go` checks, per case: the required files exist and the config prints text to stdout with `uniq-by-line: false` and no limits; stdout and exit code agree (`0 issues.` with exit 0, a summary with exit 1, `stderr.golden` only with exit 3); every finding points inside its source file, quotes the exact source line, sits at the start of a function-body assignment whose `_` count equals the golden's count, is above the limit when the limit is a plain integer, and findings are ordered; and SPEC.md names every case. A `.go.txt` file in a case directory is a source file that gofmt cannot hold (`syntax-error/b.go.txt`); `regen.sh` renames it to `.go` before the run.

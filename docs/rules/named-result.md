# named-result

## Why

A named result is a variable declared in the signature. It lets a bare `return` hide what the function returns, and it can be assigned by a deferred closure far from the `return` that reads it. Naming results only for documentation is also noise when the doc comment already says it. The rule reports what golangci-lint's `nonamedreturns` reports, so a project that bans named results keeps the ban.

Every named, non-blank result of a function, method or function literal with a body is reported, one finding per name, at the name; the same-line dedup that golangci-lint applies by default keeps one finding per line, so `(x, y int)` gives one (two when the names sit on separate lines). Unnamed results, blank results `_`, interface methods and function types are not reported. The message reads `named return "<name>" with type "<type>" found`, the type printed as written in the source (an import alias, grouped names, parentheses and the order of interface methods are kept; struct tags are dropped and a type that spans lines prints on one); name and type are Go-quoted, so a type holding a quote or a backslash, as in `[len("ab")]int`, prints `\"` and `\\`.

- By default an `error` result is exempt when a deferred function literal references it and the function assigns it (a plain assignment, a range, or a `return` with values). A deferred call that takes it by pointer, a `go func` and a deferred closure that declares its own variable do not exempt it.
- `report-error-in-defer: true` removes that exemption.
- `allow-unused-named-returns: true` replaces the default rule: a result is reported only when the body references it or a naked `return` of the function fills it, with the text `named return "<name>" with type "<type>" must not be referenced or used by a naked return`.

Generated files are skipped and `_test.go` files are checked. The rule is off until a file or `-rules` turns it on.

The rule matches the 46 cases of its black-box specification (`lint/rules/namedresult/SPEC.md`) byte for byte in 45. The other one (case 29, a type error beside an unresolved import) is the shared behaviour of vxlint: with `nonamedreturns` as the only typed linter of the run nothing type-checks it, so only the import `typecheck` issue is printed, where golangci-lint also prints the type error; with a typed analyzer (`-typed govet`) both are printed.

## Examples

- incorrect: lint/rules/namedresult/testdata/src/example.com/m/named.go
- correct: lint/rules/namedresult/testdata/src/example.com/m/unnamed.go

## Options

`report-error-in-defer` and `allow-unused-named-returns` are booleans, `false` by default. Read from a `.golangci.yml`, `linters.settings.nonamedreturns` is decoded as golangci-lint decodes a bool: `true`, `"t"`, `"1"` and any non-zero number are on, `false`, `""`, `"0"` and `0` are off, and a string `strconv.ParseBool` rejects is a configuration error.

```yaml
rules:
  named-result: warn
options:
  named-result:
    report-error-in-defer: true
```

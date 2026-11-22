# Writing a rule

A rule is a type that implements `port.SyntaxRule`:

```go
type SyntaxRule interface {
	Name() string
	Check(f File, report Report)
}
```

## Contract

- **Pure.** `Check` reads only `f.AST` and `f.Test`. No I/O, no globals that change, no clock. The engine calls it from many goroutines at once, on files in any order.
- **One file at a time.** A rule that needs another file, a type or a scope that crosses files is not Tier S; it waits for Tier T (see [ARCHITECTURE.md](../../ARCHITECTURE.md)).
- **Report positions inside the file.** `report(pos, format, args...)` takes a `token.Pos` from the tree it was given. The engine resolves it before the file set is reused.
- **Deterministic.** The engine sorts findings, but a rule must still report the same set for the same input every time.
- **Package-scoped findings.** A finding that is true of the whole package, not of one file, is reported from `CheckPackage` (the optional `port.PackageRule`). The engine calls it on every file and keeps each distinct finding once per directory and package name (so `p` and `p_test` each get one), on the lexically smallest file path, a non-test file before a test file. The rule stays pure and never counts files.
- **Skip generated files** with `ast.IsGenerated` when the rule is about style, as `doc-comment` does.

## Layout

```
lint/rules/<rule>/<rule>.go         the rule, package name = folder name
lint/rules/<rule>/<rule>_test.go    the want-annotated golden test and a fuzz target
lint/rules/<rule>/testdata/<case>/  fixture files with // want annotations
```

Register the rule in `rules.Build` (`lint/rules/rules.go`). A rule with settings declares an `Options` struct with `yaml` tags, where the zero value means the shared defaults, and a `Configure(Options)` method that returns a copy of the rule (with an error when an option is invalid); it never reads a global that changes. Add its block to `rules.Options` and to `docs/vxlint.schema.json`, and test the options through `lint/rules/rules_test.go`.

## Tests

1. **Golden fixtures.** Write the cases as Go files under `testdata/`. On the line where a finding is expected, add `// want` and one backquoted regular expression per finding. The test fails on a finding without a matching annotation and on an annotation with no finding. Copy the test of `core/doccomment` as the starting point.
2. **Bite check.** Break the rule on purpose (change a limit, drop a case) and confirm the golden test fails before you open the pull request.
3. **Fuzz.** Seed `FuzzRule` with the fixtures. The rule must not panic on any file `go/parser` accepts.
4. **Parity.** A rule ported from another linter has a differential run on a real module: the same findings, or a written list of the differences and why.

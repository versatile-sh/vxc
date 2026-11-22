# vxlint divergences

Every difference between `vxlint` and a peer that the conformance suites (`mise run conform`) accept. A scenario that shows one names its id after `diverge:`; the runner fails when the id is not listed here or when the scenario no longer differs.

## type-errors

Syntax-only mode (no `-typed`) never type-checks. A file that parses but does not type-check (an undefined name, a wrong argument count) is linted as usual. golangci-lint loads types for the linters that need them, `forbidigo` with `analyze-types` and `depguard`, and then reports a `typecheck` error and none of their findings on that package. With `-typed` vxlint reports the same errors as `typecheck` findings, same text and position (scenario `type-error-typed`). `gochecknoinits` needs no types, and on such a file golangci-lint and `vxlint` agree.

Comparison note: on a non-compiling package without `-typed`, vxlint reports its syntax findings and golangci-lint exits 1 with only `typecheck`; add `-typed` to compare.

## nolint-unused-text

Status: accepted: a vxc feature on top of behaviour that is otherwise identical.

`vxlint`'s `nolint-unused` rule reports a `//nolint` directive that suppresses nothing as `//nolint directive for <rule> suppresses nothing`, naming the vxlint rule; golangci-lint's `nolintlint` says ``directive `//nolint:<linter>` is unused for linter "<linter>"``. Same directives, same positions, different words. The runner checks this: it rewrites the `nolintlint` text into the `vxlint` form and fails the scenario unless everything else is then equal.

## shadowed-import

`forbid-call` resolves `fmt.Println` through the file's imports, without types. A local variable named like an imported package (`fmt := printer{}`) still matches; golangci-lint's `forbidigo` with `analyze-types` sees the variable's type and does not report it. Shadowing an import name is rare and confusing on its own, so the rule stays syntax-only.

## shallow-body-syntax

By default `vxlint` parses only the function bodies a rule needs (see ARCHITECTURE.md, "Two speeds"). A syntax error inside a body that no rule reads is not reported, and the run can end clean; golangci-lint type-checks the package and reports it. `-full-parse`, or `full-parse: true` in `.vxlint.yml`, parses every body, and then both fail.

## rule-name-directive

Status: accepted: a vxc feature on top of behaviour that is otherwise identical.

A `//nolint` directive in `vxlint` accepts the golangci-lint linter names (`gochecknoinits`, `forbidigo`, `depguard`), so existing directives keep working, and also the vxlint rule ids (`no-init`, `forbid-call`, `deny-import`). golangci-lint does not know the vxlint ids, so `//nolint:no-init` suppresses the finding in `vxlint` and nothing in golangci-lint.

## uniq-by-line

golangci-lint keeps one issue per line by default (`issues.uniq-by-line: true`), so `func init() { fmt.Println() }` shows `gochecknoinits` or `forbidigo`, not both. `vxlint` reports every finding. The suites run golangci-lint with `uniq-by-line: false`, which is what makes their findings comparable one by one; one scenario keeps golangci-lint's default to show the difference.

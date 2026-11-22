# vxlint divergences

Every difference between `vxlint` and a peer that the conformance suites (`mise run conform`) accept. A scenario that shows one names its id after `diverge:`; the runner fails when the id is not listed here or when the scenario no longer differs.

## type-errors

Syntax-only mode (no `-typed`) never type-checks. A file that parses but does not type-check (an undefined name, a wrong argument count) is linted as usual. golangci-lint loads types for the linters that need them, `forbidigo` with `analyze-types` and `depguard`, and then reports a `typecheck` error and none of their findings on that package. With `-typed` vxlint reports the same errors as `typecheck` findings, same text and position (scenario `type-error-typed`). `gochecknoinits` needs no types, and on such a file golangci-lint and `vxlint` agree.

Comparison note: on a non-compiling package without `-typed`, vxlint reports its syntax findings and golangci-lint exits 1 with only `typecheck`; add `-typed` to compare.

## nolint-unused-text

Status: accepted: a vxc feature on top of behaviour that is otherwise identical.

`vxlint`'s `nolint-unused` rule reports a `//nolint` directive that suppresses nothing as `//nolint directive for <rule> suppresses nothing`, naming the vxlint rule; golangci-lint's `nolintlint` says ``directive `//nolint:<linter>` is unused for linter "<linter>"``. Same directives, same positions, different words. The runner checks this: it rewrites the `nolintlint` text into the `vxlint` form and fails the scenario unless everything else is then equal.


## rule-name-directive

Status: accepted: a vxc feature on top of behaviour that is otherwise identical.

A `//nolint` directive in `vxlint` accepts the golangci-lint linter names (`gochecknoinits`, `forbidigo`, `depguard`), so existing directives keep working, and also the vxlint rule ids (`no-init`, `forbid-call`, `deny-import`). golangci-lint does not know the vxlint ids, so `//nolint:no-init` suppresses the finding in `vxlint` and nothing in golangci-lint.

## long-patch-line

The new-code flags (`-new-from-rev`, `-new-from-patch` and the others) read a patch line of any length. golangci-lint's filter, golangci/revgrep v0.8.0, reads the patch with a 4,096-byte line buffer and skips the pieces of a longer line, so an added line of 4,096 bytes or more is not new for it and its findings are dropped. `vxlint` counts that line as new. `mise run parity-diff` skips such files and prints how many it skipped (8 file diffs in prometheus's last 300 non-merge commits).

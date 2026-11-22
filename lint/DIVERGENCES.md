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

## unreadable-file

Peer: golangci-lint 2.15.0. A `.go` file without read permission in the walk makes vxlint exit 2 with the open error. golangci-lint skips the file silently, exits 0 and reports nothing for it, so a file that cannot be read is never linted and nothing says so. vxlint treats a file it cannot read as an error because a clean exit would claim a check that did not happen.

Comparison note: with `b.go` at mode 000 next to a clean `a.go`, vxlint exits 2 and golangci-lint exits 0.

## patch-path-forms

`-new-from-patch` reads the paths of a patch the way `git apply` does: a path with no `a/` or `b/` prefix (a plain `diff -u` of two files) and a path followed by a tab and a timestamp (the header of GNU `diff -u`) both name the file. golangci-lint's filter, golangci/revgrep v0.8.0, does not match either form to a file, so its findings on the added lines are dropped and it exits 0. `vxlint` counts the added lines as new and reports them. Scenarios `new-code/no-prefix` and `new-code/tab-after-path`.

## folder-names

A folder whose name is not a valid import path element, such as `a b` or `café`, makes `go list` report a malformed import path, and golangci-lint ends with that error and reports nothing. `vxlint` reads the files of the folder and reports their findings. Scenarios `forbid-call/space-in-dir` and `forbid-call/unicode-package-dir`.

## physical-positions

Status: an explicit option, off by default. By default `vxlint` reports the position a `//line` directive names, as golangci-lint does. With `-physical-positions` it reports the position in the file it read, so an editor jumps to the code that is wrong; the finding and its text are the same. Scenario `forbid-call/line-directive-physical`; the default is pinned by `forbid-call/line-directive` and `deny-import/log-line-directive`.

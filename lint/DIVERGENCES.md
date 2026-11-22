# vxlint divergences

Every difference between `vxlint` and a peer that the conformance suites (`mise run conform`) accept. A scenario that shows one names its id after `diverge:`; the runner fails when the id is not listed here or when the scenario no longer differs.

## type-errors

`vxlint` runs syntax rules on parsed files and never type-checks. A file that parses but does not type-check (an undefined name, a wrong argument count) is linted as usual. golangci-lint loads types for the linters that need them, `forbidigo` with `analyze-types` and `depguard`, and then reports a `typecheck` error and none of their findings on that package. `gochecknoinits` needs no types, and on such a file golangci-lint and `vxlint` agree.

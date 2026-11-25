# adr-ref

## Why

A reference such as `ADR-0005` or `docs/adr/0003-x.md` in code sends the reader to a document that lives elsewhere, changes on its own schedule and is not checked by the compiler. State the behaviour in the code, in names and in the doc comment, and keep the decision record outside the repository.

The rule matches `adr` followed by an optional `-` or space and a number (`ADR-0005`, `adr 12`, `PL-ADR-001`), and an `adr/` or `adrs/` path segment, in comments, string literals and import paths, test files included. Words such as `address` or `adrenaline` do not match. Generated files are skipped. Comments of `.proto` files under the linted folder are read too (string literals there are not), skipping nested modules, `testdata`, `vendor` and folders that start with `.` or `_`.

## Examples

- incorrect: lint/rules/adrref/testdata/src/example.com/m/core/core.go
- correct: lint/rules/adrref/testdata/src/example.com/m/api/v1/v1.pb.go

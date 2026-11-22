# no-init

## Why

`func init()` runs when the package is imported, in an order the importer does not control, and it cannot take arguments or return an error. Its side effects (registering a driver, reading a file, setting a global) happen in every program and every test that imports the package, whether it wants them or not. Do the work in a constructor or a `Register` function that `main` calls.

A method named `init`, a local variable named `init` and a function named `Init` are not reported. Generated files are skipped. `_test.go` files are checked, as golangci-lint's `gochecknoinits` does.

## Examples

- incorrect: lint/rules/noinit/testdata/src/example.com/m/init.go
- correct: lint/rules/noinit/testdata/src/example.com/m/gen.go

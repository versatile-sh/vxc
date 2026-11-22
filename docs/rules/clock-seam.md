# clock-seam

## Why

A function that calls `time.Now` has an input the caller cannot see or set. Its result changes with the wall clock, so a test of it either sleeps, accepts a range, or cannot check the value at all. Read the time in one place, the composition root, and pass a clock (an interface or a `func() time.Time`) to the code that needs it; a test then passes a fixed clock.

The rule allows the call where the clock is wired or faked: the top-level folders in `allow-dirs` (`app/` and `cmd/` by default), every `main` package, every `_test.go` file, test kits (a package folder whose name ends in `test`), and clock packages (a folder or package name that starts or ends with `clock`). A function value counts as a read: `var now = time.Now` is reported.

## Options

```yaml
options:
  clock-seam:
    allow-dirs: [app, cmd, wiring]
```

## Examples

- incorrect: lint/rules/clockseam/testdata/m/service/service.go
- correct: lint/rules/clockseam/testdata/m/app/app.go
- correct: lint/rules/clockseam/testdata/m/clock/clock.go
- correct: lint/rules/clockseam/testdata/m/service/service_test.go

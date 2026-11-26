# forbid-call

## Why

Library code that prints with `fmt.Print*` writes to the process's standard output: the caller cannot redirect it, silence it, or keep it out of a machine-readable stream. `context.Background` and `context.TODO` below the entry point drop the caller's deadline and cancellation, so a request that was cancelled keeps running. Take a writer or a logger, and take the `context.Context` from the caller.

The patterns are regular expressions tested on the qualified name of a call or a function value, such as `fmt.Println`. The package is resolved through the file's imports, so a renamed or dot import is still matched. The qualifier of a package is the name goimports assumes for its path, so `gopkg.in/yaml.v3` is `yaml` and `github.com/mattn/go-isatty` is `isatty`. Generated files are always allowed. `_test.go` files are checked, as golangci-lint's `run.tests` (default true) does, unless you set `tests: false`. The folders in `exclude-dirs` and the file base names in `exclude-files` are allowed too.

## Options

A list you give replaces the default list. To keep the defaults and add one, write all of them:

```yaml
options:
  forbid-call:
    patterns:
      - match: '^fmt\.Print.*$'
        message: write through an injected writer or logger
      - match: '^context\.(Background|TODO)$'
        message: inherit the caller context
      - match: '^os\.Exit$'
        message: return an error to main
    exclude-dirs: [app, cmd, tools]
    exclude-files: [main.go]
    tests: false
```

## Examples

- incorrect: lint/rules/forbidcall/testdata/src/example.com/m/use.go
- correct: lint/rules/forbidcall/testdata/src/example.com/m/app/app.go

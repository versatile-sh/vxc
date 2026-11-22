# env-root

## Why

An environment read deep in a package is a hidden input: the same call behaves differently on each machine, and a test must change process-wide state to reach a branch, which `t.Setenv` forbids in parallel tests. Read the environment once, in the composition root, turn it into typed configuration, and pass the values down.

The rule reports `os.Getenv`, `os.LookupEnv` and `os.Environ`, called or taken as values, under any import name of `os`. It allows them in the top-level folders in `allow-dirs` (`app/` and `cmd/` by default), in `main` packages, in `_test.go` files and in test kits (a package folder whose name ends in `test`). `os.Args` is not reported.

## Options

```yaml
options:
  env-root:
    allow-dirs: [app, cmd, config]
```

## Examples

- incorrect: lint/rules/envroot/testdata/src/example.com/m/store/store.go
- correct: lint/rules/envroot/testdata/src/example.com/m/app/app.go
- correct: lint/rules/envroot/testdata/src/example.com/m/store/store_test.go

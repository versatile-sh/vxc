# deny-import

## Why

Some imports are a project decision rather than a bug. The two default lists hold the decisions of the shared config: no mock-generation framework in tests (`gomock`, `testify/mock`), because generated mocks assert call sequences and break on every refactor while a hand-written fake checks behaviour; and one logger outside `cmd/`, `log/slog`, because a second logging library means a second format, a second level scheme and a second place to configure output.

A `deny` entry is an import path prefix, so `go.uber.org/zap` also denies `go.uber.org/zap/zapcore`; end it with `$` to match one path exactly, as `log$` does so that `log/slog` stays allowed. `files` limits a list to `tests`, `sources` or `all` files, and `skip-dirs` names folders it does not apply to, matched against every folder of the module-relative path.

## Options

A `lists` you give replaces both default lists:

```yaml
options:
  deny-import:
    lists:
      - name: no-mocks
        files: tests
        deny:
          - {pkg: github.com/golang/mock, message: write a hand fake}
      - name: no-orm
        files: sources
        skip-dirs: [tools]
        deny:
          - {pkg: gorm.io/gorm, message: use database/sql}
```

## Examples

- incorrect: lint/rules/denyimport/testdata/src/example.com/m/a_test.go
- correct: lint/rules/denyimport/testdata/src/example.com/m/cmd/x/b.go

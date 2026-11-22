# layout

## Why

The rule enforces one module layout, so that a folder name says what a package may depend on:

| Folder | Holds | May import (inside the module) |
|---|---|---|
| `port/` | Interfaces and contracts | `port/`, `schema/`, `api/` |
| `core/` | Domain logic | `core/`, `port/`, `schema/` |
| `schema/` | Data shapes | `schema/` |
| `api/` | Wire types | `api/`, `schema/` |
| `service/`, adapter folders | Implementations of the ports | Anything except `app/` and `cmd/` |
| `app/` | The composition root | Anything except `cmd/` |
| `cmd/` | Entry points | Anything |

Nothing imports `cmd/`, and only `cmd/` and `main` packages import `app/`. Test files are exempt from the import directions, not from the folder names. Imports from outside the module are not checked.

Names such as `utils`, `common`, `pkg` or `domain` say what kind of code a folder holds, not what it is for, so the rule reports them at the module root and under `internal/`. It also reports a layer folder under `internal/`, such as `internal/core`. The folder finding is reported once per package, on its first file.

## Options

`forbidden-folders` replaces the list of banned folder names. The import directions are fixed.

```yaml
options:
  layout:
    forbidden-folders: [utils, common, helpers, pkg]
```

## Examples

- incorrect: lint/rules/layout/testdata/m/core/core.go
- incorrect: lint/rules/layout/testdata/m/utils/utils.go
- correct: lint/rules/layout/testdata/m/core/core_test.go

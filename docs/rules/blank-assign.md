# blank-assign

## Why

`a, _, _, _ := f()` throws three results away and names none of them: the reader has to open `f` to see what was dropped, and a change to `f`'s results goes unnoticed. Keeping the number of blanks small pushes the call toward a struct, a narrower function or a named result.

The rule reports what golangci-lint's `dogsled` reports, with the same text: an assignment that sits directly in the body of a function declaration (a function, a method, a generic function or `init`) and has more blank identifiers on its left than `max-blank-identifiers`, with `declaration has N blank identifiers` at the start of the statement. Only a plain `_` counts; `s.f`, `m[k]`, `*p` and `(_)` do not. Statements nested in `if`, `for`, `switch`, `select`, a block or a function literal, `var` and `const` declarations, range clauses and labelled statements are never examined. Generated files are skipped. `_test.go` files are checked.

The rule matches the 41 cases of its black-box specification (`lint/rules/blankassign/SPEC.md`) byte for byte except where vxlint's shared behaviour differs, the same for every rule: `exclusions.generated` is read as `strict` (golangci-lint's default is `lax`, and `disable` lints generated files), and a package that does not parse fails that file only, with an error and exit 3, instead of golangci-lint's typecheck issue and exit 1.

## Examples

- incorrect: lint/rules/blankassign/testdata/src/example.com/m/assign.go
- correct: lint/rules/blankassign/testdata/src/example.com/m/fits.go

## Options

`max-blank-identifiers` is the most blank identifiers an assignment may hold; an assignment is reported when it has strictly more. The default is 2. A negative value is accepted, as golangci-lint's `run` accepts it, and reports every assignment in scope, even one with no blank. Read from a `.golangci.yml`, `linters.settings.dogsled.max-blank-identifiers` is decoded as golangci-lint decodes it.

```yaml
rules:
  blank-assign: warn
options:
  blank-assign:
    max-blank-identifiers: 1
```

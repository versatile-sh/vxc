# decl-groups

## Why

A file that scatters its `import`, `const`, `type` or `var` declarations, or leaves them as one-liners, is harder to scan than one that keeps each kind together in a parenthesised block. Each check is its own option and none is on by default, so the rule asks only what a project chose: `*-require-single-*` wants at most one top-level declaration of a kind per file, `*-require-grouping` wants every declaration of a kind in parentheses.

The rule reports what golangci-lint's `grouper` reports. A declaration counts as grouped when it uses parentheses, whatever it holds: `var (A = 1)` and `const ()` are grouped. Only top-level declarations are read, per file; declarations inside functions are not. `import "C"` is an ordinary ungrouped import.

- A single check reports `should only use a single [global ]'K' declaration, N found` at the keyword of the second declaration of the kind, and one more finding at each later one. Grouped and empty declarations count.
- A grouping check reports `should only use grouped [global ]'K' declarations` at the keyword of the first ungrouped declaration, and one more finding at each later ungrouped one.
- The extra findings read `grouper(related information): found here`, as in golangci-lint: they are findings of their own, so `//nolint` and exclusions apply to each one. When a `//line` directive puts a declaration in another file than the one reported, its extra finding moves onto the first.
- A position is the keyword, so a doc comment does not move it. Generated files are skipped, `_test.go` files are checked.

The rule gives, on 35 of the 39 cases of its black-box specification (`lint/rules/declgroups/SPEC.md`), the same findings (file, line, column, message and order) and the same exit code as golangci-lint; the test does not compare vxlint's own text format, which differs from golangci-lint's. Three of the others differ only in the order of findings at one position (golangci-lint's own order there is unstable from 13 findings in a run), and one is the shared behaviour of vxlint: a file that does not parse is a load error.

## Examples

- incorrect: lint/rules/declgroups/testdata/src/example.com/m/repeated.go
- correct: lint/rules/declgroups/testdata/src/example.com/m/grouped.go

## Options

The eight options are booleans, `false` by default: `import-require-single-import`, `import-require-grouping`, `const-require-single-const`, `const-require-grouping`, `type-require-single-type`, `type-require-grouping`, `var-require-single-var` and `var-require-grouping`. The rule is off until a file or `-rules` turns it on. Read from a `.golangci.yml`, `linters.settings.grouper` is decoded as golangci-lint decodes it: `true`, `"t"`, `"1"` and any non-zero number are on, `false`, `""`, `"0"` and `0` are off, and a string `strconv.ParseBool` rejects is a configuration error.

```yaml
rules:
  decl-groups: warn
options:
  decl-groups:
    import-require-grouping: true
    var-require-grouping: true
```

# max-line-length

## Why

A line that does not fit the editor or the review pane is read in pieces: the end of a condition, a second argument or a trailing comment scrolls out of view. A maximum keeps every line readable at once.

The rule reports what golangci-lint's `lll` reports, with the same text. The length is counted in runes, not bytes or display columns: an accented letter, a CJK character and an emoji count one each, and each tab counts `tab-width` wherever it is in the line. A CR before the line feed is not counted; trailing blanks and a byte-order mark are. Comments, strings and code count alike, except a line that starts with `//go:` or `import` at column 1 (`//go:generate`, `import "x"`, `importantNote`, a plain prefix, not a keyword), which is never reported, and the lines of an import block (a line starting with `import` and ending with `(`, up to a line that is exactly `)`). Both prefixes are tested after tabs are expanded to `tab-width`, so with `tab-width: 0` a leading tab vanishes. Generated files are skipped. `_test.go` files are checked.

Like `lll`, the rule reads at most 65,535 bytes per line. A longer line ends the check of its file: it is reported as `line is more than 65536 characters` at the line before it, and the run fails with an error when it is the first line of the file or when `line-length` is 65,536 or more, as golangci-lint's run does.

The rule matches 58 of the 64 cases of its black-box specification (`lint/rules/maxlinelength/SPEC.md`) byte for byte except where vxlint's shared behaviour differs, the same for every rule: `exclusions.generated` is read as `strict` (golangci-lint's default is `lax`, and `disable` lints generated files), a `//nolint` directive covers the ranges of vxlint's `//nolint` reader, a package that does not parse fails that file only instead of the whole run, a config that enables no linter runs clean, and a run error exits 2 where golangci-lint exits 3.

## Examples

- incorrect: lint/rules/maxlinelength/testdata/src/example.com/m/long.go
- correct: lint/rules/maxlinelength/testdata/src/example.com/m/fits.go

## Options

`line-length` is the maximum: a line is reported when it is strictly longer. `tab-width` 0 makes tabs count nothing; a negative `tab-width` is a configuration error. Read from a `.golangci.yml`, `linters.settings.lll` gives both options, decoded as golangci-lint decodes them.

```yaml
rules:
  max-line-length: warn
options:
  max-line-length:
    line-length: 100
    tab-width: 4
```

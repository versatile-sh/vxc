# file-header

## Why

A project that requires a licence or copyright notice at the top of every file needs a check that the notice is there and has not drifted. The rule compares the first comment of each file with a template you give and reports the first difference. It reports what golangci-lint's `goheader` reports, so a project that enforces a header keeps the check.

The header is the first comment group of the file, when it comes before the `package` clause. A comment after the clause, or none, is `Missed header for check` at 1:1. Comment markers are removed, one blank after `//` goes with them, trailing blanks go, runs of blank lines collapse to one, and leading and trailing blank lines are dropped. A `//go:...` directive line is not text. A block comment that opens the group is the whole header and the lines after it are ignored. A header made only of directives, or an empty `//` group, is not checked.

The text is compared with the template from its start, one difference at a time, one finding per file:

- `Actual: <rest of the header line>` and `Expected:<rest of the template line>` at the first differing character.
- `Missed string: <rest of the template>` when the header ends first, `Unexpected string: <rest of the header>` when the template does.
- `Expected:<value>, Actual: <rest of the header line>` when a `const` value or `{{ YEAR }}` differs, and `Pattern <regexp> doesn't match.` when a `regexp` value finds nothing.

`{{ NAME }}` is a value, spaces optional and the name case-insensitive. `YEAR`, `YEAR-RANGE` (`((20\d\d\-YYYY)|(YYYY))`), `MOD-YEAR` and `MOD-YEAR-RANGE` are built in; the last two use the year of the file's modification time. A `const` is matched as literal text and a `regexp` is searched, not anchored, from where the comparison stands: text before the match is skipped. Values may name other values. A name nothing defines, or an unclosed `{{`, makes the rest of the header match anything, as in golangci-lint.

Generated files are skipped and `_test.go` files are checked. The rule is off until a file or `-rules` turns it on, and with no template it reports nothing.

The rule matches the 33 cases of its black-box specification (`lint/rules/fileheader/SPEC.md`) byte for byte in 31. The other 2 are a choice of vxlint: two values that refer to each other are a configuration error naming the cycle (exit 3) where golangci-lint overflows the stack and the Go runtime exits 2, and settings without the linter enabled run nothing. golangci-lint offers a suggested fix with each finding; vxlint has no fixer yet, so this rule has none.

## Examples

- incorrect: lint/rules/fileheader/testdata/src/example.com/m/headless.go
- correct: lint/rules/fileheader/testdata/src/example.com/m/headed.go

## Options

`template` is the header text without comment markers, one line per line. `values.const` and `values.regexp` map names to text. Read from a `.golangci.yml`, `linters.settings.goheader` maps to these: `template-path` is read when the configuration is read, from the run folder, with `${config-path}` and `${base-path}` (both the directory of the configuration file) expanded, and its text, trimmed, becomes `template`; `template` wins when both are set; a number is its decimal text, `true` is `1` and a `null` value drops its key.

```yaml
rules:
  file-header: error
options:
  file-header:
    template: |-
      Copyright {{ YEAR }} {{ COMPANY }}
      SPDX-License-Identifier: MIT
    values:
      const:
        COMPANY: ACME
```

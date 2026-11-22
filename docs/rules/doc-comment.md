# doc-comment

## Why

A doc comment is the contract of an exported symbol: `go doc` and editors show it to every caller. Kept to two lines, it states what the symbol does and stays true longer. Every other comment is reported: an inline, trailing or block comment inside code usually explains what better names or a smaller function should say, and it goes stale without failing anything.

What it reports: an exported declaration with no doc comment, a doc comment longer than two lines, a doc comment on an unexported symbol or group, and every inline, trailing and block comment. What it accepts: a header comment before the `package` clause, a doc comment on a group of declarations, directives such as `//go:generate` and `//nolint:rule`, and the `// Output:` block of an example function. Generated files are skipped.

## Examples

- incorrect: lint/rules/doccomment/testdata/port/port.go:46-71
- correct: lint/rules/doccomment/testdata/port/port.go:1-9
- correct: lint/rules/doccomment/testdata/port/port.go:13-17
- correct: lint/rules/doccomment/testdata/port/port.go:78-82

# max-line-length (golangci-lint `lll`): black-box specification of golangci-lint 2.15.0

The native rule is `max-line-length`, mapped from golangci-lint's `lll` (decision 3 of a separate change); this directory is `lint/rules/maxlinelength/` so the rule lands here. Findings read through a golangci config keep the peer's linter name `lll`. The native name is a proposal until it is confirmed.

Issue a separate change (task `gpl-lll-spec`). The peer is the `lll` linter ("Reports long lines") as golangci-lint 2.15.0 runs it. Everything here was observed by running the `golangci-lint` 2.15.0 binary on fixtures of our own and by reading golangci-lint's documentation. The linter's source code was never opened. A reimplementation (vxc is MIT) works from this file and from the fixtures in `testdata/spec/`.

Premise correction: vxc has no native `lll` under `lint/rules/` (the directory holds adrref, clockseam, denyimport, doccomment, envroot, forbidcall, layout, noinit). `docs/linters-coverage.md` lists `lll` as `missing`. "vxc today" below therefore compares the peer with what `vxlint` does at origin/main (1ebd260a).

## Fixtures

`testdata/spec/<NN-case>/` holds one run of golangci-lint each:

| File | Meaning |
| --- | --- |
| `.golangci.yml` | The configuration (version 2). `lll` only, `exclusions.generated: disable` unless the case tests it, `issues.max-issues-per-linter: 0`, `max-same-issues: 0`, `uniq-by-line: false` unless the case tests the defaults |
| `go.mod.txt`, `**/*.go.txt` | The sources, stored with a `.txt` suffix so gofmt, vxfmt and the Go tool leave them alone. Materialised by dropping the suffix (`go.mod.txt` becomes `go.mod`) |
| `NOTE` | One sentence on what the case pins |
| `expected.txt` | Stdout of `golangci-lint run --output.text.path stdout --output.text.print-issued-lines=false --show-stats=false --path-mode=abs ./...`, absolute paths made relative to the case root |
| `expected.json` | Issues of the same run with `--output.json.path stdout`: linter, text, file, line, column, offset |
| `expected.stderr` | Stderr when non-empty (warnings, errors; stack traces replaced by `<stack trace omitted>`) |
| `exit` | The exit code: 0 clean, 1 issues, 3 run or configuration error |

Two macros expand inside the `.txt` sources (in the runner test and in `regen.ts` alike): `{{rep STRING N}}` repeats STRING N times, `{{byte HH}}` is one raw byte (hex). They give exact byte control (CR, form feed, invalid UTF-8, a BOM, lines near 64 KiB) without storing megabytes.

`testdata/spec/regen.ts` regenerates every golden from the golangci-lint on PATH (`bun run regen.ts [case-prefix...]`); with `VXLINT=<path>` it also prints the "vxc today" comparison. `spec_test.go` is the consistency runner: it checks that each case has its files, that exit codes agree with the goldens, that every golden line has the documented shape, that the reported file and line exist in the fixture, that the stated maximum equals the configured one and that the stated length equals an independent recount (runes, with each tab counting as `tab-width`). It does not implement the linter.

## What the linter does

Per Go file of each analysed package, `lll` reads the file as text, split on LF, and reports one issue for every line whose length exceeds `line-length`. It looks at no AST and no comment structure: a comment, a string, a raw string and code are alike.

### Settings (`linters.settings.lll`)

| Key | Type | Default | Effect |
| --- | --- | --- | --- |
| `line-length` | int | 120 | The maximum. A line is reported when its length is strictly greater |
| `tab-width` | int | 1 | How many characters each tab counts as |

Observed value handling (cases 02, 04, 05, 42 to 48, 53 to 57):

- Only an absent key or YAML `null` (`line-length:` with no value) gives the defaults (120 and 1), case 02. An empty string is not empty: `line-length: ""` and `''` give 0 (every non-empty line is reported, cases 53, 54), and `line-length: true` gives 1 (case 55). `tab-width: ""` is 0 too: tabs count as nothing (case 57).
- A hexadecimal integer is accepted: `line-length: 0x10` is 16 (case 56).
- `0` is literal: every non-empty line is reported, with `maximum of 0 characters`. `-1` is literal too: every line, empty ones included, `The line is 0 characters long, which exceeds the maximum of -1 characters.`
- `tab-width: 0` counts tabs as nothing. A negative `tab-width` panics inside the linter (negative repeat count): the whole run stops with exit 3 and no issue, even when the file has no tab (case 08). A huge `tab-width` with no tab changes nothing.
- A quoted integer (`"20"`) is accepted; `20.5` is truncated to 20.
- A non-integer (`abc`, `x`) is a configuration error: exit 3, stderr `cannot parse 'linters.settings.lll.line-length' as int: ...`, no output on stdout.
- An integer beyond int64 wraps to the minimum int64 (-9223372036854775808): every line is reported, with that number printed as the maximum.
- An unknown key under `lll` (`linelength`) is ignored.
- `lll` is not in any default set. With nothing enabled golangci-lint fails with `Running error: no linters enabled`, exit 3 (case 49).

### Line length

The length of a line is, in order:

1. the line is the bytes between LFs (a final line without LF counts as a line); one CR directly before the LF is removed, so CRLF files measure like LF files; a second CR, a lone CR, a form feed or a vertical tab inside or at the end of a line count as one character each (case 12);
2. each Unicode code point counts 1: precomposed and combining accents, CJK and emoji alike, with no regard for display width; each byte of invalid UTF-8 counts 1 (invalid UTF-8 also fails the package load, see "Not reported");
3. each tab counts `tab-width` characters, wherever it is in the line (no tab stops: `// 12345678<TAB>5` with width 4 is 16 long, case 06);
4. nothing else is trimmed: trailing blanks count (case 16); a UTF-8 BOM at the start of line 1 counts as one character (case 14); a CR-only file is a single line (case 13).

The line is reported when length > `line-length`.

## Issues

Two shapes, both with the linter name `lll` and no severity, no suggested fix, no range (a single position):

| When | Text | Position |
| --- | --- | --- |
| length > `line-length` | `The line is N characters long, which exceeds the maximum of M characters.` (N the length above, M the setting as a signed decimal) | the file, the line number, column 1 (JSON offset is the byte offset of the line start) |
| the scan hits a line too long for its buffer (below) and `line-length` < 65536 | `line is more than 65536 characters` | the file, the number of the last line scanned successfully (the over-long line is the next one), column 1 |

Text output form: `path:line:col: text (lll)`. golangci-lint's own flags change the suffix and the path style, not the issue.

### The scan limit (cases 33 to 41)

Lines are read with a buffer of 65536 bytes: a line plus its LF fits when it is at most 65536 bytes, counted in bytes (`é` is two), CR included. That is a line of 65535 bytes before the LF (case 33 passes; case 37 shows the CR counting; case 38 the bytes).

When a line does not fit:

- If `line-length` < 65536, the scan stops there: the issue "line is more than 65536 characters" is reported at the last line scanned (column 1) and nothing after it in that file is read, so later long lines of that file are not reported. The file's earlier issues stay, and when the last scanned line was itself too long its length issue comes first (case 41, `d.go`). Other files are unaffected (case 41).
- If `line-length` >= 65536 the scan error is fatal: `lll: can't scan file <abs path>: bufio.Scanner: token too long`, exit 3, no issue from any linter (case 35).
- If the over-long line is the first line of the file the linter panics with `invalid line number 0 (should be >= 1)`: exit 3 (case 40).

### Never reported

- Lines that start (column 1, no leading blank) with `//go:`: `//go:generate`, `//go:build`, `//go:embed`, `//go:noinline`, `//go:` alone, whatever follows. The test is textual, so a raw-string line that starts with `//go:` is skipped as well, while (at the default `tab-width`) `\t//go:...`, `// go:...`, `//   go:...`, `/*go:...*/`, `//gofmt:...`, `//go ...`, `//export`, `//lint:ignore` and a trailing `//go:...` after code are all measured (case 17).
- Lines that start (column 1, no leading blank) with `import`, a plain prefix: `import "x"`, `import _ "x" // long`, `importantNote ...` (cases 59, 62). A line that starts with `import` and ends with `(` opens a block: every line after it is silent up to and including the first line that is exactly `)`. ` )` (leading blank), `)` followed by a backquote, trailing blanks after `)` and `import ( // c` (does not end with `(`) do not close or open (cases 60, 61, 62, 65 for CRLF). The `import` prefix is tested before the block state: a line starting with `import` inside an open block resets it to "ends with `(`", so an `importZZ` line closes the block and the next long line is measured (case 66), and under `tab-width: 0` an alias such as `\timporter "strings"` inside a real block does the same (case 67). Both prefix tests, and the `(` and `)` tests, run on the line after tabs are expanded to `tab-width`: with `tab-width: 0` a leading tab vanishes, so `\t//go:...`, `\timport...`, `import (\t` and `\t)` behave as without the tab (case 63); with `tab-width: 4` they are measured (case 64). The test is textual, so lines of a raw string are covered too.
- Files the loader does not analyse: `_`- and `.`-prefixed files and directories, `testdata`, `vendor`, non-Go files (`.txt`, `.md`), files excluded by build constraints for the active tags and GOOS (case 30, 31, 32).
- `_test.go` files when `run.tests: false`; they are linted by default, including external test packages (cases 24, 25).
- Packages that do not parse. A syntax error anywhere stops the whole run's linters: only the syntax errors are printed (`a.go:3:9: expected ')', found '{' (typecheck)`), with no `lll` issue even for healthy packages (case 26). Invalid UTF-8 behaves the same (case 28). Type errors and unresolved imports do not stop `lll` (case 27).
- Findings silenced by golangci-lint's own processors (these run for every linter, not in `lll`, but the rewrite's output must match end to end): `exclusions.generated`, `exclusions.rules`, `//nolint`, `max-same-issues`, `max-issues-per-linter`, `uniq-by-line`.

### Positions after `//line` directives (cases 18, 19)

Positions come from the file's line table, so Go `//line` directives apply: the report uses the directive's file name and line. Observed: `//line other.go:100` makes the next physical line report as `other.go:100` with no column (the text output shows `other.go:100:` and the next lines `other.go:101:`, `other.go:102:`, column 0); `//line f.go:200:7` makes the next line `f.go:200:7` and the one after `f.go:201:1`; the block form `/*line f.go:50*/` on its own line maps the next line to 51 with no column; a leading space in the file name is kept (` x.go:50`). Not effective: `//line :50` (no name, no column), `// line ...`, an indented `\t//line ...`. `//line :50:3` keeps the file and gives `a.go:50:3`. The directive line itself is measured at its own mapped position as any other. Reported files are not resolved against the disk (golangci-lint only warns on stderr when it cannot read the mapped file to print the source line).

### Ordering

Issues are sorted by file path compared bytewise as a whole string, then line, then column (case 32, 52): `B.go` before `a.go`, `a.b/a.go`, `a.go`, `a/a.go`, `a_b/a.go`, `sub/b.go`, `sub/deep/f.go`, `sub/z.go`, then `é.go`. Within a file by line ascending. Two issues on one line (a length issue and the too-long marker) keep the length issue first. Dot- and underscore-prefixed and `testdata` paths never appear.

### `//nolint` (case 20)

Shared golangci-lint behaviour, listed because it decides what `lll` prints. For the fixture (`a.go`, max 10), reported lines are 19, 27 and 29; silenced are 3 to 6, 8, 12 and 13, 18, and the doc comment of `h`. Observations: a trailing `//nolint:lll`, `//nolint` or `//nolint:all` on a top-level `var` covers its line and also the next line when that begins another declaration (line 6, a `nolint:govet`, is silenced by the directive on line 5); an own-line `//nolint:lll` before a `func` covers the whole function; inside a function it covers the next statement only; a trailing directive in a composite literal covers its own line only; `package p //nolint:lll` and an own-line directive above `package` do not silence the file; a directive for another linter (`govet`) silences nothing on its own. This is the area of a separate change (`kit/nolint`).

### `exclusions.generated` (cases 21 to 23)

Generic as well. `lax` skips a file when any comment, before or after the package clause, contains "code generated", "do not edit" or "autogenerated file" in any letter case (`a1` to `a9`, `b2`, `b4`, `b7` skipped; a marker inside a raw string, "This file is generated", `// Generated by tool`, `// @generated` do not skip). `strict` skips only a comment before the package clause that matches `// Code generated ... DO NOT EDIT.` exactly (`a1`, `a2`, `b2`); `a3` (lower case), `a7` (trailing text), `a8` (block comment), `a9` (no space) are linted. `disable` lints all.

## Behaviour table

| Input | Output |
| --- | --- |
| 120-character line, default settings | nothing |
| 121-character line, default settings | `a.go:L:1: The line is 121 characters long, which exceeds the maximum of 120 characters. (lll)` |
| `\t` + 116 characters, default | nothing (tab = 1); 117 reports 121 |
| Tab, `tab-width: 4`, `\t// 1234` max 10 | 11 characters: reported |
| `世界` x 15 plus `// ` (max 30) | 33 runes: reported; width ignored |
| CRLF file | CR not counted |
| line starting `//go:generate` ... | nothing, whatever the length |
| `\t//go:generate ...` | measured and reported if long (silent with `tab-width: 0`) |
| line starting `import`, or inside `import (` ... `)` | nothing, whatever the length |
| line of 65536 bytes with LF, `line-length` 50 | `line is more than 65536 characters` at the previous line, column 1; scan of that file ends |
| same with `line-length` 65536 | exit 3, `bufio.Scanner: token too long`, no issues |
| `line-length: 0` | all non-empty lines |
| `tab-width: -3` | panic, exit 3 |
| syntax error in any package | typecheck issue only, no `lll` issue anywhere |
| `//line other.go:100` before a long line | `other.go:100: The line is ...` (no column) |

Every row is pinned by a numbered case in `testdata/spec/`.

## Coverage

Settings: `line-length` (default, explicit, null, 0, negative, quoted, float, overflow, below and above the 65536 limit) and `tab-width` (default, 4, 0, negative, huge, non-numeric). Cases: boundaries, tabs, runes (CJK, combining, emoji), CRLF, CR runs, CR-only file, BOM, no final newline, trailing blanks, `//go:` directives and their near-misses, `import` lines and blocks (single, block, closers, prefix, tab-width 0 and 4, CRLF), `//line` directives (case 18 and seven forms in case 19), `//nolint` (trailing, own-line, function, composite literal, package), generated files (16 markers under three modes), `run.tests`, syntax and type errors, invalid UTF-8, cgo, build tags (default and `windows`), directory visibility, ordering, scan limit (nine cases), configuration errors, unknown key, linter not enabled, default issue limits, `exclusions.rules`.

## vxc today

Measured with `vxlint` built from origin/main (1ebd260a) on the 52 fixtures, both with `-delegate=false` (what vxc itself implements) and with the default (delegation to golangci-lint for linters vxc lacks). Reproduce with `VXLINT=<vxlint> bun run testdata/spec/regen.ts`.

Native (`-delegate=false`): `lll` is "not run". Every fixture gives 0 findings and exit 0, so every peer issue is missing: 52 cases, 0 matched. The only non-zero exits are 2 on the two cases that do not parse (26, 28), where vxlint also prints the syntax error.

Delegated (default): vxlint runs golangci-lint for `lll` and reprints the findings. Differences from the peer's own output:

1. The ` (lll)` suffix is not printed (vxlint's text format has no linter suffix, and no ` (typecheck)` either). Apart from the points below, texts, positions, counts and order are identical in the 48 cases that are not 18, 19, 26 or 28, including the 65536-byte scan limit cases.
2. Cases 18 and 19: a position without a column is printed with column 0 (`other.go:100:0:`); the peer prints `other.go:100:`.
3. Exit codes: a run or configuration error of the peer is exit 3, vxlint exits 2 (cases 08, 35, 40, 44, 45); a package that does not parse is exit 1 for the peer and exit 2 for vxlint (cases 26, 28).
4. Case 49 (lll not enabled): the peer fails with `Running error: no linters enabled`, exit 3; vxlint exits 0 with 0 findings.
5. Cases 26 and 28: vxlint adds a line from its own parser before the peer's (case 26: the syntax error appears twice; case 28: an extra `illegal UTF-8 encoding (and 1 more errors)` line) and ends with `1 files failed to load or parse`.
6. Cases 08, 35, 40, 44, 45: the peer's stderr is wrapped by vxlint as `golangci-lint for lll: exit status 3: ...`, stack trace included in full (cases 08, 40).

## Open questions

- The exact rule that makes a trailing `//nolint` on a top-level declaration also cover the next line (observation only, owned by a separate change).
- Whether `lll` sees cgo-generated files: only the original files appeared in case 29, with `import "C"` preamble lines measured; no `_cgo_gotypes.go` line was reported.
- `//line` handling of a directive naming a file and line 0, and of enormous line numbers: line 0 is a load error (`invalid line number: 0 (typecheck)`) before `lll` runs.
- The 65536-byte buffer: whether it is a property of this golangci-lint build or fixed upstream was not established (the documentation says nothing); the behaviour above is the contract for 2.15.0.
- Whether vxc's text format should print ` (lll)` is a vxlint decision, not part of this linter's behaviour.
- Windows paths and CRLF-on-disk checkouts were not run (Linux only).

## Open decisions

- Whether `lll` stays a faithful port including the 65536 scan limit and the line-0 panic (exit 3), or answers those two cases more gracefully; the spec records the peer, parity map first.
- Whether exit 3 (run error) should replace vxlint's exit 2 for delegated and native `lll` configuration errors.

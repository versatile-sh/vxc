# fileheader: black-box specification of golangci-lint 2.15.0's `goheader`

Issue #431 (task `gpl-goheader-spec`). The peer is the `goheader` linter ("Check if file header matches to pattern", `github.com/denis-tingaikin/go-header` v0.5.0, GPL-3.0) as golangci-lint 2.15.0 runs it. Everything here was observed by running the `golangci-lint` 2.15.0 binary on fixtures of our own and by reading golangci-lint's documentation (`.golangci.reference.yml`, the JSON schema) and the linter's v0.5.0 README. The linter's source code was never opened. A reimplementation (vxc is MIT) works from this file and from the fixtures in `testdata/spec/`.

vxc has no native `goheader` under `lint/rules/`; `docs/linters-coverage.md` lists it as `missing`. "vxc today" compares the peer with what `vxlint` does at origin/main (2cda5089).

## Fixtures

`testdata/spec/<NN-case>/` holds one run of golangci-lint each, in the layout of the `lll` spec (#455):

| File | Meaning |
| --- | --- |
| `.golangci.yml` | The configuration (version 2). `goheader` only, `exclusions.generated: disable` unless the case tests it, `issues.max-issues-per-linter: 0`, `max-same-issues: 0`, `uniq-by-line: false` |
| `go.mod.txt`, `**/*.go.txt` | The sources, stored with a `.txt` suffix. Materialised by dropping the suffix; other files (`header.txt`) are copied as they are |
| `mtime` | Optional: lines `<file> <YYYY-MM-DD>`; regen sets that modification time (noon UTC) on the materialised file (cases 15, 16) |
| `NOTE` | One sentence on what the case pins |
| `expected.txt` | Stdout of `golangci-lint run --output.text.path stdout --output.text.print-issued-lines=false --show-stats=false --path-mode=abs ./...`, paths relative to the case root |
| `expected.json` | Issues of the same run with `--output.json.path stdout`: linter, text, file, line, column, offset, and `fixes` (each text edit of the suggested fixes: `pos`, `end`, `new` decoded from base64) |
| `expected.stderr` | Stderr when non-empty; a stack trace becomes `<stack trace omitted>` |
| `exit` | The exit code: 0 clean, 1 issues, 2 Go runtime crash, 3 run or configuration error |

`testdata/spec/regen.ts` is the `lll` script with four changes: a retry while another golangci-lint holds the shared lock, a fresh `GOLANGCI_LINT_CACHE` and `GOCACHE` per case (golangci-lint caches results by file content, so without it a `MOD-YEAR` result survives an mtime change and a `YEAR` result survives New Year), the `mtime` file, and the `fixes` field. `spec_test.go` checks that each case has its files, that exit codes agree with the goldens, that `expected.json` renders to `expected.txt` byte for byte, that each message has a known shape, that there is at most one `goheader` issue per file, that offset, line and column agree on the fixture, the shape of each suggested fix, and that this file names every case. It does not implement the linter.

**Year dependence.** Cases 12, 13, 14, 15 (`c.go`) and 21 use `YEAR`, `YEAR-RANGE` or a fresh modification time: their goldens are pinned for 2026 (the peer reads the clock, so no config pins it). Each of these case folders holds a `year` file with 2026: `spec_test.go` skips the case with a clear message when the current year differs, and `regen.ts` refuses to regenerate it in another year. Every other case writes years literally.

## What the linter does

With a template, `goheader` reads the header of each Go file and compares it with the template. At most one issue per file, the first difference.

### Settings (`linters.settings.goheader`)

| Key | Type | Default | Effect |
| --- | --- | --- | --- |
| `template` | string | `""` | The header text, one line per header line, without comment markers |
| `template-path` | string | `""` | A file holding the template, used only when `template` is empty |
| `values.const` | map string to string | `{}` | Named literal values |
| `values.regexp` | map string to string | `{}` | Named regular expressions |

Observed value handling:

- No template (absent, `""`, `goheader: null`): nothing is checked, not even a file with no comment (cases 01 to 03). `values: null` and `values.const: null` are accepted as empty (cases 25, 28).
- `template` and `template-path` both set: `template` wins and the path is never opened (a missing file is fine, case 27).
- `template-path` relative is read from the run directory; `${config-path}/` is the configuration file's directory and `${base-path}/` the same directory, whatever the run directory or the target (cases 25, 26, 28 and runs from a subdirectory and with `-config` elsewhere; stderr paths are shown relative to the case root). A missing file is a run error: `level=error msg="Running error: can't run linter goanalysis_metalinter\ngoheader: open nope.txt: no such file or directory"` after a warning, exit 3 (case 26). The file's content is the template as is: a final newline in the file is not part of it (case 25).
- A number as template is its decimal text (`2026`, case 29). A list is a configuration error: `* 'linters.settings.goheader.template' expected type 'string', got unconvertible type '[]interface {}', value: '[a]'`, exit 3 (case 30). A list as `template-path` gives the same message for `template-path`; with both wrong, one error lists both (`2 error(s) decoding:`, case 30). A list in place of `values.const`: `* 'linters.settings.goheader.values[const][0]' expected a map, got 'string'`, exit 3 (case 23); a map as one const value fails likewise (`* 'linters.settings.goheader.values[const][n]' expected type 'string', got unconvertible type 'map[string]interface {}'`, seen outside the fixtures, with the key lower-cased).
- Value decoding is loose: a number is its decimal text (`N: 7`, a regexp `NUM: 5`), `true` becomes `"1"` (so `B true` in a header fails against `{{ B }}`), and a `null` value drops the key, which then acts as an unknown placeholder (cases 18, 19).
- An unknown key beside `template` is ignored (case 27). An unknown kind under `values` (`vars`) is a run error: `goheader: unknown value type vars`, exit 3 (case 24).
- An invalid regexp value panics inside the linter: `[runner] Panic: goheader: package "p" ...: regexp: Compile(`[a-z`): error parsing regexp: missing closing ]: ...`, exit 3 (case 20).
- Two values that reference each other overflow the stack: `runtime: goroutine stack exceeds 1000000000-byte limit`, `fatal error: stack overflow`, the process dies with exit 2 and no golangci-lint message (case 22).
- `goheader` is in no default set: settings alone give `Running error: no linters enabled`, exit 3 (case 33).

### The template language

- `{{ NAME }}` is replaced by a value. Spaces inside the braces are optional and the name is case-insensitive: `{{YEAR}}`, `{{ year }}`, `{{ Year }}` are one value (case 13); a key `lower` is used as `{{ LOWER }}`, a key with a space `MY COMPANY` as `{{ my company }}` (case 18).
- Built-in values (v0.5.0 spellings with a hyphen): `YEAR` the current year (const); `YEAR-RANGE` the regexp `((20\d\d\-YYYY)|(YYYY))` with YYYY the current year; `MOD-YEAR` the year of the file's modification time (const); `MOD-YEAR-RANGE` the same regexp with that year (cases 12 to 16). The README of later versions (`YEAR_RANGE`, `{{.YEAR}}`) does not apply: those are unknown names here.
- A const value is matched literally (regexp metacharacters included, case 18). A regexp value is searched from that point of the header, **unanchored**: text before the match is skipped silently, so `1999-2026` passes `YEAR-RANGE` (it finds `2026`) and `Bob@acme.com` passes `[a-z]+@acme\.com` (it finds `ob@acme.com`) (cases 14, 19). After the match, the template continues literally (`2020-2026` against `MOD-YEAR-RANGE` of 2020 matches `2020`, then fails on `-2026`, case 16).
- Values may use other values and built-ins: a const inside a const, `{{ YEAR }}` inside a const, a const inside a regexp (case 21). Matching is case-sensitive.
- An unknown name (`{{ UNKNOWN }}`, `{{ .YEAR }}`, `{{ YEAR_RANGE }}`, a `null` value) or an unclosed `{{` is not an error: once the comparison reaches it, the rest of the header matches anything, later template lines included (`d.go` of case 17 has wrong lines 2 to 4 and passes); a header that differs before the placeholder fails as usual, with the placeholder printed verbatim in `Expected:` (case 17, `b.go`).

### Which comment is the header

The header is the first comment group of the file, if it comes before the package clause:

- Blank lines before it, a `//go:build` line before or after it, and a following package doc separated by a blank line do not matter (cases 05, 07, 09).
- A comment after the package clause, or no comment, is a missing header (case 05). A package doc directly above `package` with no other comment *is* the header (case 05, `b.go`).
- A header split by a blank line is two groups: only the first is compared (case 10); a `//` line with nothing after it is an empty header line.
- From a `//` line, the `//` and one following blank (space or tab) are removed; further blanks are kept (case 11). A `/* */` block contributes its inner lines as written: `/*` alone on a line and on the same line as text both work; ` * ` prefixes and indentation are kept as text and so fail (case 08). `//Copyright` with no space passes (case 08). CRLF line ends behave as LF (case 11).

### Comparison

The header text is compared with the template from the start. Header text after the end of the template is an error, a template longer than the header is an error, and a template ending with a newline (`template: |`) requires an extra line that a comment group never has, so every file fails (case 11).

### Issues

One shape of position and six texts, linter name `goheader`. The text output trims trailing blanks and newlines of the text; the JSON keeps them (case 11: JSON `Missed string: \n`, text `Missed string: (goheader)`).

| When | Text | Position |
| --- | --- | --- |
| no header comment | `Missed header for check` | 1:1, offset 0 |
| literal text differs | `Actual: <header text from the difference to the end of that header line>\nExpected:<template text from the difference to the end of that template line>` | the first differing byte of the header |
| a const or `YEAR` value differs | `Expected:<value>, Actual: <rest of the header line>` | the start of the value in the header |
| a regexp value is not found | `Pattern <regexp> doesn't match.` | the start of the value in the header |
| template longer than header | `Missed string: <rest of the template>` | the end of the header text |
| header longer than template | `Unexpected string: <rest of the header>` | the end of the matched text |

Positions are line and byte column in the file. Texts can span lines (`Actual: X\nExpected:`): the text output prints them as they are, so one issue can take two or three output lines (cases 06, 07, 10).

### Suggested fixes

Each issue carries one suggested fix, a single text edit from offset 0 (cases 04 to 21):

- missing header: insert the rendered template plus a blank line at offset 0;
- any other: replace bytes 0 to the end of the header comment (including its final newline) with the rendered template plus a newline. A package doc taken as header is replaced, so the fix deletes it (case 05, `b.go`).

The rendered template uses `// ` per line, or keeps a `/*` block form when the header was a block (`/*\n Copyright ...\n */\n`, case 08). Values are rendered as their text: a regexp value or `YEAR-RANGE` is written into the file as the pattern itself (`// Copyright ((20\d\d\-2020)|(2020)) ACME`, cases 16, 19, 21). With an unknown placeholder no fix is offered (case 17).

### Not reported

- Files with a matching header; with no template, everything.
- Generated files under `exclusions.generated: lax` (case 32). Test files are checked by default (case 32).
- `//nolint` is positional, as for every linter: `//nolint:goheader` on line 1 (on the package clause or alone above it) silences `Missed header for check` at 1:1; inside the header it is header text and fails the comparison; on a package clause below the header it does not reach an issue in the header (case 31).
- Other shared behaviour (directories, build tags, syntax errors, default limits, exclusion rules, ordering by path) is the same as for `lll` and `grouper` (see their specs) and is not repeated here.

## Behaviour table

| Input | Output |
| --- | --- |
| no template | nothing |
| file without comment | `a.go:1:1: Missed header for check`, fix inserts the header |
| `// Copyright 2026 ACMEX`, template `Copyright 2026 ACME` | `a.go:1:23: Actual: X` / `Expected:` |
| `// Copyright 2025 ACME`, template `Copyright {{ YEAR }} ACME` in 2026 | `a.go:1:14: Expected:2026, Actual: 2025 ACME` |
| `2020-2025` against `{{ YEAR-RANGE }}` in 2026 | `Pattern ((20\d\d\-2026)\|(2026)) doesn't match.` |
| header shorter than template | `Missed string: ` + rest of the template |
| template with an unknown `{{ X }}` | the rest of the header matches anything |
| two values referencing each other | process crash, exit 2 |
| invalid regexp value | panic, exit 3 |
| `template-path` missing | exit 3 |

Every row is pinned by a numbered case in `testdata/spec/`.

## Coverage

33 cases. Settings: no template three ways (01 to 03), `template` (04 on), `template-path` relative, `${config-path}`, missing, together with `template` (25 to 28), loose and wrong types (18, 19, 23, 25, 28 to 30), unknown key and unknown value kind (24, 27), const and regexp values (18, 19), invalid regexp (20), recursion and cycles (21, 22), built-ins and spellings (12 to 16), unknown placeholders and unclosed braces (17). Headers: missing forms (05), mismatch positions (06), shorter and longer (07), block forms (08), build tags (09), split groups (10), whitespace and CRLF (11). Shared: `//nolint` (31), generated and test files (32), not enabled (33). Every issue's suggested fix is in the JSON goldens.

## Case index

| Case | Pins |
| --- | --- |
| `01-no-template` | No template and no template-path: the linter reports nothing, even on a file with no header. |
| `02-settings-null` | goheader: null gives the defaults (no template): nothing reported. |
| `03-template-empty` | template: "" is the same as no template: nothing reported. |
| `04-match` | A file whose first comment equals the template passes; a file without any comment reports Missed header for check at 1:1. |
| `05-missing-forms` | Which comment is the header: a comment after the package clause, a package doc that differs, a line comment inside code. |
| `06-mismatch` | A differing character: issue at the first differing position, text Actual/Expected on two lines, and a suggested fix replacing the comment. |
| `07-shorter-longer` | Header shorter than the template: Missed string; header longer than the template (extra line or extra text): accepted or not. |
| `08-block-comments` | Block comment forms: plain /* */ on its own lines, one-line /* */, star-prefixed lines, //-comments without the space. |
| `09-build-tag` | A //go:build line before the header, and the header before the //go:build line. |
| `10-split-groups` | A header split by a blank line into two comment groups, and a template with a blank line. |
| `11-whitespace` | Whitespace: trailing blanks, tabs, a template with leading indentation and trailing newline (\|), CRLF file. |
| `12-year` | {{ YEAR }} (year-dependent: goldens pinned in 2026): only the current year passes; a past year, a range or the next year report Expected:<year>. |
| `13-year-spellings` | Placeholder spelling: {{YEAR}}, {{ year }}, {{ Year }} are YEAR; matching is case-insensitive on the name (year-dependent). |
| `14-year-range` | {{ YEAR-RANGE }} (year-dependent): the current year or any 20xx-<current> range; the message names the regexp. |
| `15-mod-year` | {{ MOD-YEAR }} is the year of the file's modification time (set by the mtime file), not the current year. |
| `16-mod-year-range` | {{ MOD-YEAR-RANGE }} with an old modification time: which years and ranges pass. |
| `17-unknown-placeholder` | Unknown placeholders ({{ UNKNOWN }}, {{ .YEAR }}, {{ YEAR_RANGE }}) and an unclosed {{ are not errors: from the first one reached, the rest of the header matches anything (c.go and d.go pass; b.go fails before reaching it). |
| `18-const-values` | values.const: exact text, case of the key, a key with a space, regexp metacharacters taken literally; loose values: 7 is "7", true is "1" (d.go), null drops the key so it acts as an unknown placeholder. |
| `19-regexp-values` | values.regexp: the value is a regexp searched unanchored from that point (b.go passes); a number decodes to its text (NUM: 5); a mismatch names the pattern. |
| `20-regexp-invalid` | An invalid regexp value. |
| `21-recursive-values` | Values used recursively: a const inside a regexp, a regexp inside a const, a const inside a const, and YEAR inside a value (year-dependent). |
| `22-value-cycle` | Two values that reference each other. |
| `23-values-bad-type` | A list where the const map is expected is a configuration error. |
| `24-values-unknown-kind` | An unknown kind under values (vars) is a run error: unknown value type vars, exit 3. |
| `25-template-path` | template-path relative to the run directory; the file's final newline is not part of the template; values.const: null is accepted. |
| `26-template-path-missing` | A template-path that does not exist (${base-path}/nope.txt, which expands to the configuration directory): the linter fails at run time, exit 3. |
| `27-template-and-path` | Both set: template wins and template-path is ignored (the file does not even need to exist); an unknown key (templates) is ignored. |
| `28-config-path` | template-path with ${config-path}: resolved against the directory of the configuration file; values: null is accepted. |
| `29-template-loose` | Loose decoding: a number as template is its decimal text. |
| `30-template-list` | A list as template and as template-path: both decoding errors in one configuration error, exit 3. |
| `31-nolint` | //nolint is positional: on line 1 (package clause or own line) it silences an issue at 1:1; inside the header it is header text; on the package clause it does not reach an issue on line 1 above. |
| `32-generated` | Generated files under exclusions.generated lax are skipped; test files are checked by default. |
| `33-not-enabled` | Settings without enabling goheader: no linters enabled, exit 3. |

## vxc today

Measured with `vxlint` built from origin/main (2cda5089) on the 33 fixtures, with `-delegate=false` and with the default (delegation). Reproduce with `VXLINT=<vxlint> bun run testdata/spec/regen.ts`.

Native: `goheader` is not run; every fixture gives 0 findings and exit 0.

Delegated: vxlint runs golangci-lint for `goheader` and reprints its findings. In every case the findings equal the JSON golden rendered as `file:line[:col]: text`, compared byte for byte (multi-line texts included). Differences:

1. The ` (goheader)` suffix is not printed, and the text is printed untrimmed: `Missed string: \n` prints as `a.go:2:34: Missed string: ` followed by an empty line (case 11). The regen comparator reports multi-line texts as different because it compares single output lines; the exact comparison above is the reference.
2. Suggested fixes are not shown in text output (not checked for `-fix`).
3. Exit codes: configuration and run errors are exit 3 for the peer and for vxlint (cases 20, 23, 24, 26, 30); case 33 (not enabled) is exit 3 for the peer, exit 0 for vxlint; the crash of case 22 is exit 2 for the peer, exit 3 (a configuration error naming the cycle) for vxlint.

## Open questions

- `MOD-YEAR` reads the modification time of the file on disk; how it behaves for files whose mtime is in the future, and whether a Git checkout's time is ever used, was not run.
- `run.relative-path-mode` was not told apart from the run directory, because regen always runs at the configuration's directory.
- Whether the peer reads more than the first comment group in any layout (none found).
- Windows paths were not run (Linux only).

## Decisions for the owner

- Whether the rewrite reproduces the two crashes (stack overflow on a value cycle, exit 2; panic on an invalid regexp, exit 3) or turns them into configuration errors.
- Whether the rewrite keeps the unanchored regexp search and the "anything after an unknown placeholder" rule (which also makes a `null` value a wildcard), both of which accept headers a user would reject.
- Whether the rewrite reproduces the suggested fixes that write regexp patterns into files and delete a package doc taken as header, or offers no fix in those cases.
- Whether results must survive an mtime-only change (peer: cached by content, so `MOD-YEAR` goes stale until the cache is cleared).

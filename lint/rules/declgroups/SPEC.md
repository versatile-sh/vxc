# declgroups: black-box specification of golangci-lint 2.15.0's `grouper`

Issue a separate change (task `gpl-grouper-spec`). The peer is the `grouper` linter ("Analyze expression groups", `github.com/leonklingele/grouper` v1.1.2, GPL-3.0) as golangci-lint 2.15.0 runs it. Everything here was observed by running the `golangci-lint` 2.15.0 binary on fixtures of our own and by reading golangci-lint's documentation (`.golangci.reference.yml`, the JSON schema) and the linter's README. The linter's source code was never opened. A reimplementation (vxc is MIT) works from this file and from the fixtures in `testdata/spec/`.

vxc has no native `grouper` under `lint/rules/`; `docs/linters-coverage.md` lists it as `missing`. "vxc today" compares the peer with what `vxlint` does at origin/main (2cda5089).

## Fixtures

`testdata/spec/<NN-case>/` holds one run of golangci-lint each, in the layout of the `lll` spec:

| File | Meaning |
| --- | --- |
| `.golangci.yml` | The configuration (version 2). `grouper` only, `exclusions.generated: disable` unless the case tests it, `issues.max-issues-per-linter: 0`, `max-same-issues: 0`, `uniq-by-line: false` unless the case tests the defaults |
| `go.mod.txt`, `**/*.go.txt` | The sources, stored with a `.txt` suffix so gofmt, vxfmt and the Go tool leave them alone. Materialised by dropping the suffix |
| `NOTE` | One sentence on what the case pins |
| `expected.txt` | Stdout of `golangci-lint run --output.text.path stdout --output.text.print-issued-lines=false --show-stats=false --path-mode=abs ./...`, absolute paths made relative to the case root |
| `expected.json` | Issues of the same run with `--output.json.path stdout`: linter, text, file, line, column, offset |
| `expected.stderr` | Stderr when non-empty |
| `exit` | The exit code: 0 clean, 1 issues, 3 run or configuration error |

`testdata/spec/regen.ts` regenerates every golden from the golangci-lint on PATH (`bun run regen.ts [case-prefix...]`); it retries while another golangci-lint holds the shared lock (`parallel golangci-lint is running`), so a lock collision never becomes a golden, and it gives each case a fresh `GOLANGCI_LINT_CACHE` and `GOCACHE`: with a shared Go build cache, the cgo case (19) reported the absolute path of the directory where the same file was first linted, because cgo's output is cached by content with its original paths. With `VXLINT=<path>` it also prints the "vxc today" comparison. `spec_test.go` is the consistency runner: it checks that each case has its files, that exit codes agree with the goldens, that text and JSON agree line by line, that every line has one of the three message shapes, that no issue comes from a setting that is off, that each issue points at the keyword of its kind, that each "N found" equals an independent count of the file's top-level declarations of that kind, and that this file names every case. It does not implement the linter.

## What the linter does

Per Go file, `grouper` looks at the file's top-level declarations (`import`, `const`, `type`, `var`) and, for each enabled check, reports how they are grouped. A declaration is *grouped* when it uses parentheses, whatever the number of specs inside: `var (X = 1)` and `const ()` are grouped (case 15). Declarations inside functions, methods, closures and `init` are never looked at (cases 06 to 11, 18). Counting is per file, never per package (case 17).

### Settings (`linters.settings.grouper`)

All are booleans, default `false`; with every one off the linter reports nothing (cases 01 to 03).

| Key | Check |
| --- | --- |
| `import-require-single-import` | single, kind `import` |
| `import-require-grouping` | grouping, kind `import` |
| `const-require-single-const` | single, kind `const` |
| `const-require-grouping` | grouping, kind `const` |
| `type-require-single-type` | single, kind `type` |
| `type-require-grouping` | grouping, kind `type` |
| `var-require-single-var` | single, kind `var` |
| `var-require-grouping` | grouping, kind `var` |

Observed value handling (golangci-lint's loose decoding, cases 02, 30 to 36):

- `grouper: null`, `grouper: {}`, a key set to `null` or `""` give the default, `false`.
- True: `true`, `True`, `"true"`, `"t"`, `"1"`, any non-zero number (`1`, `2`, `-1`, `1.5`). False: `false`, `"false"`, `"FALSE"`, `"f"`, `"0"`, `0`, `0.0`. Strings are read with Go's `strconv.ParseBool`.
- A string it rejects (`yes`, `on`, `abc`; YAML 1.1 words are plain strings here) is a configuration error: exit 3, nothing on stdout, stderr `Error: can't load config: can't unmarshal config by viper (flags, file): 1 error(s) decoding:` / `* cannot parse 'linters.settings.grouper.var-require-single-var' as bool: strconv.ParseBool: parsing "yes": invalid syntax`, the message printed twice (the second time after `The command is terminated due to an error: `) (case 32).
- A list or a map is a configuration error: `* 'linters.settings.grouper.var-require-single-var' expected type 'bool', got unconvertible type '[]interface {}', value: '[true]'` (case 33); a scalar in place of the section: `* 'linters.settings.grouper' expected a map, got 'bool'` (case 34).
- An unknown key is ignored, the known ones next to it apply (case 35).
- `grouper` is in no default set: settings alone give `level=error msg="Running error: no linters enabled"`, exit 3 (case 36).

### The two checks

For one kind K in one file, with D1, D2, ... its top-level declarations in source order:

- **single** (`K-require-single-K`): when there are N >= 2 declarations, one issue at D2, `should only use a single global 'K' declaration, N found`, and one related line at each of D3 ... DN. Grouped and empty declarations count (case 16). The main issue is at the *second* declaration, never the first.
- **grouping** (`K-require-grouping`): when at least one declaration is ungrouped, one issue at the first ungrouped declaration U1, `should only use grouped global 'K' declarations`, and one related line at each later ungrouped declaration. A lone ungrouped declaration is reported (cases 15, 18). Grouped declarations before U1 do not matter.

For `import` the word `global` is absent: `should only use a single 'import' declaration, N found`, `should only use grouped 'import' declarations`. `import "C"` is an ordinary ungrouped import for both checks (case 19). Positions in a cgo file come through cgo's generated code: with a warm Go build cache they name the directory of the first run that saw the same file, not the current one (a property of golangci-lint and the Go cache, not of `grouper`).

### Issues

Three texts, linter name `grouper`, no severity, no suggested fix, no line range (the JSON has `Replacement` and `SuggestedFixes` null):

| Text | Position |
| --- | --- |
| `should only use a single [global ]'K' declaration, N found` | the keyword of D2 |
| `should only use grouped [global ]'K' declarations` | the keyword of U1 |
| `grouper(related information): found here` | the keyword of each related declaration |

Position is the declaration keyword (`var`, `const`...), line and byte column: a doc comment does not move it (case 21); a second declaration on the same line has its own column, `a.go:3:12` (case 20). Text output: `path:line:col: text (grouper)`.

Related lines are separate issues of golangci-lint, printed with the linter name prefixed to the text. They go through every processor on their own (below): they are never merged with their main issue, never deduplicated (two checks on one kind give two identical related lines on one line, cases 12, 13), and a `//nolint` or an exclusion that drops the main issue leaves its related lines (case 23).

### Positions after `//line` directives (case 22)

Positions come from the file's line table. A directive without a column (`//line other.go:100`) gives column 0, printed as `other.go:100:` in text. A related position whose file name differs from the file name of **its main issue's** reported position is replaced by the main issue's position; a related position in the same reported file stays. In case 22:

- `a.go`: `//line other.go:100` above `A` and `B`, `//line f.go:200:7` above `C`. The related lines of `B` stay at `other.go:101`; those of `C` (in `f.go`) move onto their main issues, `other.go:100` (grouping) and `other.go:101` (single).
- `b.go`: only `F` is under `//line f.go:200:7`; its related lines move to `b.go:3:1` and `b.go:4:1`.
- `c.go`: `//line c.go:50` (the file's own name) keeps every related line in place.
- `d.go`: `J` under `//line other2.go:10`, `K` and `L` under `//line d.go:6`. The grouping issue is at `other2.go:10` and both its related lines (in `d.go`, the analysed file) move onto it; the single issue is at `d.go:6` and its related line stays at `d.go:7`. The comparison is with the main issue's file, not with the analysed file.

golangci-lint then warns on stderr that it cannot read the source line of a mapped file; those warnings do not change stdout or the exit code.

### Not reported

- Files the loader does not analyse: `_`- and `.`-prefixed directories, `testdata`, files excluded by build constraints for the active tags and GOOS (cases 29, 39). A `vendor` directory without `vendor/modules.txt` is an ordinary package and is linted (case 39).
- `_test.go` files when `run.tests: false`; they are linted by default, external test packages included (cases 25, 26).
- Packages that do not parse: a syntax error stops every linter of the run, only `typecheck` issues are printed, exit 1 (case 27). Type errors do not stop `grouper` (case 28).
- Findings silenced by golangci-lint's own processors, shared by all linters but part of the end-to-end output: `exclusions.generated` (case 24), `exclusions.rules` (case 38: a rule on the text `found here` drops only the related lines), `//nolint` (case 23), and the default limits (case 37): `uniq-by-line: true` keeps the first issue of each line, so a related line sharing a line with a main issue disappears, and `max-same-issues: 3` keeps the first three `found here` lines.

### Ordering

Issues are sorted by file path bytewise (`B.go`, `a.go`, `a_b/d.go`, `sub/b.go`, `sub/deep/c.go`, `vendor/f.go`, case 39), then line, then column. Issues at the same position (a main issue and a related line of the other check, or two related lines) are **not** ordered by a stable rule: the peer's sort is unstable once the run has 13 issues or more. Same `a.go`, two runs:

- case 13, 12 issues in the run: `a.go:4:1: should only use a single ...` then `a.go:4:1: grouper(related information): found here` (source order: the single check's issue first);
- case 14, 13 issues in the run (case 13 plus one issue in `c.go`): the related line comes first.

Up to 12 issues ties keep source order (the single check's issue, then the grouping's related lines). From 13 on the order is unspecified: in case 12 (18 issues) the import and const ties flipped and the type and var ties did not.

## Behaviour table

| Input | Output |
| --- | --- |
| no settings, any declarations | nothing |
| `var-require-single-var`, `var A`, `var (B; C)`, `var D` | `a.go:4:1: should only use a single global 'var' declaration, 3 found` + related at D |
| `var-require-grouping`, same file | `a.go:3:1: should only use grouped global 'var' declarations` + related at D |
| `import-require-grouping`, one `import "fmt"` | `should only use grouped 'import' declarations` |
| `var A = 1; var B = 2` on one line, single | issue at column 12 |
| declarations inside functions | nothing |
| `var-require-single-var: "yes"` | exit 3, ParseBool error |
| `var-require-single-var: 2` | on |
| `//nolint:grouper` on the main declaration | its related lines remain |
| syntax error anywhere | `typecheck` issues only |

Every row is pinned by a numbered case in `testdata/spec/`.

## Coverage

39 cases. Settings: each of the eight alone (04 to 11), all on (12), all off three ways (01 to 03), truthy and falsy loose values (30, 31), rejected string, list, scalar section (32 to 34), unknown key (35), not enabled (36). Behaviour: grouped forms with one or no spec (15), counting (16), per file (17), local declarations (18), `import "C"` (19), same line (20), doc comments (21), `//line` (22), ties below and above the sort threshold (13, 14). Shared processors: `//nolint` (23), generated lax (24), tests (25, 26), syntax and type errors (27, 28), build tags (29), default limits (37), exclusion rules (38), directories and ordering (39).

## Case index

| Case | Pins |
| --- | --- |
| `01-defaults-off` | No grouper setting: every check is off, ungrouped and repeated declarations of all four kinds pass. |
| `02-settings-null` | grouper: null gives the defaults (all false): nothing reported. |
| `03-all-false` | All eight settings explicitly false: nothing reported. |
| `04-import-single` | Only import-require-single-import: one issue at the second top-level import declaration counting grouped ones, a related line at each later one; function-level declarations ignored. |
| `05-import-grouping` | Only import-require-grouping: one issue at the first ungrouped top-level import declaration, a related line at each later ungrouped one; grouped ones and function-level declarations ignored. |
| `06-const-single` | Only const-require-single-const: one issue at the second top-level const declaration counting grouped ones, a related line at each later one; function-level declarations ignored. |
| `07-const-grouping` | Only const-require-grouping: one issue at the first ungrouped top-level const declaration, a related line at each later ungrouped one; grouped ones and function-level declarations ignored. |
| `08-type-single` | Only type-require-single-type: one issue at the second top-level type declaration counting grouped ones, a related line at each later one; function-level declarations ignored. |
| `09-type-grouping` | Only type-require-grouping: one issue at the first ungrouped top-level type declaration, a related line at each later ungrouped one; grouped ones and function-level declarations ignored. |
| `10-var-single` | Only var-require-single-var: one issue at the second top-level var declaration counting grouped ones, a related line at each later one; function-level declarations ignored. |
| `11-var-grouping` | Only var-require-grouping: one issue at the first ungrouped top-level var declaration, a related line at each later ungrouped one; grouped ones and function-level declarations ignored. |
| `12-all-on` | All eight settings on, every kind repeated and ungrouped: 18 issues, so ties at one position follow the peer's unstable sort (related line first for import and const). |
| `13-tie-small` | 12 issues in the run: at a shared position the single-declaration issue precedes the grouping related line. |
| `14-tie-large` | Same a.go and b.go as case 13 plus a c.go with one issue, 13 in the run: the tie at a.go:4:1 flips, the related line comes first. |
| `15-grouping-forms` | Grouping: parenthesised forms with one spec or none count as grouped; the issue sits at the first ungrouped declaration even after grouped ones; a single ungrouped declaration is reported alone. |
| `16-single-counts` | Single: grouped and empty declarations count, the issue sits at the second declaration whatever its form, and one declaration of a kind passes. |
| `17-per-file` | Counts are per file, not per package: one declaration of each kind per file passes single, and each file's ungrouped declarations are reported separately. |
| `18-local-decls` | Declarations inside functions, methods, closures and init are never counted; only the one top-level type T is reported (grouping). |
| `19-import-c` | cgo: import "C" is a declaration like any other: it counts for single and is an ungrouped import for grouping. |
| `20-same-line` | Two declarations on one line: the second one is reported at its own column; positions are the keyword, not the spec. |
| `21-doc-comment` | A doc comment above a declaration does not move the position: line and column of the keyword. |
| `22-line-directive` | //line: a related position whose file name differs from its main issue's reported file moves to the main issue's position (a.go, b.go, d.go); one in the same reported file stays (c.go, d.go:7); no column gives column 0. |
| `23-nolint` | //nolint:grouper on a declaration silences the issue or related line reported there only; the other lines of the same finding stay. |
| `24-generated-lax` | exclusions.generated lax drops every issue of a generated file and keeps the others. |
| `25-tests-default` | Test files are linted by default, external test packages included. |
| `26-tests-false` | run.tests: false skips _test.go files. |
| `27-syntax-error` | A syntax error stops the linters: only the typecheck issue, no grouper issue even for the healthy package. |
| `28-type-error` | Type errors and unresolved names do not stop grouper. |
| `29-build-tags` | Files excluded by build constraints are not analysed. |
| `30-config-truthy` | Loose decoding: "true", True, 1, 2, -1, 1.5, "t" and "1" all decode as true. |
| `31-config-falsy` | Loose decoding: 0, "", null, "false", "0", "f", 0.0 and "FALSE" all decode as false. |
| `32-config-yes` | A string strconv.ParseBool rejects (yes) is a configuration error: exit 3, nothing on stdout. |
| `33-config-list` | A list where a bool is expected is a configuration error: exit 3. |
| `34-config-scalar-section` | A scalar in place of the grouper section. |
| `35-config-unknown-key` | An unknown key (var-require-single) is ignored, the known one next to it applies. |
| `36-not-enabled` | Settings without enabling grouper: no linters enabled, exit 3. |
| `37-default-limits` | Default issue limits: uniq-by-line keeps the first issue per line and max-same-issues 3 cuts identical related lines. |
| `38-exclusion-rules` | exclusions.rules on the text 'found here' drops the related lines and keeps the main issues. |
| `39-dirs-and-order` | Ordering by path bytewise then line; testdata, _ and . directories are not analysed, vendor without modules.txt is. |

## vxc today

Measured with `vxlint` built from origin/main (2cda5089) on the 39 fixtures, both with `-delegate=false` and with the default (delegation to golangci-lint for linters vxc lacks). Reproduce with `VXLINT=<vxlint> bun run testdata/spec/regen.ts`.

Native (`-delegate=false`): `grouper` is not run. Every fixture gives 0 findings and exit 0, except case 27 (exit 2, vxlint's own parse error).

Delegated: vxlint runs golangci-lint for `grouper` and reprints its findings. Counts match in every case. Differences:

1. The ` (grouper)` suffix is not printed.
2. Ties at one position are re-sorted by text (`grouper(related information)` before `should ...`), so the order differs from the peer in cases 12 to 14, 19 to 23 and 30 (every case with a tie but the ones where the peer's order happened to match).
3. A position without a column is printed with column 0 (`c.go:50:0:`); the peer prints `c.go:50:` (case 22).
4. Exit codes: configuration errors are exit 3 for the peer, 2 for vxlint (cases 32 to 34); case 36 (not enabled) is exit 3 for the peer, exit 0 with no finding for vxlint; case 27 is exit 1 for the peer and 2 for vxlint.

## Open questions

- The tie order from 13 issues on depends on the peer's sort algorithm and on every other issue of the run; it is recorded, not a contract.
- Whether the move of a related line in another file is done by `grouper` or by golangci-lint's conversion of related information (seen only through `grouper` here).
- Windows paths were not run (Linux only).

## Open decisions

- Whether the rewrite reproduces ties exactly (only possible by reproducing the peer's unstable sort) or defines a stable order (single issue before related lines) and accepts a difference from 13 issues on.
- Whether related lines stay separate issues (peer) or become related positions of one finding in vxc's model, which changes `//nolint`, exclusions and the limits.

## Native implementation

The rule is `decl-groups` (`lint/rules/declgroups/declgroups.go`), off unless a config or `-rules` turns it on; `linters.settings.grouper` maps to `options.decl-groups`, and `//nolint:grouper` names it. `lint/app/declgroups_golden_test.go` runs vxlint on every case and compares its findings with `expected.txt`: for 35 of 39 the findings (file, line, column, message and order) and the exit code are the same. The test renders vxlint's JSON output into the peer's text shape (no column when it is 0, a ` (grouper)` suffix), so it does not compare vxlint's own text format, which differs from the peer's (a `:0` column, no linter suffix; a separate change, a separate change). The other four, each listed in that test with its reason:

| Cases | Difference | Tracked |
| --- | --- | --- |
| 12, 14, 22 | The order of findings at one position from 13 findings in a run: the peer's sort is unstable there, vxlint keeps the main finding first. The test checks that the findings are otherwise identical | by design, no issue |
| 27 | A file that does not parse is a vxlint load error (exit 2); the peer prints typecheck issues (exit 1) | a separate change, a separate change |

The text of a related finding is the peer's, `grouper(related information): found here`; vxlint's sort puts a related finding right after its main finding at one position (`port.Finding.IsRelated`, a separate change), so the small runs match. A related finding whose `//line` file differs from its main finding's is reported at the main finding's position, as in case 22; a `/*line` directive is not read. The two open questions above stay open: the move is observed through `grouper` only, and Windows paths were not run.

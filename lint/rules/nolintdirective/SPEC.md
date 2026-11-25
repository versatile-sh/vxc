# nolint-directive (golangci-lint `nolintlint`): black-box specification of golangci-lint 2.15.0

The native rule is `nolint-directive`, mapped from golangci-lint's `nolintlint` (decision 3 of a separate change); this directory is `lint/rules/nolintdirective/` so the rule lands here. It covers more than the unused directives of today's `nolint-unused`. Findings read through a golangci config keep the peer's linter name `nolintlint`. The native name is a proposal until it is confirmed.

Source of truth: the output of `golangci-lint` 2.15.0 on the fixtures in `testdata/spec/`, plus the linter's public documentation and golangci-lint's reference config. The linter's source code was never opened. Every claim below is backed by a case (named in backticks), is marked "observed by hand" (probed with the binary but not kept as a fixture) or is listed under "Open questions".

Regenerate the goldens with `testdata/spec/regen.sh [case]`. `spec_test.go` checks that fixtures, configs, goldens and the fixes agree (see "Consistency test"). Each case directory holds `go.mod`, `.golangci.yml`, `*.go.txt` (the sources; `regen.sh` renames them to `.go` in a scratch copy), `stdout.golden` (text output, issued lines on), `exit.golden`, `stderr.golden` (only when golangci-lint printed something on stderr) and `edits.golden` (the suggested fixes, taken from the JSON report).

Every case runs with `default: none`, `exclusions.generated: disable` (except `generated-lax` and `generated-strict`), `max-issues-per-linter: 0`, `max-same-issues: 0`, `uniq-by-line: false`. Most cases also enable `errcheck` (and `govet` where a second linter is needed) because nolintlint only judges a directive against the findings of the other linters that ran.

## What it does

nolintlint reads the `//nolint` comments of a file and reports four kinds of problem, one finding each:

1. a directive that is malformed;
2. a directive written with whitespace after the slashes (`// nolint`);
3. a directive that suppressed nothing (needs the rest of the run to know), reported once per named linter;
4. with the settings on, a directive without an explanation, or without a named linter.

It is a pure text and position check on comments; it needs no type information. It does the unused check by looking at what golangci-lint's own `//nolint` filter did to the findings of the other linters in the same run, so the unused result depends on the linters enabled, the exclusions, the files in the run and the ranges the filter gives each directive (see "Unused directives" and "Range of a directive").

It is also the only linter whose own findings are filtered by `//nolint` (see "Interaction with other linters").

## Settings

`linters.settings.nolintlint`:

| Key | Type | Default | Effect |
| --- | --- | --- | --- |
| `allow-unused` | bool | `false` | When true, no "is unused" finding is reported (`settings-allow-unused`). Does not touch the other kinds |
| `require-explanation` | bool | `false` | When true, a directive without an explanation is reported, unless every linter it names is in `allow-no-explanation` (`settings-require-explanation`) |
| `require-specific` | bool | `false` | When true, a directive that names no linter (bare `//nolint`, or `all`) is reported (`settings-require-specific`) |
| `allow-no-explanation` | list of strings | `[]` | Linter names that may be written without an explanation. Only read when `require-explanation` is on (`settings-allow-no-explanation-without-require`) |

All three together: `settings-all-flags` (no unused finding; explanation and specific findings on every directive they apply to).

### allow-no-explanation

A directive is exempt only when it names at least one linter and **every** name it holds is in the list, compared as written (case-sensitive, no trimming of the list entries):

| Setting | Effect on the fixture's directives | Case |
| --- | --- | --- |
| `[errcheck]` | `//nolint:errcheck` exempt; `//nolint:errcheck,govet`, `//nolint:govet,errcheck` still reported | `settings-allow-no-explanation-errcheck` |
| `[errcheck, govet]` | both multi-linter forms exempt too; `//nolint:govet,errcheck,unused` still reported (`unused` not in the list) | `settings-allow-no-explanation-both`, `settings-allow-no-explanation-unused` |
| `[all]` | exempts nothing: a bare or `all` directive is reported, `//nolint:errcheck` too | `settings-allow-no-explanation-all` |
| `["", nolint]` | exempts nothing | `settings-allow-no-explanation-empty-name` |
| `[ErrCheck, GOVET]` | exempts nothing for `//nolint:errcheck` (case-sensitive); the directive `//nolint:ErrCheck // why` is not affected either way | `settings-allow-no-explanation-case` |
| `[" errcheck"]` | exempts nothing (no trimming) | `settings-allow-no-explanation-space` |

The exemption never applies to a bare `//nolint` or `//nolint:all` (they name no specific linter).

### Value handling (golangci-lint's config loader, not the linter)

| Written value | Behaviour | Case |
| --- | --- | --- |
| absent, `nolintlint: {}`, an unknown key such as `bogus: true` | defaults | `settings-default`, `settings-empty-section`, `settings-unknown-key` |
| bool: `true`, `"true"`, `1`, `2` (any non-zero int) | on | `settings-allow-unused-true`, `settings-allow-unused-1`, `settings-require-explanation-string-true`, `settings-require-explanation-one`, `settings-require-specific-two` |
| bool: `false`, `"false"`, `0`, `""`, `null`, `{}` | off | `settings-allow-unused-false`, `settings-allow-unused-0`, `settings-allow-unused-empty-string`, `settings-allow-unused-null`, `settings-allow-unused-map`, `settings-require-specific-map` |
| bool: `yes`, `abc`, `maybe`, `nope` | `cannot parse '...' as bool: strconv.ParseBool`, exit 3, nothing on stdout | `settings-allow-unused-yes`, `settings-allow-unused-abc`, `settings-require-explanation-maybe`, `settings-require-specific-text` |
| bool given as a list | `expected type 'bool', got unconvertible type '[]interface {}'`, exit 3 | `settings-allow-unused-list` |
| `allow-no-explanation: errcheck` (a string) | read as the one-element list `[errcheck]` | `settings-allow-no-explanation-string` |
| `allow-no-explanation: 3` | read as `["3"]` (exempts nothing here) | `settings-allow-no-explanation-number` |
| `allow-no-explanation: null` | empty list | `settings-allow-no-explanation-null` |
| a map or a nested list as the list | `expected type 'string', got unconvertible type`, exit 3 | `settings-allow-no-explanation-map`, `settings-allow-no-explanation-nested` |

Observed by hand with `golangci-lint config verify` (not a golden): the schema validator is stricter (it wants real booleans and string lists); `run` does not call it.

## Which comments are read

nolintlint looks at line comments only (`//...`). Block comments (`/* nolint */`, `/*nolint:errcheck*/`), a directive inside a block comment (even on its own `//` line), a directive in a string or raw string, and a directive in the middle of other text are never read and never reported (`not-directives`).

A line comment is a candidate when, after `//`, optional blanks and then the word `nolint` follow, and the word ends at a non-word character or at the end (so `//nolintfoo:x`, `//nolint_x`, `//NOLINT`, `//Nolint:x` are not candidates: `not-directives`). Text before the slashes does not matter for position: the candidate is the comment itself, so `x() // hello //nolint:errcheck` is one plain comment (`not-directives`).

Then, in this order of checks:

1. Blanks between `//` and `nolint`: the directive is reported with "should be written without leading space" (kind A). Space and tab both count, any number of them (`format-leading-space`: `// `, `//  `, `//   `, a tab). The slash count does not: `///nolint`, `/// nolint` and `//// nolint` are not reported at all (`format-leading-space`).
2. The shape of the rest decides kind B ("should match", the directive is malformed) or a valid directive (below).

### The accepted shape

After `//nolint`, a valid directive has:

- nothing, or
- `:` then a list of names separated by commas, then optionally an explanation.

A name is one or more of letters, digits, `_` and `-`. Blanks around a name and around a comma are allowed (`: errcheck`, `errcheck , govet`, trailing blanks, tabs before the explanation). The explanation is `//` followed by anything (blanks only is allowed here; `require-explanation` is what rejects it); it may follow the list directly (`errcheck//why`), after any number of blanks or tabs. A bare directive may carry an explanation too (`//nolint // why`).

Reported as malformed, kind B (`format-invalid`, `format-invalid-prefix`):

| Input | Why |
| --- | --- |
| `//nolint:` , `//nolint: `, `//nolint:  `, `//nolint://` | empty list |
| `:,errcheck`, `:errcheck,`, `:errcheck,,govet`, `:errcheck,errcheck,`, `:errcheck , `, `:errcheck, // why` | an empty name (leading, trailing or double comma) |
| `::errcheck`, `:errcheck:govet`, `:a:b // why` | second colon |
| `:errcheck;govet`, `\|`, `&`, `/why`, `err.check`, `go.vet`, `é`, `a b` | a character outside the name alphabet, or two words |
| `:errcheck why`, `:errcheck /* why */`, `:errcheck -- why`, `:govet , errcheck why` | text after the list that is not `//` |
| `//nolint\t:errcheck`, `//nolint :errcheck` | blanks before the colon |
| `//nolint-errcheck`, `//nolint.errcheck`, `//nolint(errcheck)`, `//nolint[errcheck]`, `//nolint errcheck`, `//nolint, errcheck`, `//nolint -- why`, `//nolint - why`, `//nolint errcheck:x`, `//nolint errcheck // why`, `//nolint-x // why` | something other than `:`, a blank-then-`//` or the end after `nolint` |

Names that look odd but are valid: `1`, `_`, `Err-check`, `err_check`, `errcheck2` (valid directives; they are unknown linters, see the stderr warning) (`unused-names`).

The message is `directive `<text>` should match `<form>[:<comma-separated-linters>] [// <explanation>]``. `<text>` is the whole comment as written, without a trailing carriage return (`crlf`), including any explanation. `<form>` is the text before the first `:`, else the text before the first `//` that follows the opening slashes, trimmed of blanks. So `//nolint:errcheck why` shows `//nolint`, `//nolint errcheck // why` shows `//nolint errcheck`, `//nolint -- why` shows `//nolint -- why`.

### What the //nolint filter itself does with these (so what a malformed directive suppresses)

nolintlint's judgement is separate from golangci-lint's suppression, which has its own, looser reading. Observed for `errcheck` findings on the directive's line:

| Directive | Suppresses errcheck? | Case |
| --- | --- | --- |
| leading blanks: spaces (`// nolint:errcheck`, `//  nolint`) | yes | `format-leading-space` |
| `///nolint`, `/// nolint:errcheck`, `//// nolint` | yes | `format-leading-space` |
| a tab after the slashes (`//\tnolint:errcheck`) | **no** (and nolintlint also says it is unused) | `format-leading-space` |
| `:errcheck,`, `:,errcheck`, `:errcheck,,govet`, `:errcheck , `, `:errcheck, // why` (empty names) | yes: the names are split on commas and empties dropped | `format-invalid` |
| `:` with only blanks after it, `:`, `://` | no | `format-invalid` |
| `;`, `\|`, `&`, `:`, `/`, `.`, `é`, `a b` inside the list; `:errcheck why`; `/* */`, `--` after the list | no (the odd text becomes part of one unknown name) | `format-invalid` |
| `//nolint errcheck`, `//nolint errcheck // why`, `//nolint errcheck:x`, `//nolint -- why`, `//nolint - why`, `//nolint :errcheck` | yes: read as a bare `//nolint` (a blank after `nolint` ends the word) | `format-invalid`, `format-invalid-prefix` |
| `//nolint\t:errcheck` | no | `format-invalid` |
| `//nolint-errcheck`, `//nolint.errcheck`, `//nolint(errcheck)`, `//nolint[errcheck]`, `//nolint, errcheck` | no (not a directive for the filter) | `format-invalid-prefix` |
| `//nolint:ErrCheck`, `//nolint:ERRCHECK` | yes: names are matched in lower case | `format-valid` |
| `//nolint:ALL`, `:All`, `:all,errcheck`, `:govet,all` | yes (`all`, any case) | `format-valid` |

Unknown names (`err_check`, `errcheck2`, `unknownlinter`, `vet`, `1`, `_`, `Err-check`, and the v1 names `stylecheck` and `gosimple`) suppress nothing and are listed in one stderr warning, see "stderr".

## Messages

All findings are reported by linter `nolintlint`, with no severity, no related positions. Position is `line:col` of the first slash of the comment, column counted in bytes (`utf8-columns`: `_ = "é日本" /* 😀 */ //nolint` is at byte column 28; `bom`: a byte order mark on line 1 does not shift later lines). End is not observable in the text output; the fix range (below) shows the comment ends at its last byte (`unused-edits`).

| Kind | Message | Needs |
| --- | --- | --- |
| A, leading space | ``directive `<text>` should be written without leading space as `<fixed>` `` where `<fixed>` is `//` plus the text after the blanks | always |
| B, malformed | ``directive `<text>` should match `<form>[:<comma-separated-linters>] [// <explanation>]` `` | always |
| C, unused, bare or with `all` | ``directive `<text>` is unused`` | `allow-unused` false |
| C, unused, named | ``directive `<text>` is unused for linter "<name>"`` | `allow-unused` false |
| D, specific | ``directive `<text>` should mention specific linter such as `<form>:my-linter` `` (`<form>` is `//nolint`, or `// nolint` when the directive has the leading space) | `require-specific` |
| E, explanation | ``directive `<text>` should provide explanation such as `<base> // this is why` `` where `<base>` is the text up to the first `//` after the opening slashes, trimmed | `require-explanation` |

Kind B is exclusive: a malformed directive gets no C, D or E finding (`format-invalid`). A directive can get A, D, C and E together; at one position they come in the order **A, D, C, E**, and the named C findings follow the order of the names in the directive, a name written twice twice (`unused-order`, `unused-named`, `settings-require-specific-and-explanation`).

"Explanation" means `//` followed by at least one non-blank character (`explanation-forms`): `//nolint:errcheck`, `//nolint:errcheck //`, `// ` (blanks only), a trailing tab, `//nolint //` are missing it; `// why`, `//why`, `//x`, `//  x  `, `errcheck//why`, `errcheck  // why`, `errcheck\t// why`, `// why // more` have it; `//nolint:errcheck //nolint:nolintlint` has one (the second directive is just text). The explanation check is skipped for malformed directives, and for a directive that names linters all listed in `allow-no-explanation`.

## Ordering

Findings print sorted by **linter name, then file, then line, then column**; ties keep emission order (the A, D, C, E order above) (`unused-order`: the `errcheck` findings of four files come before the first `nolintlint` finding; `d_test.go` is sorted like any file). Nothing else is guaranteed: with `uniq-by-line: true` findings of the same line collapse, which the fixtures turn off.

## Unused directives

A named C finding is produced for a name only when all of these hold:

1. The name is written in lower case exactly as the linter's own name, and that linter is enabled in this run (`unused-named`: `gosec` not enabled, never reported; `unused-names`: `ErrCheck`, `ERRCHECK`, `GoVet`, `Errcheck` never reported although they suppress, while in `//nolint:Errcheck,govet` the `govet` part is). `typecheck` counts as enabled (`unused-names`). `staticcheck` is judged like any enabled linter (`unused-staticcheck`).
2. The directive did not suppress a finding of that linter (credit rules below).
3. The directive is not for `nolintlint` itself (`self-suppress`: `//nolint:nolintlint` is never unused).

A bare directive is reported when it suppressed nothing at all; a directive with `all` anywhere in its list is reported as the generic "is unused" (`unused-named`: `//nolint:all,govet` is "is unused"; `//nolint:govet,all` is "unused for linter govet", because the name check runs first). When `nolintlint` is the only linter, every bare or `all` directive is unused and no named one is (`only-nolintlint`). With `allow-unused: true` none is reported.

### What "suppressed" is measured on

- The unused judgement happens after exclusions: a finding removed by `linters.exclusions.rules` (by path, or by path and text) never reaches the filter, so the directive that would have covered it is unused (`unused-exclusions`: `excluded.go`, `texted.go`). A directive in a file whose `nolintlint` findings are excluded produces nothing (`silent.go`).
- Files that are not in the run have no findings: with `run.tests: false`, `_test.go` files are not read at all (`tests-excluded`); with tests on, `_test.go` and external test packages (`package p_test`) are judged like any file (`tests-included`).
- Generated files (default `exclusions.generated: lax`): nothing from them, including no nolintlint finding (`generated-lax`). `strict` accepts only the Go convention (the marker line before the `package` clause); a marker after it, or a looser sentence, is not generated and is judged (`generated-strict`). `disable`: judged like any file (`generated-disable`).
- A package with a syntax or type error produces only `typecheck` findings: no nolintlint, no errcheck (`type-error`, `syntax-error`; the other files of a package with a syntax error are not judged either).
- Directives are read even when the linter they name found nothing on the line; the only thing that counts is a finding it removed.

### Credit and immunity (observed; the exact rule is an open question)

The filter gives each directive a line range (see "Range of a directive"). When a finding is removed:

- If an **inline** directive (one after code on its line) covers it, only that directive is credited. An own-line directive whose range also covers the finding stays uncredited and is reported (`unused-credit`: `ownLineAndInline` reports the own-line directive; `nestedInline`, `outerBareInnerNamed`, `outerNamedInnerBare` report the outer directive; the inner one is credited).
- If no inline directive covers it, **every** own-line directive that covers it is credited (`unused-credit`: `stacked`, `nestedOwnLine`, `nestedInlineSecond` where the second `g()` credits the outer one).
- A directive is not reported when its comment lies inside the range of a credited directive of the same linter (or of a bare/`all` one for any linter): `insideUsedOwnLine` (two unused directives inside a used own-line range are not reported, the one after the block is), `insideBare`, `range-file-level` (`a.go`: an unused inline directive in a file with a used file-level directive). When the outer directive is itself unused, the inner ones are reported (`insideUnusedOwnLine`).
- A used inline directive also extends to the node that starts on the next line at the column of the directive's comment (the same expansion an own-line comment gets, see below). So an unused directive on the next line is not reported, and a finding on that node is suppressed, when a node starts at that column. `unused-neighbour`: `sameColumnNode` (the `1` literal of the next statement is at the comment's column), `bareThenNamed`, `allThenNamed`, `declLine`, `literalLine`, `withExplanation`, `leadingSpace` are immune; `twoLines`, `gapLine`, `commentBetween`, `otherColumn`, `otherColumnTwo`, `ifLine`, `closingBrace`, `deeper` are reported; `deferNextLine` shows the suppression side (`defer g()` at column 8 is covered by the directive of `g()   //nolint` whose comment is at column 8, the second `defer g()` is not), while `semicolon` and `funcLiteral` do not match a node and cover nothing.

## Range of a directive

Which lines a directive covers (this is golangci-lint's `//nolint` filter, so it also decides what the other linters report):

| Placement | Covers |
| --- | --- |
| After code on the line | that line |
| Own line (a comment group) | the lines of the comment group, plus the node that starts on the line after the group at the **column of the first comment of the group**, up to that node's last line. The largest such node wins |
| Own line, followed by a blank line | the group only: nothing else (`range-own-line` `own4`, `range-file-level` `b.go`) |
| Own line before the `package` clause, in the same comment group as the clause (no blank line) | the whole file (`range-file-level`: `a.go`, `c.go`, `d.go`, `i.go` after a build constraint and a blank line, `k.go` bare) |
| Same, but a blank line before `package` | nothing beyond the comment, and the directive is unused (`b.go`, `j.go`) |
| After the last declaration, before an import, or inside a block comment | covers its own node only or nothing (`e.go`, `f.go`, `h.go`) |

The covered node is the one starting at that column and line in the syntax tree; any node counts (a call, a composite literal element, a keyed element, a field, a statement, a declaration, a case clause). Observed in `range-own-line` and `range-expr` (one function each):

| Case function | Placement | Result |
| --- | --- | --- |
| `own1` | own line above a statement | that statement only; the next statement is reported |
| `own2`, `own3` | above `if` / `for` | the whole statement including the block; the next statement reported |
| `own4` | blank line between | nothing covered; directive unused |
| `own5`, `own6`, `own7` | comment lines before and/or after the directive in the same group | the first statement after the group |
| `own8` | two stacked directives | both cover the next statement |
| `own11` | above `case` | that clause only |
| `own12` | in a block, as its last line, before `} else {` | nothing; unused (the else branch is reported) |
| `own13`, `own14`, `own15` | first line of an else block, a func literal body, a deferred func | the first statement of the block |
| `own16`, `own17` | directive indented differently from the statement (column differs) | nothing; unused (both statements reported) |
| `own18` | trailing directive then a comment line then a statement | the directive's line only |
| `own19` | last line of the block | nothing; unused |
| `own20` | above a bare block | the statements of the block at that column |
| `own21` | a block comment `/*nolint:errcheck*/`; a `//nolint` followed by `/* block */` then a statement | the former is not a directive; the latter covers the statement |
| `own22` | directive inside `/* */` | not read |
| `own23` | `go g()` then a directive above `go func(){...}()` | the go statement |
| `e1` | above an argument of a multi-line call | that argument; the next one reported |
| `e2` | above an element of a composite literal | that element |
| `e3` | above a keyed element | that element |
| `e4` | above a multi-line function literal element | that element, to its closing brace |
| `e5` | last line of a block before `} else {` | nothing |
| `e6` | inline, in the middle of a call's arguments | its own line |
| `e7`, `e8` | inline on the first line of a multi-line call or binary expression | its own line only |
| `e9` | group `// intro` at column 2, directive at column 3, statement at column 2 | the statement (the group's first column counts) |
| `e10` | group `// intro` at column 3, directive at column 2, statement at column 2 | nothing: the group starts at column 3 |
| `e11` | one statement holding two findings on a line | both |
| `e12` | a statement spanning two lines | both lines |
| `e13` | inline on an element | its own line |
| `e14` | two elements on one line, a third on the next | the line of the directive's element, both on it |
| `e15` | above a keyed field of a struct literal | that field |
| `T` (struct) | above a field with a tag | that field |
| top-level `v1`, `v4`, `v6`, `f1`, `f3`, `f4`, `m2` | above a var, a `var (` group, a group member, a function, a method, with a doc comment around it | the declaration, whole group for `var (`; a member only when the directive is inside the group |
| `f5` | blank line between the directive and the function | nothing |
| `f7` | label, directive, then `for` | the loop |

## Interaction with other linters

- **`//nolint:nolintlint` hides nolintlint's own findings**, like any linter name: on the same line (`//nolint:errcheck,nolintlint`), as an own-line directive over a following statement (it hides the unused finding of the inner directive), and as a function-level directive over a body. The name matches case-insensitively (`//nolint:NOLINTLINT`). A bare `//nolint` or `all` on a line does **not** hide the nolintlint findings of that same line: they are reported (`self-suppress`: `//nolint // x` still gets the specific finding; `//nolint:errcheck //nolint:nolintlint` still gets the unused finding, because the second directive is only explanation text; `unused-edits`).
- A directive that is flagged unused or malformed is still active when the filter reads it; a malformed one may or may not suppress (table above).
- Findings of other linters keep their own order; nolintlint's come in its alphabetical slot (`unused-order`, `unused-staticcheck`: `nolintlint` before `staticcheck`).
- `staticcheck`: `//nolint:staticcheck` suppresses its findings and is judged like any named linter; `//nolint:SA1019` and `//nolint:sa1019` suppress nothing (they are unknown names); `stylecheck` and `gosimple` are unknown names too since v2 (`unused-staticcheck`).
- A multi-comment line (`g() /* a */ //nolint:errcheck`) reads the `//` comment; text after the list such as `/* b */` makes it malformed (`multiple-comments-per-line`).

## stderr

Directives that name unknown linters make golangci-lint print one warning on stderr, with the names lower-cased, sorted and deduplicated, the empty name included when a list has a trailing comma:

```
level=warning msg="[runner/nolint_filter] Found unknown linters in //nolint directives: , 1, _, err-check, ..."
```

It does not change the exit code and is not a nolintlint finding (`unused-names`, `format-invalid`, `only-nolintlint`). Cases where it appears have a `stderr.golden`.

## Suggested fixes

The JSON report carries `SuggestedFixes` (one text edit each); `edits.golden` lists them as `file:line:col [from,to) "new text"`, offsets in bytes from the start of the file (a byte order mark counts, `bom`):

| Finding | Edit |
| --- | --- |
| A, leading space | replace the slashes and the blanks after them with `//` (`format-leading-space`, `unused-edits`) |
| C, bare or with `all` (the generic "is unused") | delete the comment, from its first slash to its last byte (`unused-edits`: `//nolint:all // why` too, `//nolint:all,govet` too) |
| C, named, directive with one name | delete the comment |
| C, named, directive with two or more names (also `errcheck,errcheck`) | none |
| B, D, E | none |

The deletion does not take the blanks before the comment; an own-line directive leaves an empty line. Observed by hand (not a golden): `golangci-lint run --fix` applies these edits and then reformats the touched file (the trailing comment alignment of neighbouring lines changes), and a multi-name unused directive stays.

## Not reported

- A directive for a linter that is not enabled, and unknown names (only the stderr warning).
- Upper-case names that are otherwise unused (see above).
- `//nolint:nolintlint`, ever, as unused.
- Block comments, comments in strings, `//NOLINT`, `//nolint_x`, `//nolintx:y`, text before the slashes (`not-directives`).
- Anything in a file that is generated (lax), in a `_test.go` file when `run.tests: false`, or in a package that does not compile.
- `///nolint` and `/// nolint`: not read by nolintlint although the filter honours them (`format-leading-space`).
- Directives for a linter whose findings were produced and suppressed (the whole point).
- An unused directive immediately after a used one in the situations of "Credit and immunity".

## Encodings and layout

- CRLF files: the directive text in the message drops the carriage return; positions and fixes are unchanged (`crlf`).
- A byte order mark: offsets in fixes include it; line 1 column numbers are bytes after it (`bom`).
- A file without a final newline: a directive on the last line is judged normally (`no-final-newline`: `9:1`).
- `//line` directives: findings are reported at the remapped file and line with column 0, and golangci-lint prints a warning on stderr with an absolute path; not kept as a fixture because the path is not stable (observed by hand).

## Consistency test

`spec_test.go` (no implementation) checks, for every case: the files exist and the config carries the harness keys; `exit.golden` is 0, 1 or 3 with a `stderr.golden` for 3; exit 0 means `0 issues.`; each finding quotes the source line of the file at that line, its column is inside the line, and for a nolintlint finding the directive in the message starts at that column; the message has one of the known shapes and its parts (fixed form, expected form, example, linter name) follow the rules above; findings are in (linter, file, line, column) order and, at one position, in A, D, C, E order; the summary counts match; a finding that needs a setting appears only when the setting is on (`allow-unused` hides the unused kind); `edits.golden` offsets point at the comment or the blanks on the right line and column, and exactly the findings that this spec says carry a fix carry one.

## "vxc today" differences

vxc has a partial nolintlint: the `//nolint` reader in `kit/nolint`, the rule `nolint-unused` in `lint/rules`, listed as `partial` in `docs/linters-coverage.md`. Differences from the behaviour above, measured with a throwaway test that runs `kit/nolint` `Parse`, `Suppress` and `Unused` on the fixtures (`range-own-line`, `range-expr`, `unused-neighbour`, `unused-credit`, `range-file-level`) against the golangci-lint goldens, on `main` and on the branch of a separate change:

| Area | golangci-lint 2.15.0 | vxc today |
| --- | --- | --- |
| Rule id and wording | `nolintlint`, the messages above | rule `nolint-unused`, message `//nolint directive for <name> suppresses nothing` (DIVERGENCES `nolint-unused-text`) |
| Kinds A, B, D, E | reported | not implemented: no format check, no leading-space finding, no explanation or specific check |
| Settings | `allow-unused`, `require-explanation`, `require-specific`, `allow-no-explanation` | none read; the migrator only checks `allow-unused` to decide whether to keep `nolint-unused`; the rule is off by default and never reports a bare or `all` directive |
| Which linters are judged | every enabled linter | only vxlint rules that ran (`active`) and the `govet` analyzer group; a directive for any other linter is ignored |
| Name case | `ErrCheck` suppresses and is never reported unused | names are lower-cased on read, so `ErrCheck` would be judged as `errcheck` |
| Duplicates | `errcheck,errcheck` unused is reported twice | reported once |
| Fixes | A and C carry text edits | none |
| Unknown-linter warning | stderr warning | none |
| Order, position | linter, file, line, column; position is the comment start | the same position (comment start); ordering is the rule engine's |
| Exclusions before the filter | an excluded finding leaves its directive unused | not measured |
| `//nolint:SA1019`, `stylecheck`, `gosimple` | suppress nothing | `staticcheck` matches any rule starting with `SA`; the others are not mapped |
| Reader | blanks (not tabs) after the slashes, any number of slashes; a blank after `nolint` makes it bare | the same (`strings.TrimLeft(comment, "/ ")` and `^nolint( \|:\|$)`); but a malformed list such as `errcheck;govet` is read as one unknown name, as the filter does |

Range and credit, per case, measured on the five fixtures. "Suppression" compares which findings the directives hide; "Unused" compares the named unused findings (the other linter names `govet` in the fixtures of `errcheck` are an artefact of the throwaway test and ignored).

| Case function | `main` | a separate change |
| --- | --- | --- |
| `range-expr` `e1` (argument), `e2` (element), `e3` (keyed element), `e14` (two elements on a line), `e15` (struct field) | next sibling reported by golangci-lint, hidden by `main`: **differs** | same as golangci-lint |
| `range-expr` `e5` (directive before the closing brace) | `main` hides the else branch: **differs** | same |
| `range-expr` `e10` (group column differs from the statement) | `main` hides it: **differs** | same |
| `range-own-line` `own12` (before `} else {`), `own16`, `own17` (column differs) | `main` hides: **differs** | same |
| `range-expr` `e4`, `e6`..`e9`, `e11`..`e13`; `range-own-line` the other functions; `range-file-level` | same as golangci-lint | same |
| `unused-neighbour` `deferNextLine` (inline directive expanded to the node on the next line at its column) | `main` does not hide the first `defer g()`: **differs** | same as golangci-lint |
| `unused-neighbour`: immunity of the next-line directive (`sameColumnNode`, `twoLines`, `bareThenNamed`, `allThenNamed`, `declLine`, `literalLine`, `withExplanation`, `leadingSpace`) | vxc reports these directives as unused where golangci-lint does not: **differs** (8 of them) | unchanged: **differs** |
| `unused-credit`: exclusive credit to the inner inline directive (`nestedInline`, `ownLineAndInline`, `outerNamedInnerBare`) | vxc credits every covering directive, so it misses the outer unused ones: **differs** | unchanged: **differs** |
| `unused-credit`: immunity inside a used range (`insideUsedOwnLine`, `insideBare`) and `range-file-level` `a.go` | vxc reports the inner unused directives: **differs** | unchanged: **differs** |

So a separate change closes every suppression difference found on these fixtures (0 of 8 on `range-expr`, 3 on `range-own-line`, 1 on `unused-neighbour` on `main`; 0 after) and none of the unused ones: those are the credit and immunity rules, which `Unused` does not model. Not run: the kubernetes corpus check of a separate change.

## Open questions

1. The exact credit and immunity rule of "Credit and immunity" is a description of observed results, not a derivation: it is consistent with every fixture, but a rule that credits "the innermost covering directive" and one that credits "inline before own-line" give the same output on them. A fixture with two own-line directives of different widths and an inline directive in the narrower would tell them apart.
2. Whether the used-range expansion of an inline directive applies when the node on the next line is a comment-only line, a type, or a generic instantiation (only calls, literals, identifiers and statements were probed).
3. The fix output when the directive is the only thing on its line (the empty line is left by the edit; the effect of `--fix` on that line was not captured as a golden).
4. How a `//line` directive in the middle of a file shifts the unused judgement (positions are remapped; a stable fixture needs a path that exists).
5. The behaviour with `--new`, `--new-from-rev`, or `issues.fix` is not specified: the fixtures run the whole tree.
6. The output formats other than text and JSON (SARIF, checkstyle) were not compared; they carry the same message and position.

## Case index

`format-valid`, `format-invalid`, `format-invalid-prefix`, `format-leading-space`, `not-directives`, `explanation-forms`, `multiple-comments-per-line`: reading and the accepted shape.

`unused-named`, `unused-names`, `unused-staticcheck`, `unused-edits`, `unused-order`, `unused-exclusions`, `unused-credit`, `unused-neighbour`, `only-nolintlint`, `clean`: the unused judgement.

`range-own-line`, `range-expr`, `range-file-level`: the range of a directive.

`self-suppress`: `//nolint:nolintlint`.

`tests-included`, `tests-excluded`, `generated-lax`, `generated-strict`, `generated-disable`, `type-error`, `syntax-error`: what is judged.

`crlf`, `bom`, `utf8-columns`, `no-final-newline`: encodings and layout.

Settings: `settings-default`, `settings-empty-section`, `settings-unknown-key`, `settings-allow-unused`, `settings-allow-unused-true`, `settings-allow-unused-1`, `settings-allow-unused-0`, `settings-allow-unused-false`, `settings-allow-unused-null`, `settings-allow-unused-empty-string`, `settings-allow-unused-map`, `settings-allow-unused-list`, `settings-allow-unused-yes`, `settings-allow-unused-abc`, `settings-require-explanation`, `settings-require-explanation-string-true`, `settings-require-explanation-one`, `settings-require-explanation-maybe`, `settings-require-specific`, `settings-require-specific-two`, `settings-require-specific-map`, `settings-require-specific-text`, `settings-require-specific-and-explanation`, `settings-all-flags`, `settings-allow-no-explanation-errcheck`, `settings-allow-no-explanation-both`, `settings-allow-no-explanation-all`, `settings-allow-no-explanation-empty-name`, `settings-allow-no-explanation-case`, `settings-allow-no-explanation-space`, `settings-allow-no-explanation-unused`, `settings-allow-no-explanation-without-require`, `settings-allow-no-explanation-string`, `settings-allow-no-explanation-number`, `settings-allow-no-explanation-null`, `settings-allow-no-explanation-map`, `settings-allow-no-explanation-nested`.

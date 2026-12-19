# depguard: black-box specification of golangci-lint 2.16.0

Issue a separate change (task `gpl-depguard-spec`). The peer is the `depguard` linter ("Go linter that checks if package imports are in a list of acceptable packages") as golangci-lint 2.15.0 runs it, built with Go 1.27.3 and run with Go 1.27.3 as the toolchain. Everything here was observed by running the `golangci-lint` 2.15.0 binary on fixtures of our own and by reading golangci-lint's documentation and `.golangci.reference.yml`. The linter's source code was never opened. A reimplementation (vxc is MIT) works from this file and from the fixtures in `testdata/spec/`.

Decisions of a separate change applied: the target is what `golangci-lint run` does (CI runs `run`), and a golangci configuration is decoded as loosely as the peer decodes it (numbers become strings, one string becomes a one-item list, unknown keys are dropped, rule and mode names are lower-cased).

## Fixtures

`testdata/spec/<NN-case>/` holds one run of golangci-lint each:

| File | Meaning |
| --- | --- |
| `.golangci.yml` | The configuration (version 2). `depguard` only, `exclusions.generated: disable` unless the case tests it, `issues.max-issues-per-linter: 0`, `max-same-issues: 0`, `uniq-by-line: false` unless the case tests the defaults |
| `go.mod.txt`, `**/*.go.txt` | The sources, stored with a `.txt` suffix so gofmt, vxfmt and the Go tool leave them alone. Materialised by dropping the suffix (`go.mod.txt` becomes `go.mod`) |
| `NOTE` | One sentence on what the case pins |
| `expected.txt` | Stdout of `golangci-lint run --output.text.path stdout --output.text.print-issued-lines=false --show-stats=false --path-mode=abs [args] ./...`, absolute paths made relative to the case root, with the issues that share one `file:line:column` sorted by text (see "Ordering") |
| `expected.json` | The same issues from `--output.json.path stdout`: linter, text, file, line, column, offset |
| `expected.stderr` | Stderr when non-empty (warnings, errors; stack traces replaced by `<stack trace omitted>`) |
| `exit` | The exit code: 0 clean, 1 issues, 3 run or configuration error |
| `args`, `cwd` | Extra golangci-lint flags, and the sub-directory the run starts in (relative to the case root) |
| `GITINIT` | The run happens in a fresh `git init` repository whose root is the case root |
| `extra-goroot-dirs` | The run uses a copy of GOROOT whose `src` also has these empty directories (one per line); the copy symlinks the real files |

`lint/rules/importpolicy/testdata/spec/regen.ts` regenerates every golden from the golangci-lint on PATH, and refuses any version but 2.16.0 (`bun run regen.ts [case-prefix...]` from `lint/rules/importpolicy/testdata/spec`): each case runs in a fresh temporary directory with a fresh golangci-lint cache, and is run again until two runs agree (a case whose output keeps changing is reported as `UNSTABLE`). With `VXLINT=<path>` it also prints the "vxc today" comparison. `spec_test.go` is the consistency runner: every case has its files and a NOTE and is listed in the index below; the exit code agrees with the golden; `expected.json` and `expected.txt` say the same thing; every `depguard` message has the documented shape and a lower-case list name (or `Main`); and, away from `//line` directives, the reported line, column and byte offset point at the start of an import spec whose path, with its double quotes trimmed, is the one in the message. It does not implement the linter.

Run the goldens on a clean cache: a stale golangci-lint cache replayed an old result for a changed `files` list once (not reproduced afterwards).

## What the linter does

For every Go file that golangci-lint analyses (see "Host behaviour"), for every import spec of the file, for every rule whose `files` selects the file, depguard decides whether the import is allowed. A refused import is one issue: linter `depguard`, no severity, no suggested fix, no end position, a single position (`--fix` changes nothing, case 101).

### Settings (`linters.settings.depguard`)

One key, `rules`: a map from a rule name to a rule.

| Key | Type | Default | Effect |
| --- | --- | --- | --- |
| `rules.<name>` | map | none | One rule. The name is lower-cased by the configuration loader and is printed in the message (case 62). Two names that differ only by case are one rule, and which definition survives is not stable (a three-way test flipped between runs): avoid them |
| `rules.<name>.list-mode` | string | `original` | `original`, `strict` or `lax`, compared case-insensitively (case 64); empty and null mean `original` (cases 17, 19); any other value, including a number, is a run error: `<value> is not a known list mode`, exit 3 (cases 18, 55) |
| `rules.<name>.files` | list of strings | `["$all"]` | Which files the rule applies to; see "File selection". One string is read as a one-item list (case 54); `[]` means the default (case 24) |
| `rules.<name>.allow` | list of strings | empty | Package entries that are allowed; see "Entries" |
| `rules.<name>.deny` | list of `{pkg, desc}` | empty | Package entries that are refused, each with an optional description. `pkg` is read as a string (a YAML number is accepted, case 60), `desc` null or missing is no description (case 59) |

Rules with no content:

- With no `rules` key, `rules: {}`, `rules:` (null), `depguard: {}`, no `settings` at all, or only rules that are `{}` or null, the implicit rule applies: name `Main` (capital M, the one name that is not lower-cased), `list-mode` original, files `$all`, `allow: [$gostd]`, no deny (cases 1 to 5, 65). The reference file calls it "only allow $gostd in all files".
- As soon as one rule has content, `Main` does not exist (case 20: an empty rule next to a real one is ignored).
- A rule that is a non-empty map without any entry in `allow` and `deny` is a run error: `must have an Allow and/or Deny package list`, once per such rule, exit 3. That covers a rule with only `files` (case 21), `deny: []` and `allow: []` (case 22), only `list-mode` (case 104) and only an unknown key (case 105).
- Decoding errors are run errors, exit 3, from the configuration loader: `deny` as plain strings (`'linters.settings.depguard.rules[r].deny[0]' expected a map, got 'string'`, case 52), `allow` as maps (case 53), `rules` as a list (case 56), a rule that is a string (case 57), a version 1 configuration (case 67). The exact texts are in the `expected.stderr` files.
- A run panic (exit 3, stderr `runtime error: index out of range [-1]`, `<stack trace omitted>`) happens for an empty string entry: `allow: [""]`, a null item in `allow`, a deny entry with `pkg: ""` or with no `pkg` (cases 49 to 51, 61). The panic aborts the whole run, with no issue from any linter.
- Unknown keys at any level are ignored (case 58). YAML anchors and merge keys work (case 68).
- `depguard` is in no default set: with nothing enabled golangci-lint itself fails with `Running error: no linters enabled`, exit 3 (case 66).

### Entries

An entry is a string. Three kinds:

- the variable `$gostd` (only this spelling; `$GOSTD`, `$gostdd`, `$all`, `$test`, `$` and anything with a space are plain text that matches nothing, case 44);
- an exact entry, ending in `$`: it matches only the import equal to the text before the `$`;
- a prefix entry: it matches an import that begins with it as plain bytes (not path elements: `github.com/pkg/errors` also matches `github.com/pkg/errorsx`, case 8). No glob characters: `*`, `**`, `?` are ordinary characters (case 103). Matching is case-sensitive (case 31).

The import path used is the literal as written in the source with the double quotes trimmed, not the decoded value (case 34): a raw-string import keeps its backticks (so `` `fmt` `` is not the standard library and the default rule refuses it) and an escape such as `"f\x6dt"` is not decoded.

#### The sorted-list rule (a peer quirk that decides results)

Entries of one list (`allow`, or the `deny` pkg values) are matched through one bytewise-sorted list, and only one neighbour is consulted. For an import `P`:

1. If `P + "$"` is an entry, there is an exact match of length `len(P)+1`.
2. Let `C` be the greatest entry of the sorted list that is less than or equal to `P` (bytewise, the `$` of an exact entry being an ordinary byte). If `C` exists, does not end in `$` and `P` begins with `C`, there is a prefix match of length `len(C)`.
3. The match is the longer of those two, if any.

Consequences, all pinned by fixtures: the order in which entries are written does not matter (cases 35, 36); with `[a, a/b]` the import `a/c` is not matched although `a` is its prefix, because its neighbour is `a/b` (cases 35, 37, 38, 39 for deny); `-` sorts before `/`, so `a-b` sits between `a` and `a/b` (case 38); an exact entry `a/g$` sorts before `a/g/h` and shadows the shorter `a` for imports under `a/g/` (cases 40, 41, 42); duplicates are harmless (case 43). A rewrite must reproduce the neighbour rule, not "any entry is a prefix".

#### `$gostd`

`$gostd` is not a separate test: it adds the names of the directories directly under `$GOROOT/src` to the entries of the same list, and the whole list is then matched with the neighbour rule above (cases 46, 107, 110 to 113). A directory entry overrides a literal entry of the same text, whatever the order of the two, and takes the description of the last `$gostd` of the list (cases 114, 115). Because the list is shared, a literal entry that sorts between a standard directory and the imports under it shadows them: with `allow: [$gostd, go.etcd.io]`, `go/ast`, `go/token`, `go/build/constraint` and `gofmt` are refused (their neighbour is `go.etcd.io`, not `go`), while `fmt`, `net/http` and `go` stay allowed (case 110). The same holds in `deny` (case 112) and for any second entry that sorts between `go` and the import (`go.`, `go-`, `goa`, `go/ast$`, `go/ast`; not `go/`, `zzz`, `net/zzz`, case 111). Files in `src` (`go.mod`, `go.sum`) and directories deeper than one level are not entries; only directories count (a symlink to a directory and a regular file do not, observed by hand).

The dot rule: a prefix entry that has no `/` and no `.` (every standard directory is one, so are literal entries such as `foo`, `fo` or `go`) matches only an import that contains no `.` anywhere. So `fmt/a.b`, `a.b/fmt`, `foo.bar` and `golang.org/x/...` are not matched by `fmt`, `foo` or `go` (cases 46, 115); an entry with a `/` or a `.` (`foo/`, `foo/x`, `foo.bar`) matches dotted imports under it as usual. `fmtx`, `strings0`, `gofmt`, `net/foobar`, `math/rand/v3` and `unsafe` are standard; `foo`, `m`, `C`, `Fmt`, `os.exe` and `fm` are not. The list is read from the GOROOT of the toolchain at run time (`GOROOT` of `go env`), so it follows the Go version: the golden is for Go 1.27.3, and cases 98, 107 and 108 use an extra directory instead of a version-specific name. The match length of a directory entry is the length of the directory name (`net` for `net/http`: 3; `strings` for `strings`: 7) (cases 47, 48, 108), not of the import.

Duplicate literal entries: the description of the last one wins (case 114).

### Decision

Let `A` be the longest allow match of the import (a `$gostd` match counts with its length) and `D` the longest deny match, each possibly none. An allow list is "empty" when it has no entries at all.

| `list-mode` | The import is refused when |
| --- | --- |
| `original` | `D` exists, or the allow list is not empty and `A` does not exist. Lengths are not compared: a deny match always wins (cases 10, 11, 45, 99) |
| `strict` | `A` does not exist, or `D` exists and `D >= A` (an equal length refuses) |
| `lax` | `D` exists and (`A` does not exist or `D >= A`) |

(cases 11 to 16, 45, 47, 48, 99). Examples: in `strict`, `allow github.com/f$` beats `deny github.com/f` for `github.com/f` (13 against 12), `deny github.com/g$` beats `allow github.com/g`, equal entries refuse; in `lax` an import in neither list is allowed; `strict` with only `deny` refuses everything (case 99). Allow `$gostd` against deny `crypto` (6 and 6) refuses `crypto/sha256`; against deny `stri` (4) it allows `strings` (7); allow `net/` (4) beats deny `$gostd` (3, `net`) for `net/http` while allow `net` (3) does not, and `strings$` (8) beats `$gostd` (7) for `strings` (cases 14 to 16, 47, 48).

### Message

`import '<path>' is not allowed from list '<name>'`, followed by `: <desc>` when the decisive deny entry has a non-empty description. `<name>` is the lower-cased rule name or `Main`. `<path>` is the literal text described above. The description of the deny entry that produced `D` is used whenever `D` exists, also in `strict` and `lax` when the refusal is "not in the allow list" but a deny entry also matched; an import refused only for not being allowed has no description (cases 6 to 10, 12, 30, 32). The description and the name are printed as they are, with quotes, `%`, newlines and non-ASCII characters unchanged (case 30); the text output of a multi-line description is multi-line.

### Position

The line and column of the start of the import spec: the alias (`b`, `.`, `_`) when there is one, otherwise the path literal. Columns count bytes (case 106). Grouped, single, several on a line and one-line groups give the position of each spec (cases 29, 102). The same path imported twice is two issues (case 29). Lines or files remapped by `//line` directives use the remapped position (case 82), with no column when the directive gives none.

### File selection (`files`)

A rule applies to a file when, given its list `F` (default `[$all]`):

- `F` has no entry that is not negated, or the file matches at least one non-negated entry; and
- the file matches no negated entry.

Entries: `$all` (every file), `$test` (a file whose name ends in `_test.go`, in an internal or external test package alike, case 78), `!X` (negation of `X`, `X` being a variable or a pattern), and patterns. `!$all` selects nothing, `files: [""]` selects nothing, a lone `!` selects everything, `["**/a.go", ""]` is `**/a.go` (cases 24 to 27, 100). The order of entries does not matter (case 26).

Patterns are globs matched against the absolute path of the file, as a whole: `*` any run of characters except `/`, `**` any run including `/`, `?` one character except `/`, `[...]` a character class, `{a,b}` alternatives. A relative pattern never matches (`*.go`, `a.go`, `sub/**`, `./a.go`), although the reference file says relative paths are relative to the run directory; `**/*.go` matches everything because the absolute path always has a `/` before the name; `/**/` followed by a literal name also matches that name directly under the directory (`${base-path}/**/a.go` selects `a.go` and `test.go` at the base), but followed by anything with a wildcard it needs at least one directory in between (`${base-path}/**/*.go`, `**/?.go`, `**/[a].go`, `**/{a,s}.go` and `**/*_test.go` select `sub/s.go` and not the files at the base), and `**/**/a.go` selects nothing (cases 25, 88 to 93, 109). Two placeholders are substituted anywhere in the pattern text before matching:

| Placeholder | Value |
| --- | --- |
| `${config-path}` | The directory of the configuration file |
| `${base-path}` | By `run.relative-path-mode`: `cfg` (default) the configuration directory, `gomod` the directory of the `go.mod` of the module analysed, `wd` the run directory, `gitroot` the root of the git repository (cases 88 to 93) |

An unknown placeholder, `$base-path` and a placeholder in the middle of a pattern are not substituted and select nothing (case 96). `relative-path-mode: gitroot` outside a repository and an unknown mode are run errors, exit 3 (cases 94, 95). The configuration may sit in another directory (`-c`), and the run may start in a sub-directory: only that directory is analysed, `**/*.go` still matches, relative globs still do not (case 87).

### Ordering

Issues are sorted by file path compared bytewise as a whole string (`B.go`, `a.b/a.go`, `a.go`, `a/a.go`, `a_b/a.go`, case 84), then line, then column. Several issues at one position (several rules refusing one import) have no stable order in the peer: with few issues (case 28, seven) they came out sorted by rule name every time, with many (case 24, 27) the order changed from run to run. The goldens list them sorted by text; a rewrite should sort them by rule name and then by text. Within one file, issues come in source order. When two rules refuse the same import on the same line, `uniq-by-line` (default true) keeps one of them (`one`, not `two`, in case 85).

## Host behaviour (shared by every linter, listed because it decides what depguard prints)

- Packages: files excluded by build constraints are not analysed (`//go:build`, `_windows` suffix, `ignore`); `--build-tags` brings them back (cases 79, 80). `testdata`, `vendor`, directories starting with `.` or `_` and non-Go files are never walked (case 83). `run.tests: false` removes every `_test.go` file, external test packages included (case 77); the default lints them (case 78).
- Generated files: `exclusions.generated` `lax`, `strict` and the default (unset, which is `lax` in 2.15.0) skip a file marked `Code generated ... DO NOT EDIT.`; `disable` lints it (cases 72 to 75).
- `//nolint`: a trailing `//nolint:depguard`, `//nolint`, `//nolint:all` and `// nolint: depguard // reason` silence the spec on that line; an own-line directive silences the next spec only (`b` silenced, `c` not); an own-line directive before an `import` declaration or group silences all of it; a directive for another linter silences nothing; `package m //nolint:depguard` silences nothing, an own-line directive above the `package` clause silenced the file's imports (case 76). This is the area of a separate change.
- `exclusions.rules` (text and path) remove depguard issues after the fact (case 86).
- Default limits (50 per linter, `uniq-by-line`) apply when `issues` is unset (case 85).
- Type errors in function bodies do not stop depguard and are not printed (case 69); an unresolved import is reported like any other (case 70). A syntax error anywhere stops all linters, only the error is printed as a `typecheck` issue (case 71), and so does a load error such as importing an `internal` package of the standard library (case 97). cgo: `import "C"` is a spec like any other and is refused by the default rule; the other imports of the file are checked (case 81).
- A directory name with a space makes the loader reject the package: the result alternated between exit 1 with the other files reported and exit 7 with nothing, so it is not fixtured.

## Behaviour table

| Input | Output |
| --- | --- |
| No settings, `import "github.com/x/y"` | `a.go:L:C: import 'github.com/x/y' is not allowed from list 'Main' (depguard)`, exit 1 |
| No settings, only standard-library imports | nothing, exit 0 |
| `deny: [{pkg: math/rand$, desc: use v2}]`, `import "math/rand"` | `... is not allowed from list 'main': use v2` |
| same, `import "math/rand/v2"` | nothing (exact entry) |
| `deny` and `allow`, `strict`, equal entries | refused (tie goes to deny) |
| `allow: [a, a/b]`, `import "a/c"` | refused (neighbour is `a/b`) |
| `allow: [$gostd]`, `import "fmtx"` | allowed; `fm` refused |
| rule `files: ["*.go"]` | never matches; `["**/*.go"]` matches all |
| `import _ "x"; import _ "y"` on one line | two issues, columns of each `_` |
| `` import `fmt` `` with the default rule | refused (`'`fmt`'`) |
| `rules: {r: {list-mode: bogus}}` | stderr `bogus is not a known list mode`, exit 3 |
| a rule with only `files` | stderr `must have an Allow and/or Deny package list`, exit 3 |
| `allow: [""]` | panic, exit 3 |

## Coverage

Settings: `rules` (unset, null, `{}`, empty and unknown-key rules), `list-mode` (three values, case, empty, null, unknown, number), `files` (variables, negation, globs, placeholders, five path modes, string form, empty and odd entries), `allow` and `deny` (prefix, exact, `$gostd`, unknown variables, duplicates, glob characters, whitespace, empty and null entries, missing pkg, number pkg, missing and null desc). Cases: the modes on matrices with all length relations, the sorted-list rule (allow and deny, exact entries, punctuation, depth, order), `$gostd` membership, length and sorted directories (with a fake GOROOT), message shapes, positions, literal import text, generated files, `//nolint`, tests, build tags, cgo, `//line`, ignored directories, ordering, default limits, exclusions, sub-directory runs, loader and syntax errors, `--fix`.

## vxc before the native rule

This section records the comparison that opened the work; the native rule of the next section replaces most of it.

Measured with `vxlint` built from origin/main (2cda5089) on the first 109 fixtures (`VXLINT=<vxlint> bun run lint/rules/importpolicy/testdata/spec/regen.ts` prints the table), once with `-delegate=false` (what vxc implements itself) and once with the default (a `.golangci.yml` read directly delegates depguard to golangci-lint when its options go beyond the native rule). "Same" means the same findings in the same order once the ` (depguard)` suffix is removed.

What vxc has: a native rule `deny-import` (`lint/rules/denyimport`, NOTICE: written from documented behaviour) fed by `lint/migrate` from `linters.settings.depguard.rules`. Per rule it keeps the name, a files kind (`all`, `tests`, `sources`, from `$all`, `$test`, `!$test` and the glob spellings `**/*_test.go`, `!**/dir/**`, `!**/dir/*`) and the `deny` entries (`pkg`, `desc`); it migrates nothing else (`allow` is dropped with a note, any other `files` entry is dropped with a note) and reads the legacy `packages` list.

| | Native (`-delegate=false`) | Default (delegation) |
| --- | --- | --- |
| Same as the peer | 36 of 109 | 66 of 109 |
| Exit code differs | 69 | 34 |
| No finding where the peer has some | 50 | 15 |

Differences, by cause:

1. No implicit `Main` rule: with no settings, `rules: {}`, `rules:` or an empty rule vxc finds nothing and exits 0 (cases 1 to 5, 65), also when delegated. The peer refuses every non-standard import.
2. No `allow`, no `list-mode`, no `$gostd`, no sorted-list rule: allow lists, `strict` and `lax`, `$gostd`, sorted-neighbour matching are not native (50 cases give 0 findings natively). Delegation covers most of them: 66 are identical, because golangci-lint runs. Where the options stay within the native rule's reach (deny-only lists, cases 6, 29, 30, 32, 39, 62, 63) the native rule answers and differs: it checks every deny entry as a prefix, so `[a, a/b]` also denies `a/c` (cases 32, 39), it reports raw-string imports like a normal import (case 29, 34), and it prints a trailing `: ` when the description is empty (case 6; the peer omits the colon and the description).
3. File filters: `files` globs other than the recognised spellings are dropped with a note and the list then applies to every file, `!$all` is not read as "nothing" (cases 24 to 26, 88 to 93: 36 findings against 27 in case 24); `${base-path}` and `${config-path}` are not understood.
4. Configuration read strictly where the peer is loose: a single-string `files` is rejected (`files must be a list`, exit 2, case 54) where the peer reads it as a one-item list, and rule names, numeric `pkg` and `list-mode`, and unknown keys differ (cases 55, 58 to 60, 62, 63); the peer's panics and decoding errors (cases 49 to 53, 56, 57, 61) become exit 1 or 2 with vxlint's own wording, or pass with exit 0 (cases 22, 52, 66, 104, 105).
5. Generated files: `exclusions.generated: disable` lints a generated file, as the peer does (case 72, identical since the host reads `exclusions.generated`).
6. Host differences shared with the other linters: after a syntax error vxlint still reports the healthy package, counts `1 files failed to load or parse` and exits 2, where the peer prints only the syntax error as a `typecheck` issue (case 71); an `internal` import that the loader rejects is not noticed (case 97); `--build-tags` is not honoured natively (case 80); cgo `import "C"` is not reported (case 81); `exclusions.rules` is "not covered in full" for depguard and leaves one finding more (case 86); a run from a sub-directory with the config above it fails when delegated (case 87).
7. Exit codes: a run or configuration error of the peer is exit 3, vxlint exits 3 as well since a separate change (cases 18, 21, 49 to 51, 53, 55 to 57, 61, 94, 95) or 1 (case 67), or 0 when it ignores the error (cases 22, 52, 66, 104, 105); a package that does not load is exit 1 for the peer and 2 for vxlint (case 71). With delegation, exit 0 where the peer exits 1 in 15 cases (the findings it misses above).
8. The ` (depguard)` suffix is not printed by vxlint's text format.

## The native rule

`import-policy` (`lint/rules/importpolicy`, the same folder as this spec) reproduces the rule. `lint/app/importpolicy_golden_test.go` runs vxlint with `-delegate=false` on every case, through the read-through of the `.golangci.yml`, and compares the findings (same position, same text, same-position issues by rule name) and the exit code with the golden: 98 of 109 are identical. `deny-import` is not replaced: it keeps the Versatile shared lists, `skip-dirs` and the legacy `packages` list, and prefix-matches every entry; one rule cannot be both without a mode switch, so the faithful rule sits next to it and `depguard` migrates to the new one.

Choices where the spec leaves room: two rule names that differ only by case keep the definition whose name sorts first bytewise (`Alpha` before `alpha`, as in cases 62 and 63); an entry that makes depguard panic (an empty `allow` entry, a null `allow` item, a deny entry with no `pkg`) is a configuration error; a description is trimmed of surrounding blanks (case 30); `$gostd` reads `GOROOT` from the environment, else `go env GOROOT`, when the first file is checked; a version 1 file with a `rules` map is read like a version 2 one.

The 2 cases that differ are host behaviour, each with its reason and issue in the table `divergences` of `lint/app/importpolicy_golden_test.go`: 67 (a version 1 file is read, a separate change) and 97 (an import the loader rejects, a separate change). An earlier version of this note listed 91 and 92 as differing too: with a fresh golangci-lint cache both match their goldens (a warm cache replayed a stale result for 91 and the run for 92 printed nothing); the other cases of the earlier list were not re-checked. A configuration error is exit 3 here too, and the cases 49 to 51 and 61 that panic in the peer end in a configuration error.

## Open questions

- The cause of the `${base-path}` and `files` replay seen once with a warm golangci-lint cache is not established (it did not reproduce with changed `files` lists alone).
- Whether two top-level directories of GOROOT that are prefixes of each other matter for the `$gostd` match length: the sorted-neighbour rule picks the longer, not tested with a fixture because real GOROOTs of Go 1.27.3 have none.
- Which of several rule names that differ only by case survives is random; the spec says to avoid it.
- A directory with a space in a package path gives a run that alternates between exit 1 and exit 7; not fixtured.
- Windows paths, CRLF and symlinked source trees were not run (Linux only).
- Why `/**/` before a wildcard name needs a directory while before a literal name it does not (case 109), and why `**/**/a.go` matches nothing, is unexplained: the spec records the observations.
- The reference file describes `files` globs as relative to the run directory; relative patterns never matched in 2.15.0. Whether that is an intended contract or a bug fixed later is unknown.
- The neighbour rule looks like an upstream defect (the documentation promises prefix matching); the spec records the peer, parity map first.

## Open decisions

- Whether the rewrite reproduces the neighbour rule of the sorted lists, the `$gostd` dot rule and the panic on empty entries exactly (identical findings and exit codes) or answers the defects more gracefully; the spec records the peer.
- Whether exit 3 (run or configuration error) replaces vxlint's exit 2 for depguard configuration errors read through a golangci config (same question as a separate change and a separate change).
- Whether vxc keeps the native `deny-import` rule next to a faithful `depguard` (see "vxc today": the two disagree on defaults, messages and matching).

## Case index

<!-- index:begin -->
| Case | Exit | Pins |
| --- | --- | --- |
| `01-default-no-settings` | 1 | No depguard settings: the implicit rule named Main allows only the standard library in every file; every other import, the module's own packages included, is reported. |
| `02-settings-empty-map` | 1 | depguard: {} behaves like no settings. |
| `03-rules-empty-map` | 1 | rules: {} (explicitly no rules) is not the same as unset: check what it reports. |
| `04-rules-null` | 1 | rules: with no value (null). |
| `05-rule-empty-body` | 1 | A rule with an empty body ({}) and a rule that is null. |
| `06-deny-only` | 1 | Only a deny list (list-mode original): only denied imports are reported, with the description after a colon; a deny entry without desc has no colon. |
| `07-deny-prefix-and-exact` | 1 | Deny entries are string prefixes (not path segments); a trailing $ makes the entry exact. |
| `08-allow-only` | 1 | Only an allow list (list-mode original): everything not allowed is reported, without description; the allow list also needs the standard library when it is not empty. |
| `09-allow-gostd` | 1 | Allow list with $gostd plus one prefix. |
| `10-original-allow-and-deny` | 1 | list-mode original with both lists: an import matching deny is always reported, even if allow also matches; an import in neither is reported when allow is not empty. |
| `11-mode-original-matrix` | 1 | golangci-lint 2.16.0: list-mode original on a matrix of allow and deny entries of different lengths: a longest deny match always refuses, and with an allow list an import with no longest allow match is refused; lengths are not compared. |
| `12-mode-strict-matrix` | 1 | golangci-lint 2.16.0: list-mode strict on the same matrix: refused when no allow entry matches, or when the longest deny match is at least as long as the longest allow match (ties refuse). |
| `13-mode-lax-matrix` | 1 | list-mode lax on a matrix of allow and deny entries of different lengths: shorter or longer allow than deny, equal entries, exact entries, imports in one list only and in neither. |
| `14-mode-original-gostd` | 1 | list-mode original with allow $gostd and deny entries on standard packages (math/rand prefix, crypto prefix, net/http exact): does the variable count as less specific than a path? |
| `15-mode-strict-gostd` | 1 | golangci-lint 2.16.0: list-mode strict with allow $gostd: an exact standard-package match is the path plus one, so a deny prefix shorter than that does not refuse and an equal or longer deny (net/http$) does. |
| `16-mode-lax-gostd` | 1 | golangci-lint 2.16.0: list-mode lax with allow $gostd: refused only when the longest deny match is at least as long as the longest allow match (an exact deny net/http$ ties and refuses). |
| `17-mode-values` | 1 | list-mode spellings: empty string, capitalised and unknown values. |
| `18-mode-unknown` | 3 | golangci-lint 2.16.0: an unknown list-mode value is a configuration error, 'main: bogus is not a known list mode', exit 3. |
| `19-mode-null` | 1 | list-mode: null (explicit) behaves like unset? |
| `20-empty-rule-next-to-real` | 1 | An empty rule next to a real one: does the implicit Main rule still apply? |
| `21-files-only-rule` | 3 | golangci-lint 2.16.0: a rule with only a files list fails with exit 3 'only-files: must have an Allow and/or Deny package list'. |
| `22-deny-empty-list` | 3 | golangci-lint 2.16.0: deny: [] and allow: [] together, in each mode: one 'name: must have an Allow and/or Deny package list' per rule, exit 3. |
| `23-files-default-all` | 1 | A rule without files applies to every Go file (default $all), tests included; one rule per file group is shown by the list name. |
| `24-files-variables` | 1 | The file variables $all and $test and their negations, one rule each: $test is a file whose name ends in _test.go, in any package. |
| `25-files-globs-relative` | 1 | Relative globs, one rule each, against the module tree (config and run directory are the module root). |
| `26-files-negation` | 1 | Negated globs and their combination: a negated glob alone, a positive plus a negated, the same in the other order, two negations, a variable plus a negation. |
| `27-files-tests-and-vars` | 1 | Test file naming: a file named test.go is not a test file, _test.go files of an external test package are, and a $test rule next to an $all rule gives two issues on one import. |
| `28-files-rule-order` | 1 | Several rules match one import: one issue per rule, ordered by rule name, not by definition order. |
| `29-position-forms` | 1 | Where an issue points: the first character of the import path literal (the string, not the alias), whatever the form of the spec (single, grouped, aliased, dot, blank, raw string, several on one line). Same path twice gives two issues. |
| `30-message-text` | 1 | The message with unusual descriptions and list names: quotes, percent verbs, newlines, unicode, spaces; the text is not escaped or shortened. |
| `31-import-path-oddities` | 1 | Import path spellings the loader accepts: case, dashes, dots, digits, a version suffix, a trailing path element named like a prefix; matching is bytewise on the unquoted path. |
| `32-reported-once-per-spec` | 1 | golangci-lint 2.16.0: one issue per import spec per rule even when several deny entries match; the longest matching entry decides the description (github.com/a/b/c gets 'third'). |
| `33-no-imports` | 0 | Files without imports, with import C only, with only blank std imports: nothing reported. |
| `34-literal-import-text` | 1 | The import path is the literal as written with the double quotes trimmed, not the unquoted value: a raw string keeps its backticks (so `fmt` is not the standard library and is reported by the default rule) and an escape such as \x6d is not decoded. |
| `35-sorted-prefix-allow` | 1 | golangci-lint 2.16.0: an allow entry matches by the longest prefix of any entry, not by the single neighbour in sorted order: with [a, a/b] the import a/c is allowed like a/a. |
| `36-sorted-prefix-allow-reversed` | 1 | golangci-lint 2.16.0: the same allow entries in the opposite order give the same result: the longest matching entry decides. |
| `37-sorted-prefix-allow-deeper` | 0 | golangci-lint 2.16.0: nested allow prefixes: every import under any listed prefix is allowed, so the run is clean (exit 0). |
| `38-sorted-prefix-allow-punctuation` | 0 | golangci-lint 2.16.0: prefixes match by bytes: a-b, a/c and a/a are allowed by the entry a; the run is clean (exit 0). |
| `39-sorted-prefix-deny` | 1 | golangci-lint 2.16.0: deny entries also use the longest match: with [a, a/b] the import a/c is denied by a, description 'deny a'. |
| `40-sorted-prefix-exact-entries` | 0 | golangci-lint 2.16.0: an exact entry f/g$ matches only f/g; f/g/h and f/h are still allowed by the prefix f, so the run is clean (exit 0). |
| `41-sorted-prefix-exact-and-prefix` | 0 | golangci-lint 2.16.0: an exact entry and a prefix for one path: longer imports under the prefix are allowed by the prefix; the run is clean (exit 0). |
| `42-sorted-prefix-exact-first` | 1 | Exact entry listed before a prefix entry of a longer path. |
| `43-duplicate-entries` | 1 | The same entry listed twice, and an allow entry equal to the import. |
| `44-variables-literal` | 1 | Unknown or mistyped variables are plain text entries that match nothing; $all and $test are file variables and mean nothing in a package list. |
| `45-gostd-deny-variable` | 1 | golangci-lint 2.16.0: $gostd in a deny list denies exactly the standard packages; in lax mode an allow entry as long as or longer than the matched package (os/exec) does not rescue it. |
| `46-gostd-membership` | 1 | golangci-lint 2.16.0: $gostd is the set of standard package paths read from GOROOT: fmt, net/http, math/rand/v2 and unsafe are standard; fmtx, fmt/x, net/foobar, math/rand/v3, strings/x and golang.org/x/... are not. |
| `47-gostd-length-lax` | 1 | golangci-lint 2.16.0: an exact $gostd match counts as the package path plus one; in lax and strict mode an allow entry wins only when strictly longer, and net/http is refused by net/ or net when the deny $gostd matches it. |
| `48-gostd-length-vs-deny` | 0 | golangci-lint 2.16.0: a deny entry against the $gostd allow: the allow match (path plus one) is longer than the deny prefixes stri, go/, image/color and hash, so nothing is refused (exit 0). |
| `49-cfg-deny-without-pkg` | 3 | golangci-lint 2.16.0: a deny entry without pkg is a configuration error, 'r: deny contains an empty package' followed by the must-have line, exit 3. |
| `50-cfg-deny-pkg-empty` | 3 | golangci-lint 2.16.0: a deny entry with pkg: "" is a configuration error, 'r: deny contains an empty package' followed by the must-have line, exit 3; no panic. |
| `51-cfg-allow-empty-entry` | 3 | golangci-lint 2.16.0: an empty string in allow is a configuration error, 'r: allow contains an empty package' followed by the must-have line, exit 3; no panic. |
| `52-cfg-deny-strings` | 3 | deny as a list of plain strings instead of objects. |
| `53-cfg-allow-objects` | 3 | allow as a list of objects instead of strings. |
| `54-cfg-files-string` | 1 | files as a single string instead of a list. |
| `55-cfg-list-mode-number` | 3 | golangci-lint 2.16.0: list-mode as a number is a configuration error, 'r: 3 is not a known list mode', exit 3. |
| `56-cfg-rules-list` | 3 | rules as a list instead of a map. |
| `57-cfg-rule-string` | 3 | A rule whose value is a string. |
| `58-cfg-unknown-keys` | 1 | Unknown keys under depguard, under a rule and under a deny entry are ignored. |
| `59-cfg-desc-null` | 1 | desc: null and desc missing. |
| `60-cfg-pkg-number` | 1 | pkg given as a YAML number. |
| `61-cfg-allow-null-item` | 3 | golangci-lint 2.16.0: a null item in allow is a configuration error, 'r: allow contains an empty package', exit 3; no panic. |
| `62-cfg-rule-name-case` | 1 | Rule names are lower-cased by the configuration loader (Alpha and alpha are the same rule); the implicit rule keeps its capital M. |
| `63-cfg-rule-name-case-reversed` | 1 | The same two names in the opposite order, to show which definition wins. |
| `64-cfg-mode-case` | 1 | list-mode matching is case-insensitive too (it is lower-cased with the rule). |
| `65-cfg-enabled-no-settings-key` | 1 | depguard enabled with no settings block at all and the default issue limits of golangci-lint (50 per linter, uniq-by-line true): see the shared processors. |
| `66-cfg-not-enabled` | 3 | No linter enabled: golangci-lint itself fails. |
| `67-cfg-v1-config` | 3 | A version 1 configuration (linters-settings.depguard) is rejected by golangci-lint 2.15.0. |
| `68-cfg-yaml-anchors` | 1 | A rule reused through a YAML alias and merge key. |
| `69-host-type-error` | 1 | A package with a type error is not analysed: depguard reports nothing for it (only the type error, from the shared loader), while a sibling package without errors is still reported. |
| `70-host-unresolved-import` | 1 | An import that cannot be resolved is not a type error for this purpose and is reported normally; a missing standard package is the same. |
| `71-host-syntax-error` | 1 | A syntax error anywhere stops all linters: only the syntax error is printed, no depguard issue, even for healthy packages. |
| `72-host-generated-disable` | 1 | exclusions.generated disable: a generated file is linted. |
| `73-host-generated-lax` | 1 | exclusions.generated lax: the generated file is skipped. |
| `74-host-generated-strict` | 1 | exclusions.generated strict: the generated file is skipped. |
| `75-host-generated-default` | 1 | No exclusions block at all: golangci-lint 2.15.0 defaults to lax, generated files are skipped. |
| `76-host-nolint` | 1 | //nolint handling for an import issue: trailing on the spec, own line above one spec, on the import declaration, for another linter, nolint:all, and a directive on the package clause. |
| `77-host-tests-false` | 1 | run.tests: false removes _test.go files (and external test packages) before the linter runs. |
| `78-host-tests-true` | 1 | run.tests: true (default): test files are linted, and the $test file variable sees them. |
| `79-host-build-tags` | 1 | Files excluded by build constraints (//go:build, _windows suffix) are not analysed; --build-tags brings one back. |
| `80-host-build-tags-flag` | 1 | The same tree run with --build-tags=extra. |
| `81-host-cgo` | 1 | A cgo file: import "C" is a spec like any other (not standard library, so the default rule reports it), the other imports of the file are checked too, and no generated cgo file shows up. |
| `82-host-line-directive` | 1 | //line directives: the issue position follows the directive like any other position of the file. |
| `83-host-ignored-dirs` | 1 | Directories golangci-lint never walks: testdata, vendor, names starting with . or _; and non-Go files. |
| `84-host-file-order` | 1 | Ordering of issues across files: by path compared bytewise as a string (B.go before a.go, a.b/ before a/ before a_b/ before a.go? see the golden). |
| `85-host-default-limits` | 1 | Default issue limits and uniq-by-line: two rules flag the same import on the same line, the shared processors keep one of them and 50 per linter. |
| `86-host-exclusion-rules` | 1 | exclusions.rules on text and on path remove depguard issues after the fact. |
| `87-host-subdir-run` | 1 | Run from a subdirectory with the config in the module root: only that directory is analysed; relative globs still match nothing and ** matches. |
| `88-placeholders-cfg-config-in-subdir` | 1 | ${base-path} and ${config-path} with the config in cfg/ (-c), the module at the root and relative-path-mode cfg. |
| `89-placeholders-gomod-config-in-subdir` | 1 | ${base-path} and ${config-path} with the config in cfg/ (-c), the module at the root and relative-path-mode gomod. |
| `90-placeholders-wd-config-in-subdir` | 1 | ${base-path} and ${config-path} with the config in cfg/ (-c), the module at the root and relative-path-mode wd. |
| `91-placeholders-gomod-nested-module` | 1 | The module lives in mod/, the config at the root, run from mod/: with gomod the base path is mod/, the config path stays the root. |
| `92-placeholders-cfg-nested-module` | 1 | The same tree with relative-path-mode cfg (the default): the base path is the config directory. |
| `93-placeholders-gitroot` | 1 | relative-path-mode gitroot in a git repository whose root is the case directory, the module in mod/. |
| `94-placeholders-gitroot-no-repo` | 3 | relative-path-mode gitroot outside a git repository is a configuration error. |
| `95-placeholders-invalid-mode` | 3 | An unknown relative-path-mode. |
| `96-placeholders-unknown` | 0 | An unknown placeholder and a placeholder in the middle of a pattern are not substituted. |
| `97-host-loader-error` | 1 | An import the loader itself rejects (an internal package of the standard library) is reported by the shared loader as a typecheck issue; the package gets no depguard issue, a sibling package does. |
| `98-host-fake-goroot` | 1 | golangci-lint 2.16.0: $gostd is read from GOROOT at run time as standard packages: with an empty extra directory zzzstd in GOROOT/src, zzzstd and zzzstd/x are not standard (no Go files), and fmt is. |
| `99-mode-one-list-only` | 1 | Each mode with only one of the two lists: strict with only deny allows nothing (no allow match), strict with only allow follows the allow list, lax with only deny reports denied imports, lax with only allow reports nothing. |
| `100-files-odd-entries` | 1 | Odd entries in files: an empty string, a lone !, a lone **, backslashes, and a space; plus a rule whose list is ["**/a.go", ""] . |
| `101-no-suggested-fix` | 1 | depguard offers no fix: --fix leaves the file untouched and the issue is still reported. |
| `102-many-imports-one-line-groups` | 1 | Several imports of one declaration on one line separated by semicolons, and a one-line grouped import. |
| `103-pkg-glob-characters-literal` | 1 | Entries have no glob syntax: *, ** and ? in a pkg or allow entry are plain characters, so github.com/* matches nothing but an import that literally starts with it. |
| `104-rule-only-list-mode` | 3 | golangci-lint 2.16.0: a rule that sets only list-mode has no list, so the run fails with exit 3 and 'r: must have an Allow and/or Deny package list'. |
| `105-rule-only-unknown-key` | 3 | golangci-lint 2.16.0: a rule whose only key is unknown is a non-empty map with no list and fails with exit 3 'r: must have an Allow and/or Deny package list' (unlike {} and null, which the loader drops). |
| `106-position-multibyte` | 1 | Columns are byte offsets: a multibyte alias earlier on the line moves the column of a later spec on that line by its UTF-8 length. |
| `107-gostd-sorted-dirs` | 1 | golangci-lint 2.16.0: $gostd is the set of standard package paths; empty fake GOROOT directories are not packages, so none of the imports under them is standard and all are refused. |
| `108-gostd-sorted-dirs-length` | 0 | golangci-lint 2.16.0: $gostd is the set of standard packages; empty fake GOROOT directories are not packages, so the deny $gostd matches nothing and the run is clean (exit 0). |
| `109-placeholders-doublestar` | 1 | golangci-lint 2.16.0: under ${base-path} a '/**/' needs at least one directory, so ${base-path}/**/a.go and ${base-path}/**/test.go no longer match files directly under the base; wildcard names still need a directory. |
| `110-gostd-allow-neighbour-between` | 1 | golangci-lint 2.16.0: $gostd is an exact package set and go.etcd.io is a prefix, so go/ast, go/token and go/build/constraint are allowed; go and gofmt, which are not packages, are refused. |
| `111-gostd-allow-neighbour-matrix` | 1 | golangci-lint 2.16.0: one rule per second allow entry next to $gostd: go and gofmt, which are not standard packages, are refused by every rule, and the second entry decides the other imports only by prefix. |
| `112-gostd-deny-neighbour-between` | 1 | golangci-lint 2.16.0: a deny $gostd matches exact standard packages, so go/ast, go/token and go/build/constraint are denied with description std, while go (not a package) and gofmt are not. |
| `113-gostd-deny-neighbour-matrix` | 1 | golangci-lint 2.16.0: deny list with $gostd plus a second entry: the longest match decides and its description is printed; an exact $gostd match is the package path plus one. |
| `114-duplicate-entries-last-description-wins` | 1 | golangci-lint 2.16.0: duplicate literal entries: the last description wins, and a $gostd match of the same length overrides a literal entry of the same text whatever the order. |
| `115-gostd-overrides-literal-dot-rule` | 1 | golangci-lint 2.16.0: there is no dot rule any more: the literal entry go allows go.etcd.io and go.mod/x in every rule; only the rule without $gostd refuses fmt. |
| `116-dot-rule-removed-in-2.16` | 1 | golangci-lint 2.16.0 has no dot rule: a prefix entry with no slash and no dot matches dotted imports too (foo matches foo.bar and foo/a.b, not a.b/foo). |
| `117-config-empty-entry-beside-valid` | 3 | An empty string in allow is a configuration error even when the same list holds a valid entry: the run stops with exit 3 and no issue. |
| `118-config-error-rules-sorted` | 3 | Configuration errors of several rules come out in the order of the lower-cased rule names, one 'name: message' block per rule, all in one run error (exit 3). |
| `119-config-error-order-within-rule` | 3 | Within one rule the error lines come in this order: unknown list mode, empty allow entry, then the must-have line when no entry is left (exit 3). |
| `120-config-empty-deny-with-allow` | 3 | A deny entry without pkg is a configuration error even when the rule has a valid allow list: exit 3, 'r: deny contains an empty package'. |
| `121-gostd-exact-package-set` | 1 | golangci-lint 2.16.0: $gostd is the set of standard package paths matched exactly: fmt, net/http, net/url and math/rand/v2 are allowed; fmtx, fmt/x, net/urlx, strings/x, builtin, go, math/rand/v3 and crypto/x are refused. |
| `122-gostd-exact-length-vs-prefix` | 1 | golangci-lint 2.16.0: an exact $gostd match is the package path plus one: in strict mode a prefix deny net/http is shorter and does not refuse net/http, while in lax mode an exact deny net/http$ ties and refuses it. |
| `123-gostd-beats-literal-tie` | 1 | golangci-lint 2.16.0: when a $gostd entry and a literal entry of the same text tie in length, the $gostd entry gives the description, whatever the order of the list. |
| `124-glob-base-path-needs-directory` | 1 | golangci-lint 2.16.0: a '/**/' right after ${base-path} needs at least one directory: ${base-path}/**/a.go skips a.go at the base, ${base-path}/**/sub/a.go skips sub/a.go, while the plain **/a.go matches every a.go. |
<!-- index:end -->

## golangci-lint 2.16.0 (depguard 2.3.0) changes

Observed by running the `golangci-lint` 2.16.0 binary (the owner's note says depguard moved 2.2.1 to 2.3.0) on the fixtures and on probes built for this section. The sections above still describe 2.15.0. Clean room: the depguard and golangci-lint source, tests and testdata were never opened; the inputs were the two binaries, `--help`, `help linters`, and the public configuration page at https://golangci-lint.run.

The goldens in `testdata/spec/` now hold the 2.16.0 output: 36 existing cases changed (their `NOTE` says what 2.16.0 does), 9 cases were added (116 to 124). The other 79 of the 115 original cases are byte-identical on both versions in expected.txt, expected.json, expected.stderr and exit.

### 1. Configuration errors carry the rule name

- `must have an Allow and/or Deny package list` and `<value> is not a known list mode` are now prefixed with the lower-cased rule name: `r: must have an Allow and/or Deny package list`, `main: bogus is not a known list mode`, `r: 3 is not a known list mode` (cases 18, 21, 22, 55, 104, 105). The exit code stays 3.
- The three stderr lines keep their shape (`create analyzer:`, the warning, `Running error:`); only the text after `depguard:` changes.
- Several errors come out as one message: rules in sorted name order, each `name: ` followed by its errors joined with newlines. Within one rule the order is list mode, `allow contains an empty package`, `deny contains an empty package`, then `must have an Allow and/or Deny package list` last. Only the first line of each rule carries the name. Example (case 118): `a: deny contains an empty package\nmust have an Allow and/or Deny package list\nm: bogus is not a known list mode\nz: allow contains an empty package\nmust have an Allow and/or Deny package list`.
- Cases: 104, 105, 118, 119, 22.

### 2. Empty entries are configuration errors, not a panic

- An empty string in `allow`, a null item in `allow`, a `deny` item with `pkg: ""` or with no `pkg` (a description alone) now fail the run with exit 3 and the message `<rule>: allow contains an empty package` or `<rule>: deny contains an empty package`. The 2.15.0 runtime panic (`index out of range [-1]`) is gone.
- A valid entry in the same list does not rescue it (cases 117, 120). A rule whose only entries are empty also gets the must-have line.
- Not an error: a whitespace-only entry `" "` (it is a prefix that matches nothing) and a bare `$` (an exact entry for the empty path, matching nothing).
- Cases: 49, 50, 51, 61, 117, 120.

### 3. Matching: longest match replaces the sorted-neighbour rule

For one import, every entry of a list is a candidate:

- an exact entry (trailing `$`) matches only the path equal to its text, with length `len(text) + 1`;
- a prefix entry matches any import that starts with its text as bytes, with length `len(text)`;
- the longest candidate wins; on a tie a `$gostd` entry beats a literal entry, and among equal literals the last one in the list gives the description.

The three list modes then use the same table as before (`original`, `strict` and `lax` unchanged; lengths of the longest allow and the longest deny match are compared in strict and lax). The sorted-neighbour rule and its consequences (entries 35 to 42, and the deny equivalents) are gone: `[a, a/b]` now allows `a/c` and denies it in deny mode (cases 35 to 41; 32 for the description: the longest deny entry gives it, so `github.com/a/b/c` reports `third`).

Verification: about 400 random configurations (allow and deny lists of up to three entries each, `original`, `strict` and `lax`, against 12 to 23 imports) match this model on 2.16.0 with no mismatch, `$gostd` included. The same generator gives mismatches on 2.15.0 for the sorted-neighbour cases.

### 4. The dot rule is gone

2.15.0 let a prefix entry with no `/` and no `.` match only imports without a dot (so `foo` did not match `foo.bar` or `foo/a.b`). 2.16.0 has no such rule: `allow: [foo]` allows `foo`, `foo.bar`, `foo/a.b` and `foox`; `allow: [go]` allows `go.etcd.io/etcd` and `go.mod/x`. Cases 115 and 116.

### 5. `$gostd` is the set of standard packages, matched exactly

- `$gostd` is the set of package import paths under `GOROOT/src` (read at run time; a `GOROOT` environment variable changes it). It is not a list of top-level directories any more.
- Matching is exact per package: `net/http`, `net/url`, `math/rand/v2`, `unsafe`, `embed`, `iter`, `unique`, `go/ast`, `go/types`, `os/exec`, `crypto/sha256` are standard; `fmtx`, `fmt/x`, `net/urlx`, `net/httpx`, `strings/x`, `stringsx`, `math/rand/v3`, `crypto/x`, `go`, `gofmt`, `builtin` are not. `go/...` directories that are not packages (no Go files) are not standard.
- A directory counts only if it is a package: an empty extra `GOROOT/src` directory (`zzzstd`), one holding only a `_test.go` file, or a `testdata` directory is not standard (cases 98, 107, 108). A directory with a real package file was observed standard (probe: `zzzpkg` and `zzzpkg/sub` allowed, `zzzonly` with `only_test.go` refused). The fixture format cannot create Go files inside a fake GOROOT, so that probe is not a fixture.
- The length of an exact `$gostd` match is the package path length plus one (case 122, and the tie rule of section 3). Its description is the description of the `$gostd` entry: `std`, `no std`, and so on (cases 112, 113, 123).
- A `$gostd` deny denies exactly the standard packages (cases 45, 112).
- Cases: 45, 46, 47, 48, 98, 107, 108, 110 to 115, 121, 122, 123.
- Not probed: vendored standard paths (`vendor/...`) and the `$gostd` behaviour when the `go` command is absent. An `internal` standard package fails the load with a typecheck error (`use of internal package ... not allowed`), which stops depguard entirely, as before (case 97).

### 6. `${base-path}/**/` needs one directory

A `/**/` right after the base placeholder needs at least one directory in 2.16.0. In 2.15.0 `${base-path}/**/a.go` also matched `a.go` at the base (a literal name after `**/`), and `${base-path}/**/sub/a.go` matched `sub/a.go`. In 2.16.0 neither matches; `${base-path}/**/a.go` matches `sub/a.go` only, `${base-path}/**/sub/a.go` matches `sub/sub/a.go` only, and a `**/a.go` without a placeholder still matches the base file. `${base-path}/**/*.go` already needed a directory before and still does. Cases 109 and 124.

### 7. Checked and unchanged

- Message text of a refusal (`import '<path>' is not allowed from list '<name>'`, plus `: <desc>`), positions, JSON fields, issue order, exit 1, `--fix` with no fix.
- List-mode values (`original`, `strict`, `lax`, case-insensitive), `files` variables and negation (cases 17, 19, 23 to 28, 100), `//nolint`, generated-file exclusions, build tags, `run.tests`, default limits, `exclusions.rules`, host behaviour (cases 69 to 87, 97), placeholders other than the `/**/` case (cases 88 to 96), list-mode names (cases 17 to 19, 62 to 64).
- Unknown keys are dropped (58), decoding errors of the configuration loader (52, 53, 56, 57, 60, 67) and YAML anchors (68): unchanged.
- Settings and variables: no new key or variable was found. `golangci-lint help linters` and `golangci-lint linters` give the same depguard line on both versions. The configuration page on golangci-lint.run lists the same settings (`rules`, `list-mode`, `files`, `allow`, `deny`) and describes `$gostd` as "matches all of go's standard library (Pulled from GOROOT)", which fits section 5. That page is the current site, not a 2.16.0 snapshot.

### 8. Hypotheses, verdicts

| Hypothesis | Verdict |
| --- | --- |
| Empty allow or deny entries are rejected | Confirmed (section 2) |
| Error text is prefixed with the rule name | Confirmed (section 1) |
| Longest-prefix matching with `$`-terminated exact entries | Confirmed (section 3) |
| `$gostd` is computed from GOROOT | Confirmed, and it is a package set, not a directory list (section 5) |
| New variables or settings | Refuted: none found |
| List-mode or file-glob changes | Partly: `/**/` after the base placeholder (section 6); list-mode names and values unchanged |
| Negation `!` in `files` | Refuted: no change (fixtures 26, 27, 100) |
| Dot rule | Not in the hypothesis list; found removed (section 4) |

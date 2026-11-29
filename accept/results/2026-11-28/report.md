# Acceptance run 2026-11-28

golangci-lint and vxc on the same pinned commits of the repositories in `accept/repos.jsonl`. Schema of the data: `accept/schema/summary.schema.json`; how to read it and rerun it: `accept/README.md`.

Command: `mise run accept`. Go: go1.27.3.

| Tool | Version | sha256 |
| --- | --- | --- |
| golangci-lint | golangci-lint has version 2.15.0 built with go1.27.0 from 25c5369a on 2026-10-16T11:03:09Z | `d9af4564c05beb2f5e130119aec45e5e89d28e5017d558d3ca382659f2427894` |
| vxc | vxc (devel) (commit 47d0f3cecb450ff9b5819252064fe2fd86adeb89) | `4fe9907157b9d3365215afa2eee0f9cdd98808b5b150182cb3ba9784cafeaf86` |
| vxlint | vxlint (devel) (commit 47d0f3cecb450ff9b5819252064fe2fd86adeb89) | `9376ed1936937856c0a9c0a50b828ceaea96c67c4df9c99f58b1d58323b0b5eb` |
| vxfmt | vxfmt 0.2.0-dev (go1.27.3 gofmt, gofumpt v0.12.0, goimports (golang.org/x/tools v0.53.0), gci v0.14.0 with the toolchain's standard packages, golines (github... | `50083e5f56fb883e9474250564cfaae477212b82f45ae797681ef0f2a89bc702` |

Verdicts: different 15, identical 5. Differences: known 252, missing-linter 1845, generated-file 716, exclusion-preset 99, depguard-default 228, extra-finding 62, missing-finding 1920, formatter 3, exit-code 12.

| Repository | Stars | Config | Go files | vxc path | Verdict | Matched | golangci-lint | vxlint | Differences | fmt files (gl / vx) | lint wall s (gl / vx) | lint CPU s (gl / vx) | peak RSS MiB (gl / vx) |
| --- | ---: | --- | ---: | --- | --- | ---: | ---: | ---: | --- | --- | --- | --- | --- |
| prometheus/prometheus | 67907 | v2 | 769 | vxc-readthrough | different | 0 | 0 | 1 | extra-finding 1, exit-code 1 | 1 / no fmt step (formatter findings 0 / 0) | 79.4 / 24.6 | 405.5 / 161.7 | 5075 / 2827 |
| prometheus/prometheus | 67907 | v2 | 769 | vxc-migrate | identical | 0 | 0 | 0 | none | 1 / 1 | 79.4 / 0.5 | 405.5 / 1.3 | 5075 / 280 |
| rclone/rclone | 61331 | v2 | 1226 | vxc-readthrough | identical | 0 | 0 | 0 | none | 1 / no fmt step (formatter findings 0 / 0) | 31.2 / 1.5 | 264.6 / 11.3 | 3004 / 435 |
| rclone/rclone | 61331 | v2 | 1226 | vxc-migrate | different | 0 | 0 | 3 | generated-file 3, exit-code 1 | 1 / 1 | 31.2 / 1.0 | 264.6 / 4.1 | 3004 / 243 |
| charmbracelet/bubbletea | 45904 | v2 | 126 | vxc-readthrough | identical | 0 | 0 | 0 | none | 2 / no fmt step (formatter findings 0 / 0) | 1.8 / 0.5 | 9.6 / 1.0 | 312 / 159 |
| charmbracelet/bubbletea | 45904 | v2 | 126 | vxc-migrate | identical | 0 | 0 | 0 | none | 2 / 2 | 1.8 / 0.0 | 9.6 / 0.1 | 312 / 151 |
| authelia/authelia | 29756 | v2 | 1083 | vxc-readthrough | different | 0 | 0 | 5 | extra-finding 5, exit-code 1 | 1 / no fmt step (formatter findings 0 / 0) | 28.3 / 1.0 | 221.3 / 7.1 | 3490 / 327 |
| authelia/authelia | 29756 | v2 | 1083 | vxc-migrate | different | 0 | 0 | 374 | generated-file 369, extra-finding 5, exit-code 1 | 1 / 1 | 28.3 / 0.3 | 221.3 / 1.4 | 3490 / 173 |
| go-playground/validator | 20250 | v2 | 86 | vxc-readthrough | identical | 0 | 0 | 0 | none | 1 / no fmt step (formatter findings 0 / 0) | 9.8 / 0.1 | 35.7 / 0.2 | 1214 / 151 |
| go-playground/validator | 20250 | v2 | 86 | vxc-migrate | different | 0 | 0 | 0 | formatter 1, exit-code 2 | 1 / 0 | 9.8 / 0.1 | 35.7 / 0.3 | 1214 / 151 |
| jesseduffield/lazydocker | 53473 | v1 | 87 | vxc-readthrough | different | 6 | 36 | 25 | known 30, exclusion-preset 19 | 0 / no fmt step (formatter findings 0 / 0) | 16.2 / 0.5 | 42.5 / 1.7 | 711 / 159 |
| jesseduffield/lazydocker | 53473 | v1 | 87 | vxc-migrate | different | 6 | 36 | 25 | known 30, exclusion-preset 19 | 0 / 0 | 16.2 / 0.2 | 42.5 / 0.4 | 711 / 151 |
| TheAlgorithms/Go | 18278 | v1 | 494 | vxc-readthrough | different | 0 | 32 | 2 | known 32, exclusion-preset 2 | 0 / no fmt step (formatter findings 0 / 0) | 10.6 / 0.1 | 17.2 / 0.2 | 332 / 151 |
| TheAlgorithms/Go | 18278 | v1 | 494 | vxc-migrate | different | 0 | 32 | 2 | known 32, exclusion-preset 2, exit-code 2 | 0 / 0 | 10.6 / 0.0 | 17.2 / 0.2 | 332 / 151 |
| robertkrimen/otto | 8464 | v1 | 135 | vxc-readthrough | different | 410 | 2265 | 592 | known 5, generated-file 172, extra-finding 10, missing-finding 1850, formatter 1 | 1 / no fmt step (formatter findings 1 / 0) | 51.8 / 0.1 | 124.9 / 0.4 | 762 / 151 |
| robertkrimen/otto | 8464 | v1 | 135 | vxc-migrate | different | 410 | 2265 | 592 | known 5, missing-linter 1845, generated-file 172, extra-finding 10, missing-finding 5, formatter 1, exit-code 2 | 1 / 0 | 51.8 / 0.1 | 124.9 / 0.3 | 762 / 151 |
| 99designs/aws-vault | 8994 | v1 | 55 | vxc-readthrough | different | 0 | 198 | 0 | known 51, depguard-default 114, missing-finding 33, exit-code 2 | 0 / no fmt step (formatter findings 0 / 0) | 14.8 / 0.2 | 44.0 / 0.3 | 729 / 151 |
| 99designs/aws-vault | 8994 | v1 | 55 | vxc-migrate | different | 33 | 198 | 97 | known 51, exclusion-preset 57, depguard-default 114, extra-finding 7 | 0 / 0 | 14.8 / 0.0 | 44.0 / 0.1 | 729 / 151 |
| segmentio/kafka-go | 8644 | v1 | 269 | vxc-readthrough | different | 28 | 52 | 40 | known 8, extra-finding 12, missing-finding 16 | 6 / no fmt step (formatter findings 4 / 4) | 21.4 / 0.3 | 39.7 / 1.1 | 549 / 162 |
| segmentio/kafka-go | 8644 | v1 | 269 | vxc-migrate | different | 28 | 52 | 40 | known 8, extra-finding 12, missing-finding 16 | 6 / 6 | 21.4 / 0.0 | 39.7 / 0.1 | 549 / 151 |

Timings are one run each on a shared machine with warm caches where an earlier run left them: read them as orders of magnitude, not as a benchmark.

## prometheus/prometheus, vxc-readthrough

Commit `ccdfcea89903f5966d3f6b73631f1b37f907dbeb`, verdict **different**, 0 findings matched exactly.

Largest differences (class/linter: count):

- exit-code/exit: 1
- extra-finding/revive: 1

Samples:

- extra-finding: `promql/estimate.go:378:2` revive (vxc-readthrough only): "time-naming: var histogramSampleWindowMin is of type time.Duration; don't use unit-specific suffix...
- exit-code: lint exit 0 (golangci-lint) vs 1 (vxlint)

## prometheus/prometheus, vxc-migrate

Commit `ccdfcea89903f5966d3f6b73631f1b37f907dbeb`, verdict **identical**, 0 findings matched exactly.

Configuration gaps reported by migrate:

- vxlint migrate: gci unsupported: formatter: delegated to golangci-lint, which reports unformatted files; vxfmt formats with it
- vxlint migrate: gofumpt unsupported: formatter: delegated to golangci-lint, which reports unformatted files; vxfmt formats with it
- vxlint migrate: goimports unsupported: formatter: vxc lint runs it natively through vxfmt; vxlint alone delegates it to golangci-lint

## rclone/rclone, vxc-readthrough

Commit `311d5270607240dac5774f0a7dd727ca5c02f943`, verdict **identical**, 0 findings matched exactly.

## rclone/rclone, vxc-migrate

Commit `311d5270607240dac5774f0a7dd727ca5c02f943`, verdict **different**, 0 findings matched exactly.

Largest differences (class/linter: count):

- generated-file/staticcheck: 3
- exit-code/exit: 1

Samples:

- generated-file: `backend/s3/setfrom.go:91:14` staticcheck (vxc-migrate only): "SA1019: (github.com/aws/aws-sdk-go-v2/service/s3.HeadObjectOutput).Expires is deprecated: This...
- generated-file: `backend/s3/setfrom.go:178:2` staticcheck (vxc-migrate only): "SA1019: (github.com/aws/aws-sdk-go-v2/service/s3.HeadObjectOutput).Expires is deprecated: This...
- generated-file: `backend/s3/setfrom.go:249:2` staticcheck (vxc-migrate only): "SA1019: (github.com/aws/aws-sdk-go-v2/service/s3.HeadObjectOutput).Expires is deprecated: This...
- exit-code: lint exit 0 (golangci-lint) vs 1 (vxlint)

Configuration gaps reported by migrate:

- vxlint migrate: goimports unsupported: formatter: vxc lint runs it natively through vxfmt; vxlint alone delegates it to golangci-lint

## charmbracelet/bubbletea, vxc-readthrough

Commit `f510168f189558d57c36ea990c4509c7ba9778f1`, verdict **identical**, 0 findings matched exactly.

## charmbracelet/bubbletea, vxc-migrate

Commit `f510168f189558d57c36ea990c4509c7ba9778f1`, verdict **identical**, 0 findings matched exactly.

Configuration gaps reported by migrate:

- vxlint migrate: gofumpt unsupported: formatter: delegated to golangci-lint, which reports unformatted files; vxfmt formats with it
- vxlint migrate: goimports unsupported: formatter: vxc lint runs it natively through vxfmt; vxlint alone delegates it to golangci-lint
- vxlint migrate: wrapcheck unsupported: keep running golangci-lint for it
- vxlint migrate: formatters.exclusions.generated unsupported: golangci-lint run does not apply it; vxfmt reads it for formatting
- vxlint migrate: exclusions.generated unsupported: a .vxlint.yml has no such key: vxlint's own rules skip the files with go/ast's generated marker and the typ...

## authelia/authelia, vxc-readthrough

Commit `c1c01b7cfc2a10d9720e3cd9b5fc244519702f5e`, verdict **different**, 0 findings matched exactly.

Largest differences (class/linter: count):

- extra-finding/nolintlint: 5
- exit-code/exit: 1

Samples:

- extra-finding: `internal/suites/docker.go:234:21` nolintlint (vxc-readthrough only): "directive `//nolint:forbidigo` is unused for linter \"forbidigo\""
- extra-finding: `internal/suites/utils.go:211:23` nolintlint (vxc-readthrough only): "directive `//nolint:forbidigo` is unused for linter \"forbidigo\""
- extra-finding: `internal/utils/exec.go:110:44` nolintlint (vxc-readthrough only): "directive `//nolint:forbidigo` is unused for linter \"forbidigo\""
- exit-code: lint exit 0 (golangci-lint) vs 1 (vxlint)

## authelia/authelia, vxc-migrate

Commit `c1c01b7cfc2a10d9720e3cd9b5fc244519702f5e`, verdict **different**, 0 findings matched exactly.

Largest differences (class/linter: count):

- generated-file/godot: 294
- generated-file/errcheck: 48
- generated-file/gocyclo: 18
- extra-finding/forbidigo: 5
- generated-file/prealloc: 5
- generated-file/gocritic: 2
- generated-file/gosec: 2
- exit-code/exit: 1

Samples:

- generated-file: `internal/authentication/ldap_client_dialer_mock_test.go:49:2` prealloc (vxc-migrate only): "Consider preallocating varargs with capacity 1 + len(opts)"
- generated-file: `internal/authentication/ldap_client_factory_mock_test.go:62:2` prealloc (vxc-migrate only): "Consider preallocating varargs with capacity len(opts)"
- generated-file: `internal/authentication/ldap_client_mock_test.go:236:112` gocritic (vxc-migrate only): "captLocal: `APOptions' should not be capitalized"
- extra-finding: `internal/suites/docker.go:234:3` forbidigo (vxc-migrate only): "use of `fmt.Println` forbidden because \"Do not commit print statements.\""
- extra-finding: `internal/suites/utils.go:211:3` forbidigo (vxc-migrate only): "use of `fmt.Println` forbidden because \"Do not commit print statements.\""
- extra-finding: `internal/utils/exec.go:110:3` forbidigo (vxc-migrate only): "use of `fmt.Println` forbidden because \"Do not commit print statements.\""
- exit-code: lint exit 0 (golangci-lint) vs 1 (vxlint)

Configuration gaps reported by migrate:

- vxlint migrate: gci unsupported: formatter: delegated to golangci-lint, which reports unformatted files; vxfmt formats with it
- vxlint migrate: gofmt unsupported: formatter: vxc lint runs it natively through vxfmt; vxlint alone delegates it to golangci-lint
- vxlint migrate: goimports unsupported: formatter: vxc lint runs it natively through vxfmt; vxlint alone delegates it to golangci-lint
- vxlint migrate: wsl_v5 unsupported: keep running golangci-lint for it
- vxlint migrate: formatters.exclusions.generated unsupported: golangci-lint run does not apply it; vxfmt reads it for formatting
- vxlint migrate: exclusions.generated unsupported: a .vxlint.yml has no such key: vxlint's own rules skip the files with go/ast's generated marker and the typ...

## go-playground/validator, vxc-readthrough

Commit `5e29d8d3e539a4175fa1b7bc2d8826f0d0d5802f`, verdict **identical**, 0 findings matched exactly.

## go-playground/validator, vxc-migrate

Commit `5e29d8d3e539a4175fa1b7bc2d8826f0d0d5802f`, verdict **different**, 0 findings matched exactly.

Largest differences (class/linter: count):

- exit-code/exit: 2
- formatter/fmt: 1

Samples:

- formatter: `translations/ko/ko_test.go`: golangci-lint fmt changes it, vxfmt does not
- exit-code: vxc-migrate failed: fmt exited 2 
- exit-code: fmt exit 0 (golangci-lint fmt) vs 2 (vxfmt)

Configuration gaps reported by migrate:

- vxlint migrate: (every other linter) unsupported: enable-all or default all turns on linters vxlint does not have
- vxc.yml: no max-same-issues or max-issues-per-linter written: golangci-lint caps at 3 per message and 50 per linter unless the config sets them, vxlint does ...

Error: vxc-migrate: vxfmt migrate: exited 1 

## jesseduffield/lazydocker, vxc-readthrough

Commit `596fd59df6b088bb1e38c5bb08cd4fbf28b3ebfb`, verdict **different**, 6 findings matched exactly.

Largest differences (class/linter: count):

- known/staticcheck: 30
- exclusion-preset/errcheck: 19

Samples:

- known: `pkg/commands/image.go:60:14` staticcheck (golangci only): "QF1004: could use strings.ReplaceAll instead"
- known: `pkg/commands/os.go:223:9` staticcheck (golangci only): "QF1004: could use strings.ReplaceAll instead"
- known: `pkg/commands/ssh/ssh.go:47:7` staticcheck (golangci only): "ST1006: receiver name should be a reflection of its identity; don't use generic names such as \"...
- exclusion-preset: `main.go:85:11` errcheck (vxc-readthrough only): "Error return value of `app.Close` is not checked"
- exclusion-preset: `pkg/cheatsheet/generate.go:42:12` errcheck (vxc-readthrough only): "Error return value of `os.Setenv` is not checked"
- exclusion-preset: `pkg/cheatsheet/validate.go:23:20` errcheck (vxc-readthrough only): "Error return value of `os.RemoveAll` is not checked"

## jesseduffield/lazydocker, vxc-migrate

Commit `596fd59df6b088bb1e38c5bb08cd4fbf28b3ebfb`, verdict **different**, 6 findings matched exactly.

Largest differences (class/linter: count):

- known/staticcheck: 30
- exclusion-preset/errcheck: 19

Samples:

- known: `pkg/commands/image.go:60:14` staticcheck (golangci only): "QF1004: could use strings.ReplaceAll instead"
- known: `pkg/commands/os.go:223:9` staticcheck (golangci only): "QF1004: could use strings.ReplaceAll instead"
- known: `pkg/commands/ssh/ssh.go:47:7` staticcheck (golangci only): "ST1006: receiver name should be a reflection of its identity; don't use generic names such as \"...
- exclusion-preset: `main.go:85:11` errcheck (vxc-migrate only): "Error return value of `app.Close` is not checked"
- exclusion-preset: `pkg/cheatsheet/generate.go:42:12` errcheck (vxc-migrate only): "Error return value of `os.Setenv` is not checked"
- exclusion-preset: `pkg/cheatsheet/validate.go:23:20` errcheck (vxc-migrate only): "Error return value of `os.RemoveAll` is not checked"

Configuration gaps reported by migrate:

- vxlint migrate: gofumpt unsupported: keep running golangci-lint for it
- vxlint migrate: goimports unsupported: keep running golangci-lint for it
- vxc.yml: no max-same-issues or max-issues-per-linter written: golangci-lint caps at 3 per message and 50 per linter unless the config sets them, vxlint does ...

## TheAlgorithms/Go, vxc-readthrough

Commit `5ba447ec5ff3d1213de65b92e726ee74c5d5cc19`, verdict **different**, 0 findings matched exactly.

Largest differences (class/linter: count):

- known/staticcheck: 32
- exclusion-preset/errcheck: 2

Samples:

- known: `conversion/binarytodecimal.go:34:19` staticcheck (golangci only): "ST1023: should omit type int from declaration; it will be inferred from the right-hand side"
- known: `conversion/decimaltobinary.go:41:13` staticcheck (golangci only): "ST1023: should omit type string from declaration; it will be inferred from the right-hand...
- known: `dynamic/wildcardmatching.go:25:4` staticcheck (golangci only): "QF1003: could use tagged switch on p[j-1]"
- exclusion-preset: `math/matrix/string_test.go:32:9` errcheck (vxc-readthrough only): "Error return value of `w.Close` is not checked"
- exclusion-preset: `math/matrix/string_test.go:67:9` errcheck (vxc-readthrough only): "Error return value of `w.Close` is not checked"

## TheAlgorithms/Go, vxc-migrate

Commit `5ba447ec5ff3d1213de65b92e726ee74c5d5cc19`, verdict **different**, 0 findings matched exactly.

Largest differences (class/linter: count):

- known/staticcheck: 32
- exclusion-preset/errcheck: 2
- exit-code/exit: 2

Samples:

- known: `conversion/binarytodecimal.go:34:19` staticcheck (golangci only): "ST1023: should omit type int from declaration; it will be inferred from the right-hand side"
- known: `conversion/decimaltobinary.go:41:13` staticcheck (golangci only): "ST1023: should omit type string from declaration; it will be inferred from the right-hand...
- known: `dynamic/wildcardmatching.go:25:4` staticcheck (golangci only): "QF1003: could use tagged switch on p[j-1]"
- exclusion-preset: `math/matrix/string_test.go:32:9` errcheck (vxc-migrate only): "Error return value of `w.Close` is not checked"
- exclusion-preset: `math/matrix/string_test.go:67:9` errcheck (vxc-migrate only): "Error return value of `w.Close` is not checked"
- exit-code: vxc-migrate failed: fmt exited 2 
- exit-code: fmt exit 0 (golangci-lint fmt) vs 2 (vxfmt)

Configuration gaps reported by migrate:

- vxc.yml: no max-same-issues or max-issues-per-linter written: golangci-lint caps at 3 per message and 50 per linter unless the config sets them, vxlint does ...

Error: vxc-migrate: vxfmt migrate: exited 1 

## robertkrimen/otto, vxc-readthrough

Commit `c96866b0bbd17b9b3d06a06984c546bf6715b4b7`, verdict **different**, 410 findings matched exactly.

Largest differences (class/linter: count):

- missing-finding/wsl_v5: 1651
- missing-finding/exhaustruct_v5: 194
- generated-file/goconst: 172
- extra-finding/goconst: 5
- known/staticcheck: 5
- missing-finding/goconst: 5
- extra-finding/nolintlint: 4
- extra-finding/modernize: 1

Samples:

- missing-finding: `ast/comments.go:111:15` exhaustruct_v5 (golangci only): "ast.Comments is missing fields Comments, Current, future, wasLineBreak, primary, afterBlock"
- missing-finding: `ast/comments.go:183:2` wsl_v5 (golangci only): "missing whitespace above this line (invalid statement above range)"
- missing-finding: `ast/comments.go:197:2` wsl_v5 (golangci only): "missing whitespace above this line (invalid statement above assign)"
- known: `cmpl_evaluate_statement.go:393:3` staticcheck (golangci only): "QF1006: could lift into loop condition"
- known: `parser/expression.go:980:4` staticcheck (golangci only): "QF1006: could lift into loop condition"
- known: `parser/statement.go:476:3` staticcheck (golangci only): "QF1006: could lift into loop condition"
- generated-file: `inline.go:34:3` goconst (vxc-readthrough only): "string `hasOwnProperty` has 4 occurrences, make it a constant"
- generated-file: `inline.go:71:3` goconst (vxc-readthrough only): "string `isPrototypeOf` has 4 occurrences, make it a constant"
- generated-file: `inline.go:108:3` goconst (vxc-readthrough only): "string `propertyIsEnumerable` has 4 occurrences, make it a constant"
- extra-finding: `issue_test.go:52:4` goconst (vxc-readthrough only): "string `string` has 4 occurrences, make it a constant"
- extra-finding: `issue_test.go:79:7` goconst (vxc-readthrough only): "string `jkl` has 8 occurrences, make it a constant"
- extra-finding: `object.go:79:29` goconst (vxc-readthrough only): "string `valueOf` has 22 occurrences, make it a constant"
- formatter: `parser/comments_test.go:62:1` gofumpt (golangci only): "File is not properly formatted"

## robertkrimen/otto, vxc-migrate

Commit `c96866b0bbd17b9b3d06a06984c546bf6715b4b7`, verdict **different**, 410 findings matched exactly.

Largest differences (class/linter: count):

- missing-linter/wsl_v5: 1651
- missing-linter/exhaustruct_v5: 194
- generated-file/goconst: 172
- extra-finding/goconst: 5
- known/staticcheck: 5
- missing-finding/goconst: 5
- extra-finding/forbidigo: 4
- exit-code/exit: 2

Samples:

- missing-linter: `ast/comments.go:111:15` exhaustruct_v5 (golangci only): "ast.Comments is missing fields Comments, Current, future, wasLineBreak, primary, afterBlock"
- missing-linter: `ast/comments.go:183:2` wsl_v5 (golangci only): "missing whitespace above this line (invalid statement above range)"
- missing-linter: `ast/comments.go:197:2` wsl_v5 (golangci only): "missing whitespace above this line (invalid statement above assign)"
- known: `cmpl_evaluate_statement.go:393:3` staticcheck (golangci only): "QF1006: could lift into loop condition"
- missing-finding: `issue_test.go:52:14` goconst (golangci only): "string `Xyzzy` has 7 occurrences, make it a constant"
- missing-finding: `issue_test.go:79:14` goconst (golangci only): "string `Nothing happens.` has 10 occurrences, make it a constant"
- missing-finding: `object.go:79:40` goconst (golangci only): "string `toString` has 17 occurrences, but such constant `methodToString` already exists"
- known: `parser/expression.go:980:4` staticcheck (golangci only): "QF1006: could lift into loop condition"
- known: `parser/statement.go:476:3` staticcheck (golangci only): "QF1006: could lift into loop condition"
- generated-file: `inline.go:34:3` goconst (vxc-migrate only): "string `hasOwnProperty` has 4 occurrences, make it a constant"
- generated-file: `inline.go:71:3` goconst (vxc-migrate only): "string `isPrototypeOf` has 4 occurrences, make it a constant"
- generated-file: `inline.go:108:3` goconst (vxc-migrate only): "string `propertyIsEnumerable` has 4 occurrences, make it a constant"
- extra-finding: `issue_test.go:52:4` goconst (vxc-migrate only): "string `string` has 4 occurrences, make it a constant"
- extra-finding: `issue_test.go:79:7` goconst (vxc-migrate only): "string `jkl` has 8 occurrences, make it a constant"
- extra-finding: `object.go:79:29` goconst (vxc-migrate only): "string `valueOf` has 22 occurrences, make it a constant"
- formatter: `parser/comments_test.go`: golangci-lint fmt changes it, vxfmt does not
- exit-code: vxc-migrate failed: fmt exited 2 
- exit-code: fmt exit 0 (golangci-lint fmt) vs 2 (vxfmt)

Configuration gaps reported by migrate:

- vxlint migrate: (every other linter) unsupported: enable-all or default all turns on linters vxlint does not have
- vxlint migrate: issues.exclude unsupported: message filters are not migrated
- golangci-lint run reports 1 unformatted files as findings; with vxc.yml the formatters move to fmt: and vxlint reports none (the fmt comparison covers them)

Error: vxc-migrate: vxfmt migrate: exited 1 

## 99designs/aws-vault, vxc-readthrough

Commit `74e2f7ac256f4da1efbc8a48a4c0c364e454acd4`, verdict **different**, 0 findings matched exactly.

Largest differences (class/linter: count):

- depguard-default/depguard: 114
- known/staticcheck: 51
- missing-finding/revive: 17
- missing-finding/noctx: 13
- missing-finding/prealloc: 3
- exit-code/exit: 2

Samples:

- depguard-default: `cli/add.go:8:2` depguard (golangci only): "import 'github.com/99designs/aws-vault/v7/prompt' is not allowed from list 'Main'"
- depguard-default: `cli/add.go:9:2` depguard (golangci only): "import 'github.com/99designs/aws-vault/v7/vault' is not allowed from list 'Main'"
- depguard-default: `cli/add.go:10:2` depguard (golangci only): "import 'github.com/99designs/keyring' is not allowed from list 'Main'"
- missing-finding: `cli/add.go:37:18` revive (golangci only): "unused-parameter: parameter 'c' seems to be unused, consider removing or renaming it as _"
- known: `cli/add.go:57:10` staticcheck (golangci only): "ST1005: error strings should not be capitalized"
- known: `cli/add.go:63:11` staticcheck (golangci only): "ST1005: error strings should not be capitalized"
- known: `cli/add.go:66:11` staticcheck (golangci only): "ST1005: error strings should not be capitalized"
- missing-finding: `cli/clear.go:24:18` revive (golangci only): "unused-parameter: parameter 'c' seems to be unused, consider removing or renaming it as _"
- missing-finding: `cli/exec.go:121:18` revive (golangci only): "unused-parameter: parameter 'c' seems to be unused, consider removing or renaming it as _"
- exit-code: vxc-readthrough failed: lint exited 3 
- exit-code: lint exit 1 (golangci-lint) vs 3 (vxlint); vxc-readthrough: Error: unknown linters: 'exportloopref', run 'golangci-lint help linters' to see the list of supp...

Error: vxc-readthrough: Error: unknown linters: 'exportloopref', run 'golangci-lint help linters' to see the list of supported linters

Error: vxc-readthrough: The command is terminated due to an error: unknown linters: 'exportloopref', run 'golangci-lint help linters' to see the list of supported l...

## 99designs/aws-vault, vxc-migrate

Commit `74e2f7ac256f4da1efbc8a48a4c0c364e454acd4`, verdict **different**, 33 findings matched exactly.

Largest differences (class/linter: count):

- depguard-default/depguard: 114
- exclusion-preset/errcheck: 57
- known/staticcheck: 51
- extra-finding/contextcheck: 7

Samples:

- depguard-default: `cli/add.go:8:2` depguard (golangci only): "import 'github.com/99designs/aws-vault/v7/prompt' is not allowed from list 'Main'"
- depguard-default: `cli/add.go:9:2` depguard (golangci only): "import 'github.com/99designs/aws-vault/v7/vault' is not allowed from list 'Main'"
- depguard-default: `cli/add.go:10:2` depguard (golangci only): "import 'github.com/99designs/keyring' is not allowed from list 'Main'"
- known: `cli/add.go:57:10` staticcheck (golangci only): "ST1005: error strings should not be capitalized"
- known: `cli/add.go:63:11` staticcheck (golangci only): "ST1005: error strings should not be capitalized"
- known: `cli/add.go:66:11` staticcheck (golangci only): "ST1005: error strings should not be capitalized"
- exclusion-preset: `cli/add_test.go:15:17` errcheck (vxc-migrate only): "Error return value of `os.Remove` is not checked"
- exclusion-preset: `cli/add_test.go:17:11` errcheck (vxc-migrate only): "Error return value of `os.Setenv` is not checked"
- exclusion-preset: `cli/add_test.go:18:11` errcheck (vxc-migrate only): "Error return value of `os.Setenv` is not checked"
- extra-finding: `cli/login.go:122:40` contextcheck (vxc-migrate only): "Function `getCredsProvider->GetProviderForProfile->getSourceCredWithSession->NewAssumeRoleProvider->N...
- extra-finding: `cli/login.go:210:29` contextcheck (vxc-migrate only): "Function `NewFromConfig->resolveUseDualStackEndpoint` should pass the context parameter"
- extra-finding: `cli/login.go:273:36` contextcheck (vxc-migrate only): "Function `Do->do->send->send->setRequestCancel` should pass the context parameter"

Configuration gaps reported by migrate:

- vxlint migrate: exportloopref unsupported: keep running golangci-lint for it
- vxlint migrate: gofmt unsupported: keep running golangci-lint for it
- vxlint migrate: goimports unsupported: keep running golangci-lint for it
- vxc.yml: no max-same-issues or max-issues-per-linter written: golangci-lint caps at 3 per message and 50 per linter unless the config sets them, vxlint does ...

## segmentio/kafka-go, vxc-readthrough

Commit `2e0b3968aa51b16beb4e221876499a6ff816cd91`, verdict **different**, 28 findings matched exactly.

Largest differences (class/linter: count):

- extra-finding/govet: 12
- missing-finding/govet: 12
- known/staticcheck: 8
- missing-finding/staticcheck: 4

Samples:

- known: `builder_test.go:233:6` staticcheck (golangci only): "QF1008: could remove embedded field \"writeBuffer\" from selector"
- missing-finding: `compress/compress_test.go:304:25` govet (golangci only): "inline: cannot inline call to ioutil.NopCloser (declared using go1.27.0) into a file using go1.23.0"
- missing-finding: `compress/compress_test.go:353:32` govet (golangci only): "inline: cannot inline call to ioutil.ReadAll (declared using go1.27.0) into a file using go1.23.0"
- known: `describegroups.go:220:14` staticcheck (golangci only): "ST1005: error strings should not be capitalized"
- known: `describegroups.go:278:14` staticcheck (golangci only): "ST1005: error strings should not be capitalized"
- missing-finding: `dialer.go:351:4` staticcheck (golangci only): "SA1019: (net.Dialer).DualStack has been deprecated since Go 1.12: Fast Fallback is enabled by default. To dis...
- extra-finding: `compress/compress_test.go:304:9` govet (vxc-readthrough only): "inline: Call of ioutil.NopCloser should be inlined"
- extra-finding: `compress/compress_test.go:353:18` govet (vxc-readthrough only): "inline: Call of ioutil.ReadAll should be inlined"
- extra-finding: `example_groupbalancer_test.go:60:13` govet (vxc-readthrough only): "inline: Call of ioutil.ReadFile should be inlined"

## segmentio/kafka-go, vxc-migrate

Commit `2e0b3968aa51b16beb4e221876499a6ff816cd91`, verdict **different**, 28 findings matched exactly.

Largest differences (class/linter: count):

- extra-finding/govet: 12
- missing-finding/govet: 12
- known/staticcheck: 8
- missing-finding/staticcheck: 4

Samples:

- known: `builder_test.go:233:6` staticcheck (golangci only): "QF1008: could remove embedded field \"writeBuffer\" from selector"
- missing-finding: `compress/compress_test.go:304:25` govet (golangci only): "inline: cannot inline call to ioutil.NopCloser (declared using go1.27.0) into a file using go1.23.0"
- missing-finding: `compress/compress_test.go:353:32` govet (golangci only): "inline: cannot inline call to ioutil.ReadAll (declared using go1.27.0) into a file using go1.23.0"
- known: `describegroups.go:220:14` staticcheck (golangci only): "ST1005: error strings should not be capitalized"
- known: `describegroups.go:278:14` staticcheck (golangci only): "ST1005: error strings should not be capitalized"
- missing-finding: `dialer.go:351:4` staticcheck (golangci only): "SA1019: (net.Dialer).DualStack has been deprecated since Go 1.12: Fast Fallback is enabled by default. To dis...
- extra-finding: `compress/compress_test.go:304:9` govet (vxc-migrate only): "inline: Call of ioutil.NopCloser should be inlined"
- extra-finding: `compress/compress_test.go:353:18` govet (vxc-migrate only): "inline: Call of ioutil.ReadAll should be inlined"
- extra-finding: `example_groupbalancer_test.go:60:13` govet (vxc-migrate only): "inline: Call of ioutil.ReadFile should be inlined"

Configuration gaps reported by migrate:

- vxlint migrate: gofmt unsupported: keep running golangci-lint for it
- vxlint migrate: goimports unsupported: keep running golangci-lint for it
- vxc.yml: no max-same-issues or max-issues-per-linter written: golangci-lint caps at 3 per message and 50 per linter unless the config sets them, vxlint does ...
- golangci-lint run reports 4 unformatted files as findings; with vxc.yml the formatters move to fmt: and vxlint reports none (the fmt comparison covers them)

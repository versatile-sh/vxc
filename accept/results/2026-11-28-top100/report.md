# Acceptance run 2026-11-28-top100

golangci-lint and vxc on the same pinned commits of the repositories in `accept/repos.jsonl`. Schema of the data: `accept/schema/summary.schema.json`; how to read it and rerun it: `accept/README.md`.

Command: `mise run accept`. Go: go1.27.3.

| Tool | Version | sha256 |
| --- | --- | --- |
| golangci-lint | golangci-lint has version 2.15.0 built with go1.27.0 from 25c5369a on 2026-10-16T11:03:09Z | `d9af4564c05beb2f5e130119aec45e5e89d28e5017d558d3ca382659f2427894` |
| vxc | vxc (devel) (commit d81b5be872d39d6b6ce5429157141906602a5879) | `07c1d429eaa0a0a8995b0bc94b413fb6fc6d4797a5682e572ef6842eb8b19e4d` |
| vxlint | vxlint (devel) (commit d81b5be872d39d6b6ce5429157141906602a5879) | `e750c942392e4f34c64374830b886b0d9db3325b8a61cc6e4c10783d221e0262` |
| vxfmt | vxfmt 0.2.0-dev (go1.27.3 gofmt, gofumpt v0.12.0, goimports (golang.org/x/tools v0.53.0), gci v0.14.0 with the toolchain's standard packages, golines (github... | `56a5373188199b03f41199de34a05ea1aaa6248efb928c2468f651461b3dee19` |

Repositories: 100 run, 5 excluded. Verdicts: different 154, identical 46. Differences: known 252, missing-linter 1857, generated-file 5685, exclusion-preset 133, depguard-default 228, message 24, extra-finding 1426141, missing-finding 64344, formatter 387, exit-code 68.

| vxc path | identical | different | failed |
| --- | ---: | ---: | ---: |
| vxc-readthrough | 32 | 64 | 4 |
| vxc-migrate | 14 | 69 | 17 |

Failed: a side of the comparison failed (a step did not run, exited with an error, or left no output), so it is never identical; it is counted apart from different.

## Causes across repositories

Every difference that is not known, grouped by the first line of `accept/causes.jsonl` that matches it, or by class, linter and check when none does (`auto/...`), ranked by the repositories it hits. 166 causes; the first 40:

| # | Cause | Issue | Repos | readthrough / migrate | Differences | Example |
| ---: | --- | --- | ---: | --- | ---: | --- |
| 1 | `no-config-house-rules`: no golangci-lint config: vxlint runs its built-in house rules (doc-comment, forbid-call, clock-seam, env-root, layout, no-init, deny-import one-logger) inste... | [#1079](https://github.com/versatile-sh/vxc/issues/1079) | 38 | 38 / 38 | 1381664 | avelino/awesome-go (vxc-readthrough): `main.go:13:2` depguard (vxc-readthrough only): "import 'log' is not allowed from list 'one-logger': use log/slog" |
| 2 | `migrate-generated`: vxc migrate does not carry exclusions.generated: findings in generated files that golangci-lint drops (lax rule) | [#1034](https://github.com/versatile-sh/vxc/issues/1034) | 28 | 0 / 28 | 5163 | rclone/rclone (vxc-migrate): `backend/s3/setfrom.go:91:14` staticcheck (vxc-migrate only): "SA1019: (github.com/aws/aws-sdk-go-v2/service/s3.HeadObjectOutput... |
| 3 | `no-config-default-set`: no golangci-lint config: vxlint's defaults do not run golangci-lint's default set (errcheck, govet, ineffassign, staticcheck, unused), so its findings are mi... | [#1079](https://github.com/versatile-sh/vxc/issues/1079) | 27 | 27 / 27 | 51884 | avelino/awesome-go (vxc-readthrough): `main.go:658:23` errcheck (golangci only): "Error return value of `resp.Body.Close` is not checked" |
| 4 | `typecheck-unloadable`: a package does not load at the pinned commit (embed pattern of a build output, cgo header, generated package missing): golangci-lint reports a typecheck find... | [#1083](https://github.com/versatile-sh/vxc/issues/1083) | 22 | 21 / 22 | 7459 | fatedier/frp (vxc-readthrough): `web/frps/embed.go:11:12` typecheck (golangci only): "pattern dist: no matching files found" |
| 5 | `fmt-no-section`: config enables no formatter: vxc migrate writes no fmt: section (vxfmt migrate: nothing to migrate) and vxfmt -config vxc.yml exits 2, while golangci-lint fm... | [#1061](https://github.com/versatile-sh/vxc/issues/1061) | 16 | 0 / 16 | 33 | go-playground/validator (vxc-migrate): vxc-migrate failed: fmt exited 2 ; vxfmt migrate: exited 1  |
| 6 | `exit-follows-findings`: lint exit 0 against 1: follows from the finding differences of the other causes, not a cause of its own | [#434](https://github.com/versatile-sh/vxc/issues/434) | 13 | 8 / 13 | 21 | prometheus/prometheus (vxc-readthrough): lint exit 0 (golangci-lint) vs 1 (vxlint) |
| 7 | `readthrough-generated`: vxlint reading the .golangci.yml reports findings in generated files that golangci-lint's lax rule drops | [#1034](https://github.com/versatile-sh/vxc/issues/1034) | 10 | 10 / 0 | 518 | robertkrimen/otto (vxc-readthrough): `inline.go:34:3` goconst (vxc-readthrough only): "string `hasOwnProperty` has 4 occurrences, make it a constant" |
| 8 | `fmt-no-section-files`: the files golangci-lint fmt (gofmt) changes where vxfmt did not run, for the same missing fmt: section | [#1061](https://github.com/versatile-sh/vxc/issues/1061) | 9 | 0 / 9 | 218 | go-playground/validator (vxc-migrate): `translations/ko/ko_test.go`: golangci-lint fmt changes it, vxfmt does not |
| 9 | `no-config-formatter`: no golangci-lint config: vxfmt's default formatters are not golangci-lint fmt's default (gofmt) | [#1079](https://github.com/versatile-sh/vxc/issues/1079) | 8 | 0 / 8 | 99 | infiniflow/ragflow (vxc-migrate): `internal/cli/admin_parser.go`: vxfmt changes it, golangci-lint fmt does not |
| 10 | `forbidigo-nolint`: forbidigo: vxlint reports calls on lines with //nolint:forbidigo (the directive does not cover vxlint's forbid-call) and calls the config's exclusion rules drop | [#1082](https://github.com/versatile-sh/vxc/issues/1082) | 7 | 3 / 7 | 116 | authelia/authelia (vxc-migrate): `internal/suites/docker.go:234:3` forbidigo (vxc-migrate only): "use of `fmt.Println` forbidden because \"Do not commit prin... |
| 11 | `contextcheck-extra`: contextcheck reports calls golangci-lint does not, most of them chains that end in a dependency or the standard library (Function a->b->setRequestCancel shou... | [#1081](https://github.com/versatile-sh/vxc/issues/1081) | 6 | 4 / 6 | 558 | 99designs/aws-vault (vxc-migrate): `cli/login.go:122:40` contextcheck (vxc-migrate only): "Function `getCredsProvider->GetProviderForProfile->getSourceCredWi... |
| 12 | `file-go-version`: typed analyzers ignore the file's Go version: govet inline and staticcheck SA1019 differ on modules with an older go directive | [#1048](https://github.com/versatile-sh/vxc/issues/1048) | 6 | 4 / 6 | 163 | segmentio/kafka-go (vxc-readthrough): `compress/compress_test.go:304:25` govet (golangci only): "inline: cannot inline call to ioutil.NopCloser (declared usi... |
| 13 | `unused-same-line`: unused: one object per file, line and name like golangci-lint's wrapper | [#1049](https://github.com/versatile-sh/vxc/issues/1049) | 4 | 4 / 4 | 264 | Wei-Shaw/sub2api (vxc-readthrough): `internal/handler/admin/account_codex_import.go:501:9` unused (vxc-readthrough only): "var raw is unused" |
| 14 | `migrate-exclusion-presets`: vxc migrate does not carry the exclusion presets (or the v1 default exclusions), so vxlint reports what golangci-lint drops | [#1034](https://github.com/versatile-sh/vxc/issues/1034) | 4 | 0 / 4 | 95 | jesseduffield/lazydocker (vxc-migrate): `main.go:85:11` errcheck (vxc-migrate only): "Error return value of `app.Close` is not checked" |
| 15 | `forbidigo-pkg-nolintlint`: nolintlint flags //nolint:forbidigo directives as unused where vxlint's forbidigo misses the call (pkg and analyze-types) | [#1047](https://github.com/versatile-sh/vxc/issues/1047) | 4 | 4 / 1 | 14 | authelia/authelia (vxc-readthrough): `internal/suites/docker.go:234:21` nolintlint (vxc-readthrough only): "directive `//nolint:forbidigo` is unused for lint... |
| 16 | `auto/extra-finding/goconst`: extra-finding/goconst (no cause line matched) |  | 3 | 2 / 3 | 1929 | robertkrimen/otto (vxc-readthrough): `issue_test.go:52:4` goconst (vxc-readthrough only): "string `string` has 4 occurrences, make it a constant" |
| 17 | `auto/formatter`: formatter: the formatters change other files or produce other content (no cause line matched) |  | 3 | 3 / 0 | 70 | robertkrimen/otto (vxc-readthrough): `parser/comments_test.go:62:1` gofumpt (golangci only): "File is not properly formatted" |
| 18 | `auto/missing-finding/staticcheck/SA1019`: missing-finding/staticcheck/SA1019 (no cause line matched) |  | 3 | 3 / 2 | 68 | segmentio/kafka-go (vxc-readthrough): `dialer.go:351:4` staticcheck (golangci only): "SA1019: (net.Dialer).DualStack has been deprecated since Go 1.12: Fast ... |
| 19 | `readthrough-presets`: vxlint reading the .golangci.yml does not apply an exclusion preset golangci-lint applies | [#1034](https://github.com/versatile-sh/vxc/issues/1034) | 3 | 3 / 0 | 38 | jesseduffield/lazydocker (vxc-readthrough): `main.go:85:11` errcheck (vxc-readthrough only): "Error return value of `app.Close` is not checked" |
| 20 | `auto/missing-finding/errcheck`: missing-finding/errcheck (no cause line matched) |  | 2 | 2 / 1 | 2727 | Tencent/WeKnora (vxc-readthrough): `cmd/desktop/main.go:303:18` errcheck (golangci only): "Error return value of `server.Close` is not checked" |
| 21 | `auto/missing-finding/revive/unused-parameter`: missing-finding/revive/unused-parameter (no cause line matched) |  | 2 | 2 / 1 | 996 | 99designs/aws-vault (vxc-readthrough): `cli/add.go:37:18` revive (golangci only): "unused-parameter: parameter 'c' seems to be unused, consider removing or r... |
| 22 | `auto/missing-finding/staticcheck/QF1012`: missing-finding/staticcheck/QF1012 (no cause line matched) |  | 2 | 2 / 2 | 174 | Tencent/WeKnora (vxc-readthrough): `internal/agent/tools/data_analysis.go:511:2` staticcheck (golangci only): "QF1012: Use fmt.Fprintf(...) instead of WriteS... |
| 23 | `auto/missing-finding/staticcheck/SA1012`: missing-finding/staticcheck/SA1012 (no cause line matched) |  | 2 | 2 / 2 | 68 | Tencent/WeKnora (vxc-readthrough): `internal/application/repository/retriever/opensearch/repository_test.go:931:23` staticcheck (golangci only): "SA1012: do ... |
| 24 | `auto/extra-finding/staticcheck/SA4006`: extra-finding/staticcheck/SA4006 (no cause line matched) |  | 2 | 1 / 2 | 55 | harness/harness (vxc-migrate): `registry/app/pkg/docker/manifest_service.go:1015:2` staticcheck (vxc-migrate only): "SA4006: this value of mi is never used" |
| 25 | `auto/missing-finding/staticcheck/QF1008`: missing-finding/staticcheck/QF1008 (no cause line matched) |  | 2 | 2 / 2 | 48 | Tencent/WeKnora (vxc-readthrough): `internal/application/repository/chunk.go:262:21` staticcheck (golangci only): "QF1008: could remove embedded field \"Dial... |
| 26 | `auto/missing-finding/revive/indent-error-flow`: missing-finding/revive/indent-error-flow (no cause line matched) |  | 2 | 2 / 1 | 29 | 99designs/aws-vault (vxc-readthrough): `cli/export.go:110:9` revive (golangci only): "indent-error-flow: if block ends with a return statement, so drop this ... |
| 27 | `auto/missing-finding/goconst`: missing-finding/goconst (no cause line matched) |  | 2 | 2 / 1 | 24 | robertkrimen/otto (vxc-readthrough): `issue_test.go:52:14` goconst (golangci only): "string `Xyzzy` has 7 occurrences, make it a constant" |
| 28 | `auto/extra-finding/errcheck`: extra-finding/errcheck (no cause line matched) |  | 2 | 1 / 2 | 21 | harness/harness (vxc-migrate): `git/command/command.go:191:3` errcheck (vxc-migrate only): "Error return value is not checked" |
| 29 | `auto/extra-finding/canonicalheader`: extra-finding/canonicalheader (no cause line matched) |  | 2 | 2 / 2 | 18 | chubin/wttr.in (vxc-readthrough): `internal/util/http.go:12:28` canonicalheader (vxc-readthrough only): "use \"X-Real-IP\" instead of \"X-Real-Ip\"" |
| 30 | `auto/missing-finding/staticcheck/QF1003`: missing-finding/staticcheck/QF1003 (no cause line matched) |  | 2 | 2 / 2 | 16 | Tencent/WeKnora (vxc-readthrough): `internal/agent/tools/data_schema.go:114:3` staticcheck (golangci only): "QF1003: could use tagged switch on chunk.ChunkType" |
| 31 | `auto/extra-finding/nolintlint`: extra-finding/nolintlint (no cause line matched) |  | 2 | 2 / 2 | 4 | chubin/wttr.in (vxc-readthrough): `internal/location/convert.go:14:1` nolintlint (vxc-readthrough only): "directive `//nolint:funlen,cyclop` is unused for li... |
| 32 | `auto/extra-finding/prealloc`: extra-finding/prealloc (no cause line matched) |  | 2 | 2 / 2 | 4 | chubin/wttr.in (vxc-readthrough): `internal/location/search.go:16:2` prealloc (vxc-readthrough only): "Consider preallocating providers with capacity len(con... |
| 33 | `auto/extra-finding/staticcheck`: extra-finding/staticcheck (no cause line matched) |  | 2 | 2 / 2 | 4 | fatedier/frp (vxc-readthrough): `client/service.go:277:14` staticcheck (vxc-readthrough only): "SA4023(related information): the lhs of the comparison is the... |
| 34 | `delegation-v1-names`: vxlint reading a v1 .golangci.yml hands linters golangci-lint 2.15.0 no longer has (exportloopref, typecheck) to the delegated run, which exits 3 | [#1046](https://github.com/versatile-sh/vxc/issues/1046) | 2 | 2 / 0 | 4 | 99designs/aws-vault (vxc-readthrough): vxc-readthrough failed: lint exited 3 ; Error: unknown linters: 'exportloopref', run 'golangci-lint help linters' to s... |
| 35 | `migrate-house-doc-comment`: vxc migrate maps revive's exported rule to doc-comment with its house checks on (inline and trailing comments, line limit) | [#1034](https://github.com/versatile-sh/vxc/issues/1034) | 1 | 0 / 1 | 31645 | tailscale/tailscale (vxc-migrate): `appc/appconnector.go:4:1` doc-comment (vxc-migrate only): "doc comment has 6 lines, the limit is 2" |
| 36 | `auto/missing-finding/lll`: missing-finding/lll (no cause line matched) |  | 1 | 1 / 1 | 4434 | Tencent/WeKnora (vxc-readthrough): `cmd/desktop/app.go:59:1` lll (golangci only): "The line is 165 characters long, which exceeds the maximum of 120 characte... |
| 37 | `migrate-not-ported`: vxc migrate drops linters it cannot port (no delegation from vxc.yml), so their findings are missing | [#1034](https://github.com/versatile-sh/vxc/issues/1034) | 1 | 0 / 1 | 1845 | robertkrimen/otto (vxc-migrate): `ast/comments.go:111:15` exhaustruct_v5 (golangci only): "ast.Comments is missing fields Comments, Current, future, wasLineB... |
| 38 | `auto/missing-finding/wsl_v5`: missing-finding/wsl_v5 (no cause line matched) |  | 1 | 1 / 0 | 1651 | robertkrimen/otto (vxc-readthrough): `ast/comments.go:183:2` wsl_v5 (golangci only): "missing whitespace above this line (invalid statement above range)" |
| 39 | `auto/missing-finding/revive/exported`: missing-finding/revive/exported (no cause line matched) |  | 1 | 1 / 1 | 1282 | Tencent/WeKnora (vxc-readthrough): `docreader/client/client.go:26:5` revive (golangci only): "exported: exported var Logger should have comment or be unexpor... |
| 40 | `auto/extra-finding/nlreturn`: extra-finding/nlreturn (no cause line matched) |  | 1 | 1 / 1 | 416 | chubin/wttr.in (vxc-readthrough): `internal/assets/embed.go:26:2` nlreturn (vxc-readthrough only): "return with no blank line before" |

## Excluded

| Repository | Stars | Commit | Reason |
| --- | ---: | --- | --- |
| golang/go | 139830 | `3fabb12ed431` | the Go project itself: no go.mod at the root, and src/go.mod is module std, the standard library, which the toolchain builds with its own bootstrap rather th... |
| microsoft/TypeScript | 111926 | `6327ae16673f` | no go.mod at the root (a go.work holds the modules), and its .golangci.yml loads the project plugin customlint, which only a custom golangci-lint build has, ... |
| astaxie/build-web-application-with-golang | 43840 | `c294b087b96d` | a book: no go.mod anywhere, its Go files are GOPATH-era samples, several main packages to a directory |
| unknwon/the-way-to-go_ZH_CN | 34983 | `7a54d34d3657` | a book: no go.mod anywhere, its Go files are GOPATH-era samples, several main packages to a directory |
| dokku/dokku | 32240 | `19bfb63334fe` | no go.mod at the root: a go.work holds 17 plugin modules, and neither tool lints ./... there (golangci-lint 2.15.0: "pattern ./...: directory prefix . does n... |

## Repositories

| Repository | Stars | Config | Go files | vxc path | Verdict | Matched | golangci-lint | vxlint | Differences | fmt files (gl / vx) | lint wall s (gl / vx) | lint CPU s (gl / vx) | peak RSS MiB (gl / vx) |
| --- | ---: | --- | ---: | --- | --- | ---: | ---: | ---: | --- | --- | --- | --- | --- |
| prometheus/prometheus | 67907 | v2 | 769 | vxc-readthrough | different | 0 | 0 | 1 | extra-finding 1, exit-code 1 | 1 / no fmt step (formatter findings 0 / 0) | 79.4 / 18.2 | 405.5 / 155.5 | 5075 / 3059 |
| prometheus/prometheus | 67907 | v2 | 769 | vxc-migrate | different | 0 | 0 | 1 | extra-finding 1, exit-code 1 | 1 / 1 | 79.4 / 10.8 | 405.5 / 138.9 | 5075 / 3138 |
| rclone/rclone | 61331 | v2 | 1226 | vxc-readthrough | identical | 0 | 0 | 0 | none | 1 / no fmt step (formatter findings 0 / 0) | 31.2 / 12.5 | 264.6 / 106.1 | 3004 / 2512 |
| rclone/rclone | 61331 | v2 | 1226 | vxc-migrate | different | 0 | 0 | 3 | generated-file 3, exit-code 1 | 1 / 1 | 31.2 / 12.7 | 264.6 / 97.9 | 3004 / 2317 |
| charmbracelet/bubbletea | 45904 | v2 | 126 | vxc-readthrough | identical | 0 | 0 | 0 | none | 2 / no fmt step (formatter findings 0 / 0) | 1.8 / 1.3 | 9.6 / 5.0 | 312 / 389 |
| charmbracelet/bubbletea | 45904 | v2 | 126 | vxc-migrate | identical | 0 | 0 | 0 | none | 2 / 2 | 1.8 / 1.4 | 9.6 / 5.1 | 312 / 375 |
| authelia/authelia | 29756 | v2 | 1083 | vxc-readthrough | different | 0 | 0 | 5 | extra-finding 5, exit-code 1 | 1 / no fmt step (formatter findings 0 / 0) | 28.3 / 18.4 | 221.3 / 92.4 | 3490 / 2689 |
| authelia/authelia | 29756 | v2 | 1083 | vxc-migrate | different | 0 | 0 | 374 | generated-file 369, extra-finding 5, exit-code 1 | 1 / 1 | 28.3 / 11.0 | 221.3 / 59.2 | 3490 / 2650 |
| go-playground/validator | 20250 | v2 | 86 | vxc-readthrough | identical | 0 | 0 | 0 | none | 1 / no fmt step (formatter findings 0 / 0) | 9.8 / 0.9 | 35.7 / 5.4 | 1214 / 510 |
| go-playground/validator | 20250 | v2 | 86 | vxc-migrate | different | 0 | 0 | 0 | formatter 1, exit-code 2 | 1 / 0 | 9.8 / 0.2 | 35.7 / 0.4 | 1214 / 157 |
| jesseduffield/lazydocker | 53473 | v1 | 87 | vxc-readthrough | different | 6 | 36 | 25 | known 30, exclusion-preset 19 | 0 / no fmt step (formatter findings 0 / 0) | 16.2 / 1.3 | 42.5 / 8.8 | 711 / 697 |
| jesseduffield/lazydocker | 53473 | v1 | 87 | vxc-migrate | different | 6 | 36 | 25 | known 30, exclusion-preset 19 | 0 / 0 | 16.2 / 0.5 | 42.5 / 3.4 | 711 / 428 |
| TheAlgorithms/Go | 18278 | v1 | 494 | vxc-readthrough | different | 0 | 32 | 2 | known 32, exclusion-preset 2 | 0 / no fmt step (formatter findings 0 / 0) | 10.6 / 1.1 | 17.2 / 4.4 | 332 / 425 |
| TheAlgorithms/Go | 18278 | v1 | 494 | vxc-migrate | different | 0 | 32 | 2 | known 32, exclusion-preset 2, exit-code 2 | 0 / 0 | 10.6 / 0.6 | 17.2 / 3.4 | 332 / 269 |
| robertkrimen/otto | 8464 | v1 | 135 | vxc-readthrough | different | 410 | 2265 | 592 | known 5, generated-file 172, extra-finding 10, missing-finding 1850, formatter 1 | 1 / no fmt step (formatter findings 1 / 0) | 51.8 / 1.4 | 124.9 / 11.1 | 762 / 612 |
| robertkrimen/otto | 8464 | v1 | 135 | vxc-migrate | different | 410 | 2265 | 592 | known 5, missing-linter 1845, generated-file 172, extra-finding 10, missing-finding 5, formatter 1, exit-code 2 | 1 / 0 | 51.8 / 0.1 | 124.9 / 0.4 | 762 / 168 |
| 99designs/aws-vault | 8994 | v1 | 55 | vxc-readthrough | different | 0 | 198 | 0 | known 51, depguard-default 114, missing-finding 33, exit-code 2 | 0 / no fmt step (formatter findings 0 / 0) | 14.8 / 2.5 | 44.0 / 1.1 | 729 / 152 |
| 99designs/aws-vault | 8994 | v1 | 55 | vxc-migrate | different | 33 | 198 | 97 | known 51, exclusion-preset 57, depguard-default 114, extra-finding 7 | 0 / 0 | 14.8 / 2.4 | 44.0 / 11.2 | 729 / 722 |
| segmentio/kafka-go | 8644 | v1 | 269 | vxc-readthrough | different | 28 | 52 | 40 | known 8, extra-finding 12, missing-finding 16 | 6 / no fmt step (formatter findings 4 / 4) | 21.4 / 3.1 | 39.7 / 12.7 | 549 / 559 |
| segmentio/kafka-go | 8644 | v1 | 269 | vxc-migrate | different | 28 | 52 | 40 | known 8, extra-finding 12, missing-finding 16 | 6 / 6 | 21.4 / 2.8 | 39.7 / 10.6 | 549 / 515 |
| avelino/awesome-go | 196388 | none | 19 | vxc-readthrough | different | 0 | 8 | 51 | extra-finding 51, missing-finding 8 | 1 / no fmt step (formatter findings 0 / 0) | 12.6 / 0.0 | 24.9 / 0.1 | 519 / 133 |
| avelino/awesome-go | 196388 | none | 19 | vxc-migrate | different | 0 | 8 | 51 | extra-finding 51, missing-finding 8 | 1 / 1 | 12.6 / 0.0 | 24.9 / 0.1 | 519 / 133 |
| ollama/ollama | 188337 | v2 | 1179 | vxc-readthrough | identical | 0 | 0 | 0 | none | 1 / no fmt step (formatter findings 0 / 0) | 90.6 / 12.2 | 456.9 / 111.2 | 2266 / 2432 |
| ollama/ollama | 188337 | v2 | 1179 | vxc-migrate | identical | 0 | 0 | 0 | none | 1 / 1 | 90.6 / 7.1 | 456.9 / 58.2 | 2266 / 2377 |
| kubernetes/kubernetes | 129261 | none | 13980 | vxc-readthrough | different | 0 | 7025 | 68849 | generated-file 5, extra-finding 68844, missing-finding 7025 | 4 / no fmt step (formatter findings 0 / 0) | 203.1 / 0.2 | 3979.9 / 2.3 | 12227 / 440 |
| kubernetes/kubernetes | 129261 | none | 13980 | vxc-migrate | different | 0 | 7025 | 68849 | generated-file 5, extra-finding 68844, missing-finding 7025 | 4 / 4 | 203.1 / 0.2 | 3979.9 / 2.1 | 12227 / 435 |
| JuliusBrussee/caveman | 123340 | none | 712 | vxc-readthrough | different | 0 | 662 | 8073 | extra-finding 8073, missing-finding 662 | 9 / no fmt step (formatter findings 0 / 0) | 41.9 / 0.2 | 292.3 / 0.8 | 2112 / 134 |
| JuliusBrussee/caveman | 123340 | none | 712 | vxc-migrate | different | 0 | 662 | 8073 | extra-finding 8073, missing-finding 662 | 9 / 9 | 41.9 / 0.1 | 292.3 / 0.5 | 2112 / 134 |
| fatedier/frp | 110838 | v2 | 383 | vxc-readthrough | different | 0 | 1 | 3 | extra-finding 3, missing-finding 1, formatter 1 | 1 / no fmt step (formatter findings 0 / 1) | 42.3 / 20.0 | 129.3 / 55.2 | 762 / 2222 |
| fatedier/frp | 110838 | v2 | 383 | vxc-migrate | different | 0 | 1 | 3 | missing-linter 1, extra-finding 3 | 1 / 1 | 42.3 / 12.7 | 129.3 / 20.4 | 762 / 2125 |
| infiniflow/ragflow | 94840 | none | 3620 | vxc-readthrough | different | 0 | 1 | 40253 | extra-finding 40253, missing-finding 1 | 0 / no fmt step (formatter findings 0 / 0) | 79.4 / 0.1 | 1234.3 / 0.8 | 5697 / 239 |
| infiniflow/ragflow | 94840 | none | 3620 | vxc-migrate | different | 0 | 1 | 40253 | extra-finding 40253, missing-finding 1, formatter 5 | 0 / 5 | 79.4 / 0.1 | 1234.3 / 0.9 | 5697 / 309 |
| syncthing/syncthing | 90932 | v2 | 548 | vxc-readthrough | different | 1 | 1 | 3 | extra-finding 2 | 1 / no fmt step (formatter findings 0 / 0) | 31.3 / 20.8 | 141.1 / 69.6 | 1058 / 2446 |
| syncthing/syncthing | 90932 | v2 | 548 | vxc-migrate | different | 1 | 1 | 3 | extra-finding 2 | 1 / 1 | 31.3 / 12.9 | 141.1 / 56.6 | 1058 / 2351 |
| gohugoio/hugo | 90579 | none | 916 | vxc-readthrough | different | 0 | 993 | 7862 | extra-finding 7862, missing-finding 993 | 0 / no fmt step (formatter findings 0 / 0) | 253.1 / 0.1 | 5056.5 / 0.5 | 7839 / 134 |
| gohugoio/hugo | 90579 | none | 916 | vxc-migrate | different | 0 | 993 | 7862 | extra-finding 7862, missing-finding 993 | 0 / 0 | 253.1 / 0.1 | 5056.5 / 0.5 | 7839 / 134 |
| gin-gonic/gin | 89605 | v2 | 99 | vxc-readthrough | identical | 9 | 9 | 9 | none | 3 / no fmt step (formatter findings 1 / 1) | 37.9 / 3.9 | 118.4 / 18.4 | 1104 / 2381 |
| gin-gonic/gin | 89605 | v2 | 99 | vxc-migrate | identical | 9 | 9 | 9 | none | 3 / 3 | 37.9 / 2.8 | 118.4 / 8.0 | 1104 / 1185 |
| junegunn/fzf | 84522 | none | 91 | vxc-readthrough | different | 0 | 132 | 2236 | extra-finding 2236, missing-finding 132 | 0 / no fmt step (formatter findings 0 / 0) | 4.6 / 0.0 | 20.0 / 0.1 | 338 / 132 |
| junegunn/fzf | 84522 | none | 91 | vxc-migrate | different | 0 | 132 | 2236 | extra-finding 2236, missing-finding 132 | 0 / 0 | 4.6 / 0.0 | 20.0 / 0.1 | 338 / 132 |
| jesseduffield/lazygit | 84138 | v2 | 1366 | vxc-readthrough | identical | 0 | 0 | 0 | none | 0 / no fmt step (formatter findings 0 / 0) | 27.7 / 17.2 | 249.4 / 66.3 | 1792 / 2597 |
| jesseduffield/lazygit | 84138 | v2 | 1366 | vxc-migrate | identical | 0 | 0 | 0 | none | 0 / 0 | 27.7 / 4.5 | 249.4 / 23.8 | 1792 / 2593 |
| netdata/netdata | 81668 | none | 4644 | vxc-readthrough | different | 0 | 1 | 25846 | extra-finding 25846, missing-finding 1 | 0 / no fmt step (formatter findings 0 / 0) | 104.9 / 1.2 | 926.1 / 1.6 | 1868 / 207 |
| netdata/netdata | 81668 | none | 4644 | vxc-migrate | different | 0 | 1 | 25846 | extra-finding 25846, missing-finding 1, formatter 3 | 0 / 3 | 104.9 / 1.3 | 926.1 / 1.7 | 1868 / 226 |
| caddyserver/caddy | 79637 | v2 | 429 | vxc-readthrough | identical | 0 | 0 | 0 | none | 22 / no fmt step (formatter findings 0 / 0) | 68.2 / 16.8 | 191.6 / 121.4 | 2467 / 2438 |
| caddyserver/caddy | 79637 | v2 | 429 | vxc-migrate | identical | 0 | 0 | 0 | none | 22 / 22 | 68.2 / 6.2 | 191.6 / 33.0 | 2467 / 2365 |
| nektos/act | 72815 | v2 | 151 | vxc-readthrough | different | 3 | 3 | 10 | extra-finding 7 | 0 / no fmt step (formatter findings 0 / 0) | 19.3 / 13.0 | 126.4 / 41.8 | 1022 / 2664 |
| nektos/act | 72815 | v2 | 151 | vxc-migrate | different | 3 | 3 | 22 | generated-file 12, extra-finding 7 | 0 / 0 | 19.3 / 11.9 | 126.4 / 35.9 | 1022 / 2375 |
| moby/moby | 72316 | v2 | 2384 | vxc-readthrough | different | 0 | 0 | 13 | extra-finding 13, exit-code 1 | 1 / no fmt step (formatter findings 0 / 0) | 84.0 / 44.4 | 1016.2 / 203.5 | 5564 / 2766 |
| moby/moby | 72316 | v2 | 2384 | vxc-migrate | different | 0 | 0 | 152 | generated-file 139, extra-finding 13, exit-code 1 | 1 / 1 | 84.0 / 18.6 | 1016.2 / 121.4 | 5564 / 2662 |
| traefik/traefik | 65764 | v2 | 809 | vxc-readthrough | identical | 4 | 4 | 4 | none | 0 / no fmt step (formatter findings 0 / 0) | 795.0 / 14.8 | 4251.5 / 180.8 | 16176 / 3583 |
| traefik/traefik | 65764 | v2 | 809 | vxc-migrate | different | 4 | 4 | 29 | generated-file 25 | 0 / 0 | 795.0 / 15.4 | 4251.5 / 166.4 | 16176 / 3710 |
| usememos/memos | 64751 | v2 | 576 | vxc-readthrough | identical | 0 | 0 | 0 | none | 0 / no fmt step (formatter findings 0 / 0) | 91.2 / 9.3 | 663.7 / 74.1 | 2507 / 2694 |
| usememos/memos | 64751 | v2 | 576 | vxc-migrate | different | 0 | 0 | 16 | generated-file 16, exit-code 1 | 0 / 0 | 91.2 / 2.2 | 663.7 / 16.0 | 2507 / 2671 |
| FiloSottile/mkcert | 59940 | none | 7 | vxc-readthrough | different | 0 | 18 | 35 | extra-finding 35, missing-finding 18 | 0 / no fmt step (formatter findings 0 / 0) | 5.3 / 0.1 | 11.3 / 0.1 | 351 / 133 |
| FiloSottile/mkcert | 59940 | none | 7 | vxc-migrate | different | 0 | 18 | 35 | extra-finding 35, missing-finding 18 | 0 / 0 | 5.3 / 0.1 | 11.3 / 0.1 | 351 / 133 |
| router-for-me/CLIProxyAPI | 59628 | none | 2523 | vxc-readthrough | different | 0 | 1563 | 25263 | extra-finding 25263, missing-finding 1563 | 2 / no fmt step (formatter findings 0 / 0) | 94.3 / 1.1 | 805.4 / 2.0 | 3330 / 264 |
| router-for-me/CLIProxyAPI | 59628 | none | 2523 | vxc-migrate | different | 0 | 1563 | 25263 | extra-finding 25263, missing-finding 1563, formatter 6 | 2 / 8 | 94.3 / 1.5 | 805.4 / 1.5 | 3330 / 214 |
| go-gitea/gitea | 59321 | v2 | 3231 | vxc-readthrough | different | 0 | 0 | 1 | extra-finding 1, exit-code 1 | 0 / no fmt step (formatter findings 0 / 0) | 132.4 / 82.0 | 1264.8 / 913.1 | 5966 / 3730 |
| go-gitea/gitea | 59321 | v2 | 3231 | vxc-migrate | different | 0 | 0 | 25 | generated-file 24, extra-finding 1, exit-code 1 | 0 / 0 | 132.4 / 19.5 | 1264.8 / 148.2 | 5966 / 2991 |
| multica-ai/multica | 58217 | none | 2986 | vxc-readthrough | different | 0 | 3907 | 44042 | generated-file 1, extra-finding 44041, missing-finding 3907 | 13 / no fmt step (formatter findings 0 / 0) | 94.3 / 0.2 | 815.5 / 1.6 | 2728 / 349 |
| multica-ai/multica | 58217 | none | 2986 | vxc-migrate | different | 0 | 3907 | 44042 | generated-file 1, extra-finding 44041, missing-finding 3907, formatter 2 | 13 / 15 | 94.3 / 0.2 | 815.5 / 1.5 | 2728 / 315 |
| alibaba/open-code-review | 56934 | none | 593 | vxc-readthrough | different | 0 | 464 | 4609 | extra-finding 4609, missing-finding 464 | 0 / no fmt step (formatter findings 0 / 0) | 36.9 / 0.5 | 256.4 / 0.7 | 1416 / 119 |
| alibaba/open-code-review | 56934 | none | 593 | vxc-migrate | different | 0 | 464 | 4609 | extra-finding 4609, missing-finding 464 | 0 / 0 | 36.9 / 0.4 | 256.4 / 0.7 | 1416 / 150 |
| wagoodman/dive | 54773 | v2 | 145 | vxc-readthrough | identical | 0 | 0 | 0 | none | 0 / no fmt step (formatter findings 0 / 0) | 21.8 / 10.9 | 165.5 / 20.3 | 952 / 2297 |
| wagoodman/dive | 54773 | v2 | 145 | vxc-migrate | different | 0 | 0 | 0 | exit-code 2 | 0 / 0 | 21.8 / 0.1 | 165.5 / 0.3 | 952 / 123 |
| etcd-io/etcd | 52661 | none | 1107 | vxc-readthrough | different | 0 | 65 | 190 | extra-finding 190, missing-finding 65 | 0 / no fmt step (formatter findings 0 / 0) | 11.1 / 0.0 | 87.5 / 0.1 | 934 / 132 |
| etcd-io/etcd | 52661 | none | 1107 | vxc-migrate | different | 0 | 65 | 190 | extra-finding 190, missing-finding 65 | 0 / 0 | 11.1 / 0.0 | 87.5 / 0.1 | 934 / 132 |
| QuantumNous/new-api | 52662 | none | 1152 | vxc-readthrough | different | 0 | 1 | 10247 | extra-finding 10247, missing-finding 1 | 1 / no fmt step (formatter findings 0 / 0) | 62.0 / 0.3 | 591.8 / 1.0 | 2453 / 135 |
| QuantumNous/new-api | 52662 | none | 1152 | vxc-migrate | different | 0 | 1 | 10247 | extra-finding 10247, missing-finding 1, formatter 2 | 1 / 3 | 62.0 / 0.1 | 591.8 / 0.7 | 2453 / 135 |
| ethereum/go-ethereum | 51489 | v2 | 1472 | vxc-readthrough | identical | 0 | 0 | 0 | none | 1 / no fmt step (formatter findings 0 / 0) | 80.3 / 36.2 | 653.6 / 175.1 | 1604 / 2972 |
| ethereum/go-ethereum | 51489 | v2 | 1472 | vxc-migrate | identical | 0 | 0 | 0 | none | 1 / 1 | 80.3 / 12.1 | 653.6 / 41.5 | 1604 / 2582 |
| MHSanaei/3x-ui | 50819 | v2 | 1145 | vxc-readthrough | different | 0 | 1 | 1 | extra-finding 1, missing-finding 1 | 0 / no fmt step (formatter findings 0 / 0) | 113.6 / 15.6 | 635.8 / 111.9 | 2291 / 2702 |
| MHSanaei/3x-ui | 50819 | v2 | 1145 | vxc-migrate | different | 0 | 1 | 1 | missing-linter 1, extra-finding 1 | 0 / 0 | 113.6 / 8.8 | 635.8 / 35.5 | 2291 / 2514 |
| mudler/LocalAI | 50592 | v2 | 6296 | vxc-readthrough | different | 0 | 0 | 3657 | extra-finding 3657, exit-code 2 | 59 / no fmt step (formatter findings 0 / 0) | 369.2 / 28.3 | 1452.6 / 172.8 | 1151 / 4382 |
| mudler/LocalAI | 50592 | v2 | 6296 | vxc-migrate | different | 0 | 0 | 3657 | extra-finding 3657, formatter 59, exit-code 4 | 59 / 0 | 369.2 / 12.6 | 1452.6 / 91.9 | 1151 / 3841 |
| AlistGo/alist | 50495 | none | 804 | vxc-readthrough | different | 0 | 846 | 8163 | extra-finding 8163, missing-finding 846 | 24 / no fmt step (formatter findings 0 / 0) | 60.9 / 0.1 | 660.8 / 0.3 | 2547 / 131 |
| AlistGo/alist | 50495 | none | 804 | vxc-migrate | different | 0 | 846 | 8163 | extra-finding 8163, missing-finding 846 | 24 / 24 | 60.9 / 0.4 | 660.8 / 0.3 | 2547 / 131 |
| hashicorp/terraform | 50369 | none | 2094 | vxc-readthrough | different | 0 | 1927 | 24878 | extra-finding 24878, missing-finding 1927 | 0 / no fmt step (formatter findings 0 / 0) | 167.4 / 0.1 | 1117.0 / 1.0 | 3530 / 175 |
| hashicorp/terraform | 50369 | none | 2094 | vxc-migrate | different | 0 | 1927 | 24878 | extra-finding 24878, missing-finding 1927, formatter 62 | 0 / 62 | 167.4 / 0.1 | 1117.0 / 1.0 | 3530 / 179 |
| gogs/gogs | 48011 | v2 | 499 | vxc-readthrough | identical | 0 | 0 | 0 | none | 0 / no fmt step (formatter findings 0 / 0) | 30.4 / 21.5 | 307.9 / 67.1 | 1750 / 2152 |
| gogs/gogs | 48011 | v2 | 499 | vxc-migrate | different | 0 | 0 | 22 | generated-file 22, exit-code 1 | 0 / 0 | 30.4 / 5.4 | 307.9 / 17.3 | 1750 / 2439 |
| cli/cli | 47276 | v2 | 1130 | vxc-readthrough | identical | 0 | 0 | 0 | none | 0 / no fmt step (formatter findings 0 / 0) | 61.0 / 4.3 | 359.6 / 36.1 | 1127 / 2556 |
| cli/cli | 47276 | v2 | 1130 | vxc-migrate | identical | 0 | 0 | 0 | none | 0 / 0 | 61.0 / 2.7 | 359.6 / 20.3 | 1127 / 2376 |
| v2ray/v2ray-core | 46909 | none | 643 | vxc-readthrough | different | 0 | 606 | 1972 | extra-finding 1972, missing-finding 606 | 130 / no fmt step (formatter findings 0 / 0) | 20.2 / 0.1 | 109.3 / 0.3 | 652 / 130 |
| v2ray/v2ray-core | 46909 | none | 643 | vxc-migrate | different | 0 | 606 | 1972 | extra-finding 1972, missing-finding 606 | 130 / 130 | 20.2 / 0.3 | 109.3 / 0.4 | 652 / 130 |
| milvus-io/milvus | 46752 | v2 | 5681 | vxc-readthrough | different | 0 | 1 | 2 | extra-finding 2, missing-finding 1 | 65 / no fmt step (formatter findings 0 / 0) | 236.5 / 34.3 | 957.2 / 446.8 | 4124 / 4430 |
| milvus-io/milvus | 46752 | v2 | 5681 | vxc-migrate | different | 0 | 1 | 2 | missing-linter 1, extra-finding 2 | 65 / 65 | 236.5 / 40.1 | 957.2 / 250.6 | 4124 / 4827 |
| Wei-Shaw/sub2api | 46724 | v2 | 3340 | vxc-readthrough | different | 12 | 12 | 111 | extra-finding 99 | 0 / no fmt step (formatter findings 0 / 0) | 305.4 / 47.6 | 1130.3 / 212.5 | 5418 / 3520 |
| Wei-Shaw/sub2api | 46724 | v2 | 3340 | vxc-migrate | different | 12 | 12 | 2838 | generated-file 2727, extra-finding 99 | 0 / 0 | 305.4 / 24.0 | 1130.3 / 124.3 | 5418 / 3884 |
| juanfont/headscale | 46173 | v2 | 499 | vxc-readthrough | different | 0 | 0 | 163 | extra-finding 163, exit-code 1 | 0 / no fmt step (formatter findings 0 / 0) | 94.6 / 9.5 | 790.2 / 124.8 | 3711 / 2733 |
| juanfont/headscale | 46173 | v2 | 499 | vxc-migrate | different | 0 | 0 | 210 | generated-file 47, extra-finding 163, exit-code 1 | 0 / 0 | 94.6 / 7.8 | 790.2 / 77.7 | 3711 / 2883 |
| spf13/cobra | 44859 | v2 | 36 | vxc-readthrough | identical | 0 | 0 | 0 | none | 0 / no fmt step (formatter findings 0 / 0) | 1.9 / 1.1 | 11.7 / 5.3 | 317 / 351 |
| spf13/cobra | 44859 | v2 | 36 | vxc-migrate | identical | 0 | 0 | 0 | none | 0 / 0 | 1.9 / 1.9 | 11.7 / 4.0 | 317 / 1716 |
| danielmiessler/Fabric | 44790 | none | 269 | vxc-readthrough | different | 0 | 316 | 1795 | generated-file 1, extra-finding 1794, missing-finding 316 | 0 / no fmt step (formatter findings 0 / 0) | 140.6 / 0.1 | 646.6 / 0.1 | 2554 / 129 |
| danielmiessler/Fabric | 44790 | none | 269 | vxc-migrate | different | 0 | 316 | 1795 | generated-file 1, extra-finding 1794, missing-finding 316 | 0 / 0 | 140.6 / 0.1 | 646.6 / 0.1 | 2554 / 129 |
| XTLS/Xray-core | 43210 | none | 1080 | vxc-readthrough | different | 0 | 1653 | 6083 | extra-finding 6083, missing-finding 1653 | 0 / no fmt step (formatter findings 0 / 0) | 31.0 / 0.2 | 222.8 / 0.5 | 1074 / 129 |
| XTLS/Xray-core | 43210 | none | 1080 | vxc-migrate | different | 0 | 1653 | 6083 | extra-finding 6083, missing-finding 1653 | 0 / 0 | 31.0 / 0.3 | 222.8 / 0.4 | 1074 / 129 |
| schollz/croc | 41065 | none | 240 | vxc-readthrough | different | 0 | 607 | 1372 | extra-finding 1372, missing-finding 607 | 1 / no fmt step (formatter findings 0 / 0) | 68.3 / 0.0 | 570.8 / 0.0 | 1057 / 131 |
| schollz/croc | 41065 | none | 240 | vxc-migrate | different | 0 | 607 | 1372 | extra-finding 1372, missing-finding 607 | 1 / 1 | 68.3 / 0.0 | 570.8 / 0.1 | 1057 / 131 |
| yetone/magpie | 42585 | none | 7285 | vxc-readthrough | different | 0 | 1 | 79104 | extra-finding 79104, missing-finding 1 | 2 / no fmt step (formatter findings 0 / 0) | 203.4 / 0.6 | 998.3 / 1.6 | 6315 / 312 |
| yetone/magpie | 42585 | none | 7285 | vxc-migrate | different | 0 | 1 | 79104 | extra-finding 79104, missing-finding 1, formatter 1 | 2 / 3 | 203.4 / 0.6 | 998.3 / 1.7 | 6315 / 322 |
| pingcap/tidb | 40782 | v2 | 4615 | vxc-readthrough | identical | 1 | 1 | 1 | none | 15 / no fmt step (formatter findings 0 / 0) | 879.1 / 89.1 | 18127.7 / 1126.1 | 11283 / 15077 |
| pingcap/tidb | 40782 | v2 | 4615 | vxc-migrate | identical | 1 | 1 | 1 | none | 15 / 15 | 879.1 / 216.6 | 18127.7 / 1145.9 | 11283 / 14411 |
| photoprism/photoprism | 40484 | v2 | 3204 | vxc-readthrough | different | 0 | 3 | 3 | extra-finding 3, missing-finding 3 | 0 / no fmt step (formatter findings 0 / 0) | 59.4 / 21.8 | 308.7 / 127.5 | 1444 / 3907 |
| photoprism/photoprism | 40484 | v2 | 3204 | vxc-migrate | different | 0 | 3 | 3 | missing-linter 3, extra-finding 3, exit-code 2 | 0 / 0 | 59.4 / 15.0 | 308.7 / 104.5 | 1444 / 3879 |
| gofiber/fiber | 40344 | v2 | 425 | vxc-readthrough | identical | 8 | 8 | 8 | none | 0 / no fmt step (formatter findings 0 / 0) | 94.3 / 35.2 | 323.1 / 325.7 | 2376 / 3359 |
| gofiber/fiber | 40344 | v2 | 425 | vxc-migrate | identical | 8 | 8 | 8 | none | 0 / 0 | 94.3 / 30.3 | 323.1 / 96.9 | 2376 / 2591 |
| SagerNet/sing-box | 40390 | v2 | 1235 | vxc-readthrough | different | 0 | 0 | 2 | extra-finding 2, exit-code 1 | 0 / no fmt step (formatter findings 0 / 0) | 69.6 / 10.2 | 651.9 / 50.2 | 1330 / 2505 |
| SagerNet/sing-box | 40390 | v2 | 1235 | vxc-migrate | different | 0 | 0 | 2 | extra-finding 2, exit-code 1 | 0 / 0 | 69.6 / 2.3 | 651.9 / 8.8 | 1330 / 2105 |
| evanw/esbuild | 40195 | none | 157 | vxc-readthrough | different | 0 | 151 | 8332 | extra-finding 8332, missing-finding 151 | 1 / no fmt step (formatter findings 0 / 0) | 11.3 / 0.2 | 65.5 / 0.2 | 532 / 114 |
| evanw/esbuild | 40195 | none | 157 | vxc-migrate | different | 0 | 151 | 8332 | extra-finding 8332, missing-finding 151 | 1 / 1 | 11.3 / 0.5 | 65.5 / 0.3 | 532 / 141 |
| go-gorm/gorm | 39999 | v2 | 162 | vxc-readthrough | identical | 510 | 510 | 510 | none | 10 / no fmt step (formatter findings 5 / 5) | 112.9 / 7.7 | 104.8 / 12.1 | 425 / 2083 |
| go-gorm/gorm | 39999 | v2 | 162 | vxc-migrate | identical | 510 | 510 | 510 | none | 10 / 10 | 112.9 / 4.7 | 104.8 / 5.7 | 425 / 1386 |
| aquasecurity/trivy | 39833 | v2 | 1657 | vxc-readthrough | identical | 0 | 0 | 0 | none | 5 / no fmt step (formatter findings 0 / 0) | 112.6 / 41.6 | 1308.0 / 156.4 | 6019 / 2951 |
| aquasecurity/trivy | 39833 | v2 | 1657 | vxc-migrate | different | 0 | 0 | 139 | generated-file 139, exit-code 1 | 5 / 5 | 112.6 / 76.7 | 1308.0 / 193.7 | 6019 / 2911 |
| The-Vibe-Company/quivr | 39669 | none | 957 | vxc-readthrough | different | 0 | 536 | 5731 | extra-finding 5731, missing-finding 536 | 4 / no fmt step (formatter findings 0 / 0) | 36.9 / 0.1 | 288.9 / 0.2 | 1367 / 134 |
| The-Vibe-Company/quivr | 39669 | none | 957 | vxc-migrate | different | 0 | 536 | 5731 | extra-finding 5731, missing-finding 536 | 4 / 4 | 36.9 / 0.1 | 288.9 / 0.3 | 1367 / 146 |
| tailscale/tailscale | 39752 | v2 | 2686 | vxc-readthrough | identical | 44 | 44 | 44 | none | 13 / no fmt step (formatter findings 10 / 10) | 164.2 / 9.6 | 2426.5 / 137.3 | 3630 / 3069 |
| tailscale/tailscale | 39752 | v2 | 2686 | vxc-migrate | different | 41 | 44 | 31686 | extra-finding 31645, missing-finding 3 | 13 / 13 | 164.2 / 3.5 | 2426.5 / 29.3 | 3630 / 2635 |
| docker/compose | 38977 | v2 | 460 | vxc-readthrough | different | 0 | 0 | 4 | extra-finding 4, exit-code 1 | 0 / no fmt step (formatter findings 0 / 0) | 36.6 / 4.5 | 165.2 / 29.6 | 1387 / 2360 |
| docker/compose | 38977 | v2 | 460 | vxc-migrate | different | 0 | 0 | 20 | generated-file 16, extra-finding 4, exit-code 1 | 0 / 0 | 36.6 / 6.0 | 165.2 / 29.3 | 1387 / 2562 |
| harness/harness | 38988 | v2 | 3531 | vxc-readthrough | identical | 1 | 1 | 1 | none | 2 / no fmt step (formatter findings 0 / 0) | 75.7 / 53.0 | 551.5 / 551.6 | 2186 / 2771 |
| harness/harness | 38988 | v2 | 3531 | vxc-migrate | different | 0 | 1 | 3073 | missing-linter 1, generated-file 802, extra-finding 2271 | 2 / 2 | 75.7 / 11.3 | 551.5 / 145.5 | 2186 / 2817 |
| istio/istio | 38539 | none | 2090 | vxc-readthrough | different | 0 | 1254 | 22406 | generated-file 10, extra-finding 22396, missing-finding 1254 | 0 / no fmt step (formatter findings 0 / 0) | 199.7 / 7.3 | 2617.8 / 2.7 | 6406 / 210 |
| istio/istio | 38539 | none | 2090 | vxc-migrate | different | 0 | 1254 | 22406 | generated-file 10, extra-finding 22396, missing-finding 1254 | 0 / 0 | 199.7 / 0.1 | 2617.8 / 0.9 | 6406 / 177 |
| glanceapp/glance | 38403 | none | 53 | vxc-readthrough | different | 0 | 44 | 215 | extra-finding 215, missing-finding 44 | 2 / no fmt step (formatter findings 0 / 0) | 13.2 / 0.0 | 50.2 / 0.1 | 929 / 133 |
| glanceapp/glance | 38403 | none | 53 | vxc-migrate | different | 0 | 44 | 215 | extra-finding 215, missing-finding 44 | 2 / 2 | 13.2 / 0.0 | 50.2 / 0.1 | 929 / 133 |
| Tencent/WeKnora | 38386 | v2 | 3919 | vxc-readthrough | different | 0 | 5177 | 0 | missing-finding 5177, formatter 68, exit-code 2 | 87 / no fmt step (formatter findings 68 / 0) | 137.2 / 60.2 | 1500.0 / 571.2 | 6203 / 6210 |
| Tencent/WeKnora | 38386 | v2 | 3919 | vxc-migrate | different | 0 | 5177 | 0 | missing-finding 5177, exit-code 2 | 87 / 87 | 137.2 / 130.3 | 1500.0 / 472.6 | 6203 / 6610 |
| IceWhaleTech/CasaOS | 37750 | none | 146 | vxc-readthrough | different | 0 | 1 | 1134 | extra-finding 1134, missing-finding 1 | 4 / no fmt step (formatter findings 0 / 0) | 29.5 / 0.1 | 100.0 / 0.2 | 610 / 137 |
| IceWhaleTech/CasaOS | 37750 | none | 146 | vxc-migrate | different | 0 | 1 | 1134 | extra-finding 1134, missing-finding 1 | 4 / 4 | 29.5 / 0.0 | 100.0 / 0.1 | 610 / 137 |
| 1Panel-dev/1Panel | 37537 | none | 769 | vxc-readthrough | different | 0 | 1 | 7041 | extra-finding 7041, missing-finding 1 | 3 / no fmt step (formatter findings 0 / 0) | 46.2 / 0.0 | 411.8 / 0.3 | 2897 / 131 |
| 1Panel-dev/1Panel | 37537 | none | 769 | vxc-migrate | different | 0 | 1 | 7041 | extra-finding 7041, missing-finding 1 | 3 / 3 | 46.2 / 0.0 | 411.8 / 0.4 | 2897 / 131 |
| restic/restic | 37515 | v2 | 560 | vxc-readthrough | identical | 0 | 0 | 0 | none | 0 / no fmt step (formatter findings 0 / 0) | 34.7 / 6.6 | 249.1 / 41.7 | 1495 / 2531 |
| restic/restic | 37515 | v2 | 560 | vxc-migrate | identical | 0 | 0 | 0 | none | 0 / 0 | 34.7 / 5.4 | 249.1 / 17.0 | 1495 / 1949 |
| wailsapp/wails | 37219 | v1 | 443 | vxc-readthrough | identical | 1 | 1 | 1 | none | 114 / no fmt step (formatter findings 0 / 0) | 12.0 / 8.8 | 49.9 / 18.8 | 447 / 1425 |
| wailsapp/wails | 37219 | v1 | 443 | vxc-migrate | different | 1 | 1 | 1 | formatter 114, exit-code 2 | 114 / 0 | 12.0 / 5.6 | 49.9 / 19.0 | 447 / 1680 |
| hashicorp/vault | 36569 | v2 | 2642 | vxc-readthrough | different | 4008 | 4050 | 4050 | message 12, extra-finding 30, missing-finding 30 | 0 / no fmt step (formatter findings 0 / 0) | 247.7 / 23.6 | 2330.3 / 187.6 | 7983 / 3292 |
| hashicorp/vault | 36569 | v2 | 2642 | vxc-migrate | different | 4008 | 4050 | 4052 | generated-file 2, message 12, extra-finding 30, missing-finding 30, exit-code 2 | 0 / 0 | 247.7 / 1.0 | 2330.3 / 2.0 | 7983 / 170 |
| seaweedfs/seaweedfs | 36298 | none | 3943 | vxc-readthrough | different | 0 | 1 | 60065 | extra-finding 60065, missing-finding 1 | 3 / no fmt step (formatter findings 0 / 0) | 95.9 / 0.2 | 1204.4 / 1.7 | 3856 / 422 |
| seaweedfs/seaweedfs | 36298 | none | 3943 | vxc-migrate | different | 0 | 1 | 60065 | extra-finding 60065, missing-finding 1, formatter 18 | 3 / 21 | 95.9 / 0.2 | 1204.4 / 1.6 | 3856 / 410 |
| binwiederhier/ntfy | 35794 | none | 302 | vxc-readthrough | different | 0 | 1 | 5089 | extra-finding 5089, missing-finding 1 | 0 / no fmt step (formatter findings 0 / 0) | 57.5 / 0.1 | 210.3 / 0.4 | 1162 / 134 |
| binwiederhier/ntfy | 35794 | none | 302 | vxc-migrate | different | 0 | 1 | 5089 | extra-finding 5089, missing-finding 1 | 0 / 0 | 57.5 / 0.1 | 210.3 / 0.4 | 1162 / 134 |
| derailed/k9s | 35094 | v2 | 536 | vxc-readthrough | identical | 0 | 0 | 0 | none | 0 / no fmt step (formatter findings 0 / 0) | 86.9 / 16.9 | 856.8 / 82.6 | 3251 / 2408 |
| derailed/k9s | 35094 | v2 | 536 | vxc-migrate | identical | 0 | 0 | 0 | none | 0 / 0 | 86.9 / 9.3 | 856.8 / 57.3 | 3251 / 2489 |
| vxcontrol/pentagi | 35188 | v2 | 761 | vxc-readthrough | identical | 4 | 4 | 4 | none | 6 / no fmt step (formatter findings 0 / 0) | 96.8 / 7.0 | 621.2 / 46.6 | 1541 / 2078 |
| vxcontrol/pentagi | 35188 | v2 | 761 | vxc-migrate | different | 4 | 4 | 196 | generated-file 192, formatter 6, exit-code 2 | 6 / 0 | 96.8 / 27.1 | 621.2 / 53.3 | 1541 / 2063 |
| v2fly/v2ray-core | 34814 | none | 1301 | vxc-readthrough | different | 0 | 1098 | 8697 | extra-finding 8697, missing-finding 1098 | 1 / no fmt step (formatter findings 0 / 0) | 27.6 / 0.3 | 286.7 / 0.6 | 1423 / 134 |
| v2fly/v2ray-core | 34814 | none | 1301 | vxc-migrate | different | 0 | 1098 | 8697 | extra-finding 8697, missing-finding 1098 | 1 / 1 | 27.6 / 0.3 | 286.7 / 0.6 | 1423 / 134 |
| github/github-mcp-server | 34809 | v2 | 340 | vxc-readthrough | identical | 0 | 0 | 0 | none | 0 / no fmt step (formatter findings 0 / 0) | 20.1 / 2.9 | 115.2 / 16.0 | 1510 / 2625 |
| github/github-mcp-server | 34809 | v2 | 340 | vxc-migrate | different | 0 | 0 | 0 | exit-code 2 | 0 / 0 | 20.1 / 2.2 | 115.2 / 10.9 | 1510 / 2637 |
| k3s-io/k3s | 34540 | v2 | 344 | vxc-readthrough | different | 28 | 28 | 178 | extra-finding 150 | 5 / no fmt step (formatter findings 0 / 0) | 169.2 / 7.5 | 2007.3 / 72.1 | 3800 / 2167 |
| k3s-io/k3s | 34540 | v2 | 344 | vxc-migrate | different | 28 | 28 | 178 | extra-finding 150 | 5 / 5 | 169.2 / 6.4 | 2007.3 / 16.6 | 3800 / 2067 |
| ehang-io/nps | 34256 | none | 62 | vxc-readthrough | different | 0 | 1 | 598 | extra-finding 598, missing-finding 1 | 22 / no fmt step (formatter findings 0 / 0) | 92.0 / 0.0 | 141.0 / 0.1 | 1093 / 132 |
| ehang-io/nps | 34256 | none | 62 | vxc-migrate | different | 0 | 1 | 598 | extra-finding 598, missing-finding 1 | 22 / 22 | 92.0 / 0.0 | 141.0 / 0.1 | 1093 / 132 |
| halfrost/LeetCode-Go | 33804 | none | 1642 | vxc-readthrough | different | 0 | 274 | 5833 | extra-finding 5833, missing-finding 274 | 0 / no fmt step (formatter findings 0 / 0) | 20.7 / 0.1 | 152.6 / 0.3 | 708 / 135 |
| halfrost/LeetCode-Go | 33804 | none | 1642 | vxc-migrate | different | 0 | 274 | 5833 | extra-finding 5833, missing-finding 274 | 0 / 0 | 20.7 / 0.0 | 152.6 / 0.3 | 708 / 135 |
| zeromicro/go-zero | 33450 | none | 1026 | vxc-readthrough | different | 0 | 808 | 2033 | extra-finding 2033, missing-finding 808 | 7 / no fmt step (formatter findings 0 / 0) | 104.4 / 0.3 | 542.4 / 0.4 | 2230 / 130 |
| zeromicro/go-zero | 33450 | none | 1026 | vxc-migrate | different | 0 | 808 | 2033 | extra-finding 2033, missing-finding 808 | 7 / 7 | 104.4 / 0.3 | 542.4 / 0.4 | 2230 / 130 |
| podman-container-tools/podman | 33411 | v2 | 1532 | vxc-readthrough | identical | 0 | 0 | 0 | none | 0 / no fmt step (formatter findings 0 / 0) | 77.6 / 96.7 | 459.8 / 201.6 | 2229 / 2676 |
| podman-container-tools/podman | 33411 | v2 | 1532 | vxc-migrate | different | 0 | 0 | 3 | generated-file 3, exit-code 1 | 0 / 0 | 77.6 / 79.8 | 459.8 / 132.2 | 2229 / 2343 |
| projectdiscovery/nuclei | 33386 | none | 1122 | vxc-readthrough | different | 0 | 0 | 8909 | generated-file 35, extra-finding 8874, exit-code 1 | 31 / no fmt step (formatter findings 0 / 0) | 152.7 / 0.1 | 1626.2 / 0.5 | 4865 / 132 |
| projectdiscovery/nuclei | 33386 | none | 1122 | vxc-migrate | different | 0 | 0 | 8909 | generated-file 35, extra-finding 8874, exit-code 1 | 31 / 31 | 152.7 / 0.2 | 1626.2 / 0.5 | 4865 / 132 |
| labstack/echo | 32849 | v2 | 115 | vxc-readthrough | identical | 1 | 1 | 1 | none | 1 / no fmt step (formatter findings 0 / 0) | 4.4 / 1.9 | 30.8 / 6.3 | 503 / 2322 |
| labstack/echo | 32849 | v2 | 115 | vxc-migrate | different | 1 | 1 | 1 | formatter 1, exit-code 2 | 1 / 0 | 4.4 / 0.0 | 30.8 / 0.1 | 503 / 166 |
| cockroachdb/cockroach | 32640 | none | 9439 | vxc-readthrough | different | 0 | 1 | 182416 | generated-file 85, extra-finding 182331, missing-finding 1 | 9 / no fmt step (formatter findings 0 / 0) | 165.7 / 0.5 | 1109.9 / 4.1 | 3622 / 941 |
| cockroachdb/cockroach | 32640 | none | 9439 | vxc-migrate | different | 0 | 1 | 182416 | generated-file 85, extra-finding 182331, missing-finding 1 | 9 / 9 | 165.7 / 0.9 | 1109.9 / 4.9 | 3622 / 1033 |
| beego/beego | 32429 | none | 363 | vxc-readthrough | different | 0 | 710 | 2834 | generated-file 15, extra-finding 2828, missing-finding 701 | 0 / no fmt step (formatter findings 0 / 0) | 139.5 / 0.1 | 281.8 / 0.4 | 823 / 133 |
| beego/beego | 32429 | none | 363 | vxc-migrate | different | 0 | 710 | 2834 | generated-file 15, extra-finding 2828, missing-finding 701 | 0 / 0 | 139.5 / 0.1 | 281.8 / 0.3 | 823 / 133 |
| grafana/k6 | 32427 | none | 913 | vxc-readthrough | different | 0 | 1 | 7886 | generated-file 191, extra-finding 7695, missing-finding 1 | 0 / no fmt step (formatter findings 0 / 0) | 36.3 / 0.1 | 410.3 / 0.5 | 1578 / 132 |
| grafana/k6 | 32427 | none | 913 | vxc-migrate | different | 0 | 1 | 7886 | generated-file 191, extra-finding 7695, missing-finding 1 | 0 / 0 | 36.3 / 0.1 | 410.3 / 0.5 | 1578 / 132 |
| kubernetes/minikube | 32278 | v2 | 819 | vxc-readthrough | different | 0 | 0 | 1 | extra-finding 1, exit-code 1 | 8 / no fmt step (formatter findings 0 / 0) | 92.6 / 15.1 | 769.4 / 85.4 | 3081 / 2480 |
| kubernetes/minikube | 32278 | v2 | 819 | vxc-migrate | different | 0 | 0 | 1 | extra-finding 1, exit-code 1 | 8 / 8 | 92.6 / 9.4 | 769.4 / 26.8 | 3081 / 2606 |
| iawia002/lux | 31860 | v1 | 122 | vxc-readthrough | different | 0 | 70 | 0 | missing-finding 70, exit-code 2 | 0 / no fmt step (formatter findings 0 / 0) | 20.8 / 0.2 | 93.9 / 0.5 | 1209 / 169 |
| iawia002/lux | 31860 | v1 | 122 | vxc-migrate | different | 58 | 70 | 58 | missing-finding 12 | 0 / 0 | 20.8 / 6.9 | 93.9 / 19.8 | 1209 / 2580 |
| abiosoft/colima | 31866 | v2 | 115 | vxc-readthrough | identical | 0 | 0 | 0 | none | 0 / no fmt step (formatter findings 0 / 0) | 6.0 / 4.5 | 28.8 / 8.3 | 499 / 2290 |
| abiosoft/colima | 31866 | v2 | 115 | vxc-migrate | different | 0 | 0 | 0 | exit-code 2 | 0 / 0 | 6.0 / 0.0 | 28.8 / 0.1 | 499 / 135 |
| gitleaks/gitleaks | 31395 | v2 | 214 | vxc-readthrough | identical | 2 | 2 | 2 | none | 0 / no fmt step (formatter findings 0 / 0) | 27.9 / 11.0 | 65.5 / 18.0 | 708 / 2325 |
| gitleaks/gitleaks | 31395 | v2 | 214 | vxc-migrate | different | 2 | 2 | 2 | exit-code 2 | 0 / 0 | 27.9 / 0.6 | 65.5 / 0.3 | 708 / 133 |
| netbirdio/netbird | 31335 | v2 | 2989 | vxc-readthrough | different | 0 | 2 | 1 | extra-finding 1, missing-finding 2 | 20 / no fmt step (formatter findings 0 / 0) | 148.2 / 56.0 | 1434.3 / 532.8 | 3730 / 4446 |
| netbirdio/netbird | 31335 | v2 | 2989 | vxc-migrate | different | 0 | 2 | 1 | missing-linter 2, extra-finding 1, formatter 20, exit-code 2 | 20 / 0 | 148.2 / 34.8 | 1434.3 / 483.2 | 3730 / 3790 |
| opentofu/opentofu | 31025 | v2 | 1946 | vxc-readthrough | identical | 0 | 0 | 0 | none | 4 / no fmt step (formatter findings 0 / 0) | 98.0 / 6.4 | 1007.8 / 55.4 | 3062 / 2539 |
| opentofu/opentofu | 31025 | v2 | 1946 | vxc-migrate | different | 0 | 0 | 6 | generated-file 6, formatter 4, exit-code 3 | 4 / 0 | 98.0 / 1.0 | 1007.8 / 2.6 | 3062 / 286 |
| chubin/wttr.in | 30827 | v1 | 101 | vxc-readthrough | different | 0 | 1 | 1006 | generated-file 5, exclusion-preset 17, extra-finding 984, missing-finding 1 | 12 / no fmt step (formatter findings 0 / 0) | 84.5 / 8.5 | 118.5 / 24.3 | 571 / 2574 |
| chubin/wttr.in | 30827 | v1 | 101 | vxc-migrate | different | 0 | 1 | 1006 | missing-linter 1, generated-file 5, exclusion-preset 17, extra-finding 984, formatter 12, exit-code 2 | 12 / 0 | 84.5 / 0.3 | 118.5 / 0.4 | 571 / 137 |
| spf13/viper | 30557 | v2 | 33 | vxc-readthrough | identical | 1 | 1 | 1 | none | 0 / no fmt step (formatter findings 0 / 0) | 15.6 / 3.8 | 43.2 / 15.2 | 695 / 2613 |
| spf13/viper | 30557 | v2 | 33 | vxc-migrate | identical | 1 | 1 | 1 | none | 0 / 0 | 15.6 / 3.6 | 43.2 / 13.1 | 695 / 2372 |
| helm/helm | 30505 | v2 | 559 | vxc-readthrough | different | 0 | 5 | 64 | extra-finding 64, missing-finding 5 | 0 / no fmt step (formatter findings 0 / 0) | 59.7 / 9.6 | 676.6 / 96.7 | 4121 / 1828 |
| helm/helm | 30505 | v2 | 559 | vxc-migrate | different | 0 | 5 | 64 | extra-finding 64, missing-finding 5 | 0 / 0 | 59.7 / 7.2 | 676.6 / 69.0 | 4121 / 2597 |
| XIU2/CloudflareSpeedTest | 30306 | none | 8 | vxc-readthrough | different | 0 | 29 | 206 | extra-finding 206, missing-finding 29 | 2 / no fmt step (formatter findings 0 / 0) | 3.2 / 0.0 | 14.6 / 0.0 | 377 / 132 |
| XIU2/CloudflareSpeedTest | 30306 | none | 8 | vxc-migrate | different | 0 | 29 | 206 | extra-finding 206, missing-finding 29 | 2 / 2 | 3.2 / 0.0 | 14.6 / 0.0 | 377 / 132 |
| sipeed/picoclaw | 30176 | v2 | 868 | vxc-readthrough | different | 0 | 1 | 21 | extra-finding 21, missing-finding 1 | 1 / no fmt step (formatter findings 0 / 0) | 142.9 / 20.4 | 647.8 / 98.1 | 2722 / 2585 |
| sipeed/picoclaw | 30176 | v2 | 868 | vxc-migrate | different | 0 | 1 | 21 | missing-linter 1, extra-finding 21 | 1 / 1 | 142.9 / 26.1 | 647.8 / 57.9 | 2722 / 2799 |
| hashicorp/consul | 30127 | v2 | 2481 | vxc-readthrough | identical | 33 | 33 | 33 | none | 1 / no fmt step (formatter findings 1 / 1) | 199.1 / 31.0 | 1337.1 / 137.8 | 6597 / 2819 |
| hashicorp/consul | 30127 | v2 | 2481 | vxc-migrate | different | 33 | 33 | 134 | generated-file 101 | 1 / 1 | 199.1 / 16.7 | 1337.1 / 52.8 | 6597 / 2598 |
| micro-editor/micro | 29990 | none | 97 | vxc-readthrough | different | 0 | 254 | 818 | extra-finding 818, missing-finding 254 | 0 / no fmt step (formatter findings 0 / 0) | 13.1 / 0.0 | 44.7 / 0.1 | 1000 / 131 |
| micro-editor/micro | 29990 | none | 97 | vxc-migrate | different | 0 | 254 | 818 | extra-finding 818, missing-finding 254 | 0 / 0 | 13.1 / 0.0 | 44.7 / 0.1 | 1000 / 131 |
| goharbor/harbor | 29817 | v2 | 1617 | vxc-readthrough | different | 0 | 1 | 41 | extra-finding 41, missing-finding 1 | 0 / no fmt step (formatter findings 0 / 0) | 49.7 / 17.9 | 477.1 / 296.8 | 1534 / 3139 |
| goharbor/harbor | 29817 | v2 | 1617 | vxc-migrate | different | 0 | 1 | 41 | missing-linter 1, extra-finding 41 | 0 / 0 | 49.7 / 12.9 | 477.1 / 210.4 | 1534 / 2955 |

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

Commit `ccdfcea89903f5966d3f6b73631f1b37f907dbeb`, verdict **different**, 0 findings matched exactly.

Largest differences (class/linter: count):

- exit-code/exit: 1
- extra-finding/revive: 1

Samples:

- extra-finding: `promql/estimate.go:378:2` revive (vxc-migrate only): "time-naming: var histogramSampleWindowMin is of type time.Duration; don't use unit-specific suffix \"M...
- exit-code: lint exit 0 (golangci-lint) vs 1 (vxlint)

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
- exit-code: vxc-migrate failed: fmt exited 2 ; vxfmt migrate: exited 1 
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
- exit-code: vxc-migrate failed: fmt exited 2 ; vxfmt migrate: exited 1 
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
- exit-code: vxc-migrate failed: fmt exited 2 ; vxfmt migrate: exited 1 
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
- exit-code: vxc-readthrough failed: lint exited 3 ; Error: unknown linters: 'exportloopref', run 'golangci-lint help linters' to see the list of supported linters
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

## avelino/awesome-go, vxc-readthrough

Commit `f8e0300c4e039b76fdd19e7c388adb15fe72db3b`, verdict **different**, 0 findings matched exactly.

Largest differences (class/linter: count):

- extra-finding/doc-comment: 47
- missing-finding/errcheck: 7
- extra-finding/layout: 2
- extra-finding/depguard: 1
- extra-finding/forbidigo: 1
- missing-finding/staticcheck: 1

Samples:

- missing-finding: `main.go:658:23` errcheck (golangci only): "Error return value of `resp.Body.Close` is not checked"
- missing-finding: `main.go:727:23` errcheck (golangci only): "Error return value of `resp.Body.Close` is not checked"
- missing-finding: `maturity_test.go:63:26` errcheck (golangci only): "Error return value of `httpRes.Body.Close` is not checked"
- extra-finding: `main.go:13:2` depguard (vxc-readthrough only): "import 'log' is not allowed from list 'one-logger': use log/slog"
- extra-finding: `main.go:34:21` doc-comment (vxc-readthrough only): "trailing comment: delete it, or move it into the doc comment"
- extra-finding: `main.go:64:23` doc-comment (vxc-readthrough only): "trailing comment: delete it, or move it into the doc comment"

## avelino/awesome-go, vxc-migrate

Commit `f8e0300c4e039b76fdd19e7c388adb15fe72db3b`, verdict **different**, 0 findings matched exactly.

Largest differences (class/linter: count):

- extra-finding/doc-comment: 47
- missing-finding/errcheck: 7
- extra-finding/layout: 2
- extra-finding/depguard: 1
- extra-finding/forbidigo: 1
- missing-finding/staticcheck: 1

Samples:

- missing-finding: `main.go:658:23` errcheck (golangci only): "Error return value of `resp.Body.Close` is not checked"
- missing-finding: `main.go:727:23` errcheck (golangci only): "Error return value of `resp.Body.Close` is not checked"
- missing-finding: `maturity_test.go:63:26` errcheck (golangci only): "Error return value of `httpRes.Body.Close` is not checked"
- extra-finding: `main.go:13:2` depguard (vxc-migrate only): "import 'log' is not allowed from list 'one-logger': use log/slog"
- extra-finding: `main.go:34:21` doc-comment (vxc-migrate only): "trailing comment: delete it, or move it into the doc comment"
- extra-finding: `main.go:64:23` doc-comment (vxc-migrate only): "trailing comment: delete it, or move it into the doc comment"

## ollama/ollama, vxc-readthrough

Commit `d227b7e210b569e9e01c6b4b0c40748e73dcd01a`, verdict **identical**, 0 findings matched exactly.

## ollama/ollama, vxc-migrate

Commit `d227b7e210b569e9e01c6b4b0c40748e73dcd01a`, verdict **identical**, 0 findings matched exactly.

Configuration gaps reported by migrate:

- vxlint migrate: gofmt unsupported: formatter: vxc lint runs it natively through vxfmt; vxlint alone delegates it to golangci-lint
- vxlint migrate: gofumpt unsupported: formatter: delegated to golangci-lint, which reports unformatted files; vxfmt formats with it
- vxc.yml: no max-same-issues or max-issues-per-linter written: golangci-lint caps at 3 per message and 50 per linter unless the config sets them, vxlint does ...

## kubernetes/kubernetes, vxc-readthrough

Commit `ce9710e510979a14cdbe27f70fd695cf5a703db7`, verdict **different**, 0 findings matched exactly.

Largest differences (class/linter: count):

- extra-finding/doc-comment: 63316
- missing-finding/staticcheck: 4615
- extra-finding/forbidigo: 3347
- missing-finding/errcheck: 2254
- extra-finding/layout: 1115
- extra-finding/clock-seam: 731
- extra-finding/gochecknoinits: 229
- missing-finding/govet: 155

Samples:

- missing-finding: `build/pause/windows/wincat/wincat.go:46:18` errcheck (golangci only): "Error return value of `conn.Close` is not checked"
- missing-finding: `build/pause/windows/wincat/wincat.go:53:19` errcheck (golangci only): "Error return value of `os.Stdout.Close` is not checked"
- missing-finding: `build/pause/windows/wincat/wincat.go:54:18` errcheck (golangci only): "Error return value of `os.Stdin.Close` is not checked"
- extra-finding: `build/pause/windows/wincat/wincat.go:24:2` depguard (vxc-readthrough only): "import 'log' is not allowed from list 'one-logger': use log/slog"
- extra-finding: `cluster/gce/gci/apiserver_kms_test.go:198:4` doc-comment (vxc-readthrough only): "inline comment: delete it, or fold real knowledge into the doc comment of ...
- extra-finding: `cluster/gce/gci/audit_policy_test.go:37:1` gochecknoinits (vxc-readthrough only): "don't use `init` function"
- generated-file: `pkg/kubelet/apis/podresources/testing/mocks.go:21:9` layout (vxc-readthrough only): "folder pkg/ is outside the layout: use app/, cmd/, port/, core/, servic...
- generated-file: `pkg/kubelet/cm/testing/mocks.go:21:9` layout (vxc-readthrough only): "folder pkg/ is outside the layout: use app/, cmd/, port/, core/, service/, schema/, ap...
- generated-file: `pkg/kubelet/pluginmanager/pluginwatcher/example_plugin_apis/v1beta1/api.pb.go:38:9` layout (vxc-readthrough only): "folder pkg/ is outside the layout: use a...

## kubernetes/kubernetes, vxc-migrate

Commit `ce9710e510979a14cdbe27f70fd695cf5a703db7`, verdict **different**, 0 findings matched exactly.

Largest differences (class/linter: count):

- extra-finding/doc-comment: 63316
- missing-finding/staticcheck: 4615
- extra-finding/forbidigo: 3347
- missing-finding/errcheck: 2254
- extra-finding/layout: 1115
- extra-finding/clock-seam: 731
- extra-finding/gochecknoinits: 229
- missing-finding/govet: 155

Samples:

- missing-finding: `build/pause/windows/wincat/wincat.go:46:18` errcheck (golangci only): "Error return value of `conn.Close` is not checked"
- missing-finding: `build/pause/windows/wincat/wincat.go:53:19` errcheck (golangci only): "Error return value of `os.Stdout.Close` is not checked"
- missing-finding: `build/pause/windows/wincat/wincat.go:54:18` errcheck (golangci only): "Error return value of `os.Stdin.Close` is not checked"
- extra-finding: `build/pause/windows/wincat/wincat.go:24:2` depguard (vxc-migrate only): "import 'log' is not allowed from list 'one-logger': use log/slog"
- extra-finding: `cluster/gce/gci/apiserver_kms_test.go:198:4` doc-comment (vxc-migrate only): "inline comment: delete it, or fold real knowledge into the doc comment of an e...
- extra-finding: `cluster/gce/gci/audit_policy_test.go:37:1` gochecknoinits (vxc-migrate only): "don't use `init` function"
- generated-file: `pkg/kubelet/apis/podresources/testing/mocks.go:21:9` layout (vxc-migrate only): "folder pkg/ is outside the layout: use app/, cmd/, port/, core/, service/, ...
- generated-file: `pkg/kubelet/cm/testing/mocks.go:21:9` layout (vxc-migrate only): "folder pkg/ is outside the layout: use app/, cmd/, port/, core/, service/, schema/, api/ o...
- generated-file: `pkg/kubelet/pluginmanager/pluginwatcher/example_plugin_apis/v1beta1/api.pb.go:38:9` layout (vxc-migrate only): "folder pkg/ is outside the layout: use app/,...

## JuliusBrussee/caveman, vxc-readthrough

Commit `e74a11ccdb38b98d15c9f9545787c907dd15f0ab`, verdict **different**, 0 findings matched exactly.

Largest differences (class/linter: count):

- extra-finding/doc-comment: 7397
- missing-finding/errcheck: 568
- extra-finding/forbidigo: 446
- extra-finding/clock-seam: 119
- extra-finding/env-root: 79
- missing-finding/staticcheck: 59
- missing-finding/unused: 30
- extra-finding/layout: 25

Samples:

- missing-finding: `browse/cmd/caveman-browse/main.go:49:19` errcheck (golangci only): "Error return value of `store.Close` is not checked"
- missing-finding: `browse/cmd/caveman-browse/main.go:61:20` errcheck (golangci only): "Error return value of `driver.Close` is not checked"
- missing-finding: `browse/cmd/caveman-browse/main.go:65:21` errcheck (golangci only): "Error return value of `session.Close` is not checked"
- extra-finding: `browse/cdp.go:23:6` doc-comment (vxc-readthrough only): "exported CDPOptions has no doc comment"
- extra-finding: `browse/cdp.go:31:6` doc-comment (vxc-readthrough only): "exported CDPDriver has no doc comment"
- extra-finding: `browse/cdp.go:39:6` doc-comment (vxc-readthrough only): "exported NewCDPDriver has no doc comment"

## JuliusBrussee/caveman, vxc-migrate

Commit `e74a11ccdb38b98d15c9f9545787c907dd15f0ab`, verdict **different**, 0 findings matched exactly.

Largest differences (class/linter: count):

- extra-finding/doc-comment: 7397
- missing-finding/errcheck: 568
- extra-finding/forbidigo: 446
- extra-finding/clock-seam: 119
- extra-finding/env-root: 79
- missing-finding/staticcheck: 59
- missing-finding/unused: 30
- extra-finding/layout: 25

Samples:

- missing-finding: `browse/cmd/caveman-browse/main.go:49:19` errcheck (golangci only): "Error return value of `store.Close` is not checked"
- missing-finding: `browse/cmd/caveman-browse/main.go:61:20` errcheck (golangci only): "Error return value of `driver.Close` is not checked"
- missing-finding: `browse/cmd/caveman-browse/main.go:65:21` errcheck (golangci only): "Error return value of `session.Close` is not checked"
- extra-finding: `browse/cdp.go:23:6` doc-comment (vxc-migrate only): "exported CDPOptions has no doc comment"
- extra-finding: `browse/cdp.go:31:6` doc-comment (vxc-migrate only): "exported CDPDriver has no doc comment"
- extra-finding: `browse/cdp.go:39:6` doc-comment (vxc-migrate only): "exported NewCDPDriver has no doc comment"

## fatedier/frp, vxc-readthrough

Commit `a2c975efb5e55102068065d61cfc17ffe34e939d`, verdict **different**, 0 findings matched exactly.

Largest differences (class/linter: count):

- extra-finding/modernize: 2
- extra-finding/staticcheck: 1
- formatter/gofumpt: 1
- missing-finding/typecheck: 1

Samples:

- missing-finding: `web/frps/embed.go:11:12` typecheck (golangci only): "pattern dist: no matching files found"
- extra-finding: `client/service.go:277:14` staticcheck (vxc-readthrough only): "SA4023(related information): the lhs of the comparison is the 1st return value of this functi...
- extra-finding: `pkg/config/load.go:222:5` modernize (vxc-readthrough only): "errorsastype: errors.As can be simplified using AsType[*toml.DecodeError]"
- extra-finding: `pkg/config/load.go:227:5` modernize (vxc-readthrough only): "errorsastype: errors.As can be simplified using AsType[*toml.StrictMissingError]"
- formatter: `pkg/config/v1/validation/proxy.go:265:1` gofumpt (vxc-readthrough only): "File is not properly formatted"

## fatedier/frp, vxc-migrate

Commit `a2c975efb5e55102068065d61cfc17ffe34e939d`, verdict **different**, 0 findings matched exactly.

Largest differences (class/linter: count):

- extra-finding/modernize: 2
- extra-finding/staticcheck: 1
- missing-linter/typecheck: 1

Samples:

- missing-linter: `web/frps/embed.go:11:12` typecheck (golangci only): "pattern dist: no matching files found"
- extra-finding: `client/service.go:277:14` staticcheck (vxc-migrate only): "SA4023(related information): the lhs of the comparison is the 1st return value of this function c...
- extra-finding: `pkg/config/load.go:222:5` modernize (vxc-migrate only): "errorsastype: errors.As can be simplified using AsType[*toml.DecodeError]"
- extra-finding: `pkg/config/load.go:227:5` modernize (vxc-migrate only): "errorsastype: errors.As can be simplified using AsType[*toml.StrictMissingError]"

Configuration gaps reported by migrate:

- vxlint migrate: gci unsupported: formatter: delegated to golangci-lint, which reports unformatted files; vxfmt formats with it
- vxlint migrate: gofumpt unsupported: formatter: delegated to golangci-lint, which reports unformatted files; vxfmt formats with it
- vxlint migrate: goimports unsupported: formatter: vxc lint runs it natively through vxfmt; vxlint alone delegates it to golangci-lint
- vxlint migrate: formatters.exclusions.generated unsupported: golangci-lint run does not apply it; vxfmt reads it for formatting
- vxlint migrate: exclusions.generated unsupported: a .vxlint.yml has no such key: vxlint's own rules skip the files with go/ast's generated marker and the typ...

## infiniflow/ragflow, vxc-readthrough

Commit `70ed4c95d7eb4af7d893da7d340a4a02550a3b50`, verdict **different**, 0 findings matched exactly.

Largest differences (class/linter: count):

- extra-finding/doc-comment: 36397
- extra-finding/forbidigo: 2801
- extra-finding/clock-seam: 555
- extra-finding/depguard: 331
- extra-finding/env-root: 79
- extra-finding/gochecknoinits: 75
- extra-finding/layout: 15
- missing-finding/typecheck: 1

Samples:

- missing-finding: `internal/deepdoc/parser/office/engine_cgo.go:23:14` typecheck (golangci only): "could not import github.com/yfedoseev/office_oxide/go (-: # github.com/yfedo...
- extra-finding: `cmd/args_test.go:41:3` doc-comment (vxc-readthrough only): "inline comment: delete it, or fold real knowledge into the doc comment of an exported symbol"
- extra-finding: `cmd/desktop_backends_stub.go:27:1` doc-comment (vxc-readthrough only): "doc comment on unexported startDesktopBackends: delete it, the name and the test car...
- extra-finding: `cmd/desktop_ui_stub.go:28:1` doc-comment (vxc-readthrough only): "doc comment on unexported startUIServer: delete it, the name and the test carry the intent"

## infiniflow/ragflow, vxc-migrate

Commit `70ed4c95d7eb4af7d893da7d340a4a02550a3b50`, verdict **different**, 0 findings matched exactly.

Largest differences (class/linter: count):

- extra-finding/doc-comment: 36397
- extra-finding/forbidigo: 2801
- extra-finding/clock-seam: 555
- extra-finding/depguard: 331
- extra-finding/env-root: 79
- extra-finding/gochecknoinits: 75
- extra-finding/layout: 15
- formatter/fmt: 5

Samples:

- missing-finding: `internal/deepdoc/parser/office/engine_cgo.go:23:14` typecheck (golangci only): "could not import github.com/yfedoseev/office_oxide/go (-: # github.com/yfedo...
- extra-finding: `cmd/args_test.go:41:3` doc-comment (vxc-migrate only): "inline comment: delete it, or fold real knowledge into the doc comment of an exported symbol"
- extra-finding: `cmd/desktop_backends_stub.go:27:1` doc-comment (vxc-migrate only): "doc comment on unexported startDesktopBackends: delete it, the name and the test carry t...
- extra-finding: `cmd/desktop_ui_stub.go:28:1` doc-comment (vxc-migrate only): "doc comment on unexported startUIServer: delete it, the name and the test carry the intent"
- formatter: `internal/cli/admin_parser.go`: vxfmt changes it, golangci-lint fmt does not
- formatter: `internal/service/chat_pipeline.go`: vxfmt changes it, golangci-lint fmt does not
- formatter: `internal/service/chat_pipeline_test.go`: vxfmt changes it, golangci-lint fmt does not

## syncthing/syncthing, vxc-readthrough

Commit `1107b3cd11dbe267a8b80bbe1f89fb86a070b5c3`, verdict **different**, 1 findings matched exactly.

Largest differences (class/linter: count):

- extra-finding/typecheck: 2

Samples:

- extra-finding: `cmd/infra/strelaypoolsrv/main.go:1:0` typecheck (vxc-readthrough only): ": # github.com/syncthing/syncthing/cmd/infra/strelaypoolsrv [github.com/syncthing/s...
- extra-finding: `lib/api/api.go:1:0` typecheck (vxc-readthrough only): ": # github.com/syncthing/syncthing/lib/api [github.com/syncthing/syncthing/lib/api.test]\nlib/api/api...

## syncthing/syncthing, vxc-migrate

Commit `1107b3cd11dbe267a8b80bbe1f89fb86a070b5c3`, verdict **different**, 1 findings matched exactly.

Largest differences (class/linter: count):

- extra-finding/typecheck: 2

Samples:

- extra-finding: `cmd/infra/strelaypoolsrv/main.go:1:0` typecheck (vxc-migrate only): ": # github.com/syncthing/syncthing/cmd/infra/strelaypoolsrv [github.com/syncthing/synct...
- extra-finding: `lib/api/api.go:1:0` typecheck (vxc-migrate only): ": # github.com/syncthing/syncthing/lib/api [github.com/syncthing/syncthing/lib/api.test]\nlib/api/api_sta...

Configuration gaps reported by migrate:

- vxlint migrate: gofumpt unsupported: formatter: delegated to golangci-lint, which reports unformatted files; vxfmt formats with it
- vxlint migrate: (every other linter) unsupported: enable-all or default all turns on linters vxlint does not have
- vxlint migrate: formatters.exclusions.generated unsupported: golangci-lint run does not apply it; vxfmt reads it for formatting
- vxlint migrate: exclusions.generated unsupported: a .vxlint.yml has no such key: vxlint's own rules skip the files with go/ast's generated marker and the typ...
- vxc.yml: no max-same-issues or max-issues-per-linter written: golangci-lint caps at 3 per message and 50 per linter unless the config sets them, vxlint does ...

## gohugoio/hugo, vxc-readthrough

Commit `37e1b7712ce641ca1e12d381be302a3ba4cb7cc6`, verdict **different**, 0 findings matched exactly.

Largest differences (class/linter: count):

- extra-finding/doc-comment: 7444
- missing-finding/errcheck: 566
- missing-finding/staticcheck: 410
- extra-finding/forbidigo: 226
- extra-finding/gochecknoinits: 61
- extra-finding/clock-seam: 45
- extra-finding/layout: 41
- extra-finding/env-root: 27

Samples:

- missing-finding: `cache/dynacache/dynacache.go:151:12` errcheck (golangci only): "Error return value of `g.Enqueue` is not checked"
- missing-finding: `cache/dynacache/dynacache.go:154:8` errcheck (golangci only): "Error return value of `g.Wait` is not checked"
- missing-finding: `cache/dynacache/dynacache.go:169:12` errcheck (golangci only): "Error return value of `g.Enqueue` is not checked"
- extra-finding: `cache/dynacache/dynacache.go:44:6` doc-comment (vxc-readthrough only): "exported KeyIdentity has no doc comment"
- extra-finding: `cache/dynacache/dynacache.go:139:38` forbidigo (vxc-readthrough only): "use of `context.Background` forbidden because \"inherit the caller context\""
- extra-finding: `cache/dynacache/dynacache.go:160:38` forbidigo (vxc-readthrough only): "use of `context.Background` forbidden because \"inherit the caller context\""

## gohugoio/hugo, vxc-migrate

Commit `37e1b7712ce641ca1e12d381be302a3ba4cb7cc6`, verdict **different**, 0 findings matched exactly.

Largest differences (class/linter: count):

- extra-finding/doc-comment: 7444
- missing-finding/errcheck: 566
- missing-finding/staticcheck: 410
- extra-finding/forbidigo: 226
- extra-finding/gochecknoinits: 61
- extra-finding/clock-seam: 45
- extra-finding/layout: 41
- extra-finding/env-root: 27

Samples:

- missing-finding: `cache/dynacache/dynacache.go:151:12` errcheck (golangci only): "Error return value of `g.Enqueue` is not checked"
- missing-finding: `cache/dynacache/dynacache.go:154:8` errcheck (golangci only): "Error return value of `g.Wait` is not checked"
- missing-finding: `cache/dynacache/dynacache.go:169:12` errcheck (golangci only): "Error return value of `g.Enqueue` is not checked"
- extra-finding: `cache/dynacache/dynacache.go:44:6` doc-comment (vxc-migrate only): "exported KeyIdentity has no doc comment"
- extra-finding: `cache/dynacache/dynacache.go:139:38` forbidigo (vxc-migrate only): "use of `context.Background` forbidden because \"inherit the caller context\""
- extra-finding: `cache/dynacache/dynacache.go:160:38` forbidigo (vxc-migrate only): "use of `context.Background` forbidden because \"inherit the caller context\""

## gin-gonic/gin, vxc-readthrough

Commit `0f09c3a9b4626d9fe9979cf4d0521d6ae32ab646`, verdict **identical**, 9 findings matched exactly.

## gin-gonic/gin, vxc-migrate

Commit `0f09c3a9b4626d9fe9979cf4d0521d6ae32ab646`, verdict **identical**, 9 findings matched exactly.

Configuration gaps reported by migrate:

- vxlint migrate: gofmt unsupported: formatter: vxc lint runs it natively through vxfmt; vxlint alone delegates it to golangci-lint
- vxlint migrate: gofumpt unsupported: formatter: delegated to golangci-lint, which reports unformatted files; vxfmt formats with it
- vxlint migrate: goimports unsupported: formatter: vxc lint runs it natively through vxfmt; vxlint alone delegates it to golangci-lint
- vxlint migrate: formatters.exclusions.generated unsupported: golangci-lint run does not apply it; vxfmt reads it for formatting
- vxlint migrate: exclusions.generated unsupported: a .vxlint.yml has no such key: vxlint's own rules skip the files with go/ast's generated marker and the typ...
- vxc.yml: no max-same-issues or max-issues-per-linter written: golangci-lint caps at 3 per message and 50 per linter unless the config sets them, vxlint does ...
- golangci-lint run reports 1 unformatted files as findings; with vxc.yml the formatters move to fmt: and vxlint reports none (the fmt comparison covers them)

## junegunn/fzf, vxc-readthrough

Commit `ed173e71e44b2a5fa6264ecf232a153dee6994d0`, verdict **different**, 0 findings matched exactly.

Largest differences (class/linter: count):

- extra-finding/doc-comment: 2169
- missing-finding/errcheck: 104
- missing-finding/staticcheck: 22
- extra-finding/clock-seam: 21
- extra-finding/env-root: 20
- extra-finding/forbidigo: 18
- extra-finding/gochecknoinits: 8
- missing-finding/unused: 6

Samples:

- missing-finding: `main.go:103:18` errcheck (golangci only): "Error return value of `os.Remove` is not checked"
- missing-finding: `src/algo/indexbyte2_amd64.go:5:5` unused (golangci only): "var _useAVX2 is unused"
- missing-finding: `src/ansi_test.go:510:26` staticcheck (golangci only): "SA4016: 1<<24 \| 0<<16 \| 255<<8 \| 0 always equals 1<<24 \| 0<<16 \| 255<<8"
- extra-finding: `src/algo/algo.go:3:1` doc-comment (vxc-readthrough only): "inline comment: delete it, or fold real knowledge into the doc comment of an exported symbol"
- extra-finding: `src/algo/algo.go:91:5` doc-comment (vxc-readthrough only): "exported DEBUG has no doc comment"
- extra-finding: `src/algo/algo.go:117:2` doc-comment (vxc-readthrough only): "doc comment on unexported bonusBoundary: delete it, the name and the test carry the intent"

## junegunn/fzf, vxc-migrate

Commit `ed173e71e44b2a5fa6264ecf232a153dee6994d0`, verdict **different**, 0 findings matched exactly.

Largest differences (class/linter: count):

- extra-finding/doc-comment: 2169
- missing-finding/errcheck: 104
- missing-finding/staticcheck: 22
- extra-finding/clock-seam: 21
- extra-finding/env-root: 20
- extra-finding/forbidigo: 18
- extra-finding/gochecknoinits: 8
- missing-finding/unused: 6

Samples:

- missing-finding: `main.go:103:18` errcheck (golangci only): "Error return value of `os.Remove` is not checked"
- missing-finding: `src/algo/indexbyte2_amd64.go:5:5` unused (golangci only): "var _useAVX2 is unused"
- missing-finding: `src/ansi_test.go:510:26` staticcheck (golangci only): "SA4016: 1<<24 \| 0<<16 \| 255<<8 \| 0 always equals 1<<24 \| 0<<16 \| 255<<8"
- extra-finding: `src/algo/algo.go:3:1` doc-comment (vxc-migrate only): "inline comment: delete it, or fold real knowledge into the doc comment of an exported symbol"
- extra-finding: `src/algo/algo.go:91:5` doc-comment (vxc-migrate only): "exported DEBUG has no doc comment"
- extra-finding: `src/algo/algo.go:117:2` doc-comment (vxc-migrate only): "doc comment on unexported bonusBoundary: delete it, the name and the test carry the intent"

## jesseduffield/lazygit, vxc-readthrough

Commit `10f045b8f93232a03e8522f924e65681b0b210d8`, verdict **identical**, 0 findings matched exactly.

## jesseduffield/lazygit, vxc-migrate

Commit `10f045b8f93232a03e8522f924e65681b0b210d8`, verdict **identical**, 0 findings matched exactly.

Configuration gaps reported by migrate:

- vxlint migrate: goimports unsupported: formatter: vxc lint runs it natively through vxfmt; vxlint alone delegates it to golangci-lint
- vxlint migrate: formatters.exclusions.generated unsupported: golangci-lint run does not apply it; vxfmt reads it for formatting
- vxlint migrate: exclusions.generated unsupported: a .vxlint.yml has no such key: vxlint's own rules skip the files with go/ast's generated marker and the typ...

## netdata/netdata, vxc-readthrough

Commit `071786b5b91181bcd2ea2f0063fe2f7ff963af19`, verdict **different**, 0 findings matched exactly.

Largest differences (class/linter: count):

- extra-finding/doc-comment: 19227
- extra-finding/forbidigo: 5926
- extra-finding/clock-seam: 376
- extra-finding/gochecknoinits: 166
- extra-finding/env-root: 52
- extra-finding/layout: 51
- extra-finding/depguard: 48
- missing-finding/typecheck: 1

Samples:

- missing-finding: `plugin/ibm.d/pkg/odbcbridge/sqldriver.go:1:0` typecheck (golangci only): ": # github.com/netdata/netdata/go/plugins/plugin/ibm.d/pkg/odbcbridge\nbridge.c:2:...
- extra-finding: `cmd/demplugin/main.go:34:1` gochecknoinits (vxc-readthrough only): "don't use `init` function"
- extra-finding: `cmd/demplugin/main.go:126:2` doc-comment (vxc-readthrough only): "inline comment: delete it, or fold real knowledge into the doc comment of an exported symbol"
- extra-finding: `cmd/demplugin/main.go:133:2` doc-comment (vxc-readthrough only): "inline comment: delete it, or fold real knowledge into the doc comment of an exported symbol"

## netdata/netdata, vxc-migrate

Commit `071786b5b91181bcd2ea2f0063fe2f7ff963af19`, verdict **different**, 0 findings matched exactly.

Largest differences (class/linter: count):

- extra-finding/doc-comment: 19227
- extra-finding/forbidigo: 5926
- extra-finding/clock-seam: 376
- extra-finding/gochecknoinits: 166
- extra-finding/env-root: 52
- extra-finding/layout: 51
- extra-finding/depguard: 48
- formatter/fmt: 3

Samples:

- missing-finding: `plugin/ibm.d/pkg/odbcbridge/sqldriver.go:1:0` typecheck (golangci only): ": # github.com/netdata/netdata/go/plugins/plugin/ibm.d/pkg/odbcbridge\nbridge.c:2:...
- extra-finding: `cmd/demplugin/main.go:34:1` gochecknoinits (vxc-migrate only): "don't use `init` function"
- extra-finding: `cmd/demplugin/main.go:126:2` doc-comment (vxc-migrate only): "inline comment: delete it, or fold real knowledge into the doc comment of an exported symbol"
- extra-finding: `cmd/demplugin/main.go:133:2` doc-comment (vxc-migrate only): "inline comment: delete it, or fold real knowledge into the doc comment of an exported symbol"
- formatter: `plugin/agent/jobmgr/joboutput/host_publication_test.go`: vxfmt changes it, golangci-lint fmt does not
- formatter: `plugin/go.d/collector/snmp/ddsnmp/ddprofiledefinition/metrics_validation_test.go`: vxfmt changes it, golangci-lint fmt does not
- formatter: `plugin/scripts.d/collector/nagios/vnode_snapshot_test.go`: vxfmt changes it, golangci-lint fmt does not

## caddyserver/caddy, vxc-readthrough

Commit `679806f92d49e5b494200f2e90a93f228203a418`, verdict **identical**, 0 findings matched exactly.

## caddyserver/caddy, vxc-migrate

Commit `679806f92d49e5b494200f2e90a93f228203a418`, verdict **identical**, 0 findings matched exactly.

Configuration gaps reported by migrate:

- vxlint migrate: gci unsupported: formatter: delegated to golangci-lint, which reports unformatted files; vxfmt formats with it
- vxlint migrate: gofmt unsupported: formatter: vxc lint runs it natively through vxfmt; vxlint alone delegates it to golangci-lint
- vxlint migrate: gofumpt unsupported: formatter: delegated to golangci-lint, which reports unformatted files; vxfmt formats with it
- vxlint migrate: goimports unsupported: formatter: vxc lint runs it natively through vxfmt; vxlint alone delegates it to golangci-lint
- vxlint migrate: zerologlint unsupported: keep running golangci-lint for it
- vxlint migrate: formatters.exclusions.generated unsupported: golangci-lint run does not apply it; vxfmt reads it for formatting
- vxlint migrate: exclusions.generated unsupported: a .vxlint.yml has no such key: vxlint's own rules skip the files with go/ast's generated marker and the typ...
- vxc.yml: no max-same-issues or max-issues-per-linter written: golangci-lint caps at 3 per message and 50 per linter unless the config sets them, vxlint does ...

## nektos/act, vxc-readthrough

Commit `9ae6f10002ba61c3af7112d2a2df1458e22d872a`, verdict **different**, 3 findings matched exactly.

Largest differences (class/linter: count):

- extra-finding/contextcheck: 7

Samples:

- extra-finding: `pkg/artifacts/server.go:612:5` contextcheck (vxc-readthrough only): "Function `Serve$1->ListenAndServe->Serve` should pass the context parameter"
- extra-finding: `pkg/common/git/git.go:355:17` contextcheck (vxc-readthrough only): "Function `Fetch` should pass the context parameter"
- extra-finding: `pkg/common/git/git.go:410:23` contextcheck (vxc-readthrough only): "Function `Checkout->ResetSparsely->containsUnstagedChanges->diffStagingWithWorktree->Dif...

## nektos/act, vxc-migrate

Commit `9ae6f10002ba61c3af7112d2a2df1458e22d872a`, verdict **different**, 3 findings matched exactly.

Largest differences (class/linter: count):

- generated-file/staticcheck: 11
- extra-finding/contextcheck: 7
- generated-file/gocyclo: 1

Samples:

- generated-file: `pkg/artifacts/artifact.pb.go:902:1` gocyclo (vxc-migrate only): "cyclomatic complexity 36 of func `file_artifact_proto_init` is high (> 20)"
- generated-file: `pkg/artifacts/artifact.pb.go:907:3` staticcheck (vxc-migrate only): "SA1019: (google.golang.org/protobuf/runtime/protoimpl.MessageInfo).Exporter is deprecat...
- generated-file: `pkg/artifacts/artifact.pb.go:919:3` staticcheck (vxc-migrate only): "SA1019: (google.golang.org/protobuf/runtime/protoimpl.MessageInfo).Exporter is deprecat...
- extra-finding: `pkg/artifacts/server.go:612:5` contextcheck (vxc-migrate only): "Function `Serve$1->ListenAndServe->Serve` should pass the context parameter"
- extra-finding: `pkg/common/git/git.go:355:17` contextcheck (vxc-migrate only): "Function `Fetch` should pass the context parameter"
- extra-finding: `pkg/common/git/git.go:410:23` contextcheck (vxc-migrate only): "Function `Checkout->ResetSparsely->containsUnstagedChanges->diffStagingWithWorktree->DiffTre...

Configuration gaps reported by migrate:

- vxlint migrate: goimports unsupported: formatter: vxc lint runs it natively through vxfmt; vxlint alone delegates it to golangci-lint
- vxlint migrate: formatters.exclusions.generated unsupported: golangci-lint run does not apply it; vxfmt reads it for formatting
- vxlint migrate: exclusions.generated unsupported: a .vxlint.yml has no such key: vxlint's own rules skip the files with go/ast's generated marker and the typ...

## moby/moby, vxc-readthrough

Commit `645f1c4c50c2d98934d5b099d65811f0f0e71129`, verdict **different**, 0 findings matched exactly.

Largest differences (class/linter: count):

- extra-finding/forbidigo: 13
- exit-code/exit: 1

Samples:

- extra-finding: `daemon/libnetwork/nlwrap/nlwrap_linux.go:144:16` forbidigo (vxc-readthrough only): "use of `nlh.Handle.AddrList` forbidden because \"Use internal nlwrap pac...
- extra-finding: `daemon/libnetwork/nlwrap/nlwrap_linux.go:153:16` forbidigo (vxc-readthrough only): "use of `netlink.AddrList` forbidden because \"Use internal nlwrap packag...
- extra-finding: `daemon/libnetwork/nlwrap/nlwrap_linux.go:166:18` forbidigo (vxc-readthrough only): "use of `nlh.Handle.ConntrackDeleteFilters` forbidden because \"Use inter...
- exit-code: lint exit 0 (golangci-lint) vs 1 (vxlint)

## moby/moby, vxc-migrate

Commit `645f1c4c50c2d98934d5b099d65811f0f0e71129`, verdict **different**, 0 findings matched exactly.

Largest differences (class/linter: count):

- generated-file/perfsprint: 64
- generated-file/gocritic: 33
- generated-file/godoclint: 16
- generated-file/nakedret: 16
- extra-finding/forbidigo: 13
- generated-file/unconvert: 10
- exit-code/exit: 1

Samples:

- generated-file: `daemon/cluster/convert/netextra/extra.pb.go:291:40` unconvert (vxc-migrate only): "unnecessary conversion"
- generated-file: `daemon/cluster/convert/netextra/extra.pb.go:296:40` unconvert (vxc-migrate only): "unnecessary conversion"
- generated-file: `daemon/cluster/convert/netextra/extra.pb.go:359:27` unconvert (vxc-migrate only): "unnecessary conversion"
- extra-finding: `daemon/libnetwork/nlwrap/nlwrap_linux.go:144:16` forbidigo (vxc-migrate only): "use of `nlh.Handle.AddrList` forbidden because \"Use internal nlwrap package...
- extra-finding: `daemon/libnetwork/nlwrap/nlwrap_linux.go:153:16` forbidigo (vxc-migrate only): "use of `netlink.AddrList` forbidden because \"Use internal nlwrap package fo...
- extra-finding: `daemon/libnetwork/nlwrap/nlwrap_linux.go:166:18` forbidigo (vxc-migrate only): "use of `nlh.Handle.ConntrackDeleteFilters` forbidden because \"Use internal ...
- exit-code: lint exit 0 (golangci-lint) vs 1 (vxlint)

Configuration gaps reported by migrate:

- vxlint migrate: gofmt unsupported: formatter: vxc lint runs it natively through vxfmt; vxlint alone delegates it to golangci-lint
- vxlint migrate: goimports unsupported: formatter: vxc lint runs it natively through vxfmt; vxlint alone delegates it to golangci-lint

## traefik/traefik, vxc-readthrough

Commit `8fcaa7cda47c139b76e02ab3d115c168d093ac04`, verdict **identical**, 4 findings matched exactly.

## traefik/traefik, vxc-migrate

Commit `8fcaa7cda47c139b76e02ab3d115c168d093ac04`, verdict **different**, 4 findings matched exactly.

Largest differences (class/linter: count):

- generated-file/modernize: 16
- generated-file/inamedparam: 3
- generated-file/tagalign: 3
- generated-file/godoclint: 2
- generated-file/funlen: 1

Samples:

- generated-file: `integration/helloworld/helloworld.pb.go:44:1` godoclint (vxc-migrate only): "godoc should start with symbol name (\"HelloRequest\")"
- generated-file: `integration/helloworld/helloworld.pb.go:46:14` tagalign (vxc-migrate only): "tag is not aligned , should be: json:\"name,omitempty\" protobuf:\"bytes,1,opt,...
- generated-file: `integration/helloworld/helloworld.pb.go:61:1` godoclint (vxc-migrate only): "godoc should start with symbol name (\"HelloReply\")"

Configuration gaps reported by migrate:

- vxlint migrate: gci unsupported: formatter: delegated to golangci-lint, which reports unformatted files; vxfmt formats with it
- vxlint migrate: gofumpt unsupported: formatter: delegated to golangci-lint, which reports unformatted files; vxfmt formats with it
- vxlint migrate: (every other linter) unsupported: enable-all or default all turns on linters vxlint does not have
- vxlint migrate: formatters.exclusions.generated unsupported: golangci-lint run does not apply it; vxfmt reads it for formatting
- vxlint migrate: exclusions.generated unsupported: a .vxlint.yml has no such key: vxlint's own rules skip the files with go/ast's generated marker and the typ...

## usememos/memos, vxc-readthrough

Commit `08e22da2ebbf6c2dd4d9e8666dc5fc5973bcea8d`, verdict **identical**, 0 findings matched exactly.

## usememos/memos, vxc-migrate

Commit `08e22da2ebbf6c2dd4d9e8666dc5fc5973bcea8d`, verdict **different**, 0 findings matched exactly.

Largest differences (class/linter: count):

- generated-file/godot: 16
- exit-code/exit: 1

Samples:

- generated-file: `proto/gen/api/ai_service.pb.gw.go:28:1` godot (vxc-migrate only): "Comment should end in a period"
- generated-file: `proto/gen/api/ai_service_grpc.pb.go:229:1` godot (vxc-migrate only): "Comment should end in a period"
- generated-file: `proto/gen/api/attachment_service.pb.gw.go:27:1` godot (vxc-migrate only): "Comment should end in a period"
- exit-code: lint exit 0 (golangci-lint) vs 1 (vxlint)

Configuration gaps reported by migrate:

- vxlint migrate: goimports unsupported: formatter: vxc lint runs it natively through vxfmt; vxlint alone delegates it to golangci-lint
- vxc.yml: no max-same-issues or max-issues-per-linter written: golangci-lint caps at 3 per message and 50 per linter unless the config sets them, vxlint does ...

## FiloSottile/mkcert, vxc-readthrough

Commit `1c1dc4ed27ed5936046b6398d39cab4d657a2d8e`, verdict **different**, 0 findings matched exactly.

Largest differences (class/linter: count):

- extra-finding/doc-comment: 27
- missing-finding/govet: 11
- missing-finding/staticcheck: 5
- extra-finding/depguard: 4
- extra-finding/gochecknoinits: 4
- missing-finding/errcheck: 2

Samples:

- missing-finding: `cert.go:116:26` govet (golangci only): "inline: cannot inline call to ioutil.WriteFile (declared using go1.27.0) into a file using go1.18"
- missing-finding: `cert.go:119:26` govet (golangci only): "inline: cannot inline call to ioutil.WriteFile (declared using go1.27.0) into a file using go1.18"
- missing-finding: `cert.go:121:26` govet (golangci only): "inline: cannot inline call to ioutil.WriteFile (declared using go1.27.0) into a file using go1.18"
- extra-finding: `cert.go:19:2` depguard (vxc-readthrough only): "import 'log' is not allowed from list 'one-logger': use log/slog"
- extra-finding: `cert.go:37:1` gochecknoinits (vxc-readthrough only): "don't use `init` function"
- extra-finding: `cert.go:59:2` doc-comment (vxc-readthrough only): "inline comment: delete it, or fold real knowledge into the doc comment of an exported symbol"

## FiloSottile/mkcert, vxc-migrate

Commit `1c1dc4ed27ed5936046b6398d39cab4d657a2d8e`, verdict **different**, 0 findings matched exactly.

Largest differences (class/linter: count):

- extra-finding/doc-comment: 27
- missing-finding/govet: 11
- missing-finding/staticcheck: 5
- extra-finding/depguard: 4
- extra-finding/gochecknoinits: 4
- missing-finding/errcheck: 2

Samples:

- missing-finding: `cert.go:116:26` govet (golangci only): "inline: cannot inline call to ioutil.WriteFile (declared using go1.27.0) into a file using go1.18"
- missing-finding: `cert.go:119:26` govet (golangci only): "inline: cannot inline call to ioutil.WriteFile (declared using go1.27.0) into a file using go1.18"
- missing-finding: `cert.go:121:26` govet (golangci only): "inline: cannot inline call to ioutil.WriteFile (declared using go1.27.0) into a file using go1.18"
- extra-finding: `cert.go:19:2` depguard (vxc-migrate only): "import 'log' is not allowed from list 'one-logger': use log/slog"
- extra-finding: `cert.go:37:1` gochecknoinits (vxc-migrate only): "don't use `init` function"
- extra-finding: `cert.go:59:2` doc-comment (vxc-migrate only): "inline comment: delete it, or fold real knowledge into the doc comment of an exported symbol"

## router-for-me/CLIProxyAPI, vxc-readthrough

Commit `dbe641f286a489ecb39e3c041c554371e6add864`, verdict **different**, 0 findings matched exactly.

Largest differences (class/linter: count):

- extra-finding/doc-comment: 14784
- extra-finding/forbidigo: 9532
- missing-finding/staticcheck: 956
- extra-finding/clock-seam: 536
- extra-finding/depguard: 339
- missing-finding/unused: 233
- missing-finding/errcheck: 180
- missing-finding/govet: 145

Samples:

- missing-finding: `cmd/fetch_copilot_models/main.go:99:17` errcheck (golangci only): "Error return value of `os.Remove` is not checked"
- missing-finding: `cmd/fetch_copilot_models/main.go:125:15` staticcheck (golangci only): "ST1005: error strings should not be capitalized"
- missing-finding: `cmd/fetch_copilot_models/main_test.go:52:42` staticcheck (golangci only): "SA1029: should not use built-in type string as key for value; define your own typ...
- extra-finding: `cmd/fetch_antigravity_models/main.go:1:1` doc-comment (vxc-readthrough only): "doc comment has 14 lines, the limit is 2"
- extra-finding: `cmd/fetch_antigravity_models/main.go:48:1` gochecknoinits (vxc-readthrough only): "don't use `init` function"
- extra-finding: `cmd/fetch_antigravity_models/main.go:53:1` doc-comment (vxc-readthrough only): "doc comment on unexported modelOutput: delete it, the name and the test carr...

## router-for-me/CLIProxyAPI, vxc-migrate

Commit `dbe641f286a489ecb39e3c041c554371e6add864`, verdict **different**, 0 findings matched exactly.

Largest differences (class/linter: count):

- extra-finding/doc-comment: 14784
- extra-finding/forbidigo: 9532
- missing-finding/staticcheck: 956
- extra-finding/clock-seam: 536
- extra-finding/depguard: 339
- missing-finding/unused: 233
- missing-finding/errcheck: 180
- missing-finding/govet: 145

Samples:

- missing-finding: `cmd/fetch_copilot_models/main.go:99:17` errcheck (golangci only): "Error return value of `os.Remove` is not checked"
- missing-finding: `cmd/fetch_copilot_models/main.go:125:15` staticcheck (golangci only): "ST1005: error strings should not be capitalized"
- missing-finding: `cmd/fetch_copilot_models/main_test.go:52:42` staticcheck (golangci only): "SA1029: should not use built-in type string as key for value; define your own typ...
- extra-finding: `cmd/fetch_antigravity_models/main.go:1:1` doc-comment (vxc-migrate only): "doc comment has 14 lines, the limit is 2"
- extra-finding: `cmd/fetch_antigravity_models/main.go:48:1` gochecknoinits (vxc-migrate only): "don't use `init` function"
- extra-finding: `cmd/fetch_antigravity_models/main.go:53:1` doc-comment (vxc-migrate only): "doc comment on unexported modelOutput: delete it, the name and the test carry th...
- formatter: `internal/api/handlers/management/auth_files_quota_test.go`: vxfmt changes it, golangci-lint fmt does not
- formatter: `internal/api/server_test.go`: vxfmt changes it, golangci-lint fmt does not
- formatter: `internal/pluginhost/adapters_test.go`: vxfmt changes it, golangci-lint fmt does not

## go-gitea/gitea, vxc-readthrough

Commit `f9a13b6ce24900e0426f2dde8102704835eda987`, verdict **different**, 0 findings matched exactly.

Largest differences (class/linter: count):

- exit-code/exit: 1
- extra-finding/nolintlint: 1

Samples:

- extra-finding: `modules/process/command.go:46:57` nolintlint (vxc-readthrough only): "directive `//nolint:forbidigo // wrap it` is unused for linter \"forbidigo\""
- exit-code: lint exit 0 (golangci-lint) vs 1 (vxlint)

## go-gitea/gitea, vxc-migrate

Commit `f9a13b6ce24900e0426f2dde8102704835eda987`, verdict **different**, 0 findings matched exactly.

Largest differences (class/linter: count):

- generated-file/dupl: 23
- exit-code/exit: 1
- extra-finding/forbidigo: 1
- generated-file/modernize: 1

Samples:

- generated-file: `modules/charset/ambiguous_gen.go:22:0` dupl (vxc-migrate only): "22-22 lines are duplicate of `modules/charset/ambiguous_gen.go:23-23`"
- generated-file: `modules/charset/ambiguous_gen.go:23:0` dupl (vxc-migrate only): "23-23 lines are duplicate of `modules/charset/ambiguous_gen.go:22-22`"
- generated-file: `modules/charset/ambiguous_gen.go:412:0` dupl (vxc-migrate only): "412-437 lines are duplicate of `modules/charset/ambiguous_gen.go:566-591`"
- extra-finding: `modules/process/command.go:46:17` forbidigo (vxc-migrate only): "use of `exec.CommandContext` forbidden by pattern `^exec\\.CommandContext$`"
- exit-code: lint exit 0 (golangci-lint) vs 1 (vxlint)

Configuration gaps reported by migrate:

- vxlint migrate: gci unsupported: formatter: delegated to golangci-lint, which reports unformatted files; vxfmt formats with it
- vxlint migrate: gofumpt unsupported: formatter: delegated to golangci-lint, which reports unformatted files; vxfmt formats with it
- vxlint migrate: exhaustruct_v5 unsupported: keep running golangci-lint for it
- vxlint migrate: formatters.exclusions.generated unsupported: golangci-lint run does not apply it; vxfmt reads it for formatting
- vxlint migrate: exclusions.generated unsupported: a .vxlint.yml has no such key: vxlint's own rules skip the files with go/ast's generated marker and the typ...

## multica-ai/multica, vxc-readthrough

Commit `105434734b00f89c5aa8846c6d49a7f2134f5a9d`, verdict **different**, 0 findings matched exactly.

Largest differences (class/linter: count):

- extra-finding/doc-comment: 35467
- extra-finding/forbidigo: 7563
- missing-finding/errcheck: 3625
- extra-finding/clock-seam: 734
- missing-finding/staticcheck: 252
- extra-finding/env-root: 203
- extra-finding/gochecknoinits: 49
- extra-finding/layout: 25

Samples:

- missing-finding: `cmd/backfill_codex_usage_cache/integration_test.go:260:18` errcheck (golangci only): "Error return value of `conn.Close` is not checked"
- missing-finding: `cmd/backfill_codex_usage_cache/integration_test.go:272:18` errcheck (golangci only): "Error return value of `conn.Close` is not checked"
- missing-finding: `cmd/backfill_delegated_failure_settled/main.go:88:17` errcheck (golangci only): "Error return value of `os.Remove` is not checked"
- extra-finding: `cmd/backfill_codex_usage_cache/integration_test.go:234:2` doc-comment (vxc-readthrough only): "inline comment: delete it, or fold real knowledge into the do...
- extra-finding: `cmd/backfill_codex_usage_cache/main.go:1:1` doc-comment (vxc-readthrough only): "doc comment has 9 lines, the limit is 2"
- extra-finding: `cmd/backfill_delegated_failure_settled/main.go:1:1` doc-comment (vxc-readthrough only): "doc comment has 29 lines, the limit is 2"
- generated-file: `pkg/db/generated/activity.sql.go:6:9` layout (vxc-readthrough only): "folder pkg/ is outside the layout: use app/, cmd/, port/, core/, service/, schema/, ap...

## multica-ai/multica, vxc-migrate

Commit `105434734b00f89c5aa8846c6d49a7f2134f5a9d`, verdict **different**, 0 findings matched exactly.

Largest differences (class/linter: count):

- extra-finding/doc-comment: 35467
- extra-finding/forbidigo: 7563
- missing-finding/errcheck: 3625
- extra-finding/clock-seam: 734
- missing-finding/staticcheck: 252
- extra-finding/env-root: 203
- extra-finding/gochecknoinits: 49
- extra-finding/layout: 25

Samples:

- missing-finding: `cmd/backfill_codex_usage_cache/integration_test.go:260:18` errcheck (golangci only): "Error return value of `conn.Close` is not checked"
- missing-finding: `cmd/backfill_codex_usage_cache/integration_test.go:272:18` errcheck (golangci only): "Error return value of `conn.Close` is not checked"
- missing-finding: `cmd/backfill_delegated_failure_settled/main.go:88:17` errcheck (golangci only): "Error return value of `os.Remove` is not checked"
- extra-finding: `cmd/backfill_codex_usage_cache/integration_test.go:234:2` doc-comment (vxc-migrate only): "inline comment: delete it, or fold real knowledge into the doc co...
- extra-finding: `cmd/backfill_codex_usage_cache/main.go:1:1` doc-comment (vxc-migrate only): "doc comment has 9 lines, the limit is 2"
- extra-finding: `cmd/backfill_delegated_failure_settled/main.go:1:1` doc-comment (vxc-migrate only): "doc comment has 29 lines, the limit is 2"
- generated-file: `pkg/db/generated/activity.sql.go:6:9` layout (vxc-migrate only): "folder pkg/ is outside the layout: use app/, cmd/, port/, core/, service/, schema/, api/ o...
- formatter: `internal/integrations/wecom/inbound_media_test.go`: vxfmt changes it, golangci-lint fmt does not
- formatter: `internal/qoderruntime/bridge_test.go`: vxfmt changes it, golangci-lint fmt does not

## alibaba/open-code-review, vxc-readthrough

Commit `d4f568f71d3a9d5c5ec972791b1509e40cd31ad1`, verdict **different**, 0 findings matched exactly.

Largest differences (class/linter: count):

- extra-finding/doc-comment: 3750
- extra-finding/forbidigo: 739
- missing-finding/errcheck: 408
- extra-finding/clock-seam: 72
- missing-finding/staticcheck: 52
- extra-finding/env-root: 29
- extra-finding/gochecknoinits: 18
- missing-finding/unused: 2

Samples:

- missing-finding: `cmd/opencodereview/analysis_output.go:26:14` errcheck (golangci only): "Error return value of `fmt.Fprintln` is not checked"
- missing-finding: `cmd/opencodereview/analysis_output.go:31:13` errcheck (golangci only): "Error return value of `fmt.Fprintf` is not checked"
- missing-finding: `cmd/opencodereview/analysis_output.go:33:14` errcheck (golangci only): "Error return value of `fmt.Fprintf` is not checked"
- extra-finding: `cmd/opencodereview/arg_errors.go:14:1` doc-comment (vxc-readthrough only): "inline comment: delete it, or fold real knowledge into the doc comment of an exp...
- extra-finding: `cmd/opencodereview/arg_errors.go:21:1` doc-comment (vxc-readthrough only): "doc comment on unexported exactArgs: delete it, the name and the test carry the ...
- extra-finding: `cmd/opencodereview/arg_errors.go:32:1` doc-comment (vxc-readthrough only): "doc comment on unexported minimumArgs: delete it, the name and the test carry th...

## alibaba/open-code-review, vxc-migrate

Commit `d4f568f71d3a9d5c5ec972791b1509e40cd31ad1`, verdict **different**, 0 findings matched exactly.

Largest differences (class/linter: count):

- extra-finding/doc-comment: 3750
- extra-finding/forbidigo: 739
- missing-finding/errcheck: 408
- extra-finding/clock-seam: 72
- missing-finding/staticcheck: 52
- extra-finding/env-root: 29
- extra-finding/gochecknoinits: 18
- missing-finding/unused: 2

Samples:

- missing-finding: `cmd/opencodereview/analysis_output.go:26:14` errcheck (golangci only): "Error return value of `fmt.Fprintln` is not checked"
- missing-finding: `cmd/opencodereview/analysis_output.go:31:13` errcheck (golangci only): "Error return value of `fmt.Fprintf` is not checked"
- missing-finding: `cmd/opencodereview/analysis_output.go:33:14` errcheck (golangci only): "Error return value of `fmt.Fprintf` is not checked"
- extra-finding: `cmd/opencodereview/arg_errors.go:14:1` doc-comment (vxc-migrate only): "inline comment: delete it, or fold real knowledge into the doc comment of an exporte...
- extra-finding: `cmd/opencodereview/arg_errors.go:21:1` doc-comment (vxc-migrate only): "doc comment on unexported exactArgs: delete it, the name and the test carry the intent"
- extra-finding: `cmd/opencodereview/arg_errors.go:32:1` doc-comment (vxc-migrate only): "doc comment on unexported minimumArgs: delete it, the name and the test carry the in...

## wagoodman/dive, vxc-readthrough

Commit `75dea9077a4f0c0328cf0084d9b1e32f2f22df87`, verdict **identical**, 0 findings matched exactly.

## wagoodman/dive, vxc-migrate

Commit `75dea9077a4f0c0328cf0084d9b1e32f2f22df87`, verdict **different**, 0 findings matched exactly.

Largest differences (class/linter: count):

- exit-code/exit: 2

Samples:

- exit-code: vxc-migrate failed: fmt exited 2 ; vxfmt migrate: exited 1 
- exit-code: fmt exit 0 (golangci-lint fmt) vs 2 (vxfmt)

Configuration gaps reported by migrate:

- vxlint migrate: formatters.exclusions.generated unsupported: golangci-lint run does not apply it; vxfmt reads it for formatting
- vxlint migrate: exclusions.generated unsupported: a .vxlint.yml has no such key: vxlint's own rules skip the files with go/ast's generated marker and the typ...
- vxc.yml: no max-same-issues or max-issues-per-linter written: golangci-lint caps at 3 per message and 50 per linter unless the config sets them, vxlint does ...

Error: vxc-migrate: vxfmt migrate: exited 1 

## etcd-io/etcd, vxc-readthrough

Commit `4e090c033abc29636df2f844fbdd363adffcd90b`, verdict **different**, 0 findings matched exactly.

Largest differences (class/linter: count):

- extra-finding/doc-comment: 116
- missing-finding/errcheck: 61
- extra-finding/clock-seam: 30
- extra-finding/forbidigo: 18
- extra-finding/gochecknoinits: 14
- extra-finding/depguard: 12
- missing-finding/staticcheck: 4

Samples:

- missing-finding: `contrib/lock/client/client.go:72:21` errcheck (golangci only): "Error return value of `httpResp.Body.Close` is not checked"
- missing-finding: `tools/benchmark/cmd/mvcc-put.go:79:16` errcheck (golangci only): "Error return value of `f.Close` is not checked"
- missing-finding: `tools/benchmark/cmd/mvcc-put.go:94:16` errcheck (golangci only): "Error return value of `f.Close` is not checked"
- extra-finding: `contrib/lock/client/client.go:27:2` depguard (vxc-readthrough only): "import 'log' is not allowed from list 'one-logger': use log/slog"
- extra-finding: `contrib/lock/client/client.go:106:2` doc-comment (vxc-readthrough only): "inline comment: delete it, or fold real knowledge into the doc comment of an expor...
- extra-finding: `contrib/lock/client/client.go:107:37` forbidigo (vxc-readthrough only): "use of `context.Background` forbidden because \"inherit the caller context\""

## etcd-io/etcd, vxc-migrate

Commit `4e090c033abc29636df2f844fbdd363adffcd90b`, verdict **different**, 0 findings matched exactly.

Largest differences (class/linter: count):

- extra-finding/doc-comment: 116
- missing-finding/errcheck: 61
- extra-finding/clock-seam: 30
- extra-finding/forbidigo: 18
- extra-finding/gochecknoinits: 14
- extra-finding/depguard: 12
- missing-finding/staticcheck: 4

Samples:

- missing-finding: `contrib/lock/client/client.go:72:21` errcheck (golangci only): "Error return value of `httpResp.Body.Close` is not checked"
- missing-finding: `tools/benchmark/cmd/mvcc-put.go:79:16` errcheck (golangci only): "Error return value of `f.Close` is not checked"
- missing-finding: `tools/benchmark/cmd/mvcc-put.go:94:16` errcheck (golangci only): "Error return value of `f.Close` is not checked"
- extra-finding: `contrib/lock/client/client.go:27:2` depguard (vxc-migrate only): "import 'log' is not allowed from list 'one-logger': use log/slog"
- extra-finding: `contrib/lock/client/client.go:106:2` doc-comment (vxc-migrate only): "inline comment: delete it, or fold real knowledge into the doc comment of an exported ...
- extra-finding: `contrib/lock/client/client.go:107:37` forbidigo (vxc-migrate only): "use of `context.Background` forbidden because \"inherit the caller context\""

## QuantumNous/new-api, vxc-readthrough

Commit `04dfcbb7128982d78b63a2ecb15f6d20c7305f44`, verdict **different**, 0 findings matched exactly.

Largest differences (class/linter: count):

- extra-finding/doc-comment: 9388
- extra-finding/forbidigo: 437
- extra-finding/clock-seam: 311
- extra-finding/gochecknoinits: 54
- extra-finding/env-root: 37
- extra-finding/layout: 11
- extra-finding/depguard: 9
- missing-finding/typecheck: 1

Samples:

- missing-finding: `main.go:45:12` typecheck (golangci only): "pattern web/dist: no matching files found"
- extra-finding: `common/account_password.go:1:9` layout (vxc-readthrough only): "folder common/ is outside the layout: use app/, cmd/, port/, core/, service/, schema/, api/ ...
- extra-finding: `common/account_password.go:17:2` doc-comment (vxc-readthrough only): "exported MinAccountPasswordLength has no doc comment"
- extra-finding: `common/account_password.go:18:2` doc-comment (vxc-readthrough only): "exported MaxAccountPasswordLength has no doc comment"

## QuantumNous/new-api, vxc-migrate

Commit `04dfcbb7128982d78b63a2ecb15f6d20c7305f44`, verdict **different**, 0 findings matched exactly.

Largest differences (class/linter: count):

- extra-finding/doc-comment: 9388
- extra-finding/forbidigo: 437
- extra-finding/clock-seam: 311
- extra-finding/gochecknoinits: 54
- extra-finding/env-root: 37
- extra-finding/layout: 11
- extra-finding/depguard: 9
- formatter/fmt: 2

Samples:

- missing-finding: `main.go:45:12` typecheck (golangci only): "pattern web/dist: no matching files found"
- extra-finding: `common/account_password.go:1:9` layout (vxc-migrate only): "folder common/ is outside the layout: use app/, cmd/, port/, core/, service/, schema/, api/ or a...
- extra-finding: `common/account_password.go:17:2` doc-comment (vxc-migrate only): "exported MinAccountPasswordLength has no doc comment"
- extra-finding: `common/account_password.go:18:2` doc-comment (vxc-migrate only): "exported MaxAccountPasswordLength has no doc comment"
- formatter: `controller/group.go`: vxfmt changes it, golangci-lint fmt does not
- formatter: `controller/model.go`: vxfmt changes it, golangci-lint fmt does not

## ethereum/go-ethereum, vxc-readthrough

Commit `6fe8b63d41be9218808adb9b25d6b21c55b37b54`, verdict **identical**, 0 findings matched exactly.

## ethereum/go-ethereum, vxc-migrate

Commit `6fe8b63d41be9218808adb9b25d6b21c55b37b54`, verdict **identical**, 0 findings matched exactly.

Configuration gaps reported by migrate:

- vxlint migrate: goimports unsupported: formatter: vxc lint runs it natively through vxfmt; vxlint alone delegates it to golangci-lint
- vxlint migrate: formatters.exclusions.generated unsupported: golangci-lint run does not apply it; vxfmt reads it for formatting
- vxlint migrate: exclusions.generated unsupported: a .vxlint.yml has no such key: vxlint's own rules skip the files with go/ast's generated marker and the typ...
- vxc.yml: no max-same-issues or max-issues-per-linter written: golangci-lint caps at 3 per message and 50 per linter unless the config sets them, vxlint does ...

## MHSanaei/3x-ui, vxc-readthrough

Commit `88bda304d8b8e6275308945151466d0a139d7d3c`, verdict **different**, 0 findings matched exactly.

Largest differences (class/linter: count):

- extra-finding/typecheck: 1
- missing-finding/typecheck: 1

Samples:

- missing-finding: `internal/web/web.go:60:12` typecheck (golangci only): "pattern all:dist: no matching files found"
- extra-finding: `internal/database/dump_sqlite.go:153:15` typecheck (vxc-readthrough only): "cannot use sqlite3.SQLITE_LIMIT_ATTACHED (constant unknown with invalid type) as...

## MHSanaei/3x-ui, vxc-migrate

Commit `88bda304d8b8e6275308945151466d0a139d7d3c`, verdict **different**, 0 findings matched exactly.

Largest differences (class/linter: count):

- extra-finding/typecheck: 1
- missing-linter/typecheck: 1

Samples:

- missing-linter: `internal/web/web.go:60:12` typecheck (golangci only): "pattern all:dist: no matching files found"
- extra-finding: `internal/database/dump_sqlite.go:153:15` typecheck (vxc-migrate only): "cannot use sqlite3.SQLITE_LIMIT_ATTACHED (constant unknown with invalid type) as int...

Configuration gaps reported by migrate:

- vxlint migrate: gofumpt unsupported: formatter: delegated to golangci-lint, which reports unformatted files; vxfmt formats with it
- vxlint migrate: goimports unsupported: formatter: vxc lint runs it natively through vxfmt; vxlint alone delegates it to golangci-lint
- vxlint migrate: exclusions.generated unsupported: a .vxlint.yml has no such key: vxlint's own rules skip the files with go/ast's generated marker and the typ...
- vxc.yml: no max-same-issues or max-issues-per-linter written: golangci-lint caps at 3 per message and 50 per linter unless the config sets them, vxlint does ...

## mudler/LocalAI, vxc-readthrough

Commit `8249bb94e7e75834a939f30749cbc26c973e2c6e`, verdict **different**, 0 findings matched exactly.

Largest differences (class/linter: count):

- extra-finding/typecheck: 3657
- exit-code/exit: 2

Samples:

- extra-finding: `addons/ollama-search/internal/search/host_test.go:15:2` typecheck (vxc-readthrough only): "could not import github.com/mudler/LocalAI/core/services/addons/t...
- extra-finding: `addons/pirateface-search/internal/search/host_test.go:15:2` typecheck (vxc-readthrough only): "could not import github.com/mudler/LocalAI/core/services/addo...
- extra-finding: `backend/go/acestep-cpp/goacestepcpp.go:9:2` typecheck (vxc-readthrough only): "could not import github.com/mudler/LocalAI/pkg/grpc/base (internal error whil...
- exit-code: golangci failed: lint exited 7 ; level=error msg="[linters_context] typechecking error: no non-test Go files in $ACCEPT_CACHE/work/mudler__LocalAI/golangci/t...
- exit-code: lint exit 7 (golangci-lint) vs 1 (vxlint); golangci: level=error msg="[linters_context] typechecking error: no non-test Go files in $ACCEPT_CACHE/work/mudler...

Error: golangci: level=error msg="[linters_context] typechecking error: no non-test Go files in $ACCEPT_CACHE/work/mudler__LocalAI/golangci/tree/pkg/grpc/proto"

## mudler/LocalAI, vxc-migrate

Commit `8249bb94e7e75834a939f30749cbc26c973e2c6e`, verdict **different**, 0 findings matched exactly.

Largest differences (class/linter: count):

- extra-finding/typecheck: 3657
- formatter/fmt: 59
- exit-code/exit: 4

Samples:

- extra-finding: `addons/ollama-search/internal/search/host_test.go:15:2` typecheck (vxc-migrate only): "could not import github.com/mudler/LocalAI/core/services/addons/toola...
- extra-finding: `addons/pirateface-search/internal/search/host_test.go:15:2` typecheck (vxc-migrate only): "could not import github.com/mudler/LocalAI/core/services/addons/t...
- extra-finding: `backend/go/acestep-cpp/goacestepcpp.go:9:2` typecheck (vxc-migrate only): "could not import github.com/mudler/LocalAI/pkg/grpc/base (internal error while im...
- formatter: `addons/kubernetes/e2e/tools_test.go`: golangci-lint fmt changes it, vxfmt does not
- formatter: `addons/slack/transport/export_test.go`: golangci-lint fmt changes it, vxfmt does not
- formatter: `backend/go/sam3-cpp/gosam3.go`: golangci-lint fmt changes it, vxfmt does not
- exit-code: golangci failed: lint exited 7 ; level=error msg="[linters_context] typechecking error: no non-test Go files in $ACCEPT_CACHE/work/mudler__LocalAI/golangci/t...
- exit-code: vxc-migrate failed: fmt exited 2 ; vxfmt migrate: exited 1 
- exit-code: lint exit 7 (golangci-lint) vs 1 (vxlint); golangci: level=error msg="[linters_context] typechecking error: no non-test Go files in $ACCEPT_CACHE/work/mudler...

Configuration gaps reported by migrate:

- vxlint migrate: issues.new-from-merge-base unsupported: vxlint always reports every finding
- vxc.yml: no max-same-issues or max-issues-per-linter written: golangci-lint caps at 3 per message and 50 per linter unless the config sets them, vxlint does ...

Error: golangci: level=error msg="[linters_context] typechecking error: no non-test Go files in $ACCEPT_CACHE/work/mudler__LocalAI/golangci/tree/pkg/grpc/proto"

Error: vxc-migrate: vxfmt migrate: exited 1 

## AlistGo/alist, vxc-readthrough

Commit `92e745360766cce32564f94a468cb576f577d27e`, verdict **different**, 0 findings matched exactly.

Largest differences (class/linter: count):

- extra-finding/doc-comment: 7452
- missing-finding/staticcheck: 467
- missing-finding/errcheck: 262
- extra-finding/clock-seam: 215
- extra-finding/forbidigo: 195
- extra-finding/gochecknoinits: 132
- extra-finding/depguard: 124
- missing-finding/unused: 53

Samples:

- missing-finding: `cmd/lang.go:47:15` errcheck (golangci only): "Error return value of `f.Close` is not checked"
- missing-finding: `drivers/115/util.go:260:19` errcheck (golangci only): "Error return value of `data.Close` is not checked"
- missing-finding: `drivers/115/util.go:426:7` staticcheck (golangci only): "SA4011: ineffective break statement. Did you mean to break out of the outer loop?"
- extra-finding: `cmd/admin.go:1:1` doc-comment (vxc-readthrough only): "doc comment has 3 lines, the limit is 2"
- extra-finding: `cmd/admin.go:35:5` doc-comment (vxc-readthrough only): "exported RandomPasswordCmd has no doc comment"
- extra-finding: `cmd/admin.go:44:5` doc-comment (vxc-readthrough only): "exported SetPasswordCmd has no doc comment"

## AlistGo/alist, vxc-migrate

Commit `92e745360766cce32564f94a468cb576f577d27e`, verdict **different**, 0 findings matched exactly.

Largest differences (class/linter: count):

- extra-finding/doc-comment: 7452
- missing-finding/staticcheck: 467
- missing-finding/errcheck: 262
- extra-finding/clock-seam: 215
- extra-finding/forbidigo: 195
- extra-finding/gochecknoinits: 132
- extra-finding/depguard: 124
- missing-finding/unused: 53

Samples:

- missing-finding: `cmd/lang.go:47:15` errcheck (golangci only): "Error return value of `f.Close` is not checked"
- missing-finding: `drivers/115/util.go:260:19` errcheck (golangci only): "Error return value of `data.Close` is not checked"
- missing-finding: `drivers/115/util.go:426:7` staticcheck (golangci only): "SA4011: ineffective break statement. Did you mean to break out of the outer loop?"
- extra-finding: `cmd/admin.go:1:1` doc-comment (vxc-migrate only): "doc comment has 3 lines, the limit is 2"
- extra-finding: `cmd/admin.go:35:5` doc-comment (vxc-migrate only): "exported RandomPasswordCmd has no doc comment"
- extra-finding: `cmd/admin.go:44:5` doc-comment (vxc-migrate only): "exported SetPasswordCmd has no doc comment"

## hashicorp/terraform, vxc-readthrough

Commit `8fe1401433006875e617dfc4b6a4ac37feae17a7`, verdict **different**, 0 findings matched exactly.

Largest differences (class/linter: count):

- extra-finding/doc-comment: 23733
- missing-finding/errcheck: 1113
- extra-finding/forbidigo: 780
- missing-finding/staticcheck: 738
- extra-finding/depguard: 213
- missing-finding/govet: 70
- extra-finding/env-root: 65
- extra-finding/clock-seam: 62

Samples:

- missing-finding: `help.go:93:3` staticcheck (golangci only): "QF1012: Use fmt.Fprintf(...) instead of WriteString(fmt.Sprintf(...))"
- missing-finding: `internal/addrs/parse_ref.go:51:5` staticcheck (golangci only): "QF1012: Use fmt.Fprintf(...) instead of WriteString(fmt.Sprintf(...))"
- missing-finding: `internal/addrs/resource.go:587:2` staticcheck (golangci only): "QF1002: could use tagged switch on ks"
- extra-finding: `checkpoint.go:9:2` depguard (vxc-readthrough only): "import 'log' is not allowed from list 'one-logger': use log/slog"
- extra-finding: `checkpoint.go:18:1` gochecknoinits (vxc-readthrough only): "don't use `init` function"
- extra-finding: `checkpoint.go:24:1` doc-comment (vxc-readthrough only): "doc comment on unexported runCheckpoint: delete it, the name and the test carry the intent"

## hashicorp/terraform, vxc-migrate

Commit `8fe1401433006875e617dfc4b6a4ac37feae17a7`, verdict **different**, 0 findings matched exactly.

Largest differences (class/linter: count):

- extra-finding/doc-comment: 23733
- missing-finding/errcheck: 1113
- extra-finding/forbidigo: 780
- missing-finding/staticcheck: 738
- extra-finding/depguard: 213
- missing-finding/govet: 70
- extra-finding/env-root: 65
- extra-finding/clock-seam: 62

Samples:

- missing-finding: `help.go:93:3` staticcheck (golangci only): "QF1012: Use fmt.Fprintf(...) instead of WriteString(fmt.Sprintf(...))"
- missing-finding: `internal/addrs/parse_ref.go:51:5` staticcheck (golangci only): "QF1012: Use fmt.Fprintf(...) instead of WriteString(fmt.Sprintf(...))"
- missing-finding: `internal/addrs/resource.go:587:2` staticcheck (golangci only): "QF1002: could use tagged switch on ks"
- extra-finding: `checkpoint.go:9:2` depguard (vxc-migrate only): "import 'log' is not allowed from list 'one-logger': use log/slog"
- extra-finding: `checkpoint.go:18:1` gochecknoinits (vxc-migrate only): "don't use `init` function"
- extra-finding: `checkpoint.go:24:1` doc-comment (vxc-migrate only): "doc comment on unexported runCheckpoint: delete it, the name and the test carry the intent"
- formatter: `internal/backend/remote-state/consul/backend_state.go`: vxfmt changes it, golangci-lint fmt does not
- formatter: `internal/backend/remote-state/kubernetes/client.go`: vxfmt changes it, golangci-lint fmt does not
- formatter: `internal/command/cliconfig/cliconfig_test.go`: vxfmt changes it, golangci-lint fmt does not

## gogs/gogs, vxc-readthrough

Commit `43bf2190ee540967c0564fddfd9ae8168a37d0c1`, verdict **identical**, 0 findings matched exactly.

## gogs/gogs, vxc-migrate

Commit `43bf2190ee540967c0564fddfd9ae8168a37d0c1`, verdict **different**, 0 findings matched exactly.

Largest differences (class/linter: count):

- generated-file/nakedret: 22
- exit-code/exit: 1

Samples:

- generated-file: `cmd/gogs/internal/lfs/mocks_test.go:65:5` nakedret (vxc-migrate only): "naked return in func `NewMockStore.<func():64>` with 2 lines of code"
- generated-file: `cmd/gogs/internal/lfs/mocks_test.go:70:5` nakedret (vxc-migrate only): "naked return in func `NewMockStore.<func():69>` with 2 lines of code"
- generated-file: `cmd/gogs/internal/lfs/mocks_test.go:75:5` nakedret (vxc-migrate only): "naked return in func `NewMockStore.<func():74>` with 2 lines of code"
- exit-code: lint exit 0 (golangci-lint) vs 1 (vxlint)

Configuration gaps reported by migrate:

- vxlint migrate: gofmt unsupported: formatter: vxc lint runs it natively through vxfmt; vxlint alone delegates it to golangci-lint
- vxlint migrate: goimports unsupported: formatter: vxc lint runs it natively through vxfmt; vxlint alone delegates it to golangci-lint
- vxlint migrate: formatters.exclusions.generated unsupported: golangci-lint run does not apply it; vxfmt reads it for formatting
- vxlint migrate: exclusions.generated unsupported: a .vxlint.yml has no such key: vxlint's own rules skip the files with go/ast's generated marker and the typ...
- vxc.yml: no max-same-issues or max-issues-per-linter written: golangci-lint caps at 3 per message and 50 per linter unless the config sets them, vxlint does ...

## cli/cli, vxc-readthrough

Commit `aec38089147ae38264668843fa6126022c56a0e4`, verdict **identical**, 0 findings matched exactly.

## cli/cli, vxc-migrate

Commit `aec38089147ae38264668843fa6126022c56a0e4`, verdict **identical**, 0 findings matched exactly.

Configuration gaps reported by migrate:

- vxlint migrate: gofmt unsupported: formatter: vxc lint runs it natively through vxfmt; vxlint alone delegates it to golangci-lint

## v2ray/v2ray-core, vxc-readthrough

Commit `d80440f3d57b45c829dbf513306f7adf9a0f3f76`, verdict **different**, 0 findings matched exactly.

Largest differences (class/linter: count):

- extra-finding/doc-comment: 1567
- missing-finding/errcheck: 424
- missing-finding/staticcheck: 164
- extra-finding/layout: 142
- extra-finding/forbidigo: 126
- extra-finding/gochecknoinits: 84
- extra-finding/clock-seam: 36
- missing-finding/govet: 14

Samples:

- missing-finding: `app/commander/outbound.go:77:19` errcheck (golangci only): "Error return value of `common.Interrupt` is not checked"
- missing-finding: `app/commander/outbound.go:78:19` errcheck (golangci only): "Error return value of `common.Interrupt` is not checked"
- missing-finding: `app/dispatcher/default.go:288:15` errcheck (golangci only): "Error return value of `common.Close` is not checked"
- extra-finding: `annotations.go:6:2` doc-comment (vxc-readthrough only): "doc comment has 7 lines, the limit is 2"
- extra-finding: `app/commander/commander.go:106:1` gochecknoinits (vxc-readthrough only): "don't use `init` function"
- extra-finding: `app/commander/outbound.go:25:16` doc-comment (vxc-readthrough only): "inline comment: delete it, or fold real knowledge into the doc comment of an exported ...

## v2ray/v2ray-core, vxc-migrate

Commit `d80440f3d57b45c829dbf513306f7adf9a0f3f76`, verdict **different**, 0 findings matched exactly.

Largest differences (class/linter: count):

- extra-finding/doc-comment: 1567
- missing-finding/errcheck: 424
- missing-finding/staticcheck: 164
- extra-finding/layout: 142
- extra-finding/forbidigo: 126
- extra-finding/gochecknoinits: 84
- extra-finding/clock-seam: 36
- missing-finding/govet: 14

Samples:

- missing-finding: `app/commander/outbound.go:77:19` errcheck (golangci only): "Error return value of `common.Interrupt` is not checked"
- missing-finding: `app/commander/outbound.go:78:19` errcheck (golangci only): "Error return value of `common.Interrupt` is not checked"
- missing-finding: `app/dispatcher/default.go:288:15` errcheck (golangci only): "Error return value of `common.Close` is not checked"
- extra-finding: `annotations.go:6:2` doc-comment (vxc-migrate only): "doc comment has 7 lines, the limit is 2"
- extra-finding: `app/commander/commander.go:106:1` gochecknoinits (vxc-migrate only): "don't use `init` function"
- extra-finding: `app/commander/outbound.go:25:16` doc-comment (vxc-migrate only): "inline comment: delete it, or fold real knowledge into the doc comment of an exported symbol"

## milvus-io/milvus, vxc-readthrough

Commit `abf63e92a565e5b28e9804bcea3e151187b00099`, verdict **different**, 0 findings matched exactly.

Largest differences (class/linter: count):

- extra-finding/typecheck: 2
- missing-finding/typecheck: 1

Samples:

- missing-finding: `internal/storage/localmigrate/displaced_empty_test.go:19:2` typecheck (golangci only): "could not import github.com/bytedance/mockey (~/go/pk...
- extra-finding: `cmd/tools/migration/backend/etcd210.go:17:2` typecheck (vxc-readthrough only): "could not import  (cmd/tools/migration/backend/etcd210.go:17:2: no required ...
- extra-finding: `internal/util/cgo/logging/glog_logging_test.go:1:0` typecheck (vxc-readthrough only): ": # github.com/milvus-io/milvus/internal/util/cgo/logging\n# [pkg-con...

## milvus-io/milvus, vxc-migrate

Commit `abf63e92a565e5b28e9804bcea3e151187b00099`, verdict **different**, 0 findings matched exactly.

Largest differences (class/linter: count):

- extra-finding/typecheck: 2
- missing-linter/typecheck: 1

Samples:

- missing-linter: `internal/storage/localmigrate/displaced_empty_test.go:19:2` typecheck (golangci only): "could not import github.com/bytedance/mockey (~/go/pk...
- extra-finding: `cmd/tools/migration/backend/etcd210.go:17:2` typecheck (vxc-migrate only): "could not import  (cmd/tools/migration/backend/etcd210.go:17:2: no required modu...
- extra-finding: `internal/util/cgo/logging/glog_logging_test.go:1:0` typecheck (vxc-migrate only): ": # github.com/milvus-io/milvus/internal/util/cgo/logging\n# [pkg-config ...

Configuration gaps reported by migrate:

- vxlint migrate: gci unsupported: formatter: delegated to golangci-lint, which reports unformatted files; vxfmt formats with it
- vxlint migrate: gofmt unsupported: formatter: vxc lint runs it natively through vxfmt; vxlint alone delegates it to golangci-lint
- vxlint migrate: gofumpt unsupported: formatter: delegated to golangci-lint, which reports unformatted files; vxfmt formats with it
- vxlint migrate: goimports unsupported: formatter: vxc lint runs it natively through vxfmt; vxlint alone delegates it to golangci-lint
- vxlint migrate: formatters.exclusions.generated unsupported: golangci-lint run does not apply it; vxfmt reads it for formatting
- vxlint migrate: exclusions.generated unsupported: a .vxlint.yml has no such key: vxlint's own rules skip the files with go/ast's generated marker and the typ...

## Wei-Shaw/sub2api, vxc-readthrough

Commit `4233cc3d8018bf2f399c4c366d94067c42eb697e`, verdict **different**, 12 findings matched exactly.

Largest differences (class/linter: count):

- extra-finding/unused: 96
- extra-finding/staticcheck: 3

Samples:

- extra-finding: `internal/handler/admin/account_codex_import.go:501:9` unused (vxc-readthrough only): "var raw is unused"
- extra-finding: `internal/handler/admin/account_codex_import.go:1229:9` unused (vxc-readthrough only): "var v is unused"
- extra-finding: `internal/handler/admin/grok_oauth_handler.go:527:9` unused (vxc-readthrough only): "var v is unused"

## Wei-Shaw/sub2api, vxc-migrate

Commit `4233cc3d8018bf2f399c4c366d94067c42eb697e`, verdict **different**, 12 findings matched exactly.

Largest differences (class/linter: count):

- generated-file/errcheck: 2610
- generated-file/staticcheck: 117
- extra-finding/unused: 96
- extra-finding/staticcheck: 3

Samples:

- generated-file: `ent/account.go:465:16` staticcheck (vxc-migrate only): "QF1008: could remove embedded field \"config\" from selector"
- generated-file: `ent/account.go:469:5` staticcheck (vxc-migrate only): "QF1008: could remove embedded field \"config\" from selector"
- generated-file: `ent/account.go:476:21` errcheck (vxc-migrate only): "Error return value of `(*strings.Builder).WriteString` is not checked"
- extra-finding: `internal/handler/admin/account_codex_import.go:501:9` unused (vxc-migrate only): "var raw is unused"
- extra-finding: `internal/handler/admin/account_codex_import.go:1229:9` unused (vxc-migrate only): "var v is unused"
- extra-finding: `internal/handler/admin/grok_oauth_handler.go:527:9` unused (vxc-migrate only): "var v is unused"

Configuration gaps reported by migrate:

- vxlint migrate: gofmt unsupported: formatter: vxc lint runs it natively through vxfmt; vxlint alone delegates it to golangci-lint
- vxc.yml: no max-same-issues or max-issues-per-linter written: golangci-lint caps at 3 per message and 50 per linter unless the config sets them, vxlint does ...

## juanfont/headscale, vxc-readthrough

Commit `00822e6361eb65d14ed0d24521693bb46dcfe985`, verdict **different**, 0 findings matched exactly.

Largest differences (class/linter: count):

- extra-finding/contextcheck: 127
- extra-finding/forbidigo: 36
- exit-code/exit: 1

Samples:

- extra-finding: `cmd/dev/main.go:255:37` contextcheck (vxc-readthrough only): "Function `Do->do->send->send->setRequestCancel` should pass the context parameter"
- extra-finding: `cmd/dev/main.go:265:3` forbidigo (vxc-readthrough only): "use of `time.Sleep` forbidden because \"time.Sleep is forbidden. In tests: use assert.EventuallyWi...
- extra-finding: `cmd/hi/cleanup.go:62:2` contextcheck (vxc-readthrough only): "Function `Close->CloseIdleConnections->close->closeLocked->decConnsPerHost->startDialConnForLo...
- exit-code: lint exit 0 (golangci-lint) vs 1 (vxlint)

## juanfont/headscale, vxc-migrate

Commit `00822e6361eb65d14ed0d24521693bb46dcfe985`, verdict **different**, 0 findings matched exactly.

Largest differences (class/linter: count):

- extra-finding/contextcheck: 127
- extra-finding/forbidigo: 36
- generated-file/nlreturn: 12
- generated-file/err113: 8
- generated-file/noinlineerr: 8
- generated-file/godoclint: 6
- generated-file/asciicheck: 4
- generated-file/recvcheck: 4

Samples:

- extra-finding: `cmd/dev/main.go:255:37` contextcheck (vxc-migrate only): "Function `Do->do->send->send->setRequestCancel` should pass the context parameter"
- extra-finding: `cmd/dev/main.go:265:3` forbidigo (vxc-migrate only): "use of `time.Sleep` forbidden because \"time.Sleep is forbidden. In tests: use assert.EventuallyWithT ...
- extra-finding: `cmd/hi/cleanup.go:62:2` contextcheck (vxc-migrate only): "Function `Close->CloseIdleConnections->close->closeLocked->decConnsPerHost->startDialConnForLocked...
- generated-file: `hscontrol/types/types_clone.go:26:2` nlreturn (vxc-migrate only): "return with no blank line before"
- generated-file: `hscontrol/types/types_clone.go:31:2` embeddedstructfieldcheck (vxc-migrate only): "there must be an empty line separating embedded fields from regular fields"
- generated-file: `hscontrol/types/types_clone.go:84:2` nlreturn (vxc-migrate only): "return with no blank line before"
- exit-code: lint exit 0 (golangci-lint) vs 1 (vxlint)

Configuration gaps reported by migrate:

- vxlint migrate: gci unsupported: formatter: delegated to golangci-lint, which reports unformatted files; vxfmt formats with it
- vxlint migrate: gofmt unsupported: formatter: vxc lint runs it natively through vxfmt; vxlint alone delegates it to golangci-lint
- vxlint migrate: gofumpt unsupported: formatter: delegated to golangci-lint, which reports unformatted files; vxfmt formats with it
- vxlint migrate: goimports unsupported: formatter: vxc lint runs it natively through vxfmt; vxlint alone delegates it to golangci-lint
- vxlint migrate: (every other linter) unsupported: enable-all or default all turns on linters vxlint does not have
- vxlint migrate: formatters.exclusions.generated unsupported: golangci-lint run does not apply it; vxfmt reads it for formatting
- vxlint migrate: exclusions.generated unsupported: a .vxlint.yml has no such key: vxlint's own rules skip the files with go/ast's generated marker and the typ...
- vxc.yml: no max-same-issues or max-issues-per-linter written: golangci-lint caps at 3 per message and 50 per linter unless the config sets them, vxlint does ...

## spf13/cobra, vxc-readthrough

Commit `adbc8813901bba65827259daa8e22ff94ec1f30e`, verdict **identical**, 0 findings matched exactly.

## spf13/cobra, vxc-migrate

Commit `adbc8813901bba65827259daa8e22ff94ec1f30e`, verdict **identical**, 0 findings matched exactly.

Configuration gaps reported by migrate:

- vxlint migrate: gofmt unsupported: formatter: vxc lint runs it natively through vxfmt; vxlint alone delegates it to golangci-lint
- vxlint migrate: goimports unsupported: formatter: vxc lint runs it natively through vxfmt; vxlint alone delegates it to golangci-lint
- vxc.yml: no max-same-issues or max-issues-per-linter written: golangci-lint caps at 3 per message and 50 per linter unless the config sets them, vxlint does ...

## danielmiessler/Fabric, vxc-readthrough

Commit `77d64dece8814f88d1371940a963d0e3b8d966bc`, verdict **different**, 0 findings matched exactly.

Largest differences (class/linter: count):

- extra-finding/doc-comment: 1426
- extra-finding/forbidigo: 310
- missing-finding/errcheck: 231
- missing-finding/staticcheck: 81
- extra-finding/env-root: 33
- extra-finding/clock-seam: 14
- extra-finding/depguard: 5
- missing-finding/ineffassign: 4

Samples:

- missing-finding: `cmd/code2context/code.go:160:3` staticcheck (golangci only): "S1017: should replace this if statement with an unconditional strings.TrimPrefix"
- missing-finding: `cmd/generate_changelog/internal/cache/cache.go:190:18` errcheck (golangci only): "Error return value of `rows.Close` is not checked"
- missing-finding: `cmd/generate_changelog/internal/cache/cache.go:224:18` errcheck (golangci only): "Error return value of `json.Unmarshal` is not checked"
- extra-finding: `cmd/code2context/code.go:36:2` doc-comment (vxc-readthrough only): "inline comment: delete it, or fold real knowledge into the doc comment of an exported sy...
- extra-finding: `cmd/code2context/code.go:51:3` doc-comment (vxc-readthrough only): "inline comment: delete it, or fold real knowledge into the doc comment of an exported sy...
- extra-finding: `cmd/code2context/code.go:85:3` doc-comment (vxc-readthrough only): "inline comment: delete it, or fold real knowledge into the doc comment of an exported sy...
- generated-file: `docs/docs.go:568:1` gochecknoinits (vxc-readthrough only): "don't use `init` function"

## danielmiessler/Fabric, vxc-migrate

Commit `77d64dece8814f88d1371940a963d0e3b8d966bc`, verdict **different**, 0 findings matched exactly.

Largest differences (class/linter: count):

- extra-finding/doc-comment: 1426
- extra-finding/forbidigo: 310
- missing-finding/errcheck: 231
- missing-finding/staticcheck: 81
- extra-finding/env-root: 33
- extra-finding/clock-seam: 14
- extra-finding/depguard: 5
- missing-finding/ineffassign: 4

Samples:

- missing-finding: `cmd/code2context/code.go:160:3` staticcheck (golangci only): "S1017: should replace this if statement with an unconditional strings.TrimPrefix"
- missing-finding: `cmd/generate_changelog/internal/cache/cache.go:190:18` errcheck (golangci only): "Error return value of `rows.Close` is not checked"
- missing-finding: `cmd/generate_changelog/internal/cache/cache.go:224:18` errcheck (golangci only): "Error return value of `json.Unmarshal` is not checked"
- extra-finding: `cmd/code2context/code.go:36:2` doc-comment (vxc-migrate only): "inline comment: delete it, or fold real knowledge into the doc comment of an exported symbol"
- extra-finding: `cmd/code2context/code.go:51:3` doc-comment (vxc-migrate only): "inline comment: delete it, or fold real knowledge into the doc comment of an exported symbol"
- extra-finding: `cmd/code2context/code.go:85:3` doc-comment (vxc-migrate only): "inline comment: delete it, or fold real knowledge into the doc comment of an exported symbol"
- generated-file: `docs/docs.go:568:1` gochecknoinits (vxc-migrate only): "don't use `init` function"

## XTLS/Xray-core, vxc-readthrough

Commit `ded8443fee25bcaf5ae30f49d661199aef625cb8`, verdict **different**, 0 findings matched exactly.

Largest differences (class/linter: count):

- extra-finding/doc-comment: 4692
- missing-finding/errcheck: 1325
- extra-finding/forbidigo: 780
- missing-finding/staticcheck: 258
- extra-finding/clock-seam: 239
- extra-finding/layout: 239
- extra-finding/gochecknoinits: 116
- missing-finding/unused: 35

Samples:

- missing-finding: `app/commander/outbound.go:26:13` errcheck (golangci only): "Error return value of `conn.Close` is not checked"
- missing-finding: `app/commander/outbound.go:28:13` errcheck (golangci only): "Error return value of `conn.Close` is not checked"
- missing-finding: `app/commander/outbound.go:49:11` errcheck (golangci only): "Error return value of `c.Close` is not checked"
- extra-finding: `app/commander/commander.go:131:1` gochecknoinits (vxc-readthrough only): "don't use `init` function"
- extra-finding: `app/commander/service.go:23:1` gochecknoinits (vxc-readthrough only): "don't use `init` function"
- extra-finding: `app/dispatcher/default.go:29:1` doc-comment (vxc-readthrough only): "doc comment on unexported nativeReader: delete it, the name and the test carry the intent"

## XTLS/Xray-core, vxc-migrate

Commit `ded8443fee25bcaf5ae30f49d661199aef625cb8`, verdict **different**, 0 findings matched exactly.

Largest differences (class/linter: count):

- extra-finding/doc-comment: 4692
- missing-finding/errcheck: 1325
- extra-finding/forbidigo: 780
- missing-finding/staticcheck: 258
- extra-finding/clock-seam: 239
- extra-finding/layout: 239
- extra-finding/gochecknoinits: 116
- missing-finding/unused: 35

Samples:

- missing-finding: `app/commander/outbound.go:26:13` errcheck (golangci only): "Error return value of `conn.Close` is not checked"
- missing-finding: `app/commander/outbound.go:28:13` errcheck (golangci only): "Error return value of `conn.Close` is not checked"
- missing-finding: `app/commander/outbound.go:49:11` errcheck (golangci only): "Error return value of `c.Close` is not checked"
- extra-finding: `app/commander/commander.go:131:1` gochecknoinits (vxc-migrate only): "don't use `init` function"
- extra-finding: `app/commander/service.go:23:1` gochecknoinits (vxc-migrate only): "don't use `init` function"
- extra-finding: `app/dispatcher/default.go:29:1` doc-comment (vxc-migrate only): "doc comment on unexported nativeReader: delete it, the name and the test carry the intent"

## schollz/croc, vxc-readthrough

Commit `be950002207550dcad237d0f45237ee8b90071be`, verdict **different**, 0 findings matched exactly.

Largest differences (class/linter: count):

- extra-finding/doc-comment: 1060
- missing-finding/errcheck: 440
- extra-finding/forbidigo: 210
- missing-finding/staticcheck: 158
- extra-finding/clock-seam: 65
- extra-finding/env-root: 28
- extra-finding/depguard: 5
- missing-finding/ineffassign: 5

Samples:

- missing-finding: `cmd/croc-update/main.go:25:15` errcheck (golangci only): "Error return value of `fmt.Fprintln` is not checked"
- missing-finding: `cmd/croc-update/main.go:37:15` errcheck (golangci only): "Error return value of `fmt.Fprintln` is not checked"
- missing-finding: `internal/cli/app.go:159:5` staticcheck (golangci only): "QF1009: probably want to use time.Time.Equal instead"
- extra-finding: `internal/cli/app.go:79:2` doc-comment (vxc-readthrough only): "doc comment has 3 lines, the limit is 2"
- extra-finding: `internal/cli/app.go:87:2` doc-comment (vxc-readthrough only): "doc comment has 3 lines, the limit is 2"
- extra-finding: `internal/cli/app.go:91:2` doc-comment (vxc-readthrough only): "doc comment has 3 lines, the limit is 2"

## schollz/croc, vxc-migrate

Commit `be950002207550dcad237d0f45237ee8b90071be`, verdict **different**, 0 findings matched exactly.

Largest differences (class/linter: count):

- extra-finding/doc-comment: 1060
- missing-finding/errcheck: 440
- extra-finding/forbidigo: 210
- missing-finding/staticcheck: 158
- extra-finding/clock-seam: 65
- extra-finding/env-root: 28
- extra-finding/depguard: 5
- missing-finding/ineffassign: 5

Samples:

- missing-finding: `cmd/croc-update/main.go:25:15` errcheck (golangci only): "Error return value of `fmt.Fprintln` is not checked"
- missing-finding: `cmd/croc-update/main.go:37:15` errcheck (golangci only): "Error return value of `fmt.Fprintln` is not checked"
- missing-finding: `internal/cli/app.go:159:5` staticcheck (golangci only): "QF1009: probably want to use time.Time.Equal instead"
- extra-finding: `internal/cli/app.go:79:2` doc-comment (vxc-migrate only): "doc comment has 3 lines, the limit is 2"
- extra-finding: `internal/cli/app.go:87:2` doc-comment (vxc-migrate only): "doc comment has 3 lines, the limit is 2"
- extra-finding: `internal/cli/app.go:91:2` doc-comment (vxc-migrate only): "doc comment has 3 lines, the limit is 2"

## yetone/magpie, vxc-readthrough

Commit `0d310af00f2934b4331609251340e7336a1f9d0c`, verdict **different**, 0 findings matched exactly.

Largest differences (class/linter: count):

- extra-finding/doc-comment: 72246
- extra-finding/forbidigo: 4448
- extra-finding/clock-seam: 1749
- extra-finding/env-root: 301
- extra-finding/depguard: 259
- extra-finding/gochecknoinits: 101
- missing-finding/typecheck: 1

Samples:

- missing-finding: `main.go:8:2` typecheck (golangci only): "could not import github.com/yetone/magpie/internal/cli (internal/cli/artifacts_cli.go:16:2: could not import github...
- extra-finding: `build/assetpack/main.go:1:1` doc-comment (vxc-readthrough only): "doc comment has 4 lines, the limit is 2"
- extra-finding: `build/assetpack/main.go:18:1` doc-comment (vxc-readthrough only): "doc comment on unexported stored: delete it, the name and the test carry the intent"
- extra-finding: `build/assetpack/main.go:38:3` doc-comment (vxc-readthrough only): "inline comment: delete it, or fold real knowledge into the doc comment of an exported sym...

## yetone/magpie, vxc-migrate

Commit `0d310af00f2934b4331609251340e7336a1f9d0c`, verdict **different**, 0 findings matched exactly.

Largest differences (class/linter: count):

- extra-finding/doc-comment: 72246
- extra-finding/forbidigo: 4448
- extra-finding/clock-seam: 1749
- extra-finding/env-root: 301
- extra-finding/depguard: 259
- extra-finding/gochecknoinits: 101
- formatter/fmt: 1
- missing-finding/typecheck: 1

Samples:

- missing-finding: `main.go:8:2` typecheck (golangci only): "could not import github.com/yetone/magpie/internal/cli (internal/cli/artifacts_cli.go:16:2: could not import github...
- extra-finding: `build/assetpack/main.go:1:1` doc-comment (vxc-migrate only): "doc comment has 4 lines, the limit is 2"
- extra-finding: `build/assetpack/main.go:18:1` doc-comment (vxc-migrate only): "doc comment on unexported stored: delete it, the name and the test carry the intent"
- extra-finding: `build/assetpack/main.go:38:3` doc-comment (vxc-migrate only): "inline comment: delete it, or fold real knowledge into the doc comment of an exported symbol"
- formatter: `internal/gateway/turn_in_tool_images_test.go`: vxfmt changes it, golangci-lint fmt does not

## pingcap/tidb, vxc-readthrough

Commit `727915525b98b6fabf74f4455f451cee299f4a75`, verdict **identical**, 1 findings matched exactly.

## pingcap/tidb, vxc-migrate

Commit `727915525b98b6fabf74f4455f451cee299f4a75`, verdict **identical**, 1 findings matched exactly.

Configuration gaps reported by migrate:

- vxlint migrate: gofmt unsupported: formatter: vxc lint runs it natively through vxfmt; vxlint alone delegates it to golangci-lint
- vxlint migrate: goimports unsupported: formatter: vxc lint runs it natively through vxfmt; vxlint alone delegates it to golangci-lint
- vxlint migrate: formatters.exclusions.generated unsupported: golangci-lint run does not apply it; vxfmt reads it for formatting
- vxlint migrate: exclusions.generated unsupported: a .vxlint.yml has no such key: vxlint's own rules skip the files with go/ast's generated marker and the typ...
- vxc.yml: no max-same-issues or max-issues-per-linter written: golangci-lint caps at 3 per message and 50 per linter unless the config sets them, vxlint does ...

## photoprism/photoprism, vxc-readthrough

Commit `024443c4c8722459d9df484d8cfb40386ecc063a`, verdict **different**, 0 findings matched exactly.

Largest differences (class/linter: count):

- extra-finding/typecheck: 3
- missing-finding/typecheck: 3

Samples:

- missing-finding: `internal/ai/tensorflow/image.go:9:5` typecheck (golangci only): "could not import github.com/wamuir/graft/tensorflow (-: # github.com/wamuir/graft/tensorflo...
- missing-finding: `internal/ai/tensorflow/image.go:10:2` typecheck (golangci only): "could not import github.com/wamuir/graft/tensorflow/op (~/go/pkg/mod/github...
- missing-finding: `internal/ai/tensorflow/image.go:84:2` typecheck (golangci only): "declared and not used: tensor"
- extra-finding: `internal/ai/onnx/provider.go:185:42` typecheck (vxc-readthrough only): "cannot use onnxruntime.GraphOptimizationLevelEnableAll (constant unknown with invali...
- extra-finding: `internal/ai/tensorflow/image.go:118:28` typecheck (vxc-readthrough only): "cannot use tf.String (constant unknown with invalid type) as \"github.com/wamuir/...
- extra-finding: `internal/ai/tensorflow/image_test.go:50:39` typecheck (vxc-readthrough only): "cannot convert 0x1 (untyped int constant 1) to type \"github.com/wamuir/graft...

## photoprism/photoprism, vxc-migrate

Commit `024443c4c8722459d9df484d8cfb40386ecc063a`, verdict **different**, 0 findings matched exactly.

Largest differences (class/linter: count):

- extra-finding/typecheck: 3
- missing-linter/typecheck: 3
- exit-code/exit: 2

Samples:

- missing-linter: `internal/ai/tensorflow/image.go:9:5` typecheck (golangci only): "could not import github.com/wamuir/graft/tensorflow (-: # github.com/wamuir/graft/tensorflo...
- missing-linter: `internal/ai/tensorflow/image.go:10:2` typecheck (golangci only): "could not import github.com/wamuir/graft/tensorflow/op (~/go/pkg/mod/github...
- missing-linter: `internal/ai/tensorflow/image.go:84:2` typecheck (golangci only): "declared and not used: tensor"
- extra-finding: `internal/ai/onnx/provider.go:185:42` typecheck (vxc-migrate only): "cannot use onnxruntime.GraphOptimizationLevelEnableAll (constant unknown with invalid ty...
- extra-finding: `internal/ai/tensorflow/image.go:118:28` typecheck (vxc-migrate only): "cannot use tf.String (constant unknown with invalid type) as \"github.com/wamuir/graf...
- extra-finding: `internal/ai/tensorflow/image_test.go:50:39` typecheck (vxc-migrate only): "cannot convert 0x1 (untyped int constant 1) to type \"github.com/wamuir/graft/ten...
- exit-code: vxc-migrate failed: fmt exited 2 ; vxfmt migrate: exited 1 
- exit-code: fmt exit 0 (golangci-lint fmt) vs 2 (vxfmt)

Configuration gaps reported by migrate:

- vxc.yml: no max-same-issues or max-issues-per-linter written: golangci-lint caps at 3 per message and 50 per linter unless the config sets them, vxlint does ...

Error: vxc-migrate: vxfmt migrate: exited 1 

## gofiber/fiber, vxc-readthrough

Commit `0d4d872a29e844159a59b0b9f4cd7afab6ec624a`, verdict **identical**, 8 findings matched exactly.

## gofiber/fiber, vxc-migrate

Commit `0d4d872a29e844159a59b0b9f4cd7afab6ec624a`, verdict **identical**, 8 findings matched exactly.

Configuration gaps reported by migrate:

- vxlint migrate: gofmt unsupported: formatter: vxc lint runs it natively through vxfmt; vxlint alone delegates it to golangci-lint
- vxlint migrate: gofumpt unsupported: formatter: delegated to golangci-lint, which reports unformatted files; vxfmt formats with it
- vxlint migrate: goimports unsupported: formatter: vxc lint runs it natively through vxfmt; vxlint alone delegates it to golangci-lint
- vxlint migrate: musttag unsupported: keep running golangci-lint for it
- vxlint migrate: tagliatelle unsupported: keep running golangci-lint for it
- vxlint migrate: wrapcheck unsupported: keep running golangci-lint for it
- vxlint migrate: zerologlint unsupported: keep running golangci-lint for it
- vxlint migrate: formatters.exclusions.generated unsupported: golangci-lint run does not apply it; vxfmt reads it for formatting
- vxlint migrate: exclusions.generated unsupported: a .vxlint.yml has no such key: vxlint's own rules skip the files with go/ast's generated marker and the typ...
- vxlint migrate: run.modules-download-mode unsupported: vxlint does not set -mod; export GOFLAGS=-mod=<mode> for the packages it loads

## SagerNet/sing-box, vxc-readthrough

Commit `64417bc8e802367a2fb25edaddf6dee06bbed29c`, verdict **different**, 0 findings matched exactly.

Largest differences (class/linter: count):

- extra-finding/modernize: 2
- exit-code/exit: 1

Samples:

- extra-finding: `cmd/internal/app_store_connect/main.go:652:58` modernize (vxc-readthrough only): "newexpr: call of Ptr(x) can be simplified to new(x)"
- extra-finding: `common/dialer/default.go:136:24` modernize (vxc-readthrough only): "newexpr: call of Ptr(x) can be simplified to new(x)"
- exit-code: lint exit 0 (golangci-lint) vs 1 (vxlint)

## SagerNet/sing-box, vxc-migrate

Commit `64417bc8e802367a2fb25edaddf6dee06bbed29c`, verdict **different**, 0 findings matched exactly.

Largest differences (class/linter: count):

- extra-finding/modernize: 2
- exit-code/exit: 1

Samples:

- extra-finding: `cmd/internal/app_store_connect/main.go:652:58` modernize (vxc-migrate only): "newexpr: call of Ptr(x) can be simplified to new(x)"
- extra-finding: `common/dialer/default.go:136:24` modernize (vxc-migrate only): "newexpr: call of Ptr(x) can be simplified to new(x)"
- exit-code: lint exit 0 (golangci-lint) vs 1 (vxlint)

Configuration gaps reported by migrate:

- vxlint migrate: gci unsupported: formatter: delegated to golangci-lint, which reports unformatted files; vxfmt formats with it
- vxlint migrate: gofumpt unsupported: formatter: delegated to golangci-lint, which reports unformatted files; vxfmt formats with it
- vxlint migrate: exclusions.generated unsupported: a .vxlint.yml has no such key: vxlint's own rules skip the files with go/ast's generated marker and the typ...
- vxc.yml: no max-same-issues or max-issues-per-linter written: golangci-lint caps at 3 per message and 50 per linter unless the config sets them, vxlint does ...

## evanw/esbuild, vxc-readthrough

Commit `f6058f8364fe7ab91ca57a83e02577ed74c9cae4`, verdict **different**, 0 findings matched exactly.

Largest differences (class/linter: count):

- extra-finding/doc-comment: 8297
- missing-finding/staticcheck: 89
- missing-finding/errcheck: 32
- extra-finding/clock-seam: 24
- missing-finding/govet: 15
- missing-finding/unused: 8
- missing-finding/ineffassign: 7
- extra-finding/layout: 5

Samples:

- missing-finding: `cmd/esbuild/main_other.go:22:13` errcheck (golangci only): "Error return value of `trace.Start` is not checked"
- missing-finding: `cmd/esbuild/main_other.go:25:10` errcheck (golangci only): "Error return value of `f.Close` is not checked"
- missing-finding: `cmd/esbuild/main_other.go:41:10` errcheck (golangci only): "Error return value of `f.Close` is not checked"
- extra-finding: `cmd/esbuild/main.go:17:2` doc-comment (vxc-readthrough only): "inline comment: delete it, or fold real knowledge into the doc comment of an exported symbol"
- extra-finding: `cmd/esbuild/main.go:172:2` doc-comment (vxc-readthrough only): "inline comment: delete it, or fold real knowledge into the doc comment of an exported symbol"
- extra-finding: `cmd/esbuild/main.go:176:3` doc-comment (vxc-readthrough only): "inline comment: delete it, or fold real knowledge into the doc comment of an exported symbol"

## evanw/esbuild, vxc-migrate

Commit `f6058f8364fe7ab91ca57a83e02577ed74c9cae4`, verdict **different**, 0 findings matched exactly.

Largest differences (class/linter: count):

- extra-finding/doc-comment: 8297
- missing-finding/staticcheck: 89
- missing-finding/errcheck: 32
- extra-finding/clock-seam: 24
- missing-finding/govet: 15
- missing-finding/unused: 8
- missing-finding/ineffassign: 7
- extra-finding/layout: 5

Samples:

- missing-finding: `cmd/esbuild/main_other.go:22:13` errcheck (golangci only): "Error return value of `trace.Start` is not checked"
- missing-finding: `cmd/esbuild/main_other.go:25:10` errcheck (golangci only): "Error return value of `f.Close` is not checked"
- missing-finding: `cmd/esbuild/main_other.go:41:10` errcheck (golangci only): "Error return value of `f.Close` is not checked"
- extra-finding: `cmd/esbuild/main.go:17:2` doc-comment (vxc-migrate only): "inline comment: delete it, or fold real knowledge into the doc comment of an exported symbol"
- extra-finding: `cmd/esbuild/main.go:172:2` doc-comment (vxc-migrate only): "inline comment: delete it, or fold real knowledge into the doc comment of an exported symbol"
- extra-finding: `cmd/esbuild/main.go:176:3` doc-comment (vxc-migrate only): "inline comment: delete it, or fold real knowledge into the doc comment of an exported symbol"

## go-gorm/gorm, vxc-readthrough

Commit `ead4e04ba7c6a49654649131e587133b1d9f3eca`, verdict **identical**, 510 findings matched exactly.

## go-gorm/gorm, vxc-migrate

Commit `ead4e04ba7c6a49654649131e587133b1d9f3eca`, verdict **identical**, 510 findings matched exactly.

Configuration gaps reported by migrate:

- vxlint migrate: gofumpt unsupported: formatter: delegated to golangci-lint, which reports unformatted files; vxfmt formats with it
- vxlint migrate: goimports unsupported: formatter: vxc lint runs it natively through vxfmt; vxlint alone delegates it to golangci-lint
- vxc.yml: no max-same-issues or max-issues-per-linter written: golangci-lint caps at 3 per message and 50 per linter unless the config sets them, vxlint does ...
- golangci-lint run reports 5 unformatted files as findings; with vxc.yml the formatters move to fmt: and vxlint reports none (the fmt comparison covers them)

## aquasecurity/trivy, vxc-readthrough

Commit `e7c7720564f96b2c53b9837c95f6431f3a5690a1`, verdict **identical**, 0 findings matched exactly.

## aquasecurity/trivy, vxc-migrate

Commit `e7c7720564f96b2c53b9837c95f6431f3a5690a1`, verdict **different**, 0 findings matched exactly.

Largest differences (class/linter: count):

- generated-file/modernize: 90
- generated-file/gocritic: 37
- generated-file/usestdlibvars: 8
- generated-file/gocyclo: 3
- exit-code/exit: 1
- generated-file/staticcheck: 1

Samples:

- generated-file: `pkg/iac/scanners/terraformplan/snapshot/planproto/planfile.pb.go:158:87` modernize (vxc-migrate only): "any: interface{} can be replaced by any"
- generated-file: `pkg/iac/scanners/terraformplan/snapshot/planproto/planfile.pb.go:179:103` modernize (vxc-migrate only): "any: interface{} can be replaced by any"
- generated-file: `pkg/iac/scanners/terraformplan/snapshot/planproto/planfile.pb.go:191:103` modernize (vxc-migrate only): "any: interface{} can be replaced by any"
- exit-code: lint exit 0 (golangci-lint) vs 1 (vxlint)

Configuration gaps reported by migrate:

- vxlint migrate: gci unsupported: formatter: delegated to golangci-lint, which reports unformatted files; vxfmt formats with it
- vxlint migrate: gofmt unsupported: formatter: vxc lint runs it natively through vxfmt; vxlint alone delegates it to golangci-lint
- vxlint migrate: formatters.exclusions.generated unsupported: golangci-lint run does not apply it; vxfmt reads it for formatting
- vxlint migrate: exclusions.generated unsupported: a .vxlint.yml has no such key: vxlint's own rules skip the files with go/ast's generated marker and the typ...

## The-Vibe-Company/quivr, vxc-readthrough

Commit `40794762ba9acbf9d460d6325f29c6bc5ac33211`, verdict **different**, 0 findings matched exactly.

Largest differences (class/linter: count):

- extra-finding/doc-comment: 4798
- extra-finding/forbidigo: 730
- missing-finding/errcheck: 446
- extra-finding/clock-seam: 159
- missing-finding/staticcheck: 78
- extra-finding/env-root: 22
- extra-finding/layout: 11
- missing-finding/ineffassign: 8

Samples:

- missing-finding: `cmd/quivr-plugin-api/main.go:106:10` staticcheck (golangci only): "ST1005: error strings should not be capitalized"
- missing-finding: `cmd/quivr/main.go:34:90` staticcheck (golangci only): "QF1001: could apply De Morgan's law"
- missing-finding: `cmd/quivr/main_test.go:29:20` errcheck (golangci only): "Error return value of `output.Close` is not checked"
- extra-finding: `client/compat.go:3:1` doc-comment (vxc-readthrough only): "doc comment has 4 lines, the limit is 2"
- extra-finding: `client/compat.go:9:1` doc-comment (vxc-readthrough only): "doc comment has 4 lines, the limit is 2"
- extra-finding: `client/compat.go:15:1` doc-comment (vxc-readthrough only): "doc comment has 3 lines, the limit is 2"

## The-Vibe-Company/quivr, vxc-migrate

Commit `40794762ba9acbf9d460d6325f29c6bc5ac33211`, verdict **different**, 0 findings matched exactly.

Largest differences (class/linter: count):

- extra-finding/doc-comment: 4798
- extra-finding/forbidigo: 730
- missing-finding/errcheck: 446
- extra-finding/clock-seam: 159
- missing-finding/staticcheck: 78
- extra-finding/env-root: 22
- extra-finding/layout: 11
- missing-finding/ineffassign: 8

Samples:

- missing-finding: `cmd/quivr-plugin-api/main.go:106:10` staticcheck (golangci only): "ST1005: error strings should not be capitalized"
- missing-finding: `cmd/quivr/main.go:34:90` staticcheck (golangci only): "QF1001: could apply De Morgan's law"
- missing-finding: `cmd/quivr/main_test.go:29:20` errcheck (golangci only): "Error return value of `output.Close` is not checked"
- extra-finding: `client/compat.go:3:1` doc-comment (vxc-migrate only): "doc comment has 4 lines, the limit is 2"
- extra-finding: `client/compat.go:9:1` doc-comment (vxc-migrate only): "doc comment has 4 lines, the limit is 2"
- extra-finding: `client/compat.go:15:1` doc-comment (vxc-migrate only): "doc comment has 3 lines, the limit is 2"

## tailscale/tailscale, vxc-readthrough

Commit `091ebe8543c48a8e6cca3cd2766be4e390ce991a`, verdict **identical**, 44 findings matched exactly.

## tailscale/tailscale, vxc-migrate

Commit `091ebe8543c48a8e6cca3cd2766be4e390ce991a`, verdict **different**, 41 findings matched exactly.

Largest differences (class/linter: count):

- extra-finding/doc-comment: 31645
- missing-finding/misspell: 2
- missing-finding/govet: 1

Samples:

- missing-finding: `cmd/tailscaled/tailscaled.go:173:31` misspell (golangci only): "`hardlinked` is a misspelling of `hardline`"
- missing-finding: `util/syspolicy/setting/snapshot.go:238:12` govet (golangci only): "inline: cannot inline: type parameter inference is not yet supported"
- missing-finding: `wgengine/netstack/netstack.go:928:10` misspell (golangci only): "`currenly` is a misspelling of `currently`"
- extra-finding: `appc/appconnector.go:4:1` doc-comment (vxc-migrate only): "doc comment has 6 lines, the limit is 2"
- extra-finding: `appc/appconnector.go:33:1` doc-comment (vxc-migrate only): "doc comment on unexported rateLogger: delete it, the name and the test carry the intent"
- extra-finding: `appc/appconnector.go:106:2` doc-comment (vxc-migrate only): "inline comment: delete it, or fold real knowledge into the doc comment of an exported symbol"

Configuration gaps reported by migrate:

- vxlint migrate: gofmt unsupported: formatter: vxc lint runs it natively through vxfmt; vxlint alone delegates it to golangci-lint
- vxlint migrate: goimports unsupported: formatter: vxc lint runs it natively through vxfmt; vxlint alone delegates it to golangci-lint
- vxlint migrate: formatters.exclusions.generated unsupported: golangci-lint run does not apply it; vxfmt reads it for formatting
- vxlint migrate: exclusions.generated unsupported: a .vxlint.yml has no such key: vxlint's own rules skip the files with go/ast's generated marker and the typ...
- vxlint migrate: staticcheck partial: the enabled ST1000, ST1020, ST1021 or ST1022 map to doc-comment
- vxlint migrate: staticcheck unsupported: no SA, S1, QF or other ST check is migrated; keep running staticcheck
- vxc.yml: no max-same-issues or max-issues-per-linter written: golangci-lint caps at 3 per message and 50 per linter unless the config sets them, vxlint does ...
- golangci-lint run reports 10 unformatted files as findings; with vxc.yml the formatters move to fmt: and vxlint reports none (the fmt comparison covers them)

## docker/compose, vxc-readthrough

Commit `60046ef6022f64924562cb01806aaee0353ea5a1`, verdict **different**, 0 findings matched exactly.

Largest differences (class/linter: count):

- extra-finding/forbidigo: 2
- extra-finding/nolintlint: 2
- exit-code/exit: 1

Samples:

- extra-finding: `internal/images/images_test.go:66:2` nolintlint (vxc-readthrough only): "directive `//nolint:forbidigo // This creates a context type for gomock matching, n...
- extra-finding: `internal/images/images_test.go:67:46` forbidigo (vxc-readthrough only): "use of `context.Background` forbidden because \"in tests, use t.Context() instead o...
- extra-finding: `pkg/compose/kill_test.go:142:2` nolintlint (vxc-readthrough only): "directive `//nolint:forbidigo // This creates a context type for gomock matching, not fo...
- exit-code: lint exit 0 (golangci-lint) vs 1 (vxlint)

## docker/compose, vxc-migrate

Commit `60046ef6022f64924562cb01806aaee0353ea5a1`, verdict **different**, 0 findings matched exactly.

Largest differences (class/linter: count):

- generated-file/dupl: 16
- extra-finding/forbidigo: 2
- extra-finding/nolintlint: 2
- exit-code/exit: 1

Samples:

- extra-finding: `internal/images/images_test.go:66:2` nolintlint (vxc-migrate only): "directive `//nolint:forbidigo // This creates a context type for gomock matching, not f...
- extra-finding: `internal/images/images_test.go:67:46` forbidigo (vxc-migrate only): "use of `context.Background` forbidden because \"in tests, use t.Context() instead of co...
- generated-file: `internal/jobsapi/protogen/wire.gen.go:75:0` dupl (vxc-migrate only): "75-129 lines are duplicate of `internal/jobsapi/protogen/wire.gen.go:89-143`"
- generated-file: `internal/jobsapi/protogen/wire.gen.go:89:0` dupl (vxc-migrate only): "89-143 lines are duplicate of `internal/jobsapi/protogen/wire.gen.go:103-157`"
- generated-file: `internal/jobsapi/protogen/wire.gen.go:103:0` dupl (vxc-migrate only): "103-157 lines are duplicate of `internal/jobsapi/protogen/wire.gen.go:117-171`"
- extra-finding: `pkg/compose/kill_test.go:142:2` nolintlint (vxc-migrate only): "directive `//nolint:forbidigo // This creates a context type for gomock matching, not for ac...
- exit-code: lint exit 0 (golangci-lint) vs 1 (vxlint)

Configuration gaps reported by migrate:

- vxlint migrate: gci unsupported: formatter: delegated to golangci-lint, which reports unformatted files; vxfmt formats with it
- vxlint migrate: gofumpt unsupported: formatter: delegated to golangci-lint, which reports unformatted files; vxfmt formats with it
- vxlint migrate: formatters.exclusions.generated unsupported: golangci-lint run does not apply it; vxfmt reads it for formatting
- vxlint migrate: exclusions.generated unsupported: a .vxlint.yml has no such key: vxlint's own rules skip the files with go/ast's generated marker and the typ...

## harness/harness, vxc-readthrough

Commit `494686becbacbe1d78dd5e45d03d8639cd8dc0be`, verdict **identical**, 1 findings matched exactly.

## harness/harness, vxc-migrate

Commit `494686becbacbe1d78dd5e45d03d8639cd8dc0be`, verdict **different**, 0 findings matched exactly.

Largest differences (class/linter: count):

- extra-finding/goconst: 1763
- generated-file/godot: 330
- generated-file/usestdlibvars: 277
- extra-finding/noctx: 178
- extra-finding/contextcheck: 153
- extra-finding/govet: 92
- generated-file/errcheck: 91
- extra-finding/gosec: 73

Samples:

- missing-linter: `web/dist.go:34:12` typecheck (golangci only): "pattern dist/*: no matching files found"
- extra-finding: `app/api/auth/hnd_auth_resources_test.go:36:37` goconst (vxc-migrate only): "string `root` has 4 occurrences, make it a constant"
- extra-finding: `app/api/auth/hnd_auth_test.go:114:35` goconst (vxc-migrate only): "string `root` has 4 occurrences, make it a constant"
- extra-finding: `app/api/controller/check/check_report_test.go:239:17` goconst (vxc-migrate only): "string `check1` has 12 occurrences, make it a constant"
- generated-file: `cmd/gitness/wire_gen.go:216:45` contextcheck (vxc-migrate only): "Function `ProvideRedis->newRedisClient->NewFailoverClient->newConnPool->NewConnPool->check...
- generated-file: `cmd/gitness/wire_gen.go:765:53` contextcheck (vxc-migrate only): "Function `ProvideExecutionRunner->NewExecutionRunner->GetLookupFn` should pass the context...
- generated-file: `mocks/git/interface.go:17:1` godot (vxc-migrate only): "Comment should end in a period"

Configuration gaps reported by migrate:

- vxlint migrate: gci unsupported: formatter: delegated to golangci-lint, which reports unformatted files; vxfmt formats with it
- vxlint migrate: goimports unsupported: formatter: vxc lint runs it natively through vxfmt; vxlint alone delegates it to golangci-lint
- vxlint migrate: tagliatelle unsupported: keep running golangci-lint for it
- vxlint migrate: formatters.exclusions.generated unsupported: golangci-lint run does not apply it; vxfmt reads it for formatting
- vxlint migrate: exclusions.generated unsupported: a .vxlint.yml has no such key: vxlint's own rules skip the files with go/ast's generated marker and the typ...

## istio/istio, vxc-readthrough

Commit `2692ea6e9eab87c513f5a105f106f9a18575d433`, verdict **different**, 0 findings matched exactly.

Largest differences (class/linter: count):

- extra-finding/doc-comment: 21035
- missing-finding/errcheck: 708
- extra-finding/forbidigo: 696
- missing-finding/staticcheck: 545
- extra-finding/clock-seam: 258
- extra-finding/layout: 255
- extra-finding/env-root: 67
- extra-finding/gochecknoinits: 58

Samples:

- missing-finding: `cni/pkg/cmd/root.go:293:13` staticcheck (golangci only): "QF1004: could use strings.ReplaceAll instead"
- missing-finding: `cni/pkg/install/cniconfig_linux_test.go:160:31` errcheck (golangci only): "Error return value of `unix.Close` is not checked"
- missing-finding: `cni/pkg/install/kubeconfig_test.go:35:14` errcheck (golangci only): "Error return value of `os.WriteFile` is not checked"
- extra-finding: `cni/cmd/install-cni/main.go:28:2` doc-comment (vxc-readthrough only): "inline comment: delete it, or fold real knowledge into the doc comment of an exported...
- extra-finding: `cni/cmd/istio-cni/main.go:38:2` doc-comment (vxc-readthrough only): "inline comment: delete it, or fold real knowledge into the doc comment of an exported s...
- extra-finding: `cni/cmd/istio-cni/main.go:44:3` doc-comment (vxc-readthrough only): "inline comment: delete it, or fold real knowledge into the doc comment of an exported s...
- generated-file: `pkg/config/analysis/msg/messages.gen.go:3:9` layout (vxc-readthrough only): "folder pkg/ is outside the layout: use app/, cmd/, port/, core/, service/, sche...
- generated-file: `pkg/config/schema/collections/collections.gen.go:5:9` layout (vxc-readthrough only): "folder pkg/ is outside the layout: use app/, cmd/, port/, core/, servi...
- generated-file: `pkg/config/schema/gvk/resources.gen.go:3:9` layout (vxc-readthrough only): "folder pkg/ is outside the layout: use app/, cmd/, port/, core/, service/, schem...

## istio/istio, vxc-migrate

Commit `2692ea6e9eab87c513f5a105f106f9a18575d433`, verdict **different**, 0 findings matched exactly.

Largest differences (class/linter: count):

- extra-finding/doc-comment: 21035
- missing-finding/errcheck: 708
- extra-finding/forbidigo: 696
- missing-finding/staticcheck: 545
- extra-finding/clock-seam: 258
- extra-finding/layout: 255
- extra-finding/env-root: 67
- extra-finding/gochecknoinits: 58

Samples:

- missing-finding: `cni/pkg/cmd/root.go:293:13` staticcheck (golangci only): "QF1004: could use strings.ReplaceAll instead"
- missing-finding: `cni/pkg/install/cniconfig_linux_test.go:160:31` errcheck (golangci only): "Error return value of `unix.Close` is not checked"
- missing-finding: `cni/pkg/install/kubeconfig_test.go:35:14` errcheck (golangci only): "Error return value of `os.WriteFile` is not checked"
- extra-finding: `cni/cmd/install-cni/main.go:28:2` doc-comment (vxc-migrate only): "inline comment: delete it, or fold real knowledge into the doc comment of an exported sym...
- extra-finding: `cni/cmd/istio-cni/main.go:38:2` doc-comment (vxc-migrate only): "inline comment: delete it, or fold real knowledge into the doc comment of an exported symbol"
- extra-finding: `cni/cmd/istio-cni/main.go:44:3` doc-comment (vxc-migrate only): "inline comment: delete it, or fold real knowledge into the doc comment of an exported symbol"
- generated-file: `pkg/config/analysis/msg/messages.gen.go:3:9` layout (vxc-migrate only): "folder pkg/ is outside the layout: use app/, cmd/, port/, core/, service/, schema/,...
- generated-file: `pkg/config/schema/collections/collections.gen.go:5:9` layout (vxc-migrate only): "folder pkg/ is outside the layout: use app/, cmd/, port/, core/, service/,...
- generated-file: `pkg/config/schema/gvk/resources.gen.go:3:9` layout (vxc-migrate only): "folder pkg/ is outside the layout: use app/, cmd/, port/, core/, service/, schema/, ...

## glanceapp/glance, vxc-readthrough

Commit `53aec7f392ca72143870dcb45526ec7c80a68f32`, verdict **different**, 0 findings matched exactly.

Largest differences (class/linter: count):

- extra-finding/doc-comment: 127
- extra-finding/forbidigo: 43
- extra-finding/clock-seam: 37
- missing-finding/errcheck: 29
- missing-finding/staticcheck: 15
- extra-finding/depguard: 5
- extra-finding/env-root: 2
- extra-finding/layout: 1

Samples:

- missing-finding: `internal/glance/auth.go:299:10` errcheck (golangci only): "Error return value of `w.Write` is not checked"
- missing-finding: `internal/glance/auth.go:338:10` errcheck (golangci only): "Error return value of `w.Write` is not checked"
- missing-finding: `internal/glance/auth.go:342:9` errcheck (golangci only): "Error return value of `w.Write` is not checked"
- extra-finding: `internal/glance/auth.go:13:2` depguard (vxc-readthrough only): "import 'log' is not allowed from list 'one-logger': use log/slog"
- extra-finding: `internal/glance/auth.go:23:7` doc-comment (vxc-readthrough only): "exported AUTH_SESSION_COOKIE_NAME has no doc comment"
- extra-finding: `internal/glance/auth.go:24:7` doc-comment (vxc-readthrough only): "exported AUTH_RATE_LIMIT_WINDOW has no doc comment"

## glanceapp/glance, vxc-migrate

Commit `53aec7f392ca72143870dcb45526ec7c80a68f32`, verdict **different**, 0 findings matched exactly.

Largest differences (class/linter: count):

- extra-finding/doc-comment: 127
- extra-finding/forbidigo: 43
- extra-finding/clock-seam: 37
- missing-finding/errcheck: 29
- missing-finding/staticcheck: 15
- extra-finding/depguard: 5
- extra-finding/env-root: 2
- extra-finding/layout: 1

Samples:

- missing-finding: `internal/glance/auth.go:299:10` errcheck (golangci only): "Error return value of `w.Write` is not checked"
- missing-finding: `internal/glance/auth.go:338:10` errcheck (golangci only): "Error return value of `w.Write` is not checked"
- missing-finding: `internal/glance/auth.go:342:9` errcheck (golangci only): "Error return value of `w.Write` is not checked"
- extra-finding: `internal/glance/auth.go:13:2` depguard (vxc-migrate only): "import 'log' is not allowed from list 'one-logger': use log/slog"
- extra-finding: `internal/glance/auth.go:23:7` doc-comment (vxc-migrate only): "exported AUTH_SESSION_COOKIE_NAME has no doc comment"
- extra-finding: `internal/glance/auth.go:24:7` doc-comment (vxc-migrate only): "exported AUTH_RATE_LIMIT_WINDOW has no doc comment"

## Tencent/WeKnora, vxc-readthrough

Commit `c3786353b79b0541ebd5c37b40b6fbd905053ef6`, verdict **different**, 0 findings matched exactly.

Largest differences (class/linter: count):

- missing-finding/lll: 2217
- missing-finding/errcheck: 1361
- missing-finding/revive: 1359
- missing-finding/staticcheck: 196
- formatter/gofumpt: 67
- missing-finding/unused: 31
- missing-finding/ineffassign: 11
- exit-code/exit: 2

Samples:

- missing-finding: `cmd/desktop/app.go:1:1` revive (golangci only): "package-comments: should have a package comment"
- missing-finding: `cmd/desktop/app.go:37:24` revive (golangci only): "unused-parameter: parameter 'ctx' seems to be unused, consider removing or renaming it as _"
- missing-finding: `cmd/desktop/app.go:59:1` lll (golangci only): "The line is 165 characters long, which exceeds the maximum of 120 characters."
- formatter: `internal/agent/skills/loader.go:283:1` gofumpt (golangci only): "File is not properly formatted"
- formatter: `internal/agent/skills/manager.go:42:1` gofumpt (golangci only): "File is not properly formatted"
- formatter: `internal/agent/skills/shell_staging_test.go:69:1` gofumpt (golangci only): "File is not properly formatted"
- exit-code: vxc-readthrough failed: lint exited 3 ; github.com/versatile-sh/vxc/lint/typed.(*node).analyze.func1()
- exit-code: lint exit 1 (golangci-lint) vs 3 (vxlint); vxc-readthrough: github.com/versatile-sh/vxc/lint/typed.(*node).analyze.func1()

Error: vxc-readthrough: github.com/versatile-sh/vxc/lint/typed.(*node).analyze.func1()

Error: vxc-readthrough: github.com/versatile-sh/vxc/lint/typed/node.go:648 +0x825

Error: vxc-readthrough: sync.(*WaitGroup).Go.func1()

Error: vxc-readthrough: sync/waitgroup.go:258 +0x4a

Error: vxc-readthrough: created by sync.(*WaitGroup).Go in goroutine 3930

Error: vxc-readthrough: sync/waitgroup.go:238 +0x7d

## Tencent/WeKnora, vxc-migrate

Commit `c3786353b79b0541ebd5c37b40b6fbd905053ef6`, verdict **different**, 0 findings matched exactly.

Largest differences (class/linter: count):

- missing-finding/lll: 2217
- missing-finding/errcheck: 1361
- missing-finding/revive: 1359
- missing-finding/staticcheck: 196
- missing-finding/unused: 31
- missing-finding/ineffassign: 11
- exit-code/exit: 2
- missing-finding/govet: 2

Samples:

- missing-finding: `cmd/desktop/app.go:1:1` revive (golangci only): "package-comments: should have a package comment"
- missing-finding: `cmd/desktop/app.go:37:24` revive (golangci only): "unused-parameter: parameter 'ctx' seems to be unused, consider removing or renaming it as _"
- missing-finding: `cmd/desktop/app.go:59:1` lll (golangci only): "The line is 165 characters long, which exceeds the maximum of 120 characters."
- exit-code: vxc-migrate failed: lint exited 3 ; github.com/versatile-sh/vxc/lint/typed/node.go:648 +0x825
- exit-code: lint exit 1 (golangci-lint) vs 3 (vxlint); vxc-migrate: github.com/versatile-sh/vxc/lint/typed/node.go:648 +0x825

Configuration gaps reported by migrate:

- vxlint migrate: gofmt unsupported: formatter: vxc lint runs it natively through vxfmt; vxlint alone delegates it to golangci-lint
- vxlint migrate: gofumpt unsupported: formatter: delegated to golangci-lint, which reports unformatted files; vxfmt formats with it
- vxc.yml: no max-same-issues or max-issues-per-linter written: golangci-lint caps at 3 per message and 50 per linter unless the config sets them, vxlint does ...
- golangci-lint run reports 68 unformatted files as findings; with vxc.yml the formatters move to fmt: and vxlint reports none (the fmt comparison covers them)

Error: vxc-migrate: github.com/versatile-sh/vxc/lint/typed/node.go:648 +0x825

Error: vxc-migrate: sync.(*WaitGroup).Go.func1()

Error: vxc-migrate: sync/waitgroup.go:258 +0x4a

Error: vxc-migrate: created by sync.(*WaitGroup).Go in goroutine 3882

Error: vxc-migrate: sync/waitgroup.go:238 +0x7d

Error: vxc-migrate: files=3538 excluded=46 bytes=30118488 findings=5185 errors=0 warnings=0 cached=0

## IceWhaleTech/CasaOS, vxc-readthrough

Commit `e099dd6b4982a264663df2536a55bfea2ae5448a`, verdict **different**, 0 findings matched exactly.

Largest differences (class/linter: count):

- extra-finding/doc-comment: 1012
- extra-finding/forbidigo: 50
- extra-finding/depguard: 31
- extra-finding/layout: 19
- extra-finding/clock-seam: 17
- extra-finding/gochecknoinits: 5
- missing-finding/typecheck: 1

Samples:

- missing-finding: `common/message.go:4:2` typecheck (golangci only): "could not import github.com/IceWhaleTech/CasaOS/codegen/message_bus (common/message.go:4:2: no required m...
- extra-finding: `cmd/migration-tool/log.go:8:6` doc-comment (vxc-readthrough only): "exported Logger has no doc comment"
- extra-finding: `cmd/migration-tool/log.go:16:6` doc-comment (vxc-readthrough only): "exported NewLogger has no doc comment"
- extra-finding: `cmd/migration-tool/log.go:25:18` doc-comment (vxc-readthrough only): "exported Debug has no doc comment"

## IceWhaleTech/CasaOS, vxc-migrate

Commit `e099dd6b4982a264663df2536a55bfea2ae5448a`, verdict **different**, 0 findings matched exactly.

Largest differences (class/linter: count):

- extra-finding/doc-comment: 1012
- extra-finding/forbidigo: 50
- extra-finding/depguard: 31
- extra-finding/layout: 19
- extra-finding/clock-seam: 17
- extra-finding/gochecknoinits: 5
- missing-finding/typecheck: 1

Samples:

- missing-finding: `common/message.go:4:2` typecheck (golangci only): "could not import github.com/IceWhaleTech/CasaOS/codegen/message_bus (common/message.go:4:2: no required m...
- extra-finding: `cmd/migration-tool/log.go:8:6` doc-comment (vxc-migrate only): "exported Logger has no doc comment"
- extra-finding: `cmd/migration-tool/log.go:16:6` doc-comment (vxc-migrate only): "exported NewLogger has no doc comment"
- extra-finding: `cmd/migration-tool/log.go:25:18` doc-comment (vxc-migrate only): "exported Debug has no doc comment"

## 1Panel-dev/1Panel, vxc-readthrough

Commit `f179365b812f7c9de96bbf4c3ee5a1cffdf5afea`, verdict **different**, 0 findings matched exactly.

Largest differences (class/linter: count):

- extra-finding/doc-comment: 6589
- extra-finding/layout: 226
- extra-finding/forbidigo: 117
- extra-finding/clock-seam: 76
- extra-finding/env-root: 18
- extra-finding/depguard: 14
- extra-finding/gochecknoinits: 1
- missing-finding/typecheck: 1

Samples:

- missing-finding: `utils/vm/helper/embedded_amd64.go:7:12` typecheck (golangci only): "pattern bin/1panel-kvm-amd64: no matching files found"
- extra-finding: `app/api/v2/agents.go:9:1` doc-comment (vxc-readthrough only): "doc comment has 8 lines, the limit is 2"
- extra-finding: `app/api/v2/agents.go:30:1` doc-comment (vxc-readthrough only): "doc comment has 8 lines, the limit is 2"
- extra-finding: `app/api/v2/agents.go:51:1` doc-comment (vxc-readthrough only): "doc comment has 8 lines, the limit is 2"

## 1Panel-dev/1Panel, vxc-migrate

Commit `f179365b812f7c9de96bbf4c3ee5a1cffdf5afea`, verdict **different**, 0 findings matched exactly.

Largest differences (class/linter: count):

- extra-finding/doc-comment: 6589
- extra-finding/layout: 226
- extra-finding/forbidigo: 117
- extra-finding/clock-seam: 76
- extra-finding/env-root: 18
- extra-finding/depguard: 14
- extra-finding/gochecknoinits: 1
- missing-finding/typecheck: 1

Samples:

- missing-finding: `utils/vm/helper/embedded_amd64.go:7:12` typecheck (golangci only): "pattern bin/1panel-kvm-amd64: no matching files found"
- extra-finding: `app/api/v2/agents.go:9:1` doc-comment (vxc-migrate only): "doc comment has 8 lines, the limit is 2"
- extra-finding: `app/api/v2/agents.go:30:1` doc-comment (vxc-migrate only): "doc comment has 8 lines, the limit is 2"
- extra-finding: `app/api/v2/agents.go:51:1` doc-comment (vxc-migrate only): "doc comment has 8 lines, the limit is 2"

## restic/restic, vxc-readthrough

Commit `e63cb63ba646722feda730d44210b3361e6f9dcc`, verdict **identical**, 0 findings matched exactly.

## restic/restic, vxc-migrate

Commit `e63cb63ba646722feda730d44210b3361e6f9dcc`, verdict **identical**, 0 findings matched exactly.

Configuration gaps reported by migrate:

- vxlint migrate: gofmt unsupported: formatter: vxc lint runs it natively through vxfmt; vxlint alone delegates it to golangci-lint
- vxc.yml: no max-same-issues or max-issues-per-linter written: golangci-lint caps at 3 per message and 50 per linter unless the config sets them, vxlint does ...

## wailsapp/wails, vxc-readthrough

Commit `bb5f5a6f603f846719079d4d2ab71b8c6cb25632`, verdict **identical**, 1 findings matched exactly.

## wailsapp/wails, vxc-migrate

Commit `bb5f5a6f603f846719079d4d2ab71b8c6cb25632`, verdict **different**, 1 findings matched exactly.

Largest differences (class/linter: count):

- formatter/fmt: 114
- exit-code/exit: 2

Samples:

- formatter: `cmd/wails/internal/dev/dev.go`: golangci-lint fmt changes it, vxfmt does not
- formatter: `cmd/wails/internal/dev/watcher_test.go`: golangci-lint fmt changes it, vxfmt does not
- formatter: `examples/customlayout/cmd/customlayout/main.go`: golangci-lint fmt changes it, vxfmt does not
- exit-code: vxc-migrate failed: fmt exited 2 ; vxfmt migrate: exited 1 
- exit-code: fmt exit 0 (golangci-lint fmt) vs 2 (vxfmt)

Configuration gaps reported by migrate:

- vxlint migrate: errcheck partial: runs with golangci-lint's default settings: errcheck settings: json: unknown field "ignore"
- vxlint migrate: (every other linter) unsupported: enable-all or default all turns on linters vxlint does not have
- vxlint migrate: run.modules-download-mode unsupported: vxlint does not set -mod; export GOFLAGS=-mod=<mode> for the packages it loads
- vxc.yml: no max-same-issues or max-issues-per-linter written: golangci-lint caps at 3 per message and 50 per linter unless the config sets them, vxlint does ...

Error: vxc-migrate: vxfmt migrate: exited 1 

## hashicorp/vault, vxc-readthrough

Commit `b996f58fa69463d5582d6924b4c68cb7c88c78d5`, verdict **different**, 4008 findings matched exactly.

Largest differences (class/linter: count):

- extra-finding/staticcheck: 30
- missing-finding/staticcheck: 30
- message/staticcheck: 12

Samples:

- message: `http/forwarding_test.go:175:15` staticcheck: golangci-lint "ST1023: should omit type *uint32 from declaration; it will be inferred from the right-hand side"...
- message: `http/forwarding_test.go:176:20` staticcheck: golangci-lint "ST1023: should omit type *uint32 from declaration; it will be inferred from the right-hand side"...
- message: `http/forwarding_test.go:177:14` staticcheck: golangci-lint "ST1023: should omit type *int32 from declaration; it will be inferred from the right-hand side" ...
- missing-finding: `builtin/logical/database/backend_test.go:844:58` staticcheck (golangci only): "SA1012: do not pass a nil Context, even if a function permits it; pass contex...
- missing-finding: `builtin/logical/database/backend_test.go:942:57` staticcheck (golangci only): "SA1012: do not pass a nil Context, even if a function permits it; pass contex...
- missing-finding: `builtin/logical/database/backend_test.go:1038:52` staticcheck (golangci only): "SA1012: do not pass a nil Context, even if a function permits it; pass conte...
- extra-finding: `builtin/logical/database/backend_test.go:844:2` staticcheck (vxc-readthrough only): "SA4006: this value of credsResp is never used"
- extra-finding: `builtin/logical/database/backend_test.go:942:2` staticcheck (vxc-readthrough only): "SA4006: this value of credsResp is never used"
- extra-finding: `builtin/logical/database/backend_test.go:1038:2` staticcheck (vxc-readthrough only): "SA4006: this value of resp is never used"

## hashicorp/vault, vxc-migrate

Commit `b996f58fa69463d5582d6924b4c68cb7c88c78d5`, verdict **different**, 4008 findings matched exactly.

Largest differences (class/linter: count):

- extra-finding/staticcheck: 30
- missing-finding/staticcheck: 30
- message/staticcheck: 12
- exit-code/exit: 2
- generated-file/staticcheck: 2

Samples:

- message: `http/forwarding_test.go:175:15` staticcheck: golangci-lint "ST1023: should omit type *uint32 from declaration; it will be inferred from the right-hand side"...
- message: `http/forwarding_test.go:176:20` staticcheck: golangci-lint "ST1023: should omit type *uint32 from declaration; it will be inferred from the right-hand side"...
- message: `http/forwarding_test.go:177:14` staticcheck: golangci-lint "ST1023: should omit type *int32 from declaration; it will be inferred from the right-hand side" ...
- missing-finding: `builtin/logical/database/backend_test.go:844:58` staticcheck (golangci only): "SA1012: do not pass a nil Context, even if a function permits it; pass contex...
- missing-finding: `builtin/logical/database/backend_test.go:942:57` staticcheck (golangci only): "SA1012: do not pass a nil Context, even if a function permits it; pass contex...
- missing-finding: `builtin/logical/database/backend_test.go:1038:52` staticcheck (golangci only): "SA1012: do not pass a nil Context, even if a function permits it; pass conte...
- extra-finding: `builtin/logical/database/backend_test.go:844:2` staticcheck (vxc-migrate only): "SA4006: this value of credsResp is never used"
- extra-finding: `builtin/logical/database/backend_test.go:942:2` staticcheck (vxc-migrate only): "SA4006: this value of credsResp is never used"
- extra-finding: `builtin/logical/database/backend_test.go:1038:2` staticcheck (vxc-migrate only): "SA4006: this value of resp is never used"
- generated-file: `vault/request_forwarding_service_grpc.pb.go:81:14` staticcheck (vxc-migrate only): "QF1008: could remove embedded field \"ClientStream\" from selector"
- generated-file: `vault/request_forwarding_service_grpc.pb.go:84:14` staticcheck (vxc-migrate only): "QF1008: could remove embedded field \"ClientStream\" from selector"
- exit-code: vxc-migrate failed: fmt exited 2 ; vxfmt migrate: exited 1 
- exit-code: fmt exit 0 (golangci-lint fmt) vs 2 (vxfmt)

Configuration gaps reported by migrate:

- vxlint migrate: formatters.exclusions.generated unsupported: golangci-lint run does not apply it; vxfmt reads it for formatting
- vxlint migrate: exclusions.generated unsupported: a .vxlint.yml has no such key: vxlint's own rules skip the files with go/ast's generated marker and the typ...
- vxc.yml: no max-same-issues or max-issues-per-linter written: golangci-lint caps at 3 per message and 50 per linter unless the config sets them, vxlint does ...

Error: vxc-migrate: vxfmt migrate: exited 1 

## seaweedfs/seaweedfs, vxc-readthrough

Commit `4cf028f6833763d56e25aa0c41daf60793c376f7`, verdict **different**, 0 findings matched exactly.

Largest differences (class/linter: count):

- extra-finding/doc-comment: 51330
- extra-finding/forbidigo: 7044
- extra-finding/clock-seam: 1315
- extra-finding/gochecknoinits: 271
- extra-finding/env-root: 74
- extra-finding/depguard: 31
- missing-finding/typecheck: 1

Samples:

- missing-finding: `weed/server/common.go:1:0` typecheck (golangci only): ": # github.com/seaweedfs/seaweedfs/weed/server [github.com/seaweedfs/seaweedfs/weed/server.test]\nwee...
- extra-finding: `cmd/weed-db/dbcmd.go:124:6` doc-comment (vxc-readthrough only): "exported Options has no doc comment"
- extra-finding: `cmd/weed-db/dbcmd.go:177:2` doc-comment (vxc-readthrough only): "inline comment: delete it, or fold real knowledge into the doc comment of an exported symbol"
- extra-finding: `cmd/weed-db/dbcmd.go:183:2` doc-comment (vxc-readthrough only): "inline comment: delete it, or fold real knowledge into the doc comment of an exported symbol"

## seaweedfs/seaweedfs, vxc-migrate

Commit `4cf028f6833763d56e25aa0c41daf60793c376f7`, verdict **different**, 0 findings matched exactly.

Largest differences (class/linter: count):

- extra-finding/doc-comment: 51330
- extra-finding/forbidigo: 7044
- extra-finding/clock-seam: 1315
- extra-finding/gochecknoinits: 271
- extra-finding/env-root: 74
- extra-finding/depguard: 31
- formatter/fmt: 18
- missing-finding/typecheck: 1

Samples:

- missing-finding: `weed/server/common.go:1:0` typecheck (golangci only): ": # github.com/seaweedfs/seaweedfs/weed/server [github.com/seaweedfs/seaweedfs/weed/server.test]\nwee...
- extra-finding: `cmd/weed-db/dbcmd.go:124:6` doc-comment (vxc-migrate only): "exported Options has no doc comment"
- extra-finding: `cmd/weed-db/dbcmd.go:177:2` doc-comment (vxc-migrate only): "inline comment: delete it, or fold real knowledge into the doc comment of an exported symbol"
- extra-finding: `cmd/weed-db/dbcmd.go:183:2` doc-comment (vxc-migrate only): "inline comment: delete it, or fold real knowledge into the doc comment of an exported symbol"
- formatter: `test/kafka/kafka-client-loadtest/internal/consumer/consumer.go`: vxfmt changes it, golangci-lint fmt does not
- formatter: `weed/filer/hbase/hbase_store_kv.go`: vxfmt changes it, golangci-lint fmt does not
- formatter: `weed/glog/glog.go`: vxfmt changes it, golangci-lint fmt does not

## binwiederhier/ntfy, vxc-readthrough

Commit `f2a23b1d3838372b70a6cadb0f0c236775d11269`, verdict **different**, 0 findings matched exactly.

Largest differences (class/linter: count):

- extra-finding/doc-comment: 4810
- extra-finding/forbidigo: 140
- extra-finding/clock-seam: 113
- extra-finding/gochecknoinits: 16
- extra-finding/depguard: 7
- extra-finding/layout: 3
- missing-finding/typecheck: 1

Samples:

- missing-finding: `test/server.go:5:2` typecheck (golangci only): "could not import heckel.io/ntfy/v2/server (server/server.go:169:13: pattern docs: no matching files found)"
- extra-finding: `action/action.go:32:54` doc-comment (vxc-readthrough only): "trailing comment: delete it, or move it into the doc comment"
- extra-finding: `action/action.go:33:54` doc-comment (vxc-readthrough only): "trailing comment: delete it, or move it into the doc comment"
- extra-finding: `action/action.go:42:1` doc-comment (vxc-readthrough only): "doc comment has 3 lines, the limit is 2"

## binwiederhier/ntfy, vxc-migrate

Commit `f2a23b1d3838372b70a6cadb0f0c236775d11269`, verdict **different**, 0 findings matched exactly.

Largest differences (class/linter: count):

- extra-finding/doc-comment: 4810
- extra-finding/forbidigo: 140
- extra-finding/clock-seam: 113
- extra-finding/gochecknoinits: 16
- extra-finding/depguard: 7
- extra-finding/layout: 3
- missing-finding/typecheck: 1

Samples:

- missing-finding: `test/server.go:5:2` typecheck (golangci only): "could not import heckel.io/ntfy/v2/server (server/server.go:169:13: pattern docs: no matching files found)"
- extra-finding: `action/action.go:32:54` doc-comment (vxc-migrate only): "trailing comment: delete it, or move it into the doc comment"
- extra-finding: `action/action.go:33:54` doc-comment (vxc-migrate only): "trailing comment: delete it, or move it into the doc comment"
- extra-finding: `action/action.go:42:1` doc-comment (vxc-migrate only): "doc comment has 3 lines, the limit is 2"

## derailed/k9s, vxc-readthrough

Commit `c732946a6da348ad1b4fdabd6b9bd0f8cd2d3804`, verdict **identical**, 0 findings matched exactly.

## derailed/k9s, vxc-migrate

Commit `c732946a6da348ad1b4fdabd6b9bd0f8cd2d3804`, verdict **identical**, 0 findings matched exactly.

Configuration gaps reported by migrate:

- vxlint migrate: gci unsupported: formatter: delegated to golangci-lint, which reports unformatted files; vxfmt formats with it
- vxlint migrate: gofmt unsupported: formatter: vxc lint runs it natively through vxfmt; vxlint alone delegates it to golangci-lint
- vxlint migrate: goimports unsupported: formatter: vxc lint runs it natively through vxfmt; vxlint alone delegates it to golangci-lint

## vxcontrol/pentagi, vxc-readthrough

Commit `cffed9485aa1cca70762cd08a57ac62a80406258`, verdict **identical**, 4 findings matched exactly.

## vxcontrol/pentagi, vxc-migrate

Commit `cffed9485aa1cca70762cd08a57ac62a80406258`, verdict **different**, 4 findings matched exactly.

Largest differences (class/linter: count):

- generated-file/errcheck: 114
- generated-file/staticcheck: 78
- formatter/fmt: 6
- exit-code/exit: 2

Samples:

- generated-file: `pkg/graph/generated.go:28424:12` errcheck (vxc-migrate only): "Error return value of `w.Write` is not checked"
- generated-file: `pkg/graph/generated.go:28426:12` errcheck (vxc-migrate only): "Error return value of `w.Write` is not checked"
- generated-file: `pkg/graph/generated.go:28428:12` errcheck (vxc-migrate only): "Error return value of `w.Write` is not checked"
- formatter: `pkg/docker/worker_spec.go`: golangci-lint fmt changes it, vxfmt does not
- formatter: `pkg/observability/langfuse/api/internal/caller_test.go`: golangci-lint fmt changes it, vxfmt does not
- formatter: `pkg/observability/langfuse/api/internal/error_decoder_test.go`: golangci-lint fmt changes it, vxfmt does not
- exit-code: vxc-migrate failed: fmt exited 2 ; vxfmt migrate: exited 1 
- exit-code: fmt exit 0 (golangci-lint fmt) vs 2 (vxfmt)

Configuration gaps reported by migrate:

- vxlint migrate: exclusions.generated unsupported: a .vxlint.yml has no such key: vxlint's own rules skip the files with go/ast's generated marker and the typ...

Error: vxc-migrate: vxfmt migrate: exited 1 

## v2fly/v2ray-core, vxc-readthrough

Commit `1a3ef0d307ce17fddafda88be5f24cc8c4d1c009`, verdict **different**, 0 findings matched exactly.

Largest differences (class/linter: count):

- extra-finding/doc-comment: 7702
- missing-finding/errcheck: 749
- extra-finding/forbidigo: 356
- extra-finding/gochecknoinits: 279
- extra-finding/layout: 275
- missing-finding/staticcheck: 265
- extra-finding/clock-seam: 64
- missing-finding/unused: 58

Samples:

- missing-finding: `app/commander/outbound.go:30:13` errcheck (golangci only): "Error return value of `conn.Close` is not checked"
- missing-finding: `app/commander/outbound.go:32:13` errcheck (golangci only): "Error return value of `conn.Close` is not checked"
- missing-finding: `app/commander/outbound.go:53:11` errcheck (golangci only): "Error return value of `c.Close` is not checked"
- extra-finding: `annotations.go:6:2` doc-comment (vxc-readthrough only): "doc comment has 7 lines, the limit is 2"
- extra-finding: `app/browserforwarder/config.pb.go:13:2` doc-comment (vxc-readthrough only): "doc comment on unexported _: delete it, the name and the test carry the intent"
- extra-finding: `app/browserforwarder/config.pb.go:15:2` doc-comment (vxc-readthrough only): "doc comment on unexported _: delete it, the name and the test carry the intent"

## v2fly/v2ray-core, vxc-migrate

Commit `1a3ef0d307ce17fddafda88be5f24cc8c4d1c009`, verdict **different**, 0 findings matched exactly.

Largest differences (class/linter: count):

- extra-finding/doc-comment: 7702
- missing-finding/errcheck: 749
- extra-finding/forbidigo: 356
- extra-finding/gochecknoinits: 279
- extra-finding/layout: 275
- missing-finding/staticcheck: 265
- extra-finding/clock-seam: 64
- missing-finding/unused: 58

Samples:

- missing-finding: `app/commander/outbound.go:30:13` errcheck (golangci only): "Error return value of `conn.Close` is not checked"
- missing-finding: `app/commander/outbound.go:32:13` errcheck (golangci only): "Error return value of `conn.Close` is not checked"
- missing-finding: `app/commander/outbound.go:53:11` errcheck (golangci only): "Error return value of `c.Close` is not checked"
- extra-finding: `annotations.go:6:2` doc-comment (vxc-migrate only): "doc comment has 7 lines, the limit is 2"
- extra-finding: `app/browserforwarder/config.pb.go:13:2` doc-comment (vxc-migrate only): "doc comment on unexported _: delete it, the name and the test carry the intent"
- extra-finding: `app/browserforwarder/config.pb.go:15:2` doc-comment (vxc-migrate only): "doc comment on unexported _: delete it, the name and the test carry the intent"

## github/github-mcp-server, vxc-readthrough

Commit `1a3b6a7a9151343200f3566ac24ea5db29f7319e`, verdict **identical**, 0 findings matched exactly.

## github/github-mcp-server, vxc-migrate

Commit `1a3b6a7a9151343200f3566ac24ea5db29f7319e`, verdict **different**, 0 findings matched exactly.

Largest differences (class/linter: count):

- exit-code/exit: 2

Samples:

- exit-code: vxc-migrate failed: fmt exited 2 ; vxfmt migrate: exited 1 
- exit-code: fmt exit 0 (golangci-lint fmt) vs 2 (vxfmt)

Configuration gaps reported by migrate:

- vxlint migrate: formatters.exclusions.generated unsupported: golangci-lint run does not apply it; vxfmt reads it for formatting
- vxlint migrate: exclusions.generated unsupported: a .vxlint.yml has no such key: vxlint's own rules skip the files with go/ast's generated marker and the typ...
- vxc.yml: no max-same-issues or max-issues-per-linter written: golangci-lint caps at 3 per message and 50 per linter unless the config sets them, vxlint does ...

Error: vxc-migrate: vxfmt migrate: exited 1 

## k3s-io/k3s, vxc-readthrough

Commit `9b575d910f0ac0052a199f8b86e0c6ccc7c22e47`, verdict **different**, 28 findings matched exactly.

Largest differences (class/linter: count):

- extra-finding/revive: 150

Samples:

- extra-finding: `cmd/k3s/main.go:188:4` revive (vxc-readthrough only): "unhandled-error: Unhandled error in call to function os.Setenv"
- extra-finding: `cmd/k3s/main.go:277:2` revive (vxc-readthrough only): "unhandled-error: Unhandled error in call to function os.MkdirAll"
- extra-finding: `cmd/k3s/main.go:301:2` revive (vxc-readthrough only): "unhandled-error: Unhandled error in call to function os.RemoveAll"

## k3s-io/k3s, vxc-migrate

Commit `9b575d910f0ac0052a199f8b86e0c6ccc7c22e47`, verdict **different**, 28 findings matched exactly.

Largest differences (class/linter: count):

- extra-finding/revive: 150

Samples:

- extra-finding: `cmd/k3s/main.go:188:4` revive (vxc-migrate only): "unhandled-error: Unhandled error in call to function os.Setenv"
- extra-finding: `cmd/k3s/main.go:277:2` revive (vxc-migrate only): "unhandled-error: Unhandled error in call to function os.MkdirAll"
- extra-finding: `cmd/k3s/main.go:301:2` revive (vxc-migrate only): "unhandled-error: Unhandled error in call to function os.RemoveAll"

Configuration gaps reported by migrate:

- vxlint migrate: gofmt unsupported: formatter: vxc lint runs it natively through vxfmt; vxlint alone delegates it to golangci-lint
- vxlint migrate: goimports unsupported: formatter: vxc lint runs it natively through vxfmt; vxlint alone delegates it to golangci-lint
- vxlint migrate: formatters.exclusions.generated unsupported: golangci-lint run does not apply it; vxfmt reads it for formatting
- vxlint migrate: exclusions.generated unsupported: a .vxlint.yml has no such key: vxlint's own rules skip the files with go/ast's generated marker and the typ...

## ehang-io/nps, vxc-readthrough

Commit `ab648d6f0c618c690a7a79948a7ebd686e1cdafc`, verdict **different**, 0 findings matched exactly.

Largest differences (class/linter: count):

- extra-finding/doc-comment: 541
- extra-finding/clock-seam: 25
- extra-finding/layout: 13
- extra-finding/depguard: 7
- extra-finding/forbidigo: 7
- extra-finding/gochecknoinits: 4
- extra-finding/env-root: 1
- missing-finding/typecheck: 1

Samples:

- missing-finding: `cmd/npc/npc.go:1:0` typecheck (golangci only): ": # ehang.io/nps/cmd/npc\ncmd/npc/sdk.go:46:6: main redeclared in this block\n\tcmd/npc/npc.go:44:6: other d...
- extra-finding: `bridge/bridge.go:26:6` doc-comment (vxc-readthrough only): "exported Client has no doc comment"
- extra-finding: `bridge/bridge.go:31:16` doc-comment (vxc-readthrough only): "trailing comment: delete it, or move it into the doc comment"
- extra-finding: `bridge/bridge.go:34:6` doc-comment (vxc-readthrough only): "exported NewClient has no doc comment"

## ehang-io/nps, vxc-migrate

Commit `ab648d6f0c618c690a7a79948a7ebd686e1cdafc`, verdict **different**, 0 findings matched exactly.

Largest differences (class/linter: count):

- extra-finding/doc-comment: 541
- extra-finding/clock-seam: 25
- extra-finding/layout: 13
- extra-finding/depguard: 7
- extra-finding/forbidigo: 7
- extra-finding/gochecknoinits: 4
- extra-finding/env-root: 1
- missing-finding/typecheck: 1

Samples:

- missing-finding: `cmd/npc/npc.go:1:0` typecheck (golangci only): ": # ehang.io/nps/cmd/npc\ncmd/npc/sdk.go:46:6: main redeclared in this block\n\tcmd/npc/npc.go:44:6: other d...
- extra-finding: `bridge/bridge.go:26:6` doc-comment (vxc-migrate only): "exported Client has no doc comment"
- extra-finding: `bridge/bridge.go:31:16` doc-comment (vxc-migrate only): "trailing comment: delete it, or move it into the doc comment"
- extra-finding: `bridge/bridge.go:34:6` doc-comment (vxc-migrate only): "exported NewClient has no doc comment"

## halfrost/LeetCode-Go, vxc-readthrough

Commit `1dde49c8ab37a08f21a4fb249d7bd90af4a9c58e`, verdict **different**, 0 findings matched exactly.

Largest differences (class/linter: count):

- extra-finding/doc-comment: 3073
- extra-finding/forbidigo: 2756
- missing-finding/staticcheck: 233
- missing-finding/unused: 15
- missing-finding/errcheck: 13
- missing-finding/ineffassign: 9
- missing-finding/govet: 4
- extra-finding/gochecknoinits: 2

Samples:

- missing-finding: `ctl/label.go:16:2` unused (golangci only): "var chapterOneMenuOrder is unused"
- missing-finding: `ctl/label.go:21:2` unused (golangci only): "var chapterMap is unused"
- missing-finding: `ctl/label.go:63:6` unused (golangci only): "func getChapterFourFileOrder is unused"
- extra-finding: `ctl/command.go:17:3` forbidigo (vxc-readthrough only): "use of `fmt.Println` forbidden because \"write through an injected writer or logger\""
- extra-finding: `ctl/command.go:22:1` gochecknoinits (vxc-readthrough only): "don't use `init` function"
- extra-finding: `ctl/config.go:5:2` depguard (vxc-readthrough only): "import 'log' is not allowed from list 'one-logger': use log/slog"

## halfrost/LeetCode-Go, vxc-migrate

Commit `1dde49c8ab37a08f21a4fb249d7bd90af4a9c58e`, verdict **different**, 0 findings matched exactly.

Largest differences (class/linter: count):

- extra-finding/doc-comment: 3073
- extra-finding/forbidigo: 2756
- missing-finding/staticcheck: 233
- missing-finding/unused: 15
- missing-finding/errcheck: 13
- missing-finding/ineffassign: 9
- missing-finding/govet: 4
- extra-finding/gochecknoinits: 2

Samples:

- missing-finding: `ctl/label.go:16:2` unused (golangci only): "var chapterOneMenuOrder is unused"
- missing-finding: `ctl/label.go:21:2` unused (golangci only): "var chapterMap is unused"
- missing-finding: `ctl/label.go:63:6` unused (golangci only): "func getChapterFourFileOrder is unused"
- extra-finding: `ctl/command.go:17:3` forbidigo (vxc-migrate only): "use of `fmt.Println` forbidden because \"write through an injected writer or logger\""
- extra-finding: `ctl/command.go:22:1` gochecknoinits (vxc-migrate only): "don't use `init` function"
- extra-finding: `ctl/config.go:5:2` depguard (vxc-migrate only): "import 'log' is not allowed from list 'one-logger': use log/slog"

## zeromicro/go-zero, vxc-readthrough

Commit `c669688265c5d714e8f5a68e4ea5e3b45316a4a3`, verdict **different**, 0 findings matched exactly.

Largest differences (class/linter: count):

- extra-finding/doc-comment: 1088
- extra-finding/forbidigo: 845
- missing-finding/staticcheck: 489
- missing-finding/errcheck: 295
- extra-finding/gochecknoinits: 37
- extra-finding/clock-seam: 30
- extra-finding/depguard: 24
- missing-finding/govet: 24

Samples:

- missing-finding: `core/breaker/breaker.go:126:12` staticcheck (golangci only): "QF1008: could remove embedded field \"throttle\" from selector"
- missing-finding: `core/breaker/breaker.go:139:12` staticcheck (golangci only): "QF1008: could remove embedded field \"throttle\" from selector"
- missing-finding: `core/breaker/breaker.go:152:12` staticcheck (golangci only): "QF1008: could remove embedded field \"throttle\" from selector"
- extra-finding: `core/bloom/bloom.go:13:1` doc-comment (vxc-readthrough only): "doc comment on unexported maps: delete it, the name and the test carry the intent"
- extra-finding: `core/bloom/bloom.go:43:1` doc-comment (vxc-readthrough only): "doc comment has 6 lines, the limit is 2"
- extra-finding: `core/bloom/bloom.go:58:18` forbidigo (vxc-readthrough only): "use of `context.Background` forbidden because \"inherit the caller context\""

## zeromicro/go-zero, vxc-migrate

Commit `c669688265c5d714e8f5a68e4ea5e3b45316a4a3`, verdict **different**, 0 findings matched exactly.

Largest differences (class/linter: count):

- extra-finding/doc-comment: 1088
- extra-finding/forbidigo: 845
- missing-finding/staticcheck: 489
- missing-finding/errcheck: 295
- extra-finding/gochecknoinits: 37
- extra-finding/clock-seam: 30
- extra-finding/depguard: 24
- missing-finding/govet: 24

Samples:

- missing-finding: `core/breaker/breaker.go:126:12` staticcheck (golangci only): "QF1008: could remove embedded field \"throttle\" from selector"
- missing-finding: `core/breaker/breaker.go:139:12` staticcheck (golangci only): "QF1008: could remove embedded field \"throttle\" from selector"
- missing-finding: `core/breaker/breaker.go:152:12` staticcheck (golangci only): "QF1008: could remove embedded field \"throttle\" from selector"
- extra-finding: `core/bloom/bloom.go:13:1` doc-comment (vxc-migrate only): "doc comment on unexported maps: delete it, the name and the test carry the intent"
- extra-finding: `core/bloom/bloom.go:43:1` doc-comment (vxc-migrate only): "doc comment has 6 lines, the limit is 2"
- extra-finding: `core/bloom/bloom.go:58:18` forbidigo (vxc-migrate only): "use of `context.Background` forbidden because \"inherit the caller context\""

## podman-container-tools/podman, vxc-readthrough

Commit `fb80e70998d721ce6f52ed150e0afc2b3d042776`, verdict **identical**, 0 findings matched exactly.

## podman-container-tools/podman, vxc-migrate

Commit `fb80e70998d721ce6f52ed150e0afc2b3d042776`, verdict **different**, 0 findings matched exactly.

Largest differences (class/linter: count):

- generated-file/modernize: 3
- exit-code/exit: 1

Samples:

- generated-file: `pkg/api/grpcpb/noop.pb.go:164:19` modernize (vxc-migrate only): "reflecttypefor: reflect.TypeOf call can be simplified using TypeFor"
- generated-file: `pkg/api/grpcpb/noop_grpc.pb.go:90:29` modernize (vxc-migrate only): "any: interface{} can be replaced by any"
- generated-file: `pkg/api/grpcpb/noop_grpc.pb.go:102:43` modernize (vxc-migrate only): "any: interface{} can be replaced by any"
- exit-code: lint exit 0 (golangci-lint) vs 1 (vxlint)

Configuration gaps reported by migrate:

- vxlint migrate: gofumpt unsupported: formatter: delegated to golangci-lint, which reports unformatted files; vxfmt formats with it
- vxlint migrate: goimports unsupported: formatter: vxc lint runs it natively through vxfmt; vxlint alone delegates it to golangci-lint
- vxlint migrate: formatters.exclusions.generated unsupported: golangci-lint run does not apply it; vxfmt reads it for formatting
- vxlint migrate: exclusions.generated unsupported: a .vxlint.yml has no such key: vxlint's own rules skip the files with go/ast's generated marker and the typ...
- vxlint migrate: run.modules-download-mode unsupported: vxlint does not set -mod; export GOFLAGS=-mod=<mode> for the packages it loads

## projectdiscovery/nuclei, vxc-readthrough

Commit `f710b6d892235553e66395d6664ade6e743c20f2`, verdict **different**, 0 findings matched exactly.

Largest differences (class/linter: count):

- extra-finding/doc-comment: 7677
- extra-finding/forbidigo: 688
- extra-finding/layout: 256
- extra-finding/clock-seam: 142
- extra-finding/gochecknoinits: 64
- extra-finding/env-root: 34
- generated-file/doc-comment: 34
- extra-finding/depguard: 13

Samples:

- extra-finding: `cmd/docgen/docgen.go:37:2` doc-comment (vxc-readthrough only): "inline comment: delete it, or fold real knowledge into the doc comment of an exported symbol"
- extra-finding: `cmd/docgen/docgen.go:44:2` doc-comment (vxc-readthrough only): "inline comment: delete it, or fold real knowledge into the doc comment of an exported symbol"
- extra-finding: `cmd/generate-checksum/main.go:36:3` doc-comment (vxc-readthrough only): "inline comment: delete it, or fold real knowledge into the doc comment of an export...
- generated-file: `pkg/templates/templates_doc.go:1:1` doc-comment (vxc-readthrough only): "doc comment has 4 lines, the limit is 2"
- generated-file: `pkg/templates/templates_doc.go:12:2` doc-comment (vxc-readthrough only): "exported TemplateDoc has no doc comment"
- generated-file: `pkg/templates/templates_doc.go:13:2` doc-comment (vxc-readthrough only): "exported MODELInfoDoc has no doc comment"
- exit-code: lint exit 0 (golangci-lint) vs 1 (vxlint)

## projectdiscovery/nuclei, vxc-migrate

Commit `f710b6d892235553e66395d6664ade6e743c20f2`, verdict **different**, 0 findings matched exactly.

Largest differences (class/linter: count):

- extra-finding/doc-comment: 7677
- extra-finding/forbidigo: 688
- extra-finding/layout: 256
- extra-finding/clock-seam: 142
- extra-finding/gochecknoinits: 64
- extra-finding/env-root: 34
- generated-file/doc-comment: 34
- extra-finding/depguard: 13

Samples:

- extra-finding: `cmd/docgen/docgen.go:37:2` doc-comment (vxc-migrate only): "inline comment: delete it, or fold real knowledge into the doc comment of an exported symbol"
- extra-finding: `cmd/docgen/docgen.go:44:2` doc-comment (vxc-migrate only): "inline comment: delete it, or fold real knowledge into the doc comment of an exported symbol"
- extra-finding: `cmd/generate-checksum/main.go:36:3` doc-comment (vxc-migrate only): "inline comment: delete it, or fold real knowledge into the doc comment of an exported s...
- generated-file: `pkg/templates/templates_doc.go:1:1` doc-comment (vxc-migrate only): "doc comment has 4 lines, the limit is 2"
- generated-file: `pkg/templates/templates_doc.go:12:2` doc-comment (vxc-migrate only): "exported TemplateDoc has no doc comment"
- generated-file: `pkg/templates/templates_doc.go:13:2` doc-comment (vxc-migrate only): "exported MODELInfoDoc has no doc comment"
- exit-code: lint exit 0 (golangci-lint) vs 1 (vxlint)

## labstack/echo, vxc-readthrough

Commit `59aacddc4a13904b8a80a76f1ec838c495b5feca`, verdict **identical**, 1 findings matched exactly.

## labstack/echo, vxc-migrate

Commit `59aacddc4a13904b8a80a76f1ec838c495b5feca`, verdict **different**, 1 findings matched exactly.

Largest differences (class/linter: count):

- exit-code/exit: 2
- formatter/fmt: 1

Samples:

- formatter: `echo.go`: golangci-lint fmt changes it, vxfmt does not
- exit-code: vxc-migrate failed: fmt exited 2 ; vxfmt migrate: exited 1 
- exit-code: fmt exit 0 (golangci-lint fmt) vs 2 (vxfmt)

Configuration gaps reported by migrate:

- vxlint migrate: formatters.exclusions.generated unsupported: golangci-lint run does not apply it; vxfmt reads it for formatting
- vxlint migrate: exclusions.generated unsupported: a .vxlint.yml has no such key: vxlint's own rules skip the files with go/ast's generated marker and the typ...
- vxc.yml: no max-same-issues or max-issues-per-linter written: golangci-lint caps at 3 per message and 50 per linter unless the config sets them, vxlint does ...

Error: vxc-migrate: vxfmt migrate: exited 1 

## cockroachdb/cockroach, vxc-readthrough

Commit `d30c905fff79ef825adc96bcc647f1872a90f2ff`, verdict **different**, 0 findings matched exactly.

Largest differences (class/linter: count):

- extra-finding/doc-comment: 169696
- extra-finding/forbidigo: 9837
- extra-finding/layout: 1669
- extra-finding/gochecknoinits: 920
- extra-finding/env-root: 137
- generated-file/layout: 73
- extra-finding/depguard: 52
- extra-finding/clock-seam: 20

Samples:

- missing-finding: `pkg/cloud/cloudpb/external_storage.go:1:0` typecheck (golangci only): ": # github.com/cockroachdb/cockroach/pkg/cloud/cloudpb\npkg/cloud/cloudpb/external_st...
- extra-finding: `build/bazelutil/whereis/main.go:1:1` doc-comment (vxc-readthrough only): "doc comment has 4 lines, the limit is 2"
- extra-finding: `build/bazelutil/whereis/main.go:13:1` doc-comment (vxc-readthrough only): "doc comment on unexported main: delete it, the name and the test carry the intent"
- extra-finding: `build/tools/gen-cockroachdb-metrics/main.go:83:1` doc-comment (vxc-readthrough only): "doc comment has 6 lines, the limit is 2"
- generated-file: `pkg/ccl/schemachangerccl/sctestbackupccl/backup_base_generated_test.go:8:9` layout (vxc-readthrough only): "folder pkg/ is outside the layout: use app/, cmd...
- generated-file: `pkg/ccl/schemachangerccl/sctestbackupmrccl/backup_multiregion_generated_test.go:8:9` layout (vxc-readthrough only): "folder pkg/ is outside the layout: use ...
- generated-file: `pkg/cmd/prereqs/prereqs.go:6:1` doc-comment (vxc-readthrough only): "doc comment has 30 lines, the limit is 2"

## cockroachdb/cockroach, vxc-migrate

Commit `d30c905fff79ef825adc96bcc647f1872a90f2ff`, verdict **different**, 0 findings matched exactly.

Largest differences (class/linter: count):

- extra-finding/doc-comment: 169696
- extra-finding/forbidigo: 9837
- extra-finding/layout: 1669
- extra-finding/gochecknoinits: 920
- extra-finding/env-root: 137
- generated-file/layout: 73
- extra-finding/depguard: 52
- extra-finding/clock-seam: 20

Samples:

- missing-finding: `pkg/cloud/cloudpb/external_storage.go:1:0` typecheck (golangci only): ": # github.com/cockroachdb/cockroach/pkg/cloud/cloudpb\npkg/cloud/cloudpb/external_st...
- extra-finding: `build/bazelutil/whereis/main.go:1:1` doc-comment (vxc-migrate only): "doc comment has 4 lines, the limit is 2"
- extra-finding: `build/bazelutil/whereis/main.go:13:1` doc-comment (vxc-migrate only): "doc comment on unexported main: delete it, the name and the test carry the intent"
- extra-finding: `build/tools/gen-cockroachdb-metrics/main.go:83:1` doc-comment (vxc-migrate only): "doc comment has 6 lines, the limit is 2"
- generated-file: `pkg/ccl/schemachangerccl/sctestbackupccl/backup_base_generated_test.go:8:9` layout (vxc-migrate only): "folder pkg/ is outside the layout: use app/, cmd/, p...
- generated-file: `pkg/ccl/schemachangerccl/sctestbackupmrccl/backup_multiregion_generated_test.go:8:9` layout (vxc-migrate only): "folder pkg/ is outside the layout: use app/...
- generated-file: `pkg/cmd/prereqs/prereqs.go:6:1` doc-comment (vxc-migrate only): "doc comment has 30 lines, the limit is 2"

## beego/beego, vxc-readthrough

Commit `939cfde380bb9f15844ad633b84f037f7da21584`, verdict **different**, 0 findings matched exactly.

Largest differences (class/linter: count):

- extra-finding/doc-comment: 2242
- missing-finding/errcheck: 444
- extra-finding/forbidigo: 425
- missing-finding/staticcheck: 181
- extra-finding/clock-seam: 91
- missing-finding/govet: 61
- extra-finding/gochecknoinits: 53
- missing-finding/unused: 13

Samples:

- missing-finding: `client/cache/read_through.go:55:11` staticcheck (golangci only): "QF1008: could remove embedded field \"Cache\" from selector"
- missing-finding: `client/cache/singleflight.go:59:11` staticcheck (golangci only): "QF1008: could remove embedded field \"Cache\" from selector"
- missing-finding: `client/cache/write_delete.go:50:11` staticcheck (golangci only): "QF1008: could remove embedded field \"Cache\" from selector"
- generated-file: `test/bindata.go:15:2` staticcheck (golangci only): "SA1019: io/ioutil has been deprecated since Go 1.19: As of Go 1.16, the same functionality is now provid...
- generated-file: `test/bindata.go:27:15` staticcheck (golangci only): "ST1005: error strings should not be capitalized"
- generated-file: `test/bindata.go:35:15` staticcheck (golangci only): "ST1005: error strings should not be capitalized"
- extra-finding: `build_info.go:18:2` doc-comment (vxc-readthrough only): "exported BuildVersion has no doc comment"
- extra-finding: `build_info.go:19:2` doc-comment (vxc-readthrough only): "exported BuildGitRevision has no doc comment"
- extra-finding: `build_info.go:20:2` doc-comment (vxc-readthrough only): "exported BuildStatus has no doc comment"

## beego/beego, vxc-migrate

Commit `939cfde380bb9f15844ad633b84f037f7da21584`, verdict **different**, 0 findings matched exactly.

Largest differences (class/linter: count):

- extra-finding/doc-comment: 2242
- missing-finding/errcheck: 444
- extra-finding/forbidigo: 425
- missing-finding/staticcheck: 181
- extra-finding/clock-seam: 91
- missing-finding/govet: 61
- extra-finding/gochecknoinits: 53
- missing-finding/unused: 13

Samples:

- missing-finding: `client/cache/read_through.go:55:11` staticcheck (golangci only): "QF1008: could remove embedded field \"Cache\" from selector"
- missing-finding: `client/cache/singleflight.go:59:11` staticcheck (golangci only): "QF1008: could remove embedded field \"Cache\" from selector"
- missing-finding: `client/cache/write_delete.go:50:11` staticcheck (golangci only): "QF1008: could remove embedded field \"Cache\" from selector"
- generated-file: `test/bindata.go:15:2` staticcheck (golangci only): "SA1019: io/ioutil has been deprecated since Go 1.19: As of Go 1.16, the same functionality is now provid...
- generated-file: `test/bindata.go:27:15` staticcheck (golangci only): "ST1005: error strings should not be capitalized"
- generated-file: `test/bindata.go:35:15` staticcheck (golangci only): "ST1005: error strings should not be capitalized"
- extra-finding: `build_info.go:18:2` doc-comment (vxc-migrate only): "exported BuildVersion has no doc comment"
- extra-finding: `build_info.go:19:2` doc-comment (vxc-migrate only): "exported BuildGitRevision has no doc comment"
- extra-finding: `build_info.go:20:2` doc-comment (vxc-migrate only): "exported BuildStatus has no doc comment"

## grafana/k6, vxc-readthrough

Commit `14c4018eb64d3f9f3a3d1bf16471ea40cb0f5027`, verdict **different**, 0 findings matched exactly.

Largest differences (class/linter: count):

- extra-finding/doc-comment: 7054
- extra-finding/forbidigo: 275
- generated-file/doc-comment: 186
- extra-finding/depguard: 141
- extra-finding/clock-seam: 132
- extra-finding/layout: 81
- extra-finding/gochecknoinits: 11
- generated-file/layout: 5

Samples:

- missing-finding: `internal/js/modules/k6/ws/ws_test.go:853:10` errcheck (golangci only): "Error return value is not checked"
- extra-finding: `api/v1/client/client.go:12:2` depguard (vxc-readthrough only): "import 'github.com/sirupsen/logrus' is not allowed from list 'one-logger': use log/slog"
- extra-finding: `api/v1/control_surface.go:6:2` layout (vxc-readthrough only): "api/v1 imports internal/execution: api/ may import only api/, schema/"
- extra-finding: `api/v1/control_surface.go:7:2` layout (vxc-readthrough only): "api/v1 imports internal/metrics/engine: api/ may import only api/, schema/"
- generated-file: `internal/lib/summary/machinereadable/cog/builder.go:6:9` layout (vxc-readthrough only): "folder internal/lib/ is outside the layout: use app/, cmd/, port/, ...
- generated-file: `internal/lib/summary/machinereadable/countervalues_builder_gen.go:6:9` layout (vxc-readthrough only): "folder internal/lib/ is outside the layout: use app/,...
- generated-file: `internal/lib/testutils/grpcservice/route_guide.pb.go:21:9` layout (vxc-readthrough only): "folder internal/lib/ is outside the layout: use app/, cmd/, port/...

## grafana/k6, vxc-migrate

Commit `14c4018eb64d3f9f3a3d1bf16471ea40cb0f5027`, verdict **different**, 0 findings matched exactly.

Largest differences (class/linter: count):

- extra-finding/doc-comment: 7054
- extra-finding/forbidigo: 275
- generated-file/doc-comment: 186
- extra-finding/depguard: 141
- extra-finding/clock-seam: 132
- extra-finding/layout: 81
- extra-finding/gochecknoinits: 11
- generated-file/layout: 5

Samples:

- missing-finding: `internal/js/modules/k6/ws/ws_test.go:853:10` errcheck (golangci only): "Error return value is not checked"
- extra-finding: `api/v1/client/client.go:12:2` depguard (vxc-migrate only): "import 'github.com/sirupsen/logrus' is not allowed from list 'one-logger': use log/slog"
- extra-finding: `api/v1/control_surface.go:6:2` layout (vxc-migrate only): "api/v1 imports internal/execution: api/ may import only api/, schema/"
- extra-finding: `api/v1/control_surface.go:7:2` layout (vxc-migrate only): "api/v1 imports internal/metrics/engine: api/ may import only api/, schema/"
- generated-file: `internal/lib/summary/machinereadable/cog/builder.go:6:9` layout (vxc-migrate only): "folder internal/lib/ is outside the layout: use app/, cmd/, port/, core...
- generated-file: `internal/lib/summary/machinereadable/countervalues_builder_gen.go:6:9` layout (vxc-migrate only): "folder internal/lib/ is outside the layout: use app/, cmd...
- generated-file: `internal/lib/testutils/grpcservice/route_guide.pb.go:21:9` layout (vxc-migrate only): "folder internal/lib/ is outside the layout: use app/, cmd/, port/, co...

## kubernetes/minikube, vxc-readthrough

Commit `61e410233d20e551ff1ec58895ef3d09051300ad`, verdict **different**, 0 findings matched exactly.

Largest differences (class/linter: count):

- exit-code/exit: 1
- extra-finding/typecheck: 1

Samples:

- extra-finding: `pkg/drivers/kvm/kvm.go:237:32` typecheck (vxc-readthrough only): "cannot use libvirt.DOMAIN_XML_SECURE (constant unknown with invalid type) as libvirt.Domai...
- exit-code: lint exit 0 (golangci-lint) vs 1 (vxlint)

## kubernetes/minikube, vxc-migrate

Commit `61e410233d20e551ff1ec58895ef3d09051300ad`, verdict **different**, 0 findings matched exactly.

Largest differences (class/linter: count):

- exit-code/exit: 1
- extra-finding/typecheck: 1

Samples:

- extra-finding: `pkg/drivers/kvm/kvm.go:237:32` typecheck (vxc-migrate only): "cannot use libvirt.DOMAIN_XML_SECURE (constant unknown with invalid type) as libvirt.DomainXML...
- exit-code: lint exit 0 (golangci-lint) vs 1 (vxlint)

Configuration gaps reported by migrate:

- vxlint migrate: gofmt unsupported: formatter: vxc lint runs it natively through vxfmt; vxlint alone delegates it to golangci-lint
- vxlint migrate: goimports unsupported: formatter: vxc lint runs it natively through vxfmt; vxlint alone delegates it to golangci-lint
- vxc.yml: no max-same-issues or max-issues-per-linter written: golangci-lint caps at 3 per message and 50 per linter unless the config sets them, vxlint does ...

## iawia002/lux, vxc-readthrough

Commit `dd00f6d258d80b6684a0b9402d7124e5c18ef42f`, verdict **different**, 0 findings matched exactly.

Largest differences (class/linter: count):

- missing-finding/staticcheck: 50
- missing-finding/goconst: 14
- missing-finding/errcheck: 5
- exit-code/exit: 2
- missing-finding/govet: 1

Samples:

- missing-finding: `app/app.go:30:14` errcheck (golangci only): "Error return value of `fmt.Fprintf` is not checked"
- missing-finding: `app/app.go:34:17` govet (golangci only): "printf: non-constant format string in call to (*github.com/fatih/color.Color).Sprintf"
- missing-finding: `app/app.go:258:17` errcheck (golangci only): "Error return value of `fmt.Fprintf` is not checked"
- exit-code: vxc-readthrough failed: lint exited 3 ; Error: can't load config: typecheck is not a linter, it cannot be enabled or disabled
- exit-code: lint exit 1 (golangci-lint) vs 3 (vxlint); vxc-readthrough: Error: can't load config: typecheck is not a linter, it cannot be enabled or disabled

Error: vxc-readthrough: Error: can't load config: typecheck is not a linter, it cannot be enabled or disabled

Error: vxc-readthrough: The command is terminated due to an error: can't load config: typecheck is not a linter, it cannot be enabled or disabled

## iawia002/lux, vxc-migrate

Commit `dd00f6d258d80b6684a0b9402d7124e5c18ef42f`, verdict **different**, 58 findings matched exactly.

Largest differences (class/linter: count):

- missing-finding/staticcheck: 12

Samples:

- missing-finding: `extractors/bcy/bcy.go:60:11` staticcheck (golangci only): "QF1004: could use strings.ReplaceAll instead"
- missing-finding: `extractors/extractors.go:42:3` staticcheck (golangci only): "QF1003: could use tagged switch on u.Host"
- missing-finding: `extractors/haokan/haokan.go:49:13` staticcheck (golangci only): "QF1004: could use strings.ReplaceAll instead"

Configuration gaps reported by migrate:

- vxlint migrate: gofmt unsupported: keep running golangci-lint for it
- vxlint migrate: goimports unsupported: keep running golangci-lint for it
- vxlint migrate: typecheck unsupported: keep running golangci-lint for it
- vxc.yml: no max-same-issues or max-issues-per-linter written: golangci-lint caps at 3 per message and 50 per linter unless the config sets them, vxlint does ...

## abiosoft/colima, vxc-readthrough

Commit `49dfe87aecc1645905d0fb8a0e43ce29e12138f6`, verdict **identical**, 0 findings matched exactly.

## abiosoft/colima, vxc-migrate

Commit `49dfe87aecc1645905d0fb8a0e43ce29e12138f6`, verdict **different**, 0 findings matched exactly.

Largest differences (class/linter: count):

- exit-code/exit: 2

Samples:

- exit-code: vxc-migrate failed: fmt exited 2 ; vxfmt migrate: exited 1 
- exit-code: fmt exit 0 (golangci-lint fmt) vs 2 (vxfmt)

Configuration gaps reported by migrate:

- vxc.yml: no max-same-issues or max-issues-per-linter written: golangci-lint caps at 3 per message and 50 per linter unless the config sets them, vxlint does ...

Error: vxc-migrate: vxfmt migrate: exited 1 

## gitleaks/gitleaks, vxc-readthrough

Commit `5f6ec56cfa6f8c67648d863582c7ae2f206d5c1c`, verdict **identical**, 2 findings matched exactly.

## gitleaks/gitleaks, vxc-migrate

Commit `5f6ec56cfa6f8c67648d863582c7ae2f206d5c1c`, verdict **different**, 2 findings matched exactly.

Largest differences (class/linter: count):

- exit-code/exit: 2

Samples:

- exit-code: vxc-migrate failed: fmt exited 2 ; vxfmt migrate: exited 1 
- exit-code: fmt exit 0 (golangci-lint fmt) vs 2 (vxfmt)

Configuration gaps reported by migrate:

- vxc.yml: no max-same-issues or max-issues-per-linter written: golangci-lint caps at 3 per message and 50 per linter unless the config sets them, vxlint does ...

Error: vxc-migrate: vxfmt migrate: exited 1 

## netbirdio/netbird, vxc-readthrough

Commit `f9f6bc56ba6e174a2d8e0d0afed23870205ae753`, verdict **different**, 0 findings matched exactly.

Largest differences (class/linter: count):

- missing-finding/typecheck: 2
- extra-finding/typecheck: 1

Samples:

- missing-finding: `client/ui/services/appappearance_linux_gtk.go:39:8` typecheck (golangci only): "could not import C (cgo preprocessing failed)"
- missing-finding: `client/ui/services/autostart.go:10:2` typecheck (golangci only): "could not import github.com/wailsapp/wails/v3/pkg/application (~/go/pkg/mod...
- extra-finding: `client/ui/main.go:27:12` typecheck (vxc-readthrough only): "pattern all:frontend/dist: no matching files found"

## netbirdio/netbird, vxc-migrate

Commit `f9f6bc56ba6e174a2d8e0d0afed23870205ae753`, verdict **different**, 0 findings matched exactly.

Largest differences (class/linter: count):

- formatter/fmt: 20
- exit-code/exit: 2
- missing-linter/typecheck: 2
- extra-finding/typecheck: 1

Samples:

- missing-linter: `client/ui/services/appappearance_linux_gtk.go:39:8` typecheck (golangci only): "could not import C (cgo preprocessing failed)"
- missing-linter: `client/ui/services/autostart.go:10:2` typecheck (golangci only): "could not import github.com/wailsapp/wails/v3/pkg/application (~/go/pkg/mod...
- extra-finding: `client/ui/main.go:27:12` typecheck (vxc-migrate only): "pattern all:frontend/dist: no matching files found"
- formatter: `client/firewall/uspfilter/conntrack/tcp_state_bugs_test.go`: golangci-lint fmt changes it, vxfmt does not
- formatter: `client/internal/dns/response_writer_test.go`: golangci-lint fmt changes it, vxfmt does not
- formatter: `client/internal/portforward/manager_test.go`: golangci-lint fmt changes it, vxfmt does not
- exit-code: vxc-migrate failed: fmt exited 2 ; vxfmt migrate: exited 1 
- exit-code: fmt exit 0 (golangci-lint fmt) vs 2 (vxfmt)

Configuration gaps reported by migrate:

- vxlint migrate: formatters.exclusions.generated unsupported: golangci-lint run does not apply it; vxfmt reads it for formatting
- vxlint migrate: exclusions.generated unsupported: a .vxlint.yml has no such key: vxlint's own rules skip the files with go/ast's generated marker and the typ...

Error: vxc-migrate: vxfmt migrate: exited 1 

## opentofu/opentofu, vxc-readthrough

Commit `b71d43c2b4cbb781189feb3bd8d4df5aece1924d`, verdict **identical**, 0 findings matched exactly.

## opentofu/opentofu, vxc-migrate

Commit `b71d43c2b4cbb781189feb3bd8d4df5aece1924d`, verdict **different**, 0 findings matched exactly.

Largest differences (class/linter: count):

- generated-file/staticcheck: 6
- formatter/fmt: 4
- exit-code/exit: 3

Samples:

- generated-file: `internal/addrs/checkablekind_string.go:27:2` staticcheck (vxc-migrate only): "QF1002: could use tagged switch on i"
- generated-file: `internal/addrs/moveendpointkind_string.go:21:2` staticcheck (vxc-migrate only): "QF1002: could use tagged switch on i"
- generated-file: `internal/cloud/configchangemode_string.go:25:2` staticcheck (vxc-migrate only): "QF1002: could use tagged switch on i"
- formatter: `internal/command/e2etest/provider-simple-v6/provider.go`: golangci-lint fmt changes it, vxfmt does not
- formatter: `internal/command/e2etest/provider-simple/provider.go`: golangci-lint fmt changes it, vxfmt does not
- formatter: `internal/command/jsonprovider/provider_test.go`: golangci-lint fmt changes it, vxfmt does not
- exit-code: vxc-migrate failed: fmt exited 2 ; vxfmt migrate: exited 1 
- exit-code: lint exit 0 (golangci-lint) vs 1 (vxlint); vxc-migrate: vxfmt migrate: exited 1 
- exit-code: fmt exit 0 (golangci-lint fmt) vs 2 (vxfmt)

Configuration gaps reported by migrate:

- vxlint migrate: formatters.exclusions.generated unsupported: golangci-lint run does not apply it; vxfmt reads it for formatting
- vxlint migrate: exclusions.generated unsupported: a .vxlint.yml has no such key: vxlint's own rules skip the files with go/ast's generated marker and the typ...

Error: vxc-migrate: vxfmt migrate: exited 1 

## chubin/wttr.in, vxc-readthrough

Commit `8ff2ef6053ef3778acc88ae77a8d94eca17ec5bc`, verdict **different**, 0 findings matched exactly.

Largest differences (class/linter: count):

- extra-finding/nlreturn: 208
- extra-finding/mnd: 151
- extra-finding/godot: 108
- extra-finding/goconst: 78
- extra-finding/noinlineerr: 56
- extra-finding/revive: 45
- extra-finding/gochecknoglobals: 42
- extra-finding/err113: 39

Samples:

- missing-finding: `internal/assets/embed.go:10:12` typecheck (golangci only): "pattern embed/*: no matching files found"
- extra-finding: `internal/assets/embed.go:3:1` revive (vxc-readthrough only): "package-comments: package comment is detached; there should be no blank lines between it and t...
- extra-finding: `internal/assets/embed.go:8:1` godoclint (vxc-readthrough only): "godoc should start with symbol name (\"FS\")"
- extra-finding: `internal/assets/embed.go:15:1` godot (vxc-readthrough only): "Comment should end in a period"
- exclusion-preset: `internal/cache/disk.go:62:12` errcheck (vxc-readthrough only): "Error return value of `os.Remove` is not checked"
- exclusion-preset: `internal/formatter/ansitopng/ansitopng.go:143:16` errcheck (vxc-readthrough only): "Error return value of `f.Close` is not checked"
- exclusion-preset: `internal/formatter/ansitopng/fonts.go:57:13` errcheck (vxc-readthrough only): "Error return value of `tmp.Close` is not checked"
- generated-file: `internal/options/options.go:1:1` godoclint (vxc-readthrough only): "package godoc should start with \"Package options \""
- generated-file: `internal/options/options.go:133:1` gocognit (vxc-readthrough only): "cognitive complexity 58 of func `ApplyParsedMap` is high (> 30)"
- generated-file: `internal/options/options.go:161:28` goconst (vxc-readthrough only): "string `true` has 46 occurrences, make it a constant"

## chubin/wttr.in, vxc-migrate

Commit `8ff2ef6053ef3778acc88ae77a8d94eca17ec5bc`, verdict **different**, 0 findings matched exactly.

Largest differences (class/linter: count):

- extra-finding/nlreturn: 208
- extra-finding/mnd: 151
- extra-finding/godot: 108
- extra-finding/goconst: 78
- extra-finding/noinlineerr: 56
- extra-finding/revive: 45
- extra-finding/gochecknoglobals: 42
- extra-finding/err113: 39

Samples:

- missing-linter: `internal/assets/embed.go:10:12` typecheck (golangci only): "pattern embed/*: no matching files found"
- extra-finding: `internal/assets/embed.go:3:1` revive (vxc-migrate only): "package-comments: package comment is detached; there should be no blank lines between it and the p...
- extra-finding: `internal/assets/embed.go:8:1` godoclint (vxc-migrate only): "godoc should start with symbol name (\"FS\")"
- extra-finding: `internal/assets/embed.go:15:1` godot (vxc-migrate only): "Comment should end in a period"
- exclusion-preset: `internal/cache/disk.go:62:12` errcheck (vxc-migrate only): "Error return value of `os.Remove` is not checked"
- exclusion-preset: `internal/formatter/ansitopng/ansitopng.go:143:16` errcheck (vxc-migrate only): "Error return value of `f.Close` is not checked"
- exclusion-preset: `internal/formatter/ansitopng/fonts.go:57:13` errcheck (vxc-migrate only): "Error return value of `tmp.Close` is not checked"
- generated-file: `internal/options/options.go:1:1` godoclint (vxc-migrate only): "package godoc should start with \"Package options \""
- generated-file: `internal/options/options.go:133:1` gocognit (vxc-migrate only): "cognitive complexity 58 of func `ApplyParsedMap` is high (> 30)"
- generated-file: `internal/options/options.go:161:28` goconst (vxc-migrate only): "string `true` has 46 occurrences, make it a constant"
- formatter: `internal/cache/config.go`: golangci-lint fmt changes it, vxfmt does not
- formatter: `internal/cache/disk.go`: golangci-lint fmt changes it, vxfmt does not
- formatter: `internal/logging/logging.go`: golangci-lint fmt changes it, vxfmt does not
- exit-code: vxc-migrate failed: fmt exited 2 ; vxfmt migrate: exited 1 
- exit-code: fmt exit 0 (golangci-lint fmt) vs 2 (vxfmt)

Configuration gaps reported by migrate:

- vxlint migrate: (every other linter) unsupported: enable-all or default all turns on linters vxlint does not have
- vxc.yml: no max-same-issues or max-issues-per-linter written: golangci-lint caps at 3 per message and 50 per linter unless the config sets them, vxlint does ...

Error: vxc-migrate: vxfmt migrate: exited 1 

## spf13/viper, vxc-readthrough

Commit `528f7416c4b56a4948673984b190bf8713f0c3c4`, verdict **identical**, 1 findings matched exactly.

## spf13/viper, vxc-migrate

Commit `528f7416c4b56a4948673984b190bf8713f0c3c4`, verdict **identical**, 1 findings matched exactly.

Configuration gaps reported by migrate:

- vxlint migrate: gci unsupported: formatter: delegated to golangci-lint, which reports unformatted files; vxfmt formats with it
- vxlint migrate: gofmt unsupported: formatter: vxc lint runs it natively through vxfmt; vxlint alone delegates it to golangci-lint
- vxlint migrate: gofumpt unsupported: formatter: delegated to golangci-lint, which reports unformatted files; vxfmt formats with it
- vxlint migrate: goimports unsupported: formatter: vxc lint runs it natively through vxfmt; vxlint alone delegates it to golangci-lint
- vxc.yml: no max-same-issues or max-issues-per-linter written: golangci-lint caps at 3 per message and 50 per linter unless the config sets them, vxlint does ...

## helm/helm, vxc-readthrough

Commit `2952f151ad7d0948282367907ddcec375cec1f32`, verdict **different**, 0 findings matched exactly.

Largest differences (class/linter: count):

- extra-finding/contextcheck: 64
- missing-finding/nolintlint: 5

Samples:

- missing-finding: `pkg/chart/common.go:29:75` nolintlint (golangci only): "directive `//nolint:revive` is unused for linter \"revive\""
- missing-finding: `pkg/chart/dependency.go:25:107` nolintlint (golangci only): "directive `//nolint:revive` is unused for linter \"revive\""
- missing-finding: `pkg/engine/lookup_func.go:38:58` nolintlint (golangci only): "directive `//nolint:revive` is unused for linter \"revive\""
- extra-finding: `internal/monocular/search.go:137:35` contextcheck (vxc-readthrough only): "Function `Do->do->send->send->setRequestCancel` should pass the context parameter"
- extra-finding: `internal/plugin/runtime_extismv1.go:144:13` contextcheck (vxc-readthrough only): "Function `Debug` should pass the context parameter"
- extra-finding: `internal/plugin/runtime_extismv1.go:148:9` contextcheck (vxc-readthrough only): "Function `Invoke$1->Warn` should pass the context parameter"

## helm/helm, vxc-migrate

Commit `2952f151ad7d0948282367907ddcec375cec1f32`, verdict **different**, 0 findings matched exactly.

Largest differences (class/linter: count):

- extra-finding/contextcheck: 64
- missing-finding/nolintlint: 5

Samples:

- missing-finding: `pkg/chart/common.go:29:75` nolintlint (golangci only): "directive `//nolint:revive` is unused for linter \"revive\""
- missing-finding: `pkg/chart/dependency.go:25:107` nolintlint (golangci only): "directive `//nolint:revive` is unused for linter \"revive\""
- missing-finding: `pkg/engine/lookup_func.go:38:58` nolintlint (golangci only): "directive `//nolint:revive` is unused for linter \"revive\""
- extra-finding: `internal/monocular/search.go:137:35` contextcheck (vxc-migrate only): "Function `Do->do->send->send->setRequestCancel` should pass the context parameter"
- extra-finding: `internal/plugin/runtime_extismv1.go:144:13` contextcheck (vxc-migrate only): "Function `Debug` should pass the context parameter"
- extra-finding: `internal/plugin/runtime_extismv1.go:148:9` contextcheck (vxc-migrate only): "Function `Invoke$1->Warn` should pass the context parameter"

Configuration gaps reported by migrate:

- vxlint migrate: gofmt unsupported: formatter: vxc lint runs it natively through vxfmt; vxlint alone delegates it to golangci-lint
- vxlint migrate: gofumpt unsupported: formatter: delegated to golangci-lint, which reports unformatted files; vxfmt formats with it
- vxlint migrate: goimports unsupported: formatter: vxc lint runs it natively through vxfmt; vxlint alone delegates it to golangci-lint
- vxlint migrate: formatters.exclusions.generated unsupported: golangci-lint run does not apply it; vxfmt reads it for formatting
- vxlint migrate: exclusions.generated unsupported: a .vxlint.yml has no such key: vxlint's own rules skip the files with go/ast's generated marker and the typ...
- vxc.yml: no max-same-issues or max-issues-per-linter written: golangci-lint caps at 3 per message and 50 per linter unless the config sets them, vxlint does ...

## XIU2/CloudflareSpeedTest, vxc-readthrough

Commit `50b42c7f95cfb06413740ce6e1967578ebe63380`, verdict **different**, 0 findings matched exactly.

Largest differences (class/linter: count):

- extra-finding/doc-comment: 191
- missing-finding/errcheck: 29
- extra-finding/clock-seam: 7
- extra-finding/depguard: 3
- extra-finding/forbidigo: 3
- extra-finding/gochecknoinits: 1
- extra-finding/layout: 1

Samples:

- missing-finding: `main.go:112:23` errcheck (golangci only): "Error return value of `utils.Yellow.Println` is not checked"
- missing-finding: `main.go:125:23` errcheck (golangci only): "Error return value of `utils.Yellow.Printf` is not checked"
- missing-finding: `main.go:127:23` errcheck (golangci only): "Error return value of `utils.Green.Println` is not checked"
- extra-finding: `main.go:20:1` gochecknoinits (vxc-readthrough only): "don't use `init` function"
- extra-finding: `main.go:134:22` doc-comment (vxc-readthrough only): "inline comment: delete it, or fold real knowledge into the doc comment of an exported symbol"
- extra-finding: `main.go:138:2` doc-comment (vxc-readthrough only): "inline comment: delete it, or fold real knowledge into the doc comment of an exported symbol"

## XIU2/CloudflareSpeedTest, vxc-migrate

Commit `50b42c7f95cfb06413740ce6e1967578ebe63380`, verdict **different**, 0 findings matched exactly.

Largest differences (class/linter: count):

- extra-finding/doc-comment: 191
- missing-finding/errcheck: 29
- extra-finding/clock-seam: 7
- extra-finding/depguard: 3
- extra-finding/forbidigo: 3
- extra-finding/gochecknoinits: 1
- extra-finding/layout: 1

Samples:

- missing-finding: `main.go:112:23` errcheck (golangci only): "Error return value of `utils.Yellow.Println` is not checked"
- missing-finding: `main.go:125:23` errcheck (golangci only): "Error return value of `utils.Yellow.Printf` is not checked"
- missing-finding: `main.go:127:23` errcheck (golangci only): "Error return value of `utils.Green.Println` is not checked"
- extra-finding: `main.go:20:1` gochecknoinits (vxc-migrate only): "don't use `init` function"
- extra-finding: `main.go:134:22` doc-comment (vxc-migrate only): "inline comment: delete it, or fold real knowledge into the doc comment of an exported symbol"
- extra-finding: `main.go:138:2` doc-comment (vxc-migrate only): "inline comment: delete it, or fold real knowledge into the doc comment of an exported symbol"

## sipeed/picoclaw, vxc-readthrough

Commit `bbf6893ca7afad27f1d00a0f5a45982a549c6ed6`, verdict **different**, 0 findings matched exactly.

Largest differences (class/linter: count):

- extra-finding/canonicalheader: 8
- extra-finding/govet: 8
- extra-finding/recvcheck: 3
- extra-finding/nolintlint: 1
- extra-finding/prealloc: 1
- missing-finding/typecheck: 1

Samples:

- missing-finding: `pkg/channels/matrix/matrix.go:23:2` typecheck (golangci only): "could not import maunium.net/go/mautrix/crypto/cryptohelper (~/go/pkg/mod/mau...
- extra-finding: `pkg/agent/pipeline_llm.go:438:8` prealloc (vxc-readthrough only): "Consider preallocating trimmedStableHistory with capacity len(protectedTurnTail)"
- extra-finding: `pkg/agent/pipeline_streaming.go:354:21` govet (vxc-readthrough only): "inline: Constant reflect.Ptr should be inlined"
- extra-finding: `pkg/config/config.go:1164:6` recvcheck (vxc-readthrough only): "the methods of \"SkillsRegistriesConfig\" use pointer receiver and non-pointer receiver."

## sipeed/picoclaw, vxc-migrate

Commit `bbf6893ca7afad27f1d00a0f5a45982a549c6ed6`, verdict **different**, 0 findings matched exactly.

Largest differences (class/linter: count):

- extra-finding/canonicalheader: 8
- extra-finding/govet: 8
- extra-finding/recvcheck: 3
- extra-finding/nolintlint: 1
- extra-finding/prealloc: 1
- missing-linter/typecheck: 1

Samples:

- missing-linter: `pkg/channels/matrix/matrix.go:23:2` typecheck (golangci only): "could not import maunium.net/go/mautrix/crypto/cryptohelper (~/go/pkg/mod/mau...
- extra-finding: `pkg/agent/pipeline_llm.go:438:8` prealloc (vxc-migrate only): "Consider preallocating trimmedStableHistory with capacity len(protectedTurnTail)"
- extra-finding: `pkg/agent/pipeline_streaming.go:354:21` govet (vxc-migrate only): "inline: Constant reflect.Ptr should be inlined"
- extra-finding: `pkg/config/config.go:1164:6` recvcheck (vxc-migrate only): "the methods of \"SkillsRegistriesConfig\" use pointer receiver and non-pointer receiver."

Configuration gaps reported by migrate:

- vxlint migrate: gci unsupported: formatter: delegated to golangci-lint, which reports unformatted files; vxfmt formats with it
- vxlint migrate: gofmt unsupported: formatter: vxc lint runs it natively through vxfmt; vxlint alone delegates it to golangci-lint
- vxlint migrate: gofumpt unsupported: formatter: delegated to golangci-lint, which reports unformatted files; vxfmt formats with it
- vxlint migrate: goimports unsupported: formatter: vxc lint runs it natively through vxfmt; vxlint alone delegates it to golangci-lint
- vxlint migrate: golines unsupported: formatter: delegated to golangci-lint, which reports unformatted files; vxfmt formats with it
- vxlint migrate: (every other linter) unsupported: enable-all or default all turns on linters vxlint does not have
- vxlint migrate: exclusions.generated unsupported: a .vxlint.yml has no such key: vxlint's own rules skip the files with go/ast's generated marker and the typ...

## hashicorp/consul, vxc-readthrough

Commit `98fd79d3186d9f524bf5a413cab8703ba96cb8ba`, verdict **identical**, 33 findings matched exactly.

## hashicorp/consul, vxc-migrate

Commit `98fd79d3186d9f524bf5a413cab8703ba96cb8ba`, verdict **different**, 33 findings matched exactly.

Largest differences (class/linter: count):

- generated-file/staticcheck: 101

Samples:

- generated-file: `agent/blockingquery/mock_FSMServer.go:117:7` staticcheck (vxc-migrate only): "QF1008: could remove embedded field \"Mock\" from selector"
- generated-file: `agent/blockingquery/mock_RequestOptions.go:89:7` staticcheck (vxc-migrate only): "QF1008: could remove embedded field \"Mock\" from selector"
- generated-file: `agent/blockingquery/mock_ResponseMeta.go:57:7` staticcheck (vxc-migrate only): "QF1008: could remove embedded field \"Mock\" from selector"

Configuration gaps reported by migrate:

- vxlint migrate: gofmt unsupported: formatter: vxc lint runs it natively through vxfmt; vxlint alone delegates it to golangci-lint
- vxlint migrate: formatters.exclusions.generated unsupported: golangci-lint run does not apply it; vxfmt reads it for formatting
- vxlint migrate: exclusions.generated unsupported: a .vxlint.yml has no such key: vxlint's own rules skip the files with go/ast's generated marker and the typ...
- vxc.yml: no max-same-issues or max-issues-per-linter written: golangci-lint caps at 3 per message and 50 per linter unless the config sets them, vxlint does ...
- golangci-lint run reports 1 unformatted files as findings; with vxc.yml the formatters move to fmt: and vxlint reports none (the fmt comparison covers them)

## micro-editor/micro, vxc-readthrough

Commit `fbbc7cc94e3ccea3b81035a89e5faf05ca6b129f`, verdict **different**, 0 findings matched exactly.

Largest differences (class/linter: count):

- extra-finding/doc-comment: 763
- missing-finding/errcheck: 112
- missing-finding/staticcheck: 100
- missing-finding/govet: 37
- extra-finding/gochecknoinits: 20
- extra-finding/clock-seam: 12
- extra-finding/forbidigo: 9
- extra-finding/env-root: 8

Samples:

- missing-finding: `cmd/micro/clean.go:118:15` errcheck (golangci only): "Error return value of `file.Close` is not checked"
- missing-finding: `cmd/micro/clean.go:156:16` errcheck (golangci only): "Error return value of `os.RemoveAll` is not checked"
- missing-finding: `cmd/micro/initlua.go:124:10` govet (golangci only): "composites: github.com/micro-editor/micro/v2/internal/buffer.Loc struct literal uses unkeyed fields"
- extra-finding: `cmd/micro/clean.go:54:2` doc-comment (vxc-readthrough only): "inline comment: delete it, or fold real knowledge into the doc comment of an exported symbol"
- extra-finding: `cmd/micro/clean.go:101:2` doc-comment (vxc-readthrough only): "inline comment: delete it, or fold real knowledge into the doc comment of an exported symbol"
- extra-finding: `cmd/micro/clean.go:148:2` doc-comment (vxc-readthrough only): "inline comment: delete it, or fold real knowledge into the doc comment of an exported symbol"

## micro-editor/micro, vxc-migrate

Commit `fbbc7cc94e3ccea3b81035a89e5faf05ca6b129f`, verdict **different**, 0 findings matched exactly.

Largest differences (class/linter: count):

- extra-finding/doc-comment: 763
- missing-finding/errcheck: 112
- missing-finding/staticcheck: 100
- missing-finding/govet: 37
- extra-finding/gochecknoinits: 20
- extra-finding/clock-seam: 12
- extra-finding/forbidigo: 9
- extra-finding/env-root: 8

Samples:

- missing-finding: `cmd/micro/clean.go:118:15` errcheck (golangci only): "Error return value of `file.Close` is not checked"
- missing-finding: `cmd/micro/clean.go:156:16` errcheck (golangci only): "Error return value of `os.RemoveAll` is not checked"
- missing-finding: `cmd/micro/initlua.go:124:10` govet (golangci only): "composites: github.com/micro-editor/micro/v2/internal/buffer.Loc struct literal uses unkeyed fields"
- extra-finding: `cmd/micro/clean.go:54:2` doc-comment (vxc-migrate only): "inline comment: delete it, or fold real knowledge into the doc comment of an exported symbol"
- extra-finding: `cmd/micro/clean.go:101:2` doc-comment (vxc-migrate only): "inline comment: delete it, or fold real knowledge into the doc comment of an exported symbol"
- extra-finding: `cmd/micro/clean.go:148:2` doc-comment (vxc-migrate only): "inline comment: delete it, or fold real knowledge into the doc comment of an exported symbol"

## goharbor/harbor, vxc-readthrough

Commit `3cc8b5c161d34de16b27c17d1b2fc4bc5a7a046f`, verdict **different**, 0 findings matched exactly.

Largest differences (class/linter: count):

- extra-finding/typecheck: 41
- missing-finding/typecheck: 1

Samples:

- missing-finding: `testing/server/v2.0/handler/handler.go:29:2` typecheck (golangci only): "could not import github.com/goharbor/harbor/src/server/v2.0/restapi (server/v2.0/ha...
- extra-finding: `server/v2.0/handler/artifact.go:50:2` typecheck (vxc-readthrough only): "could not import  (server/v2.0/handler/artifact.go:50:2: no required module provide...
- extra-finding: `server/v2.0/handler/auditlog.go:34:2` typecheck (vxc-readthrough only): "could not import  (server/v2.0/handler/auditlog.go:34:2: no required module provide...
- extra-finding: `server/v2.0/handler/config.go:29:2` typecheck (vxc-readthrough only): "could not import  (server/v2.0/handler/config.go:29:2: no required module provides pa...

## goharbor/harbor, vxc-migrate

Commit `3cc8b5c161d34de16b27c17d1b2fc4bc5a7a046f`, verdict **different**, 0 findings matched exactly.

Largest differences (class/linter: count):

- extra-finding/typecheck: 41
- missing-linter/typecheck: 1

Samples:

- missing-linter: `testing/server/v2.0/handler/handler.go:29:2` typecheck (golangci only): "could not import github.com/goharbor/harbor/src/server/v2.0/restapi (server/v2.0/ha...
- extra-finding: `server/v2.0/handler/artifact.go:50:2` typecheck (vxc-migrate only): "could not import  (server/v2.0/handler/artifact.go:50:2: no required module provides pa...
- extra-finding: `server/v2.0/handler/auditlog.go:34:2` typecheck (vxc-migrate only): "could not import  (server/v2.0/handler/auditlog.go:34:2: no required module provides pa...
- extra-finding: `server/v2.0/handler/config.go:29:2` typecheck (vxc-migrate only): "could not import  (server/v2.0/handler/config.go:29:2: no required module provides packag...

Configuration gaps reported by migrate:

- vxlint migrate: gofmt unsupported: formatter: vxc lint runs it natively through vxfmt; vxlint alone delegates it to golangci-lint
- vxlint migrate: goimports unsupported: formatter: vxc lint runs it natively through vxfmt; vxlint alone delegates it to golangci-lint
- vxlint migrate: formatters.exclusions.generated unsupported: golangci-lint run does not apply it; vxfmt reads it for formatting
- vxlint migrate: exclusions.generated unsupported: a .vxlint.yml has no such key: vxlint's own rules skip the files with go/ast's generated marker and the typ...
- vxc.yml: no max-same-issues or max-issues-per-linter written: golangci-lint caps at 3 per message and 50 per linter unless the config sets them, vxlint does ...

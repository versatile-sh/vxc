# Acceptance run 2026-11-28-rerun2

golangci-lint and vxc on the same pinned commits of the repositories in `accept/repos.jsonl`. Schema of the data: `accept/schema/summary.schema.json`; how to read it and rerun it: `accept/README.md`.

Command: `mise run accept`. Go: go1.27.3.

| Tool | Version | sha256 |
| --- | --- | --- |
| golangci-lint | golangci-lint has version 2.15.0 built with go1.27.0 from 25c5369a on 2026-10-16T11:03:09Z | `d9af4564c05beb2f5e130119aec45e5e89d28e5017d558d3ca382659f2427894` |
| vxc | vxc (devel) (commit 948f7ebd232775fe27cccc80858f428946cd8a16) | `74c8dde49730093c6f63c4f232952ffbbd09755c0012547f9c7b1572c5d7c3cb` |
| vxlint | vxlint (devel) (commit 948f7ebd232775fe27cccc80858f428946cd8a16) | `c7017cd69a0341959643192cb339e1da5b67dafb7f026b91aaf373918fa74563` |
| vxfmt | vxfmt 0.2.0-dev (go1.27.3 gofmt, gofumpt v0.12.0, goimports (golang.org/x/tools v0.53.0), gci v0.14.0 with the toolchain's standard packages, golines (github... | `e3cb4bb821ef81a9703f4259291210fceeb5b8d31b36e784a72bc2c60ae52f2f` |

Repositories: 100 run, 5 excluded. Verdicts: different 31, identical 169. Differences: known 364, missing-linter 1848, message 6, extra-finding 31961, missing-finding 1855, formatter 115, exit-code 4.

| vxc path | identical | different | failed |
| --- | ---: | ---: | ---: |
| vxc-readthrough | 86 | 13 | 1 |
| vxc-migrate | 83 | 16 | 1 |

Failed: a side of the comparison failed (a step did not run, exited with an error, or left no output), so it is never identical; it is counted apart from different.

## Causes across repositories

Every difference that is not known, grouped by the first line of `accept/causes.jsonl` that matches it, or by class, linter and check when none does (`auto/...`), ranked by the repositories it hits. 13 causes; the first 13:

| # | Cause | Issue | Repos | readthrough / migrate | Differences | Example |
| ---: | --- | --- | ---: | --- | ---: | --- |
| 1 | `typecheck-unloadable`: a package does not load at the pinned commit (embed pattern of a build output, cgo header, generated package missing): golangci-lint reports a typecheck find... | [#1083](https://github.com/versatile-sh/vxc/issues/1083) | 10 | 10 / 10 | 34 | fatedier/frp (vxc-readthrough): `web/frpc/embed.go:11:12` typecheck (vxc-readthrough only): "pattern dist: no matching files found" |
| 2 | `fmt-no-section-files`: the files golangci-lint fmt (gofmt) changes where vxfmt did not run, for the same missing fmt: section | [#1061](https://github.com/versatile-sh/vxc/issues/1061) | 3 | 0 / 3 | 110 | robertkrimen/otto (vxc-migrate): `parser/comments_test.go`: golangci-lint fmt changes it, vxfmt does not |
| 3 | `auto/formatter`: formatter: the formatters change other files or produce other content (no cause line matched) |  | 2 | 1 / 1 | 5 | robertkrimen/otto (vxc-readthrough): `parser/comments_test.go:62:1` gofumpt (golangci only): "File is not properly formatted" |
| 4 | `migrate-house-doc-comment`: vxc migrate maps revive's exported rule to doc-comment with its house checks on (inline and trailing comments, line limit) | [#1034](https://github.com/versatile-sh/vxc/issues/1034) | 1 | 0 / 1 | 31645 | tailscale/tailscale (vxc-migrate): `appc/appconnector.go:4:1` doc-comment (vxc-migrate only): "doc comment has 6 lines, the limit is 2" |
| 5 | `migrate-not-ported`: vxc migrate drops linters it cannot port (no delegation from vxc.yml), so their findings are missing | [#1034](https://github.com/versatile-sh/vxc/issues/1034) | 1 | 0 / 1 | 1845 | robertkrimen/otto (vxc-migrate): `ast/comments.go:111:15` exhaustruct_v5 (golangci only): "ast.Comments is missing fields Comments, Current, future, wasLineB... |
| 6 | `auto/missing-finding/wsl_v5`: missing-finding/wsl_v5 (no cause line matched) |  | 1 | 1 / 0 | 1651 | robertkrimen/otto (vxc-readthrough): `ast/comments.go:183:2` wsl_v5 (golangci only): "missing whitespace above this line (invalid statement above range)" |
| 7 | `auto/extra-finding/revive/unhandled-error`: extra-finding/revive/unhandled-error (no cause line matched) |  | 1 | 1 / 1 | 296 | k3s-io/k3s (vxc-readthrough): `cmd/k3s/main.go:188:4` revive (vxc-readthrough only): "unhandled-error: Unhandled error in call to function os.Setenv" |
| 8 | `auto/missing-finding/exhaustruct_v5`: missing-finding/exhaustruct_v5 (no cause line matched) |  | 1 | 1 / 0 | 194 | robertkrimen/otto (vxc-readthrough): `ast/comments.go:111:15` exhaustruct_v5 (golangci only): "ast.Comments is missing fields Comments, Current, future, wasL... |
| 9 | `auto/exit-code`: exit-code: a side failed or the exit codes differ (no cause line matched) |  | 1 | 1 / 1 | 2 | mudler/LocalAI (vxc-readthrough): vxc-readthrough failed: lint exited 7 ; level=warning msg="Can't process result by diff processor: git merge-base origin/ma... |
| 10 | `base-fails`: golangci-lint itself fails on the tree (typecheck of generated sources that are not built): the base side failed, so the comparison cannot be identical | [#1061](https://github.com/versatile-sh/vxc/issues/1061) | 1 | 1 / 1 | 2 | mudler/LocalAI (vxc-readthrough): golangci failed: lint exited 7 ; level=error msg="[linters_context] typechecking error: no non-test Go files in $ACCEPT_CAC... |
| 11 | `no-config-default-set`: no golangci-lint config: vxlint's defaults do not run golangci-lint's default set (errcheck, govet, ineffassign, staticcheck, unused), so its findings are mi... | [#1079](https://github.com/versatile-sh/vxc/issues/1079) | 1 | 1 / 1 | 2 | kubernetes/kubernetes (vxc-readthrough): `test/integration/controlplane/transformation/kms_transformation_test.go:180:73` staticcheck (golangci only): "SA101... |
| 12 | `no-config-house-rules`: no golangci-lint config: vxlint runs its built-in house rules (doc-comment, forbid-call, clock-seam, env-root, layout, no-init, deny-import one-logger) inste... | [#1079](https://github.com/versatile-sh/vxc/issues/1079) | 1 | 1 / 1 | 2 | kubernetes/kubernetes (vxc-readthrough): `test/integration/controlplane/transformation/kms_transformation_test.go:180:51` staticcheck (vxc-readthrough only):... |
| 13 | `file-go-version`: typed analyzers ignore the file's Go version: govet inline and staticcheck SA1019 differ on modules with an older go directive | [#1048](https://github.com/versatile-sh/vxc/issues/1048) | 1 | 0 / 1 | 1 | tailscale/tailscale (vxc-migrate): `util/syspolicy/setting/snapshot.go:238:12` govet (golangci only): "inline: cannot inline: type parameter inference is not... |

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
| prometheus/prometheus | 67907 | v2 | 769 | vxc-readthrough | identical | 0 | 0 | 1 | known 2 | 1 / no fmt step (formatter findings 0 / 0) | 82.1 / 18.9 | 1023.5 / 224.1 | 5815 / 4212 |
| prometheus/prometheus | 67907 | v2 | 769 | vxc-migrate | identical | 0 | 0 | 1 | known 2 | 1 / 1 | 82.1 / 18.5 | 1023.5 / 203.7 | 5815 / 4557 |
| rclone/rclone | 61331 | v2 | 1226 | vxc-readthrough | identical | 0 | 0 | 0 | none | 1 / no fmt step (formatter findings 0 / 0) | 34.5 / 15.8 | 443.3 / 179.6 | 2920 / 3590 |
| rclone/rclone | 61331 | v2 | 1226 | vxc-migrate | identical | 0 | 0 | 0 | none | 1 / 1 | 34.5 / 14.2 | 443.3 / 153.5 | 2920 / 3607 |
| charmbracelet/bubbletea | 45904 | v2 | 126 | vxc-readthrough | identical | 0 | 0 | 0 | none | 2 / no fmt step (formatter findings 0 / 0) | 1.5 / 0.8 | 7.6 / 3.5 | 309 / 1118 |
| charmbracelet/bubbletea | 45904 | v2 | 126 | vxc-migrate | identical | 0 | 0 | 0 | none | 2 / 2 | 1.5 / 0.8 | 7.6 / 2.7 | 309 / 1119 |
| authelia/authelia | 29756 | v2 | 1083 | vxc-readthrough | identical | 0 | 0 | 0 | none | 1 / no fmt step (formatter findings 0 / 0) | 50.9 / 40.1 | 364.0 / 244.1 | 4117 / 2999 |
| authelia/authelia | 29756 | v2 | 1083 | vxc-migrate | identical | 0 | 0 | 0 | none | 1 / 1 | 50.9 / 18.1 | 364.0 / 154.6 | 4117 / 4817 |
| go-playground/validator | 20250 | v2 | 86 | vxc-readthrough | identical | 0 | 0 | 0 | none | 1 / no fmt step (formatter findings 0 / 0) | 2.8 / 1.8 | 26.9 / 15.8 | 792 / 1440 |
| go-playground/validator | 20250 | v2 | 86 | vxc-migrate | identical | 0 | 0 | 0 | none | 1 / 1 | 2.8 / 1.5 | 26.9 / 14.8 | 792 / 1443 |
| jesseduffield/lazydocker | 53473 | v1 | 87 | vxc-readthrough | identical | 6 | 36 | 6 | known 30 | 0 / no fmt step (formatter findings 0 / 0) | 3.6 / 3.0 | 33.5 / 24.6 | 727 / 1113 |
| jesseduffield/lazydocker | 53473 | v1 | 87 | vxc-migrate | identical | 6 | 36 | 6 | known 30 | 0 / 0 | 3.6 / 2.4 | 33.5 / 21.0 | 727 / 1772 |
| TheAlgorithms/Go | 18278 | v1 | 494 | vxc-readthrough | identical | 0 | 32 | 0 | known 33 | 0 / no fmt step (formatter findings 0 / 0) | 1.9 / 1.7 | 18.6 / 15.9 | 319 / 1548 |
| TheAlgorithms/Go | 18278 | v1 | 494 | vxc-migrate | identical | 0 | 32 | 0 | known 33 | 0 / 0 | 1.9 / 1.4 | 18.6 / 15.0 | 319 / 1234 |
| robertkrimen/otto | 8464 | v1 | 135 | vxc-readthrough | different | 415 | 2265 | 416 | known 6, missing-finding 1845, formatter 1 | 1 / no fmt step (formatter findings 1 / 0) | 6.4 / 1.9 | 54.1 / 12.2 | 912 / 1099 |
| robertkrimen/otto | 8464 | v1 | 135 | vxc-migrate | different | 415 | 2265 | 416 | known 6, missing-linter 1845, formatter 1 | 1 / 0 | 6.4 / 1.9 | 54.1 / 12.5 | 912 / 1137 |
| 99designs/aws-vault | 8994 | v1 | 55 | vxc-readthrough | identical | 147 | 198 | 147 | known 51 | 0 / no fmt step (formatter findings 0 / 0) | 4.6 / 1.4 | 31.9 / 7.2 | 768 / 1112 |
| 99designs/aws-vault | 8994 | v1 | 55 | vxc-migrate | identical | 147 | 198 | 147 | known 51 | 0 / 0 | 4.6 / 1.3 | 31.9 / 6.0 | 768 / 1129 |
| segmentio/kafka-go | 8644 | v1 | 269 | vxc-readthrough | identical | 44 | 52 | 44 | known 8 | 6 / no fmt step (formatter findings 4 / 4) | 3.6 / 2.6 | 29.1 / 18.4 | 691 / 1225 |
| segmentio/kafka-go | 8644 | v1 | 269 | vxc-migrate | identical | 44 | 52 | 44 | known 8 | 6 / 6 | 3.6 / 2.5 | 29.1 / 16.9 | 691 / 1131 |
| avelino/awesome-go | 196388 | none | 19 | vxc-readthrough | identical | 8 | 8 | 8 | none | 1 / no fmt step (formatter findings 0 / 0) | 1.6 / 0.9 | 10.6 / 4.0 | 583 / 1244 |
| avelino/awesome-go | 196388 | none | 19 | vxc-migrate | identical | 8 | 8 | 8 | none | 1 / 1 | 1.6 / 0.4 | 10.6 / 1.0 | 583 / 683 |
| ollama/ollama | 188337 | v2 | 1179 | vxc-readthrough | identical | 0 | 0 | 0 | none | 1 / no fmt step (formatter findings 0 / 0) | 38.3 / 37.8 | 271.9 / 243.4 | 2093 / 3507 |
| ollama/ollama | 188337 | v2 | 1179 | vxc-migrate | identical | 0 | 0 | 0 | none | 1 / 1 | 38.3 / 12.5 | 271.9 / 144.9 | 2093 / 3824 |
| kubernetes/kubernetes | 129261 | none | 13980 | vxc-readthrough | different | 7024 | 7025 | 7025 | extra-finding 1, missing-finding 1 | 4 / no fmt step (formatter findings 0 / 0) | 169.3 / 153.6 | 2468.9 / 2214.5 | 12391 / 6630 |
| kubernetes/kubernetes | 129261 | none | 13980 | vxc-migrate | different | 7024 | 7025 | 7025 | extra-finding 1, missing-finding 1 | 4 / 4 | 169.3 / 146.9 | 2468.9 / 2122.9 | 12391 / 6616 |
| JuliusBrussee/caveman | 123340 | none | 712 | vxc-readthrough | identical | 662 | 662 | 662 | none | 9 / no fmt step (formatter findings 0 / 0) | 16.8 / 9.0 | 158.3 / 74.2 | 2074 / 3387 |
| JuliusBrussee/caveman | 123340 | none | 712 | vxc-migrate | identical | 662 | 662 | 662 | none | 9 / 9 | 16.8 / 5.5 | 158.3 / 60.1 | 2074 / 2534 |
| fatedier/frp | 110838 | v2 | 383 | vxc-readthrough | different | 1 | 1 | 2 | extra-finding 1 | 1 / no fmt step (formatter findings 0 / 0) | 6.0 / 3.9 | 42.8 / 39.5 | 718 / 1896 |
| fatedier/frp | 110838 | v2 | 383 | vxc-migrate | different | 1 | 1 | 2 | extra-finding 1 | 1 / 1 | 6.0 / 2.8 | 42.8 / 27.8 | 718 / 2025 |
| infiniflow/ragflow | 94840 | none | 3620 | vxc-readthrough | identical | 1 | 1 | 1 | none | 0 / no fmt step (formatter findings 0 / 0) | 68.6 / 21.3 | 966.3 / 238.6 | 6085 / 4881 |
| infiniflow/ragflow | 94840 | none | 3620 | vxc-migrate | identical | 1 | 1 | 1 | none | 0 / 0 | 68.6 / 15.4 | 966.3 / 166.8 | 6085 / 4713 |
| syncthing/syncthing | 90932 | v2 | 548 | vxc-readthrough | identical | 1 | 1 | 1 | none | 1 / no fmt step (formatter findings 0 / 0) | 7.5 / 3.6 | 74.5 / 27.9 | 968 / 1855 |
| syncthing/syncthing | 90932 | v2 | 548 | vxc-migrate | identical | 1 | 1 | 1 | none | 1 / 1 | 7.5 / 3.5 | 74.5 / 25.8 | 968 / 1989 |
| gohugoio/hugo | 90579 | none | 916 | vxc-readthrough | identical | 993 | 993 | 993 | none | 0 / no fmt step (formatter findings 0 / 0) | 208.3 / 193.0 | 3099.0 / 2883.0 | 7438 / 5681 |
| gohugoio/hugo | 90579 | none | 916 | vxc-migrate | identical | 993 | 993 | 993 | none | 0 / 0 | 208.3 / 191.9 | 3099.0 / 2871.0 | 7438 / 5698 |
| gin-gonic/gin | 89605 | v2 | 99 | vxc-readthrough | identical | 9 | 9 | 9 | none | 3 / no fmt step (formatter findings 1 / 1) | 8.1 / 2.0 | 49.7 / 11.8 | 1035 / 1163 |
| gin-gonic/gin | 89605 | v2 | 99 | vxc-migrate | identical | 9 | 9 | 9 | none | 3 / 3 | 8.1 / 1.2 | 49.7 / 5.3 | 1035 / 1417 |
| junegunn/fzf | 84522 | none | 91 | vxc-readthrough | identical | 132 | 132 | 132 | none | 0 / no fmt step (formatter findings 0 / 0) | 2.1 / 1.4 | 12.4 / 8.5 | 365 / 901 |
| junegunn/fzf | 84522 | none | 91 | vxc-migrate | identical | 132 | 132 | 132 | none | 0 / 0 | 2.1 / 1.1 | 12.4 / 7.0 | 365 / 812 |
| jesseduffield/lazygit | 84138 | v2 | 1366 | vxc-readthrough | identical | 0 | 0 | 0 | none | 0 / no fmt step (formatter findings 0 / 0) | 12.0 / 9.7 | 124.0 / 93.3 | 1441 / 2557 |
| jesseduffield/lazygit | 84138 | v2 | 1366 | vxc-migrate | identical | 0 | 0 | 0 | none | 0 / 0 | 12.0 / 8.4 | 124.0 / 77.3 | 1441 / 2316 |
| netdata/netdata | 81668 | none | 4644 | vxc-readthrough | different | 1 | 1 | 2 | extra-finding 1 | 0 / no fmt step (formatter findings 0 / 0) | 49.2 / 23.6 | 700.2 / 313.4 | 2068 / 2620 |
| netdata/netdata | 81668 | none | 4644 | vxc-migrate | different | 1 | 1 | 2 | extra-finding 1 | 0 / 0 | 49.2 / 23.8 | 700.2 / 298.6 | 2068 / 3641 |
| caddyserver/caddy | 79637 | v2 | 429 | vxc-readthrough | identical | 0 | 0 | 0 | none | 22 / no fmt step (formatter findings 0 / 0) | 13.4 / 7.4 | 145.9 / 66.8 | 2499 / 1850 |
| caddyserver/caddy | 79637 | v2 | 429 | vxc-migrate | identical | 0 | 0 | 0 | none | 22 / 22 | 13.4 / 6.2 | 145.9 / 43.2 | 2499 / 2222 |
| nektos/act | 72815 | v2 | 151 | vxc-readthrough | identical | 3 | 3 | 3 | none | 0 / no fmt step (formatter findings 0 / 0) | 6.5 / 2.7 | 75.3 / 20.6 | 913 / 1369 |
| nektos/act | 72815 | v2 | 151 | vxc-migrate | identical | 3 | 3 | 3 | none | 0 / 0 | 6.5 / 2.5 | 75.3 / 18.8 | 913 / 1376 |
| moby/moby | 72316 | v2 | 2384 | vxc-readthrough | identical | 0 | 0 | 0 | none | 1 / no fmt step (formatter findings 0 / 0) | 43.3 / 33.2 | 589.5 / 445.5 | 5511 / 4072 |
| moby/moby | 72316 | v2 | 2384 | vxc-migrate | identical | 0 | 0 | 0 | none | 1 / 1 | 43.3 / 31.6 | 589.5 / 415.0 | 5511 / 3559 |
| traefik/traefik | 65764 | v2 | 809 | vxc-readthrough | identical | 4 | 4 | 4 | none | 0 / no fmt step (formatter findings 0 / 0) | 272.4 / 22.5 | 2329.8 / 266.6 | 14174 / 6749 |
| traefik/traefik | 65764 | v2 | 809 | vxc-migrate | identical | 4 | 4 | 4 | none | 0 / 0 | 272.4 / 21.6 | 2329.8 / 253.0 | 14174 / 6758 |
| usememos/memos | 64751 | v2 | 576 | vxc-readthrough | identical | 0 | 0 | 2 | known 3 | 0 / no fmt step (formatter findings 0 / 0) | 34.2 / 10.9 | 354.1 / 98.9 | 2551 / 3560 |
| usememos/memos | 64751 | v2 | 576 | vxc-migrate | identical | 0 | 0 | 2 | known 3 | 0 / 0 | 34.2 / 7.9 | 354.1 / 69.3 | 2551 / 3070 |
| FiloSottile/mkcert | 59940 | none | 7 | vxc-readthrough | identical | 18 | 18 | 18 | none | 0 / no fmt step (formatter findings 0 / 0) | 1.1 / 0.7 | 5.2 / 2.1 | 357 / 1218 |
| FiloSottile/mkcert | 59940 | none | 7 | vxc-migrate | identical | 18 | 18 | 18 | none | 0 / 0 | 1.1 / 0.3 | 5.2 / 0.5 | 357 / 564 |
| router-for-me/CLIProxyAPI | 59628 | none | 2523 | vxc-readthrough | identical | 1563 | 1563 | 1563 | none | 2 / no fmt step (formatter findings 0 / 0) | 39.1 / 27.7 | 457.9 / 305.6 | 3736 / 5059 |
| router-for-me/CLIProxyAPI | 59628 | none | 2523 | vxc-migrate | identical | 1563 | 1563 | 1563 | none | 2 / 2 | 39.1 / 25.7 | 457.9 / 293.7 | 3736 / 5517 |
| go-gitea/gitea | 59321 | v2 | 3231 | vxc-readthrough | identical | 0 | 0 | 0 | none | 0 / no fmt step (formatter findings 0 / 0) | 57.4 / 40.8 | 732.3 / 541.5 | 5088 / 3506 |
| go-gitea/gitea | 59321 | v2 | 3231 | vxc-migrate | identical | 0 | 0 | 0 | none | 0 / 0 | 57.4 / 32.1 | 732.3 / 385.0 | 5088 / 4505 |
| multica-ai/multica | 58217 | none | 2986 | vxc-readthrough | identical | 3907 | 3907 | 3907 | none | 13 / no fmt step (formatter findings 0 / 0) | 49.1 / 29.1 | 458.8 / 295.6 | 2891 / 6137 |
| multica-ai/multica | 58217 | none | 2986 | vxc-migrate | identical | 3907 | 3907 | 3907 | none | 13 / 13 | 49.1 / 28.8 | 458.8 / 284.6 | 2891 / 6183 |
| alibaba/open-code-review | 56934 | none | 593 | vxc-readthrough | identical | 464 | 464 | 464 | none | 0 / no fmt step (formatter findings 0 / 0) | 16.2 / 5.5 | 152.1 / 44.2 | 1560 / 2105 |
| alibaba/open-code-review | 56934 | none | 593 | vxc-migrate | identical | 464 | 464 | 464 | none | 0 / 0 | 16.2 / 4.5 | 152.1 / 37.4 | 1560 / 2550 |
| wagoodman/dive | 54773 | v2 | 145 | vxc-readthrough | identical | 0 | 0 | 0 | none | 0 / no fmt step (formatter findings 0 / 0) | 6.1 / 1.9 | 69.4 / 16.1 | 897 / 932 |
| wagoodman/dive | 54773 | v2 | 145 | vxc-migrate | identical | 0 | 0 | 0 | none | 0 / 0 | 6.1 / 0.8 | 69.4 / 7.1 | 897 / 724 |
| etcd-io/etcd | 52661 | none | 1107 | vxc-readthrough | identical | 65 | 65 | 65 | none | 0 / no fmt step (formatter findings 0 / 0) | 5.2 / 4.0 | 46.7 / 26.1 | 920 / 2617 |
| etcd-io/etcd | 52661 | none | 1107 | vxc-migrate | identical | 65 | 65 | 65 | none | 0 / 0 | 5.2 / 2.6 | 46.7 / 17.6 | 920 / 1468 |
| QuantumNous/new-api | 52662 | none | 1152 | vxc-readthrough | identical | 1 | 1 | 1 | none | 1 / no fmt step (formatter findings 0 / 0) | 28.4 / 15.1 | 310.7 / 135.4 | 2765 / 2760 |
| QuantumNous/new-api | 52662 | none | 1152 | vxc-migrate | identical | 1 | 1 | 1 | none | 1 / 1 | 28.4 / 12.5 | 310.7 / 116.9 | 2765 / 2327 |
| ethereum/go-ethereum | 51489 | v2 | 1472 | vxc-readthrough | identical | 0 | 0 | 0 | none | 1 / no fmt step (formatter findings 0 / 0) | 35.1 / 64.9 | 430.0 / 808.6 | 1798 / 5151 |
| ethereum/go-ethereum | 51489 | v2 | 1472 | vxc-migrate | identical | 0 | 0 | 0 | none | 1 / 1 | 35.1 / 37.9 | 430.0 / 348.4 | 1798 / 3063 |
| MHSanaei/3x-ui | 50819 | v2 | 1145 | vxc-readthrough | different | 1 | 2 | 1 | missing-finding 1 | 0 / no fmt step (formatter findings 0 / 0) | 44.1 / 33.7 | 299.6 / 134.9 | 2495 / 2891 |
| MHSanaei/3x-ui | 50819 | v2 | 1145 | vxc-migrate | different | 1 | 2 | 1 | missing-linter 1 | 0 / 0 | 44.1 / 8.2 | 299.6 / 74.0 | 2495 / 3070 |
| mudler/LocalAI | 50592 | v2 | 6296 | vxc-readthrough | different | 0 | 0 | 0 | exit-code 2 | 59 / no fmt step (formatter findings 0 / 0) | 69.9 / 33.1 | 817.7 / 122.9 | 1168 / 3716 |
| mudler/LocalAI | 50592 | v2 | 6296 | vxc-migrate | different | 0 | 0 | 0 | exit-code 2 | 59 / 59 | 69.9 / 9.6 | 817.7 / 63.9 | 1168 / 3423 |
| AlistGo/alist | 50495 | none | 804 | vxc-readthrough | identical | 846 | 846 | 846 | none | 24 / no fmt step (formatter findings 0 / 0) | 45.5 / 30.4 | 369.7 / 124.8 | 2959 / 3205 |
| AlistGo/alist | 50495 | none | 804 | vxc-migrate | identical | 846 | 846 | 846 | none | 24 / 24 | 45.5 / 7.1 | 369.7 / 87.7 | 2959 / 2202 |
| hashicorp/terraform | 50369 | none | 2094 | vxc-readthrough | identical | 1927 | 1927 | 1927 | none | 0 / no fmt step (formatter findings 0 / 0) | 54.0 / 25.1 | 690.1 / 266.2 | 3825 / 4001 |
| hashicorp/terraform | 50369 | none | 2094 | vxc-migrate | identical | 1927 | 1927 | 1927 | none | 0 / 0 | 54.0 / 23.4 | 690.1 / 251.8 | 3825 / 3193 |
| gogs/gogs | 48011 | v2 | 499 | vxc-readthrough | identical | 0 | 0 | 0 | none | 0 / no fmt step (formatter findings 0 / 0) | 17.2 / 6.8 | 173.0 / 61.4 | 1935 / 2733 |
| gogs/gogs | 48011 | v2 | 499 | vxc-migrate | identical | 0 | 0 | 0 | none | 0 / 0 | 17.2 / 4.4 | 173.0 / 41.6 | 1935 / 2074 |
| cli/cli | 47276 | v2 | 1130 | vxc-readthrough | identical | 0 | 0 | 0 | none | 0 / no fmt step (formatter findings 0 / 0) | 12.8 / 9.9 | 171.8 / 129.4 | 972 / 2041 |
| cli/cli | 47276 | v2 | 1130 | vxc-migrate | identical | 0 | 0 | 0 | none | 0 / 0 | 12.8 / 9.2 | 171.8 / 121.1 | 972 / 1839 |
| v2ray/v2ray-core | 46909 | none | 643 | vxc-readthrough | identical | 606 | 606 | 606 | none | 130 / no fmt step (formatter findings 0 / 0) | 5.8 / 3.1 | 58.0 / 27.1 | 783 / 1321 |
| v2ray/v2ray-core | 46909 | none | 643 | vxc-migrate | identical | 606 | 606 | 606 | none | 130 / 130 | 5.8 / 2.4 | 58.0 / 22.4 | 783 / 1942 |
| milvus-io/milvus | 46752 | v2 | 5681 | vxc-readthrough | identical | 1 | 1 | 1 | none | 65 / no fmt step (formatter findings 0 / 0) | 45.5 / 17.2 | 594.1 / 169.0 | 4328 / 2472 |
| milvus-io/milvus | 46752 | v2 | 5681 | vxc-migrate | identical | 1 | 1 | 1 | none | 65 / 65 | 45.5 / 16.6 | 594.1 / 160.6 | 4328 / 2481 |
| Wei-Shaw/sub2api | 46724 | v2 | 3340 | vxc-readthrough | identical | 12 | 12 | 15 | known 3 | 0 / no fmt step (formatter findings 0 / 0) | 83.1 / 40.4 | 559.3 / 309.1 | 6744 / 7978 |
| Wei-Shaw/sub2api | 46724 | v2 | 3340 | vxc-migrate | identical | 12 | 12 | 15 | known 3 | 0 / 0 | 83.1 / 37.2 | 559.3 / 269.3 | 6744 / 8628 |
| juanfont/headscale | 46173 | v2 | 499 | vxc-readthrough | identical | 0 | 0 | 0 | none | 0 / no fmt step (formatter findings 0 / 0) | 37.5 / 16.7 | 434.1 / 167.9 | 3662 / 4155 |
| juanfont/headscale | 46173 | v2 | 499 | vxc-migrate | identical | 0 | 0 | 0 | none | 0 / 0 | 37.5 / 15.5 | 434.1 / 144.0 | 3662 / 4407 |
| spf13/cobra | 44859 | v2 | 36 | vxc-readthrough | identical | 0 | 0 | 0 | none | 0 / no fmt step (formatter findings 0 / 0) | 1.2 / 0.9 | 6.2 / 4.7 | 314 / 524 |
| spf13/cobra | 44859 | v2 | 36 | vxc-migrate | identical | 0 | 0 | 0 | none | 0 / 0 | 1.2 / 1.1 | 6.2 / 4.2 | 314 / 1322 |
| danielmiessler/Fabric | 44790 | none | 269 | vxc-readthrough | identical | 316 | 316 | 316 | none | 0 / no fmt step (formatter findings 0 / 0) | 28.4 / 9.8 | 291.9 / 103.8 | 2731 / 5793 |
| danielmiessler/Fabric | 44790 | none | 269 | vxc-migrate | identical | 316 | 316 | 316 | none | 0 / 0 | 28.4 / 7.9 | 291.9 / 87.2 | 2731 / 4902 |
| XTLS/Xray-core | 43210 | none | 1080 | vxc-readthrough | identical | 1653 | 1653 | 1653 | none | 0 / no fmt step (formatter findings 0 / 0) | 11.4 / 7.4 | 126.5 / 73.1 | 1216 / 1874 |
| XTLS/Xray-core | 43210 | none | 1080 | vxc-migrate | identical | 1653 | 1653 | 1653 | none | 0 / 0 | 11.4 / 5.7 | 126.5 / 66.2 | 1216 / 1907 |
| schollz/croc | 41065 | none | 240 | vxc-readthrough | identical | 607 | 607 | 607 | none | 1 / no fmt step (formatter findings 0 / 0) | 27.9 / 6.9 | 327.4 / 59.2 | 1038 / 2119 |
| schollz/croc | 41065 | none | 240 | vxc-migrate | identical | 607 | 607 | 607 | none | 1 / 1 | 27.9 / 5.8 | 327.4 / 50.3 | 1038 / 2686 |
| yetone/magpie | 42585 | none | 7285 | vxc-readthrough | different | 0 | 1 | 2 | extra-finding 2, missing-finding 1 | 2 / no fmt step (formatter findings 0 / 0) | 87.2 / 33.9 | 588.8 / 292.2 | 7100 / 5395 |
| yetone/magpie | 42585 | none | 7285 | vxc-migrate | different | 0 | 1 | 2 | extra-finding 2, missing-finding 1 | 2 / 2 | 87.2 / 34.6 | 588.8 / 288.7 | 7100 / 5368 |
| pingcap/tidb | 40782 | v2 | 4615 | vxc-readthrough | identical | 1 | 1 | 1 | none | 15 / no fmt step (formatter findings 0 / 0) | 780.4 / 74.7 | 11580.0 / 765.3 | 11386 / 14385 |
| pingcap/tidb | 40782 | v2 | 4615 | vxc-migrate | identical | 1 | 1 | 1 | none | 15 / 15 | 780.4 / 62.0 | 11580.0 / 623.0 | 11386 / 13601 |
| photoprism/photoprism | 40484 | v2 | 3204 | vxc-readthrough | different | 0 | 3 | 3 | message 2, extra-finding 1, missing-finding 1 | 0 / no fmt step (formatter findings 0 / 0) | 16.4 / 12.5 | 154.4 / 90.5 | 1411 / 2926 |
| photoprism/photoprism | 40484 | v2 | 3204 | vxc-migrate | different | 0 | 3 | 3 | missing-linter 1, message 2, extra-finding 1 | 0 / 0 | 16.4 / 4.9 | 154.4 / 46.1 | 1411 / 2926 |
| gofiber/fiber | 40344 | v2 | 425 | vxc-readthrough | identical | 8 | 8 | 8 | none | 0 / no fmt step (formatter findings 0 / 0) | 16.3 / 14.7 | 184.8 / 183.8 | 2516 / 3384 |
| gofiber/fiber | 40344 | v2 | 425 | vxc-migrate | identical | 8 | 8 | 8 | none | 0 / 0 | 16.3 / 11.2 | 184.8 / 112.6 | 2516 / 4453 |
| SagerNet/sing-box | 40390 | v2 | 1235 | vxc-readthrough | identical | 0 | 0 | 2 | known 3 | 0 / no fmt step (formatter findings 0 / 0) | 32.2 / 13.7 | 340.4 / 123.8 | 1578 / 3544 |
| SagerNet/sing-box | 40390 | v2 | 1235 | vxc-migrate | identical | 0 | 0 | 2 | known 3 | 0 / 0 | 32.2 / 11.9 | 340.4 / 109.2 | 1578 / 2316 |
| evanw/esbuild | 40195 | none | 157 | vxc-readthrough | identical | 151 | 151 | 151 | none | 1 / no fmt step (formatter findings 0 / 0) | 3.9 / 3.1 | 30.4 / 21.2 | 559 / 1278 |
| evanw/esbuild | 40195 | none | 157 | vxc-migrate | identical | 151 | 151 | 151 | none | 1 / 1 | 3.9 / 2.7 | 30.4 / 18.6 | 559 / 1678 |
| go-gorm/gorm | 39999 | v2 | 162 | vxc-readthrough | identical | 510 | 510 | 510 | none | 10 / no fmt step (formatter findings 5 / 5) | 2.4 / 1.8 | 17.8 / 12.4 | 367 / 1124 |
| go-gorm/gorm | 39999 | v2 | 162 | vxc-migrate | identical | 510 | 510 | 510 | none | 10 / 10 | 2.4 / 1.5 | 17.8 / 10.1 | 367 / 1671 |
| aquasecurity/trivy | 39833 | v2 | 1657 | vxc-readthrough | identical | 0 | 0 | 0 | none | 5 / no fmt step (formatter findings 0 / 0) | 61.2 / 23.6 | 787.7 / 244.5 | 6396 / 3690 |
| aquasecurity/trivy | 39833 | v2 | 1657 | vxc-migrate | identical | 0 | 0 | 0 | none | 5 / 5 | 61.2 / 24.1 | 787.7 / 243.2 | 6396 / 3916 |
| The-Vibe-Company/quivr | 39669 | none | 957 | vxc-readthrough | identical | 536 | 536 | 536 | none | 4 / no fmt step (formatter findings 0 / 0) | 15.5 / 8.1 | 154.4 / 70.3 | 1806 / 2315 |
| The-Vibe-Company/quivr | 39669 | none | 957 | vxc-migrate | identical | 536 | 536 | 536 | none | 4 / 4 | 15.5 / 6.8 | 154.4 / 61.6 | 1806 / 2088 |
| tailscale/tailscale | 39752 | v2 | 2686 | vxc-readthrough | identical | 44 | 44 | 56 | known 12 | 13 / no fmt step (formatter findings 10 / 10) | 108.5 / 83.9 | 1586.2 / 1199.7 | 4096 / 7851 |
| tailscale/tailscale | 39752 | v2 | 2686 | vxc-migrate | different | 41 | 44 | 31698 | known 14, extra-finding 31645, missing-finding 1 | 13 / 13 | 108.5 / 84.9 | 1586.2 / 1166.5 | 4096 / 7681 |
| docker/compose | 38977 | v2 | 460 | vxc-readthrough | identical | 0 | 0 | 0 | none | 0 / no fmt step (formatter findings 0 / 0) | 15.1 / 5.6 | 88.1 / 49.4 | 1496 / 2112 |
| docker/compose | 38977 | v2 | 460 | vxc-migrate | identical | 0 | 0 | 0 | none | 0 / 0 | 15.1 / 5.3 | 88.1 / 46.9 | 1496 / 1968 |
| harness/harness | 38988 | v2 | 3531 | vxc-readthrough | identical | 1 | 1 | 1 | none | 2 / no fmt step (formatter findings 0 / 0) | 26.5 / 25.0 | 347.7 / 364.4 | 2420 / 3205 |
| harness/harness | 38988 | v2 | 3531 | vxc-migrate | identical | 1 | 1 | 1 | none | 2 / 2 | 26.5 / 21.1 | 347.7 / 269.9 | 2420 / 4589 |
| istio/istio | 38539 | none | 2090 | vxc-readthrough | identical | 1254 | 1254 | 1254 | none | 0 / no fmt step (formatter findings 0 / 0) | 116.6 / 88.1 | 1683.8 / 1209.0 | 7155 / 12570 |
| istio/istio | 38539 | none | 2090 | vxc-migrate | identical | 1254 | 1254 | 1254 | none | 0 / 0 | 116.6 / 82.8 | 1683.8 / 1190.7 | 7155 / 11806 |
| glanceapp/glance | 38403 | none | 53 | vxc-readthrough | identical | 44 | 44 | 44 | none | 2 / no fmt step (formatter findings 0 / 0) | 4.6 / 2.8 | 24.5 / 10.7 | 896 / 1482 |
| glanceapp/glance | 38403 | none | 53 | vxc-migrate | identical | 44 | 44 | 44 | none | 2 / 2 | 4.6 / 0.8 | 24.5 / 3.7 | 896 / 1061 |
| Tencent/WeKnora | 38386 | v2 | 3919 | vxc-readthrough | identical | 5176 | 5177 | 5185 | known 10 | 87 / no fmt step (formatter findings 68 / 68) | 91.0 / 51.2 | 968.0 / 353.1 | 6378 / 5739 |
| Tencent/WeKnora | 38386 | v2 | 3919 | vxc-migrate | identical | 5176 | 5177 | 5185 | known 10 | 87 / 87 | 91.0 / 24.4 | 968.0 / 252.3 | 6378 / 5681 |
| IceWhaleTech/CasaOS | 37750 | none | 146 | vxc-readthrough | identical | 1 | 1 | 1 | none | 4 / no fmt step (formatter findings 0 / 0) | 5.7 / 0.6 | 52.8 / 2.7 | 547 / 765 |
| IceWhaleTech/CasaOS | 37750 | none | 146 | vxc-migrate | identical | 1 | 1 | 1 | none | 4 / 4 | 5.7 / 0.6 | 52.8 / 2.8 | 547 / 747 |
| 1Panel-dev/1Panel | 37537 | none | 769 | vxc-readthrough | identical | 1 | 1 | 1 | none | 3 / no fmt step (formatter findings 0 / 0) | 21.2 / 6.8 | 217.0 / 46.6 | 3226 / 2970 |
| 1Panel-dev/1Panel | 37537 | none | 769 | vxc-migrate | identical | 1 | 1 | 1 | none | 3 / 3 | 21.2 / 4.0 | 217.0 / 24.9 | 3226 / 1850 |
| restic/restic | 37515 | v2 | 560 | vxc-readthrough | identical | 0 | 0 | 0 | none | 0 / no fmt step (formatter findings 0 / 0) | 10.9 / 5.0 | 125.9 / 52.1 | 1384 / 1967 |
| restic/restic | 37515 | v2 | 560 | vxc-migrate | identical | 0 | 0 | 0 | none | 0 / 0 | 10.9 / 3.5 | 125.9 / 38.8 | 1384 / 2311 |
| wailsapp/wails | 37219 | v1 | 443 | vxc-readthrough | identical | 1 | 1 | 1 | none | 114 / no fmt step (formatter findings 0 / 0) | 3.2 / 2.2 | 21.7 / 5.4 | 450 / 854 |
| wailsapp/wails | 37219 | v1 | 443 | vxc-migrate | different | 1 | 1 | 1 | formatter 109 | 114 / 9 | 3.2 / 2.2 | 21.7 / 5.6 | 450 / 838 |
| hashicorp/vault | 36569 | v2 | 2642 | vxc-readthrough | identical | 4050 | 4050 | 4050 | none | 0 / no fmt step (formatter findings 0 / 0) | 108.4 / 28.6 | 1387.9 / 330.0 | 8934 / 6134 |
| hashicorp/vault | 36569 | v2 | 2642 | vxc-migrate | identical | 4050 | 4050 | 4050 | none | 0 / 0 | 108.4 / 21.4 | 1387.9 / 254.5 | 8934 / 6157 |
| seaweedfs/seaweedfs | 36298 | none | 3943 | vxc-readthrough | identical | 1 | 1 | 1 | none | 3 / no fmt step (formatter findings 0 / 0) | 60.9 / 13.5 | 805.8 / 114.2 | 4241 / 3496 |
| seaweedfs/seaweedfs | 36298 | none | 3943 | vxc-migrate | identical | 1 | 1 | 1 | none | 3 / 3 | 60.9 / 10.5 | 805.8 / 76.5 | 4241 / 3323 |
| binwiederhier/ntfy | 35794 | none | 302 | vxc-readthrough | different | 0 | 1 | 1 | extra-finding 1, missing-finding 1 | 0 / no fmt step (formatter findings 0 / 0) | 10.2 / 3.2 | 111.4 / 26.2 | 1165 / 1824 |
| binwiederhier/ntfy | 35794 | none | 302 | vxc-migrate | different | 0 | 1 | 1 | extra-finding 1, missing-finding 1 | 0 / 0 | 10.2 / 2.0 | 111.4 / 16.5 | 1165 / 2072 |
| derailed/k9s | 35094 | v2 | 536 | vxc-readthrough | identical | 0 | 0 | 0 | none | 0 / no fmt step (formatter findings 0 / 0) | 32.5 / 9.8 | 395.7 / 73.5 | 3969 / 3419 |
| derailed/k9s | 35094 | v2 | 536 | vxc-migrate | identical | 0 | 0 | 0 | none | 0 / 0 | 32.5 / 9.1 | 395.7 / 64.3 | 3969 / 3499 |
| vxcontrol/pentagi | 35188 | v2 | 761 | vxc-readthrough | identical | 4 | 4 | 4 | none | 6 / no fmt step (formatter findings 0 / 0) | 22.0 / 12.6 | 267.6 / 127.8 | 1737 / 3097 |
| vxcontrol/pentagi | 35188 | v2 | 761 | vxc-migrate | identical | 4 | 4 | 4 | none | 6 / 6 | 22.0 / 13.0 | 267.6 / 130.1 | 1737 / 3739 |
| v2fly/v2ray-core | 34814 | none | 1301 | vxc-readthrough | identical | 1098 | 1098 | 1098 | none | 1 / no fmt step (formatter findings 0 / 0) | 13.3 / 6.5 | 151.0 / 59.9 | 1399 / 1965 |
| v2fly/v2ray-core | 34814 | none | 1301 | vxc-migrate | identical | 1098 | 1098 | 1098 | none | 1 / 1 | 13.3 / 4.6 | 151.0 / 51.5 | 1399 / 1415 |
| github/github-mcp-server | 34809 | v2 | 340 | vxc-readthrough | identical | 0 | 0 | 0 | none | 0 / no fmt step (formatter findings 0 / 0) | 15.2 / 8.4 | 83.5 / 61.8 | 1553 / 3137 |
| github/github-mcp-server | 34809 | v2 | 340 | vxc-migrate | identical | 0 | 0 | 0 | none | 0 / 0 | 15.2 / 7.8 | 83.5 / 57.9 | 1553 / 3142 |
| k3s-io/k3s | 34540 | v2 | 344 | vxc-readthrough | different | 28 | 28 | 178 | known 2, extra-finding 148 | 5 / no fmt step (formatter findings 0 / 0) | 79.8 / 10.9 | 1131.4 / 112.6 | 4298 / 4104 |
| k3s-io/k3s | 34540 | v2 | 344 | vxc-migrate | different | 28 | 28 | 178 | known 2, extra-finding 148 | 5 / 5 | 79.8 / 7.7 | 1131.4 / 72.4 | 4298 / 2852 |
| ehang-io/nps | 34256 | none | 62 | vxc-readthrough | identical | 1 | 1 | 1 | none | 22 / no fmt step (formatter findings 0 / 0) | 20.5 / 1.8 | 64.8 / 10.4 | 1045 / 1901 |
| ehang-io/nps | 34256 | none | 62 | vxc-migrate | identical | 1 | 1 | 1 | none | 22 / 22 | 20.5 / 0.9 | 64.8 / 2.6 | 1045 / 781 |
| halfrost/LeetCode-Go | 33804 | none | 1642 | vxc-readthrough | identical | 274 | 274 | 274 | none | 0 / no fmt step (formatter findings 0 / 0) | 8.8 / 9.7 | 106.3 / 102.1 | 663 / 1122 |
| halfrost/LeetCode-Go | 33804 | none | 1642 | vxc-migrate | identical | 274 | 274 | 274 | none | 0 / 0 | 8.8 / 9.4 | 106.3 / 99.2 | 663 / 1173 |
| zeromicro/go-zero | 33450 | none | 1026 | vxc-readthrough | identical | 808 | 808 | 808 | none | 7 / no fmt step (formatter findings 0 / 0) | 23.8 / 6.2 | 315.1 / 65.3 | 2271 / 2330 |
| zeromicro/go-zero | 33450 | none | 1026 | vxc-migrate | identical | 808 | 808 | 808 | none | 7 / 7 | 23.8 / 4.3 | 315.1 / 45.8 | 2271 / 2357 |
| podman-container-tools/podman | 33411 | v2 | 1532 | vxc-readthrough | identical | 0 | 0 | 0 | none | 0 / no fmt step (formatter findings 0 / 0) | 25.7 / 65.0 | 243.7 / 291.0 | 2506 / 2939 |
| podman-container-tools/podman | 33411 | v2 | 1532 | vxc-migrate | identical | 0 | 0 | 0 | none | 0 / 0 | 25.7 / 62.3 | 243.7 / 249.6 | 2506 / 2738 |
| projectdiscovery/nuclei | 33386 | none | 1122 | vxc-readthrough | identical | 0 | 0 | 0 | none | 31 / no fmt step (formatter findings 0 / 0) | 72.3 / 47.3 | 749.5 / 337.2 | 4673 / 4455 |
| projectdiscovery/nuclei | 33386 | none | 1122 | vxc-migrate | identical | 0 | 0 | 0 | none | 31 / 31 | 72.3 / 21.8 | 749.5 / 265.3 | 4673 / 3420 |
| labstack/echo | 32849 | v2 | 115 | vxc-readthrough | identical | 1 | 1 | 1 | none | 1 / no fmt step (formatter findings 0 / 0) | 2.8 / 1.7 | 17.7 / 10.2 | 609 / 1279 |
| labstack/echo | 32849 | v2 | 115 | vxc-migrate | identical | 1 | 1 | 1 | none | 1 / 1 | 2.8 / 1.2 | 17.7 / 7.4 | 609 / 740 |
| cockroachdb/cockroach | 32640 | none | 9439 | vxc-readthrough | different | 1 | 1 | 3 | extra-finding 2 | 9 / no fmt step (formatter findings 0 / 0) | 50.8 / 15.3 | 623.8 / 62.9 | 2707 / 2067 |
| cockroachdb/cockroach | 32640 | none | 9439 | vxc-migrate | different | 1 | 1 | 3 | extra-finding 2 | 9 / 9 | 50.8 / 15.1 | 623.8 / 60.6 | 2707 / 2111 |
| beego/beego | 32429 | none | 363 | vxc-readthrough | identical | 710 | 710 | 710 | none | 0 / no fmt step (formatter findings 0 / 0) | 28.6 / 24.8 | 130.8 / 56.6 | 913 / 1576 |
| beego/beego | 32429 | none | 363 | vxc-migrate | identical | 710 | 710 | 710 | none | 0 / 0 | 28.6 / 2.4 | 130.8 / 24.6 | 913 / 1957 |
| grafana/k6 | 32427 | none | 913 | vxc-readthrough | identical | 1 | 1 | 1 | none | 0 / no fmt step (formatter findings 0 / 0) | 17.7 / 14.8 | 217.0 / 168.4 | 1580 / 2968 |
| grafana/k6 | 32427 | none | 913 | vxc-migrate | identical | 1 | 1 | 1 | none | 0 / 0 | 17.7 / 14.4 | 217.0 / 167.2 | 1580 / 2707 |
| kubernetes/minikube | 32278 | v2 | 819 | vxc-readthrough | identical | 0 | 0 | 0 | none | 8 / no fmt step (formatter findings 0 / 0) | 28.5 / 10.3 | 381.9 / 91.9 | 3044 / 2774 |
| kubernetes/minikube | 32278 | v2 | 819 | vxc-migrate | identical | 0 | 0 | 0 | none | 8 / 8 | 28.5 / 5.8 | 381.9 / 54.3 | 3044 / 1887 |
| iawia002/lux | 31860 | v1 | 122 | vxc-readthrough | identical | 58 | 70 | 58 | known 12 | 0 / no fmt step (formatter findings 0 / 0) | 8.0 / 2.3 | 41.5 / 17.3 | 925 / 2017 |
| iawia002/lux | 31860 | v1 | 122 | vxc-migrate | identical | 58 | 70 | 58 | known 12 | 0 / 0 | 8.0 / 2.2 | 41.5 / 15.4 | 925 / 1627 |
| abiosoft/colima | 31866 | v2 | 115 | vxc-readthrough | identical | 0 | 0 | 0 | none | 0 / no fmt step (formatter findings 0 / 0) | 2.1 / 1.2 | 15.3 / 7.8 | 560 / 637 |
| abiosoft/colima | 31866 | v2 | 115 | vxc-migrate | identical | 0 | 0 | 0 | none | 0 / 0 | 2.1 / 0.8 | 15.3 / 4.6 | 560 / 505 |
| gitleaks/gitleaks | 31395 | v2 | 214 | vxc-readthrough | identical | 2 | 2 | 2 | none | 0 / no fmt step (formatter findings 0 / 0) | 4.3 / 2.5 | 28.9 / 9.0 | 812 / 1518 |
| gitleaks/gitleaks | 31395 | v2 | 214 | vxc-migrate | identical | 2 | 2 | 2 | none | 0 / 0 | 4.3 / 0.7 | 28.9 / 3.1 | 812 / 911 |
| netbirdio/netbird | 31335 | v2 | 2989 | vxc-readthrough | different | 1 | 2 | 1 | missing-finding 1 | 20 / no fmt step (formatter findings 0 / 0) | 71.8 / 44.7 | 817.6 / 337.1 | 3581 / 3424 |
| netbirdio/netbird | 31335 | v2 | 2989 | vxc-migrate | different | 1 | 2 | 1 | missing-linter 1 | 20 / 20 | 71.8 / 23.1 | 817.6 / 316.7 | 3581 / 3336 |
| opentofu/opentofu | 31025 | v2 | 1946 | vxc-readthrough | identical | 0 | 0 | 0 | none | 4 / no fmt step (formatter findings 0 / 0) | 42.7 / 19.7 | 561.2 / 215.4 | 3069 / 4181 |
| opentofu/opentofu | 31025 | v2 | 1946 | vxc-migrate | identical | 0 | 0 | 0 | none | 4 / 4 | 42.7 / 17.6 | 561.2 / 189.5 | 3069 / 3416 |
| chubin/wttr.in | 30827 | v1 | 101 | vxc-readthrough | identical | 1 | 1 | 1 | none | 12 / no fmt step (formatter findings 0 / 0) | 20.2 / 19.4 | 44.3 / 28.3 | 672 / 1193 |
| chubin/wttr.in | 30827 | v1 | 101 | vxc-migrate | different | 1 | 1 | 1 | formatter 4 | 12 / 8 | 20.2 / 1.5 | 44.3 / 9.8 | 672 / 1455 |
| spf13/viper | 30557 | v2 | 33 | vxc-readthrough | identical | 1 | 1 | 1 | none | 0 / no fmt step (formatter findings 0 / 0) | 2.2 / 1.4 | 15.8 / 7.2 | 814 / 1183 |
| spf13/viper | 30557 | v2 | 33 | vxc-migrate | identical | 1 | 1 | 1 | none | 0 / 0 | 2.2 / 1.4 | 15.8 / 6.8 | 814 / 1341 |
| helm/helm | 30505 | v2 | 559 | vxc-readthrough | identical | 0 | 5 | 0 | known 6 | 0 / no fmt step (formatter findings 0 / 0) | 28.6 / 5.8 | 359.0 / 59.9 | 4360 / 3044 |
| helm/helm | 30505 | v2 | 559 | vxc-migrate | identical | 0 | 5 | 0 | known 6 | 0 / 0 | 28.6 / 5.8 | 359.0 / 55.3 | 4360 / 2309 |
| XIU2/CloudflareSpeedTest | 30306 | none | 8 | vxc-readthrough | identical | 29 | 29 | 29 | none | 2 / no fmt step (formatter findings 0 / 0) | 1.3 / 0.9 | 7.0 / 3.2 | 420 / 1131 |
| XIU2/CloudflareSpeedTest | 30306 | none | 8 | vxc-migrate | identical | 29 | 29 | 29 | none | 2 / 2 | 1.3 / 0.4 | 7.0 / 0.8 | 420 / 587 |
| sipeed/picoclaw | 30176 | v2 | 868 | vxc-readthrough | different | 0 | 1 | 1 | message 1 | 1 / no fmt step (formatter findings 0 / 0) | 22.7 / 9.6 | 280.4 / 102.8 | 2318 / 3734 |
| sipeed/picoclaw | 30176 | v2 | 868 | vxc-migrate | different | 0 | 1 | 1 | message 1 | 1 / 1 | 22.7 / 8.3 | 280.4 / 79.9 | 2318 / 2775 |
| hashicorp/consul | 30127 | v2 | 2481 | vxc-readthrough | identical | 33 | 33 | 33 | none | 1 / no fmt step (formatter findings 1 / 1) | 69.0 / 26.0 | 721.0 / 330.2 | 6509 / 5295 |
| hashicorp/consul | 30127 | v2 | 2481 | vxc-migrate | identical | 33 | 33 | 33 | none | 1 / 1 | 69.0 / 22.7 | 721.0 / 283.9 | 6509 / 4980 |
| micro-editor/micro | 29990 | none | 97 | vxc-readthrough | identical | 254 | 254 | 254 | none | 0 / no fmt step (formatter findings 0 / 0) | 2.8 / 1.8 | 23.4 / 10.4 | 903 / 1597 |
| micro-editor/micro | 29990 | none | 97 | vxc-migrate | identical | 254 | 254 | 254 | none | 0 / 0 | 2.8 / 1.1 | 23.4 / 5.0 | 903 / 986 |
| goharbor/harbor | 29817 | v2 | 1617 | vxc-readthrough | different | 1 | 1 | 2 | extra-finding 1 | 0 / no fmt step (formatter findings 0 / 0) | 23.2 / 12.0 | 316.9 / 159.3 | 1414 / 1772 |
| goharbor/harbor | 29817 | v2 | 1617 | vxc-migrate | different | 1 | 1 | 2 | extra-finding 1 | 0 / 0 | 23.2 / 10.8 | 316.9 / 143.2 | 1414 / 1651 |

Timings are one run each on a shared machine with warm caches where an earlier run left them: read them as orders of magnitude, not as a benchmark.

## prometheus/prometheus, vxc-readthrough

Commit `ccdfcea89903f5966d3f6b73631f1b37f907dbeb`, verdict **identical**, 0 findings matched exactly.

Largest differences (class/linter: count):

- known/fmt: 1
- known/revive: 1

Samples:

- known: `promql/estimate.go:378:2` revive (vxc-readthrough only): "time-naming: var histogramSampleWindowMin is of type time.Duration; don't use unit-specific suffix...
- known: would be exit-code: open single-repository cause tracked in #1148: the lint exit follows from the finding it tracks

## prometheus/prometheus, vxc-migrate

Commit `ccdfcea89903f5966d3f6b73631f1b37f907dbeb`, verdict **identical**, 0 findings matched exactly.

Largest differences (class/linter: count):

- known/fmt: 1
- known/revive: 1

Samples:

- known: `promql/estimate.go:378:2` revive (vxc-migrate only): "time-naming: var histogramSampleWindowMin is of type time.Duration; don't use unit-specific suffix \"M...
- known: would be exit-code: open single-repository cause tracked in #1148: the lint exit follows from the finding it tracks

Configuration gaps reported by migrate:

- vxlint migrate: gci unsupported: formatter: delegated to golangci-lint, which reports unformatted files; vxfmt formats with it
- vxlint migrate: gofumpt unsupported: formatter: delegated to golangci-lint, which reports unformatted files; vxfmt formats with it
- vxlint migrate: goimports unsupported: formatter: vxc lint runs it natively through vxfmt; vxlint alone delegates it to golangci-lint

## rclone/rclone, vxc-readthrough

Commit `311d5270607240dac5774f0a7dd727ca5c02f943`, verdict **identical**, 0 findings matched exactly.

## rclone/rclone, vxc-migrate

Commit `311d5270607240dac5774f0a7dd727ca5c02f943`, verdict **identical**, 0 findings matched exactly.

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

## authelia/authelia, vxc-readthrough

Commit `c1c01b7cfc2a10d9720e3cd9b5fc244519702f5e`, verdict **identical**, 0 findings matched exactly.

## authelia/authelia, vxc-migrate

Commit `c1c01b7cfc2a10d9720e3cd9b5fc244519702f5e`, verdict **identical**, 0 findings matched exactly.

Configuration gaps reported by migrate:

- vxlint migrate: gci unsupported: formatter: delegated to golangci-lint, which reports unformatted files; vxfmt formats with it
- vxlint migrate: gofmt unsupported: formatter: vxc lint runs it natively through vxfmt; vxlint alone delegates it to golangci-lint
- vxlint migrate: goimports unsupported: formatter: vxc lint runs it natively through vxfmt; vxlint alone delegates it to golangci-lint
- vxlint migrate: wsl_v5 unsupported: keep running golangci-lint for it
- vxlint migrate: formatters.exclusions.generated unsupported: golangci-lint run does not apply it; vxfmt reads it for formatting

## go-playground/validator, vxc-readthrough

Commit `5e29d8d3e539a4175fa1b7bc2d8826f0d0d5802f`, verdict **identical**, 0 findings matched exactly.

## go-playground/validator, vxc-migrate

Commit `5e29d8d3e539a4175fa1b7bc2d8826f0d0d5802f`, verdict **identical**, 0 findings matched exactly.

Configuration gaps reported by migrate:

- vxlint migrate: (every other linter) unsupported: enable-all or default all turns on linters vxlint does not have

## jesseduffield/lazydocker, vxc-readthrough

Commit `596fd59df6b088bb1e38c5bb08cd4fbf28b3ebfb`, verdict **identical**, 6 findings matched exactly.

Largest differences (class/linter: count):

- known/staticcheck: 30

Samples:

- known: `pkg/commands/image.go:60:14` staticcheck (golangci only): "QF1004: could use strings.ReplaceAll instead"
- known: `pkg/commands/os.go:223:9` staticcheck (golangci only): "QF1004: could use strings.ReplaceAll instead"
- known: `pkg/commands/ssh/ssh.go:47:7` staticcheck (golangci only): "ST1006: receiver name should be a reflection of its identity; don't use generic names such as \"...

## jesseduffield/lazydocker, vxc-migrate

Commit `596fd59df6b088bb1e38c5bb08cd4fbf28b3ebfb`, verdict **identical**, 6 findings matched exactly.

Largest differences (class/linter: count):

- known/staticcheck: 30

Samples:

- known: `pkg/commands/image.go:60:14` staticcheck (golangci only): "QF1004: could use strings.ReplaceAll instead"
- known: `pkg/commands/os.go:223:9` staticcheck (golangci only): "QF1004: could use strings.ReplaceAll instead"
- known: `pkg/commands/ssh/ssh.go:47:7` staticcheck (golangci only): "ST1006: receiver name should be a reflection of its identity; don't use generic names such as \"...

Configuration gaps reported by migrate:

- vxlint migrate: gofumpt unsupported: keep running golangci-lint for it
- vxlint migrate: goimports unsupported: keep running golangci-lint for it

## TheAlgorithms/Go, vxc-readthrough

Commit `5ba447ec5ff3d1213de65b92e726ee74c5d5cc19`, verdict **identical**, 0 findings matched exactly.

Largest differences (class/linter: count):

- known/staticcheck: 32
- known/fmt: 1

Samples:

- known: `conversion/binarytodecimal.go:34:19` staticcheck (golangci only): "ST1023: should omit type int from declaration; it will be inferred from the right-hand side"
- known: `conversion/decimaltobinary.go:41:13` staticcheck (golangci only): "ST1023: should omit type string from declaration; it will be inferred from the right-hand...
- known: `dynamic/wildcardmatching.go:25:4` staticcheck (golangci only): "QF1003: could use tagged switch on p[j-1]"

## TheAlgorithms/Go, vxc-migrate

Commit `5ba447ec5ff3d1213de65b92e726ee74c5d5cc19`, verdict **identical**, 0 findings matched exactly.

Largest differences (class/linter: count):

- known/staticcheck: 32
- known/fmt: 1

Samples:

- known: `conversion/binarytodecimal.go:34:19` staticcheck (golangci only): "ST1023: should omit type int from declaration; it will be inferred from the right-hand side"
- known: `conversion/decimaltobinary.go:41:13` staticcheck (golangci only): "ST1023: should omit type string from declaration; it will be inferred from the right-hand...
- known: `dynamic/wildcardmatching.go:25:4` staticcheck (golangci only): "QF1003: could use tagged switch on p[j-1]"

## robertkrimen/otto, vxc-readthrough

Commit `c96866b0bbd17b9b3d06a06984c546bf6715b4b7`, verdict **different**, 415 findings matched exactly.

Largest differences (class/linter: count):

- missing-finding/wsl_v5: 1651
- missing-finding/exhaustruct_v5: 194
- known/staticcheck: 5
- formatter/gofumpt: 1
- known/modernize: 1

Samples:

- missing-finding: `ast/comments.go:111:15` exhaustruct_v5 (golangci only): "ast.Comments is missing fields Comments, Current, future, wasLineBreak, primary, afterBlock"
- missing-finding: `ast/comments.go:183:2` wsl_v5 (golangci only): "missing whitespace above this line (invalid statement above range)"
- missing-finding: `ast/comments.go:197:2` wsl_v5 (golangci only): "missing whitespace above this line (invalid statement above assign)"
- known: `cmpl_evaluate_statement.go:393:3` staticcheck (golangci only): "QF1006: could lift into loop condition"
- known: `parser/expression.go:980:4` staticcheck (golangci only): "QF1006: could lift into loop condition"
- known: `parser/statement.go:476:3` staticcheck (golangci only): "QF1006: could lift into loop condition"
- formatter: `parser/comments_test.go:62:1` gofumpt (golangci only): "File is not properly formatted"

## robertkrimen/otto, vxc-migrate

Commit `c96866b0bbd17b9b3d06a06984c546bf6715b4b7`, verdict **different**, 415 findings matched exactly.

Largest differences (class/linter: count):

- missing-linter/wsl_v5: 1651
- missing-linter/exhaustruct_v5: 194
- known/staticcheck: 5
- formatter/fmt: 1
- known/modernize: 1

Samples:

- missing-linter: `ast/comments.go:111:15` exhaustruct_v5 (golangci only): "ast.Comments is missing fields Comments, Current, future, wasLineBreak, primary, afterBlock"
- missing-linter: `ast/comments.go:183:2` wsl_v5 (golangci only): "missing whitespace above this line (invalid statement above range)"
- missing-linter: `ast/comments.go:197:2` wsl_v5 (golangci only): "missing whitespace above this line (invalid statement above assign)"
- known: `cmpl_evaluate_statement.go:393:3` staticcheck (golangci only): "QF1006: could lift into loop condition"
- known: `parser/expression.go:980:4` staticcheck (golangci only): "QF1006: could lift into loop condition"
- known: `parser/statement.go:476:3` staticcheck (golangci only): "QF1006: could lift into loop condition"
- formatter: `parser/comments_test.go`: golangci-lint fmt changes it, vxfmt does not

Configuration gaps reported by migrate:

- vxlint migrate: (every other linter) unsupported: enable-all or default all turns on linters vxlint does not have
- vxlint migrate: issues.exclude unsupported: message filters are not migrated
- golangci-lint run reports 1 unformatted files as findings; with vxc.yml the formatters move to fmt: and vxlint reports none (the fmt comparison covers them)

## 99designs/aws-vault, vxc-readthrough

Commit `74e2f7ac256f4da1efbc8a48a4c0c364e454acd4`, verdict **identical**, 147 findings matched exactly.

Largest differences (class/linter: count):

- known/staticcheck: 51

Samples:

- known: `cli/add.go:57:10` staticcheck (golangci only): "ST1005: error strings should not be capitalized"
- known: `cli/add.go:63:11` staticcheck (golangci only): "ST1005: error strings should not be capitalized"
- known: `cli/add.go:66:11` staticcheck (golangci only): "ST1005: error strings should not be capitalized"

## 99designs/aws-vault, vxc-migrate

Commit `74e2f7ac256f4da1efbc8a48a4c0c364e454acd4`, verdict **identical**, 147 findings matched exactly.

Largest differences (class/linter: count):

- known/staticcheck: 51

Samples:

- known: `cli/add.go:57:10` staticcheck (golangci only): "ST1005: error strings should not be capitalized"
- known: `cli/add.go:63:11` staticcheck (golangci only): "ST1005: error strings should not be capitalized"
- known: `cli/add.go:66:11` staticcheck (golangci only): "ST1005: error strings should not be capitalized"

Configuration gaps reported by migrate:

- vxlint migrate: exportloopref unsupported: keep running golangci-lint for it
- vxlint migrate: gofmt unsupported: keep running golangci-lint for it
- vxlint migrate: goimports unsupported: keep running golangci-lint for it

## segmentio/kafka-go, vxc-readthrough

Commit `2e0b3968aa51b16beb4e221876499a6ff816cd91`, verdict **identical**, 44 findings matched exactly.

Largest differences (class/linter: count):

- known/staticcheck: 8

Samples:

- known: `builder_test.go:233:6` staticcheck (golangci only): "QF1008: could remove embedded field \"writeBuffer\" from selector"
- known: `describegroups.go:220:14` staticcheck (golangci only): "ST1005: error strings should not be capitalized"
- known: `describegroups.go:278:14` staticcheck (golangci only): "ST1005: error strings should not be capitalized"

## segmentio/kafka-go, vxc-migrate

Commit `2e0b3968aa51b16beb4e221876499a6ff816cd91`, verdict **identical**, 44 findings matched exactly.

Largest differences (class/linter: count):

- known/staticcheck: 8

Samples:

- known: `builder_test.go:233:6` staticcheck (golangci only): "QF1008: could remove embedded field \"writeBuffer\" from selector"
- known: `describegroups.go:220:14` staticcheck (golangci only): "ST1005: error strings should not be capitalized"
- known: `describegroups.go:278:14` staticcheck (golangci only): "ST1005: error strings should not be capitalized"

Configuration gaps reported by migrate:

- vxlint migrate: gofmt unsupported: keep running golangci-lint for it
- vxlint migrate: goimports unsupported: keep running golangci-lint for it
- golangci-lint run reports 4 unformatted files as findings; with vxc.yml the formatters move to fmt: and vxlint reports none (the fmt comparison covers them)

## avelino/awesome-go, vxc-readthrough

Commit `f8e0300c4e039b76fdd19e7c388adb15fe72db3b`, verdict **identical**, 8 findings matched exactly.

## avelino/awesome-go, vxc-migrate

Commit `f8e0300c4e039b76fdd19e7c388adb15fe72db3b`, verdict **identical**, 8 findings matched exactly.

## ollama/ollama, vxc-readthrough

Commit `d227b7e210b569e9e01c6b4b0c40748e73dcd01a`, verdict **identical**, 0 findings matched exactly.

## ollama/ollama, vxc-migrate

Commit `d227b7e210b569e9e01c6b4b0c40748e73dcd01a`, verdict **identical**, 0 findings matched exactly.

Configuration gaps reported by migrate:

- vxlint migrate: gofmt unsupported: formatter: vxc lint runs it natively through vxfmt; vxlint alone delegates it to golangci-lint
- vxlint migrate: gofumpt unsupported: formatter: delegated to golangci-lint, which reports unformatted files; vxfmt formats with it

## kubernetes/kubernetes, vxc-readthrough

Commit `ce9710e510979a14cdbe27f70fd695cf5a703db7`, verdict **different**, 7024 findings matched exactly.

Largest differences (class/linter: count):

- extra-finding/staticcheck: 1
- missing-finding/staticcheck: 1

Samples:

- missing-finding: `test/integration/controlplane/transformation/kms_transformation_test.go:180:73` staticcheck (golangci only): "SA1019: (k8s.io/kms/apis/v1beta1.DecryptReques...
- extra-finding: `test/integration/controlplane/transformation/kms_transformation_test.go:180:51` staticcheck (vxc-readthrough only): "SA1019: k8s.io/kms/apis/v1beta1.Decrypt...

## kubernetes/kubernetes, vxc-migrate

Commit `ce9710e510979a14cdbe27f70fd695cf5a703db7`, verdict **different**, 7024 findings matched exactly.

Largest differences (class/linter: count):

- extra-finding/staticcheck: 1
- missing-finding/staticcheck: 1

Samples:

- missing-finding: `test/integration/controlplane/transformation/kms_transformation_test.go:180:73` staticcheck (golangci only): "SA1019: (k8s.io/kms/apis/v1beta1.DecryptReques...
- extra-finding: `test/integration/controlplane/transformation/kms_transformation_test.go:180:51` staticcheck (vxc-migrate only): "SA1019: k8s.io/kms/apis/v1beta1.DecryptRequ...

## JuliusBrussee/caveman, vxc-readthrough

Commit `e74a11ccdb38b98d15c9f9545787c907dd15f0ab`, verdict **identical**, 662 findings matched exactly.

## JuliusBrussee/caveman, vxc-migrate

Commit `e74a11ccdb38b98d15c9f9545787c907dd15f0ab`, verdict **identical**, 662 findings matched exactly.

## fatedier/frp, vxc-readthrough

Commit `a2c975efb5e55102068065d61cfc17ffe34e939d`, verdict **different**, 1 findings matched exactly.

Largest differences (class/linter: count):

- extra-finding/typecheck: 1

Samples:

- extra-finding: `web/frpc/embed.go:11:12` typecheck (vxc-readthrough only): "pattern dist: no matching files found"

## fatedier/frp, vxc-migrate

Commit `a2c975efb5e55102068065d61cfc17ffe34e939d`, verdict **different**, 1 findings matched exactly.

Largest differences (class/linter: count):

- extra-finding/typecheck: 1

Samples:

- extra-finding: `web/frpc/embed.go:11:12` typecheck (vxc-migrate only): "pattern dist: no matching files found"

Configuration gaps reported by migrate:

- vxlint migrate: gci unsupported: formatter: delegated to golangci-lint, which reports unformatted files; vxfmt formats with it
- vxlint migrate: gofumpt unsupported: formatter: delegated to golangci-lint, which reports unformatted files; vxfmt formats with it
- vxlint migrate: goimports unsupported: formatter: vxc lint runs it natively through vxfmt; vxlint alone delegates it to golangci-lint
- vxlint migrate: formatters.exclusions.generated unsupported: golangci-lint run does not apply it; vxfmt reads it for formatting

## infiniflow/ragflow, vxc-readthrough

Commit `70ed4c95d7eb4af7d893da7d340a4a02550a3b50`, verdict **identical**, 1 findings matched exactly.

## infiniflow/ragflow, vxc-migrate

Commit `70ed4c95d7eb4af7d893da7d340a4a02550a3b50`, verdict **identical**, 1 findings matched exactly.

## syncthing/syncthing, vxc-readthrough

Commit `1107b3cd11dbe267a8b80bbe1f89fb86a070b5c3`, verdict **identical**, 1 findings matched exactly.

## syncthing/syncthing, vxc-migrate

Commit `1107b3cd11dbe267a8b80bbe1f89fb86a070b5c3`, verdict **identical**, 1 findings matched exactly.

Configuration gaps reported by migrate:

- vxlint migrate: gofumpt unsupported: formatter: delegated to golangci-lint, which reports unformatted files; vxfmt formats with it
- vxlint migrate: (every other linter) unsupported: enable-all or default all turns on linters vxlint does not have
- vxlint migrate: formatters.exclusions.generated unsupported: golangci-lint run does not apply it; vxfmt reads it for formatting

## gohugoio/hugo, vxc-readthrough

Commit `37e1b7712ce641ca1e12d381be302a3ba4cb7cc6`, verdict **identical**, 993 findings matched exactly.

## gohugoio/hugo, vxc-migrate

Commit `37e1b7712ce641ca1e12d381be302a3ba4cb7cc6`, verdict **identical**, 993 findings matched exactly.

## gin-gonic/gin, vxc-readthrough

Commit `0f09c3a9b4626d9fe9979cf4d0521d6ae32ab646`, verdict **identical**, 9 findings matched exactly.

## gin-gonic/gin, vxc-migrate

Commit `0f09c3a9b4626d9fe9979cf4d0521d6ae32ab646`, verdict **identical**, 9 findings matched exactly.

Configuration gaps reported by migrate:

- vxlint migrate: gofmt unsupported: formatter: vxc lint runs it natively through vxfmt; vxlint alone delegates it to golangci-lint
- vxlint migrate: gofumpt unsupported: formatter: delegated to golangci-lint, which reports unformatted files; vxfmt formats with it
- vxlint migrate: goimports unsupported: formatter: vxc lint runs it natively through vxfmt; vxlint alone delegates it to golangci-lint
- vxlint migrate: formatters.exclusions.generated unsupported: golangci-lint run does not apply it; vxfmt reads it for formatting
- golangci-lint run reports 1 unformatted files as findings; with vxc.yml the formatters move to fmt: and vxlint reports none (the fmt comparison covers them)

## junegunn/fzf, vxc-readthrough

Commit `ed173e71e44b2a5fa6264ecf232a153dee6994d0`, verdict **identical**, 132 findings matched exactly.

## junegunn/fzf, vxc-migrate

Commit `ed173e71e44b2a5fa6264ecf232a153dee6994d0`, verdict **identical**, 132 findings matched exactly.

## jesseduffield/lazygit, vxc-readthrough

Commit `10f045b8f93232a03e8522f924e65681b0b210d8`, verdict **identical**, 0 findings matched exactly.

## jesseduffield/lazygit, vxc-migrate

Commit `10f045b8f93232a03e8522f924e65681b0b210d8`, verdict **identical**, 0 findings matched exactly.

Configuration gaps reported by migrate:

- vxlint migrate: goimports unsupported: formatter: vxc lint runs it natively through vxfmt; vxlint alone delegates it to golangci-lint
- vxlint migrate: formatters.exclusions.generated unsupported: golangci-lint run does not apply it; vxfmt reads it for formatting

## netdata/netdata, vxc-readthrough

Commit `071786b5b91181bcd2ea2f0063fe2f7ff963af19`, verdict **different**, 1 findings matched exactly.

Largest differences (class/linter: count):

- extra-finding/typecheck: 1

Samples:

- extra-finding: `plugin/ibm.d/pkg/odbcwrapper/wrapper.go:1:0` typecheck (vxc-readthrough only): ": # github.com/netdata/netdata/go/plugins/plugin/ibm.d/pkg/odbcwrapper\nplug...

## netdata/netdata, vxc-migrate

Commit `071786b5b91181bcd2ea2f0063fe2f7ff963af19`, verdict **different**, 1 findings matched exactly.

Largest differences (class/linter: count):

- extra-finding/typecheck: 1

Samples:

- extra-finding: `plugin/ibm.d/pkg/odbcwrapper/wrapper.go:1:0` typecheck (vxc-migrate only): ": # github.com/netdata/netdata/go/plugins/plugin/ibm.d/pkg/odbcwrapper\nplugin/i...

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

## nektos/act, vxc-readthrough

Commit `9ae6f10002ba61c3af7112d2a2df1458e22d872a`, verdict **identical**, 3 findings matched exactly.

## nektos/act, vxc-migrate

Commit `9ae6f10002ba61c3af7112d2a2df1458e22d872a`, verdict **identical**, 3 findings matched exactly.

Configuration gaps reported by migrate:

- vxlint migrate: goimports unsupported: formatter: vxc lint runs it natively through vxfmt; vxlint alone delegates it to golangci-lint
- vxlint migrate: formatters.exclusions.generated unsupported: golangci-lint run does not apply it; vxfmt reads it for formatting

## moby/moby, vxc-readthrough

Commit `645f1c4c50c2d98934d5b099d65811f0f0e71129`, verdict **identical**, 0 findings matched exactly.

## moby/moby, vxc-migrate

Commit `645f1c4c50c2d98934d5b099d65811f0f0e71129`, verdict **identical**, 0 findings matched exactly.

Configuration gaps reported by migrate:

- vxlint migrate: gofmt unsupported: formatter: vxc lint runs it natively through vxfmt; vxlint alone delegates it to golangci-lint
- vxlint migrate: goimports unsupported: formatter: vxc lint runs it natively through vxfmt; vxlint alone delegates it to golangci-lint

## traefik/traefik, vxc-readthrough

Commit `8fcaa7cda47c139b76e02ab3d115c168d093ac04`, verdict **identical**, 4 findings matched exactly.

## traefik/traefik, vxc-migrate

Commit `8fcaa7cda47c139b76e02ab3d115c168d093ac04`, verdict **identical**, 4 findings matched exactly.

Configuration gaps reported by migrate:

- vxlint migrate: gci unsupported: formatter: delegated to golangci-lint, which reports unformatted files; vxfmt formats with it
- vxlint migrate: gofumpt unsupported: formatter: delegated to golangci-lint, which reports unformatted files; vxfmt formats with it
- vxlint migrate: (every other linter) unsupported: enable-all or default all turns on linters vxlint does not have
- vxlint migrate: formatters.exclusions.generated unsupported: golangci-lint run does not apply it; vxfmt reads it for formatting

## usememos/memos, vxc-readthrough

Commit `08e22da2ebbf6c2dd4d9e8666dc5fc5973bcea8d`, verdict **identical**, 0 findings matched exactly.

Largest differences (class/linter: count):

- known/revive: 2
- known/fmt: 1

Samples:

- known: `server/api/attachment_service.go:441:2` revive (vxc-readthrough only): "epoch-naming: var now should have one of these suffixes: Sec, Second, Seconds"
- known: `server/api/test/memo_export_test.go:229:2` revive (vxc-readthrough only): "epoch-naming: var baseTime should have one of these suffixes: Sec, Second, Seconds"
- known: would be exit-code: open single-repository cause tracked in #1147: the lint exit follows from the finding it tracks

## usememos/memos, vxc-migrate

Commit `08e22da2ebbf6c2dd4d9e8666dc5fc5973bcea8d`, verdict **identical**, 0 findings matched exactly.

Largest differences (class/linter: count):

- known/revive: 2
- known/fmt: 1

Samples:

- known: `server/api/attachment_service.go:441:2` revive (vxc-migrate only): "epoch-naming: var now should have one of these suffixes: Sec, Second, Seconds"
- known: `server/api/test/memo_export_test.go:229:2` revive (vxc-migrate only): "epoch-naming: var baseTime should have one of these suffixes: Sec, Second, Seconds"
- known: would be exit-code: open single-repository cause tracked in #1147: the lint exit follows from the finding it tracks

Configuration gaps reported by migrate:

- vxlint migrate: goimports unsupported: formatter: vxc lint runs it natively through vxfmt; vxlint alone delegates it to golangci-lint

## FiloSottile/mkcert, vxc-readthrough

Commit `1c1dc4ed27ed5936046b6398d39cab4d657a2d8e`, verdict **identical**, 18 findings matched exactly.

## FiloSottile/mkcert, vxc-migrate

Commit `1c1dc4ed27ed5936046b6398d39cab4d657a2d8e`, verdict **identical**, 18 findings matched exactly.

## router-for-me/CLIProxyAPI, vxc-readthrough

Commit `dbe641f286a489ecb39e3c041c554371e6add864`, verdict **identical**, 1563 findings matched exactly.

## router-for-me/CLIProxyAPI, vxc-migrate

Commit `dbe641f286a489ecb39e3c041c554371e6add864`, verdict **identical**, 1563 findings matched exactly.

## go-gitea/gitea, vxc-readthrough

Commit `f9a13b6ce24900e0426f2dde8102704835eda987`, verdict **identical**, 0 findings matched exactly.

## go-gitea/gitea, vxc-migrate

Commit `f9a13b6ce24900e0426f2dde8102704835eda987`, verdict **identical**, 0 findings matched exactly.

Configuration gaps reported by migrate:

- vxlint migrate: gci unsupported: formatter: delegated to golangci-lint, which reports unformatted files; vxfmt formats with it
- vxlint migrate: gofumpt unsupported: formatter: delegated to golangci-lint, which reports unformatted files; vxfmt formats with it
- vxlint migrate: exhaustruct_v5 unsupported: keep running golangci-lint for it
- vxlint migrate: formatters.exclusions.generated unsupported: golangci-lint run does not apply it; vxfmt reads it for formatting

## multica-ai/multica, vxc-readthrough

Commit `105434734b00f89c5aa8846c6d49a7f2134f5a9d`, verdict **identical**, 3907 findings matched exactly.

## multica-ai/multica, vxc-migrate

Commit `105434734b00f89c5aa8846c6d49a7f2134f5a9d`, verdict **identical**, 3907 findings matched exactly.

## alibaba/open-code-review, vxc-readthrough

Commit `d4f568f71d3a9d5c5ec972791b1509e40cd31ad1`, verdict **identical**, 464 findings matched exactly.

## alibaba/open-code-review, vxc-migrate

Commit `d4f568f71d3a9d5c5ec972791b1509e40cd31ad1`, verdict **identical**, 464 findings matched exactly.

## wagoodman/dive, vxc-readthrough

Commit `75dea9077a4f0c0328cf0084d9b1e32f2f22df87`, verdict **identical**, 0 findings matched exactly.

## wagoodman/dive, vxc-migrate

Commit `75dea9077a4f0c0328cf0084d9b1e32f2f22df87`, verdict **identical**, 0 findings matched exactly.

Configuration gaps reported by migrate:

- vxlint migrate: formatters.exclusions.generated unsupported: golangci-lint run does not apply it; vxfmt reads it for formatting

## etcd-io/etcd, vxc-readthrough

Commit `4e090c033abc29636df2f844fbdd363adffcd90b`, verdict **identical**, 65 findings matched exactly.

## etcd-io/etcd, vxc-migrate

Commit `4e090c033abc29636df2f844fbdd363adffcd90b`, verdict **identical**, 65 findings matched exactly.

## QuantumNous/new-api, vxc-readthrough

Commit `04dfcbb7128982d78b63a2ecb15f6d20c7305f44`, verdict **identical**, 1 findings matched exactly.

## QuantumNous/new-api, vxc-migrate

Commit `04dfcbb7128982d78b63a2ecb15f6d20c7305f44`, verdict **identical**, 1 findings matched exactly.

## ethereum/go-ethereum, vxc-readthrough

Commit `6fe8b63d41be9218808adb9b25d6b21c55b37b54`, verdict **identical**, 0 findings matched exactly.

## ethereum/go-ethereum, vxc-migrate

Commit `6fe8b63d41be9218808adb9b25d6b21c55b37b54`, verdict **identical**, 0 findings matched exactly.

Configuration gaps reported by migrate:

- vxlint migrate: goimports unsupported: formatter: vxc lint runs it natively through vxfmt; vxlint alone delegates it to golangci-lint
- vxlint migrate: formatters.exclusions.generated unsupported: golangci-lint run does not apply it; vxfmt reads it for formatting

## MHSanaei/3x-ui, vxc-readthrough

Commit `88bda304d8b8e6275308945151466d0a139d7d3c`, verdict **different**, 1 findings matched exactly.

Largest differences (class/linter: count):

- missing-finding/typecheck: 1

Samples:

- missing-finding: `main.go:28:2` typecheck (golangci only): "could not import github.com/mhsanaei/3x-ui/v3/internal/web (internal/web/web.go:60:12: pattern all:dist: no matchi...

## MHSanaei/3x-ui, vxc-migrate

Commit `88bda304d8b8e6275308945151466d0a139d7d3c`, verdict **different**, 1 findings matched exactly.

Largest differences (class/linter: count):

- missing-linter/typecheck: 1

Samples:

- missing-linter: `main.go:28:2` typecheck (golangci only): "could not import github.com/mhsanaei/3x-ui/v3/internal/web (internal/web/web.go:60:12: pattern all:dist: no matchi...

Configuration gaps reported by migrate:

- vxlint migrate: gofumpt unsupported: formatter: delegated to golangci-lint, which reports unformatted files; vxfmt formats with it
- vxlint migrate: goimports unsupported: formatter: vxc lint runs it natively through vxfmt; vxlint alone delegates it to golangci-lint

## mudler/LocalAI, vxc-readthrough

Commit `8249bb94e7e75834a939f30749cbc26c973e2c6e`, verdict **different**, 0 findings matched exactly.

Largest differences (class/linter: count):

- exit-code/exit: 2

Samples:

- exit-code: golangci failed: lint exited 7 ; level=error msg="[linters_context] typechecking error: no non-test Go files in $ACCEPT_CACHE/work/mudler__LocalAI/golangci/t...
- exit-code: vxc-readthrough failed: lint exited 7 ; level=warning msg="Can't process result by diff processor: git merge-base origin/master HEAD: exit status 128: fatal:...

Error: golangci: level=error msg="[linters_context] typechecking error: no non-test Go files in $ACCEPT_CACHE/work/mudler__LocalAI/golangci/tree/pkg/grpc/proto"

Error: vxc-readthrough: level=warning msg="Can't process result by diff processor: git merge-base origin/master HEAD: exit status 128: fatal: Not a valid object nam...

Error: vxc-readthrough: typechecking error: no non-test Go files in $ACCEPT_CACHE/work/mudler__LocalAI/vxc-readthrough/tree/pkg/grpc/proto

## mudler/LocalAI, vxc-migrate

Commit `8249bb94e7e75834a939f30749cbc26c973e2c6e`, verdict **different**, 0 findings matched exactly.

Largest differences (class/linter: count):

- exit-code/exit: 2

Samples:

- exit-code: golangci failed: lint exited 7 ; level=error msg="[linters_context] typechecking error: no non-test Go files in $ACCEPT_CACHE/work/mudler__LocalAI/golangci/t...
- exit-code: vxc-migrate failed: lint exited 7 ; level=warning msg="Can't process result by diff processor: git merge-base origin/master HEAD: exit status 128: fatal: Not...

Error: golangci: level=error msg="[linters_context] typechecking error: no non-test Go files in $ACCEPT_CACHE/work/mudler__LocalAI/golangci/tree/pkg/grpc/proto"

Error: vxc-migrate: level=warning msg="Can't process result by diff processor: git merge-base origin/master HEAD: exit status 128: fatal: Not a valid object name or...

Error: vxc-migrate: typed: packages=3680 roots=791 checked=1087 cached=2593 prefiltered=0

Error: vxc-migrate: typechecking error: no non-test Go files in $ACCEPT_CACHE/work/mudler__LocalAI/vxc-migrate/tree/pkg/grpc/proto

Error: vxc-migrate: files=6255 excluded=0 bytes=0 findings=0 errors=0 warnings=0 cached=0

## AlistGo/alist, vxc-readthrough

Commit `92e745360766cce32564f94a468cb576f577d27e`, verdict **identical**, 846 findings matched exactly.

## AlistGo/alist, vxc-migrate

Commit `92e745360766cce32564f94a468cb576f577d27e`, verdict **identical**, 846 findings matched exactly.

## hashicorp/terraform, vxc-readthrough

Commit `8fe1401433006875e617dfc4b6a4ac37feae17a7`, verdict **identical**, 1927 findings matched exactly.

## hashicorp/terraform, vxc-migrate

Commit `8fe1401433006875e617dfc4b6a4ac37feae17a7`, verdict **identical**, 1927 findings matched exactly.

## gogs/gogs, vxc-readthrough

Commit `43bf2190ee540967c0564fddfd9ae8168a37d0c1`, verdict **identical**, 0 findings matched exactly.

## gogs/gogs, vxc-migrate

Commit `43bf2190ee540967c0564fddfd9ae8168a37d0c1`, verdict **identical**, 0 findings matched exactly.

Configuration gaps reported by migrate:

- vxlint migrate: gofmt unsupported: formatter: vxc lint runs it natively through vxfmt; vxlint alone delegates it to golangci-lint
- vxlint migrate: goimports unsupported: formatter: vxc lint runs it natively through vxfmt; vxlint alone delegates it to golangci-lint
- vxlint migrate: formatters.exclusions.generated unsupported: golangci-lint run does not apply it; vxfmt reads it for formatting

## cli/cli, vxc-readthrough

Commit `aec38089147ae38264668843fa6126022c56a0e4`, verdict **identical**, 0 findings matched exactly.

## cli/cli, vxc-migrate

Commit `aec38089147ae38264668843fa6126022c56a0e4`, verdict **identical**, 0 findings matched exactly.

Configuration gaps reported by migrate:

- vxlint migrate: gofmt unsupported: formatter: vxc lint runs it natively through vxfmt; vxlint alone delegates it to golangci-lint

## v2ray/v2ray-core, vxc-readthrough

Commit `d80440f3d57b45c829dbf513306f7adf9a0f3f76`, verdict **identical**, 606 findings matched exactly.

## v2ray/v2ray-core, vxc-migrate

Commit `d80440f3d57b45c829dbf513306f7adf9a0f3f76`, verdict **identical**, 606 findings matched exactly.

## milvus-io/milvus, vxc-readthrough

Commit `abf63e92a565e5b28e9804bcea3e151187b00099`, verdict **identical**, 1 findings matched exactly.

## milvus-io/milvus, vxc-migrate

Commit `abf63e92a565e5b28e9804bcea3e151187b00099`, verdict **identical**, 1 findings matched exactly.

Configuration gaps reported by migrate:

- vxlint migrate: gci unsupported: formatter: delegated to golangci-lint, which reports unformatted files; vxfmt formats with it
- vxlint migrate: gofmt unsupported: formatter: vxc lint runs it natively through vxfmt; vxlint alone delegates it to golangci-lint
- vxlint migrate: gofumpt unsupported: formatter: delegated to golangci-lint, which reports unformatted files; vxfmt formats with it
- vxlint migrate: goimports unsupported: formatter: vxc lint runs it natively through vxfmt; vxlint alone delegates it to golangci-lint
- vxlint migrate: formatters.exclusions.generated unsupported: golangci-lint run does not apply it; vxfmt reads it for formatting

## Wei-Shaw/sub2api, vxc-readthrough

Commit `4233cc3d8018bf2f399c4c366d94067c42eb697e`, verdict **identical**, 12 findings matched exactly.

Largest differences (class/linter: count):

- known/staticcheck: 3

Samples:

- known: `internal/handler/dto/mappers.go:770:20` staticcheck (vxc-readthrough only): "ST1016: methods on the same type should have the same receiver name (seen 1x \"...
- known: `internal/service/gateway_usage_billing.go:1271:26` staticcheck (vxc-readthrough only): "ST1016: methods on the same type should have the same receiver name ...
- known: `internal/service/openai_images.go:192:31` staticcheck (vxc-readthrough only): "ST1016: methods on the same type should have the same receiver name (seen 1x ...

## Wei-Shaw/sub2api, vxc-migrate

Commit `4233cc3d8018bf2f399c4c366d94067c42eb697e`, verdict **identical**, 12 findings matched exactly.

Largest differences (class/linter: count):

- known/staticcheck: 3

Samples:

- known: `internal/handler/dto/mappers.go:770:20` staticcheck (vxc-migrate only): "ST1016: methods on the same type should have the same receiver name (seen 1x \"l\",...
- known: `internal/service/gateway_usage_billing.go:1271:26` staticcheck (vxc-migrate only): "ST1016: methods on the same type should have the same receiver name (see...
- known: `internal/service/openai_images.go:192:31` staticcheck (vxc-migrate only): "ST1016: methods on the same type should have the same receiver name (seen 1x \"re...

Configuration gaps reported by migrate:

- vxlint migrate: gofmt unsupported: formatter: vxc lint runs it natively through vxfmt; vxlint alone delegates it to golangci-lint

## juanfont/headscale, vxc-readthrough

Commit `00822e6361eb65d14ed0d24521693bb46dcfe985`, verdict **identical**, 0 findings matched exactly.

## juanfont/headscale, vxc-migrate

Commit `00822e6361eb65d14ed0d24521693bb46dcfe985`, verdict **identical**, 0 findings matched exactly.

Configuration gaps reported by migrate:

- vxlint migrate: gci unsupported: formatter: delegated to golangci-lint, which reports unformatted files; vxfmt formats with it
- vxlint migrate: gofmt unsupported: formatter: vxc lint runs it natively through vxfmt; vxlint alone delegates it to golangci-lint
- vxlint migrate: gofumpt unsupported: formatter: delegated to golangci-lint, which reports unformatted files; vxfmt formats with it
- vxlint migrate: goimports unsupported: formatter: vxc lint runs it natively through vxfmt; vxlint alone delegates it to golangci-lint
- vxlint migrate: (every other linter) unsupported: enable-all or default all turns on linters vxlint does not have
- vxlint migrate: formatters.exclusions.generated unsupported: golangci-lint run does not apply it; vxfmt reads it for formatting

## spf13/cobra, vxc-readthrough

Commit `adbc8813901bba65827259daa8e22ff94ec1f30e`, verdict **identical**, 0 findings matched exactly.

## spf13/cobra, vxc-migrate

Commit `adbc8813901bba65827259daa8e22ff94ec1f30e`, verdict **identical**, 0 findings matched exactly.

Configuration gaps reported by migrate:

- vxlint migrate: gofmt unsupported: formatter: vxc lint runs it natively through vxfmt; vxlint alone delegates it to golangci-lint
- vxlint migrate: goimports unsupported: formatter: vxc lint runs it natively through vxfmt; vxlint alone delegates it to golangci-lint

## danielmiessler/Fabric, vxc-readthrough

Commit `77d64dece8814f88d1371940a963d0e3b8d966bc`, verdict **identical**, 316 findings matched exactly.

## danielmiessler/Fabric, vxc-migrate

Commit `77d64dece8814f88d1371940a963d0e3b8d966bc`, verdict **identical**, 316 findings matched exactly.

## XTLS/Xray-core, vxc-readthrough

Commit `ded8443fee25bcaf5ae30f49d661199aef625cb8`, verdict **identical**, 1653 findings matched exactly.

## XTLS/Xray-core, vxc-migrate

Commit `ded8443fee25bcaf5ae30f49d661199aef625cb8`, verdict **identical**, 1653 findings matched exactly.

## schollz/croc, vxc-readthrough

Commit `be950002207550dcad237d0f45237ee8b90071be`, verdict **identical**, 607 findings matched exactly.

## schollz/croc, vxc-migrate

Commit `be950002207550dcad237d0f45237ee8b90071be`, verdict **identical**, 607 findings matched exactly.

## yetone/magpie, vxc-readthrough

Commit `0d310af00f2934b4331609251340e7336a1f9d0c`, verdict **different**, 0 findings matched exactly.

Largest differences (class/linter: count):

- extra-finding/typecheck: 2
- missing-finding/typecheck: 1

Samples:

- missing-finding: `main.go:8:2` typecheck (golangci only): "could not import github.com/yetone/magpie/internal/cli (internal/cli/artifacts_cli.go:16:2: could not import github...
- extra-finding: `internal/gui/app.go:20:2` typecheck (vxc-readthrough only): "could not import github.com/wailsapp/wails/v3/pkg/application (~/go/pkg/mod/gith...
- extra-finding: `internal/gui/quota_alert_notify.go:17:2` typecheck (vxc-readthrough only): "could not import github.com/wailsapp/wails/v3/pkg/services/notifications (/home/...

## yetone/magpie, vxc-migrate

Commit `0d310af00f2934b4331609251340e7336a1f9d0c`, verdict **different**, 0 findings matched exactly.

Largest differences (class/linter: count):

- extra-finding/typecheck: 2
- missing-finding/typecheck: 1

Samples:

- missing-finding: `main.go:8:2` typecheck (golangci only): "could not import github.com/yetone/magpie/internal/cli (internal/cli/artifacts_cli.go:16:2: could not import github...
- extra-finding: `internal/gui/app.go:20:2` typecheck (vxc-migrate only): "could not import github.com/wailsapp/wails/v3/pkg/application (~/go/pkg/mod/github.c...
- extra-finding: `internal/gui/quota_alert_notify.go:17:2` typecheck (vxc-migrate only): "could not import github.com/wailsapp/wails/v3/pkg/services/notifications (/home/...

## pingcap/tidb, vxc-readthrough

Commit `727915525b98b6fabf74f4455f451cee299f4a75`, verdict **identical**, 1 findings matched exactly.

## pingcap/tidb, vxc-migrate

Commit `727915525b98b6fabf74f4455f451cee299f4a75`, verdict **identical**, 1 findings matched exactly.

Configuration gaps reported by migrate:

- vxlint migrate: gofmt unsupported: formatter: vxc lint runs it natively through vxfmt; vxlint alone delegates it to golangci-lint
- vxlint migrate: goimports unsupported: formatter: vxc lint runs it natively through vxfmt; vxlint alone delegates it to golangci-lint
- vxlint migrate: formatters.exclusions.generated unsupported: golangci-lint run does not apply it; vxfmt reads it for formatting

## photoprism/photoprism, vxc-readthrough

Commit `024443c4c8722459d9df484d8cfb40386ecc063a`, verdict **different**, 0 findings matched exactly.

Largest differences (class/linter: count):

- message/typecheck: 2
- extra-finding/typecheck: 1
- missing-finding/typecheck: 1

Samples:

- message: `internal/ai/tensorflow/image.go:9:5` typecheck: golangci-lint "could not import github.com/wamuir/graft/tensorflow (-: # github.com/wamuir/graft/tensorflow\...
- message: `internal/ai/tensorflow/image.go:10:2` typecheck: golangci-lint "could not import github.com/wamuir/graft/tensorflow/op (~/go/pkg/mod/github.c...
- missing-finding: `internal/ai/tensorflow/image.go:84:2` typecheck (golangci only): "declared and not used: tensor"
- extra-finding: `internal/ai/tensorflow/image_test.go:50:39` typecheck (vxc-readthrough only): "cannot convert 0x1 (untyped int constant 1) to type \"github.com/wamuir/graft...

## photoprism/photoprism, vxc-migrate

Commit `024443c4c8722459d9df484d8cfb40386ecc063a`, verdict **different**, 0 findings matched exactly.

Largest differences (class/linter: count):

- message/typecheck: 2
- extra-finding/typecheck: 1
- missing-linter/typecheck: 1

Samples:

- message: `internal/ai/tensorflow/image.go:9:5` typecheck: golangci-lint "could not import github.com/wamuir/graft/tensorflow (-: # github.com/wamuir/graft/tensorflow\...
- message: `internal/ai/tensorflow/image.go:10:2` typecheck: golangci-lint "could not import github.com/wamuir/graft/tensorflow/op (~/go/pkg/mod/github.c...
- missing-linter: `internal/ai/tensorflow/image.go:84:2` typecheck (golangci only): "declared and not used: tensor"
- extra-finding: `internal/ai/tensorflow/image_test.go:50:39` typecheck (vxc-migrate only): "cannot convert 0x1 (untyped int constant 1) to type \"github.com/wamuir/graft/ten...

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
- vxlint migrate: run.modules-download-mode unsupported: vxlint does not set -mod; export GOFLAGS=-mod=<mode> for the packages it loads

## SagerNet/sing-box, vxc-readthrough

Commit `64417bc8e802367a2fb25edaddf6dee06bbed29c`, verdict **identical**, 0 findings matched exactly.

Largest differences (class/linter: count):

- known/modernize: 2
- known/fmt: 1

Samples:

- known: `cmd/internal/app_store_connect/main.go:652:58` modernize (vxc-readthrough only): "newexpr: call of Ptr(x) can be simplified to new(x)"
- known: `common/dialer/default.go:136:24` modernize (vxc-readthrough only): "newexpr: call of Ptr(x) can be simplified to new(x)"
- known: would be exit-code: open single-repository cause tracked in #1155: the lint exit follows from the finding it tracks

## SagerNet/sing-box, vxc-migrate

Commit `64417bc8e802367a2fb25edaddf6dee06bbed29c`, verdict **identical**, 0 findings matched exactly.

Largest differences (class/linter: count):

- known/modernize: 2
- known/fmt: 1

Samples:

- known: `cmd/internal/app_store_connect/main.go:652:58` modernize (vxc-migrate only): "newexpr: call of Ptr(x) can be simplified to new(x)"
- known: `common/dialer/default.go:136:24` modernize (vxc-migrate only): "newexpr: call of Ptr(x) can be simplified to new(x)"
- known: would be exit-code: open single-repository cause tracked in #1155: the lint exit follows from the finding it tracks

Configuration gaps reported by migrate:

- vxlint migrate: gci unsupported: formatter: delegated to golangci-lint, which reports unformatted files; vxfmt formats with it
- vxlint migrate: gofumpt unsupported: formatter: delegated to golangci-lint, which reports unformatted files; vxfmt formats with it

## evanw/esbuild, vxc-readthrough

Commit `f6058f8364fe7ab91ca57a83e02577ed74c9cae4`, verdict **identical**, 151 findings matched exactly.

## evanw/esbuild, vxc-migrate

Commit `f6058f8364fe7ab91ca57a83e02577ed74c9cae4`, verdict **identical**, 151 findings matched exactly.

## go-gorm/gorm, vxc-readthrough

Commit `ead4e04ba7c6a49654649131e587133b1d9f3eca`, verdict **identical**, 510 findings matched exactly.

## go-gorm/gorm, vxc-migrate

Commit `ead4e04ba7c6a49654649131e587133b1d9f3eca`, verdict **identical**, 510 findings matched exactly.

Configuration gaps reported by migrate:

- vxlint migrate: gofumpt unsupported: formatter: delegated to golangci-lint, which reports unformatted files; vxfmt formats with it
- vxlint migrate: goimports unsupported: formatter: vxc lint runs it natively through vxfmt; vxlint alone delegates it to golangci-lint
- golangci-lint run reports 5 unformatted files as findings; with vxc.yml the formatters move to fmt: and vxlint reports none (the fmt comparison covers them)

## aquasecurity/trivy, vxc-readthrough

Commit `e7c7720564f96b2c53b9837c95f6431f3a5690a1`, verdict **identical**, 0 findings matched exactly.

## aquasecurity/trivy, vxc-migrate

Commit `e7c7720564f96b2c53b9837c95f6431f3a5690a1`, verdict **identical**, 0 findings matched exactly.

Configuration gaps reported by migrate:

- vxlint migrate: gci unsupported: formatter: delegated to golangci-lint, which reports unformatted files; vxfmt formats with it
- vxlint migrate: gofmt unsupported: formatter: vxc lint runs it natively through vxfmt; vxlint alone delegates it to golangci-lint
- vxlint migrate: formatters.exclusions.generated unsupported: golangci-lint run does not apply it; vxfmt reads it for formatting

## The-Vibe-Company/quivr, vxc-readthrough

Commit `40794762ba9acbf9d460d6325f29c6bc5ac33211`, verdict **identical**, 536 findings matched exactly.

## The-Vibe-Company/quivr, vxc-migrate

Commit `40794762ba9acbf9d460d6325f29c6bc5ac33211`, verdict **identical**, 536 findings matched exactly.

## tailscale/tailscale, vxc-readthrough

Commit `091ebe8543c48a8e6cca3cd2766be4e390ce991a`, verdict **identical**, 44 findings matched exactly.

Largest differences (class/linter: count):

- known/revive: 12

Samples:

- known: `cmd/derper/saved_syn_linux_test.go:195:25` revive (vxc-readthrough only): "time-equal: use !monitor.lastErrorLog.Equal(now) instead of \"!=\" operator"
- known: `cmd/natc/ippool/consensusippool_test.go:184:5` revive (vxc-readthrough only): "time-equal: use !ww.LastUsed.Equal(time1) instead of \"!=\" operator"
- known: `cmd/natc/ippool/consensusippool_test.go:201:5` revive (vxc-readthrough only): "time-equal: use !ww.LastUsed.Equal(time2) instead of \"!=\" operator"

## tailscale/tailscale, vxc-migrate

Commit `091ebe8543c48a8e6cca3cd2766be4e390ce991a`, verdict **different**, 41 findings matched exactly.

Largest differences (class/linter: count):

- extra-finding/doc-comment: 31645
- known/revive: 12
- known/misspell: 2
- missing-finding/govet: 1

Samples:

- known: `cmd/tailscaled/tailscaled.go:173:31` misspell (golangci only): "`hardlinked` is a misspelling of `hardline`"
- missing-finding: `util/syspolicy/setting/snapshot.go:238:12` govet (golangci only): "inline: cannot inline: type parameter inference is not yet supported"
- known: `wgengine/netstack/netstack.go:928:10` misspell (golangci only): "`currenly` is a misspelling of `currently`"
- extra-finding: `appc/appconnector.go:4:1` doc-comment (vxc-migrate only): "doc comment has 6 lines, the limit is 2"
- extra-finding: `appc/appconnector.go:33:1` doc-comment (vxc-migrate only): "doc comment on unexported rateLogger: delete it, the name and the test carry the intent"
- extra-finding: `appc/appconnector.go:106:2` doc-comment (vxc-migrate only): "inline comment: delete it, or fold real knowledge into the doc comment of an exported symbol"
- known: `cmd/derper/saved_syn_linux_test.go:195:25` revive (vxc-migrate only): "time-equal: use !monitor.lastErrorLog.Equal(now) instead of \"!=\" operator"

Configuration gaps reported by migrate:

- vxlint migrate: gofmt unsupported: formatter: vxc lint runs it natively through vxfmt; vxlint alone delegates it to golangci-lint
- vxlint migrate: goimports unsupported: formatter: vxc lint runs it natively through vxfmt; vxlint alone delegates it to golangci-lint
- vxlint migrate: formatters.exclusions.generated unsupported: golangci-lint run does not apply it; vxfmt reads it for formatting
- vxlint migrate: staticcheck partial: the enabled ST1000, ST1020, ST1021 or ST1022 map to doc-comment
- vxlint migrate: staticcheck unsupported: no SA, S1, QF or other ST check is migrated; keep running staticcheck
- golangci-lint run reports 10 unformatted files as findings; with vxc.yml the formatters move to fmt: and vxlint reports none (the fmt comparison covers them)

## docker/compose, vxc-readthrough

Commit `60046ef6022f64924562cb01806aaee0353ea5a1`, verdict **identical**, 0 findings matched exactly.

## docker/compose, vxc-migrate

Commit `60046ef6022f64924562cb01806aaee0353ea5a1`, verdict **identical**, 0 findings matched exactly.

Configuration gaps reported by migrate:

- vxlint migrate: gci unsupported: formatter: delegated to golangci-lint, which reports unformatted files; vxfmt formats with it
- vxlint migrate: gofumpt unsupported: formatter: delegated to golangci-lint, which reports unformatted files; vxfmt formats with it
- vxlint migrate: formatters.exclusions.generated unsupported: golangci-lint run does not apply it; vxfmt reads it for formatting

## harness/harness, vxc-readthrough

Commit `494686becbacbe1d78dd5e45d03d8639cd8dc0be`, verdict **identical**, 1 findings matched exactly.

## harness/harness, vxc-migrate

Commit `494686becbacbe1d78dd5e45d03d8639cd8dc0be`, verdict **identical**, 1 findings matched exactly.

Configuration gaps reported by migrate:

- vxlint migrate: gci unsupported: formatter: delegated to golangci-lint, which reports unformatted files; vxfmt formats with it
- vxlint migrate: goimports unsupported: formatter: vxc lint runs it natively through vxfmt; vxlint alone delegates it to golangci-lint
- vxlint migrate: tagliatelle unsupported: keep running golangci-lint for it
- vxlint migrate: formatters.exclusions.generated unsupported: golangci-lint run does not apply it; vxfmt reads it for formatting

## istio/istio, vxc-readthrough

Commit `2692ea6e9eab87c513f5a105f106f9a18575d433`, verdict **identical**, 1254 findings matched exactly.

## istio/istio, vxc-migrate

Commit `2692ea6e9eab87c513f5a105f106f9a18575d433`, verdict **identical**, 1254 findings matched exactly.

## glanceapp/glance, vxc-readthrough

Commit `53aec7f392ca72143870dcb45526ec7c80a68f32`, verdict **identical**, 44 findings matched exactly.

## glanceapp/glance, vxc-migrate

Commit `53aec7f392ca72143870dcb45526ec7c80a68f32`, verdict **identical**, 44 findings matched exactly.

## Tencent/WeKnora, vxc-readthrough

Commit `c3786353b79b0541ebd5c37b40b6fbd905053ef6`, verdict **identical**, 5176 findings matched exactly.

Largest differences (class/linter: count):

- known/revive: 9
- known/staticcheck: 1

Samples:

- known: `internal/application/service/knowledge_process.go:2130:19` staticcheck (golangci only): "ST1023: should omit type error from declaration; it will be inferre...
- known: `internal/agent/tools/wiki_flag_issue.go:27:3` revive (vxc-readthrough only): "unexported-return: exported func NewWikiFlagIssueTool returns unexported type ...
- known: `internal/agent/tools/wiki_replace_text.go:29:3` revive (vxc-readthrough only): "unexported-return: exported func NewWikiReplaceTextTool returns unexported t...

## Tencent/WeKnora, vxc-migrate

Commit `c3786353b79b0541ebd5c37b40b6fbd905053ef6`, verdict **identical**, 5176 findings matched exactly.

Largest differences (class/linter: count):

- known/revive: 9
- known/staticcheck: 1

Samples:

- known: `internal/application/service/knowledge_process.go:2130:19` staticcheck (golangci only): "ST1023: should omit type error from declaration; it will be inferre...
- known: `internal/agent/tools/wiki_flag_issue.go:27:3` revive (vxc-migrate only): "unexported-return: exported func NewWikiFlagIssueTool returns unexported type *too...
- known: `internal/agent/tools/wiki_replace_text.go:29:3` revive (vxc-migrate only): "unexported-return: exported func NewWikiReplaceTextTool returns unexported type ...

Configuration gaps reported by migrate:

- vxlint migrate: gofmt unsupported: formatter: vxc lint runs it natively through vxfmt; vxlint alone delegates it to golangci-lint
- vxlint migrate: gofumpt unsupported: formatter: delegated to golangci-lint, which reports unformatted files; vxfmt formats with it
- golangci-lint run reports 68 unformatted files as findings; with vxc.yml the formatters move to fmt: and vxlint reports none (the fmt comparison covers them)

## IceWhaleTech/CasaOS, vxc-readthrough

Commit `e099dd6b4982a264663df2536a55bfea2ae5448a`, verdict **identical**, 1 findings matched exactly.

## IceWhaleTech/CasaOS, vxc-migrate

Commit `e099dd6b4982a264663df2536a55bfea2ae5448a`, verdict **identical**, 1 findings matched exactly.

## 1Panel-dev/1Panel, vxc-readthrough

Commit `f179365b812f7c9de96bbf4c3ee5a1cffdf5afea`, verdict **identical**, 1 findings matched exactly.

## 1Panel-dev/1Panel, vxc-migrate

Commit `f179365b812f7c9de96bbf4c3ee5a1cffdf5afea`, verdict **identical**, 1 findings matched exactly.

## restic/restic, vxc-readthrough

Commit `e63cb63ba646722feda730d44210b3361e6f9dcc`, verdict **identical**, 0 findings matched exactly.

## restic/restic, vxc-migrate

Commit `e63cb63ba646722feda730d44210b3361e6f9dcc`, verdict **identical**, 0 findings matched exactly.

Configuration gaps reported by migrate:

- vxlint migrate: gofmt unsupported: formatter: vxc lint runs it natively through vxfmt; vxlint alone delegates it to golangci-lint

## wailsapp/wails, vxc-readthrough

Commit `bb5f5a6f603f846719079d4d2ab71b8c6cb25632`, verdict **identical**, 1 findings matched exactly.

## wailsapp/wails, vxc-migrate

Commit `bb5f5a6f603f846719079d4d2ab71b8c6cb25632`, verdict **different**, 1 findings matched exactly.

Largest differences (class/linter: count):

- formatter/fmt: 109

Samples:

- formatter: `cmd/wails/internal/dev/watcher_test.go`: golangci-lint fmt changes it, vxfmt does not
- formatter: `examples/customlayout/cmd/customlayout/main.go`: golangci-lint fmt changes it, vxfmt does not
- formatter: `examples/dragdrop-test/main.go`: golangci-lint fmt changes it, vxfmt does not

Configuration gaps reported by migrate:

- vxlint migrate: (every other linter) unsupported: enable-all or default all turns on linters vxlint does not have
- vxlint migrate: run.modules-download-mode unsupported: vxlint does not set -mod; export GOFLAGS=-mod=<mode> for the packages it loads

## hashicorp/vault, vxc-readthrough

Commit `b996f58fa69463d5582d6924b4c68cb7c88c78d5`, verdict **identical**, 4050 findings matched exactly.

## hashicorp/vault, vxc-migrate

Commit `b996f58fa69463d5582d6924b4c68cb7c88c78d5`, verdict **identical**, 4050 findings matched exactly.

Configuration gaps reported by migrate:

- vxlint migrate: formatters.exclusions.generated unsupported: golangci-lint run does not apply it; vxfmt reads it for formatting

## seaweedfs/seaweedfs, vxc-readthrough

Commit `4cf028f6833763d56e25aa0c41daf60793c376f7`, verdict **identical**, 1 findings matched exactly.

## seaweedfs/seaweedfs, vxc-migrate

Commit `4cf028f6833763d56e25aa0c41daf60793c376f7`, verdict **identical**, 1 findings matched exactly.

## binwiederhier/ntfy, vxc-readthrough

Commit `f2a23b1d3838372b70a6cadb0f0c236775d11269`, verdict **different**, 0 findings matched exactly.

Largest differences (class/linter: count):

- extra-finding/typecheck: 1
- missing-finding/typecheck: 1

Samples:

- missing-finding: `test/server.go:5:2` typecheck (golangci only): "could not import heckel.io/ntfy/v2/server (server/server.go:169:13: pattern docs: no matching files found)"
- extra-finding: `server/server.go:169:13` typecheck (vxc-readthrough only): "pattern docs: no matching files found"

## binwiederhier/ntfy, vxc-migrate

Commit `f2a23b1d3838372b70a6cadb0f0c236775d11269`, verdict **different**, 0 findings matched exactly.

Largest differences (class/linter: count):

- extra-finding/typecheck: 1
- missing-finding/typecheck: 1

Samples:

- missing-finding: `test/server.go:5:2` typecheck (golangci only): "could not import heckel.io/ntfy/v2/server (server/server.go:169:13: pattern docs: no matching files found)"
- extra-finding: `server/server.go:169:13` typecheck (vxc-migrate only): "pattern docs: no matching files found"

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

Commit `cffed9485aa1cca70762cd08a57ac62a80406258`, verdict **identical**, 4 findings matched exactly.

## v2fly/v2ray-core, vxc-readthrough

Commit `1a3ef0d307ce17fddafda88be5f24cc8c4d1c009`, verdict **identical**, 1098 findings matched exactly.

## v2fly/v2ray-core, vxc-migrate

Commit `1a3ef0d307ce17fddafda88be5f24cc8c4d1c009`, verdict **identical**, 1098 findings matched exactly.

## github/github-mcp-server, vxc-readthrough

Commit `1a3b6a7a9151343200f3566ac24ea5db29f7319e`, verdict **identical**, 0 findings matched exactly.

## github/github-mcp-server, vxc-migrate

Commit `1a3b6a7a9151343200f3566ac24ea5db29f7319e`, verdict **identical**, 0 findings matched exactly.

Configuration gaps reported by migrate:

- vxlint migrate: formatters.exclusions.generated unsupported: golangci-lint run does not apply it; vxfmt reads it for formatting

## k3s-io/k3s, vxc-readthrough

Commit `9b575d910f0ac0052a199f8b86e0c6ccc7c22e47`, verdict **different**, 28 findings matched exactly.

Largest differences (class/linter: count):

- extra-finding/revive: 148
- known/revive: 2

Samples:

- extra-finding: `cmd/k3s/main.go:188:4` revive (vxc-readthrough only): "unhandled-error: Unhandled error in call to function os.Setenv"
- extra-finding: `cmd/k3s/main.go:277:2` revive (vxc-readthrough only): "unhandled-error: Unhandled error in call to function os.MkdirAll"
- extra-finding: `cmd/k3s/main.go:301:2` revive (vxc-readthrough only): "unhandled-error: Unhandled error in call to function os.RemoveAll"
- known: `pkg/etcd/snapshot.go:433:4` revive (vxc-readthrough only): "epoch-naming: var ts should have one of these suffixes: Sec, Second, Seconds"
- known: `pkg/etcd/snapshot.go:953:5` revive (vxc-readthrough only): "epoch-naming: var ts should have one of these suffixes: Sec, Second, Seconds"

## k3s-io/k3s, vxc-migrate

Commit `9b575d910f0ac0052a199f8b86e0c6ccc7c22e47`, verdict **different**, 28 findings matched exactly.

Largest differences (class/linter: count):

- extra-finding/revive: 148
- known/revive: 2

Samples:

- extra-finding: `cmd/k3s/main.go:188:4` revive (vxc-migrate only): "unhandled-error: Unhandled error in call to function os.Setenv"
- extra-finding: `cmd/k3s/main.go:277:2` revive (vxc-migrate only): "unhandled-error: Unhandled error in call to function os.MkdirAll"
- extra-finding: `cmd/k3s/main.go:301:2` revive (vxc-migrate only): "unhandled-error: Unhandled error in call to function os.RemoveAll"
- known: `pkg/etcd/snapshot.go:433:4` revive (vxc-migrate only): "epoch-naming: var ts should have one of these suffixes: Sec, Second, Seconds"
- known: `pkg/etcd/snapshot.go:953:5` revive (vxc-migrate only): "epoch-naming: var ts should have one of these suffixes: Sec, Second, Seconds"

Configuration gaps reported by migrate:

- vxlint migrate: gofmt unsupported: formatter: vxc lint runs it natively through vxfmt; vxlint alone delegates it to golangci-lint
- vxlint migrate: goimports unsupported: formatter: vxc lint runs it natively through vxfmt; vxlint alone delegates it to golangci-lint
- vxlint migrate: formatters.exclusions.generated unsupported: golangci-lint run does not apply it; vxfmt reads it for formatting

## ehang-io/nps, vxc-readthrough

Commit `ab648d6f0c618c690a7a79948a7ebd686e1cdafc`, verdict **identical**, 1 findings matched exactly.

## ehang-io/nps, vxc-migrate

Commit `ab648d6f0c618c690a7a79948a7ebd686e1cdafc`, verdict **identical**, 1 findings matched exactly.

## halfrost/LeetCode-Go, vxc-readthrough

Commit `1dde49c8ab37a08f21a4fb249d7bd90af4a9c58e`, verdict **identical**, 274 findings matched exactly.

## halfrost/LeetCode-Go, vxc-migrate

Commit `1dde49c8ab37a08f21a4fb249d7bd90af4a9c58e`, verdict **identical**, 274 findings matched exactly.

## zeromicro/go-zero, vxc-readthrough

Commit `c669688265c5d714e8f5a68e4ea5e3b45316a4a3`, verdict **identical**, 808 findings matched exactly.

## zeromicro/go-zero, vxc-migrate

Commit `c669688265c5d714e8f5a68e4ea5e3b45316a4a3`, verdict **identical**, 808 findings matched exactly.

## podman-container-tools/podman, vxc-readthrough

Commit `fb80e70998d721ce6f52ed150e0afc2b3d042776`, verdict **identical**, 0 findings matched exactly.

## podman-container-tools/podman, vxc-migrate

Commit `fb80e70998d721ce6f52ed150e0afc2b3d042776`, verdict **identical**, 0 findings matched exactly.

Configuration gaps reported by migrate:

- vxlint migrate: gofumpt unsupported: formatter: delegated to golangci-lint, which reports unformatted files; vxfmt formats with it
- vxlint migrate: goimports unsupported: formatter: vxc lint runs it natively through vxfmt; vxlint alone delegates it to golangci-lint
- vxlint migrate: formatters.exclusions.generated unsupported: golangci-lint run does not apply it; vxfmt reads it for formatting
- vxlint migrate: run.modules-download-mode unsupported: vxlint does not set -mod; export GOFLAGS=-mod=<mode> for the packages it loads

## projectdiscovery/nuclei, vxc-readthrough

Commit `f710b6d892235553e66395d6664ade6e743c20f2`, verdict **identical**, 0 findings matched exactly.

## projectdiscovery/nuclei, vxc-migrate

Commit `f710b6d892235553e66395d6664ade6e743c20f2`, verdict **identical**, 0 findings matched exactly.

## labstack/echo, vxc-readthrough

Commit `59aacddc4a13904b8a80a76f1ec838c495b5feca`, verdict **identical**, 1 findings matched exactly.

## labstack/echo, vxc-migrate

Commit `59aacddc4a13904b8a80a76f1ec838c495b5feca`, verdict **identical**, 1 findings matched exactly.

Configuration gaps reported by migrate:

- vxlint migrate: formatters.exclusions.generated unsupported: golangci-lint run does not apply it; vxfmt reads it for formatting

## cockroachdb/cockroach, vxc-readthrough

Commit `d30c905fff79ef825adc96bcc647f1872a90f2ff`, verdict **different**, 1 findings matched exactly.

Largest differences (class/linter: count):

- extra-finding/typecheck: 2

Samples:

- extra-finding: `pkg/crosscluster/logical/txnpb/ldr_txn_id.go:1:0` typecheck (vxc-readthrough only): ": # github.com/cockroachdb/cockroach/pkg/crosscluster/logical/txnpb\npk...
- extra-finding: `pkg/util/optional/duration.go:1:0` typecheck (vxc-readthrough only): ": # github.com/cockroachdb/cockroach/pkg/util/optional\npkg/util/optional/duration.go:...

## cockroachdb/cockroach, vxc-migrate

Commit `d30c905fff79ef825adc96bcc647f1872a90f2ff`, verdict **different**, 1 findings matched exactly.

Largest differences (class/linter: count):

- extra-finding/typecheck: 2

Samples:

- extra-finding: `pkg/crosscluster/logical/txnpb/ldr_txn_id.go:1:0` typecheck (vxc-migrate only): ": # github.com/cockroachdb/cockroach/pkg/crosscluster/logical/txnpb\npkg/cr...
- extra-finding: `pkg/util/optional/duration.go:1:0` typecheck (vxc-migrate only): ": # github.com/cockroachdb/cockroach/pkg/util/optional\npkg/util/optional/duration.go:11:4...

## beego/beego, vxc-readthrough

Commit `939cfde380bb9f15844ad633b84f037f7da21584`, verdict **identical**, 710 findings matched exactly.

## beego/beego, vxc-migrate

Commit `939cfde380bb9f15844ad633b84f037f7da21584`, verdict **identical**, 710 findings matched exactly.

## grafana/k6, vxc-readthrough

Commit `14c4018eb64d3f9f3a3d1bf16471ea40cb0f5027`, verdict **identical**, 1 findings matched exactly.

## grafana/k6, vxc-migrate

Commit `14c4018eb64d3f9f3a3d1bf16471ea40cb0f5027`, verdict **identical**, 1 findings matched exactly.

## kubernetes/minikube, vxc-readthrough

Commit `61e410233d20e551ff1ec58895ef3d09051300ad`, verdict **identical**, 0 findings matched exactly.

## kubernetes/minikube, vxc-migrate

Commit `61e410233d20e551ff1ec58895ef3d09051300ad`, verdict **identical**, 0 findings matched exactly.

Configuration gaps reported by migrate:

- vxlint migrate: gofmt unsupported: formatter: vxc lint runs it natively through vxfmt; vxlint alone delegates it to golangci-lint
- vxlint migrate: goimports unsupported: formatter: vxc lint runs it natively through vxfmt; vxlint alone delegates it to golangci-lint

## iawia002/lux, vxc-readthrough

Commit `dd00f6d258d80b6684a0b9402d7124e5c18ef42f`, verdict **identical**, 58 findings matched exactly.

Largest differences (class/linter: count):

- known/staticcheck: 12

Samples:

- known: `extractors/bcy/bcy.go:60:11` staticcheck (golangci only): "QF1004: could use strings.ReplaceAll instead"
- known: `extractors/extractors.go:42:3` staticcheck (golangci only): "QF1003: could use tagged switch on u.Host"
- known: `extractors/haokan/haokan.go:49:13` staticcheck (golangci only): "QF1004: could use strings.ReplaceAll instead"

## iawia002/lux, vxc-migrate

Commit `dd00f6d258d80b6684a0b9402d7124e5c18ef42f`, verdict **identical**, 58 findings matched exactly.

Largest differences (class/linter: count):

- known/staticcheck: 12

Samples:

- known: `extractors/bcy/bcy.go:60:11` staticcheck (golangci only): "QF1004: could use strings.ReplaceAll instead"
- known: `extractors/extractors.go:42:3` staticcheck (golangci only): "QF1003: could use tagged switch on u.Host"
- known: `extractors/haokan/haokan.go:49:13` staticcheck (golangci only): "QF1004: could use strings.ReplaceAll instead"

Configuration gaps reported by migrate:

- vxlint migrate: gofmt unsupported: keep running golangci-lint for it
- vxlint migrate: goimports unsupported: keep running golangci-lint for it

## abiosoft/colima, vxc-readthrough

Commit `49dfe87aecc1645905d0fb8a0e43ce29e12138f6`, verdict **identical**, 0 findings matched exactly.

## abiosoft/colima, vxc-migrate

Commit `49dfe87aecc1645905d0fb8a0e43ce29e12138f6`, verdict **identical**, 0 findings matched exactly.

## gitleaks/gitleaks, vxc-readthrough

Commit `5f6ec56cfa6f8c67648d863582c7ae2f206d5c1c`, verdict **identical**, 2 findings matched exactly.

## gitleaks/gitleaks, vxc-migrate

Commit `5f6ec56cfa6f8c67648d863582c7ae2f206d5c1c`, verdict **identical**, 2 findings matched exactly.

## netbirdio/netbird, vxc-readthrough

Commit `f9f6bc56ba6e174a2d8e0d0afed23870205ae753`, verdict **different**, 1 findings matched exactly.

Largest differences (class/linter: count):

- missing-finding/typecheck: 1

Samples:

- missing-finding: `client/ui/services/appappearance_linux_gtk.go:39:8` typecheck (golangci only): "could not import C (cgo preprocessing failed)"

## netbirdio/netbird, vxc-migrate

Commit `f9f6bc56ba6e174a2d8e0d0afed23870205ae753`, verdict **different**, 1 findings matched exactly.

Largest differences (class/linter: count):

- missing-linter/typecheck: 1

Samples:

- missing-linter: `client/ui/services/appappearance_linux_gtk.go:39:8` typecheck (golangci only): "could not import C (cgo preprocessing failed)"

Configuration gaps reported by migrate:

- vxlint migrate: formatters.exclusions.generated unsupported: golangci-lint run does not apply it; vxfmt reads it for formatting

## opentofu/opentofu, vxc-readthrough

Commit `b71d43c2b4cbb781189feb3bd8d4df5aece1924d`, verdict **identical**, 0 findings matched exactly.

## opentofu/opentofu, vxc-migrate

Commit `b71d43c2b4cbb781189feb3bd8d4df5aece1924d`, verdict **identical**, 0 findings matched exactly.

Configuration gaps reported by migrate:

- vxlint migrate: formatters.exclusions.generated unsupported: golangci-lint run does not apply it; vxfmt reads it for formatting

## chubin/wttr.in, vxc-readthrough

Commit `8ff2ef6053ef3778acc88ae77a8d94eca17ec5bc`, verdict **identical**, 1 findings matched exactly.

## chubin/wttr.in, vxc-migrate

Commit `8ff2ef6053ef3778acc88ae77a8d94eca17ec5bc`, verdict **different**, 1 findings matched exactly.

Largest differences (class/linter: count):

- formatter/fmt: 4

Samples:

- formatter: `internal/cache/disk.go`: golangci-lint fmt changes it, vxfmt does not
- formatter: `internal/logging/suppress.go`: golangci-lint fmt changes it, vxfmt does not
- formatter: `internal/weather/locator_adapter.go`: golangci-lint fmt changes it, vxfmt does not

Configuration gaps reported by migrate:

- vxlint migrate: (every other linter) unsupported: enable-all or default all turns on linters vxlint does not have

## spf13/viper, vxc-readthrough

Commit `528f7416c4b56a4948673984b190bf8713f0c3c4`, verdict **identical**, 1 findings matched exactly.

## spf13/viper, vxc-migrate

Commit `528f7416c4b56a4948673984b190bf8713f0c3c4`, verdict **identical**, 1 findings matched exactly.

Configuration gaps reported by migrate:

- vxlint migrate: gci unsupported: formatter: delegated to golangci-lint, which reports unformatted files; vxfmt formats with it
- vxlint migrate: gofmt unsupported: formatter: vxc lint runs it natively through vxfmt; vxlint alone delegates it to golangci-lint
- vxlint migrate: gofumpt unsupported: formatter: delegated to golangci-lint, which reports unformatted files; vxfmt formats with it
- vxlint migrate: goimports unsupported: formatter: vxc lint runs it natively through vxfmt; vxlint alone delegates it to golangci-lint

## helm/helm, vxc-readthrough

Commit `2952f151ad7d0948282367907ddcec375cec1f32`, verdict **identical**, 0 findings matched exactly.

Largest differences (class/linter: count):

- known/nolintlint: 5
- known/fmt: 1

Samples:

- known: `pkg/chart/common.go:29:75` nolintlint (golangci only): "directive `//nolint:revive` is unused for linter \"revive\""
- known: `pkg/chart/dependency.go:25:107` nolintlint (golangci only): "directive `//nolint:revive` is unused for linter \"revive\""
- known: `pkg/engine/lookup_func.go:38:58` nolintlint (golangci only): "directive `//nolint:revive` is unused for linter \"revive\""

## helm/helm, vxc-migrate

Commit `2952f151ad7d0948282367907ddcec375cec1f32`, verdict **identical**, 0 findings matched exactly.

Largest differences (class/linter: count):

- known/nolintlint: 5
- known/fmt: 1

Samples:

- known: `pkg/chart/common.go:29:75` nolintlint (golangci only): "directive `//nolint:revive` is unused for linter \"revive\""
- known: `pkg/chart/dependency.go:25:107` nolintlint (golangci only): "directive `//nolint:revive` is unused for linter \"revive\""
- known: `pkg/engine/lookup_func.go:38:58` nolintlint (golangci only): "directive `//nolint:revive` is unused for linter \"revive\""

Configuration gaps reported by migrate:

- vxlint migrate: gofmt unsupported: formatter: vxc lint runs it natively through vxfmt; vxlint alone delegates it to golangci-lint
- vxlint migrate: gofumpt unsupported: formatter: delegated to golangci-lint, which reports unformatted files; vxfmt formats with it
- vxlint migrate: goimports unsupported: formatter: vxc lint runs it natively through vxfmt; vxlint alone delegates it to golangci-lint
- vxlint migrate: formatters.exclusions.generated unsupported: golangci-lint run does not apply it; vxfmt reads it for formatting

## XIU2/CloudflareSpeedTest, vxc-readthrough

Commit `50b42c7f95cfb06413740ce6e1967578ebe63380`, verdict **identical**, 29 findings matched exactly.

## XIU2/CloudflareSpeedTest, vxc-migrate

Commit `50b42c7f95cfb06413740ce6e1967578ebe63380`, verdict **identical**, 29 findings matched exactly.

## sipeed/picoclaw, vxc-readthrough

Commit `bbf6893ca7afad27f1d00a0f5a45982a549c6ed6`, verdict **different**, 0 findings matched exactly.

Largest differences (class/linter: count):

- message/typecheck: 1

Samples:

- message: `pkg/channels/matrix/matrix.go:23:2` typecheck: golangci-lint "could not import maunium.net/go/mautrix/crypto/cryptohelper (~/go/pkg/mod/mauni...

## sipeed/picoclaw, vxc-migrate

Commit `bbf6893ca7afad27f1d00a0f5a45982a549c6ed6`, verdict **different**, 0 findings matched exactly.

Largest differences (class/linter: count):

- message/typecheck: 1

Samples:

- message: `pkg/channels/matrix/matrix.go:23:2` typecheck: golangci-lint "could not import maunium.net/go/mautrix/crypto/cryptohelper (~/go/pkg/mod/mauni...

Configuration gaps reported by migrate:

- vxlint migrate: gci unsupported: formatter: delegated to golangci-lint, which reports unformatted files; vxfmt formats with it
- vxlint migrate: gofmt unsupported: formatter: vxc lint runs it natively through vxfmt; vxlint alone delegates it to golangci-lint
- vxlint migrate: gofumpt unsupported: formatter: delegated to golangci-lint, which reports unformatted files; vxfmt formats with it
- vxlint migrate: goimports unsupported: formatter: vxc lint runs it natively through vxfmt; vxlint alone delegates it to golangci-lint
- vxlint migrate: golines unsupported: formatter: delegated to golangci-lint, which reports unformatted files; vxfmt formats with it
- vxlint migrate: (every other linter) unsupported: enable-all or default all turns on linters vxlint does not have

## hashicorp/consul, vxc-readthrough

Commit `98fd79d3186d9f524bf5a413cab8703ba96cb8ba`, verdict **identical**, 33 findings matched exactly.

## hashicorp/consul, vxc-migrate

Commit `98fd79d3186d9f524bf5a413cab8703ba96cb8ba`, verdict **identical**, 33 findings matched exactly.

Configuration gaps reported by migrate:

- vxlint migrate: gofmt unsupported: formatter: vxc lint runs it natively through vxfmt; vxlint alone delegates it to golangci-lint
- vxlint migrate: formatters.exclusions.generated unsupported: golangci-lint run does not apply it; vxfmt reads it for formatting
- golangci-lint run reports 1 unformatted files as findings; with vxc.yml the formatters move to fmt: and vxlint reports none (the fmt comparison covers them)

## micro-editor/micro, vxc-readthrough

Commit `fbbc7cc94e3ccea3b81035a89e5faf05ca6b129f`, verdict **identical**, 254 findings matched exactly.

## micro-editor/micro, vxc-migrate

Commit `fbbc7cc94e3ccea3b81035a89e5faf05ca6b129f`, verdict **identical**, 254 findings matched exactly.

## goharbor/harbor, vxc-readthrough

Commit `3cc8b5c161d34de16b27c17d1b2fc4bc5a7a046f`, verdict **different**, 1 findings matched exactly.

Largest differences (class/linter: count):

- extra-finding/typecheck: 1

Samples:

- extra-finding: `server/v2.0/handler/handler.go:29:2` typecheck (vxc-readthrough only): "could not import github.com/goharbor/harbor/src/server/v2.0/restapi (server/v2.0/han...

## goharbor/harbor, vxc-migrate

Commit `3cc8b5c161d34de16b27c17d1b2fc4bc5a7a046f`, verdict **different**, 1 findings matched exactly.

Largest differences (class/linter: count):

- extra-finding/typecheck: 1

Samples:

- extra-finding: `server/v2.0/handler/handler.go:29:2` typecheck (vxc-migrate only): "could not import github.com/goharbor/harbor/src/server/v2.0/restapi (server/v2.0/handler...

Configuration gaps reported by migrate:

- vxlint migrate: gofmt unsupported: formatter: vxc lint runs it natively through vxfmt; vxlint alone delegates it to golangci-lint
- vxlint migrate: goimports unsupported: formatter: vxc lint runs it natively through vxfmt; vxlint alone delegates it to golangci-lint
- vxlint migrate: formatters.exclusions.generated unsupported: golangci-lint run does not apply it; vxfmt reads it for formatting

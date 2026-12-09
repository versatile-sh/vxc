# Acceptance run 2026-12-08-gha

golangci-lint and vxc on the same pinned commits of the repositories in `accept/repos.jsonl`. Schema of the data: `accept/schema/summary.schema.json`; how to read it and rerun it: `accept/README.md`.

Command: `mise run accept`. Go: go1.27.3.

| Tool | Version | sha256 |
| --- | --- | --- |
| golangci-lint | golangci-lint has version 2.15.0 built with go1.27.3 from (unknown, modified: ?, mod sum: "h1:w94zf8HAYI7hm3164kwKsvZRuqXvY+YxeFoTbu1OLg8=") on (unknown) | `4c3d751538401771362f3b9ae0be09346b550007bbf21ee473cfa9f1a6a585fb` |
| vxc | vxc (devel) (commit 9ccb1ec9131f90345e34758da9918834b5f75885) | `8b737f7b251e609e2391987b447154004c00ec8a85b086581f3704b130798661` |
| vxlint | vxlint (devel) (commit 9ccb1ec9131f90345e34758da9918834b5f75885) | `1acccb726da9d57600d934a6f87b6a7032476b61e1ca99785a5cc2fdf2917d93` |
| vxfmt | vxfmt 0.2.0-dev (go1.27.3 gofmt, gofumpt v0.12.0, goimports (golang.org/x/tools v0.53.0), gci v0.14.0 with the toolchain's standard packages, golines (github... | `5c7b2e4dab28e0f934d6fd235a701d99d39569f1a8101e49ed72feda8cc4e477` |

Repositories: 100 run, 5 excluded. Verdicts: identical 179, known 21. Differences: known 82.

| vxc path | identical | known | different | failed |
| --- | ---: | ---: | ---: | ---: |
| vxc-readthrough | 90 | 10 | 0 | 0 |
| vxc-migrate | 89 | 11 | 0 | 0 |

Failed: a side of the comparison failed (a step did not run, exited with an error, or left no output), so it is never identical; it is counted apart from different. Known: every difference is a known one or an accepted cause (accept/causes.jsonl), including the same failure on both sides.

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
| prometheus/prometheus | 67907 | v2 | 769 | vxc-readthrough | identical | 1 | 1 | 1 | none | 1 / no fmt step (formatter findings 0 / 0) | 335.1 / 24.2 | 1204.8 / 82.3 | 6643 / 1302 |
| prometheus/prometheus | 67907 | v2 | 769 | vxc-migrate | identical | 1 | 1 | 1 | none | 1 / 1 | 335.1 / 11.0 | 1204.8 / 36.9 | 6643 / 1286 |
| rclone/rclone | 61331 | v2 | 1226 | vxc-readthrough | identical | 0 | 0 | 0 | none | 1 / no fmt step (formatter findings 0 / 0) | 139.8 / 20.8 | 498.3 / 63.5 | 5266 / 1598 |
| rclone/rclone | 61331 | v2 | 1226 | vxc-migrate | identical | 0 | 0 | 0 | none | 1 / 1 | 139.8 / 19.2 | 498.3 / 59.8 | 5266 / 1141 |
| charmbracelet/bubbletea | 45904 | v2 | 126 | vxc-readthrough | identical | 0 | 0 | 0 | none | 2 / no fmt step (formatter findings 0 / 0) | 13.0 / 1.5 | 39.3 / 4.4 | 293 / 169 |
| charmbracelet/bubbletea | 45904 | v2 | 126 | vxc-migrate | identical | 0 | 0 | 0 | none | 2 / 2 | 13.0 / 1.5 | 39.3 / 4.0 | 293 / 163 |
| authelia/authelia | 29756 | v2 | 1083 | vxc-readthrough | identical | 0 | 0 | 0 | none | 1 / no fmt step (formatter findings 0 / 0) | 198.1 / 31.1 | 617.5 / 82.6 | 5137 / 1930 |
| authelia/authelia | 29756 | v2 | 1083 | vxc-migrate | identical | 0 | 0 | 0 | none | 1 / 1 | 198.1 / 23.4 | 617.5 / 56.7 | 5137 / 1837 |
| go-playground/validator | 20250 | v2 | 86 | vxc-readthrough | identical | 0 | 0 | 0 | none | 1 / no fmt step (formatter findings 0 / 0) | 15.9 / 1.7 | 54.1 / 5.2 | 556 / 303 |
| go-playground/validator | 20250 | v2 | 86 | vxc-migrate | identical | 0 | 0 | 0 | none | 1 / 1 | 15.9 / 1.0 | 54.1 / 3.0 | 556 / 291 |
| jesseduffield/lazydocker | 53473 | v1 | 87 | vxc-readthrough | identical | 36 | 36 | 36 | none | 0 / no fmt step (formatter findings 0 / 0) | 23.4 / 2.9 | 78.5 / 8.2 | 570 / 276 |
| jesseduffield/lazydocker | 53473 | v1 | 87 | vxc-migrate | identical | 36 | 36 | 36 | none | 0 / 0 | 23.4 / 1.0 | 78.5 / 3.2 | 570 / 217 |
| TheAlgorithms/Go | 18278 | v1 | 494 | vxc-readthrough | identical | 32 | 32 | 32 | none | 0 / no fmt step (formatter findings 0 / 0) | 10.2 / 1.2 | 32.9 / 3.4 | 311 / 188 |
| TheAlgorithms/Go | 18278 | v1 | 494 | vxc-migrate | identical | 32 | 32 | 32 | none | 0 / 0 | 10.2 / 0.5 | 32.9 / 1.4 | 311 / 141 |
| robertkrimen/otto | 8464 | v1 | 135 | vxc-readthrough | identical | 2265 | 2265 | 2265 | none | 1 / no fmt step (formatter findings 1 / 1) | 34.7 / 4.4 | 113.6 / 13.4 | 941 / 485 |
| robertkrimen/otto | 8464 | v1 | 135 | vxc-migrate | identical | 2265 | 2265 | 2265 | none | 1 / 1 | 34.7 / 3.6 | 113.6 / 12.3 | 941 / 389 |
| 99designs/aws-vault | 8994 | v1 | 55 | vxc-readthrough | identical | 198 | 198 | 198 | none | 0 / no fmt step (formatter findings 0 / 0) | 23.8 / 2.7 | 78.9 / 7.0 | 867 / 235 |
| 99designs/aws-vault | 8994 | v1 | 55 | vxc-migrate | identical | 198 | 198 | 198 | none | 0 / 0 | 23.8 / 2.1 | 78.9 / 6.5 | 867 / 256 |
| segmentio/kafka-go | 8644 | v1 | 269 | vxc-readthrough | identical | 52 | 52 | 52 | none | 6 / no fmt step (formatter findings 4 / 4) | 28.6 / 3.2 | 92.2 / 10.2 | 501 / 323 |
| segmentio/kafka-go | 8644 | v1 | 269 | vxc-migrate | identical | 52 | 52 | 52 | none | 6 / 6 | 28.6 / 3.1 | 92.2 / 9.6 | 501 / 262 |
| avelino/awesome-go | 196388 | none | 19 | vxc-readthrough | identical | 8 | 8 | 8 | none | 1 / no fmt step (formatter findings 0 / 0) | 13.8 / 1.5 | 45.2 / 4.8 | 468 / 295 |
| avelino/awesome-go | 196388 | none | 19 | vxc-migrate | identical | 8 | 8 | 8 | none | 1 / 1 | 13.8 / 0.2 | 45.2 / 0.4 | 468 / 157 |
| ollama/ollama | 188337 | v2 | 1179 | vxc-readthrough | identical | 0 | 0 | 0 | none | 1 / no fmt step (formatter findings 0 / 0) | 154.6 / 24.5 | 536.6 / 82.6 | 2173 / 1140 |
| ollama/ollama | 188337 | v2 | 1179 | vxc-migrate | identical | 0 | 0 | 0 | none | 1 / 1 | 154.6 / 17.4 | 536.6 / 59.9 | 2173 / 1212 |
| kubernetes/kubernetes | 129261 | none | 13980 | vxc-readthrough | identical | 7025 | 7025 | 7025 | none | 4 / no fmt step (formatter findings 0 / 0) | 906.3 / 48.2 | 3294.2 / 159.7 | 11353 / 1584 |
| kubernetes/kubernetes | 129261 | none | 13980 | vxc-migrate | identical | 7025 | 7025 | 7025 | none | 4 / 4 | 906.3 / 41.7 | 3294.2 / 138.1 | 11353 / 1553 |
| JuliusBrussee/caveman | 123340 | none | 712 | vxc-readthrough | identical | 662 | 662 | 662 | none | 9 / no fmt step (formatter findings 0 / 0) | 77.1 / 13.0 | 282.6 / 38.0 | 2611 / 1202 |
| JuliusBrussee/caveman | 123340 | none | 712 | vxc-migrate | identical | 662 | 662 | 662 | none | 9 / 9 | 77.1 / 5.5 | 282.6 / 18.3 | 2611 / 773 |
| fatedier/frp | 110838 | v2 | 383 | vxc-readthrough | known (typecheck 1 / 2, no benchmark) | 1 | 1 | 2 | known 1 | 1 / no fmt step (formatter findings 0 / 0) | 50.1 / 8.1 | 174.1 / 24.6 | 1347 / 523 |
| fatedier/frp | 110838 | v2 | 383 | vxc-migrate | known (typecheck 1 / 2, no benchmark) | 1 | 1 | 2 | known 1 | 1 / 1 | 50.1 / 3.0 | 174.1 / 9.2 | 1347 / 506 |
| infiniflow/ragflow | 94840 | none | 3620 | vxc-readthrough | identical (typecheck 1 / 1, no benchmark) | 1 | 1 | 1 | none | 0 / no fmt step (formatter findings 0 / 0) | 279.8 / 65.3 | 1022.5 / 229.8 | 3930 / 2169 |
| infiniflow/ragflow | 94840 | none | 3620 | vxc-migrate | identical (typecheck 1 / 1, no benchmark) | 1 | 1 | 1 | none | 0 / 0 | 279.8 / 40.8 | 1022.5 / 144.5 | 3930 / 2133 |
| syncthing/syncthing | 90932 | v2 | 548 | vxc-readthrough | identical (typecheck 1 / 1, no benchmark) | 1 | 1 | 1 | none | 1 / no fmt step (formatter findings 0 / 0) | 67.9 / 6.3 | 174.9 / 20.3 | 534 / 566 |
| syncthing/syncthing | 90932 | v2 | 548 | vxc-migrate | identical (typecheck 1 / 1, no benchmark) | 1 | 1 | 1 | none | 1 / 1 | 67.9 / 5.3 | 174.9 / 18.5 | 534 / 634 |
| gohugoio/hugo | 90579 | none | 916 | vxc-readthrough | identical | 993 | 993 | 993 | none | 0 / no fmt step (formatter findings 0 / 0) | 1154.0 / 26.2 | 4227.5 / 90.4 | 6554 / 811 |
| gohugoio/hugo | 90579 | none | 916 | vxc-migrate | identical | 993 | 993 | 993 | none | 0 / 0 | 1154.0 / 20.1 | 4227.5 / 71.4 | 6554 / 770 |
| gin-gonic/gin | 89605 | v2 | 99 | vxc-readthrough | identical | 9 | 9 | 9 | none | 3 / no fmt step (formatter findings 1 / 1) | 49.5 / 4.7 | 158.7 / 15.7 | 1129 / 458 |
| gin-gonic/gin | 89605 | v2 | 99 | vxc-migrate | identical | 9 | 9 | 9 | none | 3 / 3 | 49.5 / 1.3 | 158.7 / 3.6 | 1129 / 338 |
| junegunn/fzf | 84522 | none | 91 | vxc-readthrough | identical | 132 | 132 | 132 | none | 0 / no fmt step (formatter findings 0 / 0) | 10.3 / 1.5 | 34.8 / 4.5 | 417 / 400 |
| junegunn/fzf | 84522 | none | 91 | vxc-migrate | identical | 132 | 132 | 132 | none | 0 / 0 | 10.3 / 0.8 | 34.8 / 2.0 | 417 / 299 |
| jesseduffield/lazygit | 84138 | v2 | 1366 | vxc-readthrough | identical | 0 | 0 | 0 | none | 0 / no fmt step (formatter findings 0 / 0) | 47.7 / 5.4 | 168.7 / 18.2 | 3149 / 586 |
| jesseduffield/lazygit | 84138 | v2 | 1366 | vxc-migrate | identical | 0 | 0 | 0 | none | 0 / 0 | 47.7 / 3.9 | 168.7 / 13.6 | 3149 / 603 |
| netdata/netdata | 81668 | none | 4644 | vxc-readthrough | known (typecheck 1 / 2, no benchmark) | 1 | 1 | 2 | known 1 | 0 / no fmt step (formatter findings 0 / 0) | 220.9 / 5.4 | 730.6 / 16.3 | 2529 / 543 |
| netdata/netdata | 81668 | none | 4644 | vxc-migrate | known (typecheck 1 / 2, no benchmark) | 1 | 1 | 2 | known 1 | 0 / 0 | 220.9 / 5.4 | 730.6 / 16.0 | 2529 / 461 |
| caddyserver/caddy | 79637 | v2 | 429 | vxc-readthrough | identical | 0 | 0 | 0 | none | 22 / no fmt step (formatter findings 0 / 0) | 89.2 / 11.0 | 315.2 / 35.6 | 2278 / 664 |
| caddyserver/caddy | 79637 | v2 | 429 | vxc-migrate | identical | 0 | 0 | 0 | none | 22 / 22 | 89.2 / 9.5 | 315.2 / 32.2 | 2278 / 658 |
| nektos/act | 72815 | v2 | 151 | vxc-readthrough | identical | 3 | 3 | 3 | none | 0 / no fmt step (formatter findings 0 / 0) | 50.1 / 5.6 | 170.7 / 18.9 | 1045 / 529 |
| nektos/act | 72815 | v2 | 151 | vxc-migrate | identical | 3 | 3 | 3 | none | 0 / 0 | 50.1 / 5.5 | 170.7 / 18.2 | 1045 / 562 |
| moby/moby | 72316 | v2 | 2384 | vxc-readthrough | identical | 0 | 0 | 0 | none | 1 / no fmt step (formatter findings 0 / 0) | 177.6 / 24.9 | 631.4 / 85.8 | 8963 / 1364 |
| moby/moby | 72316 | v2 | 2384 | vxc-migrate | identical | 0 | 0 | 0 | none | 1 / 1 | 177.6 / 22.7 | 631.4 / 78.4 | 8963 / 1285 |
| traefik/traefik | 65764 | v2 | 809 | vxc-readthrough | identical | 4 | 4 | 4 | none | 0 / no fmt step (formatter findings 0 / 0) | 871.1 / 34.5 | 2859.1 / 122.9 | 13229 / 2703 |
| traefik/traefik | 65764 | v2 | 809 | vxc-migrate | identical | 4 | 4 | 4 | none | 0 / 0 | 871.1 / 30.9 | 2859.1 / 112.3 | 13229 / 2704 |
| usememos/memos | 64751 | v2 | 576 | vxc-readthrough | identical | 2 | 2 | 2 | none | 0 / no fmt step (formatter findings 0 / 0) | 136.3 / 12.3 | 490.1 / 40.4 | 5757 / 1328 |
| usememos/memos | 64751 | v2 | 576 | vxc-migrate | identical | 2 | 2 | 2 | none | 0 / 0 | 136.3 / 4.5 | 490.1 / 14.9 | 5757 / 1003 |
| FiloSottile/mkcert | 59940 | none | 7 | vxc-readthrough | identical | 18 | 18 | 18 | none | 0 / no fmt step (formatter findings 0 / 0) | 14.6 / 1.8 | 45.3 / 5.1 | 330 / 278 |
| FiloSottile/mkcert | 59940 | none | 7 | vxc-migrate | identical | 18 | 18 | 18 | none | 0 / 0 | 14.6 / 0.2 | 45.3 / 0.4 | 330 / 157 |
| router-for-me/CLIProxyAPI | 59628 | none | 2523 | vxc-readthrough | identical | 1563 | 1563 | 1563 | none | 2 / no fmt step (formatter findings 0 / 0) | 137.2 / 18.3 | 496.3 / 60.1 | 3119 / 1723 |
| router-for-me/CLIProxyAPI | 59628 | none | 2523 | vxc-migrate | identical | 1563 | 1563 | 1563 | none | 2 / 2 | 137.2 / 13.9 | 496.3 / 49.7 | 3119 / 1863 |
| go-gitea/gitea | 59321 | v2 | 3231 | vxc-readthrough | identical | 0 | 0 | 0 | none | 0 / no fmt step (formatter findings 0 / 0) | 401.7 / 49.0 | 1467.2 / 169.3 | 11208 / 2134 |
| go-gitea/gitea | 59321 | v2 | 3231 | vxc-migrate | identical | 0 | 0 | 0 | none | 0 / 0 | 401.7 / 45.7 | 1467.2 / 156.9 | 11208 / 2145 |
| multica-ai/multica | 58217 | none | 2986 | vxc-readthrough | identical | 3907 | 3907 | 3907 | none | 13 / no fmt step (formatter findings 0 / 0) | 189.0 / 19.9 | 643.6 / 63.1 | 3107 / 1581 |
| multica-ai/multica | 58217 | none | 2986 | vxc-migrate | identical | 3907 | 3907 | 3907 | none | 13 / 13 | 189.0 / 15.8 | 643.6 / 50.4 | 3107 / 1650 |
| alibaba/open-code-review | 56934 | none | 593 | vxc-readthrough | identical | 464 | 464 | 464 | none | 0 / no fmt step (formatter findings 0 / 0) | 67.1 / 5.7 | 245.7 / 19.2 | 1542 / 636 |
| alibaba/open-code-review | 56934 | none | 593 | vxc-migrate | identical | 464 | 464 | 464 | none | 0 / 0 | 67.1 / 2.0 | 245.7 / 6.5 | 1542 / 434 |
| wagoodman/dive | 54773 | v2 | 145 | vxc-readthrough | identical | 0 | 0 | 0 | none | 0 / no fmt step (formatter findings 0 / 0) | 56.2 / 5.5 | 193.8 / 18.2 | 733 / 328 |
| wagoodman/dive | 54773 | v2 | 145 | vxc-migrate | identical | 0 | 0 | 0 | none | 0 / 0 | 56.2 / 0.9 | 193.8 / 2.4 | 733 / 224 |
| etcd-io/etcd | 52661 | none | 1107 | vxc-readthrough | identical | 65 | 65 | 65 | none | 0 / no fmt step (formatter findings 0 / 0) | 39.6 / 3.9 | 137.1 / 12.5 | 655 / 358 |
| etcd-io/etcd | 52661 | none | 1107 | vxc-migrate | identical | 65 | 65 | 65 | none | 0 / 0 | 39.6 / 0.9 | 137.1 / 2.4 | 655 / 204 |
| QuantumNous/new-api | 52662 | none | 1152 | vxc-readthrough | identical (typecheck 1 / 1, no benchmark) | 1 | 1 | 1 | none | 1 / no fmt step (formatter findings 0 / 0) | 114.9 / 12.7 | 409.8 / 40.5 | 2463 / 1278 |
| QuantumNous/new-api | 52662 | none | 1152 | vxc-migrate | identical (typecheck 1 / 1, no benchmark) | 1 | 1 | 1 | none | 1 / 1 | 114.9 / 5.3 | 409.8 / 17.8 | 2463 / 694 |
| ethereum/go-ethereum | 51489 | v2 | 1472 | vxc-readthrough | identical | 0 | 0 | 0 | none | 1 / no fmt step (formatter findings 0 / 0) | 213.2 / 30.2 | 749.3 / 77.5 | 2160 / 868 |
| ethereum/go-ethereum | 51489 | v2 | 1472 | vxc-migrate | identical | 0 | 0 | 0 | none | 1 / 1 | 213.2 / 23.1 | 749.3 / 54.3 | 2160 / 835 |
| MHSanaei/3x-ui | 50819 | v2 | 1145 | vxc-readthrough | identical (typecheck 1 / 1, no benchmark) | 1 | 1 | 1 | none | 0 / no fmt step (formatter findings 0 / 0) | 172.5 / 18.7 | 595.3 / 61.8 | 4801 / 1343 |
| MHSanaei/3x-ui | 50819 | v2 | 1145 | vxc-migrate | identical (typecheck 1 / 1, no benchmark) | 1 | 1 | 1 | none | 0 / 0 | 172.5 / 9.7 | 595.3 / 29.0 | 4801 / 1350 |
| mudler/LocalAI | 50592 | v2 | 6296 | vxc-readthrough | known | 0 | 0 | 0 | known 2 | 59 / no fmt step (formatter findings 0 / 0) | 258.5 / 32.3 | 939.4 / 102.1 | 924 / 1948 |
| mudler/LocalAI | 50592 | v2 | 6296 | vxc-migrate | known | 0 | 0 | 0 | known 2 | 59 / 59 | 258.5 / 29.0 | 939.4 / 91.0 | 924 / 1772 |
| AlistGo/alist | 50495 | none | 804 | vxc-readthrough | identical (typecheck 1 / 1, no benchmark) | 1 | 1 | 1 | none | 24 / no fmt step (formatter findings 0 / 0) | 153.9 / 14.8 | 487.5 / 48.5 | 713 / 802 |
| AlistGo/alist | 50495 | none | 804 | vxc-migrate | identical (typecheck 1 / 1, no benchmark) | 1 | 1 | 1 | none | 24 / 24 | 153.9 / 4.1 | 487.5 / 12.5 | 713 / 612 |
| hashicorp/terraform | 50369 | none | 2094 | vxc-readthrough | identical | 1927 | 1927 | 1927 | none | 0 / no fmt step (formatter findings 0 / 0) | 187.1 / 14.9 | 676.1 / 51.2 | 3793 / 1097 |
| hashicorp/terraform | 50369 | none | 2094 | vxc-migrate | identical | 1927 | 1927 | 1927 | none | 0 / 0 | 187.1 / 6.5 | 676.1 / 21.9 | 3793 / 1192 |
| gogs/gogs | 48011 | v2 | 499 | vxc-readthrough | identical | 0 | 0 | 0 | none | 0 / no fmt step (formatter findings 0 / 0) | 64.3 / 7.5 | 229.9 / 25.1 | 3667 / 1254 |
| gogs/gogs | 48011 | v2 | 499 | vxc-migrate | identical | 0 | 0 | 0 | none | 0 / 0 | 64.3 / 2.3 | 229.9 / 7.9 | 3667 / 736 |
| cli/cli | 47276 | v2 | 1130 | vxc-readthrough | identical | 0 | 0 | 0 | none | 0 / no fmt step (formatter findings 0 / 0) | 60.4 / 5.7 | 222.3 / 18.2 | 838 / 372 |
| cli/cli | 47276 | v2 | 1130 | vxc-migrate | identical | 0 | 0 | 0 | none | 0 / 0 | 60.4 / 3.0 | 222.3 / 10.1 | 838 / 328 |
| v2ray/v2ray-core | 46909 | none | 643 | vxc-readthrough | identical | 606 | 606 | 606 | none | 130 / no fmt step (formatter findings 0 / 0) | 38.4 / 5.9 | 133.2 / 17.1 | 629 / 358 |
| v2ray/v2ray-core | 46909 | none | 643 | vxc-migrate | identical | 606 | 606 | 606 | none | 130 / 130 | 38.4 / 3.1 | 133.2 / 7.9 | 629 / 340 |
| milvus-io/milvus | 46752 | v2 | 5681 | vxc-readthrough | identical (typecheck 1 / 1, no benchmark) | 1 | 1 | 1 | none | 65 / no fmt step (formatter findings 0 / 0) | 270.9 / 86.4 | 966.2 / 293.1 | 6726 / 1433 |
| milvus-io/milvus | 46752 | v2 | 5681 | vxc-migrate | identical (typecheck 1 / 1, no benchmark) | 1 | 1 | 1 | none | 65 / 65 | 270.9 / 76.2 | 966.2 / 255.9 | 6726 / 1311 |
| Wei-Shaw/sub2api | 46724 | v2 | 3340 | vxc-readthrough | identical | 12 | 12 | 12 | none | 0 / no fmt step (formatter findings 0 / 0) | 342.3 / 47.7 | 1013.6 / 148.9 | 6884 / 3551 |
| Wei-Shaw/sub2api | 46724 | v2 | 3340 | vxc-migrate | identical | 12 | 12 | 12 | none | 0 / 0 | 342.3 / 34.3 | 1013.6 / 99.0 | 6884 / 3681 |
| juanfont/headscale | 46173 | v2 | 499 | vxc-readthrough | identical | 0 | 0 | 0 | none | 0 / no fmt step (formatter findings 0 / 0) | 134.6 / 14.9 | 500.0 / 53.6 | 6879 / 1444 |
| juanfont/headscale | 46173 | v2 | 499 | vxc-migrate | identical | 0 | 0 | 0 | none | 0 / 0 | 134.6 / 13.5 | 500.0 / 49.7 | 6879 / 1269 |
| spf13/cobra | 44859 | v2 | 36 | vxc-readthrough | identical | 0 | 0 | 0 | none | 0 / no fmt step (formatter findings 0 / 0) | 11.8 / 1.8 | 36.9 / 4.8 | 345 / 326 |
| spf13/cobra | 44859 | v2 | 36 | vxc-migrate | identical | 0 | 0 | 0 | none | 0 / 0 | 11.8 / 1.7 | 36.9 / 4.5 | 345 / 269 |
| danielmiessler/Fabric | 44790 | none | 269 | vxc-readthrough | identical | 316 | 316 | 316 | none | 0 / no fmt step (formatter findings 0 / 0) | 137.7 / 7.4 | 461.1 / 24.1 | 2682 / 791 |
| danielmiessler/Fabric | 44790 | none | 269 | vxc-migrate | identical | 316 | 316 | 316 | none | 0 / 0 | 137.7 / 1.2 | 461.1 / 3.4 | 2682 / 412 |
| XTLS/Xray-core | 43210 | none | 1080 | vxc-readthrough | identical | 1653 | 1653 | 1653 | none | 0 / no fmt step (formatter findings 0 / 0) | 77.9 / 21.2 | 273.3 / 69.8 | 1208 / 857 |
| XTLS/Xray-core | 43210 | none | 1080 | vxc-migrate | identical | 1653 | 1653 | 1653 | none | 0 / 0 | 77.9 / 15.1 | 273.3 / 51.9 | 1208 / 653 |
| schollz/croc | 41065 | none | 240 | vxc-readthrough | identical | 607 | 607 | 607 | none | 1 / no fmt step (formatter findings 0 / 0) | 107.7 / 4.4 | 395.3 / 14.5 | 1015 / 445 |
| schollz/croc | 41065 | none | 240 | vxc-migrate | identical | 607 | 607 | 607 | none | 1 / 1 | 107.7 / 1.1 | 395.3 / 3.2 | 1015 / 350 |
| yetone/magpie | 42585 | none | 7285 | vxc-readthrough | identical (typecheck 1 / 1, no benchmark) | 1 | 1 | 1 | none | 2 / no fmt step (formatter findings 0 / 0) | 65.1 / 4.1 | 229.5 / 8.3 | 778 / 263 |
| yetone/magpie | 42585 | none | 7285 | vxc-migrate | identical (typecheck 1 / 1, no benchmark) | 1 | 1 | 1 | none | 2 / 2 | 65.1 / 3.9 | 229.5 / 7.8 | 778 / 199 |
| pingcap/tidb | 40782 | v2 | 4615 | vxc-readthrough | identical (typecheck 1 / 1, no benchmark) | 1 | 1 | 1 | none | 15 / no fmt step (formatter findings 0 / 0) | 4215.2 / 248.6 | 15867.1 / 830.6 | 11675 / 8784 |
| pingcap/tidb | 40782 | v2 | 4615 | vxc-migrate | identical (typecheck 1 / 1, no benchmark) | 1 | 1 | 1 | none | 15 / 15 | 4215.2 / 226.8 | 15867.1 / 749.1 | 11675 / 9103 |
| photoprism/photoprism | 40484 | v2 | 3204 | vxc-readthrough | identical (typecheck 3 / 3, no benchmark) | 3 | 3 | 3 | none | 0 / no fmt step (formatter findings 0 / 0) | 127.4 / 27.8 | 393.1 / 97.9 | 2553 / 2030 |
| photoprism/photoprism | 40484 | v2 | 3204 | vxc-migrate | known (typecheck 3 / 3, no benchmark) | 1 | 3 | 3 | known 2 | 0 / 0 | 127.4 / 21.2 | 393.1 / 74.4 | 2553 / 2499 |
| gofiber/fiber | 40344 | v2 | 425 | vxc-readthrough | identical | 8 | 8 | 8 | none | 0 / no fmt step (formatter findings 0 / 0) | 60.7 / 21.5 | 218.5 / 71.9 | 3340 / 2654 |
| gofiber/fiber | 40344 | v2 | 425 | vxc-migrate | identical | 8 | 8 | 8 | none | 0 / 0 | 60.7 / 20.2 | 218.5 / 67.7 | 3340 / 2610 |
| SagerNet/sing-box | 40390 | v2 | 1235 | vxc-readthrough | identical | 0 | 0 | 0 | none | 0 / no fmt step (formatter findings 0 / 0) | 135.4 / 14.8 | 484.9 / 45.9 | 1622 / 992 |
| SagerNet/sing-box | 40390 | v2 | 1235 | vxc-migrate | identical | 0 | 0 | 0 | none | 0 / 0 | 135.4 / 8.1 | 484.9 / 23.7 | 1622 / 835 |
| evanw/esbuild | 40195 | none | 157 | vxc-readthrough | identical | 151 | 151 | 151 | none | 1 / no fmt step (formatter findings 0 / 0) | 20.9 / 2.6 | 71.3 / 8.8 | 623 / 469 |
| evanw/esbuild | 40195 | none | 157 | vxc-migrate | identical | 151 | 151 | 151 | none | 1 / 1 | 20.9 / 1.3 | 71.3 / 4.2 | 623 / 330 |
| go-gorm/gorm | 39999 | v2 | 162 | vxc-readthrough | identical | 510 | 510 | 510 | none | 10 / no fmt step (formatter findings 5 / 5) | 39.6 / 1.7 | 69.3 / 5.3 | 427 / 365 |
| go-gorm/gorm | 39999 | v2 | 162 | vxc-migrate | identical | 510 | 510 | 510 | none | 10 / 10 | 39.6 / 0.9 | 69.3 / 2.5 | 427 / 279 |
| aquasecurity/trivy | 39833 | v2 | 1657 | vxc-readthrough | identical | 0 | 0 | 0 | none | 5 / no fmt step (formatter findings 0 / 0) | 257.1 / 32.6 | 936.1 / 97.9 | 9785 / 2339 |
| aquasecurity/trivy | 39833 | v2 | 1657 | vxc-migrate | identical | 0 | 0 | 0 | none | 5 / 5 | 257.1 / 31.7 | 936.1 / 95.2 | 9785 / 1597 |
| The-Vibe-Company/quivr | 39669 | none | 957 | vxc-readthrough | identical | 536 | 536 | 536 | none | 4 / no fmt step (formatter findings 0 / 0) | 74.5 / 7.5 | 262.9 / 25.6 | 1577 / 675 |
| The-Vibe-Company/quivr | 39669 | none | 957 | vxc-migrate | identical | 536 | 536 | 536 | none | 4 / 4 | 74.5 / 3.6 | 262.9 / 11.9 | 1577 / 490 |
| tailscale/tailscale | 39752 | v2 | 2686 | vxc-readthrough | identical | 56 | 56 | 56 | none | 13 / no fmt step (formatter findings 10 / 10) | 419.4 / 13.9 | 1590.1 / 48.2 | 6478 / 1058 |
| tailscale/tailscale | 39752 | v2 | 2686 | vxc-migrate | identical | 56 | 56 | 56 | none | 13 / 13 | 419.4 / 6.4 | 1590.1 / 22.2 | 6478 / 836 |
| docker/compose | 38977 | v2 | 460 | vxc-readthrough | identical | 0 | 0 | 0 | none | 0 / no fmt step (formatter findings 0 / 0) | 64.1 / 9.3 | 199.0 / 25.5 | 1497 / 731 |
| docker/compose | 38977 | v2 | 460 | vxc-migrate | identical | 0 | 0 | 0 | none | 0 / 0 | 64.1 / 7.4 | 199.0 / 25.3 | 1497 / 862 |
| harness/harness | 38988 | v2 | 3531 | vxc-readthrough | identical (typecheck 1 / 1, no benchmark) | 1 | 1 | 1 | none | 2 / no fmt step (formatter findings 0 / 0) | 139.0 / 36.2 | 502.7 / 125.3 | 3221 / 1325 |
| harness/harness | 38988 | v2 | 3531 | vxc-migrate | identical (typecheck 1 / 1, no benchmark) | 1 | 1 | 1 | none | 2 / 2 | 139.0 / 35.3 | 502.7 / 123.4 | 3221 / 1465 |
| istio/istio | 38539 | none | 2090 | vxc-readthrough | identical | 1254 | 1254 | 1254 | none | 0 / no fmt step (formatter findings 0 / 0) | 578.2 / 21.8 | 2074.4 / 70.9 | 6790 / 932 |
| istio/istio | 38539 | none | 2090 | vxc-migrate | identical | 1254 | 1254 | 1254 | none | 0 / 0 | 578.2 / 9.7 | 2074.4 / 32.1 | 6790 / 756 |
| glanceapp/glance | 38403 | none | 53 | vxc-readthrough | identical | 44 | 44 | 44 | none | 2 / no fmt step (formatter findings 0 / 0) | 24.8 / 5.1 | 76.4 / 11.7 | 626 / 412 |
| glanceapp/glance | 38403 | none | 53 | vxc-migrate | identical | 44 | 44 | 44 | none | 2 / 2 | 24.8 / 0.4 | 76.4 / 0.9 | 626 / 166 |
| Tencent/WeKnora | 38386 | v2 | 3919 | vxc-readthrough | known | 5157 | 5185 | 5185 | known 28 | 87 / no fmt step (formatter findings 68 / 68) | 339.6 / 37.1 | 1201.7 / 126.5 | 7821 / 3091 |
| Tencent/WeKnora | 38386 | v2 | 3919 | vxc-migrate | known | 5157 | 5185 | 5185 | known 28 | 87 / 87 | 339.6 / 17.5 | 1201.7 / 58.9 | 7821 / 3302 |
| IceWhaleTech/CasaOS | 37750 | none | 146 | vxc-readthrough | identical (typecheck 1 / 1, no benchmark) | 1 | 1 | 1 | none | 4 / no fmt step (formatter findings 0 / 0) | 33.8 / 0.4 | 117.0 / 0.9 | 497 / 153 |
| IceWhaleTech/CasaOS | 37750 | none | 146 | vxc-migrate | identical (typecheck 1 / 1, no benchmark) | 1 | 1 | 1 | none | 4 / 4 | 33.8 / 0.3 | 117.0 / 0.7 | 497 / 157 |
| 1Panel-dev/1Panel | 37537 | none | 769 | vxc-readthrough | identical (typecheck 1 / 1, no benchmark) | 1 | 1 | 1 | none | 3 / no fmt step (formatter findings 0 / 0) | 114.6 / 12.6 | 379.5 / 39.1 | 3571 / 1338 |
| 1Panel-dev/1Panel | 37537 | none | 769 | vxc-migrate | identical (typecheck 1 / 1, no benchmark) | 1 | 1 | 1 | none | 3 / 3 | 114.6 / 4.3 | 379.5 / 12.1 | 3571 / 1023 |
| restic/restic | 37515 | v2 | 560 | vxc-readthrough | identical | 0 | 0 | 0 | none | 0 / no fmt step (formatter findings 0 / 0) | 96.1 / 9.2 | 341.1 / 29.6 | 1571 / 550 |
| restic/restic | 37515 | v2 | 560 | vxc-migrate | identical | 0 | 0 | 0 | none | 0 / 0 | 96.1 / 2.6 | 341.1 / 8.3 | 1571 / 512 |
| wailsapp/wails | 37219 | v1 | 443 | vxc-readthrough | identical (typecheck 1 / 1, no benchmark) | 1 | 1 | 1 | none | 114 / no fmt step (formatter findings 0 / 0) | 28.7 / 2.8 | 87.3 / 4.3 | 418 / 298 |
| wailsapp/wails | 37219 | v1 | 443 | vxc-migrate | identical (typecheck 1 / 1, no benchmark) | 1 | 1 | 1 | none | 114 / 114 | 28.7 / 1.9 | 87.3 / 3.6 | 418 / 209 |
| hashicorp/vault | 36569 | v2 | 2642 | vxc-readthrough | identical | 4050 | 4050 | 4050 | none | 0 / no fmt step (formatter findings 0 / 0) | 379.1 / 31.5 | 1428.4 / 99.8 | 8760 / 2660 |
| hashicorp/vault | 36569 | v2 | 2642 | vxc-migrate | identical | 4050 | 4050 | 4050 | none | 0 / 0 | 379.1 / 8.3 | 1428.4 / 27.7 | 8760 / 2404 |
| seaweedfs/seaweedfs | 36298 | none | 3943 | vxc-readthrough | identical (typecheck 1 / 1, no benchmark) | 1 | 1 | 1 | none | 3 / no fmt step (formatter findings 0 / 0) | 259.3 / 35.8 | 950.2 / 118.2 | 3338 / 1759 |
| seaweedfs/seaweedfs | 36298 | none | 3943 | vxc-migrate | identical (typecheck 1 / 1, no benchmark) | 1 | 1 | 1 | none | 3 / 3 | 259.3 / 24.6 | 950.2 / 79.1 | 3338 / 1674 |
| binwiederhier/ntfy | 35794 | none | 302 | vxc-readthrough | known (typecheck 1 / 1, no benchmark) | 0 | 1 | 1 | known 2 | 0 / no fmt step (formatter findings 0 / 0) | 114.3 / 8.4 | 319.3 / 26.3 | 1033 / 536 |
| binwiederhier/ntfy | 35794 | none | 302 | vxc-migrate | known (typecheck 1 / 1, no benchmark) | 0 | 1 | 1 | known 2 | 0 / 0 | 114.3 / 2.3 | 319.3 / 6.6 | 1033 / 386 |
| derailed/k9s | 35094 | v2 | 536 | vxc-readthrough | identical | 0 | 0 | 0 | none | 0 / no fmt step (formatter findings 0 / 0) | 195.1 / 15.8 | 704.4 / 52.1 | 3560 / 1683 |
| derailed/k9s | 35094 | v2 | 536 | vxc-migrate | identical | 0 | 0 | 0 | none | 0 / 0 | 195.1 / 14.4 | 704.4 / 48.2 | 3560 / 1813 |
| vxcontrol/pentagi | 35188 | v2 | 761 | vxc-readthrough | identical | 4 | 4 | 4 | none | 6 / no fmt step (formatter findings 0 / 0) | 178.9 / 14.1 | 568.2 / 44.6 | 2047 / 1079 |
| vxcontrol/pentagi | 35188 | v2 | 761 | vxc-migrate | identical | 4 | 4 | 4 | none | 6 / 6 | 178.9 / 6.4 | 568.2 / 21.2 | 2047 / 974 |
| v2fly/v2ray-core | 34814 | none | 1301 | vxc-readthrough | identical | 1098 | 1098 | 1098 | none | 1 / no fmt step (formatter findings 0 / 0) | 51.4 / 12.8 | 190.1 / 44.2 | 1618 / 1022 |
| v2fly/v2ray-core | 34814 | none | 1301 | vxc-migrate | identical | 1098 | 1098 | 1098 | none | 1 / 1 | 51.4 / 8.2 | 190.1 / 29.6 | 1618 / 660 |
| github/github-mcp-server | 34809 | v2 | 340 | vxc-readthrough | identical | 0 | 0 | 0 | none | 0 / no fmt step (formatter findings 0 / 0) | 72.8 / 9.6 | 240.7 / 30.2 | 1712 / 1241 |
| github/github-mcp-server | 34809 | v2 | 340 | vxc-migrate | identical | 0 | 0 | 0 | none | 0 / 0 | 72.8 / 6.9 | 240.7 / 20.3 | 1712 / 1159 |
| k3s-io/k3s | 34540 | v2 | 344 | vxc-readthrough | identical | 178 | 178 | 178 | none | 5 / no fmt step (formatter findings 0 / 0) | 475.7 / 16.6 | 1727.5 / 53.3 | 4187 / 968 |
| k3s-io/k3s | 34540 | v2 | 344 | vxc-migrate | identical | 178 | 178 | 178 | none | 5 / 5 | 475.7 / 3.6 | 1727.5 / 9.3 | 4187 / 686 |
| ehang-io/nps | 34256 | none | 62 | vxc-readthrough | known (typecheck 2 / 1, no benchmark) | 1 | 2 | 1 | known 1 | 22 / no fmt step (formatter findings 0 / 0) | 19.7 / 3.9 | 68.9 / 11.1 | 615 / 420 |
| ehang-io/nps | 34256 | none | 62 | vxc-migrate | known (typecheck 2 / 1, no benchmark) | 1 | 2 | 1 | known 1 | 22 / 22 | 19.7 / 1.4 | 68.9 / 3.1 | 615 / 224 |
| halfrost/LeetCode-Go | 33804 | none | 1642 | vxc-readthrough | identical | 274 | 274 | 274 | none | 0 / no fmt step (formatter findings 0 / 0) | 29.0 / 3.3 | 99.5 / 9.5 | 588 / 261 |
| halfrost/LeetCode-Go | 33804 | none | 1642 | vxc-migrate | identical | 274 | 274 | 274 | none | 0 / 0 | 29.0 / 2.2 | 99.5 / 5.3 | 588 / 188 |
| zeromicro/go-zero | 33450 | none | 1026 | vxc-readthrough | identical | 808 | 808 | 808 | none | 7 / no fmt step (formatter findings 0 / 0) | 98.8 / 7.5 | 356.5 / 24.6 | 2121 / 650 |
| zeromicro/go-zero | 33450 | none | 1026 | vxc-migrate | identical | 808 | 808 | 808 | none | 7 / 7 | 98.8 / 1.6 | 356.5 / 4.8 | 2121 / 394 |
| podman-container-tools/podman | 33411 | v2 | 1532 | vxc-readthrough | known (typecheck 1 / 2, no benchmark) | 1 | 1 | 2 | known 1 | 0 / no fmt step (formatter findings 0 / 0) | 98.5 / 7.2 | 291.8 / 22.1 | 1383 / 347 |
| podman-container-tools/podman | 33411 | v2 | 1532 | vxc-migrate | known (typecheck 1 / 2, no benchmark) | 1 | 1 | 2 | known 1 | 0 / 0 | 98.5 / 5.3 | 291.8 / 15.4 | 1383 / 293 |
| projectdiscovery/nuclei | 33386 | none | 1122 | vxc-readthrough | identical | 0 | 0 | 0 | none | 31 / no fmt step (formatter findings 0 / 0) | 350.1 / 28.6 | 1248.3 / 88.3 | 3349 / 1551 |
| projectdiscovery/nuclei | 33386 | none | 1122 | vxc-migrate | identical | 0 | 0 | 0 | none | 31 / 31 | 350.1 / 5.7 | 1248.3 / 17.5 | 3349 / 761 |
| labstack/echo | 32849 | v2 | 115 | vxc-readthrough | identical | 1 | 1 | 1 | none | 1 / no fmt step (formatter findings 0 / 0) | 21.3 / 2.4 | 68.7 / 7.5 | 466 / 327 |
| labstack/echo | 32849 | v2 | 115 | vxc-migrate | identical | 1 | 1 | 1 | none | 1 / 1 | 21.3 / 0.7 | 68.7 / 2.0 | 466 / 248 |
| cockroachdb/cockroach | 32640 | none | 9439 | vxc-readthrough | known (typecheck 1 / 3, no benchmark) | 1 | 1 | 3 | known 2 | 9 / no fmt step (formatter findings 0 / 0) | 326.9 / 50.3 | 1161.1 / 115.2 | 2666 / 2036 |
| cockroachdb/cockroach | 32640 | none | 9439 | vxc-migrate | known (typecheck 1 / 3, no benchmark) | 1 | 1 | 3 | known 2 | 9 / 9 | 326.9 / 49.7 | 1161.1 / 113.3 | 2666 / 1413 |
| beego/beego | 32429 | none | 363 | vxc-readthrough | identical | 710 | 710 | 710 | none | 0 / no fmt step (formatter findings 0 / 0) | 91.2 / 5.8 | 265.7 / 18.7 | 825 / 459 |
| beego/beego | 32429 | none | 363 | vxc-migrate | identical | 710 | 710 | 710 | none | 0 / 0 | 91.2 / 1.7 | 265.7 / 5.0 | 825 / 291 |
| grafana/k6 | 32427 | none | 913 | vxc-readthrough | identical | 1 | 1 | 1 | none | 0 / no fmt step (formatter findings 0 / 0) | 77.7 / 43.9 | 279.8 / 154.1 | 1666 / 1577 |
| grafana/k6 | 32427 | none | 913 | vxc-migrate | identical | 1 | 1 | 1 | none | 0 / 0 | 77.7 / 42.1 | 279.8 / 149.9 | 1666 / 1465 |
| kubernetes/minikube | 32278 | v2 | 819 | vxc-readthrough | identical | 0 | 0 | 0 | none | 8 / no fmt step (formatter findings 0 / 0) | 211.1 / 15.4 | 756.5 / 50.2 | 6670 / 758 |
| kubernetes/minikube | 32278 | v2 | 819 | vxc-migrate | identical | 0 | 0 | 0 | none | 8 / 8 | 211.1 / 4.3 | 756.5 / 12.9 | 6670 / 552 |
| iawia002/lux | 31860 | v1 | 122 | vxc-readthrough | identical | 70 | 70 | 70 | none | 0 / no fmt step (formatter findings 0 / 0) | 31.9 / 4.4 | 100.4 / 11.4 | 949 / 495 |
| iawia002/lux | 31860 | v1 | 122 | vxc-migrate | identical | 70 | 70 | 70 | none | 0 / 0 | 31.9 / 3.8 | 100.4 / 12.8 | 949 / 736 |
| abiosoft/colima | 31866 | v2 | 115 | vxc-readthrough | identical | 0 | 0 | 0 | none | 0 / no fmt step (formatter findings 0 / 0) | 15.9 / 2.2 | 51.4 / 6.5 | 433 / 231 |
| abiosoft/colima | 31866 | v2 | 115 | vxc-migrate | identical | 0 | 0 | 0 | none | 0 / 0 | 15.9 / 0.6 | 51.4 / 1.4 | 433 / 157 |
| gitleaks/gitleaks | 31395 | v2 | 214 | vxc-readthrough | identical | 2 | 2 | 2 | none | 0 / no fmt step (formatter findings 0 / 0) | 35.1 / 5.6 | 111.5 / 12.8 | 640 / 383 |
| gitleaks/gitleaks | 31395 | v2 | 214 | vxc-migrate | identical | 2 | 2 | 2 | none | 0 / 0 | 35.1 / 0.5 | 111.5 / 1.3 | 640 / 168 |
| netbirdio/netbird | 31335 | v2 | 2989 | vxc-readthrough | identical (typecheck 2 / 2, no benchmark) | 2 | 2 | 2 | none | 20 / no fmt step (formatter findings 0 / 0) | 292.3 / 53.2 | 1067.1 / 188.9 | 3012 / 1343 |
| netbirdio/netbird | 31335 | v2 | 2989 | vxc-migrate | identical (typecheck 2 / 2, no benchmark) | 2 | 2 | 2 | none | 20 / 20 | 292.3 / 53.9 | 1067.1 / 191.1 | 3012 / 1195 |
| opentofu/opentofu | 31025 | v2 | 1946 | vxc-readthrough | identical | 0 | 0 | 0 | none | 4 / no fmt step (formatter findings 0 / 0) | 191.5 / 15.1 | 689.3 / 51.2 | 3449 / 900 |
| opentofu/opentofu | 31025 | v2 | 1946 | vxc-migrate | identical | 0 | 0 | 0 | none | 4 / 4 | 191.5 / 6.2 | 689.3 / 20.8 | 3449 / 935 |
| chubin/wttr.in | 30827 | v1 | 101 | vxc-readthrough | identical (typecheck 1 / 1, no benchmark) | 1 | 1 | 1 | none | 12 / no fmt step (formatter findings 0 / 0) | 57.8 / 4.7 | 135.2 / 15.2 | 779 / 401 |
| chubin/wttr.in | 30827 | v1 | 101 | vxc-migrate | identical (typecheck 1 / 1, no benchmark) | 1 | 1 | 1 | none | 12 / 12 | 57.8 / 5.1 | 135.2 / 14.4 | 779 / 352 |
| spf13/viper | 30557 | v2 | 33 | vxc-readthrough | identical | 1 | 1 | 1 | none | 0 / no fmt step (formatter findings 0 / 0) | 26.8 / 3.5 | 85.1 / 11.3 | 574 / 330 |
| spf13/viper | 30557 | v2 | 33 | vxc-migrate | identical | 1 | 1 | 1 | none | 0 / 0 | 26.8 / 3.3 | 85.1 / 10.6 | 574 / 318 |
| helm/helm | 30505 | v2 | 559 | vxc-readthrough | identical | 0 | 0 | 0 | none | 0 / no fmt step (formatter findings 0 / 0) | 193.5 / 17.7 | 681.0 / 58.5 | 9319 / 889 |
| helm/helm | 30505 | v2 | 559 | vxc-migrate | identical | 0 | 0 | 0 | none | 0 / 0 | 193.5 / 15.7 | 681.0 / 54.4 | 9319 / 884 |
| XIU2/CloudflareSpeedTest | 30306 | none | 8 | vxc-readthrough | identical | 29 | 29 | 29 | none | 2 / no fmt step (formatter findings 0 / 0) | 13.0 / 1.6 | 39.5 / 4.5 | 402 / 255 |
| XIU2/CloudflareSpeedTest | 30306 | none | 8 | vxc-migrate | identical | 29 | 29 | 29 | none | 2 / 2 | 13.0 / 0.2 | 39.5 / 0.3 | 402 / 141 |
| sipeed/picoclaw | 30176 | v2 | 868 | vxc-readthrough | known (typecheck 1 / 1, no benchmark) | 0 | 1 | 1 | known 1 | 1 / no fmt step (formatter findings 0 / 0) | 164.1 / 39.5 | 538.5 / 138.4 | 3711 / 1474 |
| sipeed/picoclaw | 30176 | v2 | 868 | vxc-migrate | known (typecheck 1 / 1, no benchmark) | 0 | 1 | 1 | known 1 | 1 / 1 | 164.1 / 29.8 | 538.5 / 105.6 | 3711 / 1357 |
| hashicorp/consul | 30127 | v2 | 2481 | vxc-readthrough | identical | 33 | 33 | 33 | none | 1 / no fmt step (formatter findings 1 / 1) | 360.9 / 29.9 | 1298.0 / 102.6 | 6122 / 1568 |
| hashicorp/consul | 30127 | v2 | 2481 | vxc-migrate | identical | 33 | 33 | 33 | none | 1 / 1 | 360.9 / 15.0 | 1298.0 / 51.0 | 6122 / 1506 |
| micro-editor/micro | 29990 | none | 97 | vxc-readthrough | identical | 254 | 254 | 254 | none | 0 / no fmt step (formatter findings 0 / 0) | 16.2 / 2.0 | 55.7 / 6.9 | 514 / 430 |
| micro-editor/micro | 29990 | none | 97 | vxc-migrate | identical | 254 | 254 | 254 | none | 0 / 0 | 16.2 / 0.4 | 55.7 / 1.1 | 514 / 145 |
| goharbor/harbor | 29817 | v2 | 1617 | vxc-readthrough | known (typecheck 1 / 2, no benchmark) | 1 | 1 | 2 | known 1 | 0 / no fmt step (formatter findings 0 / 0) | 111.4 / 29.4 | 354.4 / 107.6 | 2044 / 544 |
| goharbor/harbor | 29817 | v2 | 1617 | vxc-migrate | known (typecheck 1 / 2, no benchmark) | 1 | 1 | 2 | known 1 | 0 / 0 | 111.4 / 29.7 | 354.4 / 108.8 | 2044 / 529 |

Timings are one run each on a shared machine with warm caches where an earlier run left them: read them as orders of magnitude, not as a benchmark.

## prometheus/prometheus, vxc-readthrough

Commit `ccdfcea89903f5966d3f6b73631f1b37f907dbeb`, verdict **identical**, 1 findings matched exactly.

## prometheus/prometheus, vxc-migrate

Commit `ccdfcea89903f5966d3f6b73631f1b37f907dbeb`, verdict **identical**, 1 findings matched exactly.

Configuration gaps reported by migrate:

- vxlint migrate: gci unsupported: formatter: delegated to golangci-lint, which reports unformatted files; vxfmt formats with it
- vxlint migrate: gofumpt unsupported: formatter: delegated to golangci-lint, which reports unformatted files; vxfmt formats with it
- vxlint migrate: goimports unsupported: formatter: vxc lint runs it natively through vxfmt; vxlint alone delegates it to golangci-lint
- vxlint migrate: run.timeout unsupported: vxlint has no run timeout; the run is never cut short

## rclone/rclone, vxc-readthrough

Commit `311d5270607240dac5774f0a7dd727ca5c02f943`, verdict **identical**, 0 findings matched exactly.

## rclone/rclone, vxc-migrate

Commit `311d5270607240dac5774f0a7dd727ca5c02f943`, verdict **identical**, 0 findings matched exactly.

Configuration gaps reported by migrate:

- vxlint migrate: goimports unsupported: formatter: vxc lint runs it natively through vxfmt; vxlint alone delegates it to golangci-lint
- vxlint migrate: run.timeout unsupported: vxlint has no run timeout; the run is never cut short

## charmbracelet/bubbletea, vxc-readthrough

Commit `f510168f189558d57c36ea990c4509c7ba9778f1`, verdict **identical**, 0 findings matched exactly.

## charmbracelet/bubbletea, vxc-migrate

Commit `f510168f189558d57c36ea990c4509c7ba9778f1`, verdict **identical**, 0 findings matched exactly.

Configuration gaps reported by migrate:

- vxlint migrate: gofumpt unsupported: formatter: delegated to golangci-lint, which reports unformatted files; vxfmt formats with it
- vxlint migrate: goimports unsupported: formatter: vxc lint runs it natively through vxfmt; vxlint alone delegates it to golangci-lint
- vxlint migrate: formatters.exclusions.generated unsupported: golangci-lint run does not apply it; vxfmt reads it for formatting

## authelia/authelia, vxc-readthrough

Commit `c1c01b7cfc2a10d9720e3cd9b5fc244519702f5e`, verdict **identical**, 0 findings matched exactly.

## authelia/authelia, vxc-migrate

Commit `c1c01b7cfc2a10d9720e3cd9b5fc244519702f5e`, verdict **identical**, 0 findings matched exactly.

Configuration gaps reported by migrate:

- vxlint migrate: gci unsupported: formatter: delegated to golangci-lint, which reports unformatted files; vxfmt formats with it
- vxlint migrate: gofmt unsupported: formatter: vxc lint runs it natively through vxfmt; vxlint alone delegates it to golangci-lint
- vxlint migrate: goimports unsupported: formatter: vxc lint runs it natively through vxfmt; vxlint alone delegates it to golangci-lint
- vxlint migrate: formatters.exclusions.generated unsupported: golangci-lint run does not apply it; vxfmt reads it for formatting

## go-playground/validator, vxc-readthrough

Commit `5e29d8d3e539a4175fa1b7bc2d8826f0d0d5802f`, verdict **identical**, 0 findings matched exactly.

## go-playground/validator, vxc-migrate

Commit `5e29d8d3e539a4175fa1b7bc2d8826f0d0d5802f`, verdict **identical**, 0 findings matched exactly.

## jesseduffield/lazydocker, vxc-readthrough

Commit `596fd59df6b088bb1e38c5bb08cd4fbf28b3ebfb`, verdict **identical**, 36 findings matched exactly.

## jesseduffield/lazydocker, vxc-migrate

Commit `596fd59df6b088bb1e38c5bb08cd4fbf28b3ebfb`, verdict **identical**, 36 findings matched exactly.

Configuration gaps reported by migrate:

- vxlint migrate: gofumpt unsupported: formatter: delegated to golangci-lint, which reports unformatted files; vxfmt formats with it
- vxlint migrate: goimports unsupported: formatter: vxc lint runs it natively through vxfmt; vxlint alone delegates it to golangci-lint
- vxlint migrate: run.timeout unsupported: vxlint has no run timeout; the run is never cut short

## TheAlgorithms/Go, vxc-readthrough

Commit `5ba447ec5ff3d1213de65b92e726ee74c5d5cc19`, verdict **identical**, 32 findings matched exactly.

## TheAlgorithms/Go, vxc-migrate

Commit `5ba447ec5ff3d1213de65b92e726ee74c5d5cc19`, verdict **identical**, 32 findings matched exactly.

## robertkrimen/otto, vxc-readthrough

Commit `c96866b0bbd17b9b3d06a06984c546bf6715b4b7`, verdict **identical**, 2265 findings matched exactly.

## robertkrimen/otto, vxc-migrate

Commit `c96866b0bbd17b9b3d06a06984c546bf6715b4b7`, verdict **identical**, 2265 findings matched exactly.

Configuration gaps reported by migrate:

- vxlint migrate: gci unsupported: formatter: delegated to golangci-lint, which reports unformatted files; vxfmt formats with it
- vxlint migrate: gofmt unsupported: formatter: vxc lint runs it natively through vxfmt; vxlint alone delegates it to golangci-lint
- vxlint migrate: gofumpt unsupported: formatter: delegated to golangci-lint, which reports unformatted files; vxfmt formats with it
- vxlint migrate: goimports unsupported: formatter: vxc lint runs it natively through vxfmt; vxlint alone delegates it to golangci-lint
- vxlint migrate: (every other linter) unsupported: enable-all or default all turns on linters vxlint does not have
- vxlint migrate: issues.exclude unsupported: message filters are not migrated
- vxlint migrate: run.timeout unsupported: vxlint has no run timeout; the run is never cut short
- golangci-lint run reports 1 unformatted files as findings; with vxc.yml the formatters move to fmt: and vxlint reports none (the fmt comparison covers them)

## 99designs/aws-vault, vxc-readthrough

Commit `74e2f7ac256f4da1efbc8a48a4c0c364e454acd4`, verdict **identical**, 198 findings matched exactly.

## 99designs/aws-vault, vxc-migrate

Commit `74e2f7ac256f4da1efbc8a48a4c0c364e454acd4`, verdict **identical**, 198 findings matched exactly.

Configuration gaps reported by migrate:

- vxlint migrate: gofmt unsupported: formatter: vxc lint runs it natively through vxfmt; vxlint alone delegates it to golangci-lint
- vxlint migrate: goimports unsupported: formatter: vxc lint runs it natively through vxfmt; vxlint alone delegates it to golangci-lint

## segmentio/kafka-go, vxc-readthrough

Commit `2e0b3968aa51b16beb4e221876499a6ff816cd91`, verdict **identical**, 52 findings matched exactly.

## segmentio/kafka-go, vxc-migrate

Commit `2e0b3968aa51b16beb4e221876499a6ff816cd91`, verdict **identical**, 52 findings matched exactly.

Configuration gaps reported by migrate:

- vxlint migrate: gofmt unsupported: formatter: vxc lint runs it natively through vxfmt; vxlint alone delegates it to golangci-lint
- vxlint migrate: goimports unsupported: formatter: vxc lint runs it natively through vxfmt; vxlint alone delegates it to golangci-lint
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

Commit `ce9710e510979a14cdbe27f70fd695cf5a703db7`, verdict **identical**, 7025 findings matched exactly.

## kubernetes/kubernetes, vxc-migrate

Commit `ce9710e510979a14cdbe27f70fd695cf5a703db7`, verdict **identical**, 7025 findings matched exactly.

## JuliusBrussee/caveman, vxc-readthrough

Commit `e74a11ccdb38b98d15c9f9545787c907dd15f0ab`, verdict **identical**, 662 findings matched exactly.

## JuliusBrussee/caveman, vxc-migrate

Commit `e74a11ccdb38b98d15c9f9545787c907dd15f0ab`, verdict **identical**, 662 findings matched exactly.

## fatedier/frp, vxc-readthrough

Commit `a2c975efb5e55102068065d61cfc17ffe34e939d`, verdict **known**, 1 findings matched exactly.

Largest differences (class/linter: count):

- known/typecheck: 1

Samples:

- known: `web/frps/embed.go:11:12` typecheck (vxc-readthrough only): "pattern dist: no matching files found"

## fatedier/frp, vxc-migrate

Commit `a2c975efb5e55102068065d61cfc17ffe34e939d`, verdict **known**, 1 findings matched exactly.

Largest differences (class/linter: count):

- known/typecheck: 1

Samples:

- known: `web/frps/embed.go:11:12` typecheck (vxc-migrate only): "pattern dist: no matching files found"

Configuration gaps reported by migrate:

- vxlint migrate: gci unsupported: formatter: delegated to golangci-lint, which reports unformatted files; vxfmt formats with it
- vxlint migrate: gofumpt unsupported: formatter: delegated to golangci-lint, which reports unformatted files; vxfmt formats with it
- vxlint migrate: goimports unsupported: formatter: vxc lint runs it natively through vxfmt; vxlint alone delegates it to golangci-lint
- vxlint migrate: formatters.exclusions.generated unsupported: golangci-lint run does not apply it; vxfmt reads it for formatting
- vxlint migrate: run.timeout unsupported: vxlint has no run timeout; the run is never cut short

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

Commit `071786b5b91181bcd2ea2f0063fe2f7ff963af19`, verdict **known**, 1 findings matched exactly.

Largest differences (class/linter: count):

- known/typecheck: 1

Samples:

- known: `plugin/ibm.d/pkg/odbcwrapper/wrapper.go:1:0` typecheck (vxc-readthrough only): ": # github.com/netdata/netdata/go/plugins/plugin/ibm.d/pkg/odbcwrapper\nplug...

## netdata/netdata, vxc-migrate

Commit `071786b5b91181bcd2ea2f0063fe2f7ff963af19`, verdict **known**, 1 findings matched exactly.

Largest differences (class/linter: count):

- known/typecheck: 1

Samples:

- known: `plugin/ibm.d/pkg/odbcwrapper/wrapper.go:1:0` typecheck (vxc-migrate only): ": # github.com/netdata/netdata/go/plugins/plugin/ibm.d/pkg/odbcwrapper\nplugin/i...

## caddyserver/caddy, vxc-readthrough

Commit `679806f92d49e5b494200f2e90a93f228203a418`, verdict **identical**, 0 findings matched exactly.

## caddyserver/caddy, vxc-migrate

Commit `679806f92d49e5b494200f2e90a93f228203a418`, verdict **identical**, 0 findings matched exactly.

Configuration gaps reported by migrate:

- vxlint migrate: gci unsupported: formatter: delegated to golangci-lint, which reports unformatted files; vxfmt formats with it
- vxlint migrate: gofmt unsupported: formatter: vxc lint runs it natively through vxfmt; vxlint alone delegates it to golangci-lint
- vxlint migrate: gofumpt unsupported: formatter: delegated to golangci-lint, which reports unformatted files; vxfmt formats with it
- vxlint migrate: goimports unsupported: formatter: vxc lint runs it natively through vxfmt; vxlint alone delegates it to golangci-lint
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
- vxlint migrate: formatters.exclusions.generated unsupported: golangci-lint run does not apply it; vxfmt reads it for formatting

## usememos/memos, vxc-readthrough

Commit `08e22da2ebbf6c2dd4d9e8666dc5fc5973bcea8d`, verdict **identical**, 2 findings matched exactly.

## usememos/memos, vxc-migrate

Commit `08e22da2ebbf6c2dd4d9e8666dc5fc5973bcea8d`, verdict **identical**, 2 findings matched exactly.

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
- vxlint migrate: formatters.exclusions.generated unsupported: golangci-lint run does not apply it; vxfmt reads it for formatting
- vxlint migrate: run.timeout unsupported: vxlint has no run timeout; the run is never cut short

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

Commit `88bda304d8b8e6275308945151466d0a139d7d3c`, verdict **identical**, 1 findings matched exactly.

## MHSanaei/3x-ui, vxc-migrate

Commit `88bda304d8b8e6275308945151466d0a139d7d3c`, verdict **identical**, 1 findings matched exactly.

Configuration gaps reported by migrate:

- vxlint migrate: gofumpt unsupported: formatter: delegated to golangci-lint, which reports unformatted files; vxfmt formats with it
- vxlint migrate: goimports unsupported: formatter: vxc lint runs it natively through vxfmt; vxlint alone delegates it to golangci-lint
- vxlint migrate: run.timeout unsupported: vxlint has no run timeout; the run is never cut short

## mudler/LocalAI, vxc-readthrough

Commit `8249bb94e7e75834a939f30749cbc26c973e2c6e`, verdict **known**, 0 findings matched exactly.

Largest differences (class/linter: count):

- known/fmt: 2

Samples:

- known: would be exit-code: golangci-lint and the vxc side fail the same way (the same steps exit with the same status): no side completed, so there is nothing to co...
- known: would be exit-code: golangci-lint and the vxc side fail the same way (the same steps exit with the same status): no side completed, so there is nothing to co...

Error: golangci: level=error msg="[linters_context] typechecking error: no non-test Go files in $ACCEPT_CACHE/work/mudler__LocalAI/golangci/tree/pkg/grpc/proto"

Error: vxc-readthrough: level=warning msg="Can't process result by diff processor: git merge-base origin/master HEAD: exit status 128: fatal: Not a valid object nam...

Error: vxc-readthrough: typechecking error: no non-test Go files in $ACCEPT_CACHE/work/mudler__LocalAI/vxc-readthrough/tree/pkg/grpc/proto

## mudler/LocalAI, vxc-migrate

Commit `8249bb94e7e75834a939f30749cbc26c973e2c6e`, verdict **known**, 0 findings matched exactly.

Largest differences (class/linter: count):

- known/fmt: 2

Samples:

- known: would be exit-code: golangci-lint and the vxc side fail the same way (the same steps exit with the same status): no side completed, so there is nothing to co...
- known: would be exit-code: golangci-lint and the vxc side fail the same way (the same steps exit with the same status): no side completed, so there is nothing to co...

Error: golangci: level=error msg="[linters_context] typechecking error: no non-test Go files in $ACCEPT_CACHE/work/mudler__LocalAI/golangci/tree/pkg/grpc/proto"

Error: vxc-migrate: level=warning msg="Can't process result by diff processor: git merge-base origin/master HEAD: exit status 128: fatal: Not a valid object name or...

Error: vxc-migrate: typed: packages=3680 roots=791 checked=2614 cached=1066 prefiltered=0

Error: vxc-migrate: typechecking error: no non-test Go files in $ACCEPT_CACHE/work/mudler__LocalAI/vxc-migrate/tree/pkg/grpc/proto

Error: vxc-migrate: files=6255 excluded=0 bytes=0 findings=0 errors=0 warnings=0 cached=0

## AlistGo/alist, vxc-readthrough

Commit `92e745360766cce32564f94a468cb576f577d27e`, verdict **identical**, 1 findings matched exactly.

## AlistGo/alist, vxc-migrate

Commit `92e745360766cce32564f94a468cb576f577d27e`, verdict **identical**, 1 findings matched exactly.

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

## Wei-Shaw/sub2api, vxc-migrate

Commit `4233cc3d8018bf2f399c4c366d94067c42eb697e`, verdict **identical**, 12 findings matched exactly.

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
- vxlint migrate: formatters.exclusions.generated unsupported: golangci-lint run does not apply it; vxfmt reads it for formatting

## spf13/cobra, vxc-readthrough

Commit `adbc8813901bba65827259daa8e22ff94ec1f30e`, verdict **identical**, 0 findings matched exactly.

## spf13/cobra, vxc-migrate

Commit `adbc8813901bba65827259daa8e22ff94ec1f30e`, verdict **identical**, 0 findings matched exactly.

Configuration gaps reported by migrate:

- vxlint migrate: gofmt unsupported: formatter: vxc lint runs it natively through vxfmt; vxlint alone delegates it to golangci-lint
- vxlint migrate: goimports unsupported: formatter: vxc lint runs it natively through vxfmt; vxlint alone delegates it to golangci-lint
- vxlint migrate: run.timeout unsupported: vxlint has no run timeout; the run is never cut short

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

Commit `0d310af00f2934b4331609251340e7336a1f9d0c`, verdict **identical**, 1 findings matched exactly.

## yetone/magpie, vxc-migrate

Commit `0d310af00f2934b4331609251340e7336a1f9d0c`, verdict **identical**, 1 findings matched exactly.

## pingcap/tidb, vxc-readthrough

Commit `727915525b98b6fabf74f4455f451cee299f4a75`, verdict **identical**, 1 findings matched exactly.

## pingcap/tidb, vxc-migrate

Commit `727915525b98b6fabf74f4455f451cee299f4a75`, verdict **identical**, 1 findings matched exactly.

Configuration gaps reported by migrate:

- vxlint migrate: gofmt unsupported: formatter: vxc lint runs it natively through vxfmt; vxlint alone delegates it to golangci-lint
- vxlint migrate: goimports unsupported: formatter: vxc lint runs it natively through vxfmt; vxlint alone delegates it to golangci-lint
- vxlint migrate: formatters.exclusions.generated unsupported: golangci-lint run does not apply it; vxfmt reads it for formatting

## photoprism/photoprism, vxc-readthrough

Commit `024443c4c8722459d9df484d8cfb40386ecc063a`, verdict **identical**, 3 findings matched exactly.

## photoprism/photoprism, vxc-migrate

Commit `024443c4c8722459d9df484d8cfb40386ecc063a`, verdict **known**, 1 findings matched exactly.

Largest differences (class/linter: count):

- known/typecheck: 2

Samples:

- known: `internal/ai/tensorflow/image.go:9:5` typecheck: golangci-lint "could not import github.com/wamuir/graft/tensorflow (-: # github.com/wamuir/graft/tensorflow\...
- known: `internal/ai/tensorflow/image.go:10:2` typecheck: golangci-lint "could not import github.com/wamuir/graft/tensorflow/op (~/go/pkg/mod/github.com/w...

## gofiber/fiber, vxc-readthrough

Commit `0d4d872a29e844159a59b0b9f4cd7afab6ec624a`, verdict **identical**, 8 findings matched exactly.

## gofiber/fiber, vxc-migrate

Commit `0d4d872a29e844159a59b0b9f4cd7afab6ec624a`, verdict **identical**, 8 findings matched exactly.

Configuration gaps reported by migrate:

- vxlint migrate: gofmt unsupported: formatter: vxc lint runs it natively through vxfmt; vxlint alone delegates it to golangci-lint
- vxlint migrate: gofumpt unsupported: formatter: delegated to golangci-lint, which reports unformatted files; vxfmt formats with it
- vxlint migrate: goimports unsupported: formatter: vxc lint runs it natively through vxfmt; vxlint alone delegates it to golangci-lint
- vxlint migrate: formatters.exclusions.generated unsupported: golangci-lint run does not apply it; vxfmt reads it for formatting
- vxlint migrate: run.modules-download-mode partial: vxc.yml has no modules setting: vxlint applies it when it reads this golangci-lint config, else export GOF...

## SagerNet/sing-box, vxc-readthrough

Commit `64417bc8e802367a2fb25edaddf6dee06bbed29c`, verdict **identical**, 0 findings matched exactly.

## SagerNet/sing-box, vxc-migrate

Commit `64417bc8e802367a2fb25edaddf6dee06bbed29c`, verdict **identical**, 0 findings matched exactly.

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
- vxlint migrate: run.timeout unsupported: vxlint has no run timeout; the run is never cut short

## The-Vibe-Company/quivr, vxc-readthrough

Commit `40794762ba9acbf9d460d6325f29c6bc5ac33211`, verdict **identical**, 536 findings matched exactly.

## The-Vibe-Company/quivr, vxc-migrate

Commit `40794762ba9acbf9d460d6325f29c6bc5ac33211`, verdict **identical**, 536 findings matched exactly.

## tailscale/tailscale, vxc-readthrough

Commit `091ebe8543c48a8e6cca3cd2766be4e390ce991a`, verdict **identical**, 56 findings matched exactly.

## tailscale/tailscale, vxc-migrate

Commit `091ebe8543c48a8e6cca3cd2766be4e390ce991a`, verdict **identical**, 56 findings matched exactly.

Configuration gaps reported by migrate:

- vxlint migrate: gofmt unsupported: formatter: vxc lint runs it natively through vxfmt; vxlint alone delegates it to golangci-lint
- vxlint migrate: goimports unsupported: formatter: vxc lint runs it natively through vxfmt; vxlint alone delegates it to golangci-lint
- vxlint migrate: formatters.exclusions.generated unsupported: golangci-lint run does not apply it; vxfmt reads it for formatting
- vxlint migrate: run.timeout unsupported: vxlint has no run timeout; the run is never cut short
- vxlint migrate: staticcheck unsupported: no check is migrated; keep running staticcheck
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

Commit `c3786353b79b0541ebd5c37b40b6fbd905053ef6`, verdict **known**, 5157 findings matched exactly.

Largest differences (class/linter: count):

- known/revive: 28

Samples:

- known: `internal/im/dingtalk/adapter.go:85:41` revive: golangci-lint "unused-parameter: parameter 'c' seems to be unused, consider removing or renaming it as _" at ...
- known: `internal/im/dingtalk/adapter.go:865:60` revive: golangci-lint "unused-parameter: parameter 'incoming' seems to be unused, consider removing or renaming it a...
- known: `internal/im/dingtalk/adapter.go:901:55` revive: golangci-lint "unused-parameter: parameter 'incoming' seems to be unused, consider removing or renaming it a...

## Tencent/WeKnora, vxc-migrate

Commit `c3786353b79b0541ebd5c37b40b6fbd905053ef6`, verdict **known**, 5157 findings matched exactly.

Largest differences (class/linter: count):

- known/revive: 28

Samples:

- known: `internal/im/dingtalk/adapter.go:85:41` revive: golangci-lint "unused-parameter: parameter 'c' seems to be unused, consider removing or renaming it as _" at ...
- known: `internal/im/dingtalk/adapter.go:865:60` revive: golangci-lint "unused-parameter: parameter 'incoming' seems to be unused, consider removing or renaming it a...
- known: `internal/im/dingtalk/adapter.go:901:55` revive: golangci-lint "unused-parameter: parameter 'incoming' seems to be unused, consider removing or renaming it a...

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

Commit `bb5f5a6f603f846719079d4d2ab71b8c6cb25632`, verdict **identical**, 1 findings matched exactly.

Configuration gaps reported by migrate:

- vxlint migrate: gofmt unsupported: formatter: vxc lint runs it natively through vxfmt; vxlint alone delegates it to golangci-lint
- vxlint migrate: gofumpt unsupported: formatter: delegated to golangci-lint, which reports unformatted files; vxfmt formats with it
- vxlint migrate: (every other linter) unsupported: enable-all or default all turns on linters vxlint does not have
- vxlint migrate: run.modules-download-mode partial: vxc.yml has no modules setting: vxlint applies it when it reads this golangci-lint config, else export GOF...
- vxlint migrate: run.timeout unsupported: vxlint has no run timeout; the run is never cut short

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

Commit `f2a23b1d3838372b70a6cadb0f0c236775d11269`, verdict **known**, 0 findings matched exactly.

Largest differences (class/linter: count):

- known/typecheck: 2

Samples:

- known: `test/server.go:5:2` typecheck (golangci only): "could not import heckel.io/ntfy/v2/server (server/server.go:169:13: pattern docs: no matching files found)"
- known: `server/server.go:169:13` typecheck (vxc-readthrough only): "pattern docs: no matching files found"

## binwiederhier/ntfy, vxc-migrate

Commit `f2a23b1d3838372b70a6cadb0f0c236775d11269`, verdict **known**, 0 findings matched exactly.

Largest differences (class/linter: count):

- known/typecheck: 2

Samples:

- known: `test/server.go:5:2` typecheck (golangci only): "could not import heckel.io/ntfy/v2/server (server/server.go:169:13: pattern docs: no matching files found)"
- known: `server/server.go:169:13` typecheck (vxc-migrate only): "pattern docs: no matching files found"

## derailed/k9s, vxc-readthrough

Commit `c732946a6da348ad1b4fdabd6b9bd0f8cd2d3804`, verdict **identical**, 0 findings matched exactly.

## derailed/k9s, vxc-migrate

Commit `c732946a6da348ad1b4fdabd6b9bd0f8cd2d3804`, verdict **identical**, 0 findings matched exactly.

Configuration gaps reported by migrate:

- vxlint migrate: gci unsupported: formatter: delegated to golangci-lint, which reports unformatted files; vxfmt formats with it
- vxlint migrate: gofmt unsupported: formatter: vxc lint runs it natively through vxfmt; vxlint alone delegates it to golangci-lint
- vxlint migrate: goimports unsupported: formatter: vxc lint runs it natively through vxfmt; vxlint alone delegates it to golangci-lint
- vxlint migrate: run.timeout unsupported: vxlint has no run timeout; the run is never cut short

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

Commit `9b575d910f0ac0052a199f8b86e0c6ccc7c22e47`, verdict **identical**, 178 findings matched exactly.

## k3s-io/k3s, vxc-migrate

Commit `9b575d910f0ac0052a199f8b86e0c6ccc7c22e47`, verdict **identical**, 178 findings matched exactly.

Configuration gaps reported by migrate:

- vxlint migrate: gofmt unsupported: formatter: vxc lint runs it natively through vxfmt; vxlint alone delegates it to golangci-lint
- vxlint migrate: goimports unsupported: formatter: vxc lint runs it natively through vxfmt; vxlint alone delegates it to golangci-lint
- vxlint migrate: formatters.exclusions.generated unsupported: golangci-lint run does not apply it; vxfmt reads it for formatting

## ehang-io/nps, vxc-readthrough

Commit `ab648d6f0c618c690a7a79948a7ebd686e1cdafc`, verdict **known**, 1 findings matched exactly.

Largest differences (class/linter: count):

- known/typecheck: 1

Samples:

- known: `gui/npc/npc.go:10:2` typecheck (golangci only): "could not import fyne.io/fyne/v2/app (~/go/pkg/mod/fyne.io/fyne/v2@v2.0.2/app/app_gl.go:7:2: cou...

## ehang-io/nps, vxc-migrate

Commit `ab648d6f0c618c690a7a79948a7ebd686e1cdafc`, verdict **known**, 1 findings matched exactly.

Largest differences (class/linter: count):

- known/typecheck: 1

Samples:

- known: `gui/npc/npc.go:10:2` typecheck (golangci only): "could not import fyne.io/fyne/v2/app (~/go/pkg/mod/fyne.io/fyne/v2@v2.0.2/app/app_gl.go:7:2: cou...

## halfrost/LeetCode-Go, vxc-readthrough

Commit `1dde49c8ab37a08f21a4fb249d7bd90af4a9c58e`, verdict **identical**, 274 findings matched exactly.

## halfrost/LeetCode-Go, vxc-migrate

Commit `1dde49c8ab37a08f21a4fb249d7bd90af4a9c58e`, verdict **identical**, 274 findings matched exactly.

## zeromicro/go-zero, vxc-readthrough

Commit `c669688265c5d714e8f5a68e4ea5e3b45316a4a3`, verdict **identical**, 808 findings matched exactly.

## zeromicro/go-zero, vxc-migrate

Commit `c669688265c5d714e8f5a68e4ea5e3b45316a4a3`, verdict **identical**, 808 findings matched exactly.

## podman-container-tools/podman, vxc-readthrough

Commit `fb80e70998d721ce6f52ed150e0afc2b3d042776`, verdict **known**, 1 findings matched exactly.

Largest differences (class/linter: count):

- known/typecheck: 1

Samples:

- known: `libpod/layers/layer.go:3:17` typecheck (vxc-readthrough only): "could not import go.podman.io/storage (~/go/pkg/mod/go.podman.io/storage@v1.65.2-...

## podman-container-tools/podman, vxc-migrate

Commit `fb80e70998d721ce6f52ed150e0afc2b3d042776`, verdict **known**, 1 findings matched exactly.

Largest differences (class/linter: count):

- known/typecheck: 1

Samples:

- known: `libpod/layers/layer.go:3:17` typecheck (vxc-migrate only): "could not import go.podman.io/storage (~/go/pkg/mod/go.podman.io/storage@v1.65.2-0.20...

Configuration gaps reported by migrate:

- vxlint migrate: gofumpt unsupported: formatter: delegated to golangci-lint, which reports unformatted files; vxfmt formats with it
- vxlint migrate: goimports unsupported: formatter: vxc lint runs it natively through vxfmt; vxlint alone delegates it to golangci-lint
- vxlint migrate: formatters.exclusions.generated unsupported: golangci-lint run does not apply it; vxfmt reads it for formatting
- vxlint migrate: run.modules-download-mode partial: vxc.yml has no modules setting: vxlint applies it when it reads this golangci-lint config, else export GOF...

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

Commit `d30c905fff79ef825adc96bcc647f1872a90f2ff`, verdict **known**, 1 findings matched exactly.

Largest differences (class/linter: count):

- known/typecheck: 2

Samples:

- known: `pkg/crosscluster/logical/txnpb/ldr_txn_id.go:1:0` typecheck (vxc-readthrough only): ": # github.com/cockroachdb/cockroach/pkg/crosscluster/logical/txnpb\npk...
- known: `pkg/util/optional/duration.go:1:0` typecheck (vxc-readthrough only): ": # github.com/cockroachdb/cockroach/pkg/util/optional\npkg/util/optional/duration.go:...

## cockroachdb/cockroach, vxc-migrate

Commit `d30c905fff79ef825adc96bcc647f1872a90f2ff`, verdict **known**, 1 findings matched exactly.

Largest differences (class/linter: count):

- known/typecheck: 2

Samples:

- known: `pkg/crosscluster/logical/txnpb/ldr_txn_id.go:1:0` typecheck (vxc-migrate only): ": # github.com/cockroachdb/cockroach/pkg/crosscluster/logical/txnpb\npkg/cr...
- known: `pkg/util/optional/duration.go:1:0` typecheck (vxc-migrate only): ": # github.com/cockroachdb/cockroach/pkg/util/optional\npkg/util/optional/duration.go:11:4...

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
- vxlint migrate: run.timeout unsupported: vxlint has no run timeout; the run is never cut short

## iawia002/lux, vxc-readthrough

Commit `dd00f6d258d80b6684a0b9402d7124e5c18ef42f`, verdict **identical**, 70 findings matched exactly.

## iawia002/lux, vxc-migrate

Commit `dd00f6d258d80b6684a0b9402d7124e5c18ef42f`, verdict **identical**, 70 findings matched exactly.

Configuration gaps reported by migrate:

- vxlint migrate: gofmt unsupported: formatter: vxc lint runs it natively through vxfmt; vxlint alone delegates it to golangci-lint
- vxlint migrate: goimports unsupported: formatter: vxc lint runs it natively through vxfmt; vxlint alone delegates it to golangci-lint
- vxlint migrate: run.timeout unsupported: vxlint has no run timeout; the run is never cut short

## abiosoft/colima, vxc-readthrough

Commit `49dfe87aecc1645905d0fb8a0e43ce29e12138f6`, verdict **identical**, 0 findings matched exactly.

## abiosoft/colima, vxc-migrate

Commit `49dfe87aecc1645905d0fb8a0e43ce29e12138f6`, verdict **identical**, 0 findings matched exactly.

## gitleaks/gitleaks, vxc-readthrough

Commit `5f6ec56cfa6f8c67648d863582c7ae2f206d5c1c`, verdict **identical**, 2 findings matched exactly.

## gitleaks/gitleaks, vxc-migrate

Commit `5f6ec56cfa6f8c67648d863582c7ae2f206d5c1c`, verdict **identical**, 2 findings matched exactly.

## netbirdio/netbird, vxc-readthrough

Commit `f9f6bc56ba6e174a2d8e0d0afed23870205ae753`, verdict **identical**, 2 findings matched exactly.

## netbirdio/netbird, vxc-migrate

Commit `f9f6bc56ba6e174a2d8e0d0afed23870205ae753`, verdict **identical**, 2 findings matched exactly.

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

Commit `8ff2ef6053ef3778acc88ae77a8d94eca17ec5bc`, verdict **identical**, 1 findings matched exactly.

Configuration gaps reported by migrate:

- vxlint migrate: gofumpt unsupported: formatter: delegated to golangci-lint, which reports unformatted files; vxfmt formats with it
- vxlint migrate: goimports unsupported: formatter: vxc lint runs it natively through vxfmt; vxlint alone delegates it to golangci-lint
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
- vxlint migrate: run.timeout unsupported: vxlint has no run timeout; the run is never cut short

## helm/helm, vxc-readthrough

Commit `2952f151ad7d0948282367907ddcec375cec1f32`, verdict **identical**, 0 findings matched exactly.

## helm/helm, vxc-migrate

Commit `2952f151ad7d0948282367907ddcec375cec1f32`, verdict **identical**, 0 findings matched exactly.

Configuration gaps reported by migrate:

- vxlint migrate: gofmt unsupported: formatter: vxc lint runs it natively through vxfmt; vxlint alone delegates it to golangci-lint
- vxlint migrate: gofumpt unsupported: formatter: delegated to golangci-lint, which reports unformatted files; vxfmt formats with it
- vxlint migrate: goimports unsupported: formatter: vxc lint runs it natively through vxfmt; vxlint alone delegates it to golangci-lint
- vxlint migrate: formatters.exclusions.generated unsupported: golangci-lint run does not apply it; vxfmt reads it for formatting
- vxlint migrate: run.timeout unsupported: vxlint has no run timeout; the run is never cut short

## XIU2/CloudflareSpeedTest, vxc-readthrough

Commit `50b42c7f95cfb06413740ce6e1967578ebe63380`, verdict **identical**, 29 findings matched exactly.

## XIU2/CloudflareSpeedTest, vxc-migrate

Commit `50b42c7f95cfb06413740ce6e1967578ebe63380`, verdict **identical**, 29 findings matched exactly.

## sipeed/picoclaw, vxc-readthrough

Commit `bbf6893ca7afad27f1d00a0f5a45982a549c6ed6`, verdict **known**, 0 findings matched exactly.

Largest differences (class/linter: count):

- known/typecheck: 1

Samples:

- known: `pkg/channels/matrix/matrix.go:23:2` typecheck: golangci-lint "could not import maunium.net/go/mautrix/crypto/cryptohelper (~/go/pkg/mod/maunium.n...

## sipeed/picoclaw, vxc-migrate

Commit `bbf6893ca7afad27f1d00a0f5a45982a549c6ed6`, verdict **known**, 0 findings matched exactly.

Largest differences (class/linter: count):

- known/typecheck: 1

Samples:

- known: `pkg/channels/matrix/matrix.go:23:2` typecheck: golangci-lint "could not import maunium.net/go/mautrix/crypto/cryptohelper (~/go/pkg/mod/maunium.n...

Configuration gaps reported by migrate:

- vxlint migrate: gci unsupported: formatter: delegated to golangci-lint, which reports unformatted files; vxfmt formats with it
- vxlint migrate: gofmt unsupported: formatter: vxc lint runs it natively through vxfmt; vxlint alone delegates it to golangci-lint
- vxlint migrate: gofumpt unsupported: formatter: delegated to golangci-lint, which reports unformatted files; vxfmt formats with it
- vxlint migrate: goimports unsupported: formatter: vxc lint runs it natively through vxfmt; vxlint alone delegates it to golangci-lint
- vxlint migrate: golines unsupported: formatter: delegated to golangci-lint, which reports unformatted files; vxfmt formats with it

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

Commit `3cc8b5c161d34de16b27c17d1b2fc4bc5a7a046f`, verdict **known**, 1 findings matched exactly.

Largest differences (class/linter: count):

- known/typecheck: 1

Samples:

- known: `server/v2.0/handler/handler.go:29:2` typecheck (vxc-readthrough only): "could not import github.com/goharbor/harbor/src/server/v2.0/restapi (server/v2.0/han...

## goharbor/harbor, vxc-migrate

Commit `3cc8b5c161d34de16b27c17d1b2fc4bc5a7a046f`, verdict **known**, 1 findings matched exactly.

Largest differences (class/linter: count):

- known/typecheck: 1

Samples:

- known: `server/v2.0/handler/handler.go:29:2` typecheck (vxc-migrate only): "could not import github.com/goharbor/harbor/src/server/v2.0/restapi (server/v2.0/handler...

Configuration gaps reported by migrate:

- vxlint migrate: gofmt unsupported: formatter: vxc lint runs it natively through vxfmt; vxlint alone delegates it to golangci-lint
- vxlint migrate: goimports unsupported: formatter: vxc lint runs it natively through vxfmt; vxlint alone delegates it to golangci-lint
- vxlint migrate: formatters.exclusions.generated unsupported: golangci-lint run does not apply it; vxfmt reads it for formatting

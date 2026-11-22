# vxfmt divergences

vxfmt's contract is byte-identical output to the standalone reference tools at the versions it pins: gofmt of Go 1.27.3, gofumpt v0.12.0, goimports of golang.org/x/tools v0.53.0 and gci v0.14.0. Where vxfmt deliberately differs from one of them, the entry says so. This file also records every known case where another tool that runs the same formatters gives different output, with its cause. Conformance is a measure: each entry says what was checked.

The conformance suite (`mise run conform`) accepts the differences listed here and no other.

## vxfmt vs standalone gci v0.14.0: standard packages come from the toolchain

| | |
|---|---|
| Decision | vxfmt decides gci's `standard` section from the toolchain's standard library: every package directory of `GOROOT/src` outside `cmd`, `internal`, `vendor` and `testdata` (`gomod.StdPackages`; the pinned x/tools table when GOROOT is unreadable). gci's built-in list is generated from go1.25rc1 and lacks packages added in Go 1.27, such as `crypto/mldsa`: standalone gci puts them in the `default` section, which is a gci bug, not behaviour vxfmt copies |
| Where it shows | kubernetes 43cbb94ee84: `pkg/apis/certificates/validation/validation_test.go`, `pkg/kubelet/certificate/keyalgorithm/keyalgorithm.go`, `pkg/kubelet/certificate/keyalgorithm/keyalgorithm_test.go`, `test/integration/serviceaccount/external_jwt_signer_test.go` import `crypto/mldsa`. Standalone gci v0.14.0 (and v0.13.7) moves it; vxfmt keeps it standard |
| Agreement | golangci-lint 2.15.0 fmt embeds gci's section code with a standard list generated from go1.27.0, so it also keeps `crypto/mldsa` standard: on these files vxfmt and golangci-lint fmt agree, and the kubernetes golangci-lint fmt row is equal work. Checked per formatter on the 4 files: standalone gofmt -s, gofumpt and goimports report none, standalone gci reports all 4, golangci-lint fmt with only gci reports none |
| Tests | `TestGciStandardSectionFollowsTheToolchain` (fails when gci's own list catches up, so this entry is dropped); `mise run fmt-parity` counts a file that differs from standalone gci only because it imports such a package as `divergent`, not as a difference, and the breaking suite has one (`mldsa.go`) |
| Differences in the set | `GOROOT/src` also holds packages behind build tags or experiments (`arena`, `crypto/boring`, `syscall/js`, `simd`, `runtime/asan`, `builtin`); all are standard, so vxfmt counts them as golangci-lint's go1.27.0 list mostly does |

## golines: generated files

The golines command skips a file whose leading comments look generated (`--ignore-generated`, on by default) and prints nothing for it; golangci-lint's golines formatter, and vxfmt, format every file they are given and leave generated files to `exclusions.generated`. `mise run fmt-parity` runs the golines command with `--no-ignore-generated`.

## golangci-lint 2.15.0 fmt: settings it passes differently

Not observed as a byte difference on the five corpora, recorded from its source: golangci-lint embeds goimports of x/tools v0.52.0 and gci v0.13.7, and calls gofumpt with an empty module path and the root module's Go version, where the gofumpt command reads each file's go.mod. `vxfmt migrate` reports the module path as a partial setting.

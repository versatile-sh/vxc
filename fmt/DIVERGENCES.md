# vxfmt divergences

vxfmt's contract is byte-identical output to the standalone reference tools at the versions it pins: gofmt of Go 1.27.3, gofumpt v0.12.0, goimports of golang.org/x/tools v0.53.0 and gci v0.14.0. This file records every known case where another tool that runs the same formatters gives different output, with its cause. Conformance is a measure: each entry says what was checked.

## golangci-lint 2.15.0 fmt: gci's list of standard packages

| | |
|---|---|
| Where | kubernetes 43cbb94ee84, all four formatters: vxfmt reports 4,645 files to change, `golangci-lint fmt` 4,641; every file golangci-lint reports, vxfmt reports too |
| Files | `pkg/apis/certificates/validation/validation_test.go`, `pkg/kubelet/certificate/keyalgorithm/keyalgorithm.go`, `pkg/kubelet/certificate/keyalgorithm/keyalgorithm_test.go`, `test/integration/serviceaccount/external_jwt_signer_test.go` |
| Cause | Each imports `crypto/mldsa`, new in Go 1.27. gci decides the `standard` section from a generated list of standard packages. gci v0.14.0's list is generated from go1.25rc1 and lacks `crypto/mldsa`, so gci moves it to the `default` section. golangci-lint 2.15.0 does not use that list: it embeds its own copy of gci's section code with a list generated from go1.27.0, so it keeps `crypto/mldsa` among the standard imports |
| Checked | Per formatter on the 4 files: standalone gofmt -s, gofumpt v0.12.0 and goimports (x/tools v0.53.0) report none, standalone gci v0.14.0 and v0.13.7 report all 4, golangci-lint fmt with only gci reports none. vxfmt equals standalone gci v0.14.0 on them (`mise run fmt-parity`: 0 differing files) |
| Consequence | Not a vxfmt bug: vxfmt matches the gci it pins. On a module that imports a standard package newer than go1.25, vxfmt with gci and golangci-lint fmt disagree. The kubernetes golangci-lint fmt row of the benchmarks is labelled "not equal work" and stays out of same-work ratios |
| Reopens when | gci publishes a release with a newer standard list, or vxfmt takes the standard list from the Go release it pins (a deliberate divergence from gci, to be recorded here) |

## golangci-lint 2.15.0 fmt: settings it passes differently

Not observed as a byte difference on the five corpora, recorded from its source: golangci-lint embeds goimports of x/tools v0.52.0 and gci v0.13.7, and calls gofumpt with an empty module path and the root module's Go version, where the gofumpt command reads each file's go.mod. `vxfmt migrate` reports the module path as a partial setting.

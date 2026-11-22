# vxtest divergences

Every difference between `vxtest` and `go test ./...` that the conformance suite (`mise run conform`) accepts. A scenario commits its files to a fresh repository, applies its `.change/` files, and runs `vxtest -since HEAD ./...` and `go test ./...`, both with `-json -count=1`; the exit class and the set of failing packages must be equal. None is listed yet.

## unreadable-setup-failed

Peer: go test. With a directory or a test file the process cannot read, `go test ./...` reports `[setup failed]` or a build failure for it, tests the readable packages and exits 1. vxtest runs the readable packages, gets `[no test files]` for the pattern error package or does not see the unreadable file, and exits 0, so the unreadable input is not reported. Open: vxtest must carry the load's pattern error and an unreadable file into its own exit status; until then this is a known false green.

Comparison note: with `locked/` at mode 000, or a `b_test.go` at mode 000, next to a passing package, go test exits 1 and vxtest exits 0.

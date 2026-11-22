# vxtest divergences

Every difference between `vxtest` and `go test ./...` that the conformance suite (`mise run conform`) accepts. A scenario commits its files to a fresh repository, applies its `.change/` files, and runs `vxtest -since HEAD ./...` and `go test ./...`, both with `-json -count=1`; the exit class and the set of failing packages must be equal. None is listed yet.


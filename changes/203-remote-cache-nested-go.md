---
section: Fixed
---

## en

- `vxtest --remote` hands the build cache to the test binaries too, so a `go build` or `go run` that a test starts reuses the shared outputs. Before, such a test compiled the standard library and its dependencies from scratch on a fresh machine: the `TestDeadcodeElimination` test of cobra took 17.9 s, now 0.85 s.

## pt-br

- `vxtest --remote` passa o cache de build também aos binários de teste, e um `go build` ou `go run` que um teste inicia reaproveita as saídas compartilhadas. Antes, esse teste compilava a biblioteca padrão e as dependências do zero numa máquina nova: o `TestDeadcodeElimination` do cobra levava 17,9 s e agora leva 0,85 s.

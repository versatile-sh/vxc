---
section: Fixed
---

## en

- `vxc migrate` and `vxlint migrate` no longer turn on `doc-comment` because a `staticcheck.conf` enables ST1000, ST1020, ST1021 or ST1022. `doc-comment` also reports long doc comments and every inline comment, which neither staticcheck nor golangci-lint runs; `staticcheck.conf` is reported as not migrated, keep running staticcheck. Closes a separate change.

## pt-br

- `vxc migrate` e `vxlint migrate` não ativam mais o `doc-comment` porque um `staticcheck.conf` ativa ST1000, ST1020, ST1021 ou ST1022. O `doc-comment` também reporta doc comments longos e todo comentário inline, o que nem o staticcheck nem o golangci-lint rodam; o `staticcheck.conf` aparece como não migrado, continue rodando o staticcheck. Closes a separate change.

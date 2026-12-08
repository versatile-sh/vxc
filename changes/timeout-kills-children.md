---
section: Fixed
---

## en

- A run that hits its timeout (exit status 4) now kills the golangci-lint and `go` children it started, with all their descendants, on macOS as on Linux: each child runs in its own process group and the timeout kills the group. Before, only Linux's parent-death signal stopped them, so on macOS they kept running after vxlint exited. The `go list` and golangci-lint calls that were not tied to vxlint at all are tied now.

## pt-br

- Uma execução que estoura o timeout (status de saída 4) agora mata os filhos golangci-lint e `go` que iniciou, com todos os descendentes, no macOS como no Linux: cada filho roda no próprio grupo de processos e o timeout mata o grupo. Antes, só o sinal de morte do pai do Linux os parava, então no macOS eles seguiam rodando depois que o vxlint saía. As chamadas de `go list` e de golangci-lint que não estavam ligadas ao vxlint agora estão.

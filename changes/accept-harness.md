---
section: Added
---

## en

- `accept/`: a local acceptance harness that runs golangci-lint 2.15.0 and vxc on pinned public repositories, from the same commit. vxc runs two ways: vxlint reading the `.golangci.yml`, and `vxc migrate` followed by vxlint and vxfmt. The findings and formatter results of both are normalized to one JSON shape, with JSON Schemas, and every difference gets a class. The tasks are `mise run accept`, `accept:one`, `accept:side` (the side chosen by `ACCEPT_SIDE`) and `accept:compare`. The first run, over ten repositories, is committed under `accept/results/`. Refs a separate change.

## pt-br

- `accept/`: um harness de aceitação local que roda o golangci-lint 2.15.0 e o vxc em repositórios públicos fixados, a partir do mesmo commit. O vxc roda de duas formas: o vxlint lendo o `.golangci.yml`, e o `vxc migrate` seguido do vxlint e do vxfmt. Os achados e os resultados de formatação dos dois são normalizados num só formato JSON, com JSON Schemas, e cada diferença recebe uma classe. As tarefas são `mise run accept`, `accept:one`, `accept:side` (o lado escolhido por `ACCEPT_SIDE`) e `accept:compare`. A primeira execução, em dez repositórios, está commitada em `accept/results/`. Refs a separate change.

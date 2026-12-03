---
section: Changed
---

## en

- `accept/known-differences.jsonl` lists the typecheck race of `ehang-io/nps` (`cmd/npc` against `gui/npc`) and `podman-container-tools/podman` (`libpod/driver` against `libpod/layers`) as known (`lint/DIVERGENCES.md`, `typecheck-package-race`), limited to the `typecheck` findings of those packages that vxlint alone reports: in 6 runs golangci-lint 2.15.0 printed `gui/npc` 3 times, `cmd/npc` once and both twice, and vxlint always prints its lowest-height packages. The vxc-migrate path of podman stays different: a vxc.yml cannot carry `run.modules-download-mode`, so vxlint reads `vendor/` there. Part of a separate change, fixes a separate change.

## pt-br

- `accept/known-differences.jsonl` passa a listar como conhecida a corrida de typecheck de `ehang-io/nps` (`cmd/npc` contra `gui/npc`) e de `podman-container-tools/podman` (`libpod/driver` contra `libpod/layers`) (`lint/DIVERGENCES.md`, `typecheck-package-race`), só para os achados de `typecheck` desses pacotes que apenas o vxlint reporta: em 6 execuções o golangci-lint 2.15.0 imprimiu `gui/npc` 3 vezes, `cmd/npc` uma e os dois duas, e o vxlint sempre imprime os pacotes de menor altura. O caminho vxc-migrate do podman continua diferente: um vxc.yml não carrega `run.modules-download-mode`, então ali o vxlint lê `vendor/`. Part of a separate change, fixes a separate change.

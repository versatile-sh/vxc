---
section: Fixed
---

## en

- A clone of the public repository builds `vxc`, `vxlint`, `vxfmt` and `vxtest` without access to private modules: `bench` has its own `bench/go.work` and is no longer part of the root workspace. The merge-check test selection, `mise run build:all`, `mise run module-sums` and `tools/release.sh` still cover `bench` through `tools/modules.sh`. Fixes #1197.

## pt-br

- Um clone do repositório público compila `vxc`, `vxlint`, `vxfmt` e `vxtest` sem acesso a módulos privados: o `bench` tem o próprio `bench/go.work` e deixou de fazer parte do workspace da raiz. A seleção de testes do merge-check, o `mise run build:all`, o `mise run module-sums` e o `tools/release.sh` continuam cobrindo o `bench` por meio de `tools/modules.sh`. Corrige #1197.

---
section: Fixed
---

## en

- The hosted `dupl` and `goconst` name the other copy of a duplicate relative to the directory `vxlint` was run from, as golangci-lint 2.15.0 does with every `run.relative-path-mode`: the typed engine took its own working directory, so a run from a subdirectory printed a path relative to the project root. The divergence `hosted-embedded-paths` is gone. Fixes a separate change.

## pt-br

- O `dupl` e o `goconst` hospedados nomeiam a outra cópia de uma duplicata relativa ao diretório de onde o `vxlint` foi executado, como o golangci-lint 2.15.0 faz com todo `run.relative-path-mode`: o motor tipado usava o próprio diretório de trabalho, então uma execução a partir de um subdiretório imprimia um caminho relativo à raiz do projeto. A divergência `hosted-embedded-paths` foi removida. Corrige a separate change.

---
section: Fixed
---

## en

- A version 1 `.golangci.yml` with `enable-all: true` runs `exhaustruct_v5`, read directly or through `vxc migrate`, as golangci-lint 2.15.0 does after `golangci-lint migrate` turns it into `default: all`. Its findings were missing, and on a line where it reports, golangci-lint's uniq-by-line keeps its finding over another linter's, so vxlint printed that other finding instead (29 `wsl_v5` lines on robertkrimen/otto). A version 1 file that names `exhaustruct_v5` still keeps it on golangci-lint. Refs a separate change.

## pt-br

- Um `.golangci.yml` de versão 1 com `enable-all: true` roda o `exhaustruct_v5`, lido direto ou via `vxc migrate`, como o golangci-lint 2.15.0 faz depois que o `golangci-lint migrate` o transforma em `default: all`. Os achados dele faltavam e, numa linha onde ele reporta, o uniq-by-line do golangci-lint mantém o achado dele no lugar do de outro linter, então o vxlint imprimia esse outro achado (29 linhas de `wsl_v5` em robertkrimen/otto). Um arquivo de versão 1 que nomeia o `exhaustruct_v5` continua com ele no golangci-lint. Refs a separate change.

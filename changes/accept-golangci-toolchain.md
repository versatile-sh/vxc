---
section: Fixed
---

## en

- `accept/`: the golangci-lint reference is now built from `github.com/golangci/golangci-lint/v2@v2.15.0` with the Go toolchain of the run, its module sum checked, instead of the release binary. That binary is built with go1.27.0, which cannot read the export data go1.27.3 writes, so revive's type-aware rules reported nothing. Each tool in the side outputs and in `summary.json` records the Go that built it, and the golangci-lint cache is kept per binary. `ACCEPT_GOLANGCI` still names another binary. Closes a separate change.

## pt-br

- `accept/`: a referência do golangci-lint agora é compilada a partir de `github.com/golangci/golangci-lint/v2@v2.15.0` com o toolchain Go da execução, com a soma do módulo conferida, em vez do binário da release. Esse binário é compilado com go1.27.0, que não lê os dados de exportação que o go1.27.3 escreve, e as regras do revive que dependem de tipos não reportavam nada. Cada ferramenta nas saídas dos lados e no `summary.json` registra o Go que a compilou, e o cache do golangci-lint fica separado por binário. O `ACCEPT_GOLANGCI` continua apontando outro binário. Closes a separate change.

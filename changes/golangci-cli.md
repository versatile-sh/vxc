---
section: Added
---

## en

- `vxlint` runs the command lines of a golangci-lint CI job unchanged: a leading `run` is accepted (`vxlint run ./...`), flags may come after the paths, several paths that form one tree are read as that tree, and `-c`, `--build-tags`, `-j`, `--concurrency`, `-n` and `-v` map to `-config`, `-tags`, `-workers`, `-new` and nothing. `run.concurrency` of a `.golangci.yml` read directly sets `-workers`. Any other golangci-lint flag (`--fix`, `-E`, `--output.json.path`, ...) stops with one line and exit 2 instead of the whole usage text. `vxlint run` now lints the current folder; a folder named `run` is linted with `vxlint ./run`. The table of every common command line is in docs/configuration.md, "Coming from golangci-lint".

## pt-br

- O `vxlint` roda sem mudanças as linhas de comando de um job de CI do golangci-lint: um `run` no início é aceito (`vxlint run ./...`), as flags podem vir depois dos caminhos, vários caminhos que formam uma árvore são lidos como essa árvore, e `-c`, `--build-tags`, `-j`, `--concurrency`, `-n` e `-v` equivalem a `-config`, `-tags`, `-workers`, `-new` e nada. O `run.concurrency` de um `.golangci.yml` lido diretamente define o `-workers`. Qualquer outra flag do golangci-lint (`--fix`, `-E`, `--output.json.path`, ...) para com uma linha e exit 2 em vez do texto de uso inteiro. `vxlint run` agora analisa a pasta atual; uma pasta chamada `run` é analisada com `vxlint ./run`. A tabela de cada linha de comando comum está em docs/configuration.md, "Coming from golangci-lint".

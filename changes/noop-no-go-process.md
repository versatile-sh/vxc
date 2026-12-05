---
section: Changed
---

## en

- A `vxlint` run over a tree where nothing changed starts no `go` process: the `go list -deps -test` of the compile check, the `go list -compiled` of cgo packages, the `go list -export` that checks risky packages, and `go env` are answered from the cache while nothing they read changed (the environment and toolchain, `go.mod`, `go.sum`, `go.work`, `vendor/modules.txt`, the arguments, and the names and Go headers of the module files, or every byte for the commands that compile). gocritic no longer runs `go env` to validate its settings. No-edit run, median of nine on four cores: go-ethereum 0.90 s to 0.38 s, moby 2.58 s to 1.50 s, ollama 1.87 s to 0.71 s, rclone 3.44 s to 1.19 s (golangci-lint 2.15.0: 0.91 s, 3.14 s, 2.11 s, 3.32 s), with the same output and no higher peak memory.

## pt-br

- Uma execução do `vxlint` sobre uma árvore sem nenhuma mudança não inicia nenhum processo `go`: o `go list -deps -test` da checagem de compilação, o `go list -compiled` dos pacotes cgo, o `go list -export` que checa os pacotes de risco e o `go env` são respondidos pelo cache enquanto nada do que leem mudou (o ambiente e o toolchain, `go.mod`, `go.sum`, `go.work`, `vendor/modules.txt`, os argumentos e os nomes e cabeçalhos Go dos arquivos dos módulos, ou cada byte para os comandos que compilam). O gocritic não roda mais `go env` para validar suas configurações. Execução sem edição, mediana de nove em quatro núcleos: go-ethereum de 0,90 s para 0,38 s, moby de 2,58 s para 1,50 s, ollama de 1,87 s para 0,71 s, rclone de 3,44 s para 1,19 s (golangci-lint 2.15.0: 0,91 s, 3,14 s, 2,11 s, 3,32 s), com a mesma saída e sem pico de memória maior.

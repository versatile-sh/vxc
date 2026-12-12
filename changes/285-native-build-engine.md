---
section: Changed
---

## en

- `vxtest -build native` builds packages in one batch per module: one `go env` and one `go list -test -export -deps` answer for every package of the run, the test binaries built in parallel up to `-procs` (go test's `-p`, else the CPU count), and compiled test variants kept by content in `<cache>/obj`. It also builds packages with assembly, cgo and `//go:embed` files natively. Packages under `-race`, `-tags`, `GOFLAGS`, cover, fuzz and profile flags still use `go test -c`. The default stays `go`.

## pt-br

- `vxtest -build native` compila os pacotes em um lote por módulo: um `go env` e uma resposta de `go list -test -export -deps` para todos os pacotes da execução, os binários de teste compilados em paralelo até `-procs` (o `-p` do go test, senão o número de CPUs), e as variantes de teste compiladas guardadas por conteúdo em `<cache>/obj`. Também compila nativamente pacotes com assembly, cgo e arquivos `//go:embed`. Pacotes sob `-race`, `-tags`, `GOFLAGS` e as flags de cover, fuzz e perfil continuam no `go test -c`. O padrão continua `go`.

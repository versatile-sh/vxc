---
section: Changed
---

## en

- `vxtest -build native` now runs the vet of go test itself, with the same analyzers (`-vet` and `GOFLAGS` decide them), the facts of every dependency kept in `<cache>/vet` (`VXTEST_VET_CACHE` moves it), and no `go vet` or `go test` process. A package that vet flags, a cgo package and a package whose test imports one that imports it still use `go test -c`, so go prints the failure. The per-package `-gcflags` and `-asmflags` arguments are refused above 150 KB, and a command-line `-race=false` or `-trimpath=false` now wins over the same flag in `GOFLAGS` for `go list`.

## pt-br

- `vxtest -build native` agora roda o vet do go test por conta própria, com os mesmos analisadores (`-vet` e `GOFLAGS` decidem quais), os fatos de cada dependência guardados em `<cache>/vet` (`VXTEST_VET_CACHE` muda o lugar), e sem processo `go vet` nem `go test`. Um pacote que o vet reprova, um pacote cgo e um pacote cujo teste importa outro que o importa continuam no `go test -c`, que imprime a falha. Os argumentos `-gcflags` e `-asmflags` por pacote são recusados acima de 150 KB, e um `-race=false` ou `-trimpath=false` na linha de comando agora vence a mesma flag do `GOFLAGS` no `go list`.

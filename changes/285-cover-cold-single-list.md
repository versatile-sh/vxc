---
section: Fixed
---

## en

- A cold `-cover` or `-fuzz` run with `-build native` no longer runs two `go list -compiled` processes at once. Both ran cgo and the C compiler for the same dependencies (`runtime/cgo`, `net`) because neither could see the other's cache entries yet; on cobra this was 69 gcc runs against 33 for `go test`, now 41.

## pt-br

- Uma execução a frio com `-cover` ou `-fuzz` e `-build native` não roda mais dois processos `go list -compiled` ao mesmo tempo. Os dois executavam o cgo e o compilador C para as mesmas dependências (`runtime/cgo`, `net`) porque nenhum enxergava ainda as entradas de cache do outro; no cobra eram 69 execuções do gcc contra 33 do `go test`, agora são 41.

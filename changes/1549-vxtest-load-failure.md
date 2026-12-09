---
section: Changed
---

## en

- When vxtest's package loader cannot take the patterns (a wildcard inside a pattern, `all`, `std`, `cmd`) or the module does not load, vxtest no longer runs `go test`: it asks `go list -e` for the matching import paths and loads those itself, and when `go list` fails it prints go's error and exits 1 as `go test` does (`no packages to test` when nothing matches). Refs #1549, #1537.

## pt-br

- Quando o carregador de pacotes do vxtest não aceita os padrões (um curinga no meio do padrão, `all`, `std`, `cmd`) ou o módulo não carrega, o vxtest não roda mais o `go test`: pede ao `go list -e` os import paths que casam e os carrega por conta própria; quando o `go list` falha, imprime o erro do go e sai com 1, como o `go test` (`no packages to test` quando nada casa). Refs #1549, #1537.

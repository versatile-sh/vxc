---
section: Changed
---

## en

- `vxtest` now builds test binaries natively by default (`-build native`): it writes the test main and runs `go tool compile` and `go tool link` itself instead of `go test -c`. `-build go` keeps the old path. A package the native build cannot handle yet still falls back to `go test -c` for that package only, and so do a compile-only `-c` run and a go test flag the result cache does not support. Each such spawn now carries its reason inside vxtest, and the test suite fails on any reason not on an explicit allowlist, so each later step can delete its entries until no `go test` is left. Refs #1557, #1537.

## pt-br

- O `vxtest` agora compila os binários de teste no modo nativo por padrão (`-build native`): ele escreve o main de teste e roda `go tool compile` e `go tool link` por conta própria, em vez do `go test -c`. O `-build go` mantém o caminho antigo. Um pacote que o build nativo ainda não sabe compilar continua indo para o `go test -c`, só esse pacote, e o mesmo vale para uma execução `-c` só de compilação e para uma flag do go test que o cache de resultados não suporta. Cada uma dessas chamadas agora leva o seu motivo dentro do vxtest, e a suíte de testes falha com qualquer motivo fora de uma lista explícita, para que cada próximo passo apague as suas entradas até não sobrar nenhum `go test`. Refs #1557, #1537.

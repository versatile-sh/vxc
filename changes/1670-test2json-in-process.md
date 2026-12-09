---
section: Changed
---

## en

- vxtest converts the output of each test binary to JSON events in its own process, with its own converter that writes the same bytes as `go tool test2json`, instead of starting one `test2json` process per package; with a Go release other than 1.27 it keeps the `test2json` process.

## pt-br

- O vxtest converte a saída de cada binário de teste em eventos JSON no próprio processo, com um conversor próprio que escreve os mesmos bytes do `go tool test2json`, em vez de iniciar um processo `test2json` por pacote; com uma versão do Go diferente da 1.27 ele mantém o processo `test2json`.

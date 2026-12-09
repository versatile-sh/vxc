---
section: Changed
---

## en

- The native test build (`-build native`) runs at most `-p` package builds at once, as `go test -c` does, instead of one per core regardless of `-p`. It starts compiling as soon as the dependencies are listed and waits for the GODEBUG defaults only at link. Refs #1563, #1537.

## pt-br

- O build nativo de teste (`-build native`) roda no máximo `-p` builds de pacote ao mesmo tempo, como o `go test -c`, em vez de um por núcleo independentemente do `-p`. Ele começa a compilar assim que as dependências são listadas e só espera os padrões de GODEBUG na hora do link. Refs #1563, #1537.

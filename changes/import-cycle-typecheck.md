---
section: Fixed
---

## en

- An import cycle is a `typecheck` finding at line 1 of the first file of the package that closes it (`a/a.go:1: : import cycle not allowed: import stack: [...]`) with exit 1, as golangci-lint 2.15.0 reports it, instead of nothing on standard output and exit 2. Refs a separate change.

## pt-br

- Um ciclo de importação é um achado `typecheck` na linha 1 do primeiro arquivo do pacote que o fecha (`a/a.go:1: : import cycle not allowed: import stack: [...]`), com código 1, como o golangci-lint 2.15.0 reporta, em vez de nada na saída padrão e código 2. Refs a separate change.

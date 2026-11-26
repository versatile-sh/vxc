---
section: Fixed
---

## en

- `intrange` no longer reports a `for` loop in a module whose `go` directive is below 1.22, where a range over an integer does not compile; golangci-lint already disables the linter there. Fixes a separate change.

## pt-br

- `intrange` deixou de apontar um laço `for` em módulos com diretiva `go` abaixo de 1.22, onde o range sobre inteiro não compila; o golangci-lint já desativa o linter nesses casos. Corrige a separate change.

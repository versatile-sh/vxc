---
section: Fixed
---

## en

- With `-build scheduled` and an empty `GOCACHE`, a test that starts `go`, such as one that uses `golang.org/x/tools/go/packages`, no longer waits while that command compiles the C parts of the standard library: `go` compiles them once, before the tests.

## pt-br

- Com `-build scheduled` e `GOCACHE` vazio, um teste que inicia o `go`, como um que usa `golang.org/x/tools/go/packages`, não espera mais esse comando compilar as partes em C da biblioteca padrão: o `go` as compila uma vez, antes dos testes.

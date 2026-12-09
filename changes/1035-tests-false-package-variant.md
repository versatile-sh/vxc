---
section: Fixed
---

## en

- With `run.tests: false`, or an `exclude` entry of `**/*_test.go` or `*_test.go`, the typed tier checks each package without its test files, as golangci-lint does, instead of checking the test variant and dropping the findings in test files. A finding of a whole-package analyzer in a non-test file no longer depends on the tests: gosec G602 no longer reports `cp[i]` inside `for i := range cp` because a test calls the method on a one-element slice literal.

## pt-br

- Com `run.tests: false`, ou uma entrada `**/*_test.go` ou `*_test.go` em `exclude`, a camada tipada verifica cada pacote sem os arquivos de teste, como o golangci-lint faz, em vez de verificar a variante de teste e descartar os achados em arquivos de teste. Um achado de um analisador que olha o pacote inteiro num arquivo que não é de teste não depende mais dos testes: o gosec G602 não reporta mais `cp[i]` dentro de `for i := range cp` porque um teste chama o método numa slice literal de um elemento.

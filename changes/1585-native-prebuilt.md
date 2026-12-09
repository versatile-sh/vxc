---
section: Changed
---

## en

- The native test build (`-build native`) links the test variant, the external test and the test main that `go list -test -export` builds, under go's own build-cache keys, instead of compiling them itself; a first run after `go test` or with a restored `GOCACHE` compiles nothing. It still compiles when go reports an error for one of them, and for coverage and fuzzing. Refs #1585, #1537.

## pt-br

- O build nativo de teste (`-build native`) liga a variante de teste, o teste externo e o test main que o `go list -test -export` constrói, com as chaves do próprio cache de build do go, em vez de compilá-los; uma primeira execução depois do `go test` ou com o `GOCACHE` restaurado não compila nada. Ele ainda compila quando o go reporta erro em um deles, e para cobertura e fuzzing. Refs #1585, #1537.

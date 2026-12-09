---
section: Changed
---

## en

- The native test build (`-build native`) links a package with only external tests (`p_test`) against the archive `go list -export` already built, as `go test` does, instead of compiling it again; a dependency of the external test that imports the package no longer sends it back to `go test -c`. Refs #1579, #1537.

## pt-br

- O build nativo de teste (`-build native`) liga um pacote que só tem testes externos (`p_test`) contra o arquivo que o `go list -export` já construiu, como o `go test` faz, em vez de compilá-lo de novo; uma dependência do teste externo que importa o pacote não o devolve mais ao `go test -c`. Refs #1579, #1537.

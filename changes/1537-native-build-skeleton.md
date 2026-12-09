---
section: Added
---

## en

- `vxtest -build native` builds pure-Go test binaries itself: it generates the test main and compiles and links with `go tool compile` and `go tool link` instead of `go test -c`. Packages it cannot build yet (assembly, cgo, embed, build flags such as `-race`, `-tags` or `-cover`, `GOFLAGS`, a dependency that imports the tested package) still use `go test -c`. The default stays `go`.

## pt-br

- `vxtest -build native` compila por conta própria os binários de teste em Go puro: gera o main de teste e compila e liga com `go tool compile` e `go tool link` em vez de `go test -c`. Pacotes que ainda não consegue compilar (assembly, cgo, embed, flags de build como `-race`, `-tags` ou `-cover`, `GOFLAGS`, uma dependência que importa o pacote testado) continuam com `go test -c`. O padrão continua `go`.

---
section: Fixed
---

## en

- The typed analyzers see the Go version of each file as golangci-lint 2.15.0 does. The standard library and a package outside any module are checked at go1.27.0, the Go that builds the golangci-lint 2.15.0 binaries, instead of the version of the local toolchain, so govet `inline` names the same version in "declared using". Under `GOFLAGS=-mod=mod` the main module's `go` line is raised to the highest `go` line of its requirements, as the go command writes it to go.mod, so a module at `go 1.23` that requires a `go 1.23.0` module is checked as go1.23.0.
- A standard library package with cgo files (net, os/user) is now run through the cgo preprocessor the first time the typed engine checks it, so its facts are no longer lost to type errors: staticcheck SA1019 reports `net.Dialer.DualStack` and the other deprecated fields of `net`. A package the preprocessor cannot handle (no C compiler) is checked as before and left out of the cache.

## pt-br

- Os analisadores tipados enxergam a versão de Go de cada arquivo como o golangci-lint 2.15.0. A biblioteca padrão e um pacote fora de qualquer módulo são verificados em go1.27.0, o Go que compila os binários do golangci-lint 2.15.0, em vez da versão do toolchain local, então o `inline` do govet cita a mesma versão em "declared using". Com `GOFLAGS=-mod=mod`, a linha `go` do módulo principal sobe para a maior linha `go` dos seus requisitos, como o comando go a grava no go.mod, então um módulo em `go 1.23` que requer um módulo `go 1.23.0` é verificado como go1.23.0.
- Um pacote da biblioteca padrão com arquivos cgo (net, os/user) agora passa pelo pré-processador cgo na primeira vez que o motor tipado o verifica, então seus fatos não se perdem mais em erros de tipo: o SA1019 do staticcheck reporta `net.Dialer.DualStack` e os outros campos obsoletos de `net`. Um pacote que o pré-processador não consegue tratar (sem compilador C) é verificado como antes e fica fora do cache.

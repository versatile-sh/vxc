---
section: Fixed
---

## en

- A golangci-lint config read directly applies `run.modules-download-mode` (`mod`, `readonly`, `vendor`): the `go` commands that list and load the packages of the typed engine, the peer export and the compiled-file check run with that `-mod`, as golangci-lint passes it to `go list`. `mod` and `readonly` load dependencies from the module cache, where the `vendor/` folder used to win whenever it existed, so the `could not import` findings named the vendored copies. `vxc migrate` reports the key as partial, since a `vxc.yml` cannot carry it: export `GOFLAGS=-mod=<mode>` there. A package load that the `go` command rejects (a `-mod=mod` inside a go.work, an inconsistent vendor folder) now ends with golangci-lint's `context loading failed` line and exit 3, as golangci-lint does. A `GOFLAGS` that the `go` command rejects (a value with a space, an unknown flag) ends the same way.

## pt-br

- Um `.golangci.yml` lido diretamente aplica `run.modules-download-mode` (`mod`, `readonly`, `vendor`): os comandos `go` que listam e carregam os pacotes do motor tipado, da exportação dos pares e da verificação de arquivos compilados rodam com esse `-mod`, como o golangci-lint o passa ao `go list`. `mod` e `readonly` carregam as dependências do cache de módulos, em vez de a pasta `vendor/` vencer sempre que existia, então os achados `could not import` apontavam para as cópias vendorizadas. `vxc migrate` informa a chave como parcial, já que um `vxc.yml` não a comporta: exporte `GOFLAGS=-mod=<modo>` nele. Uma carga de pacotes que o comando `go` recusa (um `-mod=mod` dentro de go.work, uma pasta `vendor/` inconsistente) agora termina com a linha `context loading failed` do golangci-lint e saída 3, como o golangci-lint faz. Um `GOFLAGS` que o comando `go` recusa (valor com espaço, flag desconhecida) termina do mesmo jeito.

---
section: Fixed
---

## en

- A version 1 `.golangci.yml` selects its linters and formatters exactly as `golangci-lint migrate` 2.15.0 writes them, read directly, through `vxc migrate` or by vxfmt. `presets` turns on the linters of each preset and `fast: true` drops the slow ones nothing names (both used to turn every linter on); under `disable-all` the `disable` list is ignored; under `enable-all` an `enable` entry only takes a slow linter back from `fast`; the old names `gas`, `goerr113`, `gomnd`, `logrlint`, `megacheck`, `vet` and `vetshadow` select their linter in `enable` and in `disable`; a removed linter such as `tenv` or `golint` is dropped instead of being sent to golangci-lint; names match exactly, case included. `staticcheck` runs whenever the migrated file leaves it on: `disable: [staticcheck]` now stops the gosimple checks too, and a file that enables only `gosimple` or `stylecheck` also runs the SA checks. Settings under `gomnd` or `tenv`, which the migration drops, are reported as a note. Refs a separate change.

## pt-br

- Um `.golangci.yml` de versão 1 seleciona linters e formatadores exatamente como o `golangci-lint migrate` 2.15.0 escreve, lido direto, via `vxc migrate` ou pelo vxfmt. `presets` liga os linters de cada preset e `fast: true` tira os lentos que ninguém nomeia (os dois ligavam todos os linters); com `disable-all` a lista `disable` é ignorada; com `enable-all` uma entrada de `enable` só devolve um linter lento tirado pelo `fast`; os nomes antigos `gas`, `goerr113`, `gomnd`, `logrlint`, `megacheck`, `vet` e `vetshadow` selecionam o linter deles em `enable` e em `disable`; um linter removido, como `tenv` ou `golint`, é descartado em vez de ir para o golangci-lint; os nomes casam exatamente, inclusive maiúsculas e minúsculas. O `staticcheck` roda sempre que o arquivo migrado o deixa ligado: `disable: [staticcheck]` agora também para as checagens do gosimple, e um arquivo que liga só `gosimple` ou `stylecheck` roda também as checagens SA. Ajustes em `gomnd` ou `tenv`, que a migração descarta, viram uma nota. Refs a separate change.

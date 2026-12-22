---
section: Changed
---

## en

- A first run of vxlint with typed linters does less work: dependencies export only the `modernize` fact that importers read, and `exhaustive`, `errorlint`, `findcall`, `gochecksumtype`, `printf`, `S1029`, `SA5012` and `SA6003` rule out what they need not check before they build anything. `modernize` no longer stops on a `sort.Slice` function whose body is a bare `return`, and a dependency nested deeper than the 1,000 scopes Go resolves no longer fails the packages that import it. Closes #850.

## pt-br

- A primeira execução do vxlint com linters que usam tipos faz menos trabalho: as dependências exportam só o fato do `modernize` que quem importa lê, e `exhaustive`, `errorlint`, `findcall`, `gochecksumtype`, `printf`, `S1029`, `SA5012` e `SA6003` descartam o que não precisam conferir antes de montar qualquer coisa. O `modernize` não para mais numa função de `sort.Slice` cujo corpo é só um `return`, e uma dependência com mais que os 1.000 escopos aninhados que o Go resolve não faz mais falhar os pacotes que a importam. Fecha #850.

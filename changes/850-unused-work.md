---
section: Changed
---

## en

- A first run of vxlint with typed linters does less work: dependencies export only the `modernize` fact that importers read, and `exhaustive`, `errorlint`, `findcall`, `gochecksumtype`, `printf`, `S1029`, `SA5012` and `SA6003` rule out what they need not check before they build anything. Closes #850.

## pt-br

- A primeira execução do vxlint com linters que usam tipos faz menos trabalho: as dependências exportam só o fato do `modernize` que quem importa lê, e `exhaustive`, `errorlint`, `findcall`, `gochecksumtype`, `printf`, `S1029`, `SA5012` e `SA6003` descartam o que não precisam conferir antes de montar qualquer coisa. Fecha #850.

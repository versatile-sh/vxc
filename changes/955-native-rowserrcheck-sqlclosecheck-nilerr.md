---
section: Changed
---

## en

- `rowserrcheck`, `sqlclosecheck` and `nilerr` run as vxc code: the analyzers of `golangci/rowserrcheck`, `ryanrolds/sqlclosecheck` (the defer-only mode golangci-lint runs) and `gostaticanalysis/nilerr`, ported as they are onto the SSA that the typed engine builds once and shares. Findings are unchanged, proven by comparing each port with the hosted analyzer on the test data of the upstream projects and on extra cases, with and without `rowserrcheck` `packages`. `-typed-off native:rowserrcheck`, `-typed-off native:sqlclosecheck` and `-typed-off native:nilerr` run the hosted analyzers again.

## pt-br

- `rowserrcheck`, `sqlclosecheck` e `nilerr` passam a rodar como código do vxc: os analisadores de `golangci/rowserrcheck`, `ryanrolds/sqlclosecheck` (o modo defer-only que o golangci-lint roda) e `gostaticanalysis/nilerr`, portados como estão sobre o SSA que o motor tipado constrói uma vez e compartilha. Os achados não mudam, provado ao comparar cada port com o analisador hospedado nos dados de teste dos projetos upstream e em casos extras, com e sem `packages` do `rowserrcheck`. `-typed-off native:rowserrcheck`, `-typed-off native:sqlclosecheck` e `-typed-off native:nilerr` voltam a rodar os analisadores hospedados.

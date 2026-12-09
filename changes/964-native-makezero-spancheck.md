---
section: Changed
---

## en

- `makezero` and `spancheck` run as vxc code: the analyzers of `ashanbrown/makezero` and `jjti/go-spancheck`, ported as they are, with every golangci-lint setting (`always`; `checks`, `ignore-check-signatures` and `extra-start-span-signatures`). Findings are unchanged, proven by comparing each port with the hosted analyzer on the test data of the upstream projects and on extra cases, under each setting. `-typed-off native:makezero` and `-typed-off native:spancheck` run the hosted analyzers again.

## pt-br

- `makezero` e `spancheck` passam a rodar como código do vxc: os analisadores de `ashanbrown/makezero` e `jjti/go-spancheck`, portados como estão, com todas as configurações do golangci-lint (`always`; `checks`, `ignore-check-signatures` e `extra-start-span-signatures`). Os achados não mudam, provado ao comparar cada port com o analisador hospedado nos dados de teste dos projetos upstream e em casos extras, sob cada configuração. `-typed-off native:makezero` e `-typed-off native:spancheck` voltam a rodar os analisadores hospedados.

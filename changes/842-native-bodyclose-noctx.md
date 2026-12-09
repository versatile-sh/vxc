---
section: Changed
---

## en

- `bodyclose` and `noctx` run as vxc code: the analyzers of `timakin/bodyclose` and `sonatard/noctx`, ported as they are onto the SSA that the typed engine builds once and shares. Findings are unchanged, proven by comparing each port with the hosted analyzer on the test data of the upstream projects and on extra cases, with `check-consumption` on and off. `bodyclose` now reads its `check-consumption` setting per run, so one configuration no longer leaks into another in the same process. `-typed-off native:bodyclose` and `-typed-off native:noctx` run the hosted analyzers again.

## pt-br

- `bodyclose` e `noctx` passam a rodar como código do vxc: os analisadores de `timakin/bodyclose` e `sonatard/noctx`, portados como estão sobre o SSA que o motor tipado constrói uma vez e compartilha. Os achados não mudam, provado ao comparar cada port com o analisador hospedado nos dados de teste dos projetos upstream e em casos extras, com `check-consumption` ligado e desligado. O `bodyclose` agora lê a configuração `check-consumption` a cada execução, então uma configuração não vaza para outra no mesmo processo. `-typed-off native:bodyclose` e `-typed-off native:noctx` voltam a rodar os analisadores hospedados.

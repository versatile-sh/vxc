---
section: Changed
---

## en

- The start-up budget test of `vxtest` keeps counting every package init, standard library included, and now takes the smallest of five runs, so the allocations that vary between runs no longer move it; the budget is the smallest count of main plus 6.

## pt-br

- O teste de orçamento de partida do `vxtest` continua contando o init de todo pacote, biblioteca padrão incluída, e agora usa o menor de cinco runs, então as alocações que variam entre execuções não o movem; o orçamento é a menor contagem do main mais 6.

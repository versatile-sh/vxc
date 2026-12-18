---
section: Fixed
---

## en

- `vxaudit -prune` calls a smaller suite proven only when the machine was fast enough to tell. A mutant that the kept tests do not kill counted as killed when their run took longer than the limit, so on a busy machine a test that is needed could be listed as removable. A timeout counts now only when the same tests are fast without the mutant, and a suite with mutants that could not be judged is never proven.

## pt-br

- O `vxaudit -prune` só chama uma suíte menor de provada quando a máquina estava rápida o bastante para dizer isso. Um mutante que os testes mantidos não matam contava como morto quando a rodada deles passava do limite; numa máquina ocupada, um teste necessário podia aparecer como removível. Agora um timeout só vale quando os mesmos testes são rápidos sem o mutante, e uma suíte com mutantes que não puderam ser julgados nunca é dada como provada.

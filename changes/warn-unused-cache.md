---
section: Fixed
---

## en

- `linters.exclusions.warn-unused: true` no longer turns off the typed cache, so a hot rerun replays the typed findings instead of analysing every package again; the unused-exclusion warnings are the same as on a cold run. Fixes a separate change.

## pt-br

- `linters.exclusions.warn-unused: true` não desliga mais o cache tipado, então uma nova execução a quente reaproveita os achados tipados em vez de analisar todos os pacotes de novo; os avisos de exclusões sem uso são os mesmos de uma execução a frio. Fixes a separate change.

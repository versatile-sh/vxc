---
section: Changed
---

## en

- `zerologlint` runs as vxc code: the analyzer of `ykadowak/zerologlint` v0.1.5, ported without its module graph, so a config that enables it no longer starts a nested `golangci-lint run`. Findings are byte-identical to golangci-lint 2.15.0 with `max-same-issues: 0`. SSA is built only for packages that use a zerolog event, and findings come out sorted by position, so the default `max-same-issues` cap keeps the same three every run where golangci-lint's choice changes between runs (#849).

## pt-br

- O `zerologlint` passa a rodar como código do vxc: o analisador de `ykadowak/zerologlint` v0.1.5, portado sem o grafo de módulos dele, então uma configuração que o habilita não inicia mais um `golangci-lint run` aninhado. Os achados são idênticos byte a byte aos do golangci-lint 2.15.0 com `max-same-issues: 0`. O SSA só é construído para pacotes que usam um evento do zerolog, e os achados saem ordenados por posição, então o limite padrão de `max-same-issues` mantém os mesmos três em toda execução, onde a escolha do golangci-lint muda de uma execução para outra (#849).

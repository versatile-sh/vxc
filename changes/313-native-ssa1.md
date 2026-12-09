---
section: Changed
---

## en

- `tparallel` and `loggercheck` run on the ports of vxc instead of the hosted analyzers (`lint/typed/native/tparallel`, from github.com/moricho/tparallel v0.3.2, and `lint/typed/native/loggercheck`, from github.com/timonwong/loggercheck v0.13.0, both MIT; see NOTICE). `tparallel` reads the SSA input vxc already builds; `loggercheck` keeps its own lazily built SSA, because its nil index uses a fixed set of no-return functions. Findings, messages and positions are the same, with its settings (`kitlog`, `klog`, `logr`, `slog`, `zap`, `require-string-key`, `no-printf-like` and `rules`). `-typed-off native:tparallel` and `-typed-off native:loggercheck` run the hosted analyzers.

## pt-br

- `tparallel` e `loggercheck` rodam nos ports do vxc em vez dos analisadores hospedados (`lint/typed/native/tparallel`, de github.com/moricho/tparallel v0.3.2, e `lint/typed/native/loggercheck`, de github.com/timonwong/loggercheck v0.13.0, ambos MIT; veja NOTICE). O `tparallel` lê a entrada SSA que o vxc já constrói; o `loggercheck` mantém o próprio SSA, construído sob demanda, porque o seu índice de nil usa um conjunto fixo de funções que não retornam. Achados, mensagens e posições são os mesmos, com as suas configurações (`kitlog`, `klog`, `logr`, `slog`, `zap`, `require-string-key`, `no-printf-like` e `rules`). `-typed-off native:tparallel` e `-typed-off native:loggercheck` rodam os analisadores hospedados.

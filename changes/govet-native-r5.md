---
section: Changed
---

## en

- Five more `govet` passes run on vxc's own ports instead of the hosted analyzers: `atomicalign`, `fieldalignment`, `loopclosure`, `stdversion` and `unreachable` (`lint/typed/native/<pass>`, from golang.org/x/tools v0.53.0, BSD 3-Clause; see NOTICE). The ports get the same `types.Sizes` for the target GOARCH and the same file and module Go versions as the hosted passes. Findings, messages, positions and suggested fixes are the same: the differential oracle compares both on the upstream test data of each pass, for amd64 and 386 and for the Go versions each pass depends on, and finds no difference. `-typed-off native:<pass>` runs the hosted analyzer.

## pt-br

- Mais cinco passos do `govet` rodam em ports próprios do vxc em vez dos analisadores hospedados: `atomicalign`, `fieldalignment`, `loopclosure`, `stdversion` e `unreachable` (`lint/typed/native/<passo>`, do golang.org/x/tools v0.53.0, BSD 3-Clause; veja NOTICE). Os ports recebem os mesmos `types.Sizes` do GOARCH alvo e as mesmas versões de Go de arquivo e de módulo que os passos hospedados. Achados, mensagens, posições e correções sugeridas são os mesmos: o oráculo diferencial compara os dois nos dados de teste do upstream de cada passo, para amd64 e 386 e para as versões de Go de que cada passo depende, e não encontra diferença. `-typed-off native:<passo>` roda o analisador hospedado.

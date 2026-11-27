---
section: Changed
---

## en

- Nine more `govet` passes run on vxc's own ports instead of the hosted analyzers: `composites`, `httpresponse`, `ifaceassert`, `reflectvaluecompare`, `shadow`, `sigchanyzer`, `stdmethods`, `structtag` and `unusedresult` (`lint/typed/native/<pass>`, from golang.org/x/tools v0.53.0, BSD 3-Clause; see NOTICE). The `govet` settings of `composites` (`whitelist`), `shadow` (`strict`) and `unusedresult` (`funcs`, `stringmethods`) configure the port as they configure the hosted pass. Findings, messages, positions and suggested fixes are the same: the differential oracle compares both on the upstream test data of each pass, and on each of those settings, and finds no difference. `-typed-off native:<pass>` runs the hosted analyzer.

## pt-br

- Mais nove passos do `govet` rodam em ports próprios do vxc em vez dos analisadores hospedados: `composites`, `httpresponse`, `ifaceassert`, `reflectvaluecompare`, `shadow`, `sigchanyzer`, `stdmethods`, `structtag` e `unusedresult` (`lint/typed/native/<passo>`, do golang.org/x/tools v0.53.0, BSD 3-Clause; veja NOTICE). As configurações do `govet` para `composites` (`whitelist`), `shadow` (`strict`) e `unusedresult` (`funcs`, `stringmethods`) configuram o port como configuram o passo hospedado. Achados, mensagens, posições e correções sugeridas são os mesmos: o oráculo diferencial compara os dois nos dados de teste do upstream de cada passo, e em cada uma dessas configurações, e não encontra diferença. `-typed-off native:<passo>` roda o analisador hospedado.

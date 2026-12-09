---
section: Changed
---

## en

- Seven more `govet` passes run on vxc's own ports instead of the hosted analyzers: `errorsas`, `hostport`, `httpmux`, `slog`, `testinggoroutine`, `tests` and `waitgroup` (`lint/typed/native/<pass>`, from golang.org/x/tools v0.53.0, BSD 3-Clause; see NOTICE). The `govet` setting `subtest` of `testinggoroutine` configures the port as it configures the hosted pass. Findings, messages, positions and suggested fixes are the same: the differential oracle compares both on the upstream test data of each pass, and on that setting, and finds no difference. `-typed-off native:<pass>` runs the hosted analyzer.

## pt-br

- Mais sete passos do `govet` rodam em ports próprios do vxc em vez dos analisadores hospedados: `errorsas`, `hostport`, `httpmux`, `slog`, `testinggoroutine`, `tests` e `waitgroup` (`lint/typed/native/<passo>`, do golang.org/x/tools v0.53.0, BSD 3-Clause; veja NOTICE). A configuração `subtest` do `govet` para `testinggoroutine` configura o port como configura o passo hospedado. Achados, mensagens, posições e correções sugeridas são os mesmos: o oráculo diferencial compara os dois nos dados de teste do upstream de cada passo, e nessa configuração, e não encontra diferença. `-typed-off native:<passo>` roda o analisador hospedado.

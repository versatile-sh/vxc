---
section: Changed
---

## en

- Twelve `govet` passes run on vxc's own ports instead of the hosted analyzers: `appends`, `assign`, `atomic`, `bools`, `deepequalerrors`, `defers`, `nilfunc`, `shift`, `sortslice`, `stringintconv`, `timeformat` and `unmarshal` (`lint/typed/native/<pass>`, from golang.org/x/tools v0.53.0, BSD 3-Clause; see NOTICE). Each is the upstream code with the import paths pointed at vxc's copies of the x/tools internals, and a test compares every file with its upstream. Findings, messages, positions and suggested fixes are the same: the differential oracle compares both on the upstream test data of each pass and finds no difference. These passes cost about what loading the types costs, so the run time does not change. `-typed-off native:<pass>` runs the hosted analyzer.

## pt-br

- Doze passos do `govet` rodam em ports próprios do vxc em vez dos analisadores hospedados: `appends`, `assign`, `atomic`, `bools`, `deepequalerrors`, `defers`, `nilfunc`, `shift`, `sortslice`, `stringintconv`, `timeformat` e `unmarshal` (`lint/typed/native/<passo>`, do golang.org/x/tools v0.53.0, BSD 3-Clause; veja NOTICE). Cada um é o código do upstream com os caminhos de import apontando para as cópias do vxc dos internos do x/tools, e um teste compara cada arquivo com o seu upstream. Achados, mensagens, posições e correções sugeridas são os mesmos: o oráculo diferencial compara os dois nos dados de teste do upstream de cada passo e não encontra diferença. Esses passos custam o que custa carregar os tipos, então o tempo da execução não muda. `-typed-off native:<passo>` roda o analisador hospedado.

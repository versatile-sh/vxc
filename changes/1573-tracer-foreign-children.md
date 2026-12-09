---
section: Fixed
---

## en

- A test run whose reads vxtest traces (to key its cached result) no longer reaps processes it did not start. Before, a package that finished while another was traced could fail with `waitid: no child processes` and exit 1 where `go test` passes, most often under `-race`. Refs #1573, #1537.

## pt-br

- Uma execução de teste cujas leituras o vxtest rastreia (para chavear o resultado em cache) não recolhe mais processos que ela não iniciou. Antes, um pacote que terminava enquanto outro era rastreado podia falhar com `waitid: no child processes` e sair com 1 onde o `go test` passa, mais vezes sob `-race`. Refs #1573, #1537.

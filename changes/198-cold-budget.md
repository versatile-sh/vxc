---
section: Changed
---

## en

- CI now holds a cold-run budget: when a file in the package graph of vxtest, `parser/`, the go.work, go.mod, go.sum or mise files, or the setup action change, a job runs a cold `go test ./...` and a cold `vxtest` (empty build caches, interleaved, three runs each) on a pinned `spf13/cobra` commit and fails if the median vxtest wall time is more than 10% over `go test`, its CPU time more than 15% over (after one rerun, judged on the pooled six runs), or the set of test outcomes differs. The numbers go to the job summary. Refs #198.

## pt-br

- O CI agora mantém um orçamento de execução a frio: quando um arquivo do grafo de pacotes do vxtest, `parser/`, os arquivos go.work, go.mod, go.sum ou mise, ou a action de setup mudam, um job roda `go test ./...` e `vxtest` a frio (caches de build vazios, intercalados, três execuções cada) num commit fixo do `spf13/cobra` e falha se a mediana do tempo de parede do vxtest passar 10% do `go test`, o tempo de CPU passar 15% (depois de uma nova rodada, julgada pelas seis execuções juntas), ou o conjunto de resultados dos testes diferir. Os números vão para o resumo do job. Refs #198.

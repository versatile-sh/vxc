---
section: Changed
---

## en

- CI now holds a cold-run budget: when `test/` or `kit/` change, a job runs a cold `go test ./...` and a cold `vxtest` (empty build caches, interleaved, three runs each) on a pinned `spf13/cobra` commit and fails if the median vxtest wall time is more than 10% over `go test`, its CPU time more than 15% over, or the set of test outcomes differs. The numbers go to the job summary. Refs #198.

## pt-br

- O CI agora mantém um orçamento de execução a frio: quando `test/` ou `kit/` mudam, um job roda `go test ./...` e `vxtest` a frio (caches de build vazios, intercalados, três execuções cada) num commit fixo do `spf13/cobra` e falha se a mediana do tempo de parede do vxtest passar 10% do `go test`, o tempo de CPU passar 15%, ou o conjunto de resultados dos testes diferir. Os números vão para o resumo do job. Refs #198.

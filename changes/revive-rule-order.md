---
section: Fixed
---

## en

- The revive rules run in name order on every run. Before, the order came from a map, so with two rules reporting on the same line the one kept by `-uniq-by-line` could change from run to run (cognitive-complexity or cyclomatic on the same function, for example).

## pt-br

- As regras do revive rodam em ordem de nome em toda execução. Antes, a ordem vinha de um map, então, com duas regras reportando na mesma linha, a que `-uniq-by-line` mantinha podia mudar de uma execução para outra (cognitive-complexity ou cyclomatic na mesma função, por exemplo).

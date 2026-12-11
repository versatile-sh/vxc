---
section: Changed
---

## en

- vxtest builds the `test2json` converter when the first test needs it, not at start. With empty caches the build ran beside the package compile and compiled the standard library twice, which cost about 2.7 s of wall time and 12 CPU seconds on a cold `vxtest --all` run on a GitHub runner. A warm run is unchanged.

## pt-br

- O vxtest compila o conversor `test2json` quando o primeiro teste precisa dele, e não na partida. Com os caches vazios, a compilação rodava junto da compilação dos pacotes e compilava a biblioteca padrão duas vezes, o que custava cerca de 2,7 s de tempo de parede e 12 s de CPU numa execução `vxtest --all` a frio em um runner do GitHub. Uma execução com cache quente não muda.

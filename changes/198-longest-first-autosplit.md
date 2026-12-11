---
section: Changed
---

## en

- vxtest starts the links of the test binaries in the same order it starts the runs: a package with no recorded run first, then the longest recorded run. `-split auto` splits a package across processes by itself, as `-split N` does, when its last run used under half as much CPU as wall time and its recorded tests add up to two seconds or more; it is opt-in, the default stays `0`, and a line on stderr names each package it split. Part of #198.

## pt-br

- O vxtest inicia a ligação dos binários de teste na mesma ordem em que inicia as execuções: primeiro um pacote sem execução registrada, depois a execução registrada mais longa. O `-split auto` divide sozinho um pacote em vários processos, como o `-split N`, quando a última execução usou menos da metade de CPU em relação ao tempo de parede e os testes registrados somam dois segundos ou mais; é opcional, o padrão continua `0`, e uma linha no stderr nomeia cada pacote dividido. Parte de #198.

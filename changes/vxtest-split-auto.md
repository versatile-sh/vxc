---
section: Changed
---

## en

- `vxtest -split` gives each process of a split package a `-p` place of its own, unless the package waits and all of them keep at most one core busy, and prints its tests in the order of a whole run. `-split=auto` now splits only a package that holds up the run and that passed in one process with the same sources, flags, files and variables, in the fewest processes that help; one that writes over a path it reads stays whole. A package that fails split and passes whole names the tests and is never split again. `-split-report` writes what was split.

## pt-br

- `vxtest -split` dá a cada processo de um pacote dividido um lugar `-p` próprio, a não ser que o pacote espere e todos juntos ocupem no máximo um núcleo, e imprime os testes na ordem de uma execução inteira. `-split=auto` agora só divide um pacote que segura a execução e que passou em um só processo com as mesmas fontes, opções, arquivos e variáveis, no menor número de processos que ajuda; um que sobrescreve um caminho que lê fica inteiro. Um pacote que falha dividido e passa inteiro nomeia os testes e nunca mais é dividido. `-split-report` grava o que foi dividido.

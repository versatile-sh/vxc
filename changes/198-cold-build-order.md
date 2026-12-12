---
section: Fixed
---

## en

- A cold run now builds the test binaries first and the packages without tests last, and starts the test binary with the largest import closure first when no run time is recorded. Before, the build of the packages without tests held the one go build slot for the first half of the run and the longest test (`restic` `cmd/restic`, 14 s) started late. Refs #198.

## pt-br

- Uma execução a frio agora compila primeiro os binários de teste e por último os pacotes sem testes, e começa pelo binário de teste de maior fecho de imports quando não há tempo de execução registrado. Antes, o build dos pacotes sem testes ocupava o único espaço de build do go na primeira metade da execução e o teste mais longo (`cmd/restic` do `restic`, 14 s) começava tarde. Refs #198.

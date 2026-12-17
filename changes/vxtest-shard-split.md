---
section: Fixed
---

## en

- `vxtest --shard i/n` splits the packages by the size of their test files instead of each machine's own recorded times. Two machines that had recorded different times, or that selected different packages, divided them differently, so packages ran in no shard and a failing one among them went unseen while every shard exited 0. Every shard now prints a checksum of the split, and a shard that cannot read the package list runs everything instead of nothing.

## pt-br

- O `vxtest --shard i/n` divide os pacotes pelo tamanho dos seus arquivos de teste, e não mais pelos tempos que cada máquina registrou. Duas máquinas com tempos registrados diferentes, ou que selecionavam pacotes diferentes, dividiam de outro jeito: pacotes não rodavam em nenhum shard, e um que falhasse entre eles passava despercebido enquanto todos os shards saíam com 0. Cada shard agora imprime um checksum da divisão, e um shard que não consegue ler a lista de pacotes roda tudo, em vez de nada.

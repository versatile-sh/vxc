---
section: Changed
---

## en

- On a `--all` run whose result cache directory is empty, `vxtest` starts `go test -c` for the whole pattern as soon as it has the Go environment, while it loads the packages and computes the keys, which no longer sit in front of the compile. It takes about 4 ms off the wall time of a cold run. The compile is used when the run turns out to need a single batch of test binaries; otherwise it is cancelled and the run goes on as before, and a binary it did not build is built by the same recovery path as before, so the output is the same. A cache that already holds anything, a remote cache, shards and `-c` run as before. `VXTEST_EARLY=off` turns it off.

## pt-br

- Em uma execução `--all` cujo diretório de cache de resultados está vazio, o `vxtest` inicia o `go test -c` do padrão inteiro assim que tem o ambiente do Go, enquanto carrega os pacotes e calcula as chaves, que deixam de ficar na frente da compilação. Isso tira cerca de 4 ms do tempo de parede de uma execução a frio. A compilação é usada quando a execução precisa de um único lote de binários de teste; senão ela é cancelada e a execução segue como antes, e um binário que ela não gerou é gerado pelo mesmo caminho de recuperação de antes, então a saída é a mesma. Um cache que já tem qualquer coisa, um cache remoto, shards e `-c` rodam como antes. `VXTEST_EARLY=off` desliga.

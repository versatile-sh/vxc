---
section: Changed
---

## en

- The nilness check runs on vxc's own analyzer (`lint/typed/native/nilness`) instead of the vendored x/tools pass, with the same findings. Its type-set helpers come from a copy of the x/tools type-set code under `lint/typed/native/internal/xtools/typeparams`. On the corpora etcd, hugo and prometheus the findings are byte-identical to the hosted pass. Eight paired runs on prometheus, through the measurement queue on one pinned lane, give median peak RSS 2049 MiB native against 2128.5 MiB hosted, and median instructions equal (104.7 G against 104.7 G); the paired spread is wide (-31% to +68%), so the RSS difference is not established as a gain.

## pt-br

- O check nilness roda no analisador próprio do vxc (`lint/typed/native/nilness`) em vez do pass vendorado do x/tools, com os mesmos achados. Os helpers de conjunto de tipos vêm de uma cópia do código de conjunto de tipos do x/tools em `lint/typed/native/internal/xtools/typeparams`. Nos corpora etcd, hugo e prometheus os achados são idênticos byte a byte ao pass hospedado. Oito execuções pareadas em prometheus, pela fila de medição em uma lane fixada, dão RSS de pico mediano de 2049 MiB nativo contra 2128,5 MiB hospedado, e instruções medianas iguais (104,7 G contra 104,7 G); a dispersão pareada é grande (-31% a +68%), então a diferença de RSS não está estabelecida como ganho.

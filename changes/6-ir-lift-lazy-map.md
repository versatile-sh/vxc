---
section: Changed
---

## en

- The typed tier's IR lift pass, in vxc's own copy and in the vendored staticcheck (through `tools/staticcheck-ir-lift-lazy-map.patch`), no longer allocates an empty map per block on every pass: the map of instructions to insert is created only when alloc splitting writes to it. Findings and IR are unchanged; a test caps lift's allocations on a function with hundreds of blocks.

## pt-br

- O passo de lift do IR da camada tipada, na cópia própria do vxc e no staticcheck vendorizado (via `tools/staticcheck-ir-lift-lazy-map.patch`), não aloca mais um mapa vazio por bloco a cada passada: o mapa de instruções a inserir só é criado quando a divisão de alloc escreve nele. Achados e IR não mudam; um teste limita as alocações do lift numa função com centenas de blocos.

---
section: Changed
---

## en

- The native test build (`-build native`) keeps the test variants it compiles in `vxtest-obj` inside go's build cache (GOCACHE) instead of the vxtest cache, so wiping the vxtest cache keeps them and a CI cache of GOCACHE carries them; with GOCACHE off they stay in the vxtest cache. When the two caches sit on different file systems, objects are copied instead of hard-linked. Refs #1572, #1537.

## pt-br

- O build nativo de teste (`-build native`) guarda as variantes de teste que compila em `vxtest-obj`, dentro do cache de build do go (GOCACHE), e não mais no cache do vxtest, então apagar o cache do vxtest as preserva e um cache de CI do GOCACHE as carrega; com o GOCACHE desligado elas ficam no cache do vxtest. Quando os dois caches estão em sistemas de arquivos diferentes, os objetos são copiados em vez de ligados. Refs #1572, #1537.

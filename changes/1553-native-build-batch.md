---
section: Changed
---

## en

- The native test build (`-build native`) builds the packages of a run in parallel, bounded by the cores, and asks `go env` once and `go list` twice per module instead of three times per package. A cold build of x/mod (9 test packages) goes from 3.9 s to 2.2 s wall and from 22.5G to 18.3G instructions. Refs #1553, #1537.

## pt-br

- O build nativo de teste (`-build native`) compila os pacotes de uma execução em paralelo, limitado pelos núcleos, e consulta o `go env` uma vez e o `go list` duas vezes por módulo, em vez de três vezes por pacote. Um build frio do x/mod (9 pacotes de teste) cai de 3,9 s para 2,2 s de parede e de 22,5G para 18,3G instruções. Refs #1553, #1537.

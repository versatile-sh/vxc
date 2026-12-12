---
section: Changed
---

## en

- A native build hashes the export data of each dependency once, in parallel and without buffering it, instead of once for the vet keys and once more for the object keys, each reading the whole export section into memory. With a fresh result cache and a warm build cache the same dependency archives were read and hashed twice, serially, and the buffers fed the garbage collector; mux went from 1019 ms to 831 ms of CPU and from 456 ms to 411 ms of wall, and `etcdserver` from 2161 ms to 1879 ms of CPU and from 1101 ms to 952 ms of wall. Part of #275.

## pt-br

- Um build nativo calcula o hash dos dados de exportação de cada dependência uma só vez, em paralelo e sem guardá-los em memória, em vez de uma vez para as chaves do vet e outra para as chaves dos objetos, cada uma lendo a seção de exportação inteira. Com cache de resultados novo e cache de build quente, os mesmos arquivos de dependência eram lidos e calculados duas vezes, em série, e os buffers alimentavam o coletor de lixo; o mux foi de 1019 ms para 831 ms de CPU e de 456 ms para 411 ms de relógio, e o `etcdserver` de 2161 ms para 1879 ms de CPU e de 1101 ms para 952 ms de relógio. Part of #275.

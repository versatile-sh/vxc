---
section: Changed
---

## en

- On a cold cache of a very large repository, vxtest starts its first tests sooner: archives that go builds are handed out as soon as their list arrives, an empty Go cache is not asked what it holds, vxtest compiles the cgo packages of the standard library itself on linux/amd64 (with debug data, so test binaries stay byte-identical), and the package graph of a `go.work` workspace is built without `go list`. Fixes #736.

## pt-br

- Com cache frio num repositório muito grande, o vxtest começa os primeiros testes mais cedo: os arquivos que o go compila são entregues assim que a lista chega, um cache vazio do Go não é perguntado o que guarda, o vxtest compila sozinho os pacotes cgo da biblioteca padrão em linux/amd64 (com dados de debug, e os binários de teste ficam idênticos byte a byte) e o grafo de pacotes de um workspace `go.work` é montado sem `go list`. Corrige #736.

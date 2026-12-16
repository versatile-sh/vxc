---
section: Fixed
---

## en

- vxtest no longer stores a pass, a test binary, a compiled object or a vet verdict when a source changed while the run was loading or building, also when the old content came back. Until now undoing such an edit could answer `ok` from the cache for sources that were never tested. The run itself still tests and prints as before, and the next run tests again. With `-build go` the objects are in Go's own build cache, which can hold a wrong one after such an edit, as under `go test`.

## pt-br

- O vxtest não guarda mais um resultado, um binário de teste, um objeto compilado ou um veredito do vet quando um fonte mudou enquanto a execução carregava ou compilava, mesmo que o conteúdo antigo tenha voltado. Até agora, desfazer uma edição dessas podia dar `ok` do cache para fontes que nunca foram testados. A execução em si testa e mostra o resultado como antes, e a próxima testa de novo. Com `-build go` os objetos ficam no cache de build do próprio Go, que pode guardar um errado depois de uma edição dessas, como no `go test`.

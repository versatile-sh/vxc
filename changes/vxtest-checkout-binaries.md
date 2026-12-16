---
section: Fixed
---

## en

- vxtest no longer runs the test binary that was linked in another checkout of the same module. A binary holds the paths of the directory it was built in, so a test that finds its files through `runtime.Caller` read those of the other checkout and could pass where `go test` fails. A kept binary now belongs to its directory, unless the build uses `-trimpath`. Results are still shared between directories. The first run in another directory links its test binaries again.

## pt-br

- O vxtest não roda mais o binário de teste montado em outra cópia do mesmo módulo. Um binário guarda os caminhos da pasta em que foi montado; um teste que acha seus arquivos com `runtime.Caller` lia os da outra cópia e podia passar onde o `go test` reprova. Agora um binário guardado vale só para a sua pasta, a menos que o build use `-trimpath`. Os resultados continuam compartilhados entre pastas. A primeira execução em outra pasta monta os binários de teste de novo.

---
section: Fixed
---

## en

- `vxtest` with `-coverpkg` could print percentages that were too high, and leave packages out of the profile, when it built only some of the test binaries of a run, for example after an edit of one test file. A run with `-coverpkg` now goes to `go test` as a whole. If you hold a coverage limit against `-coverpkg`, run it again.

## pt-br

- O `vxtest` com `-coverpkg` podia mostrar porcentagens altas demais, e deixar pacotes fora do profile, quando compilava só parte dos binários de teste de uma rodada, por exemplo depois da edição de um arquivo de teste. Uma rodada com `-coverpkg` agora vai inteira para o `go test`. Se você tem um limite de cobertura com `-coverpkg`, rode de novo.

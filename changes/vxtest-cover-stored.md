---
section: Changed
---

## en

- `vxtest` stores results with `-cover`, `-covermode`, `-coverpkg` and `-coverprofile`, as `go test` does: a package that did not change is printed as `(cached)` with its percentage, and its part of the profile is written again. Until now every covered run ran every test. The parts of a profile now always stand in the order of the packages.

## pt-br

- O `vxtest` guarda resultados com `-cover`, `-covermode`, `-coverpkg` e `-coverprofile`, como o `go test`: um pacote que não mudou sai como `(cached)` com a porcentagem, e a parte dele no profile é escrita de novo. Até agora, toda execução com cobertura rodava todos os testes. As partes do profile agora ficam sempre na ordem dos pacotes.

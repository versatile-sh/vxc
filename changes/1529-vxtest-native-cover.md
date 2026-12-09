---
section: Fixed
---

## en

- vxtest runs coverage itself instead of handing it to `go test`: `-cover`, `-covermode`, `-coverpkg` and `-coverprofile`, after `--` or in `GOFLAGS` (`-coverprofile` also as `-test.coverprofile`). The `-test.` prefix is now accepted only on the flags go test accepts it on. These flags select every package of the patterns. Each instrumented binary runs with its own `-test.gocoverdir` and `GOCOVERDIR`. The `ok` line carries go's `coverage:` note. One `-coverprofile` file holds every package's fragment under a single `mode:` line. A package without tests gets go's `coverage: 0.0% of statements` line and fragment. `-coverpkg` hands each binary the meta-data of the matched packages it does not link. Coverage results are cached as go caches them, profile included. Before, `-cover` fell back to `go test` with a warning, and `-cover` in `GOFLAGS` printed no coverage. Fixes #1529, refs #376.

## pt-br

- O vxtest roda a cobertura ele mesmo em vez de passá-la ao `go test`: `-cover`, `-covermode`, `-coverpkg` e `-coverprofile`, depois de `--` ou em `GOFLAGS` (`-coverprofile` também como `-test.coverprofile`). O prefixo `-test.` agora só vale nas flags em que o go test o aceita. Essas flags selecionam todos os pacotes dos padrões. Cada binário instrumentado roda com seu próprio `-test.gocoverdir` e `GOCOVERDIR`. A linha `ok` traz a nota `coverage:` do go. Um único arquivo de `-coverprofile` guarda o fragmento de cada pacote sob uma só linha `mode:`. Um pacote sem testes recebe a linha `coverage: 0.0% of statements` e o fragmento do go. `-coverpkg` entrega a cada binário os metadados dos pacotes casados que ele não linka. Os resultados com cobertura entram no cache como o go os guarda, com o profile. Antes, `-cover` caía no `go test` com um aviso, e `-cover` em `GOFLAGS` não mostrava cobertura. Fixes #1529, refs #376.

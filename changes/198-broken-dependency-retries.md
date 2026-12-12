---
section: Fixed
---

## en

- A run no longer rebuilds one by one the test packages whose build already failed because a package they import, or their own test files, did not compile: the error output of go names the broken package, so vxtest hands those packages straight to `go test` for the failure report. A rerun of a repository whose generated sources are missing, such as `syncthing`, starts about half as many `go` processes. Refs #198.

## pt-br

- Uma execução não reconstrói mais, um a um, os pacotes de teste cujo build já falhou porque um pacote que eles importam, ou os próprios arquivos de teste, não compilou: a saída de erro do go nomeia o pacote quebrado, então o vxtest entrega esses pacotes direto ao `go test` para o relatório da falha. Uma nova execução de um repositório sem as fontes geradas, como o `syncthing`, inicia cerca de metade dos processos `go`. Refs #198.

---
section: Added
---

## en

- A GitHub Action for vxtest, `uses: versatile-sh/vxc/test/action@vX.Y.Z`, that replaces `go test ./...` in one step: it sets up Go, installs vxtest, restores and saves the vxtest cache and the Go build and module caches, runs the tests a pull request can affect (against its base commit; every package on other events), and writes the JUnit report (output `junit`), the selection and the failures to the job summary. Inputs: `packages`, `shard` with `shards`, `remote`, `split`, `args` and `go-version-file`. See [CI](/docs/guide/test-runner/ci#github-actions).

## pt-br

- Uma GitHub Action do vxtest, `uses: versatile-sh/vxc/test/action@vX.Y.Z`, que substitui `go test ./...` em um único passo: ela instala o Go, instala o vxtest, restaura e salva o cache do vxtest e os caches de build e de módulos do Go, roda os testes que um pull request pode afetar (contra o commit base; todos os pacotes nos outros eventos) e escreve o relatório JUnit (saída `junit`), a seleção e as falhas no resumo do job. Entradas: `packages`, `shard` com `shards`, `remote`, `split`, `args` e `go-version-file`. Veja [CI](/docs/guide/test-runner/ci#github-actions).

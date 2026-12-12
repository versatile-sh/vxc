---
section: Added
---

## en

- `-cover`, `-covermode`, `-coverpkg` and `-coverprofile` no longer send the whole run to `go test`: vxtest instruments the covered packages, runs each test binary with its own coverage directory and merges the profile fragments as `go test` does. With `-build native` the test binaries are built without `go test -c`. The `coverage: X% of statements` lines, the `mode:` line, the profile blocks and `go tool cover -func` match `go test`. A coverage run is never read from or stored in the result cache. A package without test files, a `-coverpkg` selection vxtest cannot instrument and `-race` with a mode other than `atomic` still run under `go test`.

## pt-br

- `-cover`, `-covermode`, `-coverpkg` e `-coverprofile` não mandam mais a execução inteira para o `go test`: o vxtest instrumenta os pacotes cobertos, executa cada binário de teste com seu próprio diretório de cobertura e junta os fragmentos do perfil como o `go test` faz. Com `-build native` os binários de teste são montados sem `go test -c`. As linhas `coverage: X% of statements`, a linha `mode:`, os blocos do perfil e o `go tool cover -func` batem com o `go test`. Uma execução com cobertura nunca é lida do cache de resultados nem gravada nele. Um pacote sem arquivos de teste, uma seleção de `-coverpkg` que o vxtest não sabe instrumentar e `-race` com modo diferente de `atomic` continuam rodando sob o `go test`.

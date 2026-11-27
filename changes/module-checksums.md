---
section: Fixed
---

## en

- A release no longer writes go.sum hashes that the tagged modules do not have: `tools/release/gosum.go` hashes the repository LICENSE into a module that has none, as the go command does when it zips a subdirectory module, so `go mod download` of `parser@v0.3.0` stopped failing against the hash `release prepare` wrote. `mise run module-sums` runs `go mod verify` and `go mod tidy -diff` for every module outside the workspace, and `mise run release -- publish` compares what each pushed tag serves with every go.sum.

## pt-br

- Um release não escreve mais no go.sum hashes que os módulos com tag não têm: `tools/release/gosum.go` inclui a LICENSE do repositório no hash de um módulo que não tem uma, como o comando go faz ao compactar um módulo de subdiretório; assim o `go mod download` de `parser@v0.3.0` deixou de falhar contra o hash que o `release prepare` escreveu. `mise run module-sums` roda `go mod verify` e `go mod tidy -diff` em cada módulo fora do workspace, e `mise run release -- publish` compara o que cada tag publicada serve com todos os go.sum.

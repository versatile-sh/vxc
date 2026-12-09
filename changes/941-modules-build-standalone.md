---
section: Fixed
---

## en

- The published modules build outside the workspace: `go install github.com/versatile-sh/vxc/lint/cmd/vxlint@<tag>` and every consumer of the tagged `lint` and `cmd/vxc` modules compile again. The patched staticcheck that `lint` needs (`ir.SkipBodies` exists only in it) is now its own module, `github.com/versatile-sh/vxc/tools/staticcheck`, tagged with the others, instead of a `go.work` replace of `honnef.co/go/tools` that `go install` ignores; `tools/vendor-staticcheck.sh` writes it with the module path rewritten, MIT licence and NOTICE kept. `test` requires `golang.org/x/sys` v0.50.0, which has `unix.NT_PRSTATUS`. `mise run standalone` (`tools/standalone-build.sh`) copies the tree, serves the vxc modules from a file proxy at a fake version, and runs `GOWORK=off go build ./... && go vet ./...` in every module and `go install` of every main package; it is part of `mise run check` and `tools/release.sh publish` runs it before tagging.

## pt-br

- Os módulos publicados compilam fora do workspace: `go install github.com/versatile-sh/vxc/lint/cmd/vxlint@<tag>` e todo consumidor dos módulos `lint` e `cmd/vxc` etiquetados voltam a compilar. O staticcheck com patches de que o `lint` precisa (`ir.SkipBodies` existe só nele) agora é um módulo próprio, `github.com/versatile-sh/vxc/tools/staticcheck`, etiquetado junto com os outros, no lugar de um `replace` de `honnef.co/go/tools` no `go.work` que o `go install` ignora; `tools/vendor-staticcheck.sh` o gera com o caminho do módulo reescrito, licença MIT e NOTICE mantidos. O `test` exige `golang.org/x/sys` v0.50.0, que tem `unix.NT_PRSTATUS`. `mise run standalone` (`tools/standalone-build.sh`) copia a árvore, serve os módulos vxc de um proxy de arquivos numa versão falsa e roda `GOWORK=off go build ./... && go vet ./...` em cada módulo e `go install` de cada pacote main; faz parte do `mise run check` e o `tools/release.sh publish` o roda antes de etiquetar.

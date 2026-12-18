---
section: Fixed
---

## en

- `vxtest` now gives the compiler, the linkers, vet and cgo what `go env -w` has set, as the `go` command does. With `-build scheduled` or `native`, a value such as `GOAMD64`, `GOARCH` or `GOEXPERIMENT` in that file made builds fail with `could not import`, or was ignored without a word.
- A stored result no longer answers after `go env -w` has changed `CGO_CFLAGS_ALLOW` and its like, `PKG_CONFIG` or `FC`, nor after an edit of a package that only a file behind an experiment set with `go env -w` imports.

## pt-br

- O `vxtest` agora passa ao compilador, aos linkers, ao vet e ao cgo o que o `go env -w` gravou, como o comando `go` faz. Com `-build scheduled` ou `native`, um valor como `GOAMD64`, `GOARCH` ou `GOEXPERIMENT` nesse arquivo fazia o build falhar com `could not import`, ou era ignorado sem aviso.
- Um resultado guardado não responde mais depois que o `go env -w` muda `CGO_CFLAGS_ALLOW` e similares, `PKG_CONFIG` ou `FC`, nem depois da edição de um pacote que só é importado por um arquivo de um experimento ligado com `go env -w`.

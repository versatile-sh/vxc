---
section: Changed
---

## en

- A repeated vxlint run no longer lists every package with `go list` in a module that uses `//go:embed` when nothing the listing reads has changed, workspaces and vendor directories included. An edit inside a function body does not list again either, unless the file holds a `//go:embed`. Closes #853.

## pt-br

- Uma execução repetida do vxlint não lista mais todos os pacotes com `go list` num módulo que usa `//go:embed` quando nada do que a listagem lê mudou, inclusive com workspace ou pasta vendor. Uma edição dentro do corpo de uma função também não lista de novo, a não ser que o arquivo tenha um `//go:embed`. Fecha #853.

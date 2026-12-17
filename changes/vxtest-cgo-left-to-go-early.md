---
section: Changed
---

## en

- With `-build scheduled`, a package with cgo code that `go` has to vet is left to `go` at once, beside the other builds. It used to be compiled first and then again by `go`, after everything else.

## pt-br

- Com `-build scheduled`, um pacote com cgo que precisa do vet do `go` vai direto para o `go`, ao lado das outras compilações. Antes ele era compilado primeiro e depois de novo pelo `go`, no fim de tudo.

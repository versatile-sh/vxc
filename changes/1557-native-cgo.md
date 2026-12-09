---
section: Added
---

## en

- `vxtest -build native` builds cgo packages written in C itself: it runs the cgo tool, compiles `_cgo_export.c`, the `.cgo2.c` files and the package's `.c` files with the C compiler and go's base C flags, links `_cgo_.o` to generate `_cgo_import.go` (or marks `dynimportfail` as go does), compiles the Go files with the cgo outputs and packs the C objects into the archive. `#cgo CPPFLAGS/CFLAGS/LDFLAGS` and `CGO_*` from go env apply. C++, Objective-C, Fortran, SWIG, assembly in a cgo package, `pkg-config`, coverage of a cgo package and `#cgo` flags outside a short allow-list still go to `go test -c`. Refs #1557, #1537.

## pt-br

- O `vxtest -build native` compila por conta própria pacotes cgo escritos em C: roda a ferramenta cgo, compila `_cgo_export.c`, os arquivos `.cgo2.c` e os `.c` do pacote com o compilador C e as flags C de base do go, faz o link de `_cgo_.o` para gerar `_cgo_import.go` (ou marca `dynimportfail`, como o go), compila os arquivos Go com as saídas do cgo e empacota os objetos C no arquivo. Valem `#cgo CPPFLAGS/CFLAGS/LDFLAGS` e os `CGO_*` do go env. C++, Objective-C, Fortran, SWIG, assembly em pacote cgo, `pkg-config`, cobertura de pacote cgo e flags `#cgo` fora de uma lista curta permitida ainda vão para o `go test -c`. Refs #1557, #1537.

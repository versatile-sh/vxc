---
section: Fixed
---

## en

- A `//line` directive that names a file not ending in `.go` no longer moves a finding, and a typed finding in a file with no extension (cgo's temporary files under the go-build cache) is dropped, as golangci-lint 2.15.0 does: a finding under `//line gen.tmpl:50` is reported at its position in the file read, and the ST1000 of a cgo package is reported once, in the source file.

## pt-br

- Uma diretiva `//line` que nomeia um arquivo que não termina em `.go` não move mais um achado, e um achado tipado em um arquivo sem extensão (os arquivos temporários do cgo no cache do go-build) é descartado, como faz o golangci-lint 2.15.0: um achado sob `//line gen.tmpl:50` é reportado na sua posição no arquivo lido, e o ST1000 de um pacote cgo é reportado uma vez, no arquivo-fonte.

---
section: Added
---

## en

- `vxtest -build native` builds packages with assembly: it writes the `symabis` with `go tool asm -gensymabis`, compiles with `-symabis` and `-asmhdr` (so `.s` files can include `go_asm.h`), assembles each `.s` file with go's `-I`, `-D` and `-trimpath` arguments, copies `_GOOS`/`_GOARCH` headers as go does, and appends the objects and any `.syso` files to the package archive. Such packages no longer build with `go test -c`. Refs #1557, #1537.

## pt-br

- O `vxtest -build native` compila pacotes com assembly: gera o `symabis` com `go tool asm -gensymabis`, compila com `-symabis` e `-asmhdr` (para que os `.s` incluam `go_asm.h`), monta cada `.s` com os argumentos `-I`, `-D` e `-trimpath` do go, copia os headers `_GOOS`/`_GOARCH` como o go faz e anexa os objetos e os `.syso` ao arquivo do pacote. Esses pacotes não compilam mais com `go test -c`. Refs #1557, #1537.

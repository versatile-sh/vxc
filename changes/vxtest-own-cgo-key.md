---
section: Changed
---

## en

- `vxtest` serves the tests of a module with its own cgo code from the cache without linking them again, when `go` counts every file that code is compiled from: sources and headers in the package's own folder, no `pkg-config`, no libraries beyond libc. Other cgo packages are linked in every run, as before.

## pt-br

- O `vxtest` responde do cache os testes de um módulo com código cgo próprio sem linkar de novo, quando o `go` conta cada arquivo que entra nessa compilação: fontes e headers na pasta do próprio pacote, sem `pkg-config` e sem bibliotecas além da libc. Os outros pacotes cgo são linkados em toda execução, como antes.

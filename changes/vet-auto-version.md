---
section: Fixed
---

## en

- `vxtest -vet-engine auto` uses the `vxlint` it finds only when it is the same version as vxtest. A `vxlint` of another version with the same vet protocol was used silently and could report different vet findings than `go test`; now vxtest prints one line and runs the go vet engine. An explicit `-vet-engine vxlint` is unchanged. Fixes #730.

## pt-br

- O `vxtest -vet-engine auto` só usa o `vxlint` que encontra quando ele é da mesma versão do vxtest. Um `vxlint` de outra versão com o mesmo protocolo de vet era usado em silêncio e podia dar achados de vet diferentes do `go test`; agora o vxtest imprime uma linha e roda o vet do go. O `-vet-engine vxlint` explícito não muda. Corrige #730.

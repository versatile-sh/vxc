---
section: Fixed
---

## en

- `go install github.com/versatile-sh/vxc/test/cmd/vxtest@<commit>` builds again: the test module requires the kit commit that has `load.ResolveEmbedPatterns` instead of the stale `v0.4.0`. A new guard, `mise run pinned`, builds every module of the workspace outside it, against the commit or tag of each vxc module its `go.mod` requires; `release.sh publish` runs it on the local tags and pushes nothing when it fails. Fixes #352.

## pt-br

- `go install github.com/versatile-sh/vxc/test/cmd/vxtest@<commit>` volta a compilar: o módulo de teste exige o commit do kit que tem `load.ResolveEmbedPatterns` em vez da `v0.4.0` desatualizada. Uma nova guarda, `mise run pinned`, compila cada módulo do workspace fora dele, contra o commit ou a tag de cada módulo vxc que o `go.mod` exige; `release.sh publish` a roda nas tags locais e não envia nada se falhar. Corrige #352.

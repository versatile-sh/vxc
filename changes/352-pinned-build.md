---
section: Fixed
---

## en

- `go install github.com/versatile-sh/vxc/test/cmd/vxtest@<commit>` builds again: the test module requires the kit commit that has `load.ResolveEmbedPatterns` instead of the stale `v0.4.0`. A new CI guard, `mise run pinned`, builds every module of the workspace outside it, against the commit or tag of each vxc module its `go.mod` requires, so a require that lags behind the code that uses it fails before merge. Fixes #352.

## pt-br

- `go install github.com/versatile-sh/vxc/test/cmd/vxtest@<commit>` volta a compilar: o módulo de teste exige o commit do kit que tem `load.ResolveEmbedPatterns` em vez da `v0.4.0` desatualizada. Uma nova guarda de CI, `mise run pinned`, compila cada módulo do workspace fora dele, contra o commit ou a tag de cada módulo vxc que o `go.mod` exige, e uma exigência atrasada em relação ao código que a usa falha antes do merge. Corrige #352.

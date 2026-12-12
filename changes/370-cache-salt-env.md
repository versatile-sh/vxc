---
section: Fixed
---

## en

- A change to `GOFIPS140`, `GOTOOLCHAIN`, `GODEBUG` or `AR` between two runs now misses the result cache and the kept test binary: they are part of the cache salt next to `GOEXPERIMENT`, `GOFLAGS`, `CGO_*`, `CC` and `CXX`, as go's own build cache keys them. Fixes #370.

## pt-br

- Mudar `GOFIPS140`, `GOTOOLCHAIN`, `GODEBUG` ou `AR` entre duas execuções agora erra o cache de resultado e o binário de teste mantido: eles entram no sal do cache junto de `GOEXPERIMENT`, `GOFLAGS`, `CGO_*`, `CC` e `CXX`, como o cache de build do próprio go os chaveia. Fixes #370.

---
section: Fixed
---

## en

- A typed run whose failing cgo dependency (a missing header) is reached only through an imported package reports the single typecheck finding golangci-lint 2.15.0 reports, at the first import that leads to it, instead of other findings (exit 3) or exit 2 with `the cgo preprocessor returned no files`. Refs a separate change, a separate change, a separate change.

## pt-br

- Uma execução tipada cuja dependência cgo com falha (um header ausente) só é alcançada por um pacote importado reporta o único achado typecheck que o golangci-lint 2.15.0 reporta, no primeiro import que leva até ela, em vez de outros achados (código 3) ou código 2 com `the cgo preprocessor returned no files`. Refs a separate change, a separate change, a separate change.

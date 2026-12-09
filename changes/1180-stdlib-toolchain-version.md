---
section: Fixed
---

## en

- The typed analyzers check the standard library, and a package outside any module, at the Go version of the active toolchain (`go env GOVERSION`, with `GOTOOLCHAIN` honoured) instead of a fixed go1.27.0. That is the version golangci-lint 2.15.0 uses when it is built with the same toolchain, so govet `inline` and staticcheck SA1019 agree with it under go1.27.3 and any later toolchain.

## pt-br

- Os analisadores tipados verificam a biblioteca padrão, e um pacote fora de qualquer módulo, na versão de Go do toolchain ativo (`go env GOVERSION`, respeitando `GOTOOLCHAIN`) em vez de um go1.27.0 fixo. É a versão que o golangci-lint 2.15.0 usa quando é compilado com o mesmo toolchain, então o `inline` do govet e o SA1019 do staticcheck concordam com ele no go1.27.3 e em qualquer toolchain posterior.

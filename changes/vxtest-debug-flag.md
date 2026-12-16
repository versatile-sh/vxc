---
section: Added
---

## en

- `vxtest -debug`, or `VXTEST_DEBUG=1`, links the test binaries with debug information. They are built without it by default, as before, and a run with `-c` is `go test`'s own, whose binaries keep it. The setting is part of the key of a kept binary, so a default build and a debug one never share a binary, and a `-ldflags` in `GOFLAGS` stays next to the strip flags of a default build.

## pt-br

- `vxtest -debug`, ou `VXTEST_DEBUG=1`, monta os binários de teste com informação de depuração. Por padrão eles continuam sem ela, como antes, e uma execução com `-c` é a do próprio `go test`, cujos binários a mantêm. A opção entra na chave do binário guardado, então uma montagem padrão e uma de depuração nunca dividem um binário, e um `-ldflags` do `GOFLAGS` continua ao lado das flags de remoção numa montagem padrão.

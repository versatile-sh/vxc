---
section: Changed
---

## en

- vxtest takes `go test`'s flags and package patterns directly, in any order: `vxtest -run X -race -count=1 -v -timeout 5m -tags foo ./...` behaves as under `go test`. `--` and `-args` still work, `GOFLAGS` is honoured and unknown flags pass through to `go test`. `-vet` with an analyzer list goes to `go test`; `-trace` stays vxtest's before `--`. Part of #203.

## pt-br

- O vxtest aceita as flags e os padrões de pacote do `go test` direto, em qualquer ordem: `vxtest -run X -race -count=1 -v -timeout 5m -tags foo ./...` se comporta como no `go test`. `--` e `-args` continuam funcionando, o `GOFLAGS` é respeitado e flags desconhecidas passam ao `go test`. `-vet` com lista de analisadores vai ao `go test`; `-trace` continua do vxtest antes do `--`. Parte de #203.

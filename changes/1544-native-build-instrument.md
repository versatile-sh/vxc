---
section: Added
---

## en

- The native test build (`-build native`) can instrument a test binary as `go test -c` does. Coverage runs `go tool cover` on the tested package and compiles it with `-coveragecfg`. The test main sets go's coverage hooks, and `-coverpkg` dependencies come out instrumented. Fuzzing compiles with `-d=libfuzzer`, except go's skip list. Profiles keep debug info. `vxtest -build native` now builds `-cover`, `-covermode`, `-coverpkg`, `-fuzz` and profile runs this way; `-race`, `-tags`, `-vet` and any `GOFLAGS` (environment or `go env -w`) still use `go test -c`. Refs #1544, #1537.

## pt-br

- O build nativo de teste (`-build native`) pode instrumentar um binário de teste como o `go test -c` faz. A cobertura roda o `go tool cover` no pacote testado e o compila com `-coveragecfg`. O test main liga os ganchos de cobertura do go, e as dependências de `-coverpkg` saem instrumentadas. O fuzzing compila com `-d=libfuzzer`, exceto a lista de pacotes que o go pula. Profiles mantêm as informações de debug. O `vxtest -build native` agora compila assim as execuções com `-cover`, `-covermode`, `-coverpkg`, `-fuzz` e profiles; `-race`, `-tags`, `-vet` e qualquer `GOFLAGS` (ambiente ou `go env -w`) continuam com `go test -c`. Refs #1544, #1537.

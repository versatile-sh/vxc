---
section: Added
---

## en

- `vxtest -build native` builds `-race` runs itself: dependencies come race-instrumented from `go list -export -race`, every package compiles with `-race`, the link adds `-race` and `runtime/race`, and `-cover` defaults to `atomic` as `go test` does. Refs #1557, #1537.

## pt-br

- O `vxtest -build native` compila por conta própria as execuções com `-race`: as dependências vêm instrumentadas pelo `go list -export -race`, todo pacote compila com `-race`, o link recebe `-race` e o `runtime/race`, e o `-cover` passa a `atomic` por padrão, como no `go test`. Refs #1557, #1537.

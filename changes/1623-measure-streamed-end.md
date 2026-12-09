---
section: Fixed
---

## en

- Benchmarks and fuzzing end their package as `go test` does: a failure prints the exit status (`exit status 1`) before its `FAIL` line, and the `ok` line carries no note, so `-fuzz` that matches no fuzz test no longer adds ` [no fuzz tests to fuzz]`. `-trace` no longer leaves the test binary (`<pkg>.test`) in the package directory; the other profiles still keep it, as go test does. Refs #1623, #1537.

## pt-br

- Benchmarks e fuzzing terminam o pacote como o `go test`: uma falha imprime o status de saída (`exit status 1`) antes da linha `FAIL`, e a linha `ok` não leva nota, então um `-fuzz` que não casa nenhum fuzz test não acrescenta mais ` [no fuzz tests to fuzz]`. O `-trace` não deixa mais o binário de teste (`<pkg>.test`) no diretório do pacote; os outros profiles ainda o mantêm, como o go test. Refs #1623, #1537.

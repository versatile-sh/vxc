---
section: Fixed
---

## en

- A test binary built by `vxtest -build native` now reports `testing.Testing()` as true. It is linked with `-X testing.testBinary=1`, as `go test` links it; before, code that branches on `testing.Testing()` took its non-test path. Refs #1557, #1537.

## pt-br

- Um binário de teste compilado pelo `vxtest -build native` agora responde `testing.Testing()` como verdadeiro. Ele é ligado com `-X testing.testBinary=1`, como o `go test` liga; antes, um código que decide por `testing.Testing()` seguia o caminho de fora dos testes. Refs #1557, #1537.

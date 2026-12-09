---
section: Changed
---

## en

- When a test binary fails to build, vxtest no longer reruns `go test` on the package to print the error: it prints the compiler output itself, as `go test` does (the `# pkg [pkg.test]` block on stderr and `FAIL	pkg [build failed]` on stdout; `build-output`, `build-fail` and the `FailedBuild` field with `-json`). Refs #1549, #1537.

## pt-br

- Quando um binário de teste não compila, o vxtest não roda mais o `go test` no pacote para mostrar o erro: ele mesmo imprime a saída do compilador, como o `go test` faz (o bloco `# pkg [pkg.test]` no stderr e `FAIL	pkg [build failed]` no stdout; `build-output`, `build-fail` e o campo `FailedBuild` com `-json`). Refs #1549, #1537.

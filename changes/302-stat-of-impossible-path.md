---
section: Fixed
---

## en

- vxtest now serves from its result cache a test that stats a path below a regular file (`chart.tgz/charts`) or a path with a NUL byte, as `go test` does. It used to fail recording such a test with `not a directory` or `invalid argument`, so helm `pkg/action` (28 s) and `pkg/cmd` (18 s) and restic `cmd/restic` (6 s) ran on every rerun while `go test` served them from its cache. Refs #198, refs #302.

## pt-br

- O vxtest agora serve do cache de resultados um teste que consulta um caminho abaixo de um arquivo comum (`chart.tgz/charts`) ou um caminho com byte NUL, como o `go test`. Antes ele falhava ao registrar esse teste com `not a directory` ou `invalid argument`, então `pkg/action` (28 s) e `pkg/cmd` (18 s) do helm e `cmd/restic` (6 s) do restic rodavam a cada nova execução enquanto o `go test` os servia do cache. Refs #198, refs #302.

---
section: Changed
---

## en

- vxtest answers a test from the result of another directory only when the test binary cannot tell where it was compiled: no linked package outside the standard library uses `runtime.Caller`, a stack trace or the like, or the build uses `-trimpath`. Until now a test that looks at its own path could be answered from another checkout, where `go test` runs it again. In the same directory nothing changes.

## pt-br

- O vxtest responde um teste com o resultado de outra pasta só quando o binário de teste não pode saber onde foi compilado: nenhum pacote linkado fora da biblioteca padrão usa `runtime.Caller`, um stack trace ou parecido, ou o build usa `-trimpath`. Até agora, um teste que olha o próprio caminho podia ser respondido por outra cópia, onde o `go test` roda de novo. Na mesma pasta nada muda.

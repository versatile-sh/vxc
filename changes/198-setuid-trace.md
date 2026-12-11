---
section: Fixed
---

## en

- vxtest no longer breaks a test that runs a setuid helper such as `fusermount3`. A traced run that executes a setuid, setgid or file-capability binary is stopped and repeated without the tracer, so the helper keeps its privilege as under `go test`. Part of #198.

## pt-br

- O vxtest não quebra mais um teste que executa um helper setuid como o `fusermount3`. Uma execução rastreada que roda um binário setuid, setgid ou com capability de arquivo é interrompida e repetida sem o rastreador, então o helper mantém o privilégio como no `go test`. Parte de #198.

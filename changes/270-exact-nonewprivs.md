---
section: Fixed
---

## en

- vxtest no longer runs a test twice every time it starts a setuid helper such as `fusermount3` under the spawn tracer, and the helper keeps its privilege and `NoNewPrivs: 0` as under `go test`. The first run of such a package still has its attempt killed once (the seccomp filter that sets `no_new_privs` cannot be removed); the rerun traces by ptrace alone, detaches a process before it executes a privileged binary, and is remembered, so later runs go straight to it. Refs #198, fixes #270.

## pt-br

- O vxtest não roda mais um teste duas vezes toda vez que ele inicia um auxiliar setuid como o `fusermount3` sob o rastreador de processos, e o auxiliar mantém o privilégio e `NoNewPrivs: 0`, como no `go test`. A primeira execução de um pacote assim ainda tem a tentativa encerrada uma vez (o filtro seccomp que define `no_new_privs` não pode ser removido); a nova execução rastreia apenas por ptrace, desanexa um processo antes de ele executar um binário privilegiado e isso fica registrado, então as execuções seguintes vão direto a esse modo. Refs #198, corrige #270.

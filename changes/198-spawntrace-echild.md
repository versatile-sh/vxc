---
section: Fixed
---

## en

- `vxtest` no longer makes an unrelated command lose its exit status with `waitid: no child processes`. The process tracer waited for every child of its thread, including ones started elsewhere in the same run, and reaped them before their owner did. It now waits only for the processes it traces.

## pt-br

- O `vxtest` não faz mais um comando alheio perder o status de saída com `waitid: no child processes`. O rastreador de processos esperava todo filho da sua thread, inclusive os iniciados em outro ponto da mesma execução, e os colhia antes do dono. Agora ele espera apenas os processos que rastreia.

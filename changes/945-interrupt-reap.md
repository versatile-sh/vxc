---
section: Fixed
---

## en

- A Ctrl-C or SIGTERM that arrives the instant vxlint starts the delegated golangci-lint no longer leaves that linter's child processes running: the process is registered before a signal can be handled, so it is always killed with its descendants.

## pt-br

- Um Ctrl-C ou SIGTERM que chega no instante em que o vxlint inicia o golangci-lint delegado não deixa mais os processos filhos desse linter rodando: o processo é registrado antes de um sinal poder ser tratado, então sempre morre com seus descendentes.

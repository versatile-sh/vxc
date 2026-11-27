---
section: Added
---

## en

- A golangci-lint config read directly applies `run.timeout`, and `-timeout` on the command line does the same, as golangci-lint 2.15.0 does: a run that takes longer exits 4 with nothing on stdout and `Timeout exceeded: try increasing it by passing --timeout option` on stderr. The value decodes as golangci-lint decodes it (`1ms`, `2m`; a bare number is nanoseconds), the default is no limit, and the flag beats the config. Part of a separate change.

## pt-br

- Uma configuração do golangci-lint lida diretamente aplica `run.timeout`, e o `-timeout` na linha de comando faz o mesmo, como o golangci-lint 2.15.0: uma execução que demora mais sai com 4, sem nada no stdout e com `Timeout exceeded: try increasing it by passing --timeout option` no stderr. O valor é decodificado como o golangci-lint o decodifica (`1ms`, `2m`; um número puro é em nanossegundos), o padrão é sem limite e a flag vale mais que a configuração. Parte de a separate change.

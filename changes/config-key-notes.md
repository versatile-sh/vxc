---
section: Changed
---

## en

A read-through run now prints one line per golangci-lint config key it does not apply, on stderr: `run.timeout`, `output.formats.tab.*`, and the golangci-lint 1.64 keys vxlint does not read (`issues.exclude-generated-strict`, `linters.exclusions.default`, and similar). Before, these keys were accepted and ignored without a message.

## pt-br

Uma execução com leitura do golangci-lint agora imprime, no stderr, uma linha para cada chave de configuração do golangci-lint que o vxlint não aplica: `run.timeout`, `output.formats.tab.*` e as chaves do golangci-lint 1.64 que o vxlint não lê (`issues.exclude-generated-strict`, `linters.exclusions.default` e similares). Antes, essas chaves eram aceitas e ignoradas sem aviso.

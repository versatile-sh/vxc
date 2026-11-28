---
section: Fixed
---

## en

- revive's type-needing rules (`time-naming`, `unhandled-error`, `epoch-naming` and others) no longer go silent when revive's own importer cannot resolve a package: standard-library imports only are resolved through the analyzed package's type-checked imports first (module imports stay unresolved, as in golangci-lint). Refs a separate change.

## pt-br

- As regras do revive que precisam de tipos (`time-naming`, `unhandled-error`, `epoch-naming` e outras) deixam de ficar em silêncio quando o importador do próprio revive não resolve um pacote: os imports da biblioteca padrão são resolvidos primeiro pelos imports já verificados do pacote analisado (imports de módulos continuam sem resolução, como no golangci-lint). Refs a separate change.

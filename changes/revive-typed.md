---
section: Fixed
---

## en

- The hosted `revive` runs its typed rules (`unhandled-error`, `string-of-int`, `time-equal`, `unexported-return`, `atomic`, `context-keys-type`, `time-naming`, `epoch-naming`) in a package that imports the standard library when the typed engine provides type info for it, as golangci-lint 2.15.0 does; the skip stays only for a package with no type info. Partly addresses a separate change.

## pt-br

- O `revive` hospedado executa as regras tipadas (`unhandled-error`, `string-of-int`, `time-equal`, `unexported-return`, `atomic`, `context-keys-type`, `time-naming`, `epoch-naming`) em um pacote que importa a biblioteca padrão quando o motor tipado fornece informação de tipos para ele, como o golangci-lint 2.15.0; o descarte só continua para um pacote sem informação de tipos. Corrige parcialmente a separate change.

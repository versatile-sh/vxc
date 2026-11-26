---
section: Fixed
---

## en

- The hosted `revive` no longer skips the rules that need types (`unhandled-error`, `string-of-int`, `time-equal`, and the rest) in a package that imports the standard library. The skip applies only when the typed engine gives no type info for the package, as golangci-lint 2.15.0 runs them only with type info.

## pt-br

- O `revive` hospedado não pula mais as regras que precisam de tipos (`unhandled-error`, `string-of-int`, `time-equal` e as demais) em um pacote que importa a biblioteca padrão. O pulo vale só quando o motor tipado não dá informação de tipos para o pacote, como o golangci-lint 2.15.0 roda essas regras só com informação de tipos.

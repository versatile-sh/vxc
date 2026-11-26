---
section: Added
---

## en

- vxlint hosts two more golangci-lint linters with their settings: exhaustruct (the v4 linter that golangci-lint 2.15.0 still ships) and funcorder. Their `linters.settings` entries are decoded the way golangci-lint decodes them, so a wrong-typed value fails the run with golangci-lint's exit code.

## pt-br

- O vxlint passa a hospedar mais dois linters do golangci-lint com as suas configurações: exhaustruct (o linter v4 que o golangci-lint 2.15.0 ainda traz) e funcorder. As entradas de `linters.settings` deles são decodificadas como o golangci-lint as decodifica, então um valor de tipo errado falha a execução com o código de saída do golangci-lint.

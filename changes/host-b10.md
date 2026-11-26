---
section: Added
---

## en

- vxlint hosts five more golangci-lint linters with their settings: ireturn, mnd, paralleltest and varnamelen. Their `linters.settings` entries are decoded the way golangci-lint decodes them, so a wrong-typed value fails the run with golangci-lint's exit code. gochecknoglobals and wrapcheck are not in this change: wrapcheck reaches hashicorp/hcl (MPL-2.0) through spf13/viper.

## pt-br

- O vxlint passa a hospedar mais cinco linters do golangci-lint com as suas configurações: ireturn, mnd, paralleltest e varnamelen. As entradas de `linters.settings` deles são decodificadas como o golangci-lint as decodifica, então um valor de tipo errado falha a execução com o código de saída do golangci-lint. O gochecknoglobals e o wrapcheck não fazem parte desta mudança: o wrapcheck chega ao hashicorp/hcl (MPL-2.0) pelo spf13/viper.

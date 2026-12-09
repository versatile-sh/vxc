---
section: Fixed
---

## en

- `vxc lint` and `vxfmt` read every gci setting of a golangci-lint 2.15.0 config as golangci-lint does. The `localmodule` section matches only the module of the `go.mod` at or above the working directory, as golangci-lint passes it: other `go.work` modules stay in `default`, a run from a package directory finds the module above it, and a run without a `go.mod` fails instead of reading `go.work`. A gci key golangci-lint v2 does not read, such as `skip-generated`, is ignored instead of handing gci to golangci-lint. `vxc lint` run from a module subdirectory no longer hands gci and gofumpt to golangci-lint. gci `sections` without `default`, or with a section gci does not know, stay with golangci-lint, which stops the run when an import fits no section.

## pt-br

- `vxc lint` e `vxfmt` leem todas as opções do gci de uma config do golangci-lint 2.15.0 como o golangci-lint lê. A seção `localmodule` casa só o módulo do `go.mod` no diretório de trabalho ou acima dele, como o golangci-lint o passa: os outros módulos do `go.work` ficam em `default`, uma execução a partir do diretório de um pacote acha o módulo acima dele e uma execução sem `go.mod` falha em vez de ler o `go.work`. Uma chave do gci que o golangci-lint v2 não lê, como `skip-generated`, é ignorada em vez de passar o gci para o golangci-lint. `vxc lint` executado de um subdiretório do módulo não passa mais gci e gofumpt para o golangci-lint. `sections` do gci sem `default`, ou com uma seção que o gci não conhece, ficam com o golangci-lint, que interrompe a execução quando um import não cabe em nenhuma seção.

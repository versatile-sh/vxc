---
section: Changed
---

## en

- `vxc lint` runs gofumpt natively when a golangci-lint config sets `formatters.settings.gofumpt.extra-rules` or any `extra` option (`group-params`, `clothe-returns`, `balance-calls`), instead of handing every formatter of the config to a golangci-lint child that loads and type-checks the whole module. The findings are golangci-lint 2.15.0's: the formatter check now passes the extra rules to gofumpt, as golangci-lint does, where before the native check dropped them. `module-path` and the Go version golangci-lint passes are unchanged. vxfmt already formatted these rules byte for byte; golangci-lint's deprecation warning for `extra-rules` is not printed (fmt/DIVERGENCES.md). Fixes a separate change.

## pt-br

- `vxc lint` roda o gofumpt nativamente quando uma configuração do golangci-lint define `formatters.settings.gofumpt.extra-rules` ou qualquer opção `extra` (`group-params`, `clothe-returns`, `balance-calls`), em vez de entregar todos os formatadores da configuração a um processo filho do golangci-lint que carrega e verifica os tipos do módulo inteiro. Os achados são os do golangci-lint 2.15.0: a verificação do formatador agora passa as regras extras ao gofumpt, como o golangci-lint faz, onde antes a verificação nativa as descartava. `module-path` e a versão do Go que o golangci-lint passa não mudam. O vxfmt já formatava essas regras byte a byte; o aviso de descontinuação do golangci-lint para `extra-rules` não é impresso (fmt/DIVERGENCES.md). Corrige a separate change.

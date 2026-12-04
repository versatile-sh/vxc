---
section: Fixed
---

## en

- `vxfmt migrate` no longer exits 1 for a golangci-lint config that enables no formatter: it writes `gofmt` with `simplify: false` and no other setting, as `golangci-lint fmt` then formats with go/format alone and ignores `formatters.settings`. `vxc migrate` and the read-through of a `.golangci.yml` do the same, keeping `formatters.exclusions`. `vxfmt migrate` and `vxlint migrate` now say why on standard error when they exit 1. Closes a separate change.

## pt-br

- `vxfmt migrate` não sai mais com 1 para uma config do golangci-lint que não ativa nenhum formatador: escreve `gofmt` com `simplify: false` e nenhuma outra configuração, como o `golangci-lint fmt` então formata só com go/format e ignora `formatters.settings`. `vxc migrate` e a leitura direta de um `.golangci.yml` fazem o mesmo, mantendo `formatters.exclusions`. `vxfmt migrate` e `vxlint migrate` agora dizem o motivo no erro padrão quando saem com 1. Closes a separate change.

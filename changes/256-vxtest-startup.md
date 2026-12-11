---
section: Changed
---

## en

- vxtest starts faster on a small repository. It reuses the answer of `go env` between runs (keyed by the `go` binary, the Go environment variables and the nearest `go.mod`, `go.work`, `.tool-versions`, `.mise.toml`, `mise.toml` and `.go-version`; `VXTEST_GOENV_CACHE=off` turns it off), and a `-count=1` run no longer takes the git snapshot it never reads. The summary line no longer splits compile, link and vet by default; `-trace`, `-otlp`, `-junit`, `-report`, `VXC_DEBUG` or `VXTEST_ACTIONGRAPH=1` bring the split back. Fixes #253, #256.

## pt-br

- O vxtest começa mais rápido em repositório pequeno. Ele reaproveita a resposta do `go env` entre execuções (chaveada pelo binário `go`, pelas variáveis de ambiente do Go e pelos `go.mod`, `go.work`, `.tool-versions`, `.mise.toml`, `mise.toml` e `.go-version` mais próximos; `VXTEST_GOENV_CACHE=off` desliga), e uma execução com `-count=1` não tira mais o snapshot do git que ela nunca lê. A linha de resumo não separa mais compilação, link e vet por padrão; `-trace`, `-otlp`, `-junit`, `-report`, `VXC_DEBUG` ou `VXTEST_ACTIONGRAPH=1` trazem a divisão de volta. Corrige #253, #256.

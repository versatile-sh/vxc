---
section: Added
---

## en

- `vxfmt` reads the formatters of a golangci-lint v2 configuration (`.golangci.yml`, `.golangci.yaml`, `.golangci.toml` or `.golangci.json`) when no `.vxfmt.yml` or `vxc.yml` fmt section is found: the enabled formatters and their settings (goimports `local-prefixes`, gofumpt, gci, golines, gofmt) apply as `golangci-lint fmt` applies them, with no migration step. Proven on a probe fixture against `golangci-lint fmt` with the pinned 2.15.0.

## pt-br

- O `vxfmt` lê os formatadores de uma configuração do golangci-lint v2 (`.golangci.yml`, `.golangci.yaml`, `.golangci.toml` ou `.golangci.json`) quando não encontra uma seção fmt de `.vxfmt.yml` ou `vxc.yml`: os formatadores habilitados e as suas configurações (`local-prefixes` do goimports, gofumpt, gci, golines, gofmt) são aplicados como o `golangci-lint fmt` os aplica, sem etapa de migração. Provado em um fixture de teste contra o `golangci-lint fmt` na versão 2.15.0 fixada.

---
section: Fixed
---

## en

- A golangci-lint config with a YAML syntax error, or one that cannot be read, passed with `-config` under a name other than `.golangci.*` now exits 3, as golangci-lint 2.15.0 does. It exited 2 as a vxlint native config. A broken `.vxlint.yml` or `.gvlint.yml` is still read as a vxlint config.

## pt-br

- Uma configuração do golangci-lint com erro de sintaxe YAML, ou que não pode ser lida, passada com `-config` sob um nome diferente de `.golangci.*` agora sai com 3, como o golangci-lint 2.15.0 faz. Saía com 2 como configuração nativa do vxlint. Um `.vxlint.yml` ou `.gvlint.yml` quebrado continua sendo lido como configuração do vxlint.

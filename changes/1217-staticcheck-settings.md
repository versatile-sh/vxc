---
section: Fixed
---

## en

- `vxc lint` reads a golangci-lint `staticcheck` block the way golangci-lint 2.15.0 does: when `checks`, `initialisms`, `dot-import-whitelist` and `http-status-code-whitelist` are all set, golangci-lint ignores the block and runs its defaults (so `ST1016` stays off in a config such as sub2api's), and `checks: []` with other settings runs no staticcheck check. Findings the tools printed differently: `ST1016` on sub2api's `ClaudeUsage` and `OpenAIImagesRequest` methods.

## pt-br

- O `vxc lint` lê um bloco `staticcheck` do golangci-lint como o golangci-lint 2.15.0 faz: quando `checks`, `initialisms`, `dot-import-whitelist` e `http-status-code-whitelist` estão todos definidos, o golangci-lint ignora o bloco e roda os padrões (então o `ST1016` fica desligado em uma configuração como a do sub2api), e `checks: []` com outras configurações não roda nenhum check do staticcheck. Achados que as ferramentas imprimiam de forma diferente: `ST1016` nos métodos de `ClaudeUsage` e `OpenAIImagesRequest` do sub2api.

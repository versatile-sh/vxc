---
section: Fixed
---

## en

- `vxc fmt` rewrites old-style octal literals (`0755`, `07`) to the `0o` form when the migrated config has `ignore-go-mod: true` and no `lang-version`, as golangci-lint fmt does: the Go version now comes from the run directory's go.mod, the module golangci-lint passes to every file. Before, the octal rule saw no version and never fired, so caddy, gin, wttr.in, WeKnora and dokku were left unformatted. Refs a separate change.

## pt-br

- O `vxc fmt` passa a reescrever literais octais no estilo antigo (`0755`, `07`) para a forma `0o` quando a config migrada tem `ignore-go-mod: true` e não tem `lang-version`, como o golangci-lint fmt faz: a versão de Go agora vem do go.mod do diretório de execução, o módulo que o golangci-lint passa a todos os arquivos. Antes, a regra de octal não via versão e nunca disparava, então caddy, gin, wttr.in, WeKnora e dokku ficavam sem formatar. Refs a separate change.

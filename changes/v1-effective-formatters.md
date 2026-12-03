---
section: Fixed
---

## en

- `vxfmt migrate`, `vxc migrate` and the read-through of a golangci-lint v1 config now enable the formatters `golangci-lint migrate` derives: every formatter under `linters.enable-all`, those in `linters.enable` or in a `format` or `import` preset, less `linters.disable`. They also write its `formatters.exclusions.paths`: `issues.exclude-files` and `issues.exclude-dirs`, the default dirs `third_party$`, `builtin$` and `examples$` unless `issues.exclude-dirs-use-default` is false, and the paths of exclusion rules that name a formatter. A v1 `exclude-generated: strict` becomes `lax`, as `golangci-lint fmt` reads the migrated config. Closes a separate change.

## pt-br

- `vxfmt migrate`, `vxc migrate` e a leitura direta de uma config v1 do golangci-lint agora ativam os formatadores que o `golangci-lint migrate` deriva: todo formatador sob `linters.enable-all`, os de `linters.enable` ou de um preset `format` ou `import`, menos `linters.disable`. Também escrevem seus `formatters.exclusions.paths`: `issues.exclude-files` e `issues.exclude-dirs`, os diretórios padrão `third_party$`, `builtin$` e `examples$` a menos que `issues.exclude-dirs-use-default` seja false, e os paths das regras de exclusão que citam um formatador. Um `exclude-generated: strict` v1 vira `lax`, como o `golangci-lint fmt` lê a config migrada. Closes a separate change.

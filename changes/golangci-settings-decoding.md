---
section: Fixed
---

## en

- Linter and formatter settings under a golangci-lint config, read directly or through `vxc migrate`, are decoded as golangci-lint 2.15.0 decodes them, for every linter in one place: onto golangci-lint's defaults, so a `null` list entry keeps the default at its position (`exhaustive.check: [null, map]` checks switches and maps) and a shorter list keeps the default's tail; a string given for a list is split at commas (`check: map,switch`, `exclude-functions: "a,b"`); keys are read case-insensitively; and a value golangci-lint cannot load stops vxlint and vxfmt with golangci-lint's message and exit 3. A version 1 file gets what `golangci-lint migrate` followed by `run` gives. wrapcheck and wsl_v5 no longer fall back to golangci-lint for these values, and a version 1 JSON config is read as golangci-lint migrate reads it, as YAML. Closes a separate change.

## pt-br

- As configurações de linters e formatters numa config do golangci-lint, lidas direto ou via `vxc migrate`, são decodificadas como o golangci-lint 2.15.0 as decodifica, para todos os linters num só lugar: sobre os padrões do golangci-lint, então uma entrada `null` numa lista mantém o padrão daquela posição (`exhaustive.check: [null, map]` verifica switches e mapas) e uma lista mais curta mantém o final do padrão; uma string dada para uma lista é dividida nas vírgulas (`check: map,switch`, `exclude-functions: "a,b"`); as chaves são lidas sem distinguir maiúsculas; e um valor que o golangci-lint não carrega para o vxlint e o vxfmt com a mensagem do golangci-lint e saída 3. Um arquivo de versão 1 dá o que o `golangci-lint migrate` seguido de `run` dá. O wrapcheck e o wsl_v5 não recorrem mais ao golangci-lint para esses valores, e uma config JSON de versão 1 é lida como o golangci-lint migrate a lê, como YAML. Closes a separate change.

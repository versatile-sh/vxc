---
section: Fixed
---

## en

- `docs/vxlint.schema.json` now lists `generated`, `new`, `new-from-rev`, `new-from-merge-base`, `new-from-patch` and `whole-files`, so editors no longer flag the keys `vxlint migrate` writes, and the config file reference page documents them. A test fails when a key of the config struct is missing from the schema. Fixes a separate change.

## pt-br

- O `docs/vxlint.schema.json` agora lista `generated`, `new`, `new-from-rev`, `new-from-merge-base`, `new-from-patch` e `whole-files`, então os editores não marcam mais as chaves que o `vxlint migrate` escreve, e a página de referência do arquivo de configuração as documenta. Um teste falha quando uma chave da struct de configuração não está no schema. Corrige a separate change.

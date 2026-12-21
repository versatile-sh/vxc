---
section: Changed
---

## en

- vxlint reuses its syntax results under `linters.exclusions.warn-unused`, severity rules and unused-`nolint` reports without reading and parsing every unchanged file again, writes JSON and SARIF as it goes, and reads test bodies for `silent-skip` only where `Skip` is named. The output is the same. Closes #846.

## pt-br

- O vxlint reaproveita os resultados de sintaxe com `linters.exclusions.warn-unused`, regras de severidade e aviso de `nolint` sem uso sem ler e analisar de novo cada arquivo que não mudou, escreve JSON e SARIF aos poucos, e lê o corpo dos testes para a `silent-skip` só onde há `Skip`. A saída é a mesma. Fecha #846.

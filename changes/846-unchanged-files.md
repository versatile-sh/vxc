---
section: Changed
---

## en

- vxlint reuses its syntax results under `linters.exclusions.warn-unused`, severity rules and unused-`nolint` reports without reading and parsing every unchanged file again, writes JSON and SARIF as it goes, and reads test bodies for `silent-skip` only where `Skip` is named. It no longer judges an unused `nolint` with the source of another file, which could hide the finding or change its severity when an exclusion or severity rule matches by `source`. Closes #846.

## pt-br

- O vxlint reaproveita os resultados de sintaxe com `linters.exclusions.warn-unused`, regras de severidade e aviso de `nolint` sem uso sem ler e analisar de novo cada arquivo que não mudou, escreve JSON e SARIF aos poucos, e lê o corpo dos testes para a `silent-skip` só onde há `Skip`. Ele também não julga mais um `nolint` sem uso com o código de outro arquivo, o que podia esconder o aviso ou mudar a severidade quando uma exclusão ou regra de severidade usa `source`. Fecha #846.

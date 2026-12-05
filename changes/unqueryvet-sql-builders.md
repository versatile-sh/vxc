---
section: Fixed
---

## en

- unqueryvet runs its eight SQL builder checks (Squirrel, GORM, sqlx, ent, pgx, bun, SQLBoiler, Jet) and reads `check-sql-builders` and `sql-builders`, as golangci-lint 2.15.0 does. Those checks need type information, which golangci-lint gives unqueryvet only when another linter of the run loads types; vxlint decides it from the linters each run enables, `-typed`, `-rules` and `linters.fast-only` included, and keeps running golangci-lint for unqueryvet next to a module plugin whose load mode it cannot read. `linters.fast-only: true` now drops the slow linters, as golangci-lint does. A version 1 config loses the settings of the linters golangci-lint 1.64 had no settings for, such as unqueryvet and funcorder, as `golangci-lint migrate` drops them. When two unqueryvet findings share a line, `uniq-by-line` keeps the one unqueryvet emits first. Closes a separate change.

## pt-br

- O unqueryvet roda as suas oito checagens de SQL builders (Squirrel, GORM, sqlx, ent, pgx, bun, SQLBoiler, Jet) e lê `check-sql-builders` e `sql-builders`, como o golangci-lint 2.15.0. Essas checagens precisam de informação de tipos, que o golangci-lint só dá ao unqueryvet quando outro linter da execução carrega tipos; o vxlint decide isso pelos linters que cada execução liga, contando `-typed`, `-rules` e `linters.fast-only`, e mantém o golangci-lint rodando o unqueryvet ao lado de um plugin de módulo cujo modo de carga ele não consegue ler. `linters.fast-only: true` agora desliga os linters lentos, como no golangci-lint. Uma config de versão 1 perde as configurações dos linters para os quais o golangci-lint 1.64 não tinha configurações, como unqueryvet e funcorder, como o `golangci-lint migrate` as descarta. Quando dois achados do unqueryvet caem na mesma linha, o `uniq-by-line` mantém o que o unqueryvet emite primeiro. Closes a separate change.

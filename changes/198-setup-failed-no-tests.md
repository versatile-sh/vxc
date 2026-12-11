---
section: Fixed
---

## en

- vxtest now reports `FAIL <package> [setup failed]` and exits 1 for a package without test files that does not load, such as a `//go:embed` pattern that matches nothing in the package or in a package it imports, exactly as `go test` does, in the text, `-json` and agent outputs. It used to print `[no test files]` and skip it, hiding the broken build. Refs #198.

## pt-br

- O vxtest agora informa `FAIL <pacote> [setup failed]` e sai com código 1 para um pacote sem arquivos de teste que não carrega, como um padrão `//go:embed` que não casa com nada no pacote ou em um pacote que ele importa, exatamente como o `go test`, nas saídas de texto, `-json` e agent. Antes ele imprimia `[no test files]` e pulava o pacote, escondendo o build quebrado. Refs #198.

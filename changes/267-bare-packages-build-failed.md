---
section: Fixed
---

## en

- vxtest now reports `FAIL <package> [build failed]` and exits 1 for a package without test files that does not compile, or that imports a package that does not, exactly as `go test` does, in the text, `-json`, agent and JUnit outputs. It used to print `[no test files]` and skip it, hiding the broken build. These packages run through one `go test` call that runs beside the test packages, and their lines print in import path order. Refs #198, fixes #267.

## pt-br

- O vxtest agora informa `FAIL <pacote> [build failed]` e sai com código 1 para um pacote sem arquivos de teste que não compila, ou que importa um pacote que não compila, exatamente como o `go test`, nas saídas de texto, `-json`, agent e JUnit. Antes ele imprimia `[no test files]` e pulava o pacote, escondendo o build quebrado. Esses pacotes passam por uma única chamada de `go test` que roda junto com os pacotes de teste, e suas linhas saem na ordem do caminho de importação. Refs #198, corrige #267.

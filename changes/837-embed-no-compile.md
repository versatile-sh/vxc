---
section: Fixed
---

## en

- vxlint no longer compiles every package that has a `//go:embed` directive, with its dependencies, on a run without a cache, as v0.6.0 did. The patterns are checked by listing the packages, so a pattern that matches no file is still reported. On `github/github-mcp-server` with empty caches the run starts no compiler process; v0.6.0 started 366. Fixes #837.

## pt-br

- O vxlint não compila mais todo pacote que tem uma diretiva `//go:embed`, com as dependências dele, numa execução sem cache, como a v0.6.0 fazia. Os padrões são conferidos listando os pacotes, então um padrão que não casa com nenhum arquivo continua sendo reportado. No `github/github-mcp-server` com os caches vazios, a execução não inicia nenhum compilador; a v0.6.0 iniciava 366. Corrige #837.

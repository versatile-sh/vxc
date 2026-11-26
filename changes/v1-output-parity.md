---
section: Fixed
---

## en

- `gosec` findings at one position are emitted in rule-ID order, so `uniq-by-line` keeps the same one (G303 over G306) on every run instead of whichever the analyzers returned first; the typed cache schema is `vxlint-typed-8`. Fixes a separate change.
- `govet` `inline` no longer reports calls from generated files, as `go vet` does not (`-typed govet` with no config). Fixes a separate change.
- A run whose only typed linter is `nonamedreturns` (a syntax rule here) is now type-checked, so a type error or an unresolved import in one package leaves only its `typecheck` findings, as golangci-lint 2.15.0 does (cases 44 and 45 of `nonamedreturns`; a package with an unresolved import still misses its other type errors, as before). Part of a separate change. A clean run of such a configuration now runs one `go list`.

## pt-br

- Os achados de `gosec` na mesma posição são emitidos na ordem do ID da regra, então `uniq-by-line` mantém sempre o mesmo (G303 antes de G306) em vez do primeiro que os analisadores devolviam; o schema do cache tipado é `vxlint-typed-8`. Corrige a separate change.
- `govet` `inline` não reporta mais chamadas em arquivos gerados, como o `go vet` não faz (`-typed govet` sem configuração). Corrige a separate change.
- Uma execução cujo único linter tipado é `nonamedreturns` (uma regra de sintaxe aqui) agora é verificada por tipo, então um erro de tipo ou um import não resolvido em um pacote deixa só os achados `typecheck`, como o golangci-lint 2.15.0 faz (casos 44 e 45 de `nonamedreturns`; um pacote com import não resolvido continua perdendo os outros erros de tipo, como antes). Parte de a separate change. Uma execução limpa dessa configuração agora roda um `go list`.

---
section: Fixed
---

## en

- The fast linter set of `linters.default: fast` is the `fast` field of `lint/coverage/golangci.json`, one entry per golangci-lint 2.15.0 linter and checked against `golangci-lint linters` when the peer is on `PATH`, instead of a second list in `lint/migrate`; an unreadable inventory now fails the run with its own error where it printed a false `no linters enabled`. Fixes a separate change.

## pt-br

- O conjunto de linters rápidos de `linters.default: fast` é o campo `fast` de `lint/coverage/golangci.json`, uma entrada por linter do golangci-lint 2.15.0 e conferido com `golangci-lint linters` quando o peer está no `PATH`, em vez de uma segunda lista em `lint/migrate`; um inventário ilegível agora faz a execução falhar com o próprio erro, onde antes imprimia um falso `no linters enabled`. Corrige a separate change.

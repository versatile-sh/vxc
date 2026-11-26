---
section: Fixed
---

## en

- `depguard` rules keep at most 1024 compiled import globs in memory; a pattern beyond that bound compiles on every use instead of growing the cache without limit. Results are unchanged. Refs a separate change.

## pt-br

- As regras de `depguard` mantêm no máximo 1024 globs de importação compilados na memória; um padrão além desse limite é compilado a cada uso, em vez de o cache crescer sem limite. Os resultados não mudam. Refs a separate change.

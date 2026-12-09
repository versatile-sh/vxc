---
section: Changed
---

## en

- `vxtest -no-cache` no longer runs `go test`: it runs every test through vxtest's own path with the result cache bypassed (never read, never written). Unlike `go test`, it never prints `(cached)` from Go's test cache; every run executes the tests. Refs #1549, #1537.

## pt-br

- O `vxtest -no-cache` não roda mais o `go test`: roda todos os testes pelo caminho do próprio vxtest sem o cache de resultados (nunca lido, nunca gravado). Ao contrário do `go test`, nunca mostra `(cached)` do cache de testes do Go; toda execução roda os testes. Refs #1549, #1537.

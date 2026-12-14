---
section: Changed
---

## en

- `go list -export` no longer runs with `GOGC=400`: the compiles it starts inherited it, which also disabled the compiler's own starting-heap tuning and raised the cold peak anonymous memory of `-build native` by about 10% on 4 cores, above `go test`. The compile and asm children vxtest starts itself keep the gentler GC. Part of #285.

## pt-br

- `go list -export` deixa de rodar com `GOGC=400`: os compiles que ele inicia herdavam o valor, o que também desligava o ajuste de heap inicial do compilador e subia em cerca de 10% o pico de memória anônima a frio de `-build native` em 4 núcleos, acima do `go test`. Os filhos compile e asm que o próprio vxtest inicia mantêm o GC mais brando. Part of #285.

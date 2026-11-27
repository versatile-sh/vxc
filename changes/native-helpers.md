---
section: Changed
---

## en

- vxc carries the helper packages that its native ports of the `govet` passes and the SSA linters will share as its own code: the `golang.org/x/tools` internals they import (`typesinternal`, `astutil`, `typeparams`, `versions`, `intconv`, `refactor`, `stdlib` and the `typeindex` pass) in `lint/typed/native/internal/xtools`, and `gostaticanalysis/analysisutil` with `comment` and `commentmap` in `lint/typed/native/internal/analysisutil`. Nothing links them yet, so findings and speed are unchanged. A test compares every copy with the upstream source, declaration by declaration.

## pt-br

- O vxc passa a carregar como código próprio os pacotes auxiliares que os seus ports nativos dos passos do `govet` e dos linters SSA vão compartilhar: os internos do `golang.org/x/tools` que eles importam (`typesinternal`, `astutil`, `typeparams`, `versions`, `intconv`, `refactor`, `stdlib` e o passo `typeindex`) em `lint/typed/native/internal/xtools`, e o `gostaticanalysis/analysisutil` com `comment` e `commentmap` em `lint/typed/native/internal/analysisutil`. Nada os usa ainda, então os achados e a velocidade não mudam. Um teste compara cada cópia com o código do upstream, declaração por declaração.

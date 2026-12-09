---
section: Changed
---

## en

- A staticcheck check ported onto vxc's copy of staticcheck's IR stays hosted by default until every IR check flips together, so that no run builds both IRs; the engine's `NativeIR` lever runs such ports, and the differential oracle compares them with the hosted checks. The checks in that state are listed in `native.AwaitingFlip`; since they run hosted by default, the findings and the speed of a default run do not change.

## pt-br

- Uma verificação do staticcheck portada sobre a cópia da IR do staticcheck no vxc continua hospedada por padrão até que todas as verificações de IR virem juntas, para que nenhuma execução construa as duas IRs; a alavanca `NativeIR` do motor roda essas portas, e o oráculo diferencial as compara com as verificações hospedadas. As verificações nesse estado ficam listadas em `native.AwaitingFlip`; como rodam hospedadas por padrão, os achados e a velocidade de uma execução padrão não mudam.

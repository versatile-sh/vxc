---
section: Changed
---

## en

- vxc carries staticcheck's IR builder (`go/ir`, the parts of `irutil` and the `buildir` pass it uses) as its own code in `lint/typed/native/ir`, the base the 56 IR checks will be ported on. No check uses it yet, so findings and speed are unchanged. A test builds the IR of every function with both copies and requires byte-identical dumps on the fixtures and upstream's test data, and on the corpora and the Go tree under `-tags parity`.

## pt-br

- O vxc passa a carregar o construtor de IR do staticcheck (`go/ir`, as partes de `irutil` e o passo `buildir` que ele usa) como código próprio em `lint/typed/native/ir`, a base sobre a qual os 56 checks de IR serão portados. Nenhum check o usa ainda, então os achados e a velocidade não mudam. Um teste constrói a IR de toda função com as duas cópias e exige dumps idênticos byte a byte nos fixtures e nos dados de teste do upstream, e nos corpora e na árvore do Go com `-tags parity`.

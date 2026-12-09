---
section: Changed
---

## en

- The tests that compare vxc's copy of staticcheck's IR with upstream's, and that require the IR dump to catch a wrong IR, run in their own test package, `lint/typed/native/oracle/irdump`, with the `parity` corpora and the `exhaustive` sanity mode, so their test binary runs at the same time as the rest of `lint/typed/native`. Every test and fixture is unchanged.

## pt-br

- Os testes que comparam a cópia da IR do staticcheck no vxc com a do upstream, e que exigem que o dump da IR pegue uma IR errada, rodam no seu próprio pacote de teste, `lint/typed/native/oracle/irdump`, com os corpora de `parity` e o modo de sanidade de `exhaustive`, então o binário de teste deles roda ao mesmo tempo que o resto de `lint/typed/native`. Todo teste e fixture continua igual.

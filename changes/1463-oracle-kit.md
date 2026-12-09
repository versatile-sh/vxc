---
section: Changed
---

## en

- The oracle that compares each ported check with its hosted analyzer is a test kit, `lint/typed/internal/oracletest`, with its own tests, and the comparison of every ported check on the test data runs in its own test package, `lint/typed/native/oracle/findings`, so its test binary runs at the same time as the rest of `lint/typed/native`. Every test, record and fixture is unchanged; the port tool edits the variant tables in the kit and runs the oracle in the new package.

## pt-br

- O oráculo que compara cada verificação portada com o seu analisador hospedado é um kit de teste, `lint/typed/internal/oracletest`, com seus próprios testes, e a comparação de cada verificação portada nos dados de teste roda no seu próprio pacote de teste, `lint/typed/native/oracle/findings`, então o binário de teste dela roda ao mesmo tempo que o resto de `lint/typed/native`. Todo teste, registro e fixture continua igual; a ferramenta de port edita as tabelas de variantes no kit e roda o oráculo no pacote novo.

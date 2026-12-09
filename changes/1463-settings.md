---
section: Changed
---

## en

- The tests that require the staticcheck and govet settings to reach the hosted and the native analyzers alike, and the config layouts to be read as upstream reads them, run in their own test package, `lint/typed/native/oracle/settings`, so their test binary runs at the same time as the rest of `lint/typed/native`. Every test, record and fixture is unchanged.

## pt-br

- Os testes que exigem que as settings do staticcheck e do govet cheguem igualmente aos analisadores hospedados e nativos, e que os layouts de configuração sejam lidos como o upstream os lê, rodam no seu próprio pacote de teste, `lint/typed/native/oracle/settings`, então o binário de teste deles roda ao mesmo tempo que o resto de `lint/typed/native`. Todo teste, registro e fixture continua igual.

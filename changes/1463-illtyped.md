---
section: Changed
---

## en

- The tests that check how an ill-typed or uncompilable package is reported as golangci-lint reports it moved from `lint/app` into their own test package, `lint/app/illtyped`, so they run beside the rest of the `lint/app` tests instead of after them. Every test is unchanged.

## pt-br

- Os testes que verificam como um pacote mal tipado ou que não compila é relatado, igual ao golangci-lint, saíram do `lint/app` para um pacote de teste próprio, `lint/app/illtyped`, e assim rodam ao lado dos demais testes do `lint/app` em vez de depois deles. Todo teste continua igual.

---
section: Changed
---

## en

- The helpers shared by the `lint/app` tests (writing a fixture tree, the private cache of a test binary, the golangci-lint peer run, the recorded go calls, the ill-typed run and the failure check) live in one test kit, `lint/app/internal/vxlinttest`, so sibling test packages can use them without a copy. Every test is unchanged.

## pt-br

- Os auxiliares compartilhados pelos testes do `lint/app` (escrever uma árvore de fixture, o cache privado de um binário de teste, a execução do golangci-lint de referência, as chamadas ao go registradas, a execução mal tipada e a verificação de falha) ficam num único kit de teste, `lint/app/internal/vxlinttest`, para que pacotes de teste irmãos os usem sem cópia. Todo teste continua igual.

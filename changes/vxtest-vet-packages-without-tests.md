---
section: Fixed
---

## en

- vxtest now vets packages without test files and reports `FAIL <package> [build failed]` with the findings, exactly as `go test` does. It used to print `[no test files]` and exit 0. A clean verdict is remembered until something the package depends on changes.

## pt-br

- O vxtest agora roda o vet nos pacotes sem arquivos de teste e informa `FAIL <pacote> [build failed]` com os avisos, exatamente como o `go test`. Antes ele imprimia `[no test files]` e saía com código 0. Um veredito limpo fica guardado até que algo de que o pacote depende mude.

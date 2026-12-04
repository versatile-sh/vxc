---
section: Fixed
---

## en

- A typed run with a package that fails to load or compile reports what golangci-lint 2.15.0 reports: only the first failing package (the smallest one no other failing package feeds), the compiler output of a failing dependency nested in the `could not import` finding of its importer, no follow-on `invalid type` errors, and a load error without a position (several package names in one directory) as `typechecking error: ...` on standard error with exit 7 and nothing on standard output. Refs a separate change.

## pt-br

- Uma execução tipada com um pacote que não carrega ou não compila reporta o que o golangci-lint 2.15.0 reporta: só o primeiro pacote com falha (o menor que nenhum outro pacote com falha alimenta), a saída do compilador de uma dependência com falha aninhada no achado `could not import` de quem a importa, sem erros `invalid type` em cascata, e um erro de carga sem posição (vários nomes de pacote no mesmo diretório) como `typechecking error: ...` na saída de erro, com código 7 e nada na saída padrão. Refs a separate change.

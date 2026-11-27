---
section: Fixed
---

## en

- goconst no longer panics with `assignment to entry in nil map` on a package where a file named by a `//line` directive shares its original name with a compiled file: the finding is reported on the compiled file instead of stopping the run.

## pt-br

- goconst não entra mais em pânico com `assignment to entry in nil map` em um pacote em que um arquivo apontado por uma diretiva `//line` tem o mesmo nome original de um arquivo compilado: o achado é reportado no arquivo compilado em vez de interromper a execução.
